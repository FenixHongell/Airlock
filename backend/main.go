package main

import (
	"log"
	"net/http"
)

const port = ":8080"

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte("Hello, World!"))
	})
	log.Println("listening on " + port)
	log.Fatal(http.ListenAndServe(port, mux))
}
