package main

import "testing"

func TestFormatBytes(t *testing.T) {
	tests := map[int64]string{500: "500 B", 2048: "2.00 KiB", 2 << 20: "2.00 MiB", -(3 << 20): "-3.00 MiB"}
	for value, expected := range tests {
		if actual := formatBytes(value); actual != expected {
			t.Fatalf("formatBytes(%d) = %q, want %q", value, actual, expected)
		}
	}
}
