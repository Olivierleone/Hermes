package main

import "testing"

// TestDefaultListenAddress verifies compatibility with
// existing Hermes installations.
func TestDefaultListenAddress(t *testing.T) {
	t.Setenv("HERMES_ADDR", "")

	if got := listenAddress(); got != "0.0.0.0:8099" {
		t.Fatalf("unexpected default address: %s", got)
	}
}

// TestCustomListenAddress verifies isolated development
// server configuration.
func TestCustomListenAddress(t *testing.T) {
	t.Setenv("HERMES_ADDR", "127.0.0.1:8100")

	if got := listenAddress(); got != "127.0.0.1:8100" {
		t.Fatalf("unexpected custom address: %s", got)
	}
}

// TestWhitespaceListenAddress verifies safe fallback
// when the configured address contains only whitespace.
func TestWhitespaceListenAddress(t *testing.T) {
	t.Setenv("HERMES_ADDR", "   ")

	if got := listenAddress(); got != "0.0.0.0:8099" {
		t.Fatalf("unexpected fallback address: %s", got)
	}
}

// TestTrimmedListenAddress verifies that surrounding
// whitespace is removed from configured addresses.
func TestTrimmedListenAddress(t *testing.T) {
	t.Setenv("HERMES_ADDR", " 127.0.0.1:8100 ")

	if got := listenAddress(); got != "127.0.0.1:8100" {
		t.Fatalf("unexpected trimmed address: %s", got)
	}
}
