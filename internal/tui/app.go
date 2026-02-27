package tui

import (
	"strings"
	"time"

	"github.com/adam/tidal-tui/internal/mopidy"
	"github.com/adam/tidal-tui/internal/tui/components"
	"github.com/adam/tidal-tui/internal/tui/styles"
	"github.com/adam/tidal-tui/internal/tui/views"
	"github.com/charmbracelet/bubbles/key"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

type Tab int

const (
	TabNowPlaying Tab = iota
	TabBrowse
	TabSearch
	TabQueue
	TabFavorites
)

var tabNames = []string{"Now Playing", "Browse", "Search", "Queue", "Favorites"}

// Messages

type mopidyEventMsg mopidy.Event
type tickMsg time.Time
type browseResultMsg []mopidy.Ref
type browseErrorMsg string
type searchResultMsg []mopidy.SearchResult
type searchErrorMsg string
type queueResultMsg struct {
	tracks      []mopidy.TlTrack
	currentTlID int
}
type queueErrorMsg string
type playlistsResultMsg []mopidy.Ref
type playlistsErrorMsg string
type playlistTracksMsg struct {
	name   string
	tracks []mopidy.Track
}
type playlistTracksErrorMsg string
type playerStateMsg struct {
	state    string
	track    *mopidy.Track
	position int
	volume   int
	muted    bool
}
type playerErrorMsg string

type Model struct {
	client      *mopidy.Client
	activeTab   Tab
	width       int
	height      int
	showHelp    bool
	err         string

	playerState components.PlayerState
	nowPlaying  views.NowPlayingModel
	browse      views.BrowseModel
	search      views.SearchModel
	queue       views.QueueModel
	favorites   views.FavoritesModel
}

func NewModel(client *mopidy.Client) Model {
	return Model{
		client:     client,
		activeTab:  TabNowPlaying,
		nowPlaying: views.NewNowPlaying(),
		browse:     views.NewBrowse(),
		search:     views.NewSearch(),
		queue:      views.NewQueue(),
		favorites:  views.NewFavorites(),
	}
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.listenForEvents(),
		m.fetchPlayerState(),
		m.tickCmd(),
		m.search.Input.Focus(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.updateSizes()

	case tea.KeyMsg:
		cmd := m.handleKey(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}

	case tickMsg:
		if m.playerState.State == "playing" {
			m.playerState.Position += 1000
			m.nowPlaying.Position = m.playerState.Position
		}
		cmds = append(cmds, m.tickCmd())

	case mopidyEventMsg:
		cmd := m.handleMopidyEvent(mopidy.Event(msg))
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
		cmds = append(cmds, m.listenForEvents())

	case playerStateMsg:
		m.playerState.State = msg.state
		m.playerState.Track = msg.track
		m.playerState.Position = msg.position
		m.playerState.Volume = msg.volume
		m.playerState.Muted = msg.muted
		m.nowPlaying.Track = msg.track
		m.nowPlaying.State = msg.state
		m.nowPlaying.Position = msg.position

	case browseResultMsg:
		m.browse.SetItems([]mopidy.Ref(msg))

	case browseErrorMsg:
		m.browse.SetError(string(msg))

	case searchResultMsg:
		m.search.SetResults([]mopidy.SearchResult(msg))

	case searchErrorMsg:
		m.search.SetError(string(msg))

	case queueResultMsg:
		m.queue.SetTracks(msg.tracks, msg.currentTlID)

	case queueErrorMsg:
		m.queue.Error = string(msg)

	case playlistsResultMsg:
		m.favorites.SetPlaylists([]mopidy.Ref(msg))

	case playlistsErrorMsg:
		m.favorites.Error = string(msg)

	case playlistTracksMsg:
		m.favorites.CurrentName = msg.name
		m.favorites.SetTracks(msg.tracks)

	case playlistTracksErrorMsg:
		m.favorites.Error = string(msg)
		m.favorites.Loading = false

	case playerErrorMsg:
		m.err = string(msg)
	}

	// Update search input if in search tab
	if m.activeTab == TabSearch && m.search.Focused {
		var cmd tea.Cmd
		m.search.Input, cmd = m.search.Input.Update(msg)
		if cmd != nil {
			cmds = append(cmds, cmd)
		}
	}

	return m, tea.Batch(cmds...)
}

func (m *Model) handleKey(msg tea.KeyMsg) tea.Cmd {
	// When search input is focused, only handle special keys globally
	if m.activeTab == TabSearch && m.search.Focused {
		switch {
		case key.Matches(msg, Keys.Escape):
			m.search.Blur()
			return nil
		case key.Matches(msg, Keys.Enter):
			return m.executeSearch()
		case key.Matches(msg, Keys.Quit):
			if msg.String() == "ctrl+c" {
				return tea.Quit
			}
			return nil
		default:
			// Let the text input handle it
			return nil
		}
	}

	switch {
	case key.Matches(msg, Keys.Quit):
		return tea.Quit

	case key.Matches(msg, Keys.Help):
		m.showHelp = !m.showHelp
		return nil

	case key.Matches(msg, Keys.Escape):
		m.showHelp = false
		return nil

	// Tab switching
	case key.Matches(msg, Keys.Tab1):
		m.activeTab = TabNowPlaying
		return nil
	case key.Matches(msg, Keys.Tab2):
		m.switchToBrowse()
		return m.browseTo(m.browse.CurrentURI())
	case key.Matches(msg, Keys.Tab3):
		m.activeTab = TabSearch
		m.search.Focus()
		return m.search.Input.Focus()
	case key.Matches(msg, Keys.Tab4):
		m.activeTab = TabQueue
		return m.fetchQueue()
	case key.Matches(msg, Keys.Tab5):
		m.activeTab = TabFavorites
		return m.fetchPlaylists()
	case key.Matches(msg, Keys.TabCycle):
		m.activeTab = (m.activeTab + 1) % 5
		return m.onTabSwitch()
	case key.Matches(msg, Keys.Search):
		m.activeTab = TabSearch
		m.search.Focus()
		return m.search.Input.Focus()

	// Playback controls (global)
	case key.Matches(msg, Keys.PlayPause):
		return m.togglePlayPause()
	case key.Matches(msg, Keys.Next):
		return m.doNext()
	case key.Matches(msg, Keys.Prev):
		return m.doPrev()
	case key.Matches(msg, Keys.VolumeUp):
		return m.adjustVolume(5)
	case key.Matches(msg, Keys.VolumeDown):
		return m.adjustVolume(-5)
	case key.Matches(msg, Keys.Mute):
		return m.toggleMute()
	case key.Matches(msg, Keys.SeekFwd):
		return m.doSeek(10000)
	case key.Matches(msg, Keys.SeekBack):
		return m.doSeek(-10000)
	}

	// View-specific keys
	switch m.activeTab {
	case TabBrowse:
		return m.handleBrowseKey(msg)
	case TabSearch:
		return m.handleSearchKey(msg)
	case TabQueue:
		return m.handleQueueKey(msg)
	case TabFavorites:
		return m.handleFavoritesKey(msg)
	}

	return nil
}

func (m *Model) handleBrowseKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "j", "down":
		m.browse.MoveDown()
	case "k", "up":
		m.browse.MoveUp()
	case "enter":
		item := m.browse.SelectedItem()
		if item == nil {
			return nil
		}
		if item.Type == "track" {
			return m.playTrackURI(item.URI)
		}
		m.browse.PushCrumb(item.URI, item.Name)
		return m.browseTo(&item.URI)
	case "backspace":
		if m.browse.CanGoBack() {
			uri := m.browse.PopCrumb()
			return m.browseTo(uri)
		}
	}
	return nil
}

