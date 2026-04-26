package pager

import (
	"bytes"
	"crypto/rand"
	"path/filepath"
	"testing"
	"time"
)

func newTestPager(t *testing.T) *Pager {
	t.Helper()
	path := filepath.Join(t.TempDir(), "test.db")
	p, err := Open(path)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	t.Cleanup(func() { p.Close() })
	return p
}

func TestSuperblockRoundtrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	p, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	if p.sb.pageCount != 1 {
		t.Fatalf("pageCount=%d", p.sb.pageCount)
	}
	if err := p.Close(); err != nil {
		t.Fatal(err)
	}

	p2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer p2.Close()
	if p2.sb.pageCount != 1 || p2.sb.nextID != 1 {
		t.Fatalf("got %+v", p2.sb)
	}
}

func TestDataChainRoundtrip(t *testing.T) {
	p := newTestPager(t)

	for _, n := range []int{0, 1, 100, DataPayloadMax, DataPayloadMax + 1, 5 * DataPayloadMax, 50_000} {
		buf := make([]byte, n)
		if _, err := rand.Read(buf); err != nil {
			t.Fatal(err)
		}
		first, err := p.WriteData(buf)
		if err != nil {
			t.Fatal(err)
		}
		var out bytes.Buffer
		if err := p.ReadData(first, &out); err != nil {
			t.Fatal(err)
		}
		if !bytes.Equal(buf, out.Bytes()) {
			t.Fatalf("size %d: roundtrip mismatch", n)
		}
	}
}

func TestMetaCRUD(t *testing.T) {
	p := newTestPager(t)

	for i := 0; i < 60; i++ {
		err := p.AddRecord(Record{
			ID:    uint64(i + 1),
			Size:  uint64(i),
			Ctime: time.Now().Unix(),
			Name:  "file_" + string(rune('a'+i%26)) + string(rune('0'+i/10)),
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	recs, err := p.ListRecords()
	if err != nil {
		t.Fatal(err)
	}
	if len(recs) != 60 {
		t.Fatalf("got %d records", len(recs))
	}

	rec, loc, ok, err := p.FindByName("file_a0")
	if err != nil || !ok {
		t.Fatalf("find: ok=%v err=%v", ok, err)
	}
	if rec.ID != 1 {
		t.Fatalf("got id %d", rec.ID)
	}
	if err := p.RemoveRecord(loc); err != nil {
		t.Fatal(err)
	}

	_, _, ok, _ = p.FindByName("file_a0")
	if ok {
		t.Fatal("removed record still found")
	}

	recs, _ = p.ListRecords()
	if len(recs) != 59 {
		t.Fatalf("after remove got %d", len(recs))
	}
}

func TestFreeListReuse(t *testing.T) {
	p := newTestPager(t)
	a, err := p.allocate()
	if err != nil {
		t.Fatal(err)
	}
	b, err := p.allocate()
	if err != nil {
		t.Fatal(err)
	}
	if err := p.freePage(b); err != nil {
		t.Fatal(err)
	}
	c, err := p.allocate()
	if err != nil {
		t.Fatal(err)
	}
	if c != b {
		t.Fatalf("expected reuse of %d, got %d (a=%d)", b, c, a)
	}
}

func TestDeleteReusesDataPages(t *testing.T) {
	p := newTestPager(t)
	bigData := make([]byte, 5*DataPayloadMax)
	if _, err := rand.Read(bigData); err != nil {
		t.Fatal(err)
	}

	first, err := p.WriteData(bigData)
	if err != nil {
		t.Fatal(err)
	}
	beforeFree := p.sb.pageCount
	if err := p.FreeData(first); err != nil {
		t.Fatal(err)
	}
	if _, err := p.WriteData(bigData); err != nil {
		t.Fatal(err)
	}
	if p.sb.pageCount != beforeFree {
		t.Fatalf("pageCount grew from %d to %d after free+rewrite", beforeFree, p.sb.pageCount)
	}
}

func TestWriteStream(t *testing.T) {
	p := newTestPager(t)
	src := make([]byte, 4*DataPayloadMax+123)
	if _, err := rand.Read(src); err != nil {
		t.Fatal(err)
	}
	first, total, err := p.WriteStream(bytes.NewReader(src))
	if err != nil {
		t.Fatal(err)
	}
	if total != uint64(len(src)) {
		t.Fatalf("total=%d want %d", total, len(src))
	}
	var out bytes.Buffer
	if err := p.ReadData(first, &out); err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(src, out.Bytes()) {
		t.Fatal("stream roundtrip mismatch")
	}
}

func TestPersistAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "test.db")
	p, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	first, err := p.WriteData([]byte("bonjour"))
	if err != nil {
		t.Fatal(err)
	}
	if err := p.AddRecord(Record{ID: 42, Size: 7, Name: "hi.txt", FirstDataPage: first}); err != nil {
		t.Fatal(err)
	}
	p.Close()

	p2, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer p2.Close()
	rec, _, ok, _ := p2.FindByName("hi.txt")
	if !ok || rec.ID != 42 {
		t.Fatalf("rec=%+v ok=%v", rec, ok)
	}
	var out bytes.Buffer
	p2.ReadData(rec.FirstDataPage, &out)
	if out.String() != "bonjour" {
		t.Fatalf("got %q", out.String())
	}
}
