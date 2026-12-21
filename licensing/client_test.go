package licensing

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestLicenseActivationAndRevocation(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	state := "valid"
	var opened atomic.Int32
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if state == "offline" {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
		hash := sha256.Sum256([]byte(token))
		now := time.Now().UnixMilli()
		nonce := r.URL.Query().Get("nonce")
		if state == "replay" {
			nonce = "stale"
		}
		payload, err := json.Marshal(Status{
			Version: 1, LicenseID: "test", TokenHash: base64.RawURLEncoding.EncodeToString(hash[:]),
			IP: "203.0.113.1", Nonce: nonce, State: state, IssuedAt: now, ValidUntil: now + 60_000,
		})
		if err != nil {
			t.Error(err)
			return
		}
		json.NewEncoder(w).Encode(map[string]string{
			"payload": string(payload), "signature": base64.RawURLEncoding.EncodeToString(ed25519.Sign(private, payload)),
		})
	}))
	server.Config.ConnState = func(_ net.Conn, state http.ConnState) {
		if state == http.StateNew {
			opened.Add(1)
		}
	}
	server.StartTLS()
	defer server.Close()
	path := filepath.Join(t.TempDir(), "license.token")
	client, err := New(server.URL+"/v1/status", base64.RawURLEncoding.EncodeToString(public), path)
	if err != nil {
		t.Fatal(err)
	}
	client.http.Transport.(*http.Transport).TLSClientConfig = server.Client().Transport.(*http.Transport).TLSClientConfig.Clone()
	ctx := context.Background()
	token := "vl_" + strings.Repeat("a", 43)
	if _, err := client.Activate(ctx, token); err != nil || !client.Allowed() {
		t.Fatalf("activate: %v", err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("credential file permissions: %v", err)
	}
	state = "offline"
	if err := client.Refresh(ctx); err == nil || !client.Allowed() {
		t.Fatal("temporary outage changed valid lease")
	}
	state = "replay"
	if err := client.Refresh(ctx); err == nil || !client.Allowed() {
		t.Fatal("stale nonce accepted")
	}
	state = "blocked"
	other := "vl_" + strings.Repeat("b", 43)
	if status, err := client.Activate(ctx, other); err != nil || status.State != "blocked" || !client.Allowed() {
		t.Fatalf("rejected replacement changed the active key: %v", err)
	}
	if status, err := client.Activate(ctx, token); err != nil || status.State != "blocked" || client.Allowed() {
		t.Fatalf("resubmitting the stored key failed to apply a verified block: %v", err)
	}
	if err := client.Refresh(ctx); err != nil || client.Allowed() {
		t.Fatalf("block not applied: %v", err)
	}
	state = "valid"
	if err := client.Refresh(ctx); err != nil || !client.Allowed() {
		t.Fatalf("unblock did not recover: %v", err)
	}
	if opened.Load() != 7 {
		t.Fatalf("expected one new connection per verification attempt, got %d", opened.Load())
	}
	client.current.ValidUntil = time.Now().Add(-time.Second).UnixMilli()
	if client.Allowed() {
		t.Fatal("expired lease permits a write")
	}
}
