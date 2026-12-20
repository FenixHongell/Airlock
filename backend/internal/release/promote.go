package release

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"time"
)

func Promote(root string, version string) error {
	if !VersionPattern.MatchString(version) {
		return fmt.Errorf("invalid version %q", version)
	}

	_, err := LoadManifest(root, version)
	if err != nil {
		return fmt.Errorf("cannot promote %s: %w", version, err)
	}

	return writeJSONAtomic(CurrentPath(root), Current{Version: version})
}

// Publish makes a new release available without making it live. It copies the
// firmware image at binPath into a new release folder and writes its manifest.
// The folder appears complete in one step, or not at all. Publishing a version
// that already exists is an error, because releases never change.
func Publish(root string, binPath string, version string, hardware string) (Manifest, error) {
	if !VersionPattern.MatchString(version) {
		return Manifest{}, fmt.Errorf("invalid version %q", version)
	}
	if !HardwarePattern.MatchString(hardware) {
		return Manifest{}, fmt.Errorf("invalid hardware %q", hardware)
	}

	dest := Dir(root, version)
	if _, err := os.Stat(dest); err == nil {
		return Manifest{}, fmt.Errorf("release %s already exists", version)
	} else if !errors.Is(err, fs.ErrNotExist) {
		return Manifest{}, fmt.Errorf("checking %s: %w", dest, err)
	}

	tmp, err := os.MkdirTemp(root, ".tmp-")
	if err != nil {
		return Manifest{}, fmt.Errorf("creating temp folder in %s: %w", root, err)
	}
	ok := false
	defer func() {
		if !ok {
			os.RemoveAll(tmp)
		}
	}()

	size, sum, err := copyAndHash(binPath, filepath.Join(tmp, FirmwareFile))
	if err != nil {
		return Manifest{}, err
	}
	if size == 0 {
		return Manifest{}, fmt.Errorf("%s is empty", binPath)
	}

	m := Manifest{
		Version:     version,
		Size:        size,
		SHA256:      sum,
		Hardware:    hardware,
		PublishedAt: time.Now().UTC(),
	}
	if err := writeJSONAtomic(filepath.Join(tmp, ManifestFile), m); err != nil {
		return Manifest{}, err
	}

	if err := os.Chmod(tmp, 0o755); err != nil {
		return Manifest{}, fmt.Errorf("setting permissions on %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, dest); err != nil {
		return Manifest{}, fmt.Errorf("moving release %s into place: %w", version, err)
	}

	ok = true
	return m, nil
}
