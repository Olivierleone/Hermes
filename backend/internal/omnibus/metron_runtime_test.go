package omnibus

import (
	"context"
	"testing"
)

func TestMetronRuntimeConfiguration(t *testing.T) {
	var runtime MetronRuntime

	if _, err := runtime.Provider(); err != ErrMetronDisabled {
		t.Fatal("Runtime must start disabled")
	}

	config := MetronConfig{
		Enabled:           true,
		BaseURL:           "https://metron.cloud",
		APIToken:          "fixture-token-one",
		RequestsPerMinute: 20,
		DailyLimit:        5000,
	}

	if err := runtime.Configure(config); err != nil {
		t.Fatal(err)
	}

	first, err := runtime.Provider()
	if err != nil {
		t.Fatal(err)
	}

	if err := first.limiter.acquire(context.Background()); err != nil {
		t.Fatal(err)
	}

	config.APIToken = "fixture-token-two"

	if err := runtime.Configure(config); err != nil {
		t.Fatal(err)
	}

	second, err := runtime.Provider()
	if err != nil {
		t.Fatal(err)
	}

	if first == second {
		t.Fatal("Provider was not replaced")
	}

	if second.apiToken != config.APIToken {
		t.Fatal("Credential replacement failed")
	}

	if first.limiter != second.limiter {
		t.Fatal("Rate limiter was reset")
	}

	config.Enabled = false

	if err := runtime.Configure(config); err != nil {
		t.Fatal(err)
	}

	if _, err := runtime.Provider(); err != ErrMetronDisabled {
		t.Fatal("Runtime disable failed")
	}

	config.Enabled = true

	if err := runtime.Configure(config); err != nil {
		t.Fatal(err)
	}

	third, err := runtime.Provider()
	if err != nil {
		t.Fatal(err)
	}

	if third.limiter != first.limiter {
		t.Fatal("Enable cycle reset request budget")
	}

	third.limiter.mu.Lock()
	count := third.limiter.minuteCount
	third.limiter.mu.Unlock()

	if count != 1 {
		t.Fatal("Existing request count was not preserved")
	}

	invalid := config
	invalid.APIToken = ""

	if err := runtime.Configure(invalid); err == nil {
		t.Fatal("Invalid configuration accepted")
	}

	current, err := runtime.Provider()
	if err != nil || current != third {
		t.Fatal("Invalid update damaged existing configuration")
	}

	t.Log("Runtime enable and disable verified.")
	t.Log("Credential replacement verified.")
	t.Log("Rate-limit counters preserved.")
	t.Log("Invalid configuration safely rejected.")
	t.Log("METRON RUNTIME VALIDATION PASSED")
}
