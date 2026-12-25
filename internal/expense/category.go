package expense

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

var ErrCategoryNotFound = errors.New("kategori tidak ditemukan")

// Category.Color adalah nama palet di frontend (token cat-<color> di input.css).
type Category struct {
	Key       string `json:"key"`
	Label     string `json:"label"`
	Direction string `json:"direction"`
	Color     string `json:"color"`
	Emoji     string `json:"emoji"`
}

func validColor(c string) bool {
	switch c {
	case "makan", "tagihan", "belanja", "transportasi", "hiburan", "lainnya",
		"hijau", "limau", "terakota", "baja", "langit":
		return true
	}
	return false
}

func cleanLabel(s string) (string, error) {
	s = strings.TrimSpace(s)
	if n := utf8.RuneCountInString(s); n < 1 || n > 30 {
		return "", ValidationError("nama kategori 1 sampai 30 karakter")
	}
	return s, nil
}

// cleanEmoji: opsional, paling banyak 8 karakter (satu emoji bisa terdiri dari beberapa titik kode).
func cleanEmoji(s string) (string, error) {
	s = strings.TrimSpace(s)
	if utf8.RuneCountInString(s) > 8 {
		return "", ValidationError("emoji terlalu panjang")
	}
	return s, nil
}

func Categories(ctx context.Context, db *sql.DB) ([]Category, error) {
	rows, err := db.QueryContext(ctx, `SELECT key, label, direction, color, emoji FROM categories ORDER BY sort_order, key`)
	if err != nil {
		return nil, fmt.Errorf("daftar kategori: %w", err)
	}
	defer rows.Close()
	list := []Category{}
	for rows.Next() {
		var c Category
		if err := rows.Scan(&c.Key, &c.Label, &c.Direction, &c.Color, &c.Emoji); err != nil {
			return nil, fmt.Errorf("daftar kategori: %w", err)
		}
		list = append(list, c)
	}
	return list, rows.Err()
}

// labelTaken memeriksa nama kembar (tanpa beda huruf besar) dalam arah yang sama, selain kategori exceptKey.
func labelTaken(ctx context.Context, db *sql.DB, direction, label, exceptKey string) (bool, error) {
	var n int
	err := db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM categories WHERE direction = ? AND label = ? COLLATE NOCASE AND key <> ?`,
		direction, label, exceptKey).Scan(&n)
	return n > 0, err
}

func CreateCategory(ctx context.Context, db *sql.DB, label, direction, color, emoji string) (Category, error) {
	var c Category
	label, err := cleanLabel(label)
	if err != nil {
		return c, err
	}
	if emoji, err = cleanEmoji(emoji); err != nil {
		return c, err
	}
	if direction != "out" && direction != "in" {
		return c, ValidationError("arah harus out atau in")
	}
	if !validColor(color) {
		return c, ValidationError("warna tidak dikenal")
	}
	if taken, err := labelTaken(ctx, db, direction, label, ""); err != nil {
		return c, fmt.Errorf("tambah kategori: %w", err)
	} else if taken {
		return c, ValidationError("nama kategori sudah ada")
	}
	raw := make([]byte, 4)
	if _, err := rand.Read(raw); err != nil {
		return c, err
	}
	err = db.QueryRowContext(ctx, `
		INSERT INTO categories (key, label, direction, color, emoji, sort_order)
		VALUES (?, ?, ?, ?, ?, (SELECT COALESCE(MAX(sort_order), 0) + 1 FROM categories))
		RETURNING key, label, direction, color, emoji`,
		"k"+hex.EncodeToString(raw), label, direction, color, emoji).Scan(&c.Key, &c.Label, &c.Direction, &c.Color, &c.Emoji)
	if err != nil {
		return c, fmt.Errorf("tambah kategori: %w", err)
	}
	return c, nil
}

// UpdateCategory mengganti nama, warna, dan emoji. Arah tidak bisa diubah karena transaksi lama sudah memakainya.
func UpdateCategory(ctx context.Context, db *sql.DB, key, label, color, emoji string) (Category, error) {
	var c Category
	label, err := cleanLabel(label)
	if err != nil {
		return c, err
	}
	if emoji, err = cleanEmoji(emoji); err != nil {
		return c, err
	}
	if !validColor(color) {
		return c, ValidationError("warna tidak dikenal")
	}
	var direction string
	err = db.QueryRowContext(ctx, `SELECT direction FROM categories WHERE key = ?`, key).Scan(&direction)
	if errors.Is(err, sql.ErrNoRows) {
		return c, ErrCategoryNotFound
	}
	if err != nil {
		return c, fmt.Errorf("ubah kategori: %w", err)
	}
	if taken, err := labelTaken(ctx, db, direction, label, key); err != nil {
		return c, fmt.Errorf("ubah kategori: %w", err)
	} else if taken {
		return c, ValidationError("nama kategori sudah ada")
	}
	err = db.QueryRowContext(ctx, `
		UPDATE categories SET label = ?, color = ?, emoji = ? WHERE key = ?
		RETURNING key, label, direction, color, emoji`, label, color, emoji, key).Scan(&c.Key, &c.Label, &c.Direction, &c.Color, &c.Emoji)
	if err != nil {
		return c, fmt.Errorf("ubah kategori: %w", err)
	}
	return c, nil
}

// DeleteCategory menolak menghapus kategori yang masih dipakai transaksi, atau yang terakhir untuk arahnya
// (tanpa kategori, transaksi arah itu tidak bisa dicatat).
func DeleteCategory(ctx context.Context, db *sql.DB, key string) error {
	var direction string
	err := db.QueryRowContext(ctx, `SELECT direction FROM categories WHERE key = ?`, key).Scan(&direction)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrCategoryNotFound
	}
	if err != nil {
		return fmt.Errorf("hapus kategori: %w", err)
	}
	var used, same int
	err = db.QueryRowContext(ctx, `SELECT
		(SELECT COUNT(*) FROM expenses WHERE category = ?),
		(SELECT COUNT(*) FROM categories WHERE direction = ?)`, key, direction).Scan(&used, &same)
	if err != nil {
		return fmt.Errorf("hapus kategori: %w", err)
	}
	if used > 0 {
		return ValidationError(fmt.Sprintf("kategori masih dipakai %d transaksi", used))
	}
	if same <= 1 {
		return ValidationError("harus ada minimal satu kategori untuk arah ini")
	}
	// NOT EXISTS menjaga kalau ada transaksi baru yang masuk di antara pemeriksaan dan penghapusan.
	res, err := db.ExecContext(ctx,
		`DELETE FROM categories WHERE key = ? AND NOT EXISTS (SELECT 1 FROM expenses WHERE category = ?)`, key, key)
	if err != nil {
		return fmt.Errorf("hapus kategori: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ValidationError("kategori masih dipakai transaksi")
	}
	return nil
}

// checkCategory memastikan kategori ada dan cocok dengan arah transaksi.
func checkCategory(ctx context.Context, db *sql.DB, direction, category string) error {
	var one int
	err := db.QueryRowContext(ctx, `SELECT 1 FROM categories WHERE key = ? AND direction = ?`, category, direction).Scan(&one)
	if errors.Is(err, sql.ErrNoRows) {
		return ValidationError("arah atau kategori tidak dikenal")
	}
	if err != nil {
		return fmt.Errorf("cek kategori: %w", err)
	}
	return nil
}
