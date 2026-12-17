package room

import (
	"context"
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/my828/dcode2/server/sessions"
)

func TestApplyChanges(t *testing.T) {
	tests := []struct {
		doc, changes, want string
	}{
		{"hello", `[5,[0," world"]]`, "hello world"},
		{"hello", `[[5,"bye"]]`, "bye"},
		{"hello", `[1,[3],1]`, "ho"},
		{"ab", `[1,[0,"",""],1]`, "a\nb"},
		{"", `[[0,"line 1","line 2"]]`, "line 1\nline 2"},
		// "😀" is two UTF-16 code units, as CodeMirror counts it.
		{"😀x", `[2,[1,"y"]]`, "😀y"},
	}
	for _, tt := range tests {
		got, err := applyChanges(tt.doc, json.RawMessage(tt.changes))
		if err != nil || got != tt.want {
			t.Errorf("applyChanges(%q, %s) = %q, %v; want %q", tt.doc, tt.changes, got, err, tt.want)
		}
	}

	for _, bad := range []string{`[4]`, `[6]`, `[[6]]`, `[1,[-1]]`, `["x"]`, `{}`, `[[]]`, `[[0,5],5]`} {
		if _, err := applyChanges("hello", json.RawMessage(bad)); err == nil {
			t.Errorf("applyChanges(%q, %s) succeeded, want an error", "hello", bad)
		}
	}
}

// recv returns c's next message, decoded.
func recv(t *testing.T, c *Client) map[string]any {
	t.Helper()
	select {
	case b := <-c.Send():
		var m map[string]any
		if err := json.Unmarshal(b, &m); err != nil {
			t.Fatal(err)
		}
		return m
	case <-time.After(time.Second):
		t.Fatal("no message")
		return nil
	}
}

func expectNone(t *testing.T, c *Client) {
	t.Helper()
	select {
	case b := <-c.Send():
		t.Fatalf("unexpected message %s", b)
	default:
	}
}

func newTestHub(t *testing.T) (*Hub, sessions.Store, sessions.ID) {
	t.Helper()
	store := sessions.NewMemoryStore(time.Hour)
	state, err := sessions.Create(context.Background(), store)
	if err != nil {
		t.Fatal(err)
	}
	return NewHub(store, time.Hour), store, state.ID
}

