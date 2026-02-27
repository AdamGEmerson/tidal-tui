package views

import (
	"fmt"
	"strings"

	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/charmbracelet/lipgloss"
)

type BrowseCrumb struct {
	URI  *string
	Name string
}

type BrowseModel struct {
	Items       []mopidy.Ref
	Cursor      int
	Offset      int
	Breadcrumbs []BrowseCrumb
	Loading     bool
	Error       string
	Width       int
	Height      int
}

func NewBrowse() BrowseModel {
	return BrowseModel{
		Breadcrumbs: []BrowseCrumb{{URI: nil, Name: "Library"}},
	}
}

func (m *BrowseModel) SetSize(w, h int) {
	m.Width = w
	m.Height = h
}

func (m *BrowseModel) SetItems(items []mopidy.Ref) {
	m.Items = items
	m.Cursor = 0
	m.Offset = 0
	m.Loading = false
	m.Error = ""
}

func (m *BrowseModel) SetError(err string) {
	m.Error = err
	m.Loading = false
}

func (m *BrowseModel) CurrentURI() *string {
	if len(m.Breadcrumbs) == 0 {
		return nil
	}
	return m.Breadcrumbs[len(m.Breadcrumbs)-1].URI
}

func (m *BrowseModel) PushCrumb(uri string, name string) {
	m.Breadcrumbs = append(m.Breadcrumbs, BrowseCrumb{URI: &uri, Name: name})
}

func (m *BrowseModel) PopCrumb() *string {
	if len(m.Breadcrumbs) <= 1 {
		return m.Breadcrumbs[0].URI
	}
	m.Breadcrumbs = m.Breadcrumbs[:len(m.Breadcrumbs)-1]
	return m.CurrentURI()
}

func (m *BrowseModel) CanGoBack() bool {
	return len(m.Breadcrumbs) > 1
}

func (m *BrowseModel) MoveUp() {
	if m.Cursor > 0 {
		m.Cursor--
		if m.Cursor < m.Offset {
			m.Offset = m.Cursor
		}
	}
}

func (m *BrowseModel) MoveDown() {
	if m.Cursor < len(m.Items)-1 {
		m.Cursor++
		visible := m.visibleRows()
		if m.Cursor >= m.Offset+visible {
			m.Offset = m.Cursor - visible + 1
		}
	}
}

func (m *BrowseModel) SelectedItem() *mopidy.Ref {
	if m.Cursor >= 0 && m.Cursor < len(m.Items) {
		return &m.Items[m.Cursor]
	}
	return nil
}

func (m *BrowseModel) visibleRows() int {
	rows := m.Height - 4
	if rows < 1 {
		return 1
	}
	return rows
}

func (m BrowseModel) View() string {
	var b strings.Builder

	var crumbs []string
	for i, c := range m.Breadcrumbs {
		if i == len(m.Breadcrumbs)-1 {
			crumbs = append(crumbs, styles.BreadcrumbActiveStyle.Render(c.Name))
		} else {
			crumbs = append(crumbs, styles.BreadcrumbStyle.Render(c.Name))
		}
	}
	b.WriteString("  " + strings.Join(crumbs, styles.DimStyle.Render(" › ")) + "\n\n")

	if m.Loading {
		b.WriteString(styles.DimStyle.Render("  Loading..."))
		return b.String()
	}

	if m.Error != "" {
		b.WriteString(styles.ErrorStyle.Render("  Error: " + m.Error))
		return b.String()
	}

	if len(m.Items) == 0 {
		b.WriteString(styles.DimStyle.Render("  Empty"))
		return b.String()
	}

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

		icon := iconForType(item.Type)

		var line string
		if i == m.Cursor {
			line = styles.ListSelectedStyle.Render(cursor+icon+" ") +
				styles.ListSelectedStyle.Render(item.Name)
		} else {
			line = cursor + styles.DimStyle.Render(icon+" ") +
				styles.ListNormalStyle.Render(item.Name)
		}

		line = lipgloss.NewStyle().Width(m.Width).Render(line)
		b.WriteString(line)
		if i < endIdx-1 {
			b.WriteString("\n")
		}
	}

	if len(m.Items) > visible {
		b.WriteString("\n")
		b.WriteString(styles.DimStyle.Render(fmt.Sprintf("  %d-%d of %d", m.Offset+1, endIdx, len(m.Items))))
	}

	return b.String()
}

func iconForType(t string) string {
	switch t {
	case "track":
		return "♪"
	case "album":
		return "💿"
	case "artist":
		return "👤"
	case "playlist":
		return "📋"
	case "directory":
		return "📁"
	default:
		return "•"
	}
}
