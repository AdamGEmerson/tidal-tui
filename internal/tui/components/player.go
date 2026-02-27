package components

import (
	"fmt"
	"strings"

	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
)

type PlayerState struct {
	Track    *mopidy.Track
	State    string // "playing", "paused", "stopped"
	Position int    // milliseconds
	Volume   int
	Muted    bool
}

func RenderPlayerBar(ps PlayerState, width int) string {
	if width < 20 {
		return ""
	}

	stateIcon := "■"
	switch ps.State {
	case "playing":
		stateIcon = "▶"
	case "paused":
		stateIcon = "⏸"
	}

	trackInfo := "No track"
	if ps.Track != nil {
		trackInfo = fmt.Sprintf("%s %s - %s",
			stateIcon,
			styles.TrackTitleStyle.Render(ps.Track.Name),
			styles.TrackArtistStyle.Render(ps.Track.ArtistNames()),
		)
	}

	posStr := formatDuration(ps.Position)
	durStr := "0:00"
	progress := 0.0
	if ps.Track != nil && ps.Track.Length > 0 {
		durStr = formatDuration(ps.Track.Length)
		progress = float64(ps.Position) / float64(ps.Track.Length)
		if progress > 1 {
			progress = 1
		}
	}
	timeStr := styles.DimStyle.Render(fmt.Sprintf("%s / %s", posStr, durStr))

	volIcon := "🔊"
	if ps.Muted {
		volIcon = "🔇"
	}
	volStr := styles.VolumeStyle.Render(fmt.Sprintf("%s %d%%", volIcon, ps.Volume))

	rightSide := fmt.Sprintf("  %s  %s", timeStr, volStr)
	rightWidth := lipgloss.Width(rightSide)
	leftWidth := width - rightWidth - 2
	if leftWidth < 10 {
		leftWidth = 10
	}

	trackLine := lipgloss.NewStyle().Width(leftWidth).Render(trackInfo) + rightSide

	barWidth := width - 4
	if barWidth < 10 {
		barWidth = 10
	}
	progressBar := renderProgressBar(progress, barWidth)

	content := trackLine + "\n" + progressBar

	return styles.PlayerBarStyle.Width(width).Render(content)
}

func renderProgressBar(progress float64, width int) string {
	filled := int(float64(width) * progress)
	if filled > width {
		filled = width
	}
	empty := width - filled

	filledStr := lipgloss.NewStyle().Foreground(styles.AccentColor).Render(strings.Repeat("━", filled))
	emptyStr := lipgloss.NewStyle().Foreground(styles.ProgressEmpty).Render(strings.Repeat("─", empty))

	return "  " + filledStr + emptyStr
}

func formatDuration(ms int) string {
	totalSec := ms / 1000
	min := totalSec / 60
	sec := totalSec % 60
	return fmt.Sprintf("%d:%02d", min, sec)
}