func join(t *testing.T, h *Hub, id sessions.ID) (*Room, *Client) {
	t.Helper()
	r, c, err := h.Join(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	return r, c
}

func TestJoinSendsState(t *testing.T) {
	h, _, id := newTestHub(t)
	_, a := join(t, h, id)

	init := recv(t, a)
	if init["type"] != "init" || init["language"] != "python" || init["peers"] != 1.0 {
		t.Fatalf("init = %v", init)
	}
	docs := init["docs"].(map[string]any)
	py := docs["python"].(map[string]any)
	if py["text"] != languages["python"] || py["version"] != 0.0 {
		t.Errorf("python doc = %v, want the starter code at version 0", py)
	}

	_, b := join(t, h, id)
	if m := recv(t, a); m["type"] != "peers" || m["count"] != 2.0 {
		t.Errorf("a got %v, want peers 2", m)
	}
	if m := recv(t, b); m["peers"] != 2.0 {
		t.Errorf("b init peers = %v, want 2", m["peers"])
	}
}

func TestJoinMissingSession(t *testing.T) {
	h, _, _ := newTestHub(t)
	if _, _, err := h.Join(context.Background(), "Nope12"); err != sessions.ErrNotFound {
		t.Fatalf("Join(missing) error = %v, want ErrNotFound", err)
	}
}

func TestPush(t *testing.T) {
	h, _, id := newTestHub(t)
	r, a := join(t, h, id)
	_, b := join(t, h, id)
	recv(t, a) // init
	recv(t, a) // peers
	recv(t, b) // init

	n := len(languages["python"])
	push := `{"type":"push","doc":"python","version":0,"updates":[{"clientID":"a","changes":[` +
		itoa(n) + `,[0,"# hi"]]}]}`
	if err := r.Handle(a, []byte(push)); err != nil {
		t.Fatal(err)
	}
	for _, c := range []*Client{a, b} {
		m := recv(t, c)
		if m["type"] != "updates" || m["doc"] != "python" {
			t.Fatalf("got %v, want updates", m)
		}
	}
	if m := recv(t, a); m["type"] != "pushed" || m["ok"] != true {
		t.Fatalf("a got %v, want pushed ok", m)
	}
	expectNone(t, b)
	if got := r.docs["python"].text; got != languages["python"]+"# hi" {
		t.Errorf("text = %q", got)
	}

	// b pushes against version 0, which is now stale.
	if err := r.Handle(b, []byte(strings.Replace(push, `"a"`, `"b"`, 1))); err != nil {
		t.Fatal(err)
	}
	if m := recv(t, b); m["type"] != "pushed" || m["ok"] != false {
		t.Fatalf("b got %v, want pushed not ok", m)
	}
	expectNone(t, a)
	if r.docs["python"].version != 1 {
		t.Errorf("version = %d, want 1", r.docs["python"].version)
	}

	if err := r.Handle(a, []byte(`{"type":"push","doc":"python","version":1,"updates":[{"clientID":"a","changes":[1]}]}`)); err == nil {
		t.Error("push with changes of the wrong length succeeded")
	}
}

func TestBoardMerge(t *testing.T) {
	h, _, id := newTestHub(t)
	r, a := join(t, h, id)
	_, b := join(t, h, id)
	recv(t, a)
	recv(t, a)
	recv(t, b)

	send := func(c *Client, elements string) {
		t.Helper()
		if err := r.Handle(c, []byte(`{"type":"board","elements":`+elements+`}`)); err != nil {
			t.Fatal(err)
		}
	}

	send(a, `[{"id":"e1","version":2,"versionNonce":50}]`)
	if m := recv(t, b); m["type"] != "board" || len(m["elements"].([]any)) != 1 {
		t.Fatalf("b got %v", m)
	}
	expectNone(t, a) // the sender already has it

	send(b, `[{"id":"e1","version":1,"versionNonce":1}]`)  // older: ignored
	send(b, `[{"id":"e1","version":2,"versionNonce":60}]`) // same version, higher nonce: ignored
	expectNone(t, a)

	send(b, `[{"id":"e1","version":2,"versionNonce":10,"isDeleted":true}]`)
	m := recv(t, a)
	el := m["elements"].([]any)[0].(map[string]any)
	if el["isDeleted"] != true {
		t.Errorf("a got %v, want the deletion", m)
	}

	if err := r.Handle(a, []byte(`{"type":"board","elements":[{"id":"x"}]}`)); err == nil {
		t.Error("element without a version was accepted")
	}
}

func TestSet(t *testing.T) {
	h, _, id := newTestHub(t)
	r, a := join(t, h, id)
	_, b := join(t, h, id)
	recv(t, a)
	recv(t, a)
	recv(t, b)

	if err := r.Handle(a, []byte(`{"type":"set","key":"language","value":"javascript"}`)); err != nil {
		t.Fatal(err)
	}
	if m := recv(t, b); m["key"] != "language" || m["value"] != "javascript" {
		t.Errorf("b got %v", m)
	}
	if err := r.Handle(a, []byte(`{"type":"set","key":"timer","value":{"minutes":5}}`)); err != nil {
		t.Fatal(err)
	}
	recv(t, b)

	for _, bad := range []string{
		`{"type":"set","key":"language","value":"cobol"}`,
		`{"type":"set","key":"timer","value":"soon"}`,
		`{"type":"set","key":"color","value":"red"}`,
		`{"type":"dance"}`,
		`not json`,
	} {
		if err := r.Handle(a, []byte(bad)); err == nil {
			t.Errorf("Handle(%s) succeeded, want an error", bad)
		}
	}
}

func TestLeaveSaves(t *testing.T) {
	h, store, id := newTestHub(t)
	r, a := join(t, h, id)
	recv(t, a)
	if err := r.Handle(a, []byte(`{"type":"set","key":"language","value":"javascript"}`)); err != nil {
		t.Fatal(err)
	}
	if err := r.Handle(a, []byte(`{"type":"board","elements":[{"id":"e1","version":1,"versionNonce":1}]}`)); err != nil {
		t.Fatal(err)
	}
	h.Leave(r, a)

	state, err := store.Get(context.Background(), id)
	if err != nil {
		t.Fatal(err)
	}
	if state.Language != "javascript" || len(state.Board) != 1 || state.Code["python"] != languages["python"] {
		t.Errorf("saved state = %+v", state)
	}
	if len(h.rooms) != 0 {
		t.Error("the empty room is still open")
	}

	// A new visitor sees the saved work.
	_, b := join(t, h, id)
	if m := recv(t, b); m["language"] != "javascript" || len(m["board"].([]any)) != 1 {
		t.Errorf("init after reopening = %v", m)
	}
}

func TestSlowClientDropped(t *testing.T) {
	h, _, id := newTestHub(t)
	r, a := join(t, h, id)
	_, slow := join(t, h, id)
	recv(t, a)
	recv(t, a)
	for i := 0; i <= sendBuffer; i++ {
		if err := r.Handle(a, []byte(`{"type":"set","key":"timer","value":{}}`)); err != nil {
			t.Fatal(err)
		}
	}
	select {
	case <-slow.Done():
	default:
		t.Fatal("a client that stopped reading was not dropped")
	}
}

func itoa(n int) string {
	b, _ := json.Marshal(n)
	return string(b)
}
