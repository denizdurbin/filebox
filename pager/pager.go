package pager

import (
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	PageSize = 4096
	magic    = "GODB"
	version  = 1
)

type superblock struct {
	pageCount uint32
	freeHead  uint32
	metaHead  uint32
	nextID    uint64
}

type Pager struct {
	f  *os.File
	sb superblock
}

func Open(path string) (*Pager, error) {
	f, err := os.OpenFile(path, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}
	p := &Pager{f: f}

	info, err := f.Stat()
	if err != nil {
		f.Close()
		return nil, err
	}
	if info.Size() == 0 {
		p.sb = superblock{pageCount: 1, nextID: 1}
		if err := p.writeSuperblock(); err != nil {
			f.Close()
			return nil, err
		}
		return p, nil
	}
	if err := p.readSuperblock(); err != nil {
		f.Close()
		return nil, err
	}
	return p, nil
}

func (p *Pager) Close() error {
	return p.f.Close()
}

func (p *Pager) NextID() uint64 { return p.sb.nextID }

func (p *Pager) AdvanceID() error {
	p.sb.nextID++
	return p.writeSuperblock()
}

func (p *Pager) writeSuperblock() error {
	var buf [PageSize]byte
	copy(buf[0:4], magic)
	binary.LittleEndian.PutUint32(buf[4:8], version)
	binary.LittleEndian.PutUint32(buf[8:12], p.sb.pageCount)
	binary.LittleEndian.PutUint32(buf[12:16], p.sb.freeHead)
	binary.LittleEndian.PutUint32(buf[16:20], p.sb.metaHead)
	binary.LittleEndian.PutUint64(buf[20:28], p.sb.nextID)
	_, err := p.f.WriteAt(buf[:], 0)
	return err
}

func (p *Pager) readSuperblock() error {
	var buf [PageSize]byte
	if _, err := p.f.ReadAt(buf[:], 0); err != nil && !errors.Is(err, io.EOF) {
		return err
	}
	if string(buf[0:4]) != magic {
		return fmt.Errorf("bad magic: %q", buf[0:4])
	}
	if v := binary.LittleEndian.Uint32(buf[4:8]); v != version {
		return fmt.Errorf("unsupported version %d", v)
	}
	p.sb.pageCount = binary.LittleEndian.Uint32(buf[8:12])
	p.sb.freeHead = binary.LittleEndian.Uint32(buf[12:16])
	p.sb.metaHead = binary.LittleEndian.Uint32(buf[16:20])
	p.sb.nextID = binary.LittleEndian.Uint64(buf[20:28])
	return nil
}

func (p *Pager) readPage(id uint32, buf []byte) error {
	if len(buf) != PageSize {
		return fmt.Errorf("buf must be %d bytes", PageSize)
	}
	_, err := p.f.ReadAt(buf, int64(id)*PageSize)
	return err
}

func (p *Pager) writePage(id uint32, buf []byte) error {
	if len(buf) != PageSize {
		return fmt.Errorf("buf must be %d bytes", PageSize)
	}
	_, err := p.f.WriteAt(buf, int64(id)*PageSize)
	return err
}

func (p *Pager) allocate() (uint32, error) {
	if p.sb.freeHead != 0 {
		head := p.sb.freeHead
		var page [PageSize]byte
		if err := p.readPage(head, page[:]); err != nil {
			return 0, err
		}
		p.sb.freeHead = binary.LittleEndian.Uint32(page[0:4])
		if err := p.writeSuperblock(); err != nil {
			return 0, err
		}
		var zero [PageSize]byte
		if err := p.writePage(head, zero[:]); err != nil {
			return 0, err
		}
		return head, nil
	}
	id := p.sb.pageCount
	p.sb.pageCount++
	if err := p.writeSuperblock(); err != nil {
		return 0, err
	}
	var zero [PageSize]byte
	if err := p.writePage(id, zero[:]); err != nil {
		return 0, err
	}
	return id, nil
}

