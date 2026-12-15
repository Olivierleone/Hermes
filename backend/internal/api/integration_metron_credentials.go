package api

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"strings"
	"unicode"
)

// Never trust forwarded headers as proof of encryption.
func metronCredentialTransportAllowed(r *http.Request) bool {
	if r.TLS != nil {
		return true
	}

	// Explicit opt-in for private HTTP installations.
	// Authentication, origin and CSRF checks still apply.
	if os.Getenv("HERMES_PRIVATE_HTTP") == "1" &&
		os.Getenv("HERMES_INTEGRATION_PRIVATE_HTTP") == "1" {
		return true
	}

	// Explicit opt-in for trusted local access, including
	// an encrypted SSH tunnel terminating on loopback.
	if os.Getenv("HERMES_INTEGRATION_LOOPBACK") != "1" {
		return false
	}

	remote, _, err := net.SplitHostPort(r.RemoteAddr)

	if err != nil {
		return false
	}

	ip := net.ParseIP(remote)

	if ip == nil || !ip.IsLoopback() {
		return false
	}

	host := r.Host

	if parsed, _, err := net.SplitHostPort(host); err == nil {
		host = parsed
	}

	host = strings.Trim(host, "[]")

	if strings.EqualFold(host, "localhost") {
		return true
	}

	ip = net.ParseIP(host)

	return ip != nil && ip.IsLoopback()
}

func validateMetronCredentials(
	input metronCredentials,
) (metronCredentials, error) {
	input.Token = strings.TrimSpace(input.Token)
	input.Username = strings.TrimSpace(input.Username)

	if len(input.Token) > 4096 ||
		len(input.Username) > 256 ||
		len(input.Password) > 4096 {
		return metronCredentials{},
			fmt.Errorf("credential length exceeds limit")
	}

	if input.Token != "" {
		if input.Username != "" || input.Password != "" {
			return metronCredentials{},
				fmt.Errorf("mixed authentication methods")
		}

		for _, character := range input.Token {
			if character < 33 || character > 126 {
				return metronCredentials{},
					fmt.Errorf("invalid token characters")
			}
		}

		return input, nil
	}

	if input.Username == "" || input.Password == "" {
		return metronCredentials{},
			fmt.Errorf("incomplete credentials")
	}

	if strings.Contains(input.Username, ":") {
		return metronCredentials{},
			fmt.Errorf("invalid username")
	}

	if strings.IndexFunc(input.Username, unicode.IsControl) >= 0 ||
		strings.IndexFunc(input.Password, unicode.IsControl) >= 0 {
		return metronCredentials{},
			fmt.Errorf("invalid credential characters")
	}

	return input, nil
}