func (m *Model) handleSearchKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "j", "down":
		m.search.MoveDown()
	case "k", "up":
		m.search.MoveUp()
	case "tab":
		m.search.CycleSection()
	case "enter":
		return m.playSearchSelection()
	case "/":
		m.search.Focus()
		return m.search.Input.Focus()
	}
	return nil
}

func (m *Model) handleQueueKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "j", "down":
		m.queue.TrackList.MoveDown()
	case "k", "up":
		m.queue.TrackList.MoveUp()
	case "enter":
		tlID := m.queue.SelectedTlID()
		if tlID >= 0 {
			return m.playTlID(tlID)
		}
	case "d":
		tlID := m.queue.SelectedTlID()
		if tlID >= 0 {
			return m.removeFromQueue(tlID)
		}
	case "c":
		return m.clearQueue()
	case "s":
		return m.shuffleQueue()
	case "K":
		return m.moveQueueItem(-1)
	case "J":
		return m.moveQueueItem(1)
	}
	return nil
}

func (m *Model) handleFavoritesKey(msg tea.KeyMsg) tea.Cmd {
	switch msg.String() {
	case "j", "down":
		m.favorites.MoveDown()
	case "k", "up":
		m.favorites.MoveUp()
	case "enter":
		if m.favorites.Mode == views.FavModeList {
			pl := m.favorites.SelectedPlaylist()
			if pl != nil {
				m.favorites.Loading = true
				return m.fetchPlaylistTracks(pl.URI, pl.Name)
			}
		} else {
			t := m.favorites.SelectedTrack()
			if t != nil {
				return m.playTrackURI(t.URI)
			}
		}
	case "backspace":
		if m.favorites.Mode == views.FavModeTracks {
			m.favorites.GoBack()
		}
	}
	return nil
}

