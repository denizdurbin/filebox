package main

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"
)

const dbPath = "filebox.db"

type fileInfo struct {
	ID        uint64    `json:"id"`
	Name      string    `json:"name"`
	Size      uint64    `json:"size"`
	CreatedAt time.Time `json:"created_at"`
}

func recordToInfo(r metaRecord) fileInfo {
	return fileInfo{
		ID:        r.id,
		Name:      r.name,
		Size:      r.size,
		CreatedAt: time.Unix(r.ctime, 0),
	}
}

var (
	mu  sync.Mutex
	pgr *pager
)

func main() {
	p, err := openPager(dbPath)
	if err != nil {
		log.Fatal("openPager: ", err)
	}
	defer p.Close()
	pgr = p

	http.HandleFunc("/ping", ping)
	http.HandleFunc("/files", filesIndex)
	http.HandleFunc("/files/", fileByName)

	addr := ":8080"
	log.Println("listening on", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}

func ping(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "pong")
}

func filesIndex(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		recs, err := pgr.listRecords()
		mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		out := make([]fileInfo, 0, len(recs))
		for _, rec := range recs {
			out = append(out, recordToInfo(rec))
		}
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(out)
	case http.MethodPost:
		uploadFile(w, r)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}

func uploadFile(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseMultipartForm(32 << 20); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	f, hdr, err := r.FormFile("file")
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	defer f.Close()

	if len(hdr.Filename) == 0 || len(hdr.Filename) > maxNameLen {
		http.Error(w, "bad filename", http.StatusBadRequest)
		return
	}

	data, err := io.ReadAll(f)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	mu.Lock()
	defer mu.Unlock()

	if _, _, exists, err := pgr.findRecordByName(hdr.Filename); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	} else if exists {
		http.Error(w, "file already exists", http.StatusConflict)
		return
	}

	first, err := pgr.writeDataChain(data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	rec := metaRecord{
		id:            pgr.sb.nextID,
		size:          uint64(len(data)),
		ctime:         time.Now().Unix(),
		firstDataPage: first,
		name:          hdr.Filename,
	}
	pgr.sb.nextID++
	if err := pgr.writeSuperblock(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	if err := pgr.addRecord(rec); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(recordToInfo(rec))
}

func fileByName(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/files/")
	if name == "" {
		http.Error(w, "missing file name", http.StatusBadRequest)
		return
	}

	switch r.Method {
	case http.MethodGet:
		mu.Lock()
		defer mu.Unlock()
		rec, _, ok, err := pgr.findRecordByName(name)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, rec.name))
		w.Header().Set("Content-Length", fmt.Sprintf("%d", rec.size))
		if err := pgr.readDataChain(rec.firstDataPage, w); err != nil {
			log.Println("readDataChain:", err)
		}
	case http.MethodDelete:
		mu.Lock()
		rec, loc, ok, err := pgr.findRecordByName(name)
		if err != nil {
			mu.Unlock()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if !ok {
			mu.Unlock()
			http.NotFound(w, r)
			return
		}
		if err := pgr.freeDataChain(rec.firstDataPage); err != nil {
			mu.Unlock()
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		err = pgr.removeRecord(loc)
		mu.Unlock()
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
	}
}
