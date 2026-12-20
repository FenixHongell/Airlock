package release

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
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

// writeJSONAtomic writes v as JSON to path so that readers see either the
// old file or the new one, never a partly written file.
func writeJSONAtomic(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("encoding %s: %w", path, err)
	}
	data = append(data, '\n')

	f, err := os.CreateTemp(filepath.Dir(path), ".tmp-*")
	if err != nil {
		return fmt.Errorf("creating temp file for %s: %w", path, err)
	}

	ok := false
	defer func() {
		if !ok {
			f.Close()
			os.Remove(f.Name())
		}
	}()

	if _, err := f.Write(data); err != nil {
		return fmt.Errorf("writing %s: %w", f.Name(), err)
	}
	if err := f.Chmod(0o644); err != nil {
		return fmt.Errorf("setting permissions on %s: %w", f.Name(), err)
	}
	if err := f.Sync(); err != nil {
		return fmt.Errorf("syncing %s: %w", f.Name(), err)
	}
	if err := f.Close(); err != nil {
		return fmt.Errorf("closing %s: %w", f.Name(), err)
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return fmt.Errorf("renaming %s to %s: %w", f.Name(), path, err)
	}

	ok = true
	return nil
}

// copyAndHash copies the file at src to a new file at dst and returns the
// number of bytes copied and their SHA-256 as lowercase hex.
func copyAndHash(src string, dst string) (int64, string, error) {
	in, err := os.Open(src)
	if err != nil {
		return 0, "", fmt.Errorf("opening %s: %w", src, err)
	}
	defer in.Close()

	out, err := os.Create(dst)
	if err != nil {
		return 0, "", fmt.Errorf("creating %s: %w", dst, err)
	}
	defer out.Close()

	h := sha256.New()
	n, err := io.Copy(io.MultiWriter(out, h), in)
	if err != nil {
		return 0, "", fmt.Errorf("copying %s: %w", src, err)
	}
	if err := out.Sync(); err != nil {
		return 0, "", fmt.Errorf("syncing %s: %w", dst, err)
	}
	if err := out.Close(); err != nil {
		return 0, "", fmt.Errorf("closing %s: %w", dst, err)
	}

	return n, hex.EncodeToString(h.Sum(nil)), nil
}
