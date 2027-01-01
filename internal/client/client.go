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
	"path"
	"regexp"
	"strconv"
	"strings"
	"time"

	"terraform-provider-dbackup/internal/client/api"
)

const JSON = "application/json"

// Client uses the same authenticated transport for generated operations and
// the small set of extra reads supported by this release.
type Client struct {
	*api.Client
	origin       *url.URL
	token, agent string
	http         *http.Client
}

var _ api.HttpRequestDoer = (*Client)(nil)

// New validates the API endpoint and credentials without making any requests.
func New(endpoint, key, version string) (*Client, error) {
	u, err := url.Parse(strings.TrimRight(endpoint, "/"))
	if err != nil || u.Hostname() == "" || u.User != nil ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		path.Clean(u.Path) != u.Path || !strings.HasSuffix(u.Path, "/api") {
		return nil, errors.New("set endpoint to the instance API URL ending in /api, without credentials, query or fragment")
	}
	localHTTP := u.Scheme == "http" && (net.ParseIP(u.Hostname()).IsLoopback() || u.Hostname() == "localhost")
	if u.Scheme != "https" && !localHTTP {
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
	if req.URL.Scheme != c.origin.Scheme || req.URL.Host != c.origin.Host || req.URL.User != nil || !strings.HasPrefix(path.Clean(req.URL.Path), c.origin.Path+"/") {
		return nil, errors.New("refusing to send credentials outside configured API")
	}
	// Do not expose the bearer key to a caller that retains its request.
	req = req.Clone(req.Context())
	if req.Header == nil {
		req.Header = make(http.Header)
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	req.Header.Set("User-Agent", c.agent)
	req.Header.Set("Accept", JSON)
	for attempt := 0; ; attempt++ {
		r, err := c.http.Do(req)
		if err != nil {
			return nil, err
		}
		if req.Method != http.MethodGet || attempt == 2 {
			return r, nil
		}
		switch r.StatusCode {
		case http.StatusTooManyRequests, http.StatusBadGateway, http.StatusServiceUnavailable, http.StatusGatewayTimeout:
		default:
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
		_ = r.Body.Close() // Discard the failed response before retrying.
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
	defer func() { _ = r.Body.Close() }()
	const maxResponse = 32 << 20
	raw, e := io.ReadAll(io.LimitReader(r.Body, maxResponse+1))
	if e != nil {
		return zero, errors.New("could not read DBackup response")
	}
	if len(raw) > maxResponse {
		return zero, errors.New("DBackup response exceeds 32 MiB")
	}
	if r.StatusCode < 200 || r.StatusCode >= 300 {
		return zero, statusError(r.StatusCode, raw)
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
	raw = bytes.TrimSpace(raw)
	if len(raw) > 0 && raw[0] == '{' {
		if json.Unmarshal(raw, &status) != nil {
			return zero, errors.New("unexpected DBackup response schema")
		}
		if (status.Success != nil && !*status.Success) || (len(status.Error) > 0 && string(status.Error) != "null") {
			return zero, errors.New("DBackup reported an application error")
		}
	}
	var result T
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) || json.Unmarshal(raw, &result) != nil {
		return zero, errors.New("unexpected DBackup response schema")
	}
	return result, nil
}

func statusError(status int, raw []byte) error {
	switch status {
	case 401:
		return errors.New("DBackup 401: invalid or expired API key, or a session is required")
	case 403:
		return errors.New("DBackup 403: check key grants, owner permissions and issuing tenant")
	case 404:
		return Err404
	case 409:
		return errors.New("DBackup 409: name conflict or dependent objects. Check existing resources before retrying")
	case 429:
		return errors.New("DBackup 429: API rate limit reached. Retry later with reduced parallelism")
	case 400, 422:
		if bytes.Contains(raw, []byte("another address")) {
			return errors.New("connection address changed. Supply the new secrets and increment secrets_wo_version or choose a saved credential")
		}
		if bytes.Contains(bytes.ToLower(raw), []byte("platform admin")) {
			return errors.New("a platform-admin session is required for this mode. Reference an existing connection by ID")
		}
		return fmt.Errorf("DBackup %d: invalid configuration. Check adapter fields, references and tenant restrictions", status)
	}
	return fmt.Errorf("unexpected DBackup HTTP status %d", status)
}

// Done checks a mutation response that has no additional state to read.
func Done(r *http.Response, err error) error {
	_, err = Decode[struct{}](r, err)
	return err
}

// Created handles both response shapes returned by DBackup create routes.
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
