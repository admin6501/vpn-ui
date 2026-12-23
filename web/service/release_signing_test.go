package service

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

func TestVerifySignedReleaseAsset(t *testing.T) {
	public, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	const name, binary = "vpn-ui-amd64", "fixture binary"
	manifest := []byte(fmt.Sprintf("%x  %s\n", sha256.Sum256([]byte(binary)), name))
	signature := ed25519.Sign(private, manifest)
	for _, test := range []struct {
		label, data, name string
		signature         []byte
		valid             bool
	}{
		{"signed", binary, name, signature, true},
		{"altered", binary + "!", name, signature, false},
		{"wrong architecture", binary, "vpn-ui-arm64", signature, false},
		{"unsigned", binary, name, nil, false},
	} {
		t.Run(test.label, func(t *testing.T) {
			err := verifySignedReleaseAsset(strings.NewReader(test.data), test.name, manifest, test.signature, public)
			if (err == nil) != test.valid {
				t.Fatalf("valid=%v, got %v", test.valid, err)
			}
		})
	}
}