func (p *Pager) freePage(id uint32) error {
	var page [PageSize]byte
	binary.LittleEndian.PutUint32(page[0:4], p.sb.freeHead)
	if err := p.writePage(id, page[:]); err != nil {
		return err
	}
	p.sb.freeHead = id
	return p.writeSuperblock()
}

// data page layout:
//   [0:4]   uint32  next (0 = end)
//   [4:6]   uint16  used bytes in payload
//   [6:]    payload
const (
	dataHeaderSize = 6
	DataPayloadMax = PageSize - dataHeaderSize
)

func (p *Pager) writePageNext(id, next uint32) error {
	var b [4]byte
	binary.LittleEndian.PutUint32(b[:], next)
	_, err := p.f.WriteAt(b[:], int64(id)*PageSize)
	return err
}

func (p *Pager) WriteStream(r io.Reader) (first uint32, total uint64, err error) {
	buf := make([]byte, DataPayloadMax)
	var prev uint32
	for {
		n, rerr := io.ReadFull(r, buf)
		if n == 0 {
			if rerr == nil || errors.Is(rerr, io.EOF) || errors.Is(rerr, io.ErrUnexpectedEOF) {
				return first, total, nil
			}
			return 0, 0, rerr
		}
		cur, aerr := p.allocate()
		if aerr != nil {
			return 0, 0, aerr
		}
		var page [PageSize]byte
		binary.LittleEndian.PutUint16(page[4:6], uint16(n))
		copy(page[dataHeaderSize:], buf[:n])
		if werr := p.writePage(cur, page[:]); werr != nil {
			return 0, 0, werr
		}
		if first == 0 {
			first = cur
		} else if err := p.writePageNext(prev, cur); err != nil {
			return 0, 0, err
		}
		prev = cur
		total += uint64(n)
		if errors.Is(rerr, io.EOF) || errors.Is(rerr, io.ErrUnexpectedEOF) {
			return first, total, nil
		}
		if rerr != nil {
			return 0, 0, rerr
		}
	}
}

func (p *Pager) WriteData(data []byte) (uint32, error) {
	if len(data) == 0 {
		return 0, nil
	}
	first, err := p.allocate()
	if err != nil {
		return 0, err
	}
	cur := first
	off := 0
	var page [PageSize]byte
	for {
		for i := range page {
			page[i] = 0
		}
		n := len(data) - off
		if n > DataPayloadMax {
			n = DataPayloadMax
		}
		copy(page[dataHeaderSize:], data[off:off+n])
		binary.LittleEndian.PutUint16(page[4:6], uint16(n))
		off += n
		if off >= len(data) {
			binary.LittleEndian.PutUint32(page[0:4], 0)
			if err := p.writePage(cur, page[:]); err != nil {
				return 0, err
			}
			return first, nil
		}
		next, err := p.allocate()
		if err != nil {
			return 0, err
		}
		binary.LittleEndian.PutUint32(page[0:4], next)
		if err := p.writePage(cur, page[:]); err != nil {
			return 0, err
		}
		cur = next
	}
}

func (p *Pager) ReadData(first uint32, w io.Writer) error {
	if first == 0 {
		return nil
	}
	cur := first
	var page [PageSize]byte
	for cur != 0 {
		if err := p.readPage(cur, page[:]); err != nil {
			return err
		}
		next := binary.LittleEndian.Uint32(page[0:4])
		used := binary.LittleEndian.Uint16(page[4:6])
		if _, err := w.Write(page[dataHeaderSize : dataHeaderSize+int(used)]); err != nil {
			return err
		}
		cur = next
	}
	return nil
}

func (p *Pager) FreeData(first uint32) error {
	cur := first
	var page [PageSize]byte
	for cur != 0 {
		if err := p.readPage(cur, page[:]); err != nil {
			return err
		}
		next := binary.LittleEndian.Uint32(page[0:4])
		if err := p.freePage(cur); err != nil {
			return err
		}
		cur = next
	}
	return nil
}
