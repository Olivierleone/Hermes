package database

import (
	"context"
	"database/sql"
	"fmt"
)

type MetronSettings struct {
	Enabled              bool
	ArtworkEnabled       bool
	CredentialSource     string
	EncryptedCredentials []byte
}

func migrateMetronSettings(db *sql.DB) error {
	_, err := db.Exec(`
        CREATE TABLE IF NOT EXISTS metron_integration_settings (
            id INTEGER PRIMARY KEY CHECK(id = 1),
            enabled INTEGER NOT NULL CHECK(enabled IN (0,1)),
            artwork_enabled INTEGER NOT NULL
                CHECK(artwork_enabled IN (0,1)),
            credential_source TEXT NOT NULL
                CHECK(credential_source IN (
                    'environment','stored','none'
                )),
            encrypted_credentials BLOB,
            updated_at INTEGER NOT NULL DEFAULT (unixepoch()),
            CHECK(
                (
                    credential_source = 'stored'
                    AND encrypted_credentials IS NOT NULL
                    AND length(encrypted_credentials)
                        BETWEEN 28 AND 16384
                )
                OR (
                    credential_source != 'stored'
                    AND encrypted_credentials IS NULL
                )
            )
        )
    `)

	return err
}

func LoadMetronSettings(
	ctx context.Context,
	db *sql.DB,
) (MetronSettings, error) {
	var settings MetronSettings

	err := db.QueryRowContext(ctx, `
        SELECT enabled,
            artwork_enabled,
            credential_source,
            encrypted_credentials
        FROM metron_integration_settings
        WHERE id = 1
    `).Scan(
		&settings.Enabled,
		&settings.ArtworkEnabled,
		&settings.CredentialSource,
		&settings.EncryptedCredentials,
	)

	return settings, err
}

func SaveMetronSettings(
	ctx context.Context,
	db *sql.DB,
	settings MetronSettings,
) error {
	switch settings.CredentialSource {
	case "stored":
		if len(settings.EncryptedCredentials) < 28 ||
			len(settings.EncryptedCredentials) > 16384 {
			return fmt.Errorf("invalid encrypted credentials")
		}

	case "environment", "none":
		if len(settings.EncryptedCredentials) != 0 {
			return fmt.Errorf("unexpected credential payload")
		}

	default:
		return fmt.Errorf("invalid credential source")
	}

	var payload any

	if settings.CredentialSource == "stored" {
		payload = settings.EncryptedCredentials
	}

	_, err := db.ExecContext(ctx, `
        INSERT INTO metron_integration_settings (
            id,
            enabled,
            artwork_enabled,
            credential_source,
            encrypted_credentials
        )
        VALUES (1, ?, ?, ?, ?)
        ON CONFLICT(id) DO UPDATE SET
            enabled = excluded.enabled,
            artwork_enabled = excluded.artwork_enabled,
            credential_source = excluded.credential_source,
            encrypted_credentials = excluded.encrypted_credentials,
            updated_at = unixepoch()
    `,
		settings.Enabled,
		settings.ArtworkEnabled,
		settings.CredentialSource,
		payload,
	)

	return err
}
