package sessions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"
)

// ErrNotFound is returned when a session does not exist or has expired.
var ErrNotFound = errors.New("session not found")

// ErrExists is returned by Store.Add when the ID is already in use.
var ErrExists = errors.New("session already exists")

// DefaultTTL is how long a session lives without being extended.
const DefaultTTL = 48 * time.Hour

// State is what DCode keeps for each session: its identity and the shared
// work everyone in the session sees.
type State struct {
	ID        ID        `json:"id"`
	CreatedAt time.Time `json:"createdAt"`

	// Language is the language the code editor shows, such as "python".
	Language string `json:"language,omitempty"`
	// Code holds each language's code, keyed by language.
	Code map[string]string `json:"code,omitempty"`
	// Board holds the whiteboard's Excalidraw elements as the clients sent
	// them, deleted ones included, so a deletion can't be undone by a client
	// that still has an older copy.
	Board []json.RawMessage `json:"board,omitempty"`
	// Timer is the shared timer's state as the client defines it.
	Timer json.RawMessage `json:"timer,omitempty"`
}

// Store saves session state with an expiry.
type Store interface {
	// Add stores state for a new id, or returns ErrExists if id is in use.
	Add(ctx context.Context, id ID, state *State) error
	// Save stores state for id and resets its expiry.
	Save(ctx context.Context, id ID, state *State) error
	// Get loads the state for id, or returns ErrNotFound.
	Get(ctx context.Context, id ID) (*State, error)
	// Extend resets the expiry of id, or returns ErrNotFound.
	Extend(ctx context.Context, id ID) error
	// Delete removes id, or returns ErrNotFound.
	Delete(ctx context.Context, id ID) error
}

// createAttempts is how many IDs Create tries before giving up. A collision
// is very unlikely, so needing more than one try is rare.
const createAttempts = 5

// Create makes a new session with an unused ID, saves it in store and
// returns its state.
func Create(ctx context.Context, store Store) (*State, error) {
	return create(ctx, store, NewID)
}

func create(ctx context.Context, store Store, newID func() (ID, error)) (*State, error) {
	for i := 0; i < createAttempts; i++ {
		id, err := newID()
		if err != nil {
			return nil, err
		}
		state := &State{ID: id, CreatedAt: time.Now().UTC()}
		err = store.Add(ctx, id, state)
		if errors.Is(err, ErrExists) {
			continue
		}
		if err != nil {
			return nil, err
		}
		return state, nil
	}
	return nil, fmt.Errorf("creating session: no unused id after %d attempts", createAttempts)
}
