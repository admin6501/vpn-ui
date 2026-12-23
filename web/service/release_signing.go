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
	"net/url"
	"os"
	"path"
	"strings"
)

//go:embed release-signing-public.pem
var panelReleasePublicKey []byte

const (
	MaxReleaseManifestSize = 16 * 1024
	ReleaseSignatureSize   = ed25519.SignatureSize
)

func fetchReleaseProof(ctx context.Context, client *http.Client, assetURL string) ([]byte, []byte, error) {
	base, err := url.Parse(assetURL)
	if err != nil {
		return nil, nil, err
	}
	base.RawQuery, base.Fragment, base.RawPath = "", "", ""
	base.Path = base.Path[:strings.LastIndex(base.Path, "/")+1]
	fetch := func(name string, max int64) ([]byte, error) {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, base.ResolveReference(&url.URL{Path: name}).String(), nil)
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
	manifest, err := fetch("SHA256SUMS", MaxReleaseManifestSize)
	if err != nil {
		return nil, nil, err
	}
	signature, err := fetch("SHA256SUMS.sig", ReleaseSignatureSize)
	return manifest, signature, err
}

func verifyPanelDownload(ctx context.Context, client *http.Client, filename, assetURL string) error {
	manifest, signature, err := fetchReleaseProof(ctx, client, assetURL)
	if err != nil {
		return err
	}
	u, err := url.Parse(assetURL)
	if err != nil {
		return err
	}
	return verifyReleaseFile(filename, path.Base(u.Path), manifest, signature)
}

func verifyReleaseFile(filename, assetName string, manifest, signature []byte) error {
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
	return verifySignedReleaseAsset(f, assetName, manifest, signature, public)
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
