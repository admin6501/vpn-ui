package service

import (
	"archive/zip"
	"bytes"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"github.com/mhsanaei/3x-ui/v2/config"
	"github.com/mhsanaei/3x-ui/v2/database"
)

const maxPanelBackupBytes = 512 << 20

type panelBackupManifest struct {
	Version       int               `json:"version"`
	CertRoot      string            `json:"certRoot"`
	ListenerFiles map[string]string `json:"listenerFiles,omitempty"`
}

func backupCertificateRoot() string { return filepath.Dir(DefaultSSLStoreRoot()) }

// BuildPanelBackup is the single export path used by the panel and Telegram.
func (s *ServerService) BuildPanelBackup() ([]byte, error) {
	databaseImportMu.Lock()
	defer databaseImportMu.Unlock()
	return s.buildPanelBackup()
}

func (s *ServerService) buildPanelBackup() ([]byte, error) {
	root, err := filepath.Abs(backupCertificateRoot())
	if err != nil {
		return nil, err
	}
	snapshot, cleanup, err := panelDatabaseSnapshot()
	if err != nil {
		return nil, err
	}
	defer cleanup()
	snapshotInfo, err := os.Stat(snapshot)
	if err != nil {
		return nil, err
	}
	if snapshotInfo.Size() > maxPanelBackupBytes {
		return nil, errors.New("panel database exceeds the backup size limit")
	}
	db, err := os.ReadFile(snapshot)
	if err != nil {
		return nil, err
	}
	listeners, err := backupListenerPaths(snapshot)
	if err != nil {
		return nil, err
	}
	listenerFiles := make(map[string]string)
	for key, filename := range listeners {
		if filename != "" && !strings.HasPrefix(filepath.Clean(filename), root+"/") {
			listenerFiles[key] = "portable-listeners/" + key + ".pem"
		}
	}
	var output bytes.Buffer
	archive := zip.NewWriter(&output)
	write := func(name string, data []byte) error {
		entry, err := archive.Create(name)
		if err != nil {
			return err
		}
		_, err = entry.Write(data)
		return err
	}
	manifest, err := json.Marshal(panelBackupManifest{Version: 1, CertRoot: root, ListenerFiles: listenerFiles})
	if err != nil {
		return nil, err
	}
	if err := write("manifest.json", manifest); err != nil {
		return nil, err
	}
	if err := write("panel.db", db); err != nil {
		return nil, err
	}
	if _, err := archive.Create("cert/"); err != nil {
		return nil, err
	}
	var size int64 = int64(len(db))
	for key, name := range listenerFiles {
		in, err := os.Open(listeners[key])
		if err != nil {
			return nil, fmt.Errorf("cannot back up configured SSL input %s: %w", key, err)
		}
		payload, err := io.ReadAll(io.LimitReader(in, 8<<20+1))
		err = errors.Join(err, in.Close())
		if err != nil {
			return nil, err
		}
		if len(payload) > 8<<20 {
			return nil, errors.New("configured SSL input is too large")
		}
		if err := write("cert/"+name, payload); err != nil {
			return nil, err
		}
		size += int64(len(payload))
	}

	err = filepath.WalkDir(root, func(file string, entry fs.DirEntry, walkErr error) error {
		if file == root && errors.Is(walkErr, fs.ErrNotExist) {
			return nil
		}
		if walkErr != nil || file == root {
			return walkErr
		}
		rel, err := filepath.Rel(root, file)
		if err != nil {
			return err
		}
		name := "cert/" + filepath.ToSlash(rel)
		if skipBackupCertificatePath(name) || listenerFiles[path.Base(strings.TrimSuffix(name, ".pem"))] == name[5:] {
			if entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		info, err := entry.Info()
		if err != nil {
			return err
		}
		header, err := zip.FileInfoHeader(info)
		if err != nil {
			return err
		}
		header.Name = name
		if entry.IsDir() {
			header.Name += "/"
		} else {
			header.Method = zip.Deflate
		}
		size += info.Size()
		if size > maxPanelBackupBytes {
			return errors.New("panel backup exceeds the size limit")
		}
		out, err := archive.CreateHeader(header)
		if err != nil || entry.IsDir() {
			return err
		}
		if info.Mode()&os.ModeSymlink != 0 {
			target, err := os.Readlink(file)
			if err != nil {
				return err
			}
			if !validBackupCertificateLink(name, target) {
				return fmt.Errorf("unsupported SSL symlink in backup: %s", name)
			}
			_, err = io.WriteString(out, target)
			return err
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("unsupported SSL file in backup: %s", name)
		}
		in, err := os.Open(file)
		if err != nil {
			return err
		}
		defer in.Close()
		n, err := io.Copy(out, io.LimitReader(in, info.Size()+1))
		if err == nil && n != info.Size() {
			return errors.New("SSL files changed during backup; retry the export")
		}
		return err
	})
	if err != nil {
		return nil, err
	}
	if err := archive.Close(); err != nil {
		return nil, err
	}
	return protectPanelBackup(output.Bytes())
}

func skipBackupCertificatePath(name string) bool {
	base := path.Base(name)
	if base == sslScratchDir || base == sslLockFileName || strings.HasPrefix(base, ".") {
		return true
	}
	// The panel re-extracts the pinned ACME program and DNS helpers from its own binary.
	return strings.HasSuffix(base, ".sh") || base == "acme.sh.env"
}

func validBackupCertificateLink(name, target string) bool {
	parts := strings.Split(target, "/")
	return path.Base(name) == sslActiveLink && !strings.Contains(target, "\\") &&
		path.Clean(target) == target && len(parts) == 3 && parts[0] == sslVersionsDir &&
		parts[1] != ".." && parts[2] != ".."
}

// A ZIP repacker may store a managed active link as a small regular file.
func portableActiveLinkName(name string) bool {
	parts := strings.Split(name, "/")
	return name == "cert/managed/"+sslActiveLink ||
		(len(parts) == 4 && parts[0] == "cert" && parts[1] == "profiles" && parts[3] == sslActiveLink)
}

func stagePanelBackup(upload io.ReaderAt, size int64, stage string) error {
	reader, err := zip.NewReader(upload, size)
	if err != nil {
		return err
	}
	var manifest panelBackupManifest
	seen := make(map[string]bool)
	type activeLink struct{ name, target string }
	var links []activeLink
	var expanded uint64
	var hasCertTree bool
	for _, entry := range reader.File {
		name := strings.TrimSuffix(entry.Name, "/")
		if !fs.ValidPath(name) || name == "." || strings.Contains(name, "\\") || seen[name] ||
			(name != "manifest.json" && name != "panel.db" && name != "cert" && !strings.HasPrefix(name, "cert/")) {
			return errors.New("invalid or duplicate path in panel backup")
		}
		seen[name] = true
		hasCertTree = hasCertTree || name == "cert" || strings.HasPrefix(name, "cert/")
		if entry.UncompressedSize64 > maxPanelBackupBytes-expanded || len(seen) > 20000 {
			return errors.New("panel backup exceeds extraction limits")
		}
		expanded += entry.UncompressedSize64
		if name == "manifest.json" {
			if entry.UncompressedSize64 > 8192 {
				return errors.New("invalid panel backup manifest")
			}
			raw, err := readBackupEntry(entry, 8192)
			if err != nil {
				return err
			}
			if err := json.Unmarshal(raw, &manifest); err != nil {
				return err
			}
			continue
		}
		if name != "panel.db" && skipBackupCertificatePath(name) {
			return errors.New("unexpected SSL program or transient state in backup")
		}
		destination := filepath.Join(stage, filepath.FromSlash(name))
		if entry.FileInfo().IsDir() {
			if name == "panel.db" {
				return errors.New("invalid panel backup database")
			}
			if err := os.MkdirAll(destination, 0700); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(destination), 0700); err != nil {
			return err
		}
		if entry.Mode()&os.ModeSymlink != 0 || (entry.Mode().IsRegular() && portableActiveLinkName(name)) {
			if entry.UncompressedSize64 > 1024 {
				return errors.New("invalid SSL active link")
			}
			data, err := readBackupEntry(entry, 1024)
			if err != nil {
				return err
			}
			if !validBackupCertificateLink(name, string(data)) {
				return errors.New("invalid SSL active link")
			}
			links = append(links, activeLink{destination, string(data)})
			continue
		}
		if !entry.Mode().IsRegular() || name == "cert" {
			return errors.New("invalid entry in panel backup")
		}
		if err := extractBackupEntry(entry, destination); err != nil {
			return err
		}
	}
	if manifest.Version != 1 || !filepath.IsAbs(manifest.CertRoot) || filepath.Clean(manifest.CertRoot) != manifest.CertRoot || manifest.CertRoot == "/" || !seen["panel.db"] || !hasCertTree {
		return errors.New("incomplete or unsupported panel backup")
	}
	for _, link := range links {
		if err := os.Symlink(link.target, link.name); err != nil {
			return err
		}
		if err := ValidateCertPair(filepath.Join(link.name, sslCertFileName), filepath.Join(link.name, sslKeyFileName)); err != nil {
			return errors.New("backup contains an invalid active SSL certificate/key pair")
		}
	}
	stagedDB := filepath.Join(stage, "panel.db")
	if err := database.ValidateSQLiteDB(stagedDB); err != nil {
		return err
	}
	target, err := filepath.Abs(backupCertificateRoot())
	if err != nil {
		return err
	}
	if err := rebaseBackupSSLPaths(stagedDB, manifest, target); err != nil {
		return err
	}
	if err := rebaseBackupACME(filepath.Join(stage, "cert"), manifest.CertRoot, target); err != nil {
		return err
	}
	return validateBackupListeners(stagedDB, filepath.Join(stage, "cert"), target)
}

func readBackupEntry(entry *zip.File, maximum int64) ([]byte, error) {
	in, err := entry.Open()
	if err != nil {
		return nil, err
	}
	defer in.Close()
	return io.ReadAll(io.LimitReader(in, maximum+1))
}

func extractBackupEntry(entry *zip.File, target string) error {
	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.OpenFile(target, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	n, err := io.Copy(out, io.LimitReader(in, int64(entry.UncompressedSize64)+1))
	if err == nil && uint64(n) != entry.UncompressedSize64 {
		err = errors.New("invalid uncompressed backup entry size")
	}
	return errors.Join(err, out.Close())
}

func rebaseBackupSSLPaths(dbPath string, manifest panelBackupManifest, destination string) error {
	source := manifest.CertRoot
	if source == destination && len(manifest.ListenerFiles) == 0 {
		return nil
	}
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return err
	}
	defer db.Close()
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	prefix := filepath.Clean(source) + "/"
	if _, err := tx.Exec(`UPDATE settings SET value=? || substr(value,length(?)+1) WHERE key IN
		('webCertFile','webKeyFile','subCertFile','subKeyFile') AND substr(value,1,length(?))=?`,
		destination+"/", prefix, prefix, prefix); err != nil {
		return err
	}
	for key, relative := range manifest.ListenerFiles {
		if !isBackupListenerKey(key) || relative != "portable-listeners/"+key+".pem" {
			return errors.New("invalid listener mapping in backup")
		}
		if _, err := tx.Exec("UPDATE settings SET value=? WHERE key=?", filepath.Join(destination, relative), key); err != nil {
			return err
		}
	}
	// These existing JSON settings also contain references to SSL Manager artifacts.
	for _, column := range []string{"settings", "stream_settings"} {
		if _, err := tx.Exec("UPDATE inbounds SET "+column+"=replace("+column+",?,?) WHERE instr("+column+",?)>0",
			prefix, destination+"/", prefix); err != nil {
			return err
		}
	}
	if _, err := tx.Exec("UPDATE settings SET value=replace(value,?,?) WHERE key='xrayTemplateConfig' AND instr(value,?)>0",
		prefix, destination+"/", prefix); err != nil {
		return err
	}
	return tx.Commit()
}

func isBackupListenerKey(key string) bool {
	switch key {
	case "webCertFile", "webKeyFile", "subCertFile", "subKeyFile":
		return true
	}
	return false
}

func backupListenerPaths(dbPath string) (map[string]string, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}
	defer db.Close()
	rows, err := db.Query("SELECT key,value FROM settings WHERE key IN ('webCertFile','webKeyFile','subCertFile','subKeyFile')")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := map[string]string{}
	for rows.Next() {
		var key, value string
		if err := rows.Scan(&key, &value); err != nil {
			return nil, err
		}
		result[key] = value
	}
	return result, rows.Err()
}

