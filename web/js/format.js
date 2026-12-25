// Format angka dan tanggal sesuai DESIGN.md bagian 8. Semua tanggal ditampilkan dalam WIB.

const TZ = 'Asia/Jakarta';
const num = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 0 });
const dec1 = new Intl.NumberFormat('id-ID', { maximumFractionDigits: 1 });

// 5750000 -> "Rp 5.750.000"
export function rupiah(n) {
  return 'Rp ' + num.format(n);
}

// Hanya untuk ruang sempit (label grafik): 1700000 -> "1,7jt", 920000 -> "920rb", 800 -> "800"
export function shortNum(n) {
  if (n >= 1_000_000) return dec1.format(n / 1_000_000) + 'jt';
  if (n >= 1_000) return dec1.format(n / 1_000) + 'rb';
  return num.format(n);
}

// 1700000 -> "Rp 1,7jt"
export function rupiahShort(n) {
  return 'Rp ' + shortNum(n);
}

// "YYYY-MM-DD" (tanggal WIB) -> Date pada tengah malam WIB
export function parseDate(s) {
  return new Date(s + 'T00:00:00+07:00');
}

// Date atau string ISO -> "25 Des"
export function dateShort(d) {
  const date = typeof d === 'string' && d.length === 10 ? parseDate(d) : new Date(d);
  return new Intl.DateTimeFormat('id-ID', { day: 'numeric', month: 'short', timeZone: TZ }).format(date);
}

// ISO -> "15.10"
export function timeHM(iso) {
  return new Intl.DateTimeFormat('id-ID', { hour: '2-digit', minute: '2-digit', hour12: false, timeZone: TZ })
    .format(new Date(iso)).replace(':', '.');
}

// Hari WIB hari ini sebagai "YYYY-MM-DD"
export function todayWIB() {
  return dateInputValue(new Date());
}

// Date atau ISO -> "YYYY-MM-DD" di WIB, cocok untuk <input type="date">
export function dateInputValue(d) {
  return new Intl.DateTimeFormat('en-CA', { timeZone: TZ, year: 'numeric', month: '2-digit', day: '2-digit' }).format(new Date(d));
}

// "YYYY-MM-DD" -> ISO UTC untuk dikirim ke API. Hari ini memakai jam sekarang; hari lain jam 12.00 WIB.
// originalIso (opsional, saat mengubah transaksi): jika tanggalnya tidak berubah, jam aslinya dipertahankan.
export function occurredAtFor(dateStr, originalIso) {
  if (originalIso && dateInputValue(originalIso) === dateStr) return originalIso;
  if (dateStr === todayWIB()) return new Date().toISOString();
  return new Date(dateStr + 'T12:00:00+07:00').toISOString();
}

// ISO -> "Hari ini", "Kemarin", atau "25 Des"
export function dayLabel(iso) {
  const day = dateInputValue(iso);
  const today = todayWIB();
  if (day === today) return 'Hari ini';
  const yesterday = dateInputValue(new Date(parseDate(today).getTime() - 12 * 3600 * 1000));
  if (day === yesterday) return 'Kemarin';
  return dateShort(iso);
}

// ("2025-03-25", "2025-04-24") -> "Siklus 25 Mar – 24 Apr"; satu bulan penuh "Siklus 1 – 31 Des"
export function cycleLabel(start, end) {
  const s = parseDate(start), e = parseDate(end);
  const month = (d) => new Intl.DateTimeFormat('id-ID', { month: 'short', timeZone: TZ }).format(d);
  const dayNum = (d) => Number(dateInputValue(d).slice(8));
  if (month(s) === month(e)) return `Siklus ${dayNum(s)} – ${dayNum(e)} ${month(e)}`;
  return `Siklus ${dayNum(s)} ${month(s)} – ${dayNum(e)} ${month(e)}`;
}

// Persentase bulat, minimal 0
export function percent(part, total) {
  return total > 0 ? Math.round((part / total) * 100) : 0;
}
