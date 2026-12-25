package store

import (
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	_ "modernc.org/sqlite"

	"cekduitku/migrations"
)

// Open membuka database SQLite dan menjalankan migrasi yang belum terpasang.
func Open(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite", path+"?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)")
	if err != nil {
		return nil, fmt.Errorf("buka database: %w", err)
	}
	if err := migrate(db); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}

// migrate memakai PRAGMA user_version sebagai nomor migrasi terakhir.
// File harus bernomor berurutan tanpa celah dan tidak boleh diubah setelah dipakai.
func migrate(db *sql.DB) error {
	var cur int
	if err := db.QueryRow("PRAGMA user_version").Scan(&cur); err != nil {
		return fmt.Errorf("baca versi skema: %w", err)
	}
	files, err := fs.Glob(migrations.FS, "*.sql")
	if err != nil {
		return err
	}
	for i, f := range files {
		n := i + 1
		if n <= cur {
			continue
		}
		body, err := migrations.FS.ReadFile(f)
		if err != nil {
			return err
		}
		tx, err := db.Begin()
		if err != nil {
			return err
		}
		if _, err := tx.Exec(string(body)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migrasi %s: %w", f, err)
		}
		if _, err := tx.Exec(fmt.Sprintf("PRAGMA user_version = %d", n)); err != nil {
			tx.Rollback()
			return fmt.Errorf("migrasi %s: %w", f, err)
		}
		if err := tx.Commit(); err != nil {
			return fmt.Errorf("migrasi %s: %w", f, err)
		}
	}
	return nil
}

// Format menulis waktu sebagai RFC3339 UTC tanpa pecahan detik, supaya urutan teks sama dengan urutan waktu.
func Format(t time.Time) string {
	return t.UTC().Truncate(time.Second).Format(time.RFC3339)
}
