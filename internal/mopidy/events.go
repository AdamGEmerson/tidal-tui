package mopidy

import "encoding/json"

type EventType string

const (
	EventTrackPlaybackStarted  EventType = "track_playback_started"
	EventTrackPlaybackEnded    EventType = "track_playback_ended"
	EventTrackPlaybackPaused   EventType = "track_playback_paused"
	EventTrackPlaybackResumed  EventType = "track_playback_resumed"
	EventPlaybackStateChanged  EventType = "playback_state_changed"
	EventTracklistChanged      EventType = "tracklist_changed"
	EventVolumeChanged         EventType = "volume_changed"
	EventMuteChanged           EventType = "mute_changed"
	EventSeeked                EventType = "seeked"
	EventStreamTitleChanged    EventType = "stream_title_changed"
)

type Event struct {
	Type EventType       `json:"event"`
	Data json.RawMessage `json:"-"`
}

type TrackPlaybackEvent struct {
	TlTrack      TlTrack `json:"tl_track"`
	TimePosition int     `json:"time_position"`
}

type PlaybackStateEvent struct {
	OldState string `json:"old_state"`
	NewState string `json:"new_state"`
}

type VolumeChangedEvent struct {
	Volume int `json:"volume"`
}

type MuteChangedEvent struct {
	Mute bool `json:"mute"`
}

type SeekedEvent struct {
	TimePosition int `json:"time_position"`
}

func ParseEvent(raw json.RawMessage) (Event, error) {
	var evt Event
	if err := json.Unmarshal(raw, &evt); err != nil {
		return evt, err
	}
	evt.Data = raw
	return evt, nil
}

func (e Event) AsTrackPlayback() (TrackPlaybackEvent, error) {
	var data TrackPlaybackEvent
	err := json.Unmarshal(e.Data, &data)
	return data, err
}

func (e Event) AsPlaybackState() (PlaybackStateEvent, error) {
	var data PlaybackStateEvent
	err := json.Unmarshal(e.Data, &data)
	return data, err
}

func (e Event) AsVolumeChanged() (VolumeChangedEvent, error) {
	var data VolumeChangedEvent
	err := json.Unmarshal(e.Data, &data)
	return data, err
}

func (e Event) AsMuteChanged() (MuteChangedEvent, error) {
	var data MuteChangedEvent
	err := json.Unmarshal(e.Data, &data)
	return data, err
}

func (e Event) AsSeeked() (SeekedEvent, error) {
	var data SeekedEvent
	err := json.Unmarshal(e.Data, &data)
	return data, err
}
