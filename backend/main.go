package main

import (
	"flag"
	"log"
	"net/http"
	"time"
)

type server struct {
	releasesDir      string
	versionManifest  string
	firmwareFileName string
}

func main() {

	addr := flag.String("addr", ":8070", "address to listen on")
	certFile := flag.String("cert", "server.crt", "path to the TLS certificate")
	keyFile := flag.String("key", "keys/server.key", "path to the TLS private key")
	releasesDir := flag.String("releases", "releases", "folder containing release folders and current version manifest")
	versionManifest := flag.String("versionManifest", "current.json", "file name of the current version manifest")
	firmwareFileName := flag.String("firmwareFileName", "firmware.bin", "file name of the firmware bin file")
	flag.Parse()

	s := &server{releasesDir: *releasesDir, versionManifest: *versionManifest, firmwareFileName: *firmwareFileName}

	mux := s.routes()
	srv := &http.Server{
		Addr:              *addr,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("listening on " + *addr)
	log.Fatal(srv.ListenAndServeTLS(*certFile, *keyFile))
}
