package sidestep

import (
	"testing"
	"time"
)

func TestFormatDuration(t *testing.T) {
	cases := map[time.Duration]string{
		340 * time.Millisecond:  "340ms",
		999 * time.Millisecond:  "999ms",
		4200 * time.Millisecond: "4.2s",
		125 * time.Second:       "2m 5s",
		// 119.6s rounds to 120s, which must read as 2m 0s rather than 1m 60s.
		119600 * time.Millisecond: "2m 0s",
	}
	for duration, expected := range cases {
		if got := FormatDuration(duration); got != expected {
			t.Errorf("FormatDuration(%v) = %q, want %q", duration, got, expected)
		}
	}
}
