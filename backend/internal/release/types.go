package release

import "time"

type Manifest struct {
	Version     string    `json:"version"`
	Size        int64     `json:"size"`
	SHA256      string    `json:"sha256"`
	Hardware    string    `json:"hardware"`
	PublishedAt time.Time `json:"published_at"`
}

type Current struct {
	Version string `json:"version"`
}
