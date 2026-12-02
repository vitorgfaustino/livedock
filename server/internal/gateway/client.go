package gateway

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type PathConfig struct {
	Source                     string `json:"source,omitempty"`
	SourceOnDemand             bool   `json:"sourceOnDemand"`
	SourceOnDemandStartTimeout string `json:"sourceOnDemandStartTimeout,omitempty"`
	SourceOnDemandCloseAfter   string `json:"sourceOnDemandCloseAfter,omitempty"`
	MaxReaders                 int    `json:"maxReaders"`
	RTSPTransport              string `json:"rtspTransport,omitempty"`
	RTSPAnyPort                bool   `json:"rtspAnyPort"`
	Record                     bool   `json:"record"`
	AlwaysAvailable            bool   `json:"alwaysAvailable"`
}

type Path struct {
	Name           string `json:"name"`
	Source         string `json:"source"`
	SourceOnDemand bool   `json:"sourceOnDemand"`
}

type PathState struct {
	Name      string   `json:"name"`
	Ready     bool     `json:"ready"`
	Online    bool     `json:"online"`
	Available bool     `json:"available"`
	Tracks    []string `json:"tracks"`
}

type Session struct {
	ID      string    `json:"id"`
	User    string    `json:"user"`
	Path    string    `json:"path"`
	Created time.Time `json:"created"`
}

type Client struct {
	baseURL  string
	username string
	password string
	http     *http.Client
}

func NewClient(baseURL, username, password string) *Client {
	return &Client{
		baseURL:  strings.TrimRight(baseURL, "/"),
		username: username,
		password: password,
		http: &http.Client{
			Timeout: 8 * time.Second,
			// The Control API is low-volume. A fresh connection avoids reusing a
			// keep-alive socket that belonged to a restarted MediaMTX instance.
			Transport: &http.Transport{DisableKeepAlives: true},
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

func (c *Client) Ping(ctx context.Context) error {
	var info struct {
		Version string    `json:"version"`
		Started time.Time `json:"started"`
	}
	if err := c.do(ctx, http.MethodGet, "/v3/info", nil, &info); err != nil {
		return err
	}
	if info.Version == "" || info.Started.IsZero() {
		return fmt.Errorf("%w: invalid info response", ErrGateway)
	}
	return nil
}

func (c *Client) ListPaths(ctx context.Context) ([]Path, error) {
	var response struct {
		Items []Path `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, "/v3/config/paths/list?itemsPerPage=1000", nil, &response); err != nil {
		return nil, err
	}
	return response.Items, nil
}

func (c *Client) ListPathStates(ctx context.Context) ([]PathState, error) {
	var response struct {
		Items []PathState `json:"items"`
	}
	if err := c.do(ctx, http.MethodGet, "/v3/paths/list?itemsPerPage=1000", nil, &response); err != nil {
		return nil, err
	}
	return response.Items, nil
}

func (c *Client) AddPath(ctx context.Context, name string, config PathConfig) error {
	return c.do(ctx, http.MethodPost, "/v3/config/paths/add/"+url.PathEscape(name), config, nil)
}

func (c *Client) PatchPath(ctx context.Context, name string, config PathConfig) error {
	return c.do(ctx, http.MethodPatch, "/v3/config/paths/patch/"+url.PathEscape(name), config, nil)
}

func (c *Client) DeletePath(ctx context.Context, name string) error {
	err := c.do(ctx, http.MethodDelete, "/v3/config/paths/delete/"+url.PathEscape(name), nil, nil)
	if errors.Is(err, ErrNotFound) {
		return nil
	}
	return err
}

func (c *Client) ListSessions(ctx context.Context, protocol string) ([]Session, error) {
	endpoint, err := sessionEndpoint(protocol)
	if err != nil {
		return nil, err
	}
	const size, maxPages = 100, 100
	var sessions []Session
	seen := make(map[string]bool)
	count := -1
	for page := 0; ; page++ {
		var response struct {
			Items     []Session `json:"items"`
			ItemCount *int      `json:"itemCount"`
			PageCount *int      `json:"pageCount"`
		}
		path := fmt.Sprintf("/v3/%s/list?itemsPerPage=%d&page=%d", endpoint, size, page)
		if err := c.do(ctx, http.MethodGet, path, nil, &response); err != nil {
			return nil, err
		}
		if response.ItemCount == nil || response.PageCount == nil {
			return nil, fmt.Errorf("%w: missing session pagination", ErrGateway)
		}
		n, pages := *response.ItemCount, *response.PageCount
		if n < 0 || n > size*maxPages || (count >= 0 && n != count) || pages != (n+size-1)/size ||
			len(response.Items) != min(size, n-page*size) {
			return nil, fmt.Errorf("%w: incomplete session inventory", ErrGateway)
		}
		count = n
		for _, item := range response.Items {
			if item.ID == "" || seen[item.ID] {
				return nil, fmt.Errorf("%w: invalid or duplicate session identity", ErrGateway)
			}
			seen[item.ID] = true
			sessions = append(sessions, item)
		}
		if page+1 >= pages {
			return sessions, nil
		}
	}
}

func (c *Client) KickSession(ctx context.Context, protocol, id string) error {
	endpoint, err := sessionEndpoint(protocol)
	if err != nil {
		return err
	}
	return c.do(ctx, http.MethodPost, "/v3/"+endpoint+"/kick/"+url.PathEscape(id), nil, nil)
}

func sessionEndpoint(protocol string) (string, error) {
	switch protocol {
	case "rtspsessions":
		return "rtsp/sessions", nil
	case "hlssessions":
		return "hls/sessions", nil
	case "webrtcsessions":
		return "webrtc/sessions", nil
	default:
		return "", fmt.Errorf("%w: unknown protocol %q", ErrGateway, protocol)
	}
}

var (
	ErrNotFound = errors.New("mediamtx: not found")
	ErrGateway  = errors.New("mediamtx: request failed")
)

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("encode mediamtx request: %w", err)
		}
		reader = bytes.NewReader(encoded)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return fmt.Errorf("%w: create request", ErrGateway)
	}
	req.SetBasicAuth(c.username, c.password)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.http.Do(req)
	if err != nil {
		if ctx.Err() != nil {
			return fmt.Errorf("%w: %w", ErrGateway, ctx.Err())
		}
		return fmt.Errorf("%w: transport", ErrGateway)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return ErrNotFound
	}
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return fmt.Errorf("%w: HTTP %d", ErrGateway, resp.StatusCode)
	}
	if out != nil {
		const limit = 1 << 20
		payload, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
		if err != nil || len(payload) > limit {
			return fmt.Errorf("%w: incomplete or oversized response", ErrGateway)
		}
		if err := json.Unmarshal(payload, out); err != nil {
			return fmt.Errorf("%w: invalid JSON response", ErrGateway)
		}
	}
	return nil
}
