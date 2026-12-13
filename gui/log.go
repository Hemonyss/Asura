package gui

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"
)

const logLimit = 500

// Log is the shared output pane. Safe for concurrent use.
type Log struct {
	mu    sync.Mutex
	lines []string
	grid  *widget.TextGrid
}

// NewLog returns an empty pane.
func NewLog() *Log {
	return &Log{grid: widget.NewTextGrid()}
}

// View returns the scrollable pane.
func (l *Log) View() fyne.CanvasObject {
	return container.NewVScroll(l.grid)
}

// Printf appends a timestamped line.
func (l *Log) Printf(format string, args ...any) {
	line := time.Now().Format("15:04:05") + "  " + fmt.Sprintf(format, args...)

	fyne.Do(func() {
		l.mu.Lock()
		l.lines = append(l.lines, line)
		if len(l.lines) > logLimit {
			l.lines = l.lines[len(l.lines)-logLimit:]
		}
		text := strings.Join(l.lines, "\n")
		l.mu.Unlock()

		l.grid.SetText(text)
	})
}
