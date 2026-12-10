package main

import "testing"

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
