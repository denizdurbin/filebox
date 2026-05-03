package main

import (
	"embed"
	"flag"
	"io/fs"
	"log"
	"net/http"

	"filebox/server"
	"filebox/store"
)

//go:embed all:web/dist
var distFS embed.FS

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dbPath := flag.String("db", "filebox.db", "database file")
	flag.Parse()

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatal("store.Open: ", err)
	}
	defer st.Close()

	sub, err := fs.Sub(distFS, "web/dist")
	if err != nil {
		log.Fatal("embed: ", err)
	}

	srv := server.New(st, http.FileServer(http.FS(sub)))
	log.Println("listening on", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv.Routes()))
}
