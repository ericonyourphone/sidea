//go:build demo

package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/lipgloss"
	"github.com/ericonyourphone/sidea/demo"
)

// The frames `sidea demo snapshot` prints fit each layout. Run with -v to
// read them.
func TestDemoSnapshots(t *testing.T) {
	const height = 30
	for _, tt := range []struct {
		width int
		query string
	}{{60, ""}, {100, ""}, {140, ""}, {140, "Pink Floyd"}} {
		out := DemoPreview(demo.NewDemoSource(), tt.width, height, tt.query)
		t.Logf("width %d, search %q\n%s", tt.width, tt.query, out)
		lines := strings.Split(out, "\n")
		if len(lines) != height {
			t.Errorf("width %d, search %q: %d rows, want %d", tt.width, tt.query, len(lines), height)
		}
		for i, line := range lines {
			if got := lipgloss.Width(line); got != tt.width {
				t.Errorf("width %d, search %q: row %d is %d wide", tt.width, tt.query, i, got)
			}
		}
		if !strings.Contains(out, "NOW PLAYING") || !strings.Contains(out, "volume") {
			t.Errorf("width %d, search %q: player is missing", tt.width, tt.query)
		}
	}
}
