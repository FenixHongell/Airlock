package main

import (
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path/filepath"
)

type currentRelease struct {
	Version string `json:"version"`
}

type updateResponse struct {
	Version  string `json:"version"`
	URL      string `json:"url"`
	Size     int64  `json:"size"`
	SHA256   string `json:"sha256"`
	Hardware string `json:"hardware"`
}

type releaseManifest struct {
	Version  string `json:"version"`
	Size     int64  `json:"size"`
	SHA256   string `json:"sha256"`
	Hardware string `json:"hardware"`
}

func (s *server) handleUpdate(w http.ResponseWriter, r *http.Request) {
	deviceID := r.PathValue("deviceId")

	if !deviceIDPattern.MatchString(deviceID) {
		http.Error(w, "invalid device id", http.StatusBadRequest)
		return
	}

	q := r.URL.Query()
	currentDeviceVersion := q.Get("current")
	hardware := q.Get("hardware")

	if !versionPattern.MatchString(currentDeviceVersion) || !hardwarePattern.MatchString(hardware) {
		http.Error(w, "invalid query parameters", http.StatusBadRequest)
		return
	}

	current, err := readJSON[currentRelease](filepath.Join(s.releasesDir, s.versionManifest))
	if err != nil {
		log.Printf("loading current release: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if current.Version == currentDeviceVersion {
		w.WriteHeader(http.StatusNoContent)
		return
	}

	manifest, err := readJSON[releaseManifest](filepath.Join(s.releasesDir, current.Version, "manifest.json"))

	if err != nil {
		log.Printf("loading manifest for %s: %v", err, current.Version)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if manifest.Version != current.Version {
		log.Printf("current release %q does not match manifest version %q", current.Version, manifest.Version)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	if manifest.Hardware != hardware {
		log.Printf("device %q reports hardware %q, current release is for %q", deviceID, hardware, manifest.Hardware)
		w.WriteHeader(http.StatusNoContent)
		return
	}

	resp := updateResponse{
		Version:  manifest.Version,
		URL:      "/v1/firmware/" + manifest.Version,
		Size:     manifest.Size,
		SHA256:   manifest.SHA256,
		Hardware: manifest.Hardware,
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Cache-Control", "no-store")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		log.Printf("writing update response: %v", err)
	}

}

func (s *server) handleFirmware(w http.ResponseWriter, r *http.Request) {
	version := r.PathValue("version")

	if !versionPattern.MatchString(version) {
		http.Error(w, "invalid version", http.StatusBadRequest)
		return
	}

	path := filepath.Join(s.releasesDir, version, s.firmwareFileName)

	f, err := os.Open(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			http.Error(w, "firmware not found", http.StatusNotFound)
			return
		}

		log.Printf("opening firmware file: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		log.Printf("getting firmware file info: %v", err)
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	http.ServeContent(w, r, s.firmwareFileName, info.ModTime(), f)
}
