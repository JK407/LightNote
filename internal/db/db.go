package db

import (
	"database/sql"
	"os"
	"path/filepath"

	_ "modernc.org/sqlite"
)

func Migrate(db *sql.DB) error {
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS users (
			id TEXT PRIMARY KEY,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			salt TEXT,
			created_at TEXT NOT NULL DEFAULT (datetime('now'))
		);
		CREATE INDEX IF NOT EXISTS idx_users_username ON users(username);
	`)
	if err != nil {
		return err
	}
	// SQLite 无 ALTER ADD COLUMN IF NOT EXISTS，尝试添加 salt（已存在则忽略）
	_, _ = db.Exec(`ALTER TABLE users ADD COLUMN salt TEXT;`)
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS notes (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			title_ciphertext TEXT NOT NULL,
			body_ciphertext TEXT NOT NULL,
			is_public INTEGER NOT NULL DEFAULT 0,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			updated_at TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (user_id) REFERENCES users(id)
		);
		CREATE INDEX IF NOT EXISTS idx_notes_user_id ON notes(user_id);
	`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS note_history (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			note_id TEXT NOT NULL,
			version_key TEXT NOT NULL,
			title_ciphertext TEXT NOT NULL,
			body_ciphertext TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			UNIQUE(note_id, version_key),
			FOREIGN KEY (note_id) REFERENCES notes(id)
		);
		CREATE INDEX IF NOT EXISTS idx_note_history_note_id ON note_history(note_id);
	`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS attachments (
			id TEXT PRIMARY KEY,
			user_id TEXT NOT NULL,
			note_id TEXT NOT NULL,
			file_name TEXT NOT NULL,
			storage_path TEXT NOT NULL,
			content_type TEXT NOT NULL,
			created_at TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (user_id) REFERENCES users(id),
			FOREIGN KEY (note_id) REFERENCES notes(id)
		);
		CREATE INDEX IF NOT EXISTS idx_attachments_user_id ON attachments(user_id);
		CREATE INDEX IF NOT EXISTS idx_attachments_note_id ON attachments(note_id);
	`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS note_public_content (
			note_id TEXT PRIMARY KEY,
			title TEXT NOT NULL DEFAULT '',
			body TEXT NOT NULL DEFAULT '',
			updated_at TEXT NOT NULL DEFAULT (datetime('now')),
			FOREIGN KEY (note_id) REFERENCES notes(id)
		);
	`)
	return err
}

func Open(dbPath string) (*sql.DB, error) {
	dir := filepath.Dir(dbPath)
	if err := ensureDir(dir); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", dbPath+"?_pragma=foreign_keys(1)")
	if err != nil {
		return nil, err
	}
	if err := Migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

func ensureDir(dir string) error {
	return os.MkdirAll(dir, 0755)
}
