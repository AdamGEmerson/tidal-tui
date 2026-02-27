package views

import (
	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/components"
	"github.com/adam/tidal-tui/internal/tui/styles"
)

type QueueModel struct {
	TrackList   components.TrackListModel
	CurrentTlID int
	Error       string
	Width       int
	Height      int
}

func NewQueue() QueueModel {
	return QueueModel{
		TrackList: components.NewTrackList("Queue"),
	}
}

func (m *QueueModel) SetSize(w, h int) {
	m.Width = w
	m.Height = h
	m.TrackList.SetSize(w, h-2)
}

func (m *QueueModel) SetTracks(tracks []mopidy.TlTrack, currentTlID int) {
	m.CurrentTlID = currentTlID
	items := make([]components.TrackItem, len(tracks))
	for i, tl := range tracks {
		items[i] = components.TrackItem{
			Track:     tl.Track,
			TlID:      tl.TlID,
			IsPlaying: tl.TlID == currentTlID,
		}
	}
	m.TrackList.SetItems(items)
}

func (m *QueueModel) SelectedTlID() int {
	item := m.TrackList.SelectedItem()
	if item != nil {
		return item.TlID
	}
	return -1
}

func (m *QueueModel) SelectedIndex() int {
	return m.TrackList.Cursor
}

func (m QueueModel) View() string {
	header := styles.NowPlayingTitleStyle.Render("  Queue")

	if m.Error != "" {
		return header + "\n" + styles.ErrorStyle.Render("  "+m.Error)
	}

	return header + "\n\n" + m.TrackList.View()
}
