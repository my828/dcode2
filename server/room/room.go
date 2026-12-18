// Package room keeps the live state of each open DCode session and relays
// changes between the people in it.
//
// Every connected browser is a Client. The clients of one session share a
// Room, which holds the session's code, whiteboard, language and timer, and
// sends each change to the other clients. Messages are JSON; see inbound
// and the message types below for the protocol.
//
// Code is edited with CodeMirror's collab model: the room is the central
// authority that orders edits. A client sends its edits with the document
// version it has seen; the room accepts them only if that version is
// current, then sends them to every client, the sender included, so all
// apply the same edits in the same order. A client whose push was rejected
// applies the edits it receives and pushes again.
//
// Whiteboard elements merge by Excalidraw's rule: an element replaces the
// copy with the same id if its version is higher, or equal with a lower
// versionNonce.
package room

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"github.com/my828/dcode2/server/sessions"
)

const (
	// sendBuffer is how many messages may wait for a slow client before
	// the room drops it. The client reconnects and starts fresh.
	sendBuffer = 256
	// maxElements caps the number of whiteboard elements, deleted ones included.
	maxElements = 20000
	// maxTimerBytes caps the size of the timer's state.
	maxTimerBytes = 1024
)

var errTooLarge = errors.New("too large")

// Client is one browser connected to a room. Read messages for it from
// Send; when Done is closed the room has dropped it and its connection
// should close.
type Client struct {
	send      chan []byte
	done      chan struct{}
	closeOnce sync.Once
}

func newClient() *Client {
	return &Client{send: make(chan []byte, sendBuffer), done: make(chan struct{})}
}

// Send delivers the messages for this client, in order.
func (c *Client) Send() <-chan []byte { return c.send }

// Done is closed when the room has dropped this client.
func (c *Client) Done() <-chan struct{} { return c.done }

func (c *Client) close() { c.closeOnce.Do(func() { close(c.done) }) }

// Room is the live state of one session.
type Room struct {
	id        sessions.ID
	createdAt time.Time
	store     sessions.Store
	saveDelay time.Duration

	mu        sync.Mutex
	clients   map[*Client]bool
	language  string
	docs      map[string]*doc
	elements  map[string]*element
	order     []string // element ids, in the order they first arrived
	timer     json.RawMessage
	dirty     bool        // changed since the last save
	saveTimer *time.Timer // pending save, or nil

	// saveMu orders saves, so an older snapshot never overwrites a newer one.
	saveMu sync.Mutex
}

// doc is one language's code.
type doc struct {
	text    string
	version int // the number of updates applied since the room opened
}

// element is a whiteboard element as a client sent it.
type element struct {
	raw     json.RawMessage
	version int64
	nonce   int64
}

// elementHeader is the part of an Excalidraw element the room reads.
type elementHeader struct {
	ID           string `json:"id"`
	Version      *int64 `json:"version"`
	VersionNonce *int64 `json:"versionNonce"`
}

func parseElement(raw json.RawMessage) (string, *element, error) {
	var h elementHeader
	if err := json.Unmarshal(raw, &h); err != nil || h.ID == "" || h.Version == nil || h.VersionNonce == nil {
		return "", nil, errors.New("malformed whiteboard element")
	}
	return h.ID, &element{raw: raw, version: *h.Version, nonce: *h.VersionNonce}, nil
}

// newer reports whether e should replace old, by Excalidraw's rule.
func (e *element) newer(old *element) bool {
	return e.version > old.version || e.version == old.version && e.nonce < old.nonce
}

func newRoom(state *sessions.State, store sessions.Store, saveDelay time.Duration) *Room {
	r := &Room{
		id:        state.ID,
		createdAt: state.CreatedAt,
		store:     store,
		saveDelay: saveDelay,
		clients:   map[*Client]bool{},
		language:  state.Language,
		docs:      map[string]*doc{},
		elements:  map[string]*element{},
		timer:     state.Timer,
	}
	if _, ok := languages[r.language]; !ok {
		r.language = defaultLanguage
	}
	for lang, starter := range languages {
		text, ok := state.Code[lang]
		if !ok {
			text = starter
		}
		r.docs[lang] = &doc{text: text}
	}
	for _, raw := range state.Board {
		if id, e, err := parseElement(raw); err == nil {
			if _, seen := r.elements[id]; !seen {
				r.order = append(r.order, id)
			}
			r.elements[id] = e
		}
	}
	return r
}

