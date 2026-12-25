// Komponen bersama. Semua nama class Tailwind ditulis utuh (jangan disusun dari potongan string),
// kalau tidak, CLI Tailwind tidak melihatnya dan stylenya tidak ikut ter-build.

import { h, icon } from './dom.js';
import { state } from './state.js';
import { rupiah, rupiahShort, shortNum, timeHM, dayLabel } from './format.js';

// ---- Class bersama ----
export const btnPrimary = 'inline-flex h-13 items-center justify-center gap-2 rounded-item bg-brand px-5 font-extrabold text-on-brand disabled:opacity-60';
export const btnSecondary = 'inline-flex h-13 items-center justify-center gap-2 rounded-item border border-line-strong bg-card px-5 font-extrabold text-ink disabled:opacity-60';
export const btnDanger = 'inline-flex h-13 items-center justify-center gap-2 rounded-item border border-danger-line bg-card px-5 font-extrabold text-expense disabled:opacity-60';
export const inputClass = 'h-12 w-full rounded-field border border-line-strong bg-card px-4 font-bold text-ink placeholder:text-ink-muted';
export const labelClass = 'mb-1.5 block text-caption font-extrabold text-ink-muted';
export const cardClass = 'rounded-item border border-line bg-card';

// Label di atas input (selalu terlihat). control = elemen input/select/textarea.
export function field(labelText, control, hint) {
  return h('label', { class: 'block' },
    h('span', { class: labelClass }, labelText),
    control,
    hint && h('span', { class: 'mt-1.5 block text-caption font-semibold text-ink-muted' }, hint));
}

// ---- Kategori ----
// Daftar kategori datang dari server (state.categories); di sini hanya pemetaan nama palet ke class.
// Nama palet sama dengan yang diterima API (makan, tagihan, ..., langit) dan dengan token di input.css.
export const PALETTES = {
  makan: { solid: 'bg-cat-makan', tint: 'bg-cat-makan-tint', ink: 'text-cat-makan-ink' },
  tagihan: { solid: 'bg-cat-tagihan', tint: 'bg-cat-tagihan-tint', ink: 'text-cat-tagihan-ink' },
  belanja: { solid: 'bg-cat-belanja', tint: 'bg-cat-belanja-tint', ink: 'text-cat-belanja-ink' },
  transportasi: { solid: 'bg-cat-transportasi', tint: 'bg-cat-transportasi-tint', ink: 'text-cat-transportasi-ink' },
  hiburan: { solid: 'bg-cat-hiburan', tint: 'bg-cat-hiburan-tint', ink: 'text-cat-hiburan-ink' },
  lainnya: { solid: 'bg-cat-lainnya', tint: 'bg-cat-lainnya-tint', ink: 'text-cat-lainnya-ink' },
  hijau: { solid: 'bg-cat-hijau', tint: 'bg-cat-hijau-tint', ink: 'text-cat-hijau-ink' },
  limau: { solid: 'bg-cat-limau', tint: 'bg-cat-limau-tint', ink: 'text-cat-limau-ink' },
  terakota: { solid: 'bg-cat-terakota', tint: 'bg-cat-terakota-tint', ink: 'text-cat-terakota-ink' },
  baja: { solid: 'bg-cat-baja', tint: 'bg-cat-baja-tint', ink: 'text-cat-baja-ink' },
  langit: { solid: 'bg-cat-langit', tint: 'bg-cat-langit-tint', ink: 'text-cat-langit-ink' },
};
export const PALETTE_NAMES = Object.keys(PALETTES);

// Kategori untuk satu arah ('out' atau 'in'), sesuai urutan dari server.
export function categoriesFor(direction) {
  return state.categories.filter((c) => c.direction === direction);
}

// key kategori -> { label, emoji, solid, tint, ink }
export function categoryMeta(key) {
  const c = state.categories.find((x) => x.key === key);
  return { label: c ? c.label : key, emoji: c ? c.emoji : '', ...(PALETTES[c && c.color] || PALETTES.lainnya) };
}

// Lingkaran berisi emoji kategori, atau huruf pertama kalau tanpa emoji. big = 44px, default 36px.
export function categoryIcon(cat, big = false) {
  const m = categoryMeta(cat);
  const size = big ? 'size-11' : 'size-9';
  return h('span', { class: `${size} ${m.tint} ${m.ink} flex shrink-0 items-center justify-center rounded-full ${m.emoji ? 'text-base' : 'text-caption font-extrabold'}`, 'aria-hidden': 'true' },
    m.emoji || m.label[0]);
}

// ---- Daftar transaksi ----
// Baris yang bisa diklik menuju detail. showDay: tampilkan "Hari ini / Kemarin / 25 Des" sebelum jam.
export function txRow(e, { showDay = false } = {}) {
  const m = categoryMeta(e.category);
  const isOut = e.direction === 'out';
  const when = (showDay ? dayLabel(e.occurred_at) + ' · ' : '') + timeHM(e.occurred_at);
  return h('a', { href: `#/transaksi/${e.id}`, class: `${cardClass} flex min-h-14 items-center gap-3 p-3` },
    categoryIcon(e.category),
    h('span', { class: 'min-w-0 flex-1' },
      h('span', { class: 'block truncate text-[15px] font-bold' }, e.merchant || m.label),
      h('span', { class: 'block truncate text-caption font-semibold text-ink-muted' }, `${m.label} · ${when}`)),
    h('span', { class: `shrink-0 text-[15px] font-extrabold tabular-nums ${isOut ? 'text-expense' : 'text-leaf-ink'}` },
      (isOut ? '−' : '+') + rupiah(e.amount_idr)));
}