func validateBackupListeners(dbPath, stagedRoot, finalRoot string) error {
	paths, err := backupListenerPaths(dbPath)
	if err != nil {
		return err
	}
	inStage := func(file string) string {
		if relative, ok := strings.CutPrefix(file, finalRoot+"/"); ok {
			return filepath.Join(stagedRoot, relative)
		}
		return ""
	}
	for _, pair := range [][2]string{{"webCertFile", "webKeyFile"}, {"subCertFile", "subKeyFile"}} {
		cert, key := inStage(paths[pair[0]]), inStage(paths[pair[1]])
		if cert == "" && key == "" {
			continue
		}
		if cert == "" || key == "" || ValidateCertPair(cert, key) != nil {
			return fmt.Errorf("invalid restored TLS listener pair for %s", pair[0])
		}
	}
	return nil
}

func rebaseBackupACME(stagedRoot, source, destination string) error {
	if source == destination {
		return nil
	}
	return filepath.WalkDir(stagedRoot, func(file string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || !entry.Type().IsRegular() || filepath.Ext(file) != ".conf" {
			return err
		}
		rel, err := filepath.Rel(stagedRoot, file)
		if err != nil {
			return err
		}
		if !strings.Contains("/"+filepath.ToSlash(rel), "/"+sslAcmeHomeDir+"/") {
			return nil
		}
		data, err := os.ReadFile(file)
		if err != nil {
			return err
		}
		lines := strings.Split(string(data), "\n")
		changed := false
		for i, line := range lines {
			key, value, _ := strings.Cut(line, "=")
			switch key {
			case "Le_RealCertPath", "Le_RealCACertPath", "Le_RealKeyPath", "Le_RealFullChainPath":
				if !strings.Contains(value, source+"/") {
					continue
				}
				if strings.ContainsAny(destination, "'\"\\\n\r") {
					return errors.New("certificate directory cannot be represented in ACME configuration")
				}
				lines[i] = key + "=" + strings.ReplaceAll(value, source+"/", destination+"/")
				changed = true
			}
		}
		if changed {
			return os.WriteFile(file, []byte(strings.Join(lines, "\n")), 0600)
		}
		return nil
	})
}