// Messages from the room to clients.

type docState struct {
	Text    string `json:"text"`
	Version int    `json:"version"`
}

type initMessage struct {
	Type     string              `json:"type"` // "init"
	Docs     map[string]docState `json:"docs"`
	Board    []json.RawMessage   `json:"board"`
	Language string              `json:"language"`
	Timer    json.RawMessage     `json:"timer"`
	Peers    int                 `json:"peers"`
}

type updatesMessage struct {
	Type    string   `json:"type"` // "updates"
	Doc     string   `json:"doc"`
	Updates []update `json:"updates"`
}

type pushedMessage struct {
	Type string `json:"type"` // "pushed"
	Doc  string `json:"doc"`
	OK   bool   `json:"ok"`
}

type boardMessage struct {
	Type     string            `json:"type"` // "board"
	Elements []json.RawMessage `json:"elements"`
}

type setMessage struct {
	Type  string          `json:"type"` // "set"
	Key   string          `json:"key"`
	Value json.RawMessage `json:"value"`
}

type peersMessage struct {
	Type  string `json:"type"` // "peers"
	Count int    `json:"count"`
}

// inbound is any message from a client:
//
//	{"type":"push","doc":"python","version":3,"updates":[{"clientID":"…","changes":[…]}]}
//	{"type":"board","elements":[…]}
//	{"type":"set","key":"language","value":"javascript"}
//	{"type":"set","key":"timer","value":{…}}
type inbound struct {
	Type     string            `json:"type"`
	Doc      string            `json:"doc"`
	Version  int               `json:"version"`
	Updates  []update          `json:"updates"`
	Elements []json.RawMessage `json:"elements"`
	Key      string            `json:"key"`
	Value    json.RawMessage   `json:"value"`
}

// update is one CodeMirror update: the changes, in ChangeSet JSON, and the
// id of the editor that made them.
type update struct {
	ClientID string          `json:"clientID"`
	Changes  json.RawMessage `json:"changes"`
}

// add joins c to the room and sends it the current state.
func (r *Room) add(c *Client) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clients[c] = true

	docs := make(map[string]docState, len(r.docs))
	for lang, d := range r.docs {
		docs[lang] = docState{Text: d.text, Version: d.version}
	}
	r.sendLocked(c, initMessage{
		Type:     "init",
		Docs:     docs,
		Board:    r.boardLocked(),
		Language: r.language,
		Timer:    r.timer,
		Peers:    len(r.clients),
	})
	r.broadcastLocked(peersMessage{Type: "peers", Count: len(r.clients)}, c)
}

// remove takes c out of the room and reports whether the room is now empty.
func (r *Room) remove(c *Client) (empty bool) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.clients[c] {
		delete(r.clients, c)
		c.close()
		r.broadcastLocked(peersMessage{Type: "peers", Count: len(r.clients)}, nil)
	}
	return len(r.clients) == 0
}

