package api

import (
	"context"
	"path/filepath"
	"testing"

	"hermes/internal/database"
)

func TestMetronPersistentRuntime(t *testing.T) {
	ctx := context.Background()

	t.Setenv("HERMES_METRON_ENABLED", "0")
	t.Setenv("HERMES_METRON_API_TOKEN", "fixture-not-real")
	t.Setenv("HERMES_METRON_USERNAME", "")
	t.Setenv("HERMES_METRON_PASSWORD", "")
	t.Setenv("HERMES_METRON_BASE_URL", "https://metron.cloud")
	t.Setenv("HERMES_OMNIBUS_ARTWORK", "0")

	filename := filepath.Join(t.TempDir(), "hermes.db")

	db, err := database.Open(filename)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { db.Close() }()

	var manager metronSettingsRuntime

	settings, configured, err := manager.snapshot(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	if settings.Enabled || !configured {
		t.Fatal("Unexpected default configuration")
	}

	if _, err := manager.provider(ctx, db); err == nil {
		t.Fatal("Disabled integration returned provider")
	}

	if err := manager.update(
		ctx, db, true, true, "environment",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := manager.provider(ctx, db); err != nil {
		t.Fatal(err)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	db, err = database.Open(filename)
	if err != nil {
		t.Fatal(err)
	}

	var restarted metronSettingsRuntime

	settings, configured, err = restarted.snapshot(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	if !settings.Enabled ||
		!settings.ArtworkEnabled ||
		!configured ||
		settings.CredentialSource != "environment" {
		t.Fatal("Runtime configuration did not survive restart")
	}

	t.Log("Configuration survived database restart.")

	if err := restarted.update(
		ctx, db, true, false, "invalid-action",
	); err == nil {
		t.Fatal("Invalid credential action accepted")
	}

	settings, _, err = restarted.snapshot(ctx, db)
	if err != nil || !settings.Enabled || !settings.ArtworkEnabled {
		t.Fatal("Invalid update altered runtime settings")
	}

	t.Log("Invalid update rejected without modifying settings.")

	if err := restarted.update(
		ctx, db, false, true, "keep",
	); err != nil {
		t.Fatal(err)
	}

	if _, err := restarted.provider(ctx, db); err == nil {
		t.Fatal("Disabled integration returned provider")
	}

	t.Log("Disabled provider cannot initiate external requests.")

	if err := restarted.update(
		ctx, db, false, false, "remove",
	); err != nil {
		t.Fatal(err)
	}

	settings, configured, err = restarted.snapshot(ctx, db)

	if err != nil ||
		configured ||
		settings.Enabled ||
		settings.CredentialSource != "none" {
		t.Fatal("Credential removal failed")
	}

	if err := restarted.update(
		ctx, db, true, false, "keep",
	); err == nil {
		t.Fatal("Integration enabled without credentials")
	}

	var final metronSettingsRuntime

	settings, configured, err = final.snapshot(ctx, db)

	if err != nil ||
		configured ||
		settings.Enabled ||
		settings.CredentialSource != "none" {
		t.Fatal("Credential removal was not persisted")
	}

	t.Log("Credential removal persisted.")
	t.Log("Activation without credentials rejected.")
	t.Log("METRON PERSISTENT RUNTIME VALIDATION PASSED")
}

func TestMetronStoredCredentialRestoration(t *testing.T) {
	ctx := context.Background()

	directory := t.TempDir()
	keyPath := filepath.Join(directory, "integration.key")

	t.Setenv("HERMES_INTEGRATION_KEY_FILE", keyPath)
	t.Setenv("HERMES_METRON_BASE_URL", "https://metron.cloud")

	db, err := database.Open(
		filepath.Join(directory, "hermes.db"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	key, err := ensureIntegrationKey(keyPath)
	if err != nil {
		t.Fatal(err)
	}

	encrypted, err := sealMetronCredentials(
		key,
		metronCredentials{Token: "fixture-stored-token"},
	)
	if err != nil {
		t.Fatal(err)
	}

	err = database.SaveMetronSettings(
		ctx, db,
		database.MetronSettings{
			Enabled:              true,
			ArtworkEnabled:       true,
			CredentialSource:     "stored",
			EncryptedCredentials: encrypted,
		},
	)
	if err != nil {
		t.Fatal(err)
	}

	var manager metronSettingsRuntime

	settings, configured, err := manager.snapshot(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	if !configured ||
		!settings.Enabled ||
		settings.CredentialSource != "stored" {
		t.Fatal("Stored credential restoration failed")
	}

	if len(settings.EncryptedCredentials) != 0 {
		t.Fatal("Status snapshot exposed credential payload")
	}

	if _, err := manager.provider(ctx, db); err != nil {
		t.Fatal(err)
	}

	t.Log("Encrypted credentials restored successfully.")
	t.Log("Status snapshot contains no encrypted payload.")
	t.Log("STORED CREDENTIAL RESTORATION PASSED")
}

func TestMetronCredentialLifecycle(t *testing.T) {
	ctx := context.Background()
	directory := t.TempDir()
	keyPath := filepath.Join(directory, "integration.key")

	t.Setenv("HERMES_INTEGRATION_KEY_FILE", keyPath)
	t.Setenv("HERMES_METRON_ENABLED", "0")
	t.Setenv("HERMES_METRON_API_TOKEN", "")
	t.Setenv("HERMES_METRON_USERNAME", "")
	t.Setenv("HERMES_METRON_PASSWORD", "")
	t.Setenv("HERMES_METRON_BASE_URL", "https://metron.cloud")
	t.Setenv("HERMES_OMNIBUS_ARTWORK", "0")

	db, err := database.Open(
		filepath.Join(directory, "hermes.db"),
	)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	var manager metronSettingsRuntime

	credentials := metronCredentials{
		Token: "fixture-first-token",
	}

	if err := manager.updateWithCredentials(
		ctx, db, true, true, "replace", &credentials,
	); err != nil {
		t.Fatal(err)
	}

	first, err := database.LoadMetronSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	if first.CredentialSource != "stored" ||
		len(first.EncryptedCredentials) == 0 {
		t.Fatal("Credentials were not persisted")
	}

	t.Log("Credential entry and activation passed.")

	replacement := metronCredentials{
		Username: "fixture-user",
		Password: "fixture-password",
	}

	if err := manager.updateWithCredentials(
		ctx, db, true, true, "replace", &replacement,
	); err != nil {
		t.Fatal(err)
	}

	second, err := database.LoadMetronSettings(ctx, db)
	if err != nil {
		t.Fatal(err)
	}

	key, err := readIntegrationKey(keyPath)
	if err != nil {
		t.Fatal(err)
	}

	restored, err := openMetronCredentials(
		key, second.EncryptedCredentials,
	)

	if err != nil || restored != replacement {
		t.Fatal("Credential replacement failed")
	}

	t.Log("Authentication method replacement passed.")

	invalid := metronCredentials{}

	if err := manager.updateWithCredentials(
		ctx, db, true, true, "replace", &invalid,
	); err == nil {
		t.Fatal("Invalid credentials accepted")
	}

	var restarted metronSettingsRuntime

	settings, configured, err :=
		restarted.snapshot(ctx, db)

	if err != nil || !configured || !settings.Enabled {
		t.Fatal("Stored configuration restoration failed")
	}

	t.Log("Runtime restoration passed.")

	// Simulate an unavailable encryption key.
	t.Setenv(
		"HERMES_INTEGRATION_KEY_FILE",
		filepath.Join(directory, "missing.key"),
	)

	var recovery metronSettingsRuntime

	settings, configured, err =
		recovery.snapshot(ctx, db)

	if err != nil || configured || settings.Enabled {
		t.Fatal("Missing encryption key did not fail closed")
	}

	if _, err := recovery.provider(ctx, db); err == nil {
		t.Fatal("Unavailable credentials returned a provider")
	}

	t.Log("Missing encryption key handled safely.")

	if err := recovery.update(
		ctx, db, false, false, "remove",
	); err != nil {
		t.Fatal(err)
	}

	final, err := database.LoadMetronSettings(ctx, db)

	if err != nil ||
		final.CredentialSource != "none" ||
		final.Enabled ||
		len(final.EncryptedCredentials) != 0 {
		t.Fatal("Credential recovery removal failed")
	}

	t.Log("Credential removal after key loss passed.")
	t.Log("METRON CREDENTIAL LIFECYCLE PASSED")
}
