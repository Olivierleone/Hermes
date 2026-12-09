package offline

import (
	"context"
	"fmt"
	"strings"
	"sync"
)

// editionTitleIndex caches normalized collected-edition
// titles for the lifetime of a read-only catalog provider.
type editionTitleIndex struct {
	mu     sync.Mutex
	titles map[string][]string
}

// collectedEditionTitles builds the title index lazily.
// Failed or canceled builds can be retried.
func (p *Provider) collectedEditionTitles(
	ctx context.Context,
	series string,
) ([]string, error) {
	index := &p.editionIndex

	index.mu.Lock()
	defer index.mu.Unlock()

	if index.titles == nil {
		rows, err := p.db.QueryContext(ctx, `
SELECT DISTINCT name
FROM series
WHERE lower(trim(publishing_format)) = 'collected edition'
ORDER BY name
`)
		if err != nil {
			return nil, err
		}
		defer rows.Close()

		titles := make(map[string][]string)

		for rows.Next() {
			var name string
			if err := rows.Scan(&name); err != nil {
				return nil, err
			}

			key := normalizeEditionTitle(name)

			if key != "" {
				titles[key] = append(titles[key], name)
			}
		}

		if err := rows.Err(); err != nil {
			return nil, err
		}

		index.titles = titles
	}

	return index.titles[normalizeEditionTitle(series)], nil
}

// FindCollectedEditions retrieves exact and normalized title
// candidates without weakening edition identity validation.
func (p *Provider) FindCollectedEditions(
	ctx context.Context,
	series string,
	limit int,
) ([]Edition, error) {
	if strings.TrimSpace(series) == "" ||
		len(series) > 1000 ||
		limit < 1 || limit > 200 {
		return nil, fmt.Errorf("invalid collected edition lookup")
	}

	names, err := p.collectedEditionTitles(ctx, series)
	if err != nil {
		return nil, err
	}

	result := make([]Edition, 0)
	seen := make(map[int64]bool)

	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		candidates, err := p.FindEditions(ctx, name, 200)
		if err != nil {
			return nil, err
		}

		// Never silently resolve a truncated candidate set.
		if len(candidates) >= 200 {
			return candidates[:limit], nil
		}

		for _, candidate := range candidates {
			if !strings.EqualFold(
				strings.TrimSpace(candidate.Format),
				"collected edition",
			) || seen[candidate.ID] {
				continue
			}

			seen[candidate.ID] = true
			result = append(result, candidate)

			if len(result) >= limit {
				return result, nil
			}
		}
	}

	return result, nil
}
