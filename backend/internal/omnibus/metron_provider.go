package omnibus

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	defaultMetronBaseURL = "https://metron.cloud"
	metronResponseLimit  = 4 << 20
)

var (
	ErrMetronDisabled      = errors.New("metron provider is disabled")
	ErrMetronCredentials   = errors.New("metron credentials are not configured")
	ErrMetronInsecureURL   = errors.New("metron provider requires HTTPS")
	ErrMetronRateLimited   = errors.New("metron provider rate limit reached")
	ErrMetronInvalidResult = errors.New("metron response has no canonical GCD identity")
)

// MetronConfig is administrator-supplied configuration. The zero value is
// disabled and never creates a network client. ResolveGCDIdentity must resolve
// an existing Hermes canonical identity; the provider never invents one.
type MetronConfig struct {
	Enabled            bool
	BaseURL            string
	APIToken           string
	Username           string
	Password           string
	RequestsPerMinute  int
	DailyLimit         int
	MaxRetries         int
	HTTPClient         *http.Client
	AllowInsecureHTTP  bool // tests/local disposable servers only
	ResolveGCDIdentity func(string) (string, bool)
}

// LoadMetronConfig reads process-local administrator configuration. It is
// disabled unless HERMES_METRON_ENABLED=1; credentials are never returned in
// errors or logs.
func LoadMetronConfig() MetronConfig {
	config := MetronConfig{
		Enabled:  strings.TrimSpace(os.Getenv("HERMES_METRON_ENABLED")) == "1",
		BaseURL:  strings.TrimRight(strings.TrimSpace(os.Getenv("HERMES_METRON_BASE_URL")), "/"),
		APIToken: strings.TrimSpace(os.Getenv("HERMES_METRON_API_TOKEN")),
		Username: os.Getenv("HERMES_METRON_USERNAME"),
		Password: os.Getenv("HERMES_METRON_PASSWORD"),
	}
	if config.BaseURL == "" {
		config.BaseURL = defaultMetronBaseURL
	}
	config.RequestsPerMinute = parsePositiveEnv("HERMES_METRON_REQUESTS_PER_MINUTE", 20, 1, 20)
	config.DailyLimit = parsePositiveEnv("HERMES_METRON_DAILY_LIMIT", 5000, 1, 5000)
	config.MaxRetries = parsePositiveEnv("HERMES_METRON_MAX_RETRIES", 2, 0, 3)
	return config
}

func parsePositiveEnv(name string, fallback, minimum, maximum int) int {
	value, err := strconv.Atoi(strings.TrimSpace(os.Getenv(name)))
	if err != nil || value < minimum || value > maximum {
		return fallback
	}
	return value
}

// NewMetronHashProvider returns nil while disabled. It validates secure
// administrator configuration before any request can be made.
func NewMetronHashProvider(config MetronConfig) (*MetronHashProvider, error) {
	if !config.Enabled {
		return nil, ErrMetronDisabled
	}
	apiToken := strings.TrimSpace(config.APIToken)
	if apiToken == "" && (strings.TrimSpace(config.Username) == "" || config.Password == "") {
		return nil, ErrMetronCredentials
	}
	base, err := url.Parse(strings.TrimRight(strings.TrimSpace(config.BaseURL), "/"))
	if err != nil || base.Scheme == "" || base.Host == "" {
		return nil, fmt.Errorf("invalid Metron base URL")
	}
	if base.Scheme != "https" && !config.AllowInsecureHTTP {
		return nil, ErrMetronInsecureURL
	}
	if config.RequestsPerMinute < 1 || config.RequestsPerMinute > 20 {
		config.RequestsPerMinute = 20
	}
	if config.DailyLimit < 1 || config.DailyLimit > 5000 {
		config.DailyLimit = 5000
	}
	if config.MaxRetries < 0 || config.MaxRetries > 3 {
		config.MaxRetries = 2
	}
	client := config.HTTPClient
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	// Clone the client rather than modifying caller-owned configuration.
	securedClient := *client

	// Metron requests must not follow HTTP redirects.
	// Pagination is handled explicitly by the series adapter.
	securedClient.CheckRedirect = func(
		req *http.Request,
		via []*http.Request,
	) error {
		return http.ErrUseLastResponse
	}

	client = &securedClient

	return &MetronHashProvider{
		baseURL:            base,
		apiToken:           apiToken,
		username:           config.Username,
		password:           config.Password,
		client:             client,
		limiter:            newMetronLimiter(config.RequestsPerMinute, config.DailyLimit),
		maxRetries:         config.MaxRetries,
		resolveGCDIdentity: config.ResolveGCDIdentity,
	}, nil
}

