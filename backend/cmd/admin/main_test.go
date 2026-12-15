package main

import (
	"encoding/json"
	"hermes/internal/auth"
	"hermes/internal/database"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalSetupAndRecovery(t *testing.T) {
	path := filepath.Join(t.TempDir(), "fixture.db")
	originalArgs, originalInput := os.Args, os.Stdin
	defer func() { os.Args = originalArgs; os.Stdin = originalInput }()
	invoke := func(mode, password string) error {
		reader, writer, err := os.Pipe()
		if err != nil {
			t.Fatal(err)
		}
		defer reader.Close()
		if err := json.NewEncoder(writer).Encode(map[string]string{"username": "fixture", "password": password}); err != nil {
			t.Fatal(err)
		}
		writer.Close()
		os.Args = []string{"hermes-admin", mode, path}
		os.Stdin = reader
		return run()
	}
	if err := invoke("setup", "synthetic-first-password"); err != nil {
		t.Fatal(err)
	}
	if err := invoke("setup", "synthetic-second-password"); err == nil {
		t.Fatal("bootstrap reopened")
	}
	if err := invoke("recover", "synthetic-second-password"); err != nil {
		t.Fatal(err)
	}
	db, err := database.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var hash string
	if err := db.QueryRow(`SELECT password_hash FROM users WHERE username='fixture'`).Scan(&hash); err != nil {
		t.Fatal(err)
	}
	if ok, err := auth.VerifyPassword(hash, "synthetic-second-password"); err != nil || !ok {
		t.Fatal("recovery password not applied")
	}
}
