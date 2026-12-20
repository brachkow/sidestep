package ui

import (
	"fmt"
	"math"
	"time"

	"charm.land/bubbles/v2/progress"
)

const (
	barWidth      = 20
	redrawEvery   = 80 * time.Millisecond
	clearLine     = "\r\x1b[2K"
	fullCharacter = '█'
	emptyFill     = '░'
)

// ProgressBar draws one self-erasing line, for output that is not a Bubble Tea program.
type ProgressBar struct {
	write   func(text string)
	now     func() time.Time
	bar     progress.Model
	lastAt  time.Time
	drawn   bool
	started bool
}

// NewProgressBar draws through write. now is injectable so tests control the redraw throttle.
func NewProgressBar(write func(text string), now func() time.Time) *ProgressBar {
	if now == nil {
		now = time.Now
	}
	bar := progress.New(
		progress.WithWidth(barWidth),
		progress.WithoutPercentage(),
		progress.WithFillCharacters(fullCharacter, emptyFill),
		progress.WithDefaultBlend(),
	)
	return &ProgressBar{write: write, now: now, bar: bar}
}

// Update redraws at most every 80ms and erases the line once the copy completes.
func (p *ProgressBar) Update(copied, total int) {
	if total == 0 || copied >= total {
		p.Clear()
		return
	}
	time := p.now()
	if p.started && time.Sub(p.lastAt) < redrawEvery {
		return
	}
	p.started = true
	p.lastAt = time
	ratio := float64(copied) / float64(total)
	percent := int(math.Floor(ratio * 100))
	p.write(fmt.Sprintf("%s%s %d%% (%d/%d files)", clearLine, p.bar.ViewAs(ratio), percent, copied, total))
	p.drawn = true
}

// Clear erases a drawn bar and does nothing otherwise.
func (p *ProgressBar) Clear() {
	if !p.drawn {
		return
	}
	p.write(clearLine)
	p.drawn = false
}
