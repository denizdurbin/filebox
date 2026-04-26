package store

import (
	"errors"
	"io"
	"sync"
	"time"

	"filebox/pager"
)

var (
	ErrExists   = errors.New("file already exists")
	ErrNotFound = errors.New("file not found")
	ErrBadName  = errors.New("bad file name")
)

type FileInfo struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Size      uint64    `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

type Store struct {
	mu sync.Mutex
	p  *pager.Pager
}

func Open(path string) (*Store, error) {
	p, err := pager.Open(path)
	if err != nil {
		return nil, err
	}
	return &Store{p: p}, nil
}

func (s *Store) Close() error {
	return s.p.Close()
}

func (s *Store) Put(name string, data []byte) (FileInfo, error) {
	if name == "" || len(name) > pager.MaxNameLen {
		return FileInfo{}, ErrBadName
	}
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, _, exists, err := s.p.FindByName(name); err != nil {
		return FileInfo{}, err
	} else if exists {
		return FileInfo{}, ErrExists
	}

	first, err := s.p.WriteData(data)
	if err != nil {
		return FileInfo{}, err
	}
	rec := pager.Record{
		ID:            s.p.NextID(),
		Size:          uint64(len(data)),
		Ctime:         time.Now().Unix(),
		FirstDataPage: first,
		Name:          name,
	}
	if err := s.p.AdvanceID(); err != nil {
		return FileInfo{}, err
	}
	if err := s.p.AddRecord(rec); err != nil {
		return FileInfo{}, err
	}
	return recordToInfo(rec), nil
}

func (s *Store) Stat(name string) (FileInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, _, ok, err := s.p.FindByName(name)
	if err != nil {
		return FileInfo{}, err
	}
	if !ok {
		return FileInfo{}, ErrNotFound
	}
	return recordToInfo(rec), nil
}

func (s *Store) Stream(name string, w io.Writer) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	rec, _, ok, err := s.p.FindByName(name)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	return s.p.ReadData(rec.FirstDataPage, w)
}

func (s *Store) Delete(name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	rec, loc, ok, err := s.p.FindByName(name)
	if err != nil {
		return err
	}
	if !ok {
		return ErrNotFound
	}
	if err := s.p.FreeData(rec.FirstDataPage); err != nil {
		return err
	}
	return s.p.RemoveRecord(loc)
}

func (s *Store) List() ([]FileInfo, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	recs, err := s.p.ListRecords()
	if err != nil {
		return nil, err
	}
	out := make([]FileInfo, 0, len(recs))
	for _, r := range recs {
		out = append(out, recordToInfo(r))
	}
	return out, nil
}

func recordToInfo(r pager.Record) FileInfo {
	return FileInfo{
		ID:        r.ID,
		Name:      r.Name,
		Size:      r.Size,
		CreatedAt: time.Unix(r.Ctime, 0),
	}
}
