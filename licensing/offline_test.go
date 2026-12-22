package licensing

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"path/filepath"
	"testing"
	"time"
)

func TestOfflineLicenseWithoutWorker(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	makeClient := func(path string) *Client {
		client, err := New("https://127.0.0.1:1/v1/status", base64.RawURLEncoding.EncodeToString(public), path)
		if err != nil {
			t.Fatal(err)
		}
		return client
	}
	path := filepath.Join(t.TempDir(), "license.token")
	client := makeClient(path)
	id, err := client.InstallationID()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().Truncate(time.Millisecond)
	code := func(grant offlineGrant) string {
		data, err := json.Marshal(grant)
		if err != nil {
			t.Fatal(err)
		}
		body := base64.RawURLEncoding.EncodeToString(data)
		sig := ed25519.Sign(private, []byte(offlineSigningContext+body))
		return offlinePrefix + body + "." + base64.RawURLEncoding.EncodeToString(sig)
	}
	previousExpiry := now.Add(30 * 24 * time.Hour)
	if status, err := client.Activate(context.Background(), code(offlineGrant{id, now.UnixMilli(), previousExpiry.UnixMilli()})); err != nil || status.ValidUntil != previousExpiry.UnixMilli() {
		t.Fatalf("previous 30-day code: %v %+v", err, status)
	}
	customExpiry := now.Add(45 * 24 * time.Hour)
	if status, err := client.Activate(context.Background(), code(offlineGrant{id, now.UnixMilli(), customExpiry.UnixMilli()})); err != nil || status.ExpiresAt == nil || *status.ExpiresAt != customExpiry.UnixMilli() {
		t.Fatalf("custom 45-day code: %v %+v", err, status)
	}
	good := code(offlineGrant{id, now.UnixMilli(), now.Add(offlineLifetime).UnixMilli()})
	status, err := client.Activate(context.Background(), good)
	if err != nil || status.Mode != "offline" || !client.Allowed() {
		t.Fatalf("activate: %v %+v", err, status)
	}
	restarted := makeClient(path)
	if err := restarted.Refresh(context.Background()); err != nil || !restarted.Allowed() {
		t.Fatalf("offline restart: %v", err)
	}
	other := makeClient(filepath.Join(t.TempDir(), "license.token"))
	if _, err := other.InstallationID(); err != nil {
		t.Fatal(err)
	}
	if _, err := other.Activate(context.Background(), good); err == nil || other.Allowed() {
		t.Fatal("accepted another installation's code")
	}
	tampered := good[:len(good)-2] + "!" + good[len(good)-1:]
	if _, err := restarted.Activate(context.Background(), tampered); err == nil || !restarted.Allowed() {
		t.Fatal("tampered replacement affected the active license")
	}
	if _, err := restarted.Activate(context.Background(), code(offlineGrant{id, now.UnixMilli(), now.Add(offlineLifetime + time.Hour).UnixMilli()})); err == nil {
		t.Fatal("accepted excess validity")
	}
	expired, err := restarted.checkOffline(good, now.Add(offlineLifetime))
	if err != nil || expired.State != "expired" {
		t.Fatalf("expiry: %v %+v", err, expired)
	}
	restarted.set(expired)
	if restarted.Allowed() {
		t.Fatal("expired code allowed management")
	}
}
