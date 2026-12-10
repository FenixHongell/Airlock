package release

import "path/filepath"

// CurrentPath returns the path of the file that names the live release.
func CurrentPath(root string) string {
	return filepath.Join(root, CurrentFile)
}

// Dir returns the folder holding one release. version must already be validated.
func Dir(root string, version string) string {
	return filepath.Join(root, version)
}

// ManifestPath returns the path of a release's manifest. version must already be validated.
func ManifestPath(root string, version string) string {
	return filepath.Join(Dir(root, version), ManifestFile)
}

// FirmwarePath returns the path of a firmware image. version must already be validated.
func FirmwarePath(root string, version string) string {
	return filepath.Join(Dir(root, version), FirmwareFile)
}
