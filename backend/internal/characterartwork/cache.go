package characterartwork

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

const (
	MaxImageBytes = 10 << 20
	MaxPixels     = 16000000
	MaxDimension  = 8192
	AllowedHost   = "static.metron.cloud"
)

type CachedArtwork struct {
	Key    string
	SHA256 string
	Width  int
	Height int
	Bytes  int64
}

type Cache struct {
	directory string
	client    *http.Client
}

func validateURL(raw string) (*url.URL, error) {
	if len(raw) > 8192 {
		return nil, fmt.Errorf("artwork URL too long")
	}

	u, err := url.Parse(raw)

	if err != nil ||
		u.Scheme != "https" ||
		!strings.EqualFold(u.Hostname(), AllowedHost) ||
		u.User != nil ||
		u.Fragment != "" ||
		u.Opaque != "" ||
		(u.Port() != "" && u.Port() != "443") {
		return nil, fmt.Errorf("artwork URL rejected")
	}

	return u, nil
}

var blockedNetworks = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("64:ff9b::/96"),
	netip.MustParsePrefix("64:ff9b:1::/48"),
	netip.MustParsePrefix("2001::/32"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
}

func publicAddress(ip netip.Addr) bool {
	ip = ip.Unmap()

	if !ip.IsGlobalUnicast() ||
		ip.IsPrivate() ||
		ip.IsLoopback() ||
		ip.IsLinkLocalUnicast() {
		return false
	}

	for _, prefix := range blockedNetworks {
		if prefix.Contains(ip) {
			return false
		}
	}

	return true
}

func secureDial(
	ctx context.Context,
	network, address string,
) (net.Conn, error) {
	host, port, err := net.SplitHostPort(address)

	if err != nil ||
		!strings.EqualFold(host, AllowedHost) ||
		port != "443" {
		return nil, fmt.Errorf("artwork destination rejected")
	}

	addresses, err := net.DefaultResolver.LookupNetIP(
		ctx, "ip", host,
	)

	if err != nil || len(addresses) == 0 {
		return nil, fmt.Errorf("artwork DNS lookup failed")
	}

	// Reject mixed public/private DNS answers.
	for _, ip := range addresses {
		if !publicAddress(ip) {
			return nil, fmt.Errorf("unsafe artwork address")
		}
	}

	dialer := net.Dialer{
		Timeout: 10 * time.Second,
	}

	// Connect to the validated IP directly.
	// TLS still validates the original hostname.
	for _, ip := range addresses {
		conn, err := dialer.DialContext(
			ctx,
			network,
			net.JoinHostPort(ip.String(), port),
		)

		if err == nil {
			return conn, nil
		}
	}

	return nil, fmt.Errorf("artwork connection failed")
}

func New(directory string) (*Cache, error) {
	if strings.TrimSpace(directory) == "" {
		return nil, fmt.Errorf("empty artwork directory")
	}

	if err := os.MkdirAll(directory, 0700); err != nil {
		return nil, err
	}

	transport := &http.Transport{
		Proxy:                  nil,
		DialContext:            secureDial,
		TLSHandshakeTimeout:    10 * time.Second,
		ResponseHeaderTimeout:  15 * time.Second,
		MaxResponseHeaderBytes: 64 << 10,
		MaxIdleConns:           2,
		MaxConnsPerHost:        2,
		IdleConnTimeout:        30 * time.Second,
		DisableCompression:     true,
	}

	client := &http.Client{
		Transport: transport,
		Timeout:   30 * time.Second,
		CheckRedirect: func(
			_ *http.Request,
			_ []*http.Request,
		) error {
			return http.ErrUseLastResponse
		},
	}

	return &Cache{
		directory: directory,
		client:    client,
	}, nil
}

func (c *Cache) Close() {
	c.client.CloseIdleConnections()
}

