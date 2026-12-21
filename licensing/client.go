// Package licensing checks signed, short-lived panel entitlements.
package licensing

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"time"
)

var ErrRequired = errors.New("an active panel license is required")

var tokenPattern = regexp.MustCompile(`^vl_[A-Za-z0-9_-]{43}$`)

type Status struct {
	Version    int    `json:"version"`
	LicenseID  string `json:"license_id"`
	TokenHash  string `json:"token_hash"`
	IP         string `json:"ip"`
	Nonce      string `json:"nonce"`
	State      string `json:"status"`
	Mode       string `json:"mode,omitempty"`
	IssuedAt   int64  `json:"issued_at"`
	ValidUntil int64  `json:"valid_until"`
	ExpiresAt  *int64 `json:"expires_at"`
}

type Client struct {
	endpoint  *url.URL
	key       ed25519.PublicKey
	tokenPath string
	http      *http.Client
	refresh   sync.Mutex
	mu        sync.RWMutex
	current   Status
}

var active struct {
	sync.RWMutex
	client   *Client
	required bool
}

func Configure(endpoint, publicKey, tokenPath string) error {
	active.Lock()
	defer active.Unlock()
	active.required = endpoint != "" || publicKey != ""
	active.client = nil
	if !active.required {
		return nil
	}
	c, err := New(endpoint, publicKey, tokenPath)
	if err != nil {
		return err
	}
	active.client = c
	return nil
}

func Current() (*Client, bool) {
	active.RLock()
	defer active.RUnlock()
	return active.client, active.required
}

func WritesAllowed() bool {
	client, required := Current()
	return !required || (client != nil && client.Allowed())
}

func New(endpoint, publicKey, tokenPath string) (*Client, error) {
	u, err := url.Parse(endpoint)
	if err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.Fragment != "" || u.Path != "/v1/status" {
		return nil, errors.New("license endpoint must be an HTTPS /v1/status URL")
	}
	key, err := base64.RawURLEncoding.DecodeString(publicKey)
	if err != nil || len(key) != ed25519.PublicKeySize {
		return nil, errors.New("invalid Ed25519 public key")
	}
	transport := &http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		DialContext:         (&net.Dialer{Timeout: 5 * time.Second}).DialContext,
		ForceAttemptHTTP2:   true,
		DisableKeepAlives:   true,
		TLSHandshakeTimeout: 5 * time.Second,
	}
	return &Client{
		endpoint: u, key: key, tokenPath: tokenPath,
		http: &http.Client{
			Transport:     transport,
			Timeout:       8 * time.Second,
			CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
		},
	}, nil
}

func (c *Client) Status() Status {
	c.mu.RLock()
	defer c.mu.RUnlock()
	s := c.current
	if s.State == "" {
		s.State = "pending"
	}
	if s.State == "valid" && time.Now().UnixMilli() >= s.ValidUntil {
		if s.Mode == "offline" {
			s.State = "expired"
		} else {
			s.State = "pending"
		}
	}
	return s
}

func (s Status) ExpiryLabel() string {
	if s.LicenseID == "" || s.ExpiresAt == nil {
		return ""
	}
	return time.UnixMilli(*s.ExpiresAt).UTC().Format(time.RFC3339)
}

func (c *Client) HasKey() bool {
	_, err := os.Stat(c.tokenPath)
	return err == nil
}

func (c *Client) Allowed() bool { return c.Status().State == "valid" }

func (c *Client) Activate(ctx context.Context, token string) (Status, error) {
	c.refresh.Lock()
	defer c.refresh.Unlock()
	token = strings.TrimSpace(token)
	status, err := c.check(ctx, token)
	if err != nil {
		return Status{}, err
	}
	if status.State != "valid" {
		// A rejected replacement cannot invalidate the active license. A verified
		// rejection of the saved key itself must take effect on this request.
		if stored, readErr := os.ReadFile(c.tokenPath); readErr == nil && strings.TrimSpace(string(stored)) == token {
			c.set(status)
		}
		return status, nil
	}
	if err := writeToken(c.tokenPath, token); err != nil {
		return Status{}, err
	}
	c.set(status)
	return status, nil
}

func (c *Client) Refresh(ctx context.Context) error {
	c.refresh.Lock()
	defer c.refresh.Unlock()
	raw, err := os.ReadFile(c.tokenPath)
	if err != nil {
		return err
	}
	s, err := c.check(ctx, strings.TrimSpace(string(raw)))
	if err == nil {
		c.set(s)
	}
	return err
}

func (c *Client) set(status Status) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.current = status
}

func (c *Client) check(ctx context.Context, token string) (Status, error) {
	if strings.HasPrefix(token, offlinePrefix) {
		return c.checkOffline(token, time.Now())
	}
	if !tokenPattern.MatchString(token) {
		return Status{}, errors.New("invalid license token format")
	}
	var random [24]byte
	if _, err := rand.Read(random[:]); err != nil {
		return Status{}, err
	}
	nonce := base64.RawURLEncoding.EncodeToString(random[:])
	u := *c.endpoint
	q := u.Query()
	q.Set("nonce", nonce)
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, u.String(), nil)
	if err != nil {
		return Status{}, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	response, err := c.http.Do(req)
	if err != nil {
		var requestErr *url.Error
		if errors.As(err, &requestErr) {
			err = requestErr.Err
		}
		return Status{}, fmt.Errorf("license service request failed: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return Status{}, fmt.Errorf("license service returned HTTP %d", response.StatusCode)
	}
	var envelope struct {
		Payload   string `json:"payload"`
		Signature string `json:"signature"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 8192)).Decode(&envelope); err != nil {
		return Status{}, err
	}
	sig, err := base64.RawURLEncoding.DecodeString(envelope.Signature)
	if err != nil || !ed25519.Verify(c.key, []byte(envelope.Payload), sig) {
		return Status{}, errors.New("invalid license response signature")
	}
	var s Status
	if err := json.Unmarshal([]byte(envelope.Payload), &s); err != nil {
		return Status{}, err
	}
	now := time.Now().UnixMilli()
	hash := sha256.Sum256([]byte(token))
	if s.Version != 1 || s.Nonce != nonce || s.TokenHash != base64.RawURLEncoding.EncodeToString(hash[:]) ||
		net.ParseIP(s.IP) == nil || s.IssuedAt < now-60_000 || s.IssuedAt > now+30_000 {
		return Status{}, errors.New("license response does not match this request")
	}
	switch s.State {
	case "valid":
		if s.LicenseID == "" || s.ValidUntil <= now || s.ValidUntil <= s.IssuedAt || s.ValidUntil-s.IssuedAt > 30*60_000 {
			return Status{}, errors.New("invalid lease duration")
		}
	case "blocked", "expired", "invalid", "ip_mismatch":
	default:
		return Status{}, errors.New("unknown license state")
	}
	return s, nil
}

func writeToken(path, token string) error {
	file, err := os.CreateTemp(filepath.Dir(path), ".license-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := file.WriteString(token)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
