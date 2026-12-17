package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/coder/websocket"
	"github.com/my828/dcode2/server/room"
	"github.com/my828/dcode2/server/sessions"
)

func newTestServer(t *testing.T, opts Options) *httptest.Server {
	t.Helper()
	store := sessions.NewMemoryStore(time.Hour)
	srv := httptest.NewServer(New(store, room.NewHub(store, time.Hour), opts))
	t.Cleanup(srv.Close)
	return srv
}

func createSession(t *testing.T, srv *httptest.Server) string {
	t.Helper()
	resp, err := http.Post(srv.URL+"/api/sessions", "", nil)
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusCreated {
		t.Fatalf("POST /api/sessions: %s", resp.Status)
	}
	var body struct{ ID string }
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	if !sessions.ID(body.ID).Valid() {
		t.Fatalf("created id %q is not valid", body.ID)
	}
	return body.ID
}

func TestSessions(t *testing.T) {
	srv := newTestServer(t, Options{})
	id := createSession(t, srv)

	for path, want := range map[string]int{
		"/api/sessions/" + id:  http.StatusOK,
		"/api/sessions/Nope12": http.StatusNotFound,
		"/api/sessions/bad-id": http.StatusNotFound,
		"/api/nothing":         http.StatusNotFound,
	} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		resp.Body.Close()
		if resp.StatusCode != want {
			t.Errorf("GET %s: %d, want %d", path, resp.StatusCode, want)
		}
	}
}

func dial(t *testing.T, srv *httptest.Server, id string) *websocket.Conn {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/sessions/" + id + "/ws"
	conn, _, err := websocket.Dial(ctx, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.CloseNow() })
	return conn
}

func read(t *testing.T, conn *websocket.Conn) map[string]any {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_, b, err := conn.Read(ctx)
	if err != nil {
		t.Fatal(err)
	}
	var m map[string]any
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatal(err)
	}
	return m
}

func write(t *testing.T, conn *websocket.Conn, msg string) {
	t.Helper()
	if err := conn.Write(context.Background(), websocket.MessageText, []byte(msg)); err != nil {
		t.Fatal(err)
	}
}

func TestWebSocketSync(t *testing.T) {
	srv := newTestServer(t, Options{})
	id := createSession(t, srv)

	a := dial(t, srv, id)
	if m := read(t, a); m["type"] != "init" {
		t.Fatalf("a's first message = %v, want init", m)
	}
	b := dial(t, srv, id)
	if m := read(t, b); m["type"] != "init" || m["peers"] != 2.0 {
		t.Fatalf("b's first message = %v, want init with 2 peers", m)
	}
	if m := read(t, a); m["type"] != "peers" {
		t.Fatalf("a got %v, want peers", m)
	}

	write(t, a, `{"type":"board","elements":[{"id":"e1","version":1,"versionNonce":7,"type":"rectangle"}]}`)
	m := read(t, b)
	if m["type"] != "board" {
		t.Fatalf("b got %v, want board", m)
	}
	if el := m["elements"].([]any)[0].(map[string]any); el["type"] != "rectangle" {
		t.Errorf("b got element %v", el)
	}

	// A protocol error closes the connection.
	write(t, b, `{"type":"dance"}`)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if _, _, err := b.Read(ctx); websocket.CloseStatus(err) != websocket.StatusPolicyViolation {
		t.Errorf("after a bad message, read error = %v, want a policy violation close", err)
	}
	if m := read(t, a); m["type"] != "peers" || m["count"] != 1.0 {
		t.Errorf("a got %v, want peers 1", m)
	}
}

func TestWebSocketMissingSession(t *testing.T) {
	srv := newTestServer(t, Options{})
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	url := "ws" + strings.TrimPrefix(srv.URL, "http") + "/api/sessions/Nope12/ws"
	_, resp, err := websocket.Dial(ctx, url, nil)
	if err == nil || resp == nil || resp.StatusCode != http.StatusNotFound {
		t.Fatalf("dial missing session: err %v, resp %v; want 404", err, resp)
	}
}

func TestStaticFallback(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "index.html"), []byte("<p>app</p>"), 0o644)
	os.WriteFile(filepath.Join(dir, "app.js"), []byte("js"), 0o644)
	srv := newTestServer(t, Options{StaticDir: dir})

	for path, want := range map[string]string{"/": "<p>app</p>", "/s/abc123": "<p>app</p>", "/app.js": "js"} {
		resp, err := http.Get(srv.URL + path)
		if err != nil {
			t.Fatal(err)
		}
		b, _ := io.ReadAll(resp.Body)
		resp.Body.Close()
		if string(b) != want {
			t.Errorf("GET %s = %q, want %q", path, b, want)
		}
	}
}
