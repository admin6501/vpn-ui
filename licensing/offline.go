package licensing

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"time"
)

const offlinePrefix = "vlo1."
const offlineSigningContext = "vpnui-offline-v1\n"
const offlineLifetime = 365 * 24 * time.Hour

type offlineGrant struct {
	Installation string `json:"installation"`
	IssuedAt     int64  `json:"issued_at"`
	ExpiresAt    int64  `json:"expires_at"`
}

func (c *Client) InstallationID() (string, error) {
	c.refresh.Lock()
	defer c.refresh.Unlock()
	path := c.tokenPath + ".installation"
	raw, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		var entropy [32]byte
		if _, err := rand.Read(entropy[:]); err != nil {
			return "", err
		}
		id := base64.RawURLEncoding.EncodeToString(entropy[:])
		if err := writeToken(path, id); err != nil {
			return "", err
		}
		return id, nil
	}
	if err != nil {
		return "", err
	}
	return readInstallationID(raw)
}

func readInstallationID(raw []byte) (string, error) {
	id := strings.TrimSpace(string(raw))
	decoded, err := base64.RawURLEncoding.Strict().DecodeString(id)
	if err != nil || len(decoded) != 32 {
		return "", errors.New("invalid panel installation ID")
	}
	return id, nil
}

func (c *Client) checkOffline(token string, now time.Time) (Status, error) {
	message, signatureText, ok := strings.Cut(strings.TrimPrefix(token, offlinePrefix), ".")
	if !ok || len(token) > 1024 {
		return Status{}, errors.New("malformed offline license")
	}
	signature, err := base64.RawURLEncoding.Strict().DecodeString(signatureText)
	if err != nil || !ed25519.Verify(c.key, []byte(offlineSigningContext+message), signature) {
		return Status{}, errors.New("invalid offline license signature")
	}
	payload, err := base64.RawURLEncoding.Strict().DecodeString(message)
	if err != nil {
		return Status{}, err
	}
	var grant offlineGrant
	if err := json.Unmarshal(payload, &grant); err != nil {
		return Status{}, err
	}
	rawID, err := os.ReadFile(c.tokenPath + ".installation")
	if err != nil {
		return Status{}, err
	}
	id, err := readInstallationID(rawID)
	if err != nil || grant.Installation != id {
		return Status{}, errors.New("offline license is for another installation")
	}

	current := now.UnixMilli()
	if grant.IssuedAt <= 0 || grant.IssuedAt > current || grant.ExpiresAt <= grant.IssuedAt ||
		grant.ExpiresAt-grant.IssuedAt > offlineLifetime.Milliseconds() {
		return Status{}, errors.New("invalid offline license validity period")
	}
	state := "valid"
	if grant.ExpiresAt <= current {
		state = "expired"
	}
	return Status{
		Version: 1, LicenseID: "offline", Mode: "offline", State: state,
		IssuedAt: grant.IssuedAt, ValidUntil: grant.ExpiresAt, ExpiresAt: &grant.ExpiresAt,
	}, nil
}