func (m *Model) handleMopidyEvent(evt mopidy.Event) tea.Cmd {
	switch evt.Type {
	case mopidy.EventTrackPlaybackStarted, mopidy.EventTrackPlaybackResumed:
		return m.fetchPlayerState()
	case mopidy.EventTrackPlaybackPaused:
		data, err := evt.AsTrackPlayback()
		if err == nil {
			m.playerState.State = "paused"
			m.playerState.Position = data.TimePosition
			m.nowPlaying.State = "paused"
			m.nowPlaying.Position = data.TimePosition
		}
	case mopidy.EventTrackPlaybackEnded:
		m.playerState.State = "stopped"
		m.nowPlaying.State = "stopped"
	case mopidy.EventPlaybackStateChanged:
		data, err := evt.AsPlaybackState()
		if err == nil {
			m.playerState.State = data.NewState
			m.nowPlaying.State = data.NewState
		}
	case mopidy.EventVolumeChanged:
		data, err := evt.AsVolumeChanged()
		if err == nil {
			m.playerState.Volume = data.Volume
		}
	case mopidy.EventMuteChanged:
		data, err := evt.AsMuteChanged()
		if err == nil {
			m.playerState.Muted = data.Mute
		}
	case mopidy.EventSeeked:
		data, err := evt.AsSeeked()
		if err == nil {
			m.playerState.Position = data.TimePosition
			m.nowPlaying.Position = data.TimePosition
		}
	case mopidy.EventTracklistChanged:
		if m.activeTab == TabQueue {
			return m.fetchQueue()
		}
	}
	return nil
}

func (m *Model) switchToBrowse() {
	m.activeTab = TabBrowse
}

func (m *Model) onTabSwitch() tea.Cmd {
	switch m.activeTab {
	case TabBrowse:
		if len(m.browse.Items) == 0 {
			return m.browseTo(m.browse.CurrentURI())
		}
	case TabSearch:
		m.search.Focus()
		return m.search.Input.Focus()
	case TabQueue:
		return m.fetchQueue()
	case TabFavorites:
		if len(m.favorites.Playlists) == 0 {
			return m.fetchPlaylists()
		}
	}
	return nil
}

func (m *Model) updateSizes() {
	contentHeight := m.height - 5 // tab bar + player bar
	contentWidth := m.width
	m.nowPlaying.SetSize(contentWidth, contentHeight)
	m.browse.SetSize(contentWidth, contentHeight)
	m.search.SetSize(contentWidth, contentHeight)
	m.queue.SetSize(contentWidth, contentHeight)
	m.favorites.SetSize(contentWidth, contentHeight)
}

func (m Model) View() string {
	if m.width == 0 {
		return "Loading..."
	}

	tabBar := m.renderTabBar()
	content := m.renderContent()
	playerBar := components.RenderPlayerBar(m.playerState, m.width)

	mainView := lipgloss.JoinVertical(lipgloss.Left,
		tabBar,
		content,
		playerBar,
	)

	if m.showHelp {
		helpSections := [][]components.HelpEntry{components.GlobalHelp}
		switch m.activeTab {
		case TabBrowse:
			helpSections = append(helpSections, components.BrowseHelp)
		case TabQueue:
			helpSections = append(helpSections, components.QueueHelp)
		case TabSearch:
			helpSections = append(helpSections, components.SearchHelp)
		}
		helpOverlay := components.RenderHelp(helpSections, m.width)
		return m.overlayCenter(mainView, helpOverlay)
	}

	return mainView
}

func (m Model) renderTabBar() string {
	var tabs []string
	for i, name := range tabNames {
		label := strings.Builder{}
		label.WriteString(string(rune('1' + i)))
		label.WriteString(" ")
		label.WriteString(name)
		if Tab(i) == m.activeTab {
			tabs = append(tabs, styles.ActiveTabStyle.Render(label.String()))
		} else {
			tabs = append(tabs, styles.InactiveTabStyle.Render(label.String()))
		}
	}
	bar := strings.Join(tabs, styles.DimStyle.Render("│"))
	return styles.TabBarStyle.Width(m.width).Render(bar)
}