// MetronHashProvider is a read-only, hash-only adapter. It never downloads
// cover artwork and returns only records that resolve to an existing Hermes
// canonical GCD identity.
type MetronHashProvider struct {
	identityCache      metronIdentityCache
	baseURL            *url.URL
	apiToken           string
	username           string
	password           string
	client             *http.Client
	limiter            *metronLimiter
	maxRetries         int
	resolveGCDIdentity func(string) (string, bool)
}

type metronLimiter struct {
	mu          sync.Mutex
	minuteStart time.Time
	minuteCount int
	dayStart    time.Time
	dayCount    int
	perMinute   int
	dailyLimit  int
}

func newMetronLimiter(perMinute, dailyLimit int) *metronLimiter {
	now := time.Now()
	return &metronLimiter{minuteStart: now, dayStart: now, perMinute: perMinute, dailyLimit: dailyLimit}
}

func (l *metronLimiter) acquire(ctx context.Context) error {
	for {
		l.mu.Lock()
		now := time.Now()
		if now.Sub(l.minuteStart) >= time.Minute {
			l.minuteStart, l.minuteCount = now, 0
		}
		if now.Sub(l.dayStart) >= 24*time.Hour {
			l.dayStart, l.dayCount = now, 0
		}
		if l.minuteCount < l.perMinute && l.dayCount < l.dailyLimit {
			l.minuteCount++
			l.dayCount++
			l.mu.Unlock()
			return nil
		}
		wait := time.Minute - now.Sub(l.minuteStart)
		if l.dayCount >= l.dailyLimit {
			wait = 24*time.Hour - now.Sub(l.dayStart)
		}
		l.mu.Unlock()
		if wait < 0 {
			wait = 0
		}
		timer := time.NewTimer(wait)
		select {
		case <-timer.C:
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		}
	}
}

// SearchByCoverHash implements the existing CoverHashReferenceProvider seam.
// maxDistance is bounded to Metron's documented candidate range (0..20).
func (p *MetronHashProvider) SearchByCoverHash(ctx context.Context, coverHash string, maxDistance int) ([]CoverHashReference, error) {
	if p == nil {
		return nil, ErrMetronDisabled
	}
	hash, err := NormalizeCoverHash(coverHash)
	if err != nil {
		return nil, err
	}
	if maxDistance < 0 || maxDistance > 20 {
		return nil, fmt.Errorf("invalid Metron cover hash distance")
	}
	query := url.Values{}
	query.Set("cover_hash_near", hash)
	query.Set("cover_hash_max_distance", strconv.Itoa(maxDistance))
	endpoint := *p.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/api/issue/"
	endpoint.RawQuery = query.Encode()
	body, err := p.getJSON(ctx, endpoint.String())
	if err != nil {
		return nil, err
	}
	return p.decodeReferences(body)
}

// TestConnectivity performs one authenticated, read-only issue-list request.
// Callers must explicitly invoke it; constructing the provider never connects.
func (p *MetronHashProvider) TestConnectivity(ctx context.Context) error {
	if p == nil {
		return ErrMetronDisabled
	}
	endpoint := *p.baseURL
	endpoint.Path = strings.TrimRight(endpoint.Path, "/") + "/api/issue/"
	query := url.Values{"limit": []string{"1"}}
	endpoint.RawQuery = query.Encode()
	_, err := p.getJSON(ctx, endpoint.String())
	return err
}

