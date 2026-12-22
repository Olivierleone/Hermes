package api

import "context"

type portraitCandidate struct {
	key    string
	digest string
}

// selectCharacterPortrait examines a bounded list of
// cached references without making external requests.
func selectCharacterPortrait(
	ctx context.Context,
	directory string,
	candidates []portraitCandidate,
) []byte {
	for i, candidate := range candidates {
		if i >= 8 || ctx.Err() != nil {
			return nil
		}

		data, err := readCharacterPortrait(
			directory,
			candidate.key,
			candidate.digest,
		)

		if ctx.Err() != nil {
			return nil
		}

		if err == nil && len(data) > 0 {
			return data
		}
	}

	return nil
}
