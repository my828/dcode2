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
	for _, id := range []ID{"", "abc", "not a valid id!!!!!!!!", "AAAAAAAAAAAAAAAAAAAAAAAA"} {
		if id.Valid() {
			t.Errorf("ID(%q).Valid() = true, want false", id)
		}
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