func (m Model) renderContent() string {
	contentHeight := m.height - 5
	if contentHeight < 1 {
		contentHeight = 1
	}

	var content string
	switch m.activeTab {
	case TabNowPlaying:
		content = m.nowPlaying.View()
	case TabBrowse:
		content = m.browse.View()
	case TabSearch:
		content = m.search.View()
	case TabQueue:
		content = m.queue.View()
	case TabFavorites:
		content = m.favorites.View()
	}

	return lipgloss.NewStyle().
		Width(m.width).
		Height(contentHeight).
		Render(content)
}

func (m Model) overlayCenter(bg, overlay string) string {
	bgLines := strings.Split(bg, "\n")
	overlayLines := strings.Split(overlay, "\n")

	overlayWidth := lipgloss.Width(overlay)
	startRow := (len(bgLines) - len(overlayLines)) / 2
	startCol := (m.width - overlayWidth) / 2
	if startRow < 0 {
		startRow = 0
	}
	if startCol < 0 {
		startCol = 0
	}

	for i, line := range overlayLines {
		row := startRow + i
		if row < len(bgLines) {
			bgLines[row] = strings.Repeat(" ", startCol) + line
		}
	}

	return strings.Join(bgLines, "\n")
}

// Commands

func (m *Model) listenForEvents() tea.Cmd {
	ch := m.client.Events()
	return func() tea.Msg {
		evt := <-ch
		return mopidyEventMsg(evt)
	}
}

func (m *Model) tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func (m *Model) fetchPlayerState() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		state, err := client.GetState()
		if err != nil {
			return playerErrorMsg(err.Error())
		}
		track, _ := client.GetCurrentTrack()
		pos, _ := client.GetTimePosition()
		vol, _ := client.GetVolume()
		muted, _ := client.GetMute()
		return playerStateMsg{
			state:    state,
			track:    track,
			position: pos,
			volume:   vol,
			muted:    muted,
		}
	}
}

func (m *Model) togglePlayPause() tea.Cmd {
	client := m.client
	state := m.playerState.State
	return func() tea.Msg {
		var err error
		if state == "playing" {
			err = client.Pause()
		} else {
			err = client.Resume()
		}
		if err != nil {
			return playerErrorMsg(err.Error())
		}
		return nil
	}
}

func (m *Model) doNext() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		client.Next()
		return nil
	}
}

func (m *Model) doPrev() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		client.Previous()
		return nil
	}
}

func (m *Model) adjustVolume(delta int) tea.Cmd {
	client := m.client
	newVol := m.playerState.Volume + delta
	if newVol < 0 {
		newVol = 0
	}
	if newVol > 100 {
		newVol = 100
	}
	m.playerState.Volume = newVol
	return func() tea.Msg {
		client.SetVolume(newVol)
		return nil
	}
}

func (m *Model) toggleMute() tea.Cmd {
	client := m.client
	newMute := !m.playerState.Muted
	m.playerState.Muted = newMute
	return func() tea.Msg {
		client.SetMute(newMute)
		return nil
	}
}

func (m *Model) doSeek(deltaMs int) tea.Cmd {
	client := m.client
	newPos := m.playerState.Position + deltaMs
	if newPos < 0 {
		newPos = 0
	}
	if m.playerState.Track != nil && newPos > m.playerState.Track.Length {
		newPos = m.playerState.Track.Length
	}
	m.playerState.Position = newPos
	m.nowPlaying.Position = newPos
	return func() tea.Msg {
		client.Seek(newPos)
		return nil
	}
}

func (m *Model) browseTo(uri *string) tea.Cmd {
	m.browse.Loading = true
	client := m.client
	browseURI := uri
	return func() tea.Msg {
		refs, err := client.Browse(browseURI)
		if err != nil {
			return browseErrorMsg(err.Error())
		}
		return browseResultMsg(refs)
	}
}

func (m *Model) executeSearch() tea.Cmd {
	query := m.search.Input.Value()
	if query == "" {
		return nil
	}
	m.search.Loading = true
	m.search.Blur()
	client := m.client
	return func() tea.Msg {
		results, err := client.Search(
			map[string][]string{"any": {query}},
			[]string{"tidal:"},
		)
		if err != nil {
			return searchErrorMsg(err.Error())
		}
		return searchResultMsg(results)
	}
}

func (m *Model) playTrackURI(uri string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		added, err := client.TracklistAdd([]string{uri}, nil)
		if err != nil {
			return playerErrorMsg(err.Error())
		}
		if len(added) > 0 {
			tlid := added[0].TlID
			client.Play(&tlid)
		}
		return nil
	}
}

