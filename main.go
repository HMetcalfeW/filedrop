// Command filedrop serves the files of one directory over HTTP.
package main

import (
	"flag"
	"log"
	"net/http"
	"time"

	"example.com/filedrop/internal/files"
)

func main() {
	addr := flag.String("addr", ":8080", "address to listen on")
	dir := flag.String("dir", "./public", "directory to serve")
	flag.Parse()

	mux := http.NewServeMux()
	mux.Handle("GET /file", files.Serve(*dir))

	srv := &http.Server{Addr: *addr, Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(srv.ListenAndServe())
}
