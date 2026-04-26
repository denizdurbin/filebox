package pager

import (
	"encoding/binary"
	"fmt"
)

// meta page layout:
//   [0:4]   uint32  next meta page (0 = end)
//   [4:6]   uint16  record count
//   [6:]    records, each recordSize bytes
//
// record layout (160 bytes):
//   [0:8]    id            uint64
//   [8:16]   size          uint64
//   [16:24]  ctime         int64
//   [24:28]  firstDataPage uint32
//   [28:30]  nameLen       uint16
//   [30:..]  name          (nameLen bytes, padded to recordSize)

const (
	metaHeaderSize = 6
	recordSize     = 160
	MaxNameLen     = 128
	recordsPerPage = (PageSize - metaHeaderSize) / recordSize
)

type Record struct {
	ID            uint64
	Size          uint64
	Ctime         int64
	FirstDataPage uint32
	Name          string
}

type Loc struct {
	Page uint32
	Slot int
}

func encodeRecord(r Record, buf []byte) {
	for i := range buf {
		buf[i] = 0
	}
	binary.LittleEndian.PutUint64(buf[0:8], r.ID)
	binary.LittleEndian.PutUint64(buf[8:16], r.Size)
	binary.LittleEndian.PutUint64(buf[16:24], uint64(r.Ctime))
	binary.LittleEndian.PutUint32(buf[24:28], r.FirstDataPage)
	n := len(r.Name)
	if n > MaxNameLen {
		n = MaxNameLen
	}
	binary.LittleEndian.PutUint16(buf[28:30], uint16(n))
	copy(buf[30:30+n], r.Name)
}

func decodeRecord(buf []byte) Record {
	r := Record{
		ID:            binary.LittleEndian.Uint64(buf[0:8]),
		Size:          binary.LittleEndian.Uint64(buf[8:16]),
		Ctime:         int64(binary.LittleEndian.Uint64(buf[16:24])),
		FirstDataPage: binary.LittleEndian.Uint32(buf[24:28]),
	}
	n := binary.LittleEndian.Uint16(buf[28:30])
	if n > MaxNameLen {
		n = MaxNameLen
	}
	r.Name = string(buf[30 : 30+n])
	return r
}

func (p *Pager) AddRecord(r Record) error {
	if p.sb.metaHead == 0 {
		mp, err := p.allocate()
		if err != nil {
			return err
		}
		p.sb.metaHead = mp
		if err := p.writeSuperblock(); err != nil {
			return err
		}
	}
	cur := p.sb.metaHead
	var page [PageSize]byte
	for {
		if err := p.readPage(cur, page[:]); err != nil {
			return err
		}
		next := binary.LittleEndian.Uint32(page[0:4])
		count := binary.LittleEndian.Uint16(page[4:6])
		if int(count) < recordsPerPage {
			off := metaHeaderSize + int(count)*recordSize
			encodeRecord(r, page[off:off+recordSize])
			binary.LittleEndian.PutUint16(page[4:6], count+1)
			return p.writePage(cur, page[:])
		}
		if next == 0 {
			mp, err := p.allocate()
			if err != nil {
				return err
			}
			binary.LittleEndian.PutUint32(page[0:4], mp)
			if err := p.writePage(cur, page[:]); err != nil {
				return err
			}
			var np [PageSize]byte
			binary.LittleEndian.PutUint16(np[4:6], 1)
			encodeRecord(r, np[metaHeaderSize:metaHeaderSize+recordSize])
			return p.writePage(mp, np[:])
		}
		cur = next
	}
}

func (p *Pager) ListRecords() ([]Record, error) {
	var out []Record
	if p.sb.metaHead == 0 {
		return out, nil
	}
	cur := p.sb.metaHead
	var page [PageSize]byte
	for cur != 0 {
		if err := p.readPage(cur, page[:]); err != nil {
			return nil, err
		}
		next := binary.LittleEndian.Uint32(page[0:4])
		count := binary.LittleEndian.Uint16(page[4:6])
		for i := 0; i < int(count); i++ {
			off := metaHeaderSize + i*recordSize
			out = append(out, decodeRecord(page[off:off+recordSize]))
		}
		cur = next
	}
	return out, nil
}

func (p *Pager) FindByName(name string) (Record, Loc, bool, error) {
	if p.sb.metaHead == 0 {
		return Record{}, Loc{}, false, nil
	}
	cur := p.sb.metaHead
	var page [PageSize]byte
	for cur != 0 {
		if err := p.readPage(cur, page[:]); err != nil {
			return Record{}, Loc{}, false, err
		}
		next := binary.LittleEndian.Uint32(page[0:4])
		count := binary.LittleEndian.Uint16(page[4:6])
		for i := 0; i < int(count); i++ {
			off := metaHeaderSize + i*recordSize
			r := decodeRecord(page[off : off+recordSize])
			if r.Name == name {
				return r, Loc{Page: cur, Slot: i}, true, nil
			}
		}
		cur = next
	}
	return Record{}, Loc{}, false, nil
}

func (p *Pager) RemoveRecord(loc Loc) error {
	var page [PageSize]byte
	if err := p.readPage(loc.Page, page[:]); err != nil {
		return err
	}
	count := int(binary.LittleEndian.Uint16(page[4:6]))
	if loc.Slot >= count {
		return fmt.Errorf("slot %d out of range (count=%d)", loc.Slot, count)
	}
	last := count - 1
	if loc.Slot != last {
		off := metaHeaderSize + loc.Slot*recordSize
		lastOff := metaHeaderSize + last*recordSize
		copy(page[off:off+recordSize], page[lastOff:lastOff+recordSize])
	}
	lastOff := metaHeaderSize + last*recordSize
	for i := lastOff; i < lastOff+recordSize; i++ {
		page[i] = 0
	}
	binary.LittleEndian.PutUint16(page[4:6], uint16(count-1))
	return p.writePage(loc.Page, page[:])
}
