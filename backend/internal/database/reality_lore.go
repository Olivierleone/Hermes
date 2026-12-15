package database

import (
	"context"
	"database/sql"
	"encoding/json"
)

type RealityLore struct {
	Franchise      string   `json:"franchise"`
	Designation    string   `json:"designation"`
	AlternateName  string   `json:"alternateName"`
	Description    string   `json:"description"`
	Characters     []string `json:"characters"`
	KeyPublication string   `json:"keyPublication"`
	SourceURL      string   `json:"sourceUrl"`
	SourceTitle    string   `json:"sourceTitle"`
	ReviewedAt     string   `json:"reviewedAt"`
}

func migrateRealityLore(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
CREATE TABLE IF NOT EXISTS reality_lore (
    franchise TEXT NOT NULL,
    designation TEXT NOT NULL COLLATE NOCASE,
    alternate_name TEXT NOT NULL DEFAULT '',
    description TEXT NOT NULL,
    characters_json TEXT NOT NULL DEFAULT '[]',
    key_publication TEXT NOT NULL DEFAULT '',
    source_url TEXT NOT NULL,
    source_title TEXT NOT NULL,
    reviewed_at TEXT NOT NULL,
    PRIMARY KEY (franchise, designation)
);

CREATE TABLE IF NOT EXISTS reality_artwork (
    franchise TEXT NOT NULL,
    designation TEXT NOT NULL COLLATE NOCASE,
    artwork_key TEXT NOT NULL,
    PRIMARY KEY (franchise, designation)
);
`)
	if err != nil {
		return err
	}

	seeds := []RealityLore{
		{
			Franchise:      "marvel",
			Designation:    "Earth-928",
			AlternateName:  "Marvel 2099",
			Description:    "A technological future where advanced corporations and computer systems dominate everyday life. Miguel O'Hara becomes the Spider-Man of this era.",
			Characters:     []string{"Miguel O'Hara", "Lyla"},
			KeyPublication: "Spider-Man 2099 (1992)",
			SourceURL:      "https://share.marvel.com/comics/discover/750/christopher-hastings-marvel-picks",
			SourceTitle:    "Marvel - Christopher Hastings' Marvel Picks",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-6160",
			AlternateName:  "New Ultimate Universe",
			Description:    "A reality whose history was manipulated by the Maker. His interventions disrupted the origins of numerous heroes and established a powerful ruling council.",
			Characters:     []string{"The Maker"},
			KeyPublication: "Ultimate Invasion (2023)",
			SourceURL:      "https://www.marvel.com/articles/comics/ultimate-universe-one-year-in-deniz-camp-sdcc-2024",
			SourceTitle:    "Marvel - Ultimate Universe: One Year In",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-2149",
			AlternateName:  "Marvel Zombies",
			Description:    "An alternate Earth devastated by an infectious plague that transforms superpowered inhabitants into flesh-eating undead. Its infected Deadpool becomes known as Headpool.",
			Characters:     []string{"Headpool"},
			KeyPublication: "Marvel Zombies (2005)",
			SourceURL:      "https://www.marvel.com/characters/betty-swanson",
			SourceTitle:    "Marvel - Betty Swanson character history",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-9997",
			AlternateName:  "Earth X",
			Description:    "An alternate future that examines the consequences of widespread superhuman abilities and reinterprets the history and destiny of Marvel's heroes.",
			Characters:     []string{"Captain America"},
			KeyPublication: "Earth X (1999)",
			SourceURL:      "https://share.marvel.com/comics/discover/2376/captain-americas-of-the-multiverse",
			SourceTitle:    "Marvel - Captain Americas of the Multiverse",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-58163",
			AlternateName:  "House of M",
			Description:    "A reality reshaped around Magneto's vision of mutant supremacy, arising from the Scarlet Witch's reality-altering powers.",
			Characters:     []string{"Magneto", "Scarlet Witch"},
			KeyPublication: "House of M (2005)",
			SourceURL:      "https://share.marvel.com/comics/discover/2519/the-x-mens-major-alternate-timelines",
			SourceTitle:    "Marvel - The X-Men's Major Alternate Timelines",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-807128",
			AlternateName:  "Old Man Logan",
			Description:    "A devastated future where supervillains have defeated many of Earth's heroes. An aging Wolverine attempts to survive in the resulting wasteland. Later Old Man Logan stories also involve a distinct alternate reality.",
			Characters:     []string{"Wolverine"},
			KeyPublication: "Wolverine (2003) #66-72",
			SourceURL:      "https://share.marvel.com/comics/discover/589/old-man-logan",
			SourceTitle:    "Marvel - Old Man Logan reading list",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-8311",
			AlternateName:  "Larval Earth",
			Description:    "A humorous alternate continuity populated by animal counterparts of Marvel's superheroes, traditionally associated with Peter Porker, the spectacular Spider-Ham.",
			Characters:     []string{"Peter Porker"},
			KeyPublication: "Marvel Tails (1983)",
			SourceURL:      "https://www.marvel.com/articles/comics/celebrate-marvel-unlimited-s-webby-nomination-with-these-web-slingers",
			SourceTitle:    "Marvel - Web-Slingers of the Multiverse",
			ReviewedAt:     "2026-12-09",
		},

		{
			Franchise:     "marvel",
			Designation:   "Earth-616",
			AlternateName: "Prime Marvel Universe",
			Description:   "The principal continuity of Marvel Comics, where its mainstream superhero stories take place and where travelers from other realities sometimes arrive.",
			Characters:    []string{"Nate Grey"},
			SourceURL:     "https://www.marvel.com/characters/harvester",
			SourceTitle:   "Marvel - Harvester character history",
			ReviewedAt:    "2026-12-09",
		},
		{
			Franchise:     "marvel",
			Designation:   "Earth-1610",
			AlternateName: "Original Ultimate Universe",
			Description:   "An alternate Marvel continuity where Miles Morales became Spider-Man after the death of his world's Peter Parker. It is distinct from the later Ultimate Universe.",
			Characters:    []string{"Miles Morales", "Peter Parker"},
			SourceURL:     "https://www.marvel.com/characters/spider-man-miles-morales/",
			SourceTitle:   "Marvel - Miles Morales",
			ReviewedAt:    "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-65",
			AlternateName:  "Spider-Gwen's Universe",
			Description:    "Gwen Stacy's home reality. As Ghost-Spider, she travels between her own world and the mainstream Marvel Universe.",
			Characters:     []string{"Gwen Stacy"},
			KeyPublication: "Ghost-Spider (2019)",
			SourceURL:      "https://www.marvel.com/comics/issue/76995/ghost-spider-2019-1",
			SourceTitle:    "Marvel - Ghost-Spider #1",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-295",
			AlternateName:  "Age of Apocalypse",
			Description:    "An alternate timeline where Apocalypse achieved victory. Nate Grey, also known as X-Man, originated in this reality before traveling to Earth-616.",
			Characters:     []string{"Apocalypse", "Nate Grey"},
			KeyPublication: "Age of Apocalypse",
			SourceURL:      "https://share.marvel.com/comics/discover/2519/the-x-mens-major-alternate-timelines",
			SourceTitle:    "Marvel - The X-Men's Major Alternate Timelines",
			ReviewedAt:     "2026-12-09",
		},
		{
			Franchise:      "marvel",
			Designation:    "Earth-311",
			AlternateName:  "Marvel 1602",
			Description:    "An alternate history that reimagines Marvel superheroes in Elizabethan England, where people with extraordinary powers face persecution. Subsequent stories expand the setting into the New World.",
			Characters:     []string{},
			KeyPublication: "Marvel 1602 (2003)",
			SourceURL:      "https://share.marvel.com/comics/discover/297/marvel-1602",
			SourceTitle:    "Marvel - Marvel 1602 reading list",
			ReviewedAt:     "2026-12-09",
		},
	}

	for _, item := range seeds {
		characters, err := json.Marshal(item.Characters)
		if err != nil {
			return err
		}

		_, err = tx.Exec(`
INSERT INTO reality_lore (
    franchise, designation, alternate_name,
    description, characters_json, key_publication,
    source_url, source_title, reviewed_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(franchise, designation) DO NOTHING
`,
			item.Franchise, item.Designation,
			item.AlternateName, item.Description,
			string(characters), item.KeyPublication,
			item.SourceURL, item.SourceTitle,
			item.ReviewedAt,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

// ListRealityLore returns the curated lore for one franchise.
// The GCD snapshot is never modified.
func ListRealityLore(
	ctx context.Context,
	db *sql.DB,
	franchise string,
) (map[string]RealityLore, error) {
	result := make(map[string]RealityLore)

	rows, err := db.QueryContext(ctx, `
SELECT franchise, designation, alternate_name,
       description, characters_json, key_publication,
       source_url, source_title, reviewed_at
FROM reality_lore
WHERE franchise = ?
ORDER BY designation
`, franchise)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	for rows.Next() {
		var item RealityLore
		var characters string

		if err := rows.Scan(
			&item.Franchise,
			&item.Designation,
			&item.AlternateName,
			&item.Description,
			&characters,
			&item.KeyPublication,
			&item.SourceURL,
			&item.SourceTitle,
			&item.ReviewedAt,
		); err != nil {
			return nil, err
		}

		if err := json.Unmarshal(
			[]byte(characters), &item.Characters,
		); err != nil {
			return nil, err
		}

		result[item.Designation] = item
	}

	return result, rows.Err()
}
