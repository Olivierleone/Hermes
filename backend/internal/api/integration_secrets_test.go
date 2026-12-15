package api

import (
	"bytes"
	"path/filepath"
	"testing"
)

func TestMetronCredentialEncryption(t *testing.T) {
	path := filepath.Join(t.TempDir(), "integration.key")

	key, err := ensureIntegrationKey(path)

	if err != nil {
		t.Fatal(err)
	}

	original := metronCredentials{
		Token: "fixture-token-not-a-real-credential",
	}

	first, err := sealMetronCredentials(key, original)

	if err != nil {
		t.Fatal(err)
	}

	second, err := sealMetronCredentials(key, original)

	if err != nil {
		t.Fatal(err)
	}

	if bytes.Equal(first, second) {
		t.Fatal("Encryption nonce was reused")
	}

	if bytes.Contains(first, []byte(original.Token)) {
		t.Fatal("Plaintext credential found")
	}

	restoredKey, err := readIntegrationKey(path)

	if err != nil || !bytes.Equal(key, restoredKey) {
		t.Fatal("Encryption key was not preserved")
	}

	restored, err := openMetronCredentials(
		restoredKey, first,
	)

	if err != nil || restored != original {
		t.Fatal("Credential restoration failed")
	}

	wrong := append([]byte(nil), key...)
	wrong[0] ^= 1

	if _, err := openMetronCredentials(wrong, first); err == nil {
		t.Fatal("Incorrect encryption key accepted")
	}

	damaged := append([]byte(nil), first...)
	damaged[len(damaged)-1] ^= 1

	if _, err := openMetronCredentials(key, damaged); err == nil {
		t.Fatal("Modified ciphertext accepted")
	}

	t.Log("Credential encryption verified.")
	t.Log("Unique encryption nonces verified.")
	t.Log("Persistent encryption key verified.")
	t.Log("Incorrect keys and modified ciphertext rejected.")
	t.Log("METRON CREDENTIAL SECURITY TEST PASSED")
}
