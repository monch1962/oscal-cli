// Package confluence publishes the report as a Confluence Cloud page.
//
// Publishing is the one operation in this toolchain that writes to a system the
// firm does not own, and the failure that matters is not a failed request — it
// is a successful one that overwrites somebody else's page. So the rule is
// narrow: this tool updates only pages it created, and it records what it
// created in a state file beside the report.
package confluence

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/monch1962/oscal-cli/internal/digest"
)

// Client is a Confluence Cloud site and credentials. The token is an API token
// paired with the account email (Basic auth), never a password.
type Client struct {
	Base  string
	Email string
	Token string
	HTTP  *http.Client
}

// Request is one publish.
type Request struct {
	Space string // space key
	Title string // page title; also the identity used for the collision check
	Body  string // Confluence storage format (XHTML)
	State string // publish record; empty means no record (allowed, but the page then cannot be updated)
}

// Outcome says what happened.
type Outcome struct {
	Action string // created | updated | unchanged
	PageID string
	URL    string
}

// Record is what the tool remembers between publishes.
type Record struct {
	Space  string `json:"space"`
	Title  string `json:"title"`
	PageID string `json:"page-id"`
	Hash   string `json:"content-sha256"`
}

// Publish creates the page, updates the page this tool created, or does nothing
// when the content is unchanged.
func Publish(c Client, r Request) (Outcome, error) {
	if c.Base == "" || c.Email == "" || c.Token == "" {
		return Outcome{}, fmt.Errorf("confluence: base URL, email and API token are all required")
	}
	if r.Space == "" || r.Title == "" {
		return Outcome{}, fmt.Errorf("confluence: space and title are required")
	}
	hash := digest.Bytes([]byte(r.Body))

	rec, haveRec, err := readRecord(r.State)
	if err != nil {
		return Outcome{}, err
	}

	if haveRec && rec.PageID != "" {
		if rec.Hash == hash {
			return Outcome{Action: "unchanged", PageID: rec.PageID}, nil
		}
		version, err := c.version(rec.PageID)
		if err != nil {
			return Outcome{}, err
		}
		link, err := c.update(rec.PageID, r, version+1)
		if err != nil {
			return Outcome{}, err
		}
		if err := writeRecord(r.State, Record{Space: r.Space, Title: r.Title, PageID: rec.PageID, Hash: hash}); err != nil {
			return Outcome{}, err
		}
		return Outcome{Action: "updated", PageID: rec.PageID, URL: link}, nil
	}

	// No record: a title collision is somebody else's page.
	if id, found, err := c.findByTitle(r.Space, r.Title); err != nil {
		return Outcome{}, err
	} else if found {
		return Outcome{}, fmt.Errorf("confluence: a page titled %q already exists in space %s (id %s) and this tool has no publish record for it; refusing to overwrite a page it did not create", r.Title, r.Space, id)
	}

	id, link, err := c.create(r)
	if err != nil {
		return Outcome{}, err
	}
	if r.State != "" {
		if err := writeRecord(r.State, Record{Space: r.Space, Title: r.Title, PageID: id, Hash: hash}); err != nil {
			return Outcome{}, err
		}
	}
	return Outcome{Action: "created", PageID: id, URL: link}, nil
}

func (c Client) do(method, path string, payload any) ([]byte, error) {
	var body []byte
	var err error
	if payload != nil {
		if body, err = json.Marshal(payload); err != nil {
			return nil, err
		}
	}
	req, err := http.NewRequest(method, strings.TrimRight(c.Base, "/")+path, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.SetBasicAuth(c.Email, c.Token)
	if payload != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	req.Header.Set("Accept", "application/json")
	hc := c.HTTP
	if hc == nil {
		hc = &http.Client{Timeout: 30 * time.Second}
	}
	resp, err := hc.Do(req)
	if err != nil {
		return nil, fmt.Errorf("confluence: %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 300 {
		return nil, fmt.Errorf("confluence: %s %s: HTTP %d: %s", method, path, resp.StatusCode, truncate(strings.TrimSpace(string(data)), 200))
	}
	return data, nil
}

func (c Client) findByTitle(space, title string) (string, bool, error) {
	q := url.Values{"spaceKey": {space}, "title": {title}, "expand": {"version"}}
	data, err := c.do("GET", "/wiki/rest/api/content?"+q.Encode(), nil)
	if err != nil {
		return "", false, err
	}
	var out struct {
		Results []struct {
			ID string `json:"id"`
		} `json:"results"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", false, fmt.Errorf("confluence: unexpected search response: %w", err)
	}
	if len(out.Results) == 0 {
		return "", false, nil
	}
	return out.Results[0].ID, true, nil
}

func (c Client) version(id string) (int, error) {
	data, err := c.do("GET", "/wiki/rest/api/content/"+id+"?expand=version", nil)
	if err != nil {
		return 0, err
	}
	var out struct {
		Version struct {
			Number int `json:"number"`
		} `json:"version"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return 0, fmt.Errorf("confluence: unexpected page response: %w", err)
	}
	return out.Version.Number, nil
}

func pagePayload(r Request, version int) map[string]any {
	p := map[string]any{
		"type":  "page",
		"title": r.Title,
		"space": map[string]any{"key": r.Space},
		"body":  map[string]any{"storage": map[string]any{"value": r.Body, "representation": "storage"}},
	}
	if version > 0 {
		p["version"] = map[string]any{"number": version}
	}
	return p
}

func (c Client) create(r Request) (string, string, error) {
	data, err := c.do("POST", "/wiki/rest/api/content", pagePayload(r, 0))
	if err != nil {
		return "", "", err
	}
	return idAndLink(data)
}

func (c Client) update(id string, r Request, version int) (string, error) {
	data, err := c.do("PUT", "/wiki/rest/api/content/"+id, pagePayload(r, version))
	if err != nil {
		return "", err
	}
	_, link, err := idAndLink(data)
	return link, err
}

func idAndLink(data []byte) (string, string, error) {
	var out struct {
		ID    string `json:"id"`
		Links struct {
			WebUI string `json:"webui"`
		} `json:"_links"`
	}
	if err := json.Unmarshal(data, &out); err != nil {
		return "", "", fmt.Errorf("confluence: unexpected response: %w", err)
	}
	return out.ID, out.Links.WebUI, nil
}

func readRecord(path string) (Record, bool, error) {
	if path == "" {
		return Record{}, false, nil
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return Record{}, false, nil
	}
	if err != nil {
		return Record{}, false, fmt.Errorf("read publish record: %w", err)
	}
	var rec Record
	if err := json.Unmarshal(data, &rec); err != nil {
		return Record{}, false, fmt.Errorf("%s: not a publish record: %w", path, err)
	}
	return rec, true, nil
}

func writeRecord(path string, rec Record) error {
	data, err := json.MarshalIndent(rec, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, append(data, '\n'), 0o600)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "…"
}