func (s *ServerService) importPanelBackup(upload io.ReaderAt, size int64) error {
	stage, err := os.MkdirTemp(config.GetDBFolderPath(), ".vpn-ui-restore-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(stage)
	if err := stagePanelBackup(upload, size, stage); err != nil {
		return err
	}
	previous, err := s.buildPanelBackup()
	if err != nil {
		return fmt.Errorf("backing up destination before restore: %w", err)
	}
	fallback, err := os.CreateTemp(config.GetDBFolderPath(), "vpn-ui-before-restore-*"+PanelBackupExtension(previous))
	if err != nil {
		return err
	}
	_, err = fallback.Write(previous)
	if err := errors.Join(err, fallback.Close()); err != nil {
		_ = os.Remove(fallback.Name())
		return err
	}
	newDB, err := os.Open(filepath.Join(stage, "panel.db"))
	if err != nil {
		return err
	}
	defer newDB.Close()
	return s.importNativeDB(newDB, func() (func() error, error) {
		root := backupCertificateRoot()
		old := filepath.Join(stage, "previous-cert")
		hadOld := true
		if err := os.Rename(root, old); errors.Is(err, fs.ErrNotExist) {
			hadOld = false
		} else if err != nil {
			return nil, err
		}
		if err := os.Rename(filepath.Join(stage, "cert"), root); err != nil {
			if hadOld {
				err = errors.Join(err, os.Rename(old, root))
			}
			return nil, err
		}
		return func() error {
			if err := os.Rename(root, filepath.Join(stage, "rejected-cert")); err != nil {
				return err
			}
			if hadOld {
				return os.Rename(old, root)
			}
			return nil
		}, nil
	})
}
