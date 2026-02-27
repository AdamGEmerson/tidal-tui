package mopidy

import (
	"encoding/json"
	"fmt"
	"log"
	"sync"
	"sync/atomic"
	"time"

	"github.com/gorilla/websocket"
)

type rpcRequest struct {
	JSONRPC string `json:"jsonrpc"`
	ID      int64  `json:"id"`
	Method  string `json:"method"`
	Params  any    `json:"params,omitempty"`
}

type rpcResponse struct {
	JSONRPC string          `json:"jsonrpc"`
	ID      *int64          `json:"id"`
	Result  json.RawMessage `json:"result"`
	Error   *rpcError       `json:"error"`
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

func (e *rpcError) Error() string {
	return fmt.Sprintf("mopidy rpc error %d: %s", e.Code, e.Message)
}

type pendingCall struct {
	result chan rpcResponse
}

type Client struct {
	url       string
	conn      *websocket.Conn
	mu        sync.Mutex
	nextID    atomic.Int64
	pending   map[int64]*pendingCall
	pendingMu sync.Mutex
	events    chan Event
	done      chan struct{}
	closed    atomic.Bool
}

func NewClient(url string) *Client {
	c := &Client{
		url:     url,
		pending: make(map[int64]*pendingCall),
		events:  make(chan Event, 64),
		done:    make(chan struct{}),
	}
	c.nextID.Store(1)
	return c
}

func (c *Client) Connect() error {
	conn, _, err := websocket.DefaultDialer.Dial(c.url, nil)
	if err != nil {
		return fmt.Errorf("connecting to mopidy at %s: %w", c.url, err)
	}
	c.conn = conn
	go c.readLoop()
	return nil
}

func (c *Client) Events() <-chan Event {
	return c.events
}

func (c *Client) Close() {
	if c.closed.CompareAndSwap(false, true) {
		close(c.done)
		if c.conn != nil {
			c.conn.Close()
		}
	}
}

func (c *Client) Call(method string, params map[string]any) (json.RawMessage, error) {
	id := c.nextID.Add(1) - 1

	req := rpcRequest{
		JSONRPC: "2.0",
		ID:      id,
		Method:  method,
		Params:  params,
	}

	pc := &pendingCall{
		result: make(chan rpcResponse, 1),
	}
	c.pendingMu.Lock()
	c.pending[id] = pc
	c.pendingMu.Unlock()

	c.mu.Lock()
	err := c.conn.WriteJSON(req)
	c.mu.Unlock()
	if err != nil {
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return nil, fmt.Errorf("sending rpc request: %w", err)
	}

	select {
	case resp := <-pc.result:
		if resp.Error != nil {
			return nil, resp.Error
		}
		return resp.Result, nil
	case <-time.After(10 * time.Second):
		c.pendingMu.Lock()
		delete(c.pending, id)
		c.pendingMu.Unlock()
		return nil, fmt.Errorf("rpc call %q timed out", method)
	case <-c.done:
		return nil, fmt.Errorf("client closed")
	}
}

// CallVoid calls a method and discards the result.
func (c *Client) CallVoid(method string, params map[string]any) error {
	_, err := c.Call(method, params)
	return err
}

func (c *Client) readLoop() {
	defer func() {
		c.pendingMu.Lock()
		for id, pc := range c.pending {
			close(pc.result)
			delete(c.pending, id)
		}
		c.pendingMu.Unlock()
	}()

	for {
		select {
		case <-c.done:
			return
		default:
		}

		_, message, err := c.conn.ReadMessage()
		if err != nil {
			if !c.closed.Load() {
				log.Printf("mopidy read error: %v", err)
			}
			return
		}

		var raw map[string]json.RawMessage
		if err := json.Unmarshal(message, &raw); err != nil {
			continue
		}

		if _, hasEvent := raw["event"]; hasEvent {
			evt, err := ParseEvent(message)
			if err == nil {
				select {
				case c.events <- evt:
				default:
					// drop event if channel full
				}
			}
			continue
		}

		var resp rpcResponse
		if err := json.Unmarshal(message, &resp); err != nil {
			continue
		}
		if resp.ID != nil {
			c.pendingMu.Lock()
			if pc, ok := c.pending[*resp.ID]; ok {
				pc.result <- resp
				delete(c.pending, *resp.ID)
			}
			c.pendingMu.Unlock()
		}
	}
}

// Helper methods for common Mopidy API calls

func (c *Client) GetState() (string, error) {
	result, err := c.Call("core.playback.get_state", nil)
	if err != nil {
		return "", err
	}
	var state string
	err = json.Unmarshal(result, &state)
	return state, err
}

func (c *Client) Play(tlID *int) error {
	params := map[string]any{}
	if tlID != nil {
		params["tlid"] = *tlID
	}
	return c.CallVoid("core.playback.play", params)
}

func (c *Client) Pause() error {
	return c.CallVoid("core.playback.pause", nil)
}

func (c *Client) Resume() error {
	return c.CallVoid("core.playback.resume", nil)
}

func (c *Client) Stop() error {
	return c.CallVoid("core.playback.stop", nil)
}

func (c *Client) Next() error {
	return c.CallVoid("core.playback.next", nil)
}

func (c *Client) Previous() error {
	return c.CallVoid("core.playback.previous", nil)
}

func (c *Client) Seek(timePosition int) error {
	return c.CallVoid("core.playback.seek", map[string]any{
		"time_position": timePosition,
	})
}

func (c *Client) GetTimePosition() (int, error) {
	result, err := c.Call("core.playback.get_time_position", nil)
	if err != nil {
		return 0, err
	}
	var pos int
	err = json.Unmarshal(result, &pos)
	return pos, err
}

func (c *Client) GetCurrentTrack() (*Track, error) {
	result, err := c.Call("core.playback.get_current_track", nil)
	if err != nil {
		return nil, err
	}
	if string(result) == "null" {
		return nil, nil
	}
	var track Track
	err = json.Unmarshal(result, &track)
	return &track, err
}

func (c *Client) GetVolume() (int, error) {
	result, err := c.Call("core.mixer.get_volume", nil)
	if err != nil {
		return 0, err
	}
	var vol int
	err = json.Unmarshal(result, &vol)
	return vol, err
}

func (c *Client) SetVolume(volume int) error {
	return c.CallVoid("core.mixer.set_volume", map[string]any{
		"volume": volume,
	})
}

func (c *Client) GetMute() (bool, error) {
	result, err := c.Call("core.mixer.get_mute", nil)
	if err != nil {
		return false, err
	}
	var mute bool
	err = json.Unmarshal(result, &mute)
	return mute, err
}

func (c *Client) SetMute(mute bool) error {
	return c.CallVoid("core.mixer.set_mute", map[string]any{
		"mute": mute,
	})
}

func (c *Client) Browse(uri *string) ([]Ref, error) {
	params := map[string]any{}
	if uri != nil {
		params["uri"] = *uri
	}
	result, err := c.Call("core.library.browse", params)
	if err != nil {
		return nil, err
	}
	var refs []Ref
	err = json.Unmarshal(result, &refs)
	return refs, err
}

func (c *Client) Search(query map[string][]string, uris []string) ([]SearchResult, error) {
	params := map[string]any{"query": query}
	if len(uris) > 0 {
		params["uris"] = uris
	}
	result, err := c.Call("core.library.search", params)
	if err != nil {
		return nil, err
	}
	var results []SearchResult
	err = json.Unmarshal(result, &results)
	return results, err
}

func (c *Client) GetTlTracks() ([]TlTrack, error) {
	result, err := c.Call("core.tracklist.get_tl_tracks", nil)
	if err != nil {
		return nil, err
	}
	var tracks []TlTrack
	err = json.Unmarshal(result, &tracks)
	return tracks, err
}

func (c *Client) TracklistAdd(uris []string, atPosition *int) ([]TlTrack, error) {
	params := map[string]any{"uris": uris}
	if atPosition != nil {
		params["at_position"] = *atPosition
	}
	result, err := c.Call("core.tracklist.add", params)
	if err != nil {
		return nil, err
	}
	var tracks []TlTrack
	err = json.Unmarshal(result, &tracks)
	return tracks, err
}

func (c *Client) TracklistRemove(criteria map[string][]int) ([]TlTrack, error) {
	result, err := c.Call("core.tracklist.remove", map[string]any{"criteria": criteria})
	if err != nil {
		return nil, err
	}
	var tracks []TlTrack
	err = json.Unmarshal(result, &tracks)
	return tracks, err
}

func (c *Client) TracklistClear() error {
	return c.CallVoid("core.tracklist.clear", nil)
}

func (c *Client) TracklistShuffle() error {
	return c.CallVoid("core.tracklist.shuffle", nil)
}

func (c *Client) TracklistMove(start, end, toPosition int) error {
	return c.CallVoid("core.tracklist.move", map[string]any{
		"start":       start,
		"end":         end,
		"to_position": toPosition,
	})
}

func (c *Client) GetPlaylists() ([]Ref, error) {
	result, err := c.Call("core.playlists.as_list", nil)
	if err != nil {
		return nil, err
	}
	var refs []Ref
	err = json.Unmarshal(result, &refs)
	return refs, err
}

func (c *Client) GetPlaylistItems(uri string) (*Playlist, error) {
	result, err := c.Call("core.playlists.lookup", map[string]any{"uri": uri})
	if err != nil {
		return nil, err
	}
	if string(result) == "null" {
		return nil, nil
	}
	var pl Playlist
	err = json.Unmarshal(result, &pl)
	return &pl, err
}

func (c *Client) GetImages(uris []string) (map[string][]Image, error) {
	result, err := c.Call("core.library.get_images", map[string]any{"uris": uris})
	if err != nil {
		return nil, err
	}
	var images map[string][]Image
	err = json.Unmarshal(result, &images)
	return images, err
}
