package styles

import "github.com/charmbracelet/lipgloss"

var (
	AccentColor    = lipgloss.Color("#1DB954")
	DimColor       = lipgloss.Color("#555555")
	TextColor      = lipgloss.Color("#FFFFFF")
	SecondaryColor = lipgloss.Color("#B3B3B3")
	ErrorColor     = lipgloss.Color("#FF5555")
	TabActiveColor = lipgloss.Color("#1DB954")
	TabColor       = lipgloss.Color("#888888")
	ProgressFull   = lipgloss.Color("#1DB954")
	ProgressEmpty  = lipgloss.Color("#333333")

	TabStyle = lipgloss.NewStyle().
			Padding(0, 2)

	ActiveTabStyle = lipgloss.NewStyle().
			Padding(0, 2).
			Bold(true).
			Foreground(TabActiveColor)

	InactiveTabStyle = lipgloss.NewStyle().
				Padding(0, 2).
				Foreground(TabColor)

	TabBarStyle = lipgloss.NewStyle().
			BorderBottom(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(DimColor)

	PlayerBarStyle = lipgloss.NewStyle().
			BorderTop(true).
			BorderStyle(lipgloss.NormalBorder()).
			BorderForeground(DimColor).
			Padding(0, 1)

	TrackTitleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(TextColor)

	TrackArtistStyle = lipgloss.NewStyle().
				Foreground(SecondaryColor)

	TrackAlbumStyle = lipgloss.NewStyle().
			Foreground(DimColor).
			Italic(true)

	NowPlayingTitleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(TextColor).
				MarginBottom(1)

	NowPlayingArtistStyle = lipgloss.NewStyle().
				Foreground(AccentColor).
				MarginBottom(1)

	NowPlayingAlbumStyle = lipgloss.NewStyle().
				Foreground(SecondaryColor)

	HelpKeyStyle = lipgloss.NewStyle().
			Foreground(AccentColor).
			Bold(true)

	HelpDescStyle = lipgloss.NewStyle().
			Foreground(SecondaryColor)

	ErrorStyle = lipgloss.NewStyle().
			Foreground(ErrorColor)

	BreadcrumbStyle = lipgloss.NewStyle().
			Foreground(SecondaryColor)

	BreadcrumbActiveStyle = lipgloss.NewStyle().
				Foreground(AccentColor).
				Bold(true)

	ListSelectedStyle = lipgloss.NewStyle().
				Foreground(AccentColor).
				Bold(true)

	ListNormalStyle = lipgloss.NewStyle().
			Foreground(TextColor)

	DimStyle = lipgloss.NewStyle().
			Foreground(DimColor)

	VolumeStyle = lipgloss.NewStyle().
			Foreground(SecondaryColor)
)
