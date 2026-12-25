package expense

import "time"

// WIB tetap UTC+7 sepanjang tahun (Indonesia tanpa DST), jadi tidak butuh database zona waktu di server.
var WIB = time.FixedZone("WIB", 7*3600)

const DateLayout = "2006-01-02"

// CycleOf mengembalikan siklus [start, end) yang memuat t. startDay 1 sampai 28,
// sehingga tanggal mulai selalu ada di setiap bulan.
func CycleOf(t time.Time, startDay int) (start, end time.Time) {
	y, m, d := t.In(WIB).Date()
	if d < startDay {
		m-- // time.Date merapikan bulan 0 menjadi Desember tahun sebelumnya
	}
	start = time.Date(y, m, startDay, 0, 0, 0, 0, WIB)
	return start, start.AddDate(0, 1, 0)
}

// Midnight mengembalikan awal hari WIB dari t.
func Midnight(t time.Time) time.Time {
	y, m, d := t.In(WIB).Date()
	return time.Date(y, m, d, 0, 0, 0, 0, WIB)
}
