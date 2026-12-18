// Package api serves DCode's HTTP API and the WebSocket that keeps a
// session in sync between browsers.
//
//	POST /api/sessions          create a session; responds {"id": "…"}
//	GET  /api/sessions/{id}     200 if the session exists, 404 if not
//	GET  /api/sessions/{id}/ws  WebSocket; see package room for the messages
//
// With Options.StaticDir set, it also serves the built client, sending
// index.html for any other path so the client's routes work on reload.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"time"

	"github.com/coder/websocket"
	"github.com/my828/dcode2/server/room"
	"github.com/my828/dcode2/server/sessions"
)

const (
	// maxMessageBytes caps one WebSocket message from a client. A large
	// whiteboard sent at once is the biggest message.
	maxMessageBytes = 8 << 20
	writeTimeout    = 10 * time.Second
	pingInterval    = 30 * time.Second
)

// Options configures the server.
type Options struct {
	// StaticDir, if set, is the built client (client/dist) to serve.
	StaticDir string
	// OriginPatterns lists other hosts, such as "localhost:5173", whose
	// pages may open the WebSocket. Pages from the server's own host
	// always may.
	OriginPatterns []string
}

type server struct {
	store sessions.Store
	hub   *room.Hub
	opts  Options
}

// New returns the handler for the API, using store for sessions and hub for
// the live rooms.
func New(store sessions.Store, hub *room.Hub, opts Options) http.Handler {
	s := &server{store: store, hub: hub, opts: opts}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/sessions", s.createSession)
	mux.HandleFunc("GET /api/sessions/{id}", s.getSession)
	mux.HandleFunc("GET /api/sessions/{id}/ws", s.connect)
	mux.HandleFunc("/api/", func(w http.ResponseWriter, r *http.Request) {
		writeError(w, http.StatusNotFound, "not found")
	})
	if opts.StaticDir != "" {
		mux.Handle("/", spa(opts.StaticDir))
	}
	return mux
}

func (s *server) createSession(w http.ResponseWriter, r *http.Request) {
	state, err := sessions.Create(r.Context(), s.store)
	if err != nil {
		log.Printf("creating session: %v", err)
		writeError(w, http.StatusInternalServerError, "could not create a session")
		return
	}
	writeJSON(w, http.StatusCreated, map[string]string{"id": state.ID.String()})
}

func (s *server) getSession(w http.ResponseWriter, r *http.Request) {
	id := sessions.ID(r.PathValue("id"))
	if !id.Valid() {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	if _, err := s.store.Get(r.Context(), id); err != nil {
		s.sessionError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"id": id.String()})
}

func (s *server) sessionError(w http.ResponseWriter, err error) {
	if errors.Is(err, sessions.ErrNotFound) {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	log.Printf("loading session: %v", err)
	writeError(w, http.StatusInternalServerError, "could not load the session")
}

// connect upgrades to a WebSocket and relays messages between the browser
// and the session's room until either side closes.
func (s *server) connect(w http.ResponseWriter, r *http.Request) {
	id := sessions.ID(r.PathValue("id"))
	if !id.Valid() {
		writeError(w, http.StatusNotFound, "session not found")
		return
	}
	rm, client, err := s.hub.Join(r.Context(), id)
	if err != nil {
		s.sessionError(w, err)
		return
	}
	defer s.hub.Leave(rm, client)

	conn, err := websocket.Accept(w, r, &websocket.AcceptOptions{OriginPatterns: s.opts.OriginPatterns})
	if err != nil {
		return // Accept has already written the response.
	}
	defer conn.CloseNow()
	conn.SetReadLimit(maxMessageBytes)

	ctx, cancel := context.WithCancel(r.Context())
	defer cancel()
	go writeLoop(ctx, cancel, conn, client)

	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return
		}
		if err := rm.Handle(client, data); err != nil {
			conn.Close(websocket.StatusPolicyViolation, err.Error())
			return
		}
	}
}

// writeLoop sends the room's messages to the browser and pings it so idle
// connections stay open through proxies.
func writeLoop(ctx context.Context, cancel context.CancelFunc, conn *websocket.Conn, client *room.Client) {
	defer cancel()
	ping := time.NewTicker(pingInterval)
	defer ping.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-client.Done():
			conn.Close(websocket.StatusTryAgainLater, "fell behind")
			return
		case msg := <-client.Send():
			wctx, wcancel := context.WithTimeout(ctx, writeTimeout)
			err := conn.Write(wctx, websocket.MessageText, msg)
			wcancel()
			if err != nil {
				return
			}
		case <-ping.C:
			go func() {
				pctx, pcancel := context.WithTimeout(ctx, writeTimeout)
				defer pcancel()
				if err := conn.Ping(pctx); err != nil {
					cancel()
				}
			}()
		}
	}
}

// spa serves files from dir, and index.html for paths that aren't files.
func spa(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Join(dir, filepath.FromSlash(path.Clean("/"+r.URL.Path)))
		if info, err := os.Stat(name); err != nil || info.IsDir() {
			http.ServeFile(w, r, filepath.Join(dir, "index.html"))
			return
		}
		files.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}
