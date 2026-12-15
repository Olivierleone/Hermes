package api

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"runtime"
)

const metronCredentialAAD = "hermes:metron:credentials:v1"

type metronCredentials struct {
	Token    string `json:"token,omitempty"`
	Username string `json:"username,omitempty"`
	Password string `json:"password,omitempty"`
}

func readIntegrationKey(path string) ([]byte, error) {
	info, err := os.Lstat(path)
	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() || info.Size() != 32 {
		return nil, fmt.Errorf("invalid integration encryption key")
	}

	if runtime.GOOS != "windows" &&
		info.Mode().Perm()&0077 != 0 {
		return nil, fmt.Errorf("integration key permissions are unsafe")
	}

	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	key, err := io.ReadAll(io.LimitReader(file, 33))

	if err != nil || len(key) != 32 {
		return nil, fmt.Errorf("unable to read integration key")
	}

	return key, nil
}

func ensureIntegrationKey(path string) ([]byte, error) {
	key, err := readIntegrationKey(path)

	if err == nil {
		return key, nil
	}

	if !os.IsNotExist(err) {
		return nil, err
	}

	key = make([]byte, 32)

	if _, err := rand.Read(key); err != nil {
		return nil, err
	}

	file, err := os.OpenFile(
		path,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		0600,
	)

	if os.IsExist(err) {
		return readIntegrationKey(path)
	}

	if err != nil {
		return nil, err
	}

	success := false

	defer func() {
		file.Close()

		if !success {
			os.Remove(path)
		}
	}()

	if _, err := file.Write(key); err != nil {
		return nil, err
	}

	if err := file.Sync(); err != nil {
		return nil, err
	}

	if err := file.Close(); err != nil {
		return nil, err
	}

	success = true

	return key, nil
}

func integrationCipher(key []byte) (cipher.AEAD, error) {
	if len(key) != 32 {
		return nil, fmt.Errorf("invalid encryption key length")
	}

	block, err := aes.NewCipher(key)

	if err != nil {
		return nil, err
	}

	return cipher.NewGCM(block)
}

func sealMetronCredentials(
	key []byte,
	credentials metronCredentials,
) ([]byte, error) {
	gcm, err := integrationCipher(key)

	if err != nil {
		return nil, err
	}

	plaintext, err := json.Marshal(credentials)

	if err != nil {
		return nil, err
	}

	if len(plaintext) > 12288 {
		return nil, fmt.Errorf("credential payload exceeds limit")
	}

	nonce := make([]byte, gcm.NonceSize())

	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}

	return gcm.Seal(
		nonce,
		nonce,
		plaintext,
		[]byte(metronCredentialAAD),
	), nil
}

func openMetronCredentials(
	key, sealed []byte,
) (metronCredentials, error) {
	var credentials metronCredentials

	gcm, err := integrationCipher(key)

	if err != nil {
		return credentials, err
	}

	if len(sealed) < gcm.NonceSize()+gcm.Overhead() ||
		len(sealed) > 16384 {
		return credentials, fmt.Errorf("invalid encrypted credentials")
	}

	nonce := sealed[:gcm.NonceSize()]

	plaintext, err := gcm.Open(
		nil,
		nonce,
		sealed[gcm.NonceSize():],
		[]byte(metronCredentialAAD),
	)

	if err != nil {
		return credentials, fmt.Errorf("credential authentication failed")
	}

	if err := json.Unmarshal(plaintext, &credentials); err != nil {
		return metronCredentials{},
			fmt.Errorf("invalid decrypted credentials")
	}

	return credentials, nil
}
