package release

import "regexp"

var VersionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})$`)
var HardwarePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
