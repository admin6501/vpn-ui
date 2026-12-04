package service

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"
	"io"
	"os"

	"golang.org/x/crypto/scrypt"
)

// The prefix also encodes the encryption format version. The authenticated header
// is followed by a fresh scrypt salt, a GCM nonce, and the sealed ZIP.
const panelBackupEncryptedMagic = "VPB1"
const backupSaltSize = 32

func PanelBackupPreviewExtension() string {
	if os.Getenv("VPNUI_BACKUP_PASSWORD_FILE") != "" {
		return ".vpnbackup"
	}
	return ".zip"
}

func PanelBackupExtension(data []byte) string {
	if bytes.HasPrefix(data, []byte(panelBackupEncryptedMagic)) {
		return ".vpnbackup"
	}
	return ".zip"
}

func panelBackupPassword() ([]byte, error) {
	file := os.Getenv("VPNUI_BACKUP_PASSWORD_FILE")
	if file == "" {
		return nil, nil
	}
	in, err := os.Open(file)
	if err != nil {
		return nil, errors.New("cannot open the panel backup password file")
	}
	defer in.Close()
	info, err := in.Stat()
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0077 != 0 {
		return nil, errors.New("panel backup password file must be a private regular file")
	}
	password, err := io.ReadAll(io.LimitReader(in, 4097))
	if err != nil || len(password) > 4096 {
		return nil, errors.New("cannot read the panel backup password")
	}
	password = bytes.TrimRight(password, "\r\n")
	if len(password) < 16 {
		return nil, errors.New("panel backup password must contain at least 16 bytes")
	}
	return password, nil
}

func panelBackupCipher(password, salt []byte) (cipher.AEAD, error) {
	key, err := scrypt.Key(password, salt, 1<<15, 8, 1, 32)
	if err != nil {
		return nil, err
	}
	defer clear(key)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(block)
}

func protectPanelBackup(archive []byte) ([]byte, error) {
	password, err := panelBackupPassword()
	if err != nil || password == nil {
		return archive, err
	}
	defer clear(password)
	salt := make([]byte, backupSaltSize)
	if _, err := rand.Read(salt); err != nil {
		return nil, err
	}
	aead, err := panelBackupCipher(password, salt)
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	header := append([]byte(panelBackupEncryptedMagic), salt...)
	header = append(header, nonce...)
	return aead.Seal(header, nonce, archive, bytes.Clone(header)), nil
}

func openProtectedPanelBackup(data []byte) ([]byte, error) {
	password, err := panelBackupPassword()
	if err != nil {
		return nil, err
	}
	if password == nil {
		return nil, errors.New("encrypted backup requires VPNUI_BACKUP_PASSWORD_FILE")
	}
	defer clear(password)
	start := len(panelBackupEncryptedMagic)
	if len(data) < start+backupSaltSize {
		return nil, errors.New("invalid encrypted backup")
	}
	aead, err := panelBackupCipher(password, data[start:start+backupSaltSize])
	if err != nil {
		return nil, err
	}
	nonceOffset := start + backupSaltSize
	headerSize := nonceOffset + aead.NonceSize()
	if len(data) < headerSize+aead.Overhead() {
		return nil, errors.New("invalid encrypted backup")
	}
	archive, err := aead.Open(data[headerSize:headerSize], data[nonceOffset:headerSize], data[headerSize:], data[:headerSize])
	if err != nil {
		return nil, errors.New("encrypted backup password is incorrect or the archive was altered")
	}
	return archive, nil
}
