package ui

import (
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"
)

type clock struct{ now time.Time }

func (c *clock) advance(duration time.Duration) { c.now = c.now.Add(duration) }

func newTestBar() (*ProgressBar, *[]string, *clock) {
	writes := &[]string{}
	fake := &clock{now: time.Unix(0, 0)}
	bar := NewProgressBar(func(text string) { *writes = append(*writes, text) }, func() time.Time { return fake.now })
	return bar, writes, fake
}

func TestProgressBarDrawsPercentAndCounts(t *testing.T) {
	bar, writes, _ := newTestBar()

	bar.Update(42, 100)

	if len(*writes) != 1 || !strings.HasSuffix(ansi.Strip((*writes)[0]), " 42% (42/100 files)") {
		t.Errorf("writes %q", *writes)
	}
	if !strings.HasPrefix((*writes)[0], clearLine) {
		t.Error("the bar does not clear the line first")
	}
}

func TestProgressBarThrottlesRedraws(t *testing.T) {
	bar, writes, fake := newTestBar()

	bar.Update(1, 100)
	fake.advance(10 * time.Millisecond)
	bar.Update(2, 100)
	fake.advance(redrawEvery)
	bar.Update(3, 100)

	if len(*writes) != 2 {
		t.Errorf("writes %q", *writes)
	}
}

func TestProgressBarClearsWhenTheCopyCompletes(t *testing.T) {
	bar, writes, _ := newTestBar()

	bar.Update(1, 2)
	bar.Update(2, 2)

	if (*writes)[len(*writes)-1] != clearLine {
		t.Errorf("writes %q", *writes)
	}
}

func TestProgressBarDrawsNothingWithoutFiles(t *testing.T) {
	bar, writes, _ := newTestBar()

	bar.Update(0, 0)
	bar.Clear()

	if len(*writes) != 0 {
		t.Errorf("writes %q", *writes)
	}
}
