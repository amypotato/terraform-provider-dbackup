// Package client wraps the generated HTTP client with DBackup-specific error
// handling and a handful of reads missing from the release OpenAPI document.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"

	"terraform-provider-dbackup/internal/client/api"
)

const JSON = "application/json"

type Client struct {
	*api.Client
	origin       *url.URL
	token, agent string
	http         *http.Client
}

func New(endpoint, key, version string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(endpoint, "/"))
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || !strings.HasSuffix(u.Path, "/api") {
		return nil, errors.New("set endpoint to the instance API URL ending in /api, without credentials, query or fragment")
	}
	if u.Scheme != "https" && !(u.Scheme == "http" && (net.ParseIP(u.Hostname()).IsLoopback() || u.Hostname() == "localhost")) {
		return nil, errors.New("use HTTPS for DBackup (HTTP is limited to loopback)")
	}
	if strings.TrimSpace(key) == "" || strings.ContainsAny(key, " \t\r\n") {
		return nil, errors.New("set api_key or DBACKUP_API_KEY to a nonempty bearer key")
	}
	c := &Client{origin: u, token: key, agent: "terraform-provider-dbackup/" + version,
		http: &http.Client{Timeout: 30 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	c.Client, err = api.NewClient(u.String(), api.WithHTTPClient(c))
	return c, err
}

// Do implements api.HttpRequestDoer. Retrying writes could duplicate resources.
func (c *Client) Do(req *http.Request) (*http.Response, error) {
	if req.URL.Scheme != c.origin.Scheme || req.URL.Host != c.origin.Host || !strings.HasPrefix(req.URL.Path, c.origin.Path+"/") {
		return nil, errors.New("refusing to send credentials outside configured API")
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", c.agent)
	req.Header.Set("Accept", JSON)
	for attempt := 0; ; attempt++ {
		r, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		if req.Method != "GET" || attempt == 2 || !(r.StatusCode == 429 || r.StatusCode == 502 || r.StatusCode == 503 || r.StatusCode == 504) {
			return r, nil
		}
		delay := time.Duration(1<<attempt) * time.Second
		if h := r.Header.Get("Retry-After"); h != "" {
			secs, e := strconv.Atoi(h)
			if e != nil || secs > 10 || secs < 0 {
				return r, nil
			}
			delay = time.Duration(secs) * time.Second
		}
		r.Body.Close()
		select {
		case <-req.Context().Done():
			return nil, req.Context().Err()
		case <-time.After(delay):
		}
	}
}

// Extra is for fixed, provider-owned GET paths not present in the spec.
func (c *Client) Extra(ctx context.Context, route string) (*http.Response, error) {
	switch route {
	case "templates", "vault/keys", "api-keys", "system/timezone":
	default:
		return nil, errors.New("unknown extension route")
	}
	req, err := http.NewRequestWithContext(ctx, "GET", c.origin.String()+"/"+route, nil)
	if err != nil {
		return nil, err
	}
	return c.Do(req)
}

var ErrAbsent = errors.New("object absent from the authorized collection")
var Err404 = errors.New("DBackup returned 404 (missing object or insufficient visibility)")
var idPattern = regexp.MustCompile("^[a-zA-Z0-9_-]{1,200}$")

func ValidID(id string) bool { return idPattern.MatchString(id) }

type Envelope[T any] struct {
	Data T `json:"data"`
}

type Ref struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

// Decode accepts a generated call's two return values directly. Never include
// response contents, validation echoes, or request headers in diagnostics.
func Decode[T any](r *http.Response, err error) (T, error) {
	var zero T
	if err != nil {
		if errors.Is(err, context.Canceled) {
			return zero, context.Canceled
		}
		return zero, errors.New("DBackup request failed. Check connectivity, TLS and timeout. After an interrupted write, check the instance before retrying and import any created object")
	}
	defer r.Body.Close()
	raw, e := io.ReadAll(io.LimitReader(r.Body, 32<<20))
	if e != nil {
		return zero, errors.New("could not read DBackup response")
	}
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		switch r.StatusCode {
		case 401:
			return zero, errors.New("DBackup 401: invalid or expired API key, or a session is required")
		case 403:
			return zero, errors.New("DBackup 403: check key grants, owner permissions and issuing tenant")
		case 404:
			return zero, Err404
		case 409:
			return zero, errors.New("DBackup 409: name conflict or dependent objects. Check existing resources before retrying")
		case 429:
			return zero, errors.New("DBackup 429: API rate limit reached. Retry later with reduced parallelism")
		case 400, 422:
			if bytes.Contains(bytes.ToLower(raw), []byte("platform admin")) {
				return zero, errors.New("a platform-admin session is required for this mode. Reference an existing connection by ID")
			}
			return zero, fmt.Errorf("DBackup %d: invalid configuration. Check adapter fields, references and tenant restrictions", r.StatusCode)
		}
		return zero, fmt.Errorf("unexpected DBackup HTTP status %d", r.StatusCode)
	}
	if r.StatusCode == 204 {
		if _, ok := any(zero).(struct{}); ok {
			return zero, nil
		}
	}
	var status struct {
		Success *bool
		Error   json.RawMessage
	}
	if json.Unmarshal(raw, &status) == nil && ((status.Success != nil && !*status.Success) || (len(status.Error) > 0 && string(status.Error) != "null")) {
		return zero, errors.New("DBackup reported an application error")
	}
	var result T
	if len(raw) == 0 || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) || json.Unmarshal(raw, &result) != nil {
		return zero, errors.New("unexpected DBackup response schema")
	}
	return result, nil
}

func Done(r *http.Response, err error) error { _, e := Decode[struct{}](r, err); return e }
func Created(r *http.Response, err error) (string, error) {
	v, e := Decode[struct {
		Ref
		Data Ref
	}](r, err)
	if e != nil {
		return "", e
	}
	if v.ID == "" {
		v.ID = v.Data.ID
	}
	if !ValidID(v.ID) {
		return "", errors.New("DBackup returned no usable ID after creation. Inspect the instance before retrying")
	}
	return v.ID, nil
}

type Body map[string]any

// Reader encodes only provider-constructed JSON scalar, array and object values.
func (b Body) Reader() io.Reader {
	buf := new(bytes.Buffer)
	if err := json.NewEncoder(buf).Encode(b); err != nil {
		return errorReader{err}
	}
	return buf
}

type errorReader struct{ err error }

func (r errorReader) Read([]byte) (int, error) { return 0, r.err }
