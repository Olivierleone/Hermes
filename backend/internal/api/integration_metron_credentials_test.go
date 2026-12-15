package api

import (
	"crypto/tls"
	"net/http/httptest"
	"testing"
)

func TestMetronCredentialTransport(t *testing.T) {
	t.Setenv("HERMES_INTEGRATION_LOOPBACK", "0")

	request := httptest.NewRequest(
		"PUT", "http://192.168.2.19:8100/api/settings/integrations/metron",
		nil,
	)

	request.RemoteAddr = "192.168.2.10:45000"

	if metronCredentialTransportAllowed(request) {
		t.Fatal("Unencrypted LAN request accepted")
	}

	request.Header.Set("X-Forwarded-Proto", "https")

	if metronCredentialTransportAllowed(request) {
		t.Fatal("Untrusted forwarded header accepted")
	}

	request.TLS = &tls.ConnectionState{}

	if !metronCredentialTransportAllowed(request) {
		t.Fatal("TLS request rejected")
	}

	request.TLS = nil
	request.RemoteAddr = "127.0.0.1:45000"
	request.Host = "127.0.0.1:8100"

	if metronCredentialTransportAllowed(request) {
		t.Fatal("Loopback accepted without explicit opt-in")
	}

	t.Setenv("HERMES_INTEGRATION_LOOPBACK", "1")

	if !metronCredentialTransportAllowed(request) {
		t.Fatal("Trusted loopback rejected")
	}

	request.Host = "192.168.2.19:8100"

	if metronCredentialTransportAllowed(request) {
		t.Fatal("Non-loopback host accepted")
	}

	request.Host = "127.0.0.1:8100"
	request.RemoteAddr = "192.168.2.10:45000"

	if metronCredentialTransportAllowed(request) {
		t.Fatal("Remote client impersonated loopback")
	}

	t.Log("Unencrypted LAN requests rejected.")
	t.Log("Untrusted forwarded headers rejected.")
	t.Log("TLS and explicitly trusted loopback verified.")
	t.Log("METRON TRANSPORT SECURITY PASSED")
}

func TestMetronCredentialValidation(t *testing.T) {
	valid := []metronCredentials{
		{Token: "fixture-token"},
		{Username: "fixture", Password: "fixture-password"},
	}

	invalid := []metronCredentials{
		{},
		{Token: "token", Username: "mixed"},
		{Token: "token\r\nheader"},
		{Username: "fixture"},
		{Username: "invalid:user", Password: "password"},
	}

	for _, credentials := range valid {
		if _, err := validateMetronCredentials(credentials); err != nil {
			t.Fatal("Valid credentials rejected")
		}
	}

	for _, credentials := range invalid {
		if _, err := validateMetronCredentials(credentials); err == nil {
			t.Fatal("Invalid credentials accepted")
		}
	}

	t.Log("Both authentication methods validated.")
	t.Log("Malformed credentials rejected.")
	t.Log("METRON CREDENTIAL INPUT VALIDATION PASSED")
}

func TestMetronPrivateHTTPOptIn(t *testing.T) {
	t.Setenv("HERMES_PRIVATE_HTTP", "0")
	t.Setenv("HERMES_INTEGRATION_PRIVATE_HTTP", "0")
	t.Setenv("HERMES_INTEGRATION_LOOPBACK", "0")

	request := httptest.NewRequest(
		"PUT",
		"http://192.168.2.19:8100/api/settings/integrations/metron",
		nil,
	)

	request.RemoteAddr = "192.168.2.10:45000"

	if metronCredentialTransportAllowed(request) {
		t.Fatal("HTTP accepted without opt-in")
	}

	t.Setenv("HERMES_PRIVATE_HTTP", "1")

	if metronCredentialTransportAllowed(request) {
		t.Fatal("Private HTTP alone permitted credentials")
	}

	t.Setenv("HERMES_INTEGRATION_PRIVATE_HTTP", "1")

	if !metronCredentialTransportAllowed(request) {
		t.Fatal("Explicit private HTTP opt-in rejected")
	}

	t.Setenv("HERMES_PRIVATE_HTTP", "0")

	if metronCredentialTransportAllowed(request) {
		t.Fatal("HTTP permitted outside private HTTP mode")
	}

	t.Log("Default HTTP credential restriction preserved.")
	t.Log("Explicit private HTTP configuration accepted.")
	t.Log("METRON PRIVATE HTTP VALIDATION PASSED")
}
