package omnibus

import (
	"context"
	"fmt"
	"sort"
	"time"
)

// PlanCollectionArtworkTasks maps independently supported
// artwork identities onto an ordered collection catalog.
func PlanCollectionArtworkTasks(
	catalog []IssueReference,
	refs []MetronSeriesReference,
	fusion []ArtworkFusionResult,
) []CollectionArtworkTask {
	if len(catalog) < 3 ||
		len(catalog) > 2000 ||
		len(refs) > MaxMetronSeriesReferences ||
		len(fusion) > MaxCandidates {
		return nil
	}

	byCatalogID := make(map[string]int)
	byMetronID := make(map[int]string)

	// Require unique series, issue number and publication run.
	// Incomplete or ambiguous catalog mappings are not eligible.
	for _, item := range catalog {
		if item.ID == "" ||
			item.StartYear == nil ||
			item.RunVolume == nil {
			return nil
		}

		count := 0
		id := 0

		for _, ref := range refs {
			if normalizeRecognitionText(item.Series) !=
				normalizeRecognitionText(ref.Series) ||
				normalizeIssueNumber(item.Number) !=
					normalizeIssueNumber(ref.Number) ||
				*item.StartYear != ref.StartYear ||
				*item.RunVolume != ref.RunVolume {
				continue
			}

			count++
			id = ref.MetronID
		}

		if count != 1 || id < 1 ||
			byMetronID[id] != "" ||
			byCatalogID[item.ID] != 0 {
			return nil
		}

		byCatalogID[item.ID] = id
		byMetronID[id] = item.ID
	}

	var anchors []CollectionAnchor
	seenIDs := make(map[string]bool)
	seenPages := make(map[int]bool)

	for _, row := range fusion {
		var id string

		switch row.Status {
		case "agreement", "artwork_only":
			if row.Distance == nil ||
				row.Gap == nil ||
				*row.Distance > ArtworkMaxDistance ||
				*row.Gap < ArtworkMinGap {
				continue
			}

			id = byMetronID[row.MetronID]

		case "ocr_only":
			if len(row.OCRIssueIDs) == 1 {
				candidate := row.OCRIssueIDs[0]

				if byCatalogID[candidate] != 0 {
					id = candidate
				}
			}

		default:
			continue
		}

		if id == "" {
			continue
		}

		if seenIDs[id] || seenPages[row.Page] {
			return nil
		}

		seenIDs[id] = true
		seenPages[row.Page] = true

		anchors = append(anchors, CollectionAnchor{
			IssueID: id,
			Page:    row.Page,
			// Planner eligibility marker, not a calibrated
			// probability of canonical identity.
			Confidence: .90,
		})
	}

	gaps := PlanCollectionGaps(anchors, catalog)

	tasks := make([]CollectionArtworkTask, 0, len(gaps))

	for _, gap := range gaps {
		id := byCatalogID[gap.Reference.ID]

		if id == 0 {
			continue
		}

		tasks = append(tasks, CollectionArtworkTask{
			MetronID: id,
			Gap: NumberedGap{
				Issue:         gap.Reference.Position,
				FirstPage:     gap.FirstPage,
				LastPage:      gap.LastPage,
				PredictedPage: gap.PredictedPage,
			},
		})
	}

	sort.Slice(tasks, func(i, j int) bool {
		return tasks[i].Gap.Issue < tasks[j].Gap.Issue
	})

	return tasks
}

// ScanCollectionArtwork processes a bounded background slice.
// It preserves completed observations across invocations.
func ScanCollectionArtwork(
	ctx context.Context,
	state *CollectionArtworkState,
	fingerprint string,
	tasks []CollectionArtworkTask,
	refs []MetronSeriesReference,
	loader ArtworkPageLoader,
	readerBusy func() bool,
	budget time.Duration,
) error {
	if err := state.Validate(fingerprint, tasks); err != nil {
		return err
	}

	if state.Complete() {
		return nil
	}

	matcher, err := NewArtworkMatcher(refs)
	if err != nil {
		return err
	}

	started := time.Now()

	for !state.Complete() {
		if err := ctx.Err(); err != nil {
			return err
		}

		if time.Since(started) >= budget ||
			(readerBusy != nil && readerBusy()) {
			return ErrDeferred
		}

		task := &state.Tasks[state.Next]
		before := task.Next

		err := AdvanceCollectionArtwork(
			ctx, task, matcher, loader, readerBusy,
		)

		if err != nil {
			return err
		}

		if task.Next == before {
			return ErrDeferred
		}

		if task.Complete {
			state.Next++
		}
	}

	return state.Validate(fingerprint, tasks)
}

// CollectionArtworkReviewResults exposes review evidence only.
// Competing recovered pages and reversed locations are withheld.
func CollectionArtworkReviewResults(
	state *CollectionArtworkState,
) []CollectionArtworkResult {
	if state == nil || !state.Complete() {
		return nil
	}

	var results []CollectionArtworkResult
	counts := make(map[int]int)

	for _, task := range state.Tasks {
		if task.Result == nil {
			return nil
		}

		result := *task.Result

		if result.Status == "review_required" &&
			result.Page > 0 {
			counts[result.Page]++
		}

		results = append(results, result)
	}

	conflicts := make(map[int]bool)

	for i := range results {
		if results[i].Page == 0 {
			continue
		}

		if counts[results[i].Page] > 1 {
			conflicts[i] = true
		}

		for j := i + 1; j < len(results); j++ {
			if results[j].Page > 0 &&
				results[j].Page <= results[i].Page {
				conflicts[i] = true
				conflicts[j] = true
			}
		}
	}

	for i := range results {
		if conflicts[i] {
			results[i].Page = 0
			results[i].Status = "conflict"
		}
	}

	return results
}

func ValidateCollectionArtworkPageCount(
	tasks []CollectionArtworkTask,
	pages int,
) error {
	if pages < 1 || pages > MaxPages {
		return ErrLimit
	}

	for _, task := range tasks {
		if task.Gap.FirstPage < 1 ||
			task.Gap.LastPage > pages {
			return fmt.Errorf("recovery outside archive")
		}
	}

	return nil
}
