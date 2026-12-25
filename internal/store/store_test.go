package store

import (
	"database/sql"
	"path/filepath"
	"testing"

	"cekduitku/migrations"
)

// Pemasukan "lainnya" yang sudah tercatat sebelum migrasi 002 harus pindah ke key barunya,
// kalau tidak, transaksi lama menunjuk ke kategori yang tidak ada.
func TestMigration002KeepsIncomeLainnya(t *testing.T) {
	path := filepath.Join(t.TempDir(), "lama.db")
	raw, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatal(err)
	}
	first, _ := migrations.FS.ReadFile("001_init.sql")
	for _, q := range []string{
		string(first),
		`PRAGMA user_version = 1`,
		`INSERT INTO expenses (amount_idr, direction, category, occurred_at, created_at) VALUES
			(1000, 'in', 'lainnya', '2025-01-01T00:00:00Z', '2025-01-01T00:00:00Z'),
			(2000, 'out', 'lainnya', '2025-01-01T00:00:00Z', '2025-01-01T00:00:00Z'),
			(3000, 'in', 'gaji', '2025-01-01T00:00:00Z', '2025-01-01T00:00:00Z')`,
	} {
		if _, err := raw.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	raw.Close()

	db, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	rows, err := db.Query(`SELECT direction, category FROM expenses ORDER BY amount_idr`)
	if err != nil {
		t.Fatal(err)
	}
	defer rows.Close()
	var got []string
	for rows.Next() {
		var d, c string
		rows.Scan(&d, &c)
		got = append(got, d+":"+c)
	}
	want := []string{"in:lainnya-masuk", "out:lainnya", "in:gaji"}
	for i := range want {
		if i >= len(got) || got[i] != want[i] {
			t.Fatalf("kategori setelah migrasi = %v, mau %v", got, want)
		}
	}
	var orphan int
	db.QueryRow(`SELECT COUNT(*) FROM expenses e LEFT JOIN categories c ON c.key = e.category AND c.direction = e.direction WHERE c.key IS NULL`).Scan(&orphan)
	if orphan != 0 {
		t.Errorf("%d transaksi menunjuk kategori yang tidak ada", orphan)
	}
}
