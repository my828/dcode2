// Command dcode runs the DCode server.
//
// It is configured with environment variables:
//
//	PORT             port to listen on (default 8080)
//	REDIS_ADDR       Redis address, such as localhost:6379, or a redis://
//	                 or rediss:// URL. Without it, sessions are kept in
//	                 memory and lost on restart.
//	STATIC_DIR       built client to serve, such as ../client/dist
//	ALLOWED_ORIGINS  comma-separated hosts whose pages may connect, besides
//	                 the server's own, such as localhost:5173
package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/my828/dcode2/server/api"
	"github.com/my828/dcode2/server/room"
	"github.com/my828/dcode2/server/sessions"
	"github.com/redis/go-redis/v9"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	store, err := newStore(ctx)
	if err != nil {
		log.Fatal(err)
	}
	hub := room.NewHub(store, room.DefaultSaveDelay)

	var origins []string
	for _, o := range strings.Split(os.Getenv("ALLOWED_ORIGINS"), ",") {
		if o = strings.TrimSpace(o); o != "" {
			origins = append(origins, o)
		}
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	srv := &http.Server{
		Addr: ":" + port,
		Handler: api.New(store, hub, api.Options{
			StaticDir:      os.Getenv("STATIC_DIR"),
			OriginPatterns: origins,
		}),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		<-ctx.Done()
		shutdown, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		srv.Shutdown(shutdown)
	}()

	log.Printf("DCode server listening on :%s", port)
	if err := srv.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
	// Open WebSockets don't stop Shutdown, so save their rooms here.
	hub.Flush()
}

func newStore(ctx context.Context) (sessions.Store, error) {
	addr := os.Getenv("REDIS_ADDR")
	if addr == "" {
		log.Print("REDIS_ADDR is not set: keeping sessions in memory")
		return sessions.NewMemoryStore(sessions.DefaultTTL), nil
	}
	opts := &redis.Options{Addr: addr}
	if strings.Contains(addr, "://") {
		var err error
		if opts, err = redis.ParseURL(addr); err != nil {
			return nil, err
		}
	}
	client := redis.NewClient(opts)
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, err
	}
	return sessions.NewRedisStore(client, sessions.DefaultTTL), nil
}
