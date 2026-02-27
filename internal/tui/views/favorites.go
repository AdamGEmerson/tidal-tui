package views

import (
	"strings"

	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/components"
	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
)

type FavoritesMode int

const (
	FavModeList FavoritesMode = iota
	FavModeTracks
)

type FavoritesModel struct {
	Playlists   []mopidy.Ref
	TrackList   components.TrackListModel
	Mode        FavoritesMode
	Cursor      int
	Offset      int
	Loading     bool
	Error       string
	CurrentName string
	Width       int
	Height      int
}

func NewFavorites() FavoritesModel {
	return FavoritesModel{
		TrackList: components.NewTrackList("Favorites"),
	}
}

func (m *FavoritesModel) SetSize(w, h int) {
	m.Width = w
	m.Height = h
	m.TrackList.SetSize(w, h-4)
}

func (m *FavoritesModel) SetPlaylists(playlists []mopidy.Ref) {
	m.Playlists = nil
	for _, p := range playlists {
		if strings.HasPrefix(p.URI, "tidal:") {
			m.Playlists = append(m.Playlists, p)
		}
	}
	m.Loading = false
	m.Cursor = 0
	m.Offset = 0
}

func (m *FavoritesModel) SetTracks(tracks []mopidy.Track) {
	items := make([]components.TrackItem, len(tracks))
	for i, t := range tracks {
		items[i] = components.TrackItem{
			Track: t,
		}
	}
	m.TrackList.SetItems(items)
	m.Mode = FavModeTracks
	m.Loading = false
}

func (m *FavoritesModel) GoBack() {
	m.Mode = FavModeList
}

func (m *FavoritesModel) MoveUp() {
	if m.Mode == FavModeTracks {
		m.TrackList.MoveUp()
		return
	}
	if m.Cursor > 0 {
		m.Cursor--
		if m.Cursor < m.Offset {
			m.Offset = m.Cursor
		}
	}
}

func (m *FavoritesModel) MoveDown() {
	if m.Mode == FavModeTracks {
		m.TrackList.MoveDown()
		return
	}
	if m.Cursor < len(m.Playlists)-1 {
		m.Cursor++
		visible := m.visibleRows()
		if m.Cursor >= m.Offset+visible {
			m.Offset = m.Cursor - visible + 1
		}
	}
}

func (m *FavoritesModel) SelectedPlaylist() *mopidy.Ref {
	if m.Mode == FavModeList && m.Cursor < len(m.Playlists) {
		return &m.Playlists[m.Cursor]
	}
	return nil
}

func (m *FavoritesModel) SelectedTrack() *mopidy.Track {
	if m.Mode == FavModeTracks {
		item := m.TrackList.SelectedItem()
		if item != nil {
			return &item.Track
		}
	}
	return nil
}

func (m *FavoritesModel) visibleRows() int {
	rows := m.Height - 4
	if rows < 1 {
		return 1
	}
	return rows
}

func (m FavoritesModel) View() string {
	var b strings.Builder

	header := styles.NowPlayingTitleStyle.Render("  Favorites")
	b.WriteString(header + "\n\n")

	if m.Loading {
		b.WriteString(styles.DimStyle.Render("  Loading..."))
		return b.String()
	}

	if m.Error != "" {
		b.WriteString(styles.ErrorStyle.Render("  Error: " + m.Error))
		return b.String()
	}

	if m.Mode == FavModeTracks {
		crumb := styles.BreadcrumbStyle.Render("Favorites") +
			styles.DimStyle.Render(" › ") +
			styles.BreadcrumbActiveStyle.Render(m.CurrentName)
		b.WriteString("  " + crumb + "\n\n")
		b.WriteString(m.TrackList.View())
		return b.String()
	}

	if len(m.Playlists) == 0 {
		b.WriteString(styles.DimStyle.Render("  No Tidal playlists found"))
		return b.String()
	}

	visible := m.visibleRows()
	endIdx := m.Offset + visible
	if endIdx > len(m.Playlists) {
		endIdx = len(m.Playlists)
	}

	for i := m.Offset; i < endIdx; i++ {
		pl := m.Playlists[i]
		cursor := "  "
		if i == m.Cursor {
			cursor = "▸ "
		}

		var line string
		if i == m.Cursor {
			line = styles.ListSelectedStyle.Render(cursor + "📋 " + pl.Name)
		} else {
			line = cursor + "📋 " + styles.ListNormalStyle.Render(pl.Name)
		}

		line = lipgloss.NewStyle().Width(m.Width).Render(line)
		b.WriteString(line)
		if i < endIdx-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}
