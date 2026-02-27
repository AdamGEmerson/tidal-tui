package components

import (
	"strings"

	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
)

type HelpEntry struct {
	Key  string
	Desc string
}

var GlobalHelp = []HelpEntry{
	{"space", "play/pause"},
	{"n/p", "next/prev track"},
	{"+/-", "volume up/down"},
	{"m", "mute toggle"},
	{"l/→  h/←", "seek ±10s"},
	{"1-5", "switch tabs"},
	{"tab", "cycle tabs"},
	{"/", "search"},
	{"?", "toggle help"},
	{"q", "quit"},
}

var BrowseHelp = []HelpEntry{
	{"enter", "open/play"},
	{"backspace", "go back"},
	{"j/k", "navigate"},
}

var QueueHelp = []HelpEntry{
	{"d", "remove track"},
	{"c", "clear queue"},
	{"s", "shuffle"},
	{"J/K", "move track"},
	{"enter", "play track"},
}

var SearchHelp = []HelpEntry{
	{"enter", "play/open"},
	{"esc", "clear search"},
	{"tab", "switch section"},
}

func RenderHelp(sections [][]HelpEntry, width int) string {
	overlayWidth := 60
	if width-4 < overlayWidth {
		overlayWidth = width - 4
	}

	overlay := lipgloss.NewStyle().
		Border(lipgloss.RoundedBorder()).
		BorderForeground(styles.AccentColor).
		Padding(1, 2).
		Width(overlayWidth)

	var b strings.Builder
	b.WriteString(styles.NowPlayingTitleStyle.Render("Keyboard Shortcuts"))
	b.WriteString("\n\n")

	for si, section := range sections {
		for _, entry := range section {
			key := styles.HelpKeyStyle.Render(padRight(entry.Key, 12))
			desc := styles.HelpDescStyle.Render(entry.Desc)
			b.WriteString("  " + key + " " + desc + "\n")
		}
		if si < len(sections)-1 {
			b.WriteString("\n")
		}
	}

	return overlay.Render(b.String())
}

func padRight(s string, n int) string {
	if len(s) >= n {
		return s
	}
	return s + strings.Repeat(" ", n-len(s))
}
