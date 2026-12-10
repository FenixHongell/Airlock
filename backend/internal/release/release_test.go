package release

import (
	"strings"
	"testing"
)

func TestVersionPattern(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"0.0.0", true},
		{"9999.9999.9999", true},
		{"10000.0.0", false},
		{"1.2", false},
		{"0.1.1\n", false},
	}

	for _, tc := range tests {
		got := VersionPattern.MatchString(tc.input)
		if got != tc.want {
			t.Errorf("versionPattern.MatchString(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

func TestHardwarePattern(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"esp32s3-devkitc-1", true},
		{"ESP32S3", false},
		{"-esp32s3", false},
		{strings.Repeat("a", 32), true},
		{strings.Repeat("a", 33), false},
	}

	for _, tc := range tests {
		got := HardwarePattern.MatchString(tc.input)
		if got != tc.want {
			t.Errorf("hardwarePattern.MatchString(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}