func (c *Cache) Fetch(
	ctx context.Context,
	rawURL string,
) (CachedArtwork, error) {
	var result CachedArtwork

	u, err := validateURL(rawURL)

	if err != nil {
		return result, err
	}

	request, err := http.NewRequestWithContext(
		ctx, http.MethodGet, u.String(), nil,
	)

	if err != nil {
		return result, fmt.Errorf("invalid artwork request")
	}

	request.Header.Set("User-Agent", "Hermes-CharacterArtwork/1.0")
	request.Header.Set("Accept", "image/jpeg, image/png")

	// This client has no authentication or cookie jar.
	response, err := c.client.Do(request)

	if err != nil {
		return result, fmt.Errorf("artwork request failed")
	}

	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return result, fmt.Errorf(
			"artwork HTTP status %d",
			response.StatusCode,
		)
	}

	if response.ContentLength > MaxImageBytes {
		return result, fmt.Errorf("artwork exceeds byte limit")
	}

	data, err := io.ReadAll(
		io.LimitReader(
			response.Body, MaxImageBytes+1,
		),
	)

	if err != nil {
		return result, err
	}

	return c.store(data)
}

func (c *Cache) store(
	data []byte,
) (CachedArtwork, error) {
	var result CachedArtwork

	if len(data) == 0 || len(data) > MaxImageBytes {
		return result, fmt.Errorf("invalid artwork size")
	}

	config, format, err := image.DecodeConfig(
		bytes.NewReader(data),
	)

	if err != nil ||
		(format != "jpeg" && format != "png") {
		return result, fmt.Errorf("unsupported artwork format")
	}

	if config.Width < 1 ||
		config.Height < 1 ||
		config.Width > MaxDimension ||
		config.Height > MaxDimension ||
		int64(config.Width)*int64(config.Height) > MaxPixels {
		return result, fmt.Errorf("artwork dimensions rejected")
	}

	decoded, _, err := image.Decode(
		bytes.NewReader(data),
	)

	if err != nil {
		return result, fmt.Errorf("invalid artwork image")
	}

	if decoded.Bounds().Dx() != config.Width ||
		decoded.Bounds().Dy() != config.Height {
		return result, fmt.Errorf("artwork dimensions mismatch")
	}

	// Normalize to JPEG so metadata, trailing data and
	// unexpected original file contents are not served.
	var normalized bytes.Buffer

	if err := jpeg.Encode(
		&normalized,
		decoded,
		&jpeg.Options{Quality: 90},
	); err != nil {
		return result, err
	}

	if normalized.Len() > MaxImageBytes {
		return result, fmt.Errorf("normalized artwork too large")
	}

	data = normalized.Bytes()

	hash := sha256.Sum256(data)
	digest := hex.EncodeToString(hash[:])
	key := digest + ".jpg"

	destination := filepath.Join(c.directory, key)

	result = CachedArtwork{
		Key:    key,
		SHA256: digest,
		Width:  config.Width,
		Height: config.Height,
		Bytes:  int64(len(data)),
	}

	existing, err := os.ReadFile(destination)

	if err == nil {
		existingHash := sha256.Sum256(existing)

		if existingHash != hash {
			return CachedArtwork{},
				fmt.Errorf("cached artwork integrity mismatch")
		}

		return result, nil
	}

	if !os.IsNotExist(err) {
		return CachedArtwork{}, err
	}

	temp, err := os.CreateTemp(
		c.directory, ".artwork-*.tmp",
	)

	if err != nil {
		return CachedArtwork{}, err
	}

	defer os.Remove(temp.Name())
	defer temp.Close()

	if _, err := temp.Write(data); err != nil {
		return CachedArtwork{}, err
	}

	if err := temp.Sync(); err != nil {
		return CachedArtwork{}, err
	}

	if err := temp.Close(); err != nil {
		return CachedArtwork{}, err
	}

	if err := os.Rename(
		temp.Name(), destination,
	); err != nil {
		// Another worker may have stored identical artwork.
		existing, readErr := os.ReadFile(destination)

		if readErr != nil ||
			sha256.Sum256(existing) != hash {
			return CachedArtwork{}, err
		}
	}

	return result, nil
}
