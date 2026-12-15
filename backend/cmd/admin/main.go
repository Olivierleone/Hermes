// The administrator command is a local-only setup/recovery mechanism. Credentials
// arrive on stdin, never command-line arguments, HTTP, or application logs.
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"hermes/internal/auth"
	"hermes/internal/coverqueue"
	"hermes/internal/database"
)

func run() error {
	if len(os.Args) != 3 || (os.Args[1] != "setup" && os.Args[1] != "recover") {
		return fmt.Errorf("usage: hermes-admin setup|recover <database-file> (JSON credentials on stdin)")
	}
	dbPath, err := filepath.Abs(os.Args[2])
	if err != nil {
		return fmt.Errorf("invalid database path")
	}
	if resolved, resolveErr := filepath.EvalSymlinks(dbPath); resolveErr == nil {
		dbPath = resolved
	} else {
		if _, statErr := os.Lstat(dbPath); !os.IsNotExist(statErr) {
			return fmt.Errorf("database path cannot be resolved")
		}
		parent, parentErr := filepath.EvalSymlinks(filepath.Dir(dbPath))
		if parentErr != nil {
			return fmt.Errorf("database parent directory must exist")
		}
		dbPath = filepath.Join(parent, filepath.Base(dbPath))
	}
	release, err := coverqueue.AcquireOwnership(dbPath)
	if err != nil {
		return fmt.Errorf("stop the library server before local setup/recovery")
	}
	defer release()
	var in struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}
	d := json.NewDecoder(io.LimitReader(os.Stdin, 16385))
	d.DisallowUnknownFields()
	if d.Decode(&in) != nil || d.Decode(new(any)) != io.EOF {
		return fmt.Errorf("invalid credentials input")
	}
	in.Username = strings.TrimSpace(in.Username)
	if !regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9_.-]{2,63}$`).MatchString(in.Username) {
		return fmt.Errorf("username must contain 3 to 64 letters, digits, dots, underscores or hyphens")
	}
	encoded, err := auth.HashPassword(in.Password)
	if err != nil {
		return err
	}
	db, err := database.Open(dbPath)
	if err != nil {
		return fmt.Errorf("unable to open database")
	}
	defer db.Close()
	if os.Args[1] == "setup" {
		id, err := auth.RandomToken()
		if err != nil {
			return err
		}
		return database.CreateFirstAdministrator(db, id, in.Username, encoded)
	}
	// Local recovery re-enables the named administrator and revokes all its sessions.
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id string
	if tx.QueryRow(`SELECT id FROM users WHERE username=? AND role='admin'`, in.Username).Scan(&id) != nil {
		return fmt.Errorf("administrator not found")
	}
	if _, err = tx.Exec(`UPDATE users SET disabled=0,password_hash=? WHERE id=?`, encoded, id); err != nil {
		return err
	}
	if _, err = tx.Exec(`DELETE FROM sessions WHERE user_id=?`, id); err != nil {
		return err
	}
	return tx.Commit()
}
func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "Administrator operation failed:", err)
		os.Exit(1)
	}
	fmt.Println("Administrator operation completed")
}
