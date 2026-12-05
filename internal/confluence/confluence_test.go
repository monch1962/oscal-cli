package confluence

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeConfluence is a minimal Cloud-shaped API: list by title, get by id, create,
// update. It records the calls so a test can assert what the tool did.
type fake struct {
	pages   map[string]page // id -> page
	nextID  int
	calls   []string
	bodies  []string
	spaceOf string
}

type page struct {
	ID      string
	Title   string
	Version int
	Body    string
}

func newFake() *fake { return &fake{pages: map[string]page{}, nextID: 100} }

func (f *fake) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	if u, p, ok := r.BasicAuth(); !ok || u != "a@b.test" || p != "tok" {
		w.WriteHeader(401)
		return
	}
	switch {
	case r.Method == "GET" && r.URL.Path == "/wiki/rest/api/content":
		title := r.URL.Query().Get("title")
		var out []map[string]any
		for _, p := range f.pages {
			if p.Title == title {
				out = append(out, map[string]any{"id": p.ID, "title": p.Title, "version": map[string]any{"number": p.Version}})
			}
		}
		json.NewEncoder(w).Encode(map[string]any{"results": out})
	case r.Method == "GET" && strings.HasPrefix(r.URL.Path, "/wiki/rest/api/content/"):
		id := strings.TrimPrefix(r.URL.Path, "/wiki/rest/api/content/")
		p, ok := f.pages[id]
		if !ok {
			w.WriteHeader(404)
			return
		}
		json.NewEncoder(w).Encode(map[string]any{"id": p.ID, "title": p.Title, "version": map[string]any{"number": p.Version}})
	case r.Method == "POST" && r.URL.Path == "/wiki/rest/api/content":
		body := readBody(r)
		var payload struct {
			Title string                                   `json:"title"`
			Space struct{ Key string }                     `json:"space"`
			Body  struct{ Storage struct{ Value string } } `json:"body"`
		}
		json.Unmarshal([]byte(body), &payload)
		f.nextID++
		id := strings.Repeat("0", 0) + itoa(f.nextID)
		f.pages[id] = page{ID: id, Title: payload.Title, Version: 1, Body: payload.Body.Storage.Value}
		f.bodies = append(f.bodies, body)
		json.NewEncoder(w).Encode(map[string]any{"id": id, "version": map[string]any{"number": 1}})
	case r.Method == "PUT" && strings.HasPrefix(r.URL.Path, "/wiki/rest/api/content/"):
		id := strings.TrimPrefix(r.URL.Path, "/wiki/rest/api/content/")
		body := readBody(r)
		var payload struct {
			Title   string                                   `json:"title"`
			Body    struct{ Storage struct{ Value string } } `json:"body"`
			Version struct{ Number int }                     `json:"version"`
		}
		json.Unmarshal([]byte(body), &payload)
		p := f.pages[id]
		p.Title, p.Body, p.Version = payload.Title, payload.Body.Storage.Value, payload.Version.Number
		f.pages[id] = p
		f.bodies = append(f.bodies, body)
		json.NewEncoder(w).Encode(map[string]any{"id": id, "version": map[string]any{"number": p.Version}})
	default:
		w.WriteHeader(404)
	}
}

func readBody(r *http.Request) string {
	b, _ := io.ReadAll(r.Body)
	return string(b)
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var s []byte
	for n > 0 {
		s = append([]byte{byte('0' + n%10)}, s...)
		n /= 10
	}
	return string(s)
}

func client(t *testing.T, f *fake) Client {
	t.Helper()
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	return Client{Base: srv.URL, Email: "a@b.test", Token: "tok", HTTP: srv.Client()}
}

func statePath(t *testing.T) string { return filepath.Join(t.TempDir(), "publish.json") }

// First publish creates; second publish of the same bytes does nothing; a change
// updates the page it created and bumps the version.
func TestPublishCreatesThenNoOpsThenUpdates(t *testing.T) {
	f := newFake()
	c := client(t, f)
	st := statePath(t)

	out, err := Publish(c, Request{Space: "SEC", Title: "Meridian", Body: "<h1>A</h1>", State: st})
	if err != nil {
		t.Fatal(err)
	}
	if out.Action != "created" || out.PageID == "" {
		t.Fatalf("outcome = %+v", out)
	}
	if len(f.pages) != 1 {
		t.Fatalf("pages = %d", len(f.pages))
	}
	if _, err := os.Stat(st); err != nil {
		t.Fatalf("no publish record written: %v", err)
	}

	out, err = Publish(c, Request{Space: "SEC", Title: "Meridian", Body: "<h1>A</h1>", State: st})
	if err != nil {
		t.Fatal(err)
	}
	if out.Action != "unchanged" {
		t.Errorf("second publish = %q, want unchanged", out.Action)
	}

	out, err = Publish(c, Request{Space: "SEC", Title: "Meridian", Body: "<h1>B</h1>", State: st})
	if err != nil {
		t.Fatal(err)
	}
	if out.Action != "updated" {
		t.Errorf("third publish = %q, want updated", out.Action)
	}
	for _, p := range f.pages {
		if p.Version != 2 || !strings.Contains(p.Body, "<h1>B</h1>") {
			t.Errorf("page = %+v", p)
		}
	}
}

// The guard the design names: a page this tool did not publish is never
// overwritten, because a title collision is how one client's findings land in
// another client's wiki.
func TestPublishRefusesAPageItDidNotCreate(t *testing.T) {
	f := newFake()
	f.pages["999"] = page{ID: "999", Title: "Meridian", Version: 7, Body: "<p>theirs</p>"}
	c := client(t, f)
	_, err := Publish(c, Request{Space: "SEC", Title: "Meridian", Body: "<h1>mine</h1>", State: statePath(t)})
	if err == nil {
		t.Fatal("Publish overwrote a page with no publish record")
	}
	if !strings.Contains(err.Error(), "refusing") {
		t.Errorf("error should say it refused: %v", err)
	}
	if f.pages["999"].Version != 7 || !strings.Contains(f.pages["999"].Body, "theirs") {
		t.Error("the existing page was modified")
	}
}

func TestPublishSendsBasicAuthAndStorageFormat(t *testing.T) {
	f := newFake()
	c := client(t, f)
	if _, err := Publish(c, Request{Space: "SEC", Title: "T", Body: "<p>x</p>", State: statePath(t)}); err != nil {
		t.Fatal(err)
	}
	if len(f.bodies) == 0 || !strings.Contains(f.bodies[0], `"storage"`) || !strings.Contains(f.bodies[0], `"SEC"`) {
		t.Errorf("create payload = %s", strings.Join(f.bodies, "\n"))
	}
}

func TestPublishReportsAnHTTPFailure(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(500)
		io.WriteString(w, `{"message":"boom"}`)
	}))
	defer srv.Close()
	c := Client{Base: srv.URL, Email: "a@b.test", Token: "tok", HTTP: srv.Client()}
	if _, err := Publish(c, Request{Space: "SEC", Title: "T", Body: "<p>x</p>", State: statePath(t)}); err == nil {
		t.Fatal("Publish accepted a 500")
	}
}
