package release

import "fmt"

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
