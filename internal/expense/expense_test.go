package expense

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"cekduitku/internal/store"
)

func at(s string) time.Time {
	t, err := time.Parse(time.RFC3339, s)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCycleOf(t *testing.T) {
	tests := []struct {
		name       string
		now        string
		day        int
		start, end string // tanggal WIB
	}{
		{"hari pertama siklus", "2025-03-25T00:00:00+07:00", 25, "2025-03-25", "2025-04-25"},
		{"sehari sebelum siklus baru", "2025-03-24T23:59:59+07:00", 25, "2025-02-25", "2025-03-25"},
		{"awal tahun masuk siklus Desember", "2025-01-10T12:00:00+07:00", 25, "2024-12-25", "2025-01-25"},
		{"akhir tahun", "2024-12-31T12:00:00+07:00", 25, "2024-12-25", "2025-01-25"},
		{"default tanggal 1", "2025-02-28T12:00:00+07:00", 1, "2025-02-01", "2025-03-01"},
		{"tanggal 28 di Februari kabisat", "2024-02-29T12:00:00+07:00", 28, "2024-02-28", "2024-03-28"},
		// 18:00 UTC tgl 24 = 01:00 WIB tgl 25, sudah siklus baru
		{"batas zona waktu", "2025-03-24T18:00:00Z", 25, "2025-03-25", "2025-04-25"},
		{"sebelum batas zona waktu", "2025-03-24T16:59:59Z", 25, "2025-02-25", "2025-03-25"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s, e := CycleOf(at(tt.now), tt.day)
			if got := s.Format(DateLayout); got != tt.start {
				t.Errorf("start = %s, mau %s", got, tt.start)
			}
			if got := e.Format(DateLayout); got != tt.end {
				t.Errorf("end = %s, mau %s", got, tt.end)
			}
		})
	}
}

