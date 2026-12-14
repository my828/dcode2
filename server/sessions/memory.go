package sessions

import (
	"context"
	"sync"
	"time"
)

// MemoryStore is an in-memory Store for tests and local development.
type MemoryStore struct {
	mu      sync.Mutex
	ttl     time.Duration
	now     func() time.Time
	entries map[ID]memoryEntry
}

type memoryEntry struct {
	state   State
	expires time.Time
}

// NewMemoryStore returns a MemoryStore whose sessions expire after ttl.
func NewMemoryStore(ttl time.Duration) *MemoryStore {
	return &MemoryStore{ttl: ttl, now: time.Now, entries: map[ID]memoryEntry{}}
}

// live returns the entry for id if it exists and has not expired.
// The caller must hold s.mu.
func (s *MemoryStore) live(id ID) (memoryEntry, bool) {
	e, ok := s.entries[id]
	if !ok {
		return e, false
	}
	if !s.now().Before(e.expires) {
		delete(s.entries, id)
		return e, false
	}
	return e, true
}

func (s *MemoryStore) Add(_ context.Context, id ID, state *State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.live(id); ok {
		return ErrExists
	}
	s.entries[id] = memoryEntry{state: *state, expires: s.now().Add(s.ttl)}
	return nil
}

func (s *MemoryStore) Save(_ context.Context, id ID, state *State) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.entries[id] = memoryEntry{state: *state, expires: s.now().Add(s.ttl)}
	return nil
}

func (s *MemoryStore) Get(_ context.Context, id ID) (*State, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.live(id)
	if !ok {
		return nil, ErrNotFound
	}
	state := e.state
	return &state, nil
}

func (s *MemoryStore) Extend(_ context.Context, id ID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.live(id)
	if !ok {
		return ErrNotFound
	}
	e.expires = s.now().Add(s.ttl)
	s.entries[id] = e
	return nil
}

func (s *MemoryStore) Delete(_ context.Context, id ID) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.live(id); !ok {
		return ErrNotFound
	}
	delete(s.entries, id)
	return nil
}
