package service

import (
	"archive/zip"
	"bytes"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/mhsanaei/3x-ui/v2/config"
	"github.com/mhsanaei/3x-ui/v2/database"
	"github.com/mhsanaei/3x-ui/v2/database/model"
	"github.com/mhsanaei/3x-ui/v2/logger"
	"github.com/mhsanaei/3x-ui/v2/xray"
	"github.com/op/go-logging"
)

func TestPanelBackupRestoresSSLManagerAcrossInstallPaths(t *testing.T) {
	logger.InitLogger(logging.CRITICAL)
	source, destination := t.TempDir(), t.TempDir()
	t.Setenv("VPNUI_DB_FOLDER", source)
	t.Setenv("VPNUI_OFFLINE", "1")
	t.Setenv("VPNUI_NODE_AGENT", "1")
	if err := database.InitDB(config.GetDBPath()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = database.CloseDB() })
	if err := SetNodeCorePaused("xray", true); err != nil {
		t.Fatal(err)
	}
	settings := &SettingService{}
	if err := settings.setString("tgRunTime", "0 6 * * *"); err != nil {
		t.Fatal(err)
	}
	accounts := &AccountService{}
	accounts.MigrationAccounts()
	if err := (&GroupService{}).Migrate(); err != nil {
		t.Fatal(err)
	}
	account, err := accounts.SaveAccountWithoutInbound(map[string]any{
		"email": "portable-client", "enable": true, "totalGB": float64(10 * gb),
		"renewalDuration": float64(30 * telegramDay),
	})
	if err != nil {
		t.Fatal(err)
	}
	quota, duration, limit := int64(20*gb), int64(30*telegramDay), 2
	if err := accounts.ConfigureAutoRenewPlan(account.Email, true, &limit, &AutoRenewPlan{Quota: &quota, Duration: &duration}); err != nil {
		t.Fatal(err)
	}

	root, err := SSLProfileRoot("example")
	if err != nil {
		t.Fatal(err)
	}
	store, err := OpenSSLStore(root)
	if err != nil {
		t.Fatal(err)
	}
	cert := makeTestCert(t, testCertOpts{sans: []string{"127.0.0.1", "vpn.example.test"}, issuerCN: "Test Issuer", chain: true})
	version, err := store.Stage("vpn.example.test", cert.certPEM, cert.keyPEM)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Activate(version); err != nil {
		t.Fatal(err)
	}
	if err := SetSSLAutoRenew("example", false); err != nil {
		t.Fatal(err)
	}
	acmeDir := filepath.Join(SSLAcmeHome(root), "vpn.example.test")
	if err := os.MkdirAll(acmeDir, 0700); err != nil {
		t.Fatal(err)
	}
	acmeName := filepath.Join(acmeDir, "vpn.example.test.conf")
	if err := os.WriteFile(acmeName, []byte("Le_RealFullChainPath='"+store.ActiveCertPath()+"'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(SSLAcmeHome(root), "account.conf"), []byte("ACCOUNT_EMAIL='admin@example.test'\n"), 0600); err != nil {
		t.Fatal(err)
	}
	external := t.TempDir()
	externalCert, externalKey := filepath.Join(external, "server.pem"), filepath.Join(external, "key.pem")
	for path, content := range map[string][]byte{externalCert: cert.certPEM, externalKey: cert.keyPEM} {
		if err := os.WriteFile(path, content, 0600); err != nil {
			t.Fatal(err)
		}
	}
	for key, path := range map[string]string{
		"webCertFile": store.ActiveCertPath(), "webKeyFile": store.ActiveKeyPath(),
		"subCertFile": externalCert, "subKeyFile": externalKey,
	} {
		if err := settings.setString(key, path); err != nil {
			t.Fatal(err)
		}
	}
	svc := &ServerService{}
	archive, err := svc.BuildPanelBackup()
	if err != nil {
		t.Fatal(err)
	}
	repacked := repackBackupWithoutDirectoryOrLinkMetadata(t, archive)
	if err := stagePanelBackup(bytes.NewReader(repacked), int64(len(repacked)), t.TempDir()); err != nil {
		t.Fatalf("repacked backup cannot be staged: %v", err)
	}
	if err := database.CloseDB(); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VPNUI_DB_FOLDER", destination)
	if err := database.InitDB(config.GetDBPath()); err != nil {
		t.Fatal(err)
	}
	if err := settings.setString("tgRunTime", "@weekly"); err != nil {
		t.Fatal(err)
	}
	input := filepath.Join(t.TempDir(), "backup.zip")
	if err := os.WriteFile(input, archive, 0600); err != nil {
		t.Fatal(err)
	}
	upload, err := os.Open(input)
	if err != nil {
		t.Fatal(err)
	}
	defer upload.Close()
	if err := svc.ImportDB(upload); err != nil {
		t.Fatal(err)
	}
	if got, err := settings.GetTgbotRuntime(); err != nil || got != "0 6 * * *" {
		t.Fatalf("Telegram settings did not restore: %q, %v", got, err)
	}
	restored, err := accounts.GetAccountByEmail("portable-client")
	if err != nil || restored == nil || !restored.AutoRenew || restored.AutoRenewLimit != 2 || restored.AutoRenewReservedAt == 0 ||
		restored.AutoRenewQuota == nil || *restored.AutoRenewQuota != quota {
		t.Fatal("account reservation or renewal settings did not restore")
	}
	var profileFound bool
	for _, profile := range ListSSLProfiles() {
		if profile.Name == "example" && profile.Active != nil && !profile.AutoRenew && profile.UsedByPanel {
			profileFound = true
		}
	}
	if !profileFound {
		t.Fatal("SSL Manager did not list the restored certificate, listener, and auto-renew preference")
	}
	certPath, _ := settings.GetCertFile()
	keyPath, _ := settings.GetKeyFile()
	if !strings.HasPrefix(certPath, destination+"/cert/") || !strings.HasPrefix(keyPath, destination+"/cert/") {
		t.Fatalf("listener did not use restored files: %q %q", certPath, keyPath)
	}
	info, err := InspectCertPair(certPath, keyPath)
	if err != nil || info == nil {
		t.Fatalf("SSL Manager cannot inspect restored chain: %v", err)
	}
	subCert, _ := settings.GetSubCertFile()
	subKey, _ := settings.GetSubKeyFile()
	if !strings.HasPrefix(subKey, destination+"/cert/") || ValidateCertPair(subCert, subKey) != nil {
		t.Fatal("configured external listener files were not moved")
	}
	acme, err := os.ReadFile(filepath.Join(destination, strings.TrimPrefix(acmeName, source+"/")))
	if err != nil || !bytes.Contains(acme, []byte(certPath)) {
		t.Fatalf("ACME install path not rebased: %v", err)
	}
	if mode, err := os.Stat(keyPath); err != nil || mode.Mode().Perm() != 0600 {
		t.Fatalf("restored key has incorrect permissions: %v", err)
	}
	fallbacks, err := filepath.Glob(filepath.Join(destination, "vpn-ui-before-restore-*.zip"))
	if err != nil || len(fallbacks) != 1 {
		t.Fatal("destination recovery archive missing")
	}
	pair, err := tls.LoadX509KeyPair(certPath, keyPath)
	if err != nil || len(pair.Certificate) != 2 {
		t.Fatalf("full chain or key missing: %v", err)
	}
	server := httptest.NewUnstartedServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	server.TLS = &tls.Config{Certificates: []tls.Certificate{pair}}
	server.StartTLS()
	defer server.Close()
	roots := x509.NewCertPool()
	// The emitted chain intentionally omits the test root. Trust the exact
	// restored intermediate for the HTTPS handshake in this isolated test.
	issuer, err := x509.ParseCertificate(pair.Certificate[1])
	if err != nil {
		t.Fatal(err)
	}
	roots.AddCert(issuer)
	client := &http.Client{Timeout: 5 * time.Second, Transport: &http.Transport{TLSClientConfig: &tls.Config{RootCAs: roots}}}
	response, err := client.Get(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusNoContent {
		t.Fatalf("HTTPS endpoint returned %d", response.StatusCode)
	}
}

func TestProtectedPanelBackupRejectsWrongPasswordAndTampering(t *testing.T) {
	passwordFile := filepath.Join(t.TempDir(), "password")
	if err := os.WriteFile(passwordFile, []byte("a long test-only backup passphrase\n"), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VPNUI_BACKUP_PASSWORD_FILE", passwordFile)
	plain := []byte("test archive")
	ciphertext, err := protectPanelBackup(plain)
	if err != nil || PanelBackupExtension(ciphertext) != ".vpnbackup" || bytes.Contains(ciphertext, plain) {
		t.Fatalf("invalid encrypted output: %v", err)
	}
	got, err := openProtectedPanelBackup(bytes.Clone(ciphertext))
	if err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("encrypted backup cannot be opened: %v", err)
	}
	changed := bytes.Clone(ciphertext)
	changed[len(changed)-1] ^= 1
	if _, err := openProtectedPanelBackup(changed); err == nil {
		t.Fatal("tampered backup accepted")
	}
	if err := os.WriteFile(passwordFile, []byte("a different test-only password"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := openProtectedPanelBackup(ciphertext); err == nil {
		t.Fatal("wrong password accepted")
	}
}

func TestScheduledTelegramBackupSendsArchiveAndThresholdDetails(t *testing.T) {
	accounts := newAccountsDB(t)
	t.Setenv("VPNUI_BACKUP_PASSWORD_FILE", "")
	settings := &SettingService{}
	if err := settings.setString("tgBotBackup", "true"); err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	db := database.GetDB()
	var owner model.User
	if err := db.Where("is_panel_owner").First(&owner).Error; err != nil {
		t.Fatal(err)
	}
	delegate := model.User{Username: "backup-delegate", Enable: true}
	if err := db.Create(&delegate).Error; err != nil {
		t.Fatal(err)
	}
	for _, entry := range []struct {
		email     string
		enabled   bool
		remaining int64
		expiry    int64
		ownerID   int
	}{
		{"near-both", true, gb / 2, now.Add(12 * time.Hour).UnixMilli(), owner.Id},
		{"expired", true, gb / 2, now.Add(-time.Hour).UnixMilli(), owner.Id},
		{"disabled", false, gb / 2, now.Add(time.Hour).UnixMilli(), owner.Id},
		{"delegate-near-both", true, gb / 2, now.Add(12 * time.Hour).UnixMilli(), delegate.Id},
		{"exact-quota", true, gb, now.Add(72 * time.Hour).UnixMilli(), owner.Id},
	} {
		account, err := accounts.SaveAccountWithoutInbound(map[string]any{
			"email": entry.email, "enable": entry.enabled, "totalGB": float64(2 * gb), "expiryTime": float64(entry.expiry),
		}, entry.ownerID)
		if err != nil {
			t.Fatal(err)
		}
		if err := database.GetDB().Model(&xray.ClientTraffic{}).Where("email=?", account.Email).Update("up", 2*gb-entry.remaining).Error; err != nil {
			t.Fatal(err)
		}
	}
	type telegramUpload struct {
		payload []byte
		caption string
		message string
	}
	deliveries := make(chan telegramUpload, 10)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var upload telegramUpload
		switch {
		case strings.HasSuffix(r.URL.Path, "/sendDocument"):
			file, header, err := r.FormFile("document")
			if err != nil {
				t.Error(err)
				http.Error(w, "missing document", http.StatusBadRequest)
				return
			}
			upload.payload, err = io.ReadAll(file)
			file.Close()
			if err != nil {
				t.Error(err)
			}
			upload.caption = r.FormValue("caption")
			if header.Filename != "vpn-ui-backup.zip" || r.FormValue("protect_content") == "true" {
				t.Errorf("backup document name or download permissions are wrong")
			}
		case strings.HasSuffix(r.URL.Path, "/sendMessage"):
			var message struct{ Text string }
			if err := json.NewDecoder(r.Body).Decode(&message); err != nil {
				t.Error(err)
			}
			upload.message = message.Text
		}
		deliveries <- upload
		w.Header().Set("Content-Type", "application/json")
		result := map[string]any{"message_id": 1, "date": 1, "chat": map[string]any{"id": 67890, "type": "private"}}
		if len(upload.payload) > 0 {
			result["document"] = map[string]any{"file_id": "test-backup", "file_size": len(upload.payload)}
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"ok": true, "result": result})
	}))
	defer server.Close()
	proxyPort, stopProxy := startMockSocksConnect(t, "backup-test")
	defer stopProxy()
	proxyURL := fmt.Sprintf("socks5://backup-test:backup-test@127.0.0.1:%d", proxyPort)
	client, err := (&Tgbot{}).NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", proxyURL, server.URL)
	if err != nil {
		t.Fatal(err)
	}
	tgBotMutex.Lock()
	previous, wasRunning, recipients := bot, isRunning, adminIds
	bot, isRunning, adminIds = client, true, []int64{67890}
	tgBotMutex.Unlock()
	defer func() {
		tgBotMutex.Lock()
		bot, isRunning, adminIds = previous, wasRunning, recipients
		tgBotMutex.Unlock()
	}()
	(&Tgbot{}).SendReport()
	if len(deliveries) == 0 {
		t.Fatal("scheduled backup sent nothing")
	}
	first := <-deliveries
	z, err := zip.NewReader(bytes.NewReader(first.payload), int64(len(first.payload)))
	if err != nil || len(z.File) < 3 {
		t.Fatalf("scheduled backup did not send a versioned archive: %v", err)
	}
	if !strings.Contains(first.caption, "near-both") {
		t.Fatalf("threshold list missing from document caption: %s", first.caption)
	}
	report := first.caption
	for len(deliveries) > 0 {
		report += (<-deliveries).message
	}
	pages := ActivityService{}
	quota, quotaErr := pages.LowQuotaClients(&owner, 0)
	validity, validityErr := pages.LowValidityClients(&owner, 0)
	if quotaErr != nil || validityErr != nil || len(quota) != 1 || len(validity) != 1 ||
		quota[0].Email != "near-both" || validity[0].Email != "near-both" {
		t.Fatalf("unexpected panel lists: quota=%v (%v), validity=%v (%v)", quota, quotaErr, validity, validityErr)
	}
	if strings.Count(report, "• near-both") != 2 || strings.Contains(report, "delegate-near-both") || strings.Contains(report, "exact-quota") || strings.Contains(report, "• disabled") || strings.Contains(report, "• expired") {
		t.Fatalf("wrong threshold report clients: %s", report)
	}
}

