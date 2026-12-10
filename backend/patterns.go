package main

import "regexp"

var deviceIDPattern = regexp.MustCompile(`^[0-9a-f]{12}$`)
