package sessions

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// RedisStore is a Store backed by Redis. Each session is a JSON value
// under the key "sid:<id>" with a TTL.
type RedisStore struct {
	client *redis.Client
	ttl    time.Duration
}

// NewRedisStore returns a RedisStore whose sessions expire after ttl.
func NewRedisStore(client *redis.Client, ttl time.Duration) *RedisStore {
	return &RedisStore{client: client, ttl: ttl}
}

func redisKey(id ID) string { return "sid:" + string(id) }

func (s *RedisStore) Add(ctx context.Context, id ID, state *State) error {
	b, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encoding session %s: %w", id, err)
	}
	// SET NX writes only if the key doesn't exist, so a new session can
	// never replace one that is already using the same ID.
	ok, err := s.client.SetNX(ctx, redisKey(id), b, s.ttl).Result()
	if err != nil {
		return fmt.Errorf("adding session %s: %w", id, err)
	}
	if !ok {
		return ErrExists
	}
	return nil
}

func (s *RedisStore) Save(ctx context.Context, id ID, state *State) error {
	b, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("encoding session %s: %w", id, err)
	}
	if err := s.client.Set(ctx, redisKey(id), b, s.ttl).Err(); err != nil {
		return fmt.Errorf("saving session %s: %w", id, err)
	}
	return nil
}

func (s *RedisStore) Get(ctx context.Context, id ID) (*State, error) {
	b, err := s.client.Get(ctx, redisKey(id)).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, ErrNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("loading session %s: %w", id, err)
	}
	state := &State{}
	if err := json.Unmarshal(b, state); err != nil {
		return nil, fmt.Errorf("decoding session %s: %w", id, err)
	}
	return state, nil
}

func (s *RedisStore) Extend(ctx context.Context, id ID) error {
	ok, err := s.client.Expire(ctx, redisKey(id), s.ttl).Result()
	if err != nil {
		return fmt.Errorf("extending session %s: %w", id, err)
	}
	if !ok {
		return ErrNotFound
	}
	return nil
}

func (s *RedisStore) Delete(ctx context.Context, id ID) error {
	n, err := s.client.Del(ctx, redisKey(id)).Result()
	if err != nil {
		return fmt.Errorf("deleting session %s: %w", id, err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}
