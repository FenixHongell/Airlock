package release

type Manifest struct {
	Version  string `json:"version"`
	Size     int64  `json:"size"`
	SHA256   string `json:"sha256"`
	Hardware string `json:"hardware"`
}

type Current struct {
	Version string `json:"version"`
}
