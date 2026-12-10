package release

import (
	"encoding/json"
	"fmt"
	"os"
)

func readJSON[T any](path string) (T, error) {
	var v T
	data, err := os.ReadFile(path)
	if err != nil {
		return v, fmt.Errorf("reading %s: %w", path, err)
	}
	if err := json.Unmarshal(data, &v); err != nil {
		return v, fmt.Errorf("parsing %s: %w", path, err)
	}
	return v, nil
}

// LoadCurrent reads the file that names the live release.
func LoadCurrent(root string) (Current, error) {
	return readJSON[Current](CurrentPath(root))
}

// LoadManifest reads the manifest of one release. version must already be validated.
// It returns an error if the manifest's version doesn't match the folder it was loaded from.
func LoadManifest(root string, version string) (Manifest, error) {
	path := ManifestPath(root, version)
	manifest, err := readJSON[Manifest](path)
	if err != nil {
		return Manifest{}, err
	}
	if manifest.Version != version {
		return Manifest{}, fmt.Errorf("manifest %s has version %q, want %q", path, manifest.Version, version)
	}
	return manifest, nil
}
