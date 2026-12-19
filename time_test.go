package cwa

import (
	"testing"
	"time"
)

func TestTaipei(t *testing.T) {
	t.Parallel()

	_, offset := time.Date(2024, 7, 1, 0, 0, 0, 0, Taipei).Zone()
	if offset != 8*60*60 {
		t.Errorf("Taipei offset = %d, want %d", offset, 8*60*60)
	}
	if got := Taipei.String(); got != "Asia/Taipei" {
		t.Errorf("Taipei.String() = %q, want %q", got, "Asia/Taipei")
	}
}

func TestParseTime(t *testing.T) {
	t.Parallel()

	tests := []struct {
		in   string
		want time.Time
	}{
		{"2024-01-02T15:04:05+08:00", time.Date(2024, 1, 2, 15, 4, 5, 0, Taipei)},
		{"2024-01-02T07:04:05Z", time.Date(2024, 1, 2, 15, 4, 5, 0, Taipei)},
		{"2024-01-02 15:04:05", time.Date(2024, 1, 2, 15, 4, 5, 0, Taipei)},
		{"2024-01-02T15:04:05", time.Date(2024, 1, 2, 15, 4, 5, 0, Taipei)},
		{"2024-01-02 15:04", time.Date(2024, 1, 2, 15, 4, 0, 0, Taipei)},
		{"2024-01-02", time.Date(2024, 1, 2, 0, 0, 0, 0, Taipei)},
	}
	for _, tc := range tests {
		t.Run(tc.in, func(t *testing.T) {
			t.Parallel()
			got, err := ParseTime(tc.in)
			if err != nil {
				t.Fatalf("ParseTime(%q) error: %v", tc.in, err)
			}
			if !got.Equal(tc.want) {
				t.Errorf("ParseTime(%q) = %v, want %v", tc.in, got, tc.want)
			}
			if got.Location() != Taipei {
				t.Errorf("ParseTime(%q) location = %v, want Taipei", tc.in, got.Location())
			}
		})
	}
}

func TestParseTime_invalid(t *testing.T) {
	t.Parallel()

	for _, in := range []string{"", "not a time", "2024/01/02", "2024-13-01"} {
		if _, err := ParseTime(in); err == nil {
			t.Errorf("ParseTime(%q) expected error", in)
		}
	}
}
