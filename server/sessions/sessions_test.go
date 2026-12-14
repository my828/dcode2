package sessions

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func TestNewID(t *testing.T) {
	seen := map[ID]bool{}
	for i := 0; i < 1000; i++ {
		id, err := NewID()
		if err != nil {
			t.Fatal(err)
		}
		if !id.Valid() {
			t.Fatalf("NewID() = %q, not valid", id)
		}
		if seen[id] {
			t.Fatalf("NewID() repeated %q", id)
		}
		seen[id] = true
	}
}

func TestIDValid(t *testing.T) {
	for _, id := range []ID{"aB3xZ9", "AAAAAA", "000000"} {
		if !id.Valid() {
			t.Errorf("ID(%q).Valid() = false, want true", id)
		}
	}
	for _, id := range []ID{"", "abc", "abcdefg", "abc-12", "abc_12", "abc 12", "ab\u00e912"} {
		if id.Valid() {
			t.Errorf("ID(%q).Valid() = true, want false", id)
		}
	}
}

func TestCreateSkipsUsedID(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore(DefaultTTL)
	taken := &State{ID: "Taken1"}
	if err := store.Add(ctx, taken.ID, taken); err != nil {
		t.Fatal(err)
	}
	if err := store.Add(ctx, taken.ID, taken); !errors.Is(err, ErrExists) {
		t.Fatalf("Add(used id) error = %v, want ErrExists", err)
	}

	ids := []ID{"Taken1", "Fresh1"}
	next := func() (ID, error) { id := ids[0]; ids = ids[1:]; return id, nil }
	state, err := create(ctx, store, next)
	if err != nil {
		t.Fatalf("create: %v", err)
	}
	if state.ID != "Fresh1" {
		t.Errorf("create used %q, want Fresh1", state.ID)
	}
	if got, _ := store.Get(ctx, "Taken1"); got == nil || !got.CreatedAt.IsZero() {
		t.Errorf("the existing session was overwritten: %+v", got)
	}
}

// testStore runs the Store contract against any implementation.
func testStore(t *testing.T, store Store) {
	ctx := context.Background()

	state, err := Create(ctx, store)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	got, err := store.Get(ctx, state.ID)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if got.ID != state.ID || !got.CreatedAt.Equal(state.CreatedAt) {
		t.Errorf("Get = %+v, want %+v", got, state)
	}
	if err := store.Add(ctx, state.ID, state); !errors.Is(err, ErrExists) {
		t.Errorf("Add(existing) error = %v, want ErrExists", err)
	}
	if err := store.Extend(ctx, state.ID); err != nil {
		t.Errorf("Extend: %v", err)
	}
	if err := store.Delete(ctx, state.ID); err != nil {
		t.Errorf("Delete: %v", err)
	}

	missing, _ := NewID()
	if _, err := store.Get(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("Get(missing) error = %v, want ErrNotFound", err)
	}
	if err := store.Extend(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("Extend(missing) error = %v, want ErrNotFound", err)
	}
	if err := store.Delete(ctx, missing); !errors.Is(err, ErrNotFound) {
		t.Errorf("Delete(missing) error = %v, want ErrNotFound", err)
	}
}

func TestMemoryStore(t *testing.T) {
	testStore(t, NewMemoryStore(DefaultTTL))
}

func TestMemoryStoreExpiry(t *testing.T) {
	ctx := context.Background()
	store := NewMemoryStore(time.Hour)
	now := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	store.now = func() time.Time { return now }

	state, err := Create(ctx, store)
	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(50 * time.Minute)
	if err := store.Extend(ctx, state.ID); err != nil {
		t.Fatalf("Extend before expiry: %v", err)
	}
	now = now.Add(50 * time.Minute) // 100 minutes in, but extended at 50
	if _, err := store.Get(ctx, state.ID); err != nil {
		t.Fatalf("Get after extend: %v", err)
	}
	now = now.Add(time.Hour)
	if _, err := store.Get(ctx, state.ID); !errors.Is(err, ErrNotFound) {
		t.Fatalf("Get after expiry error = %v, want ErrNotFound", err)
	}
}

func TestRedisStore(t *testing.T) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		t.Skip("REDIS_ADDR not set")
	}
	client := redis.NewClient(&redis.Options{Addr: addr})
	t.Cleanup(func() { client.Close() })
	testStore(t, NewRedisStore(client, time.Minute))
}
