package main

import (
	"strings"
	"testing"
)

func TestDevicePattern(t *testing.T) {
	tests := []struct {
		input string
		want  bool
	}{
		{"a1b2c3d4e5f6", true},
		{"A1B2C3D4E5F6", false},
		{"a1b2c3d4e5f", false},
		{"a1b2c3d4e5f6a", false},
		{"a1:b2:c3:d4:e5:f6", false},
	}
	for _, tc := range tests {
		got := deviceIDPattern.MatchString(tc.input)
		if got != tc.want {
			t.Errorf("deviceIDPattern.MatchString(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}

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
		got := versionPattern.MatchString(tc.input)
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
		got := hardwarePattern.MatchString(tc.input)
		if got != tc.want {
			t.Errorf("hardwarePattern.MatchString(%q) = %v, want %v", tc.input, got, tc.want)
		}
	}
}