func TestValidate(t *testing.T) {
	now := at("2025-03-10T12:00:00+07:00")
	ok := Input{AmountIDR: 15000, Direction: "out", Category: "makan", OccurredAt: now}
	tests := []struct {
		name   string
		mutate func(*Input)
		valid  bool
	}{
		{"valid", func(*Input) {}, true},
		{"nominal nol", func(i *Input) { i.AmountIDR = 0 }, false},
		{"nominal negatif", func(i *Input) { i.AmountIDR = -1 }, false},
		{"nominal terlalu besar", func(i *Input) { i.AmountIDR = maxAmount + 1 }, false},
		{"arah salah", func(i *Input) { i.Direction = "masuk" }, false},
		{"kategori salah", func(i *Input) { i.Category = "judi" }, false},
		{"gaji untuk pengeluaran", func(i *Input) { i.Category = "gaji" }, false},
		{"makan untuk pemasukan", func(i *Input) { i.Direction = "in" }, false},
		{"gaji pemasukan", func(i *Input) { i.Direction = "in"; i.Category = "gaji" }, true},
		{"merchant 100 huruf", func(i *Input) { i.Merchant = string(make([]rune, 100)) }, true},
		{"merchant 101 huruf", func(i *Input) { i.Merchant = string(make([]rune, 101)) }, false},
		{"catatan 501 huruf", func(i *Input) { i.Note = string(make([]rune, 501)) }, false},
		{"tanggal sebelum 2000", func(i *Input) { i.OccurredAt = at("1999-12-31T00:00:00Z") }, false},
		{"tanggal terlalu jauh", func(i *Input) { i.OccurredAt = now.AddDate(0, 0, 3) }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := ok
			tt.mutate(&in)
			if err := in.Validate(now); (err == nil) != tt.valid {
				t.Errorf("Validate = %v, valid=%v", err, tt.valid)
			}
		})
	}
}

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	db, err := store.Open(filepath.Join(t.TempDir(), "t.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	return db
}

func add(t *testing.T, db *sql.DB, amount int64, dir, cat, merchant, when string) {
	t.Helper()
	in := Input{AmountIDR: amount, Direction: dir, Category: cat, Merchant: merchant, OccurredAt: at(when)}
	if _, err := Create(context.Background(), db, in); err != nil {
		t.Fatal(err)
	}
}

func TestSummaryDailyWeekly(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	// Siklus 25 Mar - 24 Apr 2025 (WIB). Sekarang: 27 Mar 2025 10:00 WIB.
	now := at("2025-03-27T10:00:00+07:00")
	add(t, db, 20000, "out", "makan", "Warung A", "2025-03-27T08:00:00+07:00")
	add(t, db, 30000, "out", "makan", "Warung A", "2025-03-27T00:00:00+07:00") // tepat tengah malam WIB: hari ini
	add(t, db, 50000, "out", "transportasi", "Ojek", "2025-03-26T23:59:00+07:00")
	add(t, db, 99000, "out", "belanja", "", "2025-03-20T12:00:00+07:00") // siklus sebelumnya
	add(t, db, 5000000, "in", "gaji", "", "2025-03-25T09:00:00+07:00")
	add(t, db, 70000, "out", "hiburan", "Bioskop", "2025-04-02T12:00:00+07:00") // minggu ke-2

	start, end := CycleOf(now, 25)

	sum, err := SummaryFor(ctx, db, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if sum.In != 5000000 || sum.Out != 170000 || sum.CycleStart != "2025-03-25" || sum.CycleEnd != "2025-04-24" {
		t.Errorf("summary = %+v", sum)
	}
	if len(sum.ByCategory) != 3 || sum.ByCategory[0] != (CategoryTotal{"hiburan", 70000}) {
		t.Errorf("by_category = %+v, terbesar harus hiburan", sum.ByCategory)
	}

	daily, err := Daily(ctx, db, now, 7)
	if err != nil {
		t.Fatal(err)
	}
	if len(daily) != 7 || daily[0].Date != "2025-03-21" || daily[6].Date != "2025-03-27" {
		t.Fatalf("daily = %+v", daily)
	}
	if daily[6].Total != 50000 || daily[5].Total != 50000 || daily[4].Total != 0 {
		t.Errorf("total harian salah: %+v", daily)
	}

	weekly, err := Weekly(ctx, db, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if len(weekly) != 5 || weekly[0].Start != "2025-03-25" || weekly[0].End != "2025-03-31" || weekly[4].End != "2025-04-24" {
		t.Fatalf("weekly = %+v", weekly)
	}
	if weekly[0].Total != 100000 || weekly[1].Total != 70000 {
		t.Errorf("total mingguan salah: %+v", weekly)
	}

	merchants, err := Merchants(ctx, db, start, end)
	if err != nil {
		t.Fatal(err)
	}
	if len(merchants) != 3 || merchants[0] != (MerchantTotal{"Bioskop", 70000}) {
		t.Errorf("merchants = %+v", merchants)
	}
}

func TestCRUD(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	in := Input{AmountIDR: 15000, Direction: "out", Category: "makan", Merchant: "Kantin", OccurredAt: at("2025-03-10T12:00:00+07:00")}
	e, err := Create(ctx, db, in)
	if err != nil || e.ID == 0 || !e.OccurredAt.Equal(in.OccurredAt) {
		t.Fatalf("create: %+v %v", e, err)
	}
	in.AmountIDR = 20000
	if e, err = Update(ctx, db, e.ID, in); err != nil || e.AmountIDR != 20000 {
		t.Fatalf("update: %+v %v", e, err)
	}
	if err := Delete(ctx, db, e.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := Get(ctx, db, e.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("get setelah hapus = %v", err)
	}
	if _, err := Update(ctx, db, e.ID, in); !errors.Is(err, ErrNotFound) {
		t.Errorf("update id tak ada = %v", err)
	}
	if err := Delete(ctx, db, e.ID); !errors.Is(err, ErrNotFound) {
		t.Errorf("hapus dua kali = %v", err)
	}
}
