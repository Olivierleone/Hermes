package api

import (
	"encoding/json"
	"io"
	"net/http"
)

type metronSettingsUpdate struct {
	Enabled          *bool              `json:"enabled"`
	ArtworkEnabled   *bool              `json:"artworkEnabled"`
	CredentialAction string             `json:"credentialAction"`
	Credentials      *metronCredentials `json:"credentials,omitempty"`
}

func (a *API) updateMetronIntegration(
	w http.ResponseWriter,
	r *http.Request,
) {
	if identity(r).Role != "admin" {
		writeError(w, 403, "Administrator required")
		return
	}

	r.Body = http.MaxBytesReader(w, r.Body, 16384)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	var input metronSettingsUpdate

	if err := decoder.Decode(&input); err != nil ||
		input.Enabled == nil ||
		input.ArtworkEnabled == nil {
		writeError(w, 400, "Invalid integration configuration")
		return
	}

	if decoder.Decode(new(any)) != io.EOF {
		writeError(w, 400, "Invalid integration configuration")
		return
	}

	switch input.CredentialAction {
	case "keep", "environment", "remove", "replace":
	default:
		writeError(w, 400, "Invalid credential action")
		return
	}

	if input.CredentialAction == "replace" {
		if !metronCredentialTransportAllowed(r) {
			writeError(w, 403,
				"Credential submission requires HTTPS or trusted local access")
			return
		}

		if input.Credentials == nil {
			writeError(w, 400, "Credentials required")
			return
		}

		if _, err := validateMetronCredentials(
			*input.Credentials,
		); err != nil {
			writeError(w, 400, "Invalid credentials")
			return
		}
	} else if input.Credentials != nil {
		writeError(w, 400, "Unexpected credential payload")
		return
	}

	// Serialize updates against connection tests and
	// external artwork resolution requests.
	select {
	case artworkResolutionGate <- struct{}{}:
		defer func() { <-artworkResolutionGate }()
	default:
		writeError(w, 409, "Another Metron operation is active")
		return
	}

	if err := a.metronRuntime.updateWithCredentials(
		r.Context(),
		a.db,
		*input.Enabled,
		*input.ArtworkEnabled,
		input.CredentialAction,
		input.Credentials,
	); err != nil {
		writeError(
			w, 409,
			"Unable to save configuration. Check credentials and server settings.",
		)
		return
	}

	a.metronIntegration(w, r)
}
