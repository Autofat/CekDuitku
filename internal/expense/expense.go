package expense

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"
	"unicode/utf8"

	"cekduitku/internal/store"
)

var ErrNotFound = errors.New("transaksi tidak ditemukan")

// ValidationError aman ditampilkan ke pengguna.
type ValidationError string

func (e ValidationError) Error() string { return string(e) }

type Expense struct {
	ID         int64     `json:"id"`
	AmountIDR  int64     `json:"amount_idr"`
	Direction  string    `json:"direction"`
	Category   string    `json:"category"`
	Merchant   string    `json:"merchant"`
	Note       string    `json:"note"`
	OccurredAt time.Time `json:"occurred_at"`
	CreatedAt  time.Time `json:"created_at"`
}

type Input struct {
	AmountIDR  int64
	Direction  string
	Category   string
	Merchant   string
	Note       string
	OccurredAt time.Time
}

const maxAmount = 1_000_000_000_000

var minDate = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// validCategory: pengeluaran punya enam kategori, pemasukan hanya gaji dan lainnya.
func validCategory(direction, category string) bool {
	switch direction {
	case "out":
		switch category {
		case "makan", "transportasi", "belanja", "tagihan", "hiburan", "lainnya":
			return true
		}
	case "in":
		return category == "gaji" || category == "lainnya"
	}
	return false
}

func (in Input) Validate(now time.Time) error {
	switch {
	case in.AmountIDR < 1 || in.AmountIDR > maxAmount:
		return ValidationError("nominal harus bilangan bulat positif dan tidak lebih dari Rp 1.000.000.000.000")
	case !validCategory(in.Direction, in.Category):
		return ValidationError("arah atau kategori tidak dikenal")
	case utf8.RuneCountInString(in.Merchant) > 100:
		return ValidationError("merchant maksimal 100 karakter")
	case utf8.RuneCountInString(in.Note) > 500:
		return ValidationError("catatan maksimal 500 karakter")
	case in.OccurredAt.Before(minDate) || in.OccurredAt.After(now.Add(48*time.Hour)):
		return ValidationError("tanggal tidak wajar")
	}
	return nil
}

type scanner interface{ Scan(...any) error }

func scan(s scanner) (Expense, error) {
	var e Expense
	var occurred, created string
	err := s.Scan(&e.ID, &e.AmountIDR, &e.Direction, &e.Category, &e.Merchant, &e.Note, &occurred, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return e, ErrNotFound
	}
	if err != nil {
		return e, err
	}
	if e.OccurredAt, err = time.Parse(time.RFC3339, occurred); err != nil {
		return e, err
	}
	e.CreatedAt, err = time.Parse(time.RFC3339, created)
	return e, err
}

func Create(ctx context.Context, db *sql.DB, in Input) (Expense, error) {
	e, err := scan(db.QueryRowContext(ctx, `
		INSERT INTO expenses (amount_idr, direction, category, merchant, note, occurred_at, created_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		RETURNING id, amount_idr, direction, category, merchant, note, occurred_at, created_at`,
		in.AmountIDR, in.Direction, in.Category, in.Merchant, in.Note, store.Format(in.OccurredAt), store.Format(time.Now())))
	if err != nil {
		return e, fmt.Errorf("simpan transaksi: %w", err)
	}
	return e, nil
}

func Get(ctx context.Context, db *sql.DB, id int64) (Expense, error) {
	e, err := scan(db.QueryRowContext(ctx, `
		SELECT id, amount_idr, direction, category, merchant, note, occurred_at, created_at
		FROM expenses WHERE id = ?`, id))
	if err != nil {
		return e, fmt.Errorf("baca transaksi: %w", err)
	}
	return e, nil
}

func Update(ctx context.Context, db *sql.DB, id int64, in Input) (Expense, error) {
	e, err := scan(db.QueryRowContext(ctx, `
		UPDATE expenses SET amount_idr = ?, direction = ?, category = ?, merchant = ?, note = ?, occurred_at = ?
		WHERE id = ?
		RETURNING id, amount_idr, direction, category, merchant, note, occurred_at, created_at`,
		in.AmountIDR, in.Direction, in.Category, in.Merchant, in.Note, store.Format(in.OccurredAt), id))
	if err != nil {
		return e, fmt.Errorf("ubah transaksi: %w", err)
	}
	return e, nil
}

func Delete(ctx context.Context, db *sql.DB, id int64) error {
	res, err := db.ExecContext(ctx, `DELETE FROM expenses WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("hapus transaksi: %w", err)
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return ErrNotFound
	}
	return nil
}

// List mengembalikan transaksi dalam [from, to), terbaru dulu. category kosong berarti semua.
func List(ctx context.Context, db *sql.DB, from, to time.Time, category string) ([]Expense, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT id, amount_idr, direction, category, merchant, note, occurred_at, created_at
		FROM expenses
		WHERE occurred_at >= ? AND occurred_at < ? AND (? = '' OR category = ?)
		ORDER BY occurred_at DESC, id DESC`,
		store.Format(from), store.Format(to), category, category)
	if err != nil {
		return nil, fmt.Errorf("daftar transaksi: %w", err)
	}
	defer rows.Close()
	list := []Expense{}
	for rows.Next() {
		e, err := scan(rows)
		if err != nil {
			return nil, fmt.Errorf("daftar transaksi: %w", err)
		}
		list = append(list, e)
	}
	return list, rows.Err()
}