func (m *Model) playTlID(tlID int) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		client.Play(&tlID)
		return nil
	}
}

func (m *Model) playSearchSelection() tea.Cmd {
	switch m.search.Section {
	case views.SectionTracks:
		t := m.search.SelectedTrack()
		if t != nil {
			return m.playTrackURI(t.URI)
		}
	case views.SectionAlbums:
		a := m.search.SelectedAlbum()
		if a != nil {
			// Browse into the album
			m.activeTab = TabBrowse
			m.browse.PushCrumb(a.URI, a.Name)
			return m.browseTo(&a.URI)
		}
	case views.SectionArtists:
		a := m.search.SelectedArtist()
		if a != nil {
			m.activeTab = TabBrowse
			m.browse.PushCrumb(a.URI, a.Name)
			return m.browseTo(&a.URI)
		}
	}
	return nil
}

func (m *Model) fetchQueue() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		tracks, err := client.GetTlTracks()
		if err != nil {
			return queueErrorMsg(err.Error())
		}
		currentTrack, _ := client.GetCurrentTrack()
		currentTlID := -1
		if currentTrack != nil {
			for _, tl := range tracks {
				if tl.Track.URI == currentTrack.URI {
					currentTlID = tl.TlID
					break
				}
			}
		}
		return queueResultMsg{tracks: tracks, currentTlID: currentTlID}
	}
}

func (m *Model) removeFromQueue(tlID int) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		_, err := client.TracklistRemove(map[string][]int{"tlid": {tlID}})
		if err != nil {
			return queueErrorMsg(err.Error())
		}
		tracks, _ := client.GetTlTracks()
		currentTrack, _ := client.GetCurrentTrack()
		currentTlID := -1
		if currentTrack != nil {
			for _, tl := range tracks {
				if tl.Track.URI == currentTrack.URI {
					currentTlID = tl.TlID
					break
				}
			}
		}
		return queueResultMsg{tracks: tracks, currentTlID: currentTlID}
	}
}

func (m *Model) clearQueue() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		err := client.TracklistClear()
		if err != nil {
			return queueErrorMsg(err.Error())
		}
		return queueResultMsg{tracks: nil, currentTlID: -1}
	}
}

func (m *Model) shuffleQueue() tea.Cmd {
	client := m.client
	return func() tea.Msg {
		client.TracklistShuffle()
		tracks, _ := client.GetTlTracks()
		currentTrack, _ := client.GetCurrentTrack()
		currentTlID := -1
		if currentTrack != nil {
			for _, tl := range tracks {
				if tl.Track.URI == currentTrack.URI {
					currentTlID = tl.TlID
					break
				}
			}
		}
		return queueResultMsg{tracks: tracks, currentTlID: currentTlID}
	}
}

func (m *Model) moveQueueItem(direction int) tea.Cmd {
	idx := m.queue.SelectedIndex()
	items := m.queue.TrackList.Items
	if len(items) == 0 {
		return nil
	}
	newIdx := idx + direction
	if newIdx < 0 || newIdx >= len(items) {
		return nil
	}

	client := m.client
	return func() tea.Msg {
		err := client.TracklistMove(idx, idx+1, newIdx)
		if err != nil {
			return queueErrorMsg(err.Error())
		}
		tracks, _ := client.GetTlTracks()
		currentTrack, _ := client.GetCurrentTrack()
		currentTlID := -1
		if currentTrack != nil {
			for _, tl := range tracks {
				if tl.Track.URI == currentTrack.URI {
					currentTlID = tl.TlID
					break
				}
			}
		}
		return queueResultMsg{tracks: tracks, currentTlID: currentTlID}
	}
}

func (m *Model) fetchPlaylists() tea.Cmd {
	m.favorites.Loading = true
	client := m.client
	return func() tea.Msg {
		playlists, err := client.GetPlaylists()
		if err != nil {
			return playlistsErrorMsg(err.Error())
		}
		return playlistsResultMsg(playlists)
	}
}

func (m *Model) fetchPlaylistTracks(uri, name string) tea.Cmd {
	client := m.client
	return func() tea.Msg {
		pl, err := client.GetPlaylistItems(uri)
		if err != nil {
			return playlistTracksErrorMsg(err.Error())
		}
		if pl == nil {
			return playlistTracksErrorMsg("playlist not found")
		}
		return playlistTracksMsg{name: name, tracks: pl.Tracks}
	}
}
