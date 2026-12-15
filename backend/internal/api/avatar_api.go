package api

import (
	"bytes"
	"database/sql"
	"errors"
	"image"
	"image/jpeg"
	_ "image/png"
	"io"
	"mime"
	"net/http"

	"github.com/disintegration/imaging"
)

const avatarUploadLimit = 2 << 20

var avatarDecodeSlot = make(chan struct{}, 1)

// avatar operates only on the authenticated account. Uploaded filenames and
// paths are never accepted. Canonical JPEG encoding strips metadata and payloads.
func (h *authHTTP) avatar(w http.ResponseWriter, r *http.Request) {
	owner := identity(r).ID
	switch r.Method {
	case "GET":
		var data []byte
		err := h.db.QueryRow(`SELECT image FROM user_avatars WHERE user_id=?`, owner).Scan(&data)
		if errors.Is(err, sql.ErrNoRows) {
			writeError(w, 404, "No profile picture")
			return
		}
		if err != nil {
			writeError(w, 503, "Profile picture unavailable")
			return
		}
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Write(data)
	case "DELETE":
		if _, err := h.db.Exec(`DELETE FROM user_avatars WHERE user_id=?`, owner); err != nil {
			writeError(w, 503, "Unable to remove profile picture")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	case "PUT":
		media, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
		if err != nil || (media != "image/png" && media != "image/jpeg") {
			writeError(w, 415, "Choose a PNG or JPEG image")
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, avatarUploadLimit)
		data, err := io.ReadAll(r.Body)
		if err != nil {
			writeError(w, 413, "Profile pictures must be at most 2 MiB")
			return
		}
		config, format, err := image.DecodeConfig(bytes.NewReader(data))
		if err != nil || (format != "png" && format != "jpeg") || media != "image/"+format {
			writeError(w, 400, "Invalid image or content type")
			return
		}
		if config.Width < 1 || config.Height < 1 || config.Width > 2048 || config.Height > 2048 || int64(config.Width)*int64(config.Height) > 4_000_000 {
			writeError(w, 400, "Image dimensions must be at most 2048 per side and 4 megapixels")
			return
		}
		select {
		case avatarDecodeSlot <- struct{}{}:
		default:
			writeError(w, 429, "Image processing busy; retry shortly")
			return
		}
		defer func() { <-avatarDecodeSlot }()
		decoded, _, err := image.Decode(bytes.NewReader(data))
		if err != nil {
			writeError(w, 400, "Image could not be decoded")
			return
		}
		thumb := imaging.Fill(decoded, 256, 256, imaging.Center, imaging.Linear)
		var output bytes.Buffer
		if err := jpeg.Encode(&output, thumb, &jpeg.Options{Quality: 85}); err != nil || output.Len() > 262144 {
			writeError(w, 400, "Unable to prepare profile picture")
			return
		}
		if _, err := h.db.Exec(`INSERT INTO user_avatars(user_id,image) VALUES(?,?) ON CONFLICT(user_id) DO UPDATE SET image=excluded.image,updated_at=unixepoch()`, owner, output.Bytes()); err != nil {
			writeError(w, 503, "Unable to save profile picture")
			return
		}
		w.WriteHeader(http.StatusNoContent)
	default:
		w.Header().Set("Allow", "GET, PUT, DELETE")
		writeError(w, 405, "Method not allowed")
	}
}
