package views

import (
	"fmt"
	"strings"

	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
)

type NowPlayingModel struct {
	Track    *mopidy.Track
	State    string
	Position int
	Width    int
	Height   int
}

func NewNowPlaying() NowPlayingModel {
	return NowPlayingModel{
		State: "stopped",
	}
}

func (m *NowPlayingModel) SetSize(w, h int) {
	m.Width = w
	m.Height = h
}

func (m NowPlayingModel) View() string {
	if m.Track == nil {
		empty := lipgloss.NewStyle().
			Width(m.Width).
			Height(m.Height).
			Align(lipgloss.Center, lipgloss.Center)
		return empty.Render(styles.DimStyle.Render("No track playing\n\nBrowse or search for music to get started"))
	}

	var b strings.Builder

	stateIcon := "■ Stopped"
	switch m.State {
	case "playing":
		stateIcon = "▶ Playing"
	case "paused":
		stateIcon = "⏸ Paused"
	}

	title := styles.NowPlayingTitleStyle.Render(m.Track.Name)
	artist := styles.NowPlayingArtistStyle.Render(m.Track.ArtistNames())
	album := styles.NowPlayingAlbumStyle.Render(m.Track.AlbumName())

	posStr := formatViewDuration(m.Position)
	durStr := formatViewDuration(m.Track.Length)
	timeInfo := styles.DimStyle.Render(fmt.Sprintf("%s / %s", posStr, durStr))

	stateStyle := lipgloss.NewStyle().Foreground(styles.AccentColor)
	if m.State == "paused" {
		stateStyle = lipgloss.NewStyle().Foreground(styles.SecondaryColor)
	} else if m.State == "stopped" {
		stateStyle = lipgloss.NewStyle().Foreground(styles.DimColor)
	}

	progress := 0.0
	if m.Track.Length > 0 {
		progress = float64(m.Position) / float64(m.Track.Length)
		if progress > 1 {
			progress = 1
		}
	}

	barWidth := m.Width - 8
	if barWidth < 20 {
		barWidth = 20
	}
	progressBar := renderNowPlayingProgress(progress, barWidth)

	b.WriteString("\n")
	b.WriteString(title)
	b.WriteString("\n\n")
	b.WriteString(artist)
	b.WriteString("\n")
	b.WriteString(album)
	b.WriteString("\n\n")
	b.WriteString(stateStyle.Render(stateIcon))
	b.WriteString("\n\n")
	b.WriteString(progressBar)
	b.WriteString("\n")
	b.WriteString(timeInfo)
	b.WriteString("\n\n")
	b.WriteString(styles.DimStyle.Render("space play/pause • n next • p prev • +/- volume • l/h seek"))

	content := b.String()
	container := lipgloss.NewStyle().
		Width(m.Width).
		Height(m.Height).
		Align(lipgloss.Center, lipgloss.Center)

	return container.Render(content)
}

func renderNowPlayingProgress(progress float64, width int) string {
	filled := int(float64(width) * progress)
	if filled > width {
		filled = width
	}
	empty := width - filled

	filledStr := lipgloss.NewStyle().Foreground(styles.AccentColor).Render(strings.Repeat("━", filled))
	emptyStr := lipgloss.NewStyle().Foreground(styles.ProgressEmpty).Render(strings.Repeat("─", empty))

	return filledStr + emptyStr
}

func formatViewDuration(ms int) string {
	totalSec := ms / 1000
	min := totalSec / 60
	sec := totalSec % 60
	return fmt.Sprintf("%d:%02d", min, sec)
}
