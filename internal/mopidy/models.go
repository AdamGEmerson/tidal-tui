package mopidy

type Artist struct {
	URI  string `json:"uri"`
	Name string `json:"name"`
}

type Album struct {
	URI     string   `json:"uri"`
	Name    string   `json:"name"`
	Artists []Artist `json:"artists"`
	Date    string   `json:"date"`
	NumTracks int   `json:"num_tracks"`
}

type Track struct {
	URI     string   `json:"uri"`
	Name    string   `json:"name"`
	Artists []Artist `json:"artists"`
	Album   *Album   `json:"album"`
	Length  int      `json:"length"` // milliseconds
	TrackNo int     `json:"track_no"`
}

type TlTrack struct {
	TlID  int   `json:"tlid"`
	Track Track `json:"track"`
}

// Ref is a lightweight reference returned by library.browse
type Ref struct {
	URI  string `json:"uri"`
	Name string `json:"name"`
	Type string `json:"type"` // "track", "album", "artist", "directory", "playlist"
}

type SearchResult struct {
	URI     string   `json:"uri"`
	Tracks  []Track  `json:"tracks"`
	Albums  []Album  `json:"albums"`
	Artists []Artist `json:"artists"`
}

type Image struct {
	URI    string `json:"uri"`
	Width  int    `json:"width"`
	Height int    `json:"height"`
}

type Playlist struct {
	URI       string  `json:"uri"`
	Name      string  `json:"name"`
	Tracks    []Track `json:"tracks"`
	LastMod   int64   `json:"last_modified"`
}

func (t Track) ArtistNames() string {
	if len(t.Artists) == 0 {
		return "Unknown Artist"
	}
	names := t.Artists[0].Name
	for i := 1; i < len(t.Artists); i++ {
		names += ", " + t.Artists[i].Name
	}
	return names
}

func (t Track) AlbumName() string {
	if t.Album == nil {
		return "Unknown Album"
	}
	return t.Album.Name
}

func (t Track) DurationSec() int {
	return t.Length / 1000
}