func TestTelegramBackupRejectsUnconfirmedUploads(t *testing.T) {
	for _, tc := range []struct {
		name, response, want string
	}{
		{"missing document", `{"ok":true,"result":{"message_id":1}}`, "could not be confirmed"},
		{"mismatched size", `{"ok":true,"result":{"document":{"file_id":"backup","file_size":999}}}`, "could not be confirmed"},
		{"upload limit", `{"ok":false,"error_code":413,"description":"Request Entity Too Large"}`, "upload limit"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				_, _ = io.WriteString(w, tc.response)
			}))
			defer server.Close()
			client, err := (&Tgbot{}).NewBot("123456789:aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa", "", server.URL)
			if err != nil {
				t.Fatal(err)
			}
			tgBotMutex.Lock()
			previous := bot
			bot = client
			tgBotMutex.Unlock()
			defer func() {
				tgBotMutex.Lock()
				bot = previous
				tgBotMutex.Unlock()
			}()
			err = (&Tgbot{}).sendPanelBackup(67890, []byte("backup"), nil)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Fatalf("got %v, want an error containing %q", err, tc.want)
			}
		})
	}
}

func TestPanelBackupRejectsEscapingArchiveEntriesBeforeRestore(t *testing.T) {
	for _, name := range []string{"cert/../../outside", "/etc/vpn-ui-test", "cert/acme/acme.sh"} {
		t.Run(name, func(t *testing.T) {
			var contents bytes.Buffer
			archive := zip.NewWriter(&contents)
			entry, err := archive.Create(name)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := entry.Write([]byte("unexpected")); err != nil {
				t.Fatal(err)
			}
			if err := archive.Close(); err != nil {
				t.Fatal(err)
			}
			if err := stagePanelBackup(bytes.NewReader(contents.Bytes()), int64(contents.Len()), t.TempDir()); err == nil {
				t.Fatal("invalid archive entry accepted")
			}
		})
	}
}

func repackBackupWithoutDirectoryOrLinkMetadata(t *testing.T, data []byte) []byte {
	t.Helper()
	reader, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var output bytes.Buffer
	writer := zip.NewWriter(&output)
	for _, f := range reader.File {
		if f.FileInfo().IsDir() {
			continue
		}
		entry, err := writer.Create(f.Name)
		if err != nil {
			t.Fatal(err)
		}
		from, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		_, err = io.Copy(entry, from)
		closeErr := from.Close()
		if err != nil || closeErr != nil {
			t.Fatalf("copy archive entry: %v / %v", err, closeErr)
		}
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return output.Bytes()
}