// Handle applies a message from c. An error means c broke the protocol and
// its connection should close.
func (r *Room) Handle(c *Client, data []byte) error {
	var msg inbound
	if err := json.Unmarshal(data, &msg); err != nil {
		return fmt.Errorf("malformed message: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()
	if !r.clients[c] {
		return nil // dropped while this message was in flight
	}
	var err error
	switch msg.Type {
	case "push":
		err = r.pushLocked(c, msg)
	case "board":
		err = r.boardChangeLocked(c, msg.Elements)
	case "set":
		err = r.setLocked(c, msg.Key, msg.Value)
	default:
		err = fmt.Errorf("unknown message type %q", msg.Type)
	}
	return err
}

func (r *Room) pushLocked(c *Client, msg inbound) error {
	d, ok := r.docs[msg.Doc]
	if !ok {
		return fmt.Errorf("unknown doc %q", msg.Doc)
	}
	if msg.Version != d.version {
		// The client hasn't seen the latest updates yet. They are already
		// on their way to it; it pushes again once it has applied them.
		r.sendLocked(c, pushedMessage{Type: "pushed", Doc: msg.Doc, OK: false})
		return nil
	}
	text := d.text
	for _, u := range msg.Updates {
		var err error
		if text, err = applyChanges(text, u.Changes); err != nil {
			return fmt.Errorf("doc %q: %w", msg.Doc, err)
		}
	}
	if len(msg.Updates) == 0 {
		r.sendLocked(c, pushedMessage{Type: "pushed", Doc: msg.Doc, OK: true})
		return nil
	}
	d.text = text
	d.version += len(msg.Updates)
	r.changedLocked()
	r.broadcastLocked(updatesMessage{Type: "updates", Doc: msg.Doc, Updates: msg.Updates}, nil)
	r.sendLocked(c, pushedMessage{Type: "pushed", Doc: msg.Doc, OK: true})
	return nil
}

func (r *Room) boardChangeLocked(c *Client, raws []json.RawMessage) error {
	var accepted []json.RawMessage
	for _, raw := range raws {
		id, e, err := parseElement(raw)
		if err != nil {
			return err
		}
		old, exists := r.elements[id]
		if exists && !e.newer(old) {
			continue
		}
		if !exists {
			if len(r.elements) >= maxElements {
				return fmt.Errorf("whiteboard: %w", errTooLarge)
			}
			r.order = append(r.order, id)
		}
		r.elements[id] = e
		accepted = append(accepted, raw)
	}
	if len(accepted) > 0 {
		r.changedLocked()
		r.broadcastLocked(boardMessage{Type: "board", Elements: accepted}, c)
	}
	return nil
}

func (r *Room) setLocked(c *Client, key string, value json.RawMessage) error {
	switch key {
	case "language":
		var lang string
		if err := json.Unmarshal(value, &lang); err != nil {
			return errors.New("language: not a string")
		}
		if _, ok := languages[lang]; !ok {
			return fmt.Errorf("unknown language %q", lang)
		}
		r.language = lang
	case "timer":
		if len(value) > maxTimerBytes {
			return fmt.Errorf("timer: %w", errTooLarge)
		}
		var v map[string]any
		if err := json.Unmarshal(value, &v); err != nil {
			return errors.New("timer: not an object")
		}
		r.timer = value
	default:
		return fmt.Errorf("unknown key %q", key)
	}
	r.changedLocked()
	r.broadcastLocked(setMessage{Type: "set", Key: key, Value: value}, c)
	return nil
}

func (r *Room) boardLocked() []json.RawMessage {
	board := make([]json.RawMessage, 0, len(r.order))
	for _, id := range r.order {
		board = append(board, r.elements[id].raw)
	}
	return board
}

// sendLocked queues msg for c, dropping c if it has fallen too far behind.
func (r *Room) sendLocked(c *Client, msg any) {
	b, err := json.Marshal(msg)
	if err != nil {
		log.Printf("room %s: encoding message: %v", r.id, err)
		return
	}
	r.sendBytesLocked(c, b)
}

func (r *Room) sendBytesLocked(c *Client, b []byte) {
	select {
	case c.send <- b:
	default:
		delete(r.clients, c)
		c.close()
	}
}

// broadcastLocked queues msg for every client except skip.
func (r *Room) broadcastLocked(msg any, skip *Client) {
	b, err := json.Marshal(msg)
	if err != nil {
		log.Printf("room %s: encoding message: %v", r.id, err)
		return
	}
	for c := range r.clients {
		if c != skip {
			r.sendBytesLocked(c, b)
		}
	}
}

// changedLocked marks the room as changed and schedules a save.
func (r *Room) changedLocked() {
	r.dirty = true
	if r.saveTimer == nil {
		r.saveTimer = time.AfterFunc(r.saveDelay, r.flush)
	}
}

// snapshotLocked returns the room's state for the store.
func (r *Room) snapshotLocked() *sessions.State {
	code := make(map[string]string, len(r.docs))
	for lang, d := range r.docs {
		code[lang] = d.text
	}
	return &sessions.State{
		ID:        r.id,
		CreatedAt: r.createdAt,
		Language:  r.language,
		Code:      code,
		Board:     r.boardLocked(),
		Timer:     r.timer,
	}
}

// flush saves the room's state if it changed since the last save.
func (r *Room) flush() {
	r.saveMu.Lock()
	defer r.saveMu.Unlock()

	r.mu.Lock()
	if r.saveTimer != nil {
		r.saveTimer.Stop()
		r.saveTimer = nil
	}
	if !r.dirty {
		r.mu.Unlock()
		return
	}
	state := r.snapshotLocked()
	r.dirty = false
	r.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := r.store.Save(ctx, r.id, state); err != nil {
		log.Printf("room %s: %v", r.id, err)
		r.mu.Lock()
		r.changedLocked() // try again later
		r.mu.Unlock()
	}
}
