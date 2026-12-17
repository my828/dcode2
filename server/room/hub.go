package room

import (
	"context"
	"sync"
	"time"

	"github.com/my828/dcode2/server/sessions"
)

// DefaultSaveDelay is how long a room waits after a change before saving,
// so a burst of edits becomes one write to the store.
const DefaultSaveDelay = 2 * time.Second

// Hub holds the open rooms. A room opens when its first client joins and
// closes, after saving, when its last client leaves.
type Hub struct {
	store     sessions.Store
	saveDelay time.Duration

	mu    sync.Mutex
	rooms map[sessions.ID]*Room
}

// NewHub returns a Hub that loads and saves sessions in store, waiting
// saveDelay after a change before saving.
func NewHub(store sessions.Store, saveDelay time.Duration) *Hub {
	return &Hub{store: store, saveDelay: saveDelay, rooms: map[sessions.ID]*Room{}}
}

// Join adds a new client to the session's room, opening the room if needed.
// The client's first message is the session's current state. It returns
// sessions.ErrNotFound if the session does not exist.
func (h *Hub) Join(ctx context.Context, id sessions.ID) (*Room, *Client, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	r, ok := h.rooms[id]
	if !ok {
		state, err := h.store.Get(ctx, id)
		if err != nil {
			return nil, nil, err
		}
		r = newRoom(state, h.store, h.saveDelay)
		h.rooms[id] = r
	}
	c := newClient()
	r.add(c)
	return r, c, nil
}

// Leave removes c from r. If r is then empty, it saves r and closes it.
func (h *Hub) Leave(r *Room, c *Client) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if r.remove(c) && h.rooms[r.id] == r {
		// Saving while holding h.mu means a client that joins next loads
		// the saved state, not an older copy.
		r.flush()
		delete(h.rooms, r.id)
	}
}

// Flush saves every open room that has unsaved changes, for example before
// the server shuts down.
func (h *Hub) Flush() {
	h.mu.Lock()
	defer h.mu.Unlock()
	for _, r := range h.rooms {
		r.flush()
	}
}
