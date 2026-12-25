package expense

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"cekduitku/internal/store"
)

type CategoryTotal struct {
	Category string `json:"category"`
	Total    int64  `json:"total"`
}

type Summary struct {
	CycleStart string `json:"cycle_start"`
	CycleEnd   string `json:"cycle_end"` // hari terakhir siklus (inklusif)
	In         int64  `json:"in"`
	Out        int64  `json:"out"`
	// ByCategory hanya untuk pengeluaran, terbesar dulu.
	ByCategory []CategoryTotal `json:"by_category"`
}

func SummaryFor(ctx context.Context, db *sql.DB, start, end time.Time) (Summary, error) {
	s := Summary{
		CycleStart: start.In(WIB).Format(DateLayout),
		CycleEnd:   end.AddDate(0, 0, -1).In(WIB).Format(DateLayout),
		ByCategory: []CategoryTotal{},
	}
	rows, err := db.QueryContext(ctx, `
		SELECT direction, category, SUM(amount_idr) FROM expenses
		WHERE occurred_at >= ? AND occurred_at < ?
		GROUP BY direction, category ORDER BY SUM(amount_idr) DESC`,
		store.Format(start), store.Format(end))
	if err != nil {
		return s, fmt.Errorf("ringkasan: %w", err)
	}
	defer rows.Close()
	for rows.Next() {
		var dir, cat string
		var total int64
		if err := rows.Scan(&dir, &cat, &total); err != nil {
			return s, fmt.Errorf("ringkasan: %w", err)
		}
		if dir == "in" {
			s.In += total
			continue
		}
		s.Out += total
		s.ByCategory = append(s.ByCategory, CategoryTotal{cat, total})
	}
	return s, rows.Err()
}

type outRow struct {
	at     time.Time
	amount int64
}

// outRows mengambil pengeluaran dalam [from, to). Pengelompokan per hari atau minggu dilakukan di Go
// supaya batas hari mengikuti WIB tanpa trik SQL.
func outRows(ctx context.Context, db *sql.DB, from, to time.Time) ([]outRow, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT occurred_at, amount_idr FROM expenses
		WHERE direction = 'out' AND occurred_at >= ? AND occurred_at < ?`,
		store.Format(from), store.Format(to))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []outRow
	for rows.Next() {
		var at string
		var r outRow
		if err := rows.Scan(&at, &r.amount); err != nil {
			return nil, err
		}
		if r.at, err = time.Parse(time.RFC3339, at); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

type DayTotal struct {
	Date  string `json:"date"`
	Total int64  `json:"total"`
}

// Daily mengembalikan total pengeluaran untuk `days` hari WIB terakhir sampai hari ini. Hari kosong bernilai 0.
func Daily(ctx context.Context, db *sql.DB, now time.Time, days int) ([]DayTotal, error) {
	today := Midnight(now)
	first := today.AddDate(0, 0, -(days - 1))
	rows, err := outRows(ctx, db, first, today.AddDate(0, 0, 1))
	if err != nil {
		return nil, fmt.Errorf("ringkasan harian: %w", err)
	}
	out := make([]DayTotal, days)
	for i := range out {
		out[i].Date = first.AddDate(0, 0, i).Format(DateLayout)
	}
	for _, r := range rows {
		out[int(r.at.Sub(first)/(24*time.Hour))].Total += r.amount
	}
	return out, nil
}

type WeekTotal struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Total int64  `json:"total"`
}

// Weekly membagi siklus menjadi blok 7 hari sejak hari pertama siklus (minggu terakhir bisa lebih pendek).
func Weekly(ctx context.Context, db *sql.DB, start, end time.Time) ([]WeekTotal, error) {
	rows, err := outRows(ctx, db, start, end)
	if err != nil {
		return nil, fmt.Errorf("ringkasan mingguan: %w", err)
	}
	const week = 7 * 24 * time.Hour
	n := int((end.Sub(start) + week - 1) / week)
	last := end.AddDate(0, 0, -1)
	out := make([]WeekTotal, n)
	for i := range out {
		s := start.AddDate(0, 0, 7*i)
		e := s.AddDate(0, 0, 6)
		if e.After(last) {
			e = last
		}
		out[i] = WeekTotal{Start: s.Format(DateLayout), End: e.Format(DateLayout)}
	}
	for _, r := range rows {
		out[int(r.at.Sub(start)/week)].Total += r.amount
	}
	return out, nil
}

type MerchantTotal struct {
	Merchant string `json:"merchant"`
	Total    int64  `json:"total"`
}

func Merchants(ctx context.Context, db *sql.DB, start, end time.Time) ([]MerchantTotal, error) {
	rows, err := db.QueryContext(ctx, `
		SELECT merchant, SUM(amount_idr) FROM expenses
		WHERE direction = 'out' AND merchant <> '' AND occurred_at >= ? AND occurred_at < ?
		GROUP BY merchant ORDER BY SUM(amount_idr) DESC LIMIT 50`,
		store.Format(start), store.Format(end))
	if err != nil {
		return nil, fmt.Errorf("ringkasan merchant: %w", err)
	}
	defer rows.Close()
	out := []MerchantTotal{}
	for rows.Next() {
		var m MerchantTotal
		if err := rows.Scan(&m.Merchant, &m.Total); err != nil {
			return nil, fmt.Errorf("ringkasan merchant: %w", err)
		}
		out = append(out, m)
	}
	return out, rows.Err()
}
