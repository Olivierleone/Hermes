package api

import (
	"bytes"
	"github.com/disintegration/imaging"
	"hermes/internal/activity"
	"image"
	"image/jpeg"
	"io"
	"mime"
	"net/http"
)

// Uploaded issue artwork follows the profile/artwork validation pattern, but
// preserves the cover aspect ratio. No supplied filename or path is used.
func (a *API) issueArtwork(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	var exists int
	if a.db.QueryRowContext(r.Context(), `SELECT 1 FROM issue_identities WHERE id=?`, id).Scan(&exists) != nil {
		writeError(w, 404, "Issue unavailable")
		return
	}
	if r.Method == "DELETE" {
		if _, err := a.db.ExecContext(r.Context(), `DELETE FROM issue_cover_overrides WHERE issue_id=?`, id); err != nil {
			writeError(w, 503, "Unable to remove artwork")
			return
		}
		w.WriteHeader(204)
		return
	}
	media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || (media != "image/png" && media != "image/jpeg") {
		writeError(w, 415, "Choose PNG or JPEG")
		return
	}
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 2<<20))
	if err != nil {
		writeError(w, 413, "Image limit is 2 MiB")
		return
	}
	config, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || media != "image/"+format || (format != "png" && format != "jpeg") {
		writeError(w, 400, "Invalid image")
		return
	}
	if config.Width < 1 || config.Height < 1 || config.Width > 4096 || config.Height > 4096 || int64(config.Width)*int64(config.Height) > 8_000_000 {
		writeError(w, 400, "Image dimensions exceed limits")
		return
	}
	if activity.Reader.Busy() {
		writeError(w, 503, "Reader has priority; retry shortly")
		return
	}
	select {
	case issueCoverSlot <- struct{}{}:
		defer func() { <-issueCoverSlot }()
	default:
		writeError(w, 429, "Image processing busy")
		return
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		writeError(w, 400, "Invalid image")
		return
	}
	thumb := imaging.Fit(decoded, 600, 900, imaging.Lanczos)
	var output bytes.Buffer
	if err = jpeg.Encode(&output, thumb, &jpeg.Options{Quality: 90}); err != nil || output.Len() > 524288 {
		writeError(w, 413, "Encoded image exceeds limit")
		return
	}
	_, err = a.db.ExecContext(r.Context(), `INSERT INTO issue_cover_overrides(issue_id,image) VALUES(?,?) ON CONFLICT(issue_id) DO UPDATE SET image=excluded.image,updated_at=unixepoch()`, id, output.Bytes())
	if err != nil {
		writeError(w, 503, "Unable to save artwork")
		return
	}
	w.WriteHeader(204)
}