func (p *MetronHashProvider) getJSON(ctx context.Context, target string) ([]byte, error) {
	for attempt := 0; attempt <= p.maxRetries; attempt++ {
		if err := p.limiter.acquire(ctx); err != nil {
			return nil, err
		}
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, target, nil)
		if err != nil {
			return nil, err
		}
		if p.apiToken != "" {
			req.Header.Set("Authorization", "Bearer "+p.apiToken)
		} else {
			req.SetBasicAuth(p.username, p.password)
		}
		response, err := p.client.Do(req)
		if err != nil {
			if attempt == p.maxRetries {
				return nil, err
			}
			if err := metronBackoff(ctx, attempt); err != nil {
				return nil, err
			}
			continue
		}
		body, readErr := io.ReadAll(io.LimitReader(response.Body, metronResponseLimit+1))
		response.Body.Close()
		if readErr != nil {
			return nil, readErr
		}
		if len(body) > metronResponseLimit {
			return nil, fmt.Errorf("Metron response exceeds limit")
		}
		switch {
		case response.StatusCode >= 200 && response.StatusCode < 300:
			return body, nil
		case response.StatusCode == http.StatusTooManyRequests:
			if attempt == p.maxRetries {
				return nil, ErrMetronRateLimited
			}
			wait := parseRetryAfter(response.Header.Get("Retry-After"))
			if wait <= 0 {
				wait = metronBackoffDuration(attempt)
			}
			if err := waitContext(ctx, wait); err != nil {
				return nil, err
			}
		case response.StatusCode >= 500:
			if attempt == p.maxRetries {
				return nil, fmt.Errorf("Metron server returned %s", response.Status)
			}
			if err := waitContext(ctx, metronBackoffDuration(attempt)); err != nil {
				return nil, err
			}
		default:
			return nil, fmt.Errorf("Metron request rejected with status %d", response.StatusCode)
		}
	}
	return nil, ErrMetronRateLimited
}

func (p *MetronHashProvider) decodeReferences(body []byte) ([]CoverHashReference, error) {
	var envelope struct {
		Results []metronIssue `json:"results"`
	}
	if err := json.Unmarshal(body, &envelope); err != nil {
		var list []metronIssue
		if listErr := json.Unmarshal(body, &list); listErr != nil {
			return nil, fmt.Errorf("decode Metron response: %w", err)
		}
		envelope.Results = list
	}
	result := make([]CoverHashReference, 0, len(envelope.Results))
	for _, issue := range envelope.Results {
		gcdID := decodeMetronID(issue.GCDID)
		if gcdID == "" || p.resolveGCDIdentity == nil {
			continue
		}
		canonicalID, ok := p.resolveGCDIdentity(gcdID)
		if !ok || canonicalID == "" {
			continue
		}
		hash, err := NormalizeCoverHash(issue.CoverHash)
		if err != nil {
			continue
		}
		result = append(result, CoverHashReference{
			CanonicalIssueID: canonicalID,
			GCDID:            gcdID,
			CoverHash:        hash,
			Algorithm:        MetronCoverHashAlgorithm,
			Source:           "metron",
			Verified:         true,
		})
	}
	if len(envelope.Results) > 0 && len(result) == 0 {
		return nil, ErrMetronInvalidResult
	}
	return result, nil
}

type metronIssue struct {
	GCDID     json.RawMessage `json:"gcd_id"`
	CoverHash string          `json:"cover_hash"`
}

func decodeMetronID(raw json.RawMessage) string {
	var text string
	if json.Unmarshal(raw, &text) == nil {
		return strings.TrimSpace(text)
	}
	var number json.Number
	if json.Unmarshal(raw, &number) == nil {
		return number.String()
	}
	return ""
}

func parseRetryAfter(value string) time.Duration {
	seconds, err := strconv.Atoi(strings.TrimSpace(value))
	if err != nil || seconds < 0 || seconds > 60 {
		return 0
	}
	return time.Duration(seconds) * time.Second
}

func metronBackoffDuration(attempt int) time.Duration {
	return time.Duration(250*(1<<attempt)) * time.Millisecond
}

func metronBackoff(ctx context.Context, attempt int) error {
	return waitContext(ctx, metronBackoffDuration(attempt))
}

func waitContext(ctx context.Context, duration time.Duration) error {
	timer := time.NewTimer(duration)
	defer timer.Stop()
	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}
