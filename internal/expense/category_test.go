package expense

import (
	"context"
	"errors"
	"strings"
	"testing"
)

func isValidation(err error, contains string) bool {
	var ve ValidationError
	return errors.As(err, &ve) && strings.Contains(string(ve), contains)
}

func TestExpenseCategoryMustMatchDirection(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()
	base := Input{AmountIDR: 1000, OccurredAt: at("2025-03-10T12:00:00+07:00")}
	tests := []struct {
		name, dir, cat string
		ok             bool
	}{
		{"keluar makan", "out", "makan", true},
		{"masuk gaji", "in", "gaji", true},
		{"masuk lainnya-masuk", "in", "lainnya-masuk", true},
		{"kategori tidak ada", "out", "judi", false},
		{"gaji untuk pengeluaran", "out", "gaji", false},
		{"makan untuk pemasukan", "in", "makan", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := base
			in.Direction, in.Category = tt.dir, tt.cat
			_, err := Create(ctx, db, in)
			if (err == nil) != tt.ok {
				t.Errorf("Create = %v, ok=%v", err, tt.ok)
			}
			if !tt.ok && !isValidation(err, "tidak dikenal") {
				t.Errorf("harus ValidationError, dapat %v", err)
			}
		})
	}
}

func TestCategoryLifecycle(t *testing.T) {
	db := testDB(t)
	ctx := context.Background()

	list, err := Categories(ctx, db)
	if err != nil || len(list) != 8 || list[0].Key != "makan" || list[7].Key != "lainnya-masuk" {
		t.Fatalf("daftar awal = %+v %v", list, err)
	}

	// Tambah
	kopi, err := CreateCategory(ctx, db, "  Kopi  ", "out", "terakota", "☕")
	if err != nil || kopi.Label != "Kopi" || !strings.HasPrefix(kopi.Key, "k") || kopi.Direction != "out" || kopi.Emoji != "☕" {
		t.Fatalf("tambah = %+v %v", kopi, err)
	}
	for name, args := range map[string][3]string{
		"nama kosong":      {"   ", "out", "makan"},
		"nama kepanjangan": {strings.Repeat("a", 31), "out", "makan"},
		"arah salah":       {"X", "keluar", "makan"},
		"warna salah":      {"X", "out", "ungu"},
		"nama kembar":      {"kopi", "out", "makan"}, // beda huruf besar tetap kembar
		"kembar bawaan":    {"MAKAN", "out", "makan"},
	} {
		if _, err := CreateCategory(ctx, db, args[0], args[1], args[2], ""); !isValidation(err, "") {
			t.Errorf("%s: harus ditolak, dapat %v", name, err)
		}
	}
	if _, err := CreateCategory(ctx, db, "Emoji panjang", "out", "makan", "123456789"); !isValidation(err, "emoji") {
		t.Errorf("emoji kepanjangan harus ditolak, dapat %v", err)
	}
	// Nama sama boleh beda arah
	kopiMasuk, err := CreateCategory(ctx, db, "Kopi", "in", "limau", "")
	if err != nil {
		t.Errorf("nama sama beda arah harus boleh: %v", err)
	}

	// Ubah nama dan warna, termasuk kategori bawaan
	if c, err := UpdateCategory(ctx, db, kopi.Key, "Ngopi", "langit", ""); err != nil || c.Label != "Ngopi" || c.Color != "langit" || c.Emoji != "" {
		t.Errorf("ubah = %+v %v", c, err)
	}
	if c, err := UpdateCategory(ctx, db, "makan", "Makan & Minum", "baja", ""); err != nil || c.Key != "makan" {
		t.Errorf("ubah bawaan = %+v %v", c, err)
	}
	if _, err := UpdateCategory(ctx, db, "makan", "Belanja", "baja", ""); !isValidation(err, "sudah ada") {
		t.Errorf("ubah jadi nama kembar = %v", err)
	}
	if _, err := UpdateCategory(ctx, db, "makan", "Makan", "ungu", ""); !isValidation(err, "warna") {
		t.Errorf("warna salah = %v", err)
	}
	if _, err := UpdateCategory(ctx, db, "tidak-ada", "X", "makan", ""); !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("ubah tak ada = %v", err)
	}

	// Hapus ditolak selama dipakai transaksi, lalu boleh setelah transaksinya hilang
	e, err := Create(ctx, db, Input{AmountIDR: 5000, Direction: "out", Category: kopi.Key, OccurredAt: at("2025-03-10T12:00:00+07:00")})
	if err != nil {
		t.Fatal(err)
	}
	if err := DeleteCategory(ctx, db, kopi.Key); !isValidation(err, "masih dipakai 1 transaksi") {
		t.Errorf("hapus yang dipakai = %v", err)
	}
	if err := Delete(ctx, db, e.ID); err != nil {
		t.Fatal(err)
	}
	if err := DeleteCategory(ctx, db, kopi.Key); err != nil {
		t.Errorf("hapus setelah bebas = %v", err)
	}
	if err := DeleteCategory(ctx, db, kopi.Key); !errors.Is(err, ErrCategoryNotFound) {
		t.Errorf("hapus dua kali = %v", err)
	}

	// Kategori bawaan boleh dihapus, tapi tidak yang terakhir untuk satu arah
	for _, key := range []string{"gaji", kopiMasuk.Key} { // masih tersisa lainnya-masuk
		if err := DeleteCategory(ctx, db, key); err != nil {
			t.Errorf("hapus %s = %v", key, err)
		}
	}
	if err := DeleteCategory(ctx, db, "lainnya-masuk"); !isValidation(err, "minimal satu") {
		t.Errorf("hapus kategori masuk terakhir = %v", err)
	}
}
