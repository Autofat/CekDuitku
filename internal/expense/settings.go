package expense

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
)

func getSetting(ctx context.Context, db *sql.DB, key, def string) (string, error) {
	var v string
	err := db.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ?`, key).Scan(&v)
	if errors.Is(err, sql.ErrNoRows) {
		return def, nil
	}
	if err != nil {
		return "", fmt.Errorf("baca pengaturan: %w", err)
	}
	return v, nil
}

func setSetting(ctx context.Context, db *sql.DB, key, value string) error {
	_, err := db.ExecContext(ctx, `
		INSERT INTO settings (key, value) VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value)
	if err != nil {
		return fmt.Errorf("simpan pengaturan: %w", err)
	}
	return nil
}

// CycleStartDay membaca tanggal mulai siklus; default 1 jika belum diatur.
func CycleStartDay(ctx context.Context, db *sql.DB) (int, error) {
	v, err := getSetting(ctx, db, "cycle_start_day", "1")
	if err != nil {
		return 0, err
	}
	day, err := strconv.Atoi(v)
	if err != nil {
		return 0, fmt.Errorf("pengaturan cycle_start_day rusak: %w", err)
	}
	return day, nil
}

func SetCycleStartDay(ctx context.Context, db *sql.DB, day int) error {
	if day < 1 || day > 28 {
		return ValidationError("tanggal siklus harus antara 1 dan 28")
	}
	return setSetting(ctx, db, "cycle_start_day", strconv.Itoa(day))
}

// Theme: "light", "dark", atau "system" (default).
func Theme(ctx context.Context, db *sql.DB) (string, error) {
	return getSetting(ctx, db, "theme", "system")
}

func SetTheme(ctx context.Context, db *sql.DB, theme string) error {
	switch theme {
	case "light", "dark", "system":
		return setSetting(ctx, db, "theme", theme)
	}
	return ValidationError("tema harus light, dark, atau system")
}