// ---- Keadaan layar ----
export function loadingBlock(text = 'Memuat…') {
  return h('div', { class: 'p-8 text-center font-semibold text-ink-muted', role: 'status' }, text);
}

// action: { label, href } — petunjuk langkah pertama
export function emptyState({ title, text, action }) {
  return h('div', { class: `${cardClass} flex flex-col items-center gap-2 p-6 text-center` },
    h('p', { class: 'text-section font-extrabold' }, title),
    text && h('p', { class: 'text-sm font-semibold text-ink-muted' }, text),
    action && h('a', { href: action.href, class: `${btnPrimary} mt-2` }, action.label));
}

export function errorState(message, onRetry) {
  return h('div', { class: 'flex flex-col items-center gap-3 rounded-item border border-danger-line bg-danger-tint p-5 text-center text-danger-ink', role: 'alert' },
    icon('warning', 'size-6'),
    h('p', { class: 'font-bold' }, message),
    onRetry && h('button', { type: 'button', class: btnSecondary, onclick: onRetry }, 'Coba lagi'));
}

// ---- Umpan balik ----
// kind: 'ok' | 'error'
export function toast(message, kind = 'ok') {
  const box = document.getElementById('toasts');
  const cls = kind === 'error'
    ? 'border border-danger-line bg-danger-tint text-danger-ink'
    : 'bg-ink text-bg';
  const el = h('div', { class: `pointer-events-auto flex max-w-sm items-center gap-2 rounded-item px-4 py-3 text-sm font-bold shadow-float ${cls}` },
    icon(kind === 'error' ? 'warning' : 'check', 'size-5 shrink-0'), message);
  box.append(el);
  setTimeout(() => el.remove(), 4000);
}

// Resolve true jika dikonfirmasi. Dipakai sebelum aksi yang merusak (hapus).
export function confirmDialog({ title, text, confirmLabel = 'Hapus' }) {
  return new Promise((resolve) => {
    const dialog = h('dialog', { class: 'm-auto w-[calc(100%-40px)] max-w-sm rounded-card border border-line bg-card p-5' },
      h('form', { method: 'dialog', class: 'flex flex-col gap-4' },
        h('h2', { class: 'text-section font-extrabold' }, title),
        text && h('p', { class: 'text-sm font-semibold text-ink-soft' }, text),
        h('div', { class: 'flex gap-3' },
          h('button', { value: 'cancel', class: `${btnSecondary} flex-1` }, 'Batal'),
          h('button', { value: 'ok', class: `${btnDanger} flex-1` }, confirmLabel))));
    dialog.addEventListener('close', () => {
      resolve(dialog.returnValue === 'ok');
      dialog.remove();
    });
    document.body.append(dialog);
    dialog.showModal();
  });
}

// ---- Kontrol ----
// Segmen pilihan. variant 'time' (aktif putih) atau 'direction' (aktif brand-tint).
export function segmented({ options, value, onChange, variant = 'time', ariaLabel }) {
  const active = variant === 'direction' ? 'bg-brand-tint text-brand-ink' : 'bg-card text-ink shadow-seg';
  const buttons = options.map((o) => h('button', {
    type: 'button',
    class: 'h-11 flex-1 rounded-field text-sm font-extrabold text-ink-soft',
    onclick: () => { value = o.value; paint(); onChange(o.value); },
  }, o.label));
  const paint = () => buttons.forEach((b, i) => {
    const on = options[i].value === value;
    b.setAttribute('aria-pressed', String(on));
    b.className = `h-11 flex-1 rounded-field text-sm font-extrabold ${on ? active : 'text-ink-soft'}`;
  });
  paint();
  return h('div', { class: 'flex gap-1 rounded-item bg-line p-[5px]', role: 'group', 'aria-label': ariaLabel }, buttons);
}

// ---- Grafik dan bar ----
// items: [{ label, value, highlight? }]. Batang dari div, tinggi proporsional terhadap nilai terbesar.
// Nilai ditulis sebagai teks di atas batang, jadi grafik tetap terbaca tanpa melihat batangnya.
export function barChart({ items, ariaLabel }) {
  const max = Math.max(...items.map((i) => i.value), 1);
  const cols = items.map((i) => {
    const bar = h('div', { class: `w-full rounded-t-xl ${i.highlight ? 'bg-brand' : 'bg-brand-soft'}` });
    bar.style.height = Math.max(4, Math.round((i.value / max) * 112)) + 'px';
    const col = items.length > 7 ? 'min-w-10' : 'min-w-0';
    return h('div', { class: `flex ${col} flex-1 flex-col items-center justify-end gap-1` },
      h('span', { class: 'text-caption font-extrabold tabular-nums' }, i.value > 0 ? shortNum(i.value) : '–'),
      bar,
      h('span', { class: `text-caption ${i.highlight ? 'font-extrabold text-ink' : 'font-semibold text-ink-muted'}` }, i.label));
  });
  // Lebih dari 7 batang (mis. 12 siklus) menggulir ke samping, bukan memadatkan label.
  return h('div', { class: 'flex h-44 items-end gap-2 overflow-x-auto', role: 'group', 'aria-label': ariaLabel }, cols);
}

// Trek tipis dengan isian berwarna. fillClass contoh: 'bg-cat-makan' (ambil dari categoryMeta(c).solid).
export function progressBar(pct, fillClass) {
  const fill = h('div', { class: `h-full rounded-full ${fillClass}` });
  fill.style.width = Math.min(100, Math.max(0, pct)) + '%';
  return h('div', { class: 'h-2.5 overflow-hidden rounded-full bg-track', 'aria-hidden': 'true' }, fill);
}

export { rupiah, rupiahShort };
