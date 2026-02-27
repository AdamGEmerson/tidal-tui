package views

import (
	"fmt"
	"strings"

	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/charmbracelet/bubbles/textinput"
	"github.com/charmbracelet/lipgloss"
)

type SearchSection int

const (
	SectionTracks SearchSection = iota
	SectionAlbums
	SectionArtists
	sectionCount
)

func (s SearchSection) String() string {
	switch s {
	case SectionTracks:
		return "Tracks"
	case SectionAlbums:
		return "Albums"
	case SectionArtists:
		return "Artists"
	}
	return ""
}

type SearchModel struct {
	Input    textinput.Model
	Tracks   []mopidy.Track
	Albums   []mopidy.Album
	Artists  []mopidy.Artist
	Section  SearchSection
	Cursor   int
	Offset   int
	Loading  bool
	Error    string
	Searched bool
	Focused  bool
	Width    int
	Height   int
}

func NewSearch() SearchModel {
	ti := textinput.New()
	ti.Placeholder = "Search Tidal..."
	ti.CharLimit = 128
	ti.Width = 40

	return SearchModel{
		Input:   ti,
		Focused: true,
	}
}

func (m *SearchModel) SetSize(w, h int) {
	m.Width = w
	m.Height = h
	m.Input.Width = w - 8
	if m.Input.Width < 20 {
		m.Input.Width = 20
	}
}

func (m *SearchModel) Focus() {
	m.Focused = true
	m.Input.Focus()
}

func (m *SearchModel) Blur() {
	m.Focused = false
	m.Input.Blur()
}

func (m *SearchModel) SetResults(results []mopidy.SearchResult) {
	m.Tracks = nil
	m.Albums = nil
	m.Artists = nil
	for _, r := range results {
		m.Tracks = append(m.Tracks, r.Tracks...)
		m.Albums = append(m.Albums, r.Albums...)
		m.Artists = append(m.Artists, r.Artists...)
	}
	m.Loading = false
	m.Searched = true
	m.Cursor = 0
	m.Offset = 0
}

func (m *SearchModel) SetError(err string) {
	m.Error = err
	m.Loading = false
}

func (m *SearchModel) CycleSection() {
	m.Section = (m.Section + 1) % sectionCount
	m.Cursor = 0
	m.Offset = 0
}

func (m *SearchModel) currentListLen() int {
	switch m.Section {
	case SectionTracks:
		return len(m.Tracks)
	case SectionAlbums:
		return len(m.Albums)
	case SectionArtists:
		return len(m.Artists)
	}
	return 0
}

func (m *SearchModel) MoveUp() {
	if m.Cursor > 0 {
		m.Cursor--
		if m.Cursor < m.Offset {
			m.Offset = m.Cursor
		}
	}
}

func (m *SearchModel) MoveDown() {
	listLen := m.currentListLen()
	if m.Cursor < listLen-1 {
		m.Cursor++
		visible := m.visibleRows()
		if m.Cursor >= m.Offset+visible {
			m.Offset = m.Cursor - visible + 1
		}
	}
}

func (m *SearchModel) SelectedTrack() *mopidy.Track {
	if m.Section == SectionTracks && m.Cursor < len(m.Tracks) {
		return &m.Tracks[m.Cursor]
	}
	return nil
}

func (m *SearchModel) SelectedAlbum() *mopidy.Album {
	if m.Section == SectionAlbums && m.Cursor < len(m.Albums) {
		return &m.Albums[m.Cursor]
	}
	return nil
}

func (m *SearchModel) SelectedArtist() *mopidy.Artist {
	if m.Section == SectionArtists && m.Cursor < len(m.Artists) {
		return &m.Artists[m.Cursor]
	}
	return nil
}

func (m *SearchModel) visibleRows() int {
	rows := m.Height - 8
	if rows < 1 {
		return 1
	}
	return rows
}

func (m SearchModel) View() string {
	var b strings.Builder

	inputStyle := lipgloss.NewStyle().Padding(0, 2)
	b.WriteString(inputStyle.Render("🔍 " + m.Input.View()))
	b.WriteString("\n\n")

	if m.Loading {
		b.WriteString(styles.DimStyle.Render("  Searching..."))
		return b.String()
	}

	if m.Error != "" {
		b.WriteString(styles.ErrorStyle.Render("  Error: " + m.Error))
		return b.String()
	}

	if !m.Searched {
		b.WriteString(styles.DimStyle.Render("  Type to search Tidal"))
		return b.String()
	}

	var tabs []string
	for i := SearchSection(0); i < sectionCount; i++ {
		count := 0
		switch i {
		case SectionTracks:
			count = len(m.Tracks)
		case SectionAlbums:
			count = len(m.Albums)
		case SectionArtists:
			count = len(m.Artists)
		}
		label := fmt.Sprintf("%s (%d)", i.String(), count)
		if i == m.Section {
			tabs = append(tabs, styles.ActiveTabStyle.Render(label))
		} else {
			tabs = append(tabs, styles.InactiveTabStyle.Render(label))
		}
	}
	b.WriteString("  " + strings.Join(tabs, styles.DimStyle.Render(" │ ")) + "\n\n")

	visible := m.visibleRows()
	listLen := m.currentListLen()

	if listLen == 0 {
		b.WriteString(styles.DimStyle.Render("  No results"))
		return b.String()
	}

	endIdx := m.Offset + visible
	if endIdx > listLen {
		endIdx = listLen
	}

	for i := m.Offset; i < endIdx; i++ {
		cursor := "  "
		if i == m.Cursor {
			cursor = "▸ "
		}

		var line string
		switch m.Section {
		case SectionTracks:
			t := m.Tracks[i]
			dur := formatViewDuration(t.Length)
			if i == m.Cursor {
				line = styles.ListSelectedStyle.Render(cursor+t.Name) + "  " +
					styles.TrackArtistStyle.Render(t.ArtistNames()) + "  " +
					styles.DimStyle.Render(dur)
			} else {
				line = cursor + styles.ListNormalStyle.Render(t.Name) + "  " +
					styles.TrackArtistStyle.Render(t.ArtistNames()) + "  " +
					styles.DimStyle.Render(dur)
			}
		case SectionAlbums:
			a := m.Albums[i]
			artists := ""
			if len(a.Artists) > 0 {
				artists = a.Artists[0].Name
			}
			if i == m.Cursor {
				line = styles.ListSelectedStyle.Render(cursor+"💿 "+a.Name) + "  " +
					styles.TrackArtistStyle.Render(artists)
			} else {
				line = cursor + "💿 " + styles.ListNormalStyle.Render(a.Name) + "  " +
					styles.TrackArtistStyle.Render(artists)
			}
		case SectionArtists:
			a := m.Artists[i]
			if i == m.Cursor {
				line = styles.ListSelectedStyle.Render(cursor + "👤 " + a.Name)
			} else {
				line = cursor + "👤 " + styles.ListNormalStyle.Render(a.Name)
			}
		}

		line = lipgloss.NewStyle().Width(m.Width).Render(line)
		b.WriteString(line)
		if i < endIdx-1 {
			b.WriteString("\n")
		}
	}

	return b.String()
}
