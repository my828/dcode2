package sessions

import (
	"context"
	"errors"
	"time"
)

// ErrNotFound is returned when a session does not exist or has expired.
var ErrNotFound = errors.New("session not found")

// DefaultTTL is how long a session lives without being extended.
const DefaultTTL = 48 * time.Hour

// State is what DCode keeps for each session.
type State struct {
	ID        ID        `json:"id"`
	CreatedAt time.Time `json:"createdAt"`
}

// Store saves session state with an expiry.
type Store interface {
	// Save stores state for id and resets its expiry.
	Save(ctx context.Context, id ID, state *State) error
	// Get loads the state for id, or returns ErrNotFound.
	Get(ctx context.Context, id ID) (*State, error)
	// Extend resets the expiry of id, or returns ErrNotFound.
	Extend(ctx context.Context, id ID) error
	// Delete removes id, or returns ErrNotFound.
	Delete(ctx context.Context, id ID) error
}

// Create makes a new session, saves it in store and returns its state.
func Create(ctx context.Context, store Store) (*State, error) {
	id, err := NewID()
	if err != nil {
		return nil, err
	}
	state := &State{ID: id, CreatedAt: time.Now().UTC()}
	if err := store.Save(ctx, id, state); err != nil {
		return nil, err
	}
	return state, nil
}
