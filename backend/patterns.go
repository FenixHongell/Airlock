package main

import "regexp"

var deviceIDPattern = regexp.MustCompile(`^[0-9a-f]{12}$`)
var versionPattern = regexp.MustCompile(`^(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})\.(0|[1-9][0-9]{0,3})$`)
var hardwarePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,31}$`)
