package sidestep

import (
	"fmt"
	"math"
	"time"
)

// FormatDuration prints 340ms, 4.2s or 2m 5s.
func FormatDuration(duration time.Duration) string {
	ms := float64(duration) / float64(time.Millisecond)
	if ms < 1000 {
		return fmt.Sprintf("%dms", int(math.Round(ms)))
	}
	seconds := ms / 1000
	if seconds < 60 {
		return fmt.Sprintf("%.1fs", seconds)
	}
	rounded := int(math.Round(seconds))
	return fmt.Sprintf("%dm %ds", rounded/60, rounded%60)
}
