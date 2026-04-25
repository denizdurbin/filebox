package main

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
//   [30:..]  name          (nameLen bytes, then padding to recordSize)

const (
	metaHeaderSize = 6
	recordSize     = 160
	maxNameLen     = 128
	recordsPerPage = (pageSize - metaHeaderSize) / recordSize
)

type metaRecord struct {
	id            uint64
	size          uint64
	ctime         int64
	firstDataPage uint32
	name          string
}

type metaLoc struct {
	page uint32
	slot int
}

func encodeRecord(r metaRecord, buf []byte) {
	for i := range buf {
		buf[i] = 0
	}
	binary.LittleEndian.PutUint64(buf[0:8], r.id)
	binary.LittleEndian.PutUint64(buf[8:16], r.size)
	binary.LittleEndian.PutUint64(buf[16:24], uint64(r.ctime))
	binary.LittleEndian.PutUint32(buf[24:28], r.firstDataPage)
	n := len(r.name)
	if n > maxNameLen {
		n = maxNameLen
	}
	binary.LittleEndian.PutUint16(buf[28:30], uint16(n))
	copy(buf[30:30+n], r.name)
}

func decodeRecord(buf []byte) metaRecord {
	r := metaRecord{
		id:            binary.LittleEndian.Uint64(buf[0:8]),
		size:          binary.LittleEndian.Uint64(buf[8:16]),
		ctime:         int64(binary.LittleEndian.Uint64(buf[16:24])),
		firstDataPage: binary.LittleEndian.Uint32(buf[24:28]),
	}
	n := binary.LittleEndian.Uint16(buf[28:30])
	if n > maxNameLen {
		n = maxNameLen
	}
	r.name = string(buf[30 : 30+n])
	return r
}

func (p *pager) addRecord(r metaRecord) error {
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
	var page [pageSize]byte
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
			var np [pageSize]byte
			binary.LittleEndian.PutUint16(np[4:6], 1)
			encodeRecord(r, np[metaHeaderSize:metaHeaderSize+recordSize])
			return p.writePage(mp, np[:])
		}
		cur = next
	}
}

func (p *pager) listRecords() ([]metaRecord, error) {
	var out []metaRecord
	if p.sb.metaHead == 0 {
		return out, nil
	}
	cur := p.sb.metaHead
	var page [pageSize]byte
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

func (p *pager) findRecordByName(name string) (metaRecord, metaLoc, bool, error) {
	if p.sb.metaHead == 0 {
		return metaRecord{}, metaLoc{}, false, nil
	}
	cur := p.sb.metaHead
	var page [pageSize]byte
	for cur != 0 {
		if err := p.readPage(cur, page[:]); err != nil {
			return metaRecord{}, metaLoc{}, false, err
		}
		next := binary.LittleEndian.Uint32(page[0:4])
		count := binary.LittleEndian.Uint16(page[4:6])
		for i := 0; i < int(count); i++ {
			off := metaHeaderSize + i*recordSize
			r := decodeRecord(page[off : off+recordSize])
			if r.name == name {
				return r, metaLoc{page: cur, slot: i}, true, nil
			}
		}
		cur = next
	}
	return metaRecord{}, metaLoc{}, false, nil
}

// removeRecord swaps the slot with the last record in its page and decrements the count.
func (p *pager) removeRecord(loc metaLoc) error {
	var page [pageSize]byte
	if err := p.readPage(loc.page, page[:]); err != nil {
		return err
	}
	count := int(binary.LittleEndian.Uint16(page[4:6]))
	if loc.slot >= count {
		return fmt.Errorf("slot %d out of range (count=%d)", loc.slot, count)
	}
	last := count - 1
	if loc.slot != last {
		off := metaHeaderSize + loc.slot*recordSize
		lastOff := metaHeaderSize + last*recordSize
		copy(page[off:off+recordSize], page[lastOff:lastOff+recordSize])
	}
	lastOff := metaHeaderSize + last*recordSize
	for i := lastOff; i < lastOff+recordSize; i++ {
		page[i] = 0
	}
	binary.LittleEndian.PutUint16(page[4:6], uint16(count-1))
	return p.writePage(loc.page, page[:])
}
