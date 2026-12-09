package main

import "net/http"

func (s *server) routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /v1/devices/{deviceId}/update", s.handleUpdate)
	mux.HandleFunc("GET /v1/firmware/{version}", s.handleFirmware)
	return mux
}
