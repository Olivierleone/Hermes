package auth

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/base64"
	"errors"
	"time"
)

const IdleLifetime = 24 * time.Hour
const AbsoluteLifetime = 7 * 24 * time.Hour

var ErrSession = errors.New("invalid or expired session")

type Identity struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Role     string `json:"role"`
}

func RandomToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

func tokenDigest(token string) []byte {
	sum := sha256.Sum256([]byte(token))
	return sum[:]
}

// SessionCSRF is domain-separated from the secret HttpOnly session cookie.
func SessionCSRF(token string) string {
	return base64.RawURLEncoding.EncodeToString(tokenDigest("hermes-csrf-v1:" + token))
}

// NewSession stores digests only. The caller sends the token solely as an HttpOnly cookie.
func NewSession(db *sql.DB, userID string, now time.Time) (token, csrf string, err error) {
	return NewSessionForPassword(db, userID, "", now)
}

// NewSessionForPassword prevents a password reset racing with login verification.
func NewSessionForPassword(db *sql.DB, userID, verifiedHash string, now time.Time) (token, csrf string, err error) {
	token, err = RandomToken()
	if err != nil {
		return
	}
	csrf = SessionCSRF(token)
	tx, e := db.Begin()
	if e != nil {
		err = e
		return
	}
	defer tx.Rollback()
	if _, e = tx.Exec(`DELETE FROM sessions WHERE expires_at<=? OR last_seen<=?`, now.Unix(), now.Add(-IdleLifetime).Unix()); e != nil {
		err = e
		return
	}
	result, e := tx.Exec(`INSERT INTO sessions(token_digest,user_id,csrf_digest,created_at,last_seen,expires_at)
 SELECT ?,id,?,?,?,? FROM users WHERE id=? AND disabled=0 AND (?='' OR password_hash=?)`, tokenDigest(token), tokenDigest(csrf), now.Unix(), now.Unix(), now.Add(AbsoluteLifetime).Unix(), userID, verifiedHash, verifiedHash)
	if e != nil {
		err = e
		return
	}
	count, e := result.RowsAffected()
	if e != nil {
		err = e
		return
	}
	if count != 1 {
		err = ErrSession
		return
	}
	// Bound retained sessions per account; newest row wins timestamp ties.
	if _, e = tx.Exec(`DELETE FROM sessions WHERE user_id=? AND rowid NOT IN (SELECT rowid FROM sessions WHERE user_id=? ORDER BY created_at DESC,rowid DESC LIMIT 20)`, userID, userID); e != nil {
		err = e
		return
	}
	err = tx.Commit()
	return
}

// LookupSession checks revocation and current roles on every request. Activity writes
// are coalesced to five minutes to avoid a database write for every reader image.
func LookupSession(db *sql.DB, token string, now time.Time) (Identity, error) {
	var identity Identity
	if len(token) != 43 {
		return identity, ErrSession
	}
	var seen int64
	err := db.QueryRow(`SELECT u.id,u.username,u.role,s.last_seen FROM sessions s JOIN users u ON u.id=s.user_id
 WHERE s.token_digest=? AND u.disabled=0 AND s.expires_at>? AND s.last_seen>?`, tokenDigest(token), now.Unix(), now.Add(-IdleLifetime).Unix()).Scan(&identity.ID, &identity.Username, &identity.Role, &seen)
	if errors.Is(err, sql.ErrNoRows) {
		return Identity{}, ErrSession
	}
	if err != nil {
		return Identity{}, err
	}
	if now.Unix()-seen >= 300 {
		if _, err := db.Exec(`UPDATE sessions SET last_seen=? WHERE token_digest=? AND last_seen=?`, now.Unix(), tokenDigest(token), seen); err != nil {
			return Identity{}, err
		}
	}
	return identity, nil
}

func CheckCSRF(db *sql.DB, token, csrf string) bool {
	if len(token) != 43 || len(csrf) != 43 {
		return false
	}
	var expected []byte
	if err := db.QueryRow(`SELECT csrf_digest FROM sessions WHERE token_digest=?`, tokenDigest(token)).Scan(&expected); err != nil {
		return false
	}
	return subtle.ConstantTimeCompare(expected, tokenDigest(csrf)) == 1
}

func RevokeSession(db *sql.DB, token string) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE token_digest=?`, tokenDigest(token))
	return err
}

func RevokeUserSessions(db *sql.DB, userID string) error {
	_, err := db.Exec(`DELETE FROM sessions WHERE user_id=?`, userID)
	return err
}

// ChangePassword revokes all existing sessions in the same transaction as the hash update.
func ChangePassword(db *sql.DB, userID, encoded string) error {
	return ChangeVerifiedPassword(db, userID, "", encoded)
}

func ChangeVerifiedPassword(db *sql.DB, userID, previousHash, encoded string) error {
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	result, err := tx.Exec(`UPDATE users SET password_hash=? WHERE id=? AND disabled=0 AND (?='' OR password_hash=?)`, encoded, userID, previousHash, previousHash)
	if err != nil {
		return err
	}
	n, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if n != 1 {
		return ErrSession
	}
	if _, err := tx.Exec(`DELETE FROM sessions WHERE user_id=?`, userID); err != nil {
		return err
	}
	return tx.Commit()
}
