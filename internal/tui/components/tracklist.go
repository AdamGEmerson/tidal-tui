package components

import (
	"fmt"
	"strings"

	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
)

type TrackItem struct {
	Track      mopidy.Track
	TlID       int
	IsPlaying  bool
	IsSelected bool
}

type TrackListModel struct {
	Items  []TrackItem
	Cursor int
	Offset int
	Height int
	Width  int
	Title  string
}

func NewTrackList(title string) TrackListModel {
	return TrackListModel{
		Title:  title,
		Height: 20,
		Width:  80,
	}
}

func (m *TrackListModel) SetItems(items []TrackItem) {
	m.Items = items
	if m.Cursor >= len(items) {
		m.Cursor = max(0, len(items)-1)
	}
}

func (m *TrackListModel) SetSize(width, height int) {
	m.Width = width
	m.Height = height
}

func (m *TrackListModel) MoveUp() {
	if m.Cursor > 0 {
		m.Cursor--
		if m.Cursor < m.Offset {
			m.Offset = m.Cursor
		}
	}
}

func (m *TrackListModel) MoveDown() {
	if m.Cursor < len(m.Items)-1 {
		m.Cursor++
		if m.Cursor >= m.Offset+m.visibleRows() {
			m.Offset = m.Cursor - m.visibleRows() + 1
		}
	}
}

func (m *TrackListModel) SelectedItem() *TrackItem {
	if m.Cursor >= 0 && m.Cursor < len(m.Items) {
		return &m.Items[m.Cursor]
	}
	return nil
}

func (m *TrackListModel) visibleRows() int {
	rows := m.Height - 2
	if rows < 1 {
		return 1
	}
	return rows
}

func (m TrackListModel) View() string {
	if len(m.Items) == 0 {
		return styles.DimStyle.Render("  No tracks")
	}

	var b strings.Builder
	visible := m.visibleRows()
	endIdx := m.Offset + visible
	if endIdx > len(m.Items) {
		endIdx = len(m.Items)
	}

	for i := m.Offset; i < endIdx; i++ {
		item := m.Items[i]
		cursor := "  "
		if i == m.Cursor {
			cursor = "▸ "
		}

		num := fmt.Sprintf("%3d", i+1)
		duration := formatDuration(item.Track.Length)
		artist := item.Track.ArtistNames()

		var line string
		if item.IsPlaying {
			line = fmt.Sprintf("%s%s  %s  %s  %s",
				styles.ListSelectedStyle.Render(cursor),
				styles.DimStyle.Render(num),
				styles.ListSelectedStyle.Render(item.Track.Name),
				styles.TrackArtistStyle.Render(artist),
				styles.DimStyle.Render(duration),
			)
		} else if i == m.Cursor {
			line = fmt.Sprintf("%s%s  %s  %s  %s",
				styles.ListSelectedStyle.Render(cursor),
				styles.DimStyle.Render(num),
				styles.ListNormalStyle.Render(item.Track.Name),
				styles.TrackArtistStyle.Render(artist),
				styles.DimStyle.Render(duration),
			)
		} else {
			line = fmt.Sprintf("%s%s  %s  %s  %s",
				cursor,
				styles.DimStyle.Render(num),
				styles.ListNormalStyle.Render(item.Track.Name),
				styles.TrackArtistStyle.Render(artist),
				styles.DimStyle.Render(duration),
			)
		}

		line = lipgloss.NewStyle().Width(m.Width).Render(line)
		b.WriteString(line)
		if i < endIdx-1 {
			b.WriteString("\n")
		}
	}

	if len(m.Items) > visible {
		scrollInfo := fmt.Sprintf(" %d-%d of %d", m.Offset+1, endIdx, len(m.Items))
		b.WriteString("\n")
		b.WriteString(styles.DimStyle.Render(scrollInfo))
	}

	return b.String()
}
