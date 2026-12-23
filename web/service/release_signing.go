package service

import (
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"crypto/x509"
	_ "embed"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path"
	"strings"
)

//go:embed release-signing-public.pem
var panelReleasePublicKey []byte

func verifyPanelDownload(ctx context.Context, client *http.Client, filename, assetURL string) error {
	directory := assetURL[:strings.LastIndex(assetURL, "/")+1]
	fetch := func(name string, max int64) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, directory+name, nil)
		if err != nil {
			return nil, err
		}
		req.Header.Set("User-Agent", "vpn-ui")
		resp, err := client.Do(req)
		if err != nil {
			return nil, err
		}
		defer resp.Body.Close()
		if resp.StatusCode != http.StatusOK {
			return nil, fmt.Errorf("download %s: HTTP %d", name, resp.StatusCode)
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
		if int64(len(data)) > max {
			return nil, fmt.Errorf("oversized release metadata %s", name)
		}
		return data, err
	}
	manifest, err := fetch("SHA256SUMS", 16*1024)
	if err != nil {
		return err
	}
	signature, err := fetch("SHA256SUMS.sig", ed25519.SignatureSize)
	if err != nil {
		return err
	}
	block, _ := pem.Decode(panelReleasePublicKey)
	if block == nil {
		return errors.New("invalid release public key")
	}
	key, err := x509.ParsePKIXPublicKey(block.Bytes)
	if err != nil {
		return err
	}
	public, ok := key.(ed25519.PublicKey)
	if !ok {
		return errors.New("unexpected release public key type")
	}
	f, err := os.Open(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return verifySignedReleaseAsset(f, path.Base(assetURL), manifest, signature, public)
}

func verifySignedReleaseAsset(asset io.Reader, name string, manifest, signature []byte, public ed25519.PublicKey) error {
	if !ed25519.Verify(public, manifest, signature) {
		return errors.New("invalid release manifest signature")
	}
	var expected string
	for _, line := range strings.Split(string(manifest), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == name {
			if expected != "" {
				return errors.New("ambiguous release checksum")
			}
			expected = fields[0]
		}
	}
	sum, err := hex.DecodeString(expected)
	if err != nil || len(sum) != sha256.Size {
		return errors.New("missing or invalid release checksum")
	}
	hash := sha256.New()
	if _, err := io.Copy(hash, asset); err != nil {
		return err
	}
	if !strings.EqualFold(expected, hex.EncodeToString(hash.Sum(nil))) {
		return errors.New("release binary checksum mismatch")
	}
	return nil
}
