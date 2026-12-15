package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	"hermes/internal/database"
	"hermes/internal/omnibus"
)

type metronSettingsRuntime struct {
	mu          sync.Mutex
	initialized bool
	settings    database.MetronSettings
	configured  bool
	runtime     omnibus.MetronRuntime
}

func metronKeyPath() (string, error) {
	path := os.Getenv("HERMES_INTEGRATION_KEY_FILE")

	if path == "" || !filepath.IsAbs(path) {
		return "", fmt.Errorf(
			"integration encryption key path not configured",
		)
	}

	return path, nil
}

func defaultMetronSettings() database.MetronSettings {
	config := omnibus.LoadMetronConfig()

	return database.MetronSettings{
		Enabled: config.Enabled,
		ArtworkEnabled: os.Getenv(
			"HERMES_OMNIBUS_ARTWORK",
		) == "1",
		CredentialSource: "environment",
	}
}

func effectiveMetronConfig(
	settings database.MetronSettings,
) (omnibus.MetronConfig, error) {
	config := omnibus.LoadMetronConfig()
	config.Enabled = settings.Enabled

	switch settings.CredentialSource {
	case "environment":
		// Preserve administrator-managed environment credentials.

	case "none":
		config.APIToken = ""
		config.Username = ""
		config.Password = ""

	case "stored":
		path, err := metronKeyPath()
		if err != nil {
			return config, err
		}

		key, err := readIntegrationKey(path)
		if err != nil {
			return config, err
		}

		credentials, err := openMetronCredentials(
			key, settings.EncryptedCredentials,
		)
		if err != nil {
			return config, err
		}

		config.APIToken = credentials.Token
		config.Username = credentials.Username
		config.Password = credentials.Password

	default:
		return config, fmt.Errorf("invalid credential source")
	}

	return config, nil
}

func metronConfigured(config omnibus.MetronConfig) bool {
	return config.APIToken != "" ||
		(config.Username != "" && config.Password != "")
}

// Caller must hold m.mu.
func (m *metronSettingsRuntime) initialize(
	ctx context.Context,
	db *sql.DB,
) error {
	if m.initialized {
		return nil
	}

	settings, err := database.LoadMetronSettings(ctx, db)

	if errors.Is(err, sql.ErrNoRows) {
		settings = defaultMetronSettings()
	} else if err != nil {
		return err
	}

	config, err := effectiveMetronConfig(settings)

	if err != nil {
		settings.Enabled = false
		config = omnibus.MetronConfig{}
	}

	if err := m.runtime.Configure(config); err != nil {
		settings.Enabled = false
		config = omnibus.MetronConfig{}
		_ = m.runtime.Configure(config)
	}

	m.settings = settings
	m.configured = metronConfigured(config)
	m.initialized = true

	return nil
}

func (m *metronSettingsRuntime) snapshot(
	ctx context.Context,
	db *sql.DB,
) (database.MetronSettings, bool, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.initialize(ctx, db); err != nil {
		return database.MetronSettings{}, false, err
	}

	settings := m.settings

	// Never expose encrypted credentials through a status snapshot.
	settings.EncryptedCredentials = nil

	return settings, m.configured, nil
}

func (m *metronSettingsRuntime) provider(
	ctx context.Context,
	db *sql.DB,
) (*omnibus.MetronHashProvider, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.initialize(ctx, db); err != nil {
		return nil, err
	}

	return m.runtime.Provider()
}

func (m *metronSettingsRuntime) update(
	ctx context.Context,
	db *sql.DB,
	enabled bool,
	artworkEnabled bool,
	credentialAction string,
) error {
	return m.updateWithCredentials(
		ctx, db, enabled, artworkEnabled,
		credentialAction, nil,
	)
}

func (m *metronSettingsRuntime) updateWithCredentials(
	ctx context.Context,
	db *sql.DB,
	enabled bool,
	artworkEnabled bool,
	credentialAction string,
	credentials *metronCredentials,
) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if err := m.initialize(ctx, db); err != nil {
		return err
	}

	next := m.settings

	next.Enabled = enabled
	next.ArtworkEnabled = artworkEnabled

	switch credentialAction {
	case "keep":
		// Preserve the current credential source.

	case "environment":
		next.CredentialSource = "environment"
		next.EncryptedCredentials = nil

	case "replace":
		if credentials == nil {
			return fmt.Errorf("credentials required")
		}

		validated, err := validateMetronCredentials(*credentials)
		if err != nil {
			return err
		}

		path, err := metronKeyPath()
		if err != nil {
			return err
		}

		key, err := ensureIntegrationKey(path)
		if err != nil {
			return err
		}

		encrypted, err := sealMetronCredentials(key, validated)
		if err != nil {
			return err
		}

		next.CredentialSource = "stored"
		next.EncryptedCredentials = encrypted

	case "remove":
		next.CredentialSource = "none"
		next.EncryptedCredentials = nil
		next.Enabled = false

	default:
		return fmt.Errorf("invalid credential action")
	}

	config, err := effectiveMetronConfig(next)

	if err != nil {
		return err
	}

	// Validate before committing persistent configuration.
	if config.Enabled {
		if _, err := omnibus.NewMetronHashProvider(config); err != nil {
			return err
		}
	}

	if err := database.SaveMetronSettings(
		ctx, db, next,
	); err != nil {
		return err
	}

	if err := m.runtime.Configure(config); err != nil {
		return err
	}

	m.settings = next
	m.configured = metronConfigured(config)

	return nil
}
