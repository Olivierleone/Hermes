package database

import (
	"context"
	"database/sql"
	"fmt"
	"hash/fnv"
	"strings"
)

var realityArtworkKeys = []string{
	"amber-crystal.webp",
	"arcane-world.webp",
	"coral-ocean.webp",
	"crystal-portal.webp",
	"crystal-vortex.webp",
	"emerald-ring.webp",
	"frozen-crystal.webp",
	"golden-giant.webp",
	"ice-world.webp",
	"lava-world.webp",
	"magenta-rift.webp",
	"mechanical-world.webp",
	"neon-mechanical.webp",
	"obsidian-molten.webp",
	"ocean-world.webp",
	"shattered-volcanic.webp",
	"silver-tempest.webp",
	"verdant-ring.webp",
	"violet-world.webp",
}

func realityArtworkIdentity(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

// EnsureRealityArtwork preserves existing assignments and
// assigns artwork only to previously unseen realities.
func EnsureRealityArtwork(
	ctx context.Context,
	db *sql.DB,
	franchise string,
	designations []string,
) (map[string]string, error) {
	franchise = realityArtworkIdentity(franchise)

	if franchise == "" {
		return nil, fmt.Errorf("empty artwork franchise")
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	result := make(map[string]string)
	usage := make(map[string]int)

	rows, err := tx.QueryContext(ctx, `
        SELECT designation, artwork_key
        FROM reality_artwork
        WHERE franchise = ?
    `, franchise)
	if err != nil {
		return nil, err
	}

	for rows.Next() {
		var designation, artwork string

		if err := rows.Scan(&designation, &artwork); err != nil {
			rows.Close()
			return nil, err
		}

		result[realityArtworkIdentity(designation)] = artwork
		usage[artwork]++
	}

	if err := rows.Err(); err != nil {
		rows.Close()
		return nil, err
	}

	if err := rows.Close(); err != nil {
		return nil, err
	}

	var statement *sql.Stmt

	for _, designation := range designations {
		key := realityArtworkIdentity(designation)

		if key == "" {
			continue
		}

		if _, exists := result[key]; exists {
			continue
		}

		artwork := ""

		if franchise == "marvel" && key == "earth-616" {
			artwork = "earth-prime.webp"
		} else {
			hasher := fnv.New32a()
			_, _ = hasher.Write([]byte(franchise + ":" + key))

			start := int(hasher.Sum32() %
				uint32(len(realityArtworkKeys)))

			minimum := int(^uint(0) >> 1)

			for i := 0; i < len(realityArtworkKeys); i++ {
				candidate := realityArtworkKeys[(start+i)%len(realityArtworkKeys)]

				if usage[candidate] < minimum {
					artwork = candidate
					minimum = usage[candidate]
				}
			}
		}

		if statement == nil {
			statement, err = tx.PrepareContext(ctx, `
                INSERT INTO reality_artwork (
                    franchise, designation, artwork_key
                )
                VALUES (?, ?, ?)
                ON CONFLICT(franchise, designation)
                DO NOTHING
            `)
			if err != nil {
				return nil, err
			}
			defer statement.Close()
		}

		inserted, err := statement.ExecContext(
			ctx, franchise, key, artwork,
		)
		if err != nil {
			return nil, err
		}

		count, err := inserted.RowsAffected()
		if err != nil {
			return nil, err
		}

		if count == 0 {
			err = tx.QueryRowContext(ctx, `
                SELECT artwork_key
                FROM reality_artwork
                WHERE franchise = ? AND designation = ?
            `, franchise, key).Scan(&artwork)

			if err != nil {
				return nil, err
			}
		}

		result[key] = artwork
		usage[artwork]++
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return result, nil
}
