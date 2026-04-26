package main

import (
	"flag"
	"log"
	"net/http"

	"filebox/server"
	"filebox/store"
)

func main() {
	addr := flag.String("addr", ":8080", "listen address")
	dbPath := flag.String("db", "filebox.db", "database file")
	flag.Parse()

	st, err := store.Open(*dbPath)
	if err != nil {
		log.Fatal("store.Open: ", err)
	}
	defer st.Close()

	srv := server.New(st)
	log.Println("listening on", *addr)
	log.Fatal(http.ListenAndServe(*addr, srv.Routes()))
}
