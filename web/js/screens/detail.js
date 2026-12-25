import { h, icon } from '../dom.js';
import { api, ApiError } from '../api.js';
import {
  cardClass, btnSecondary, btnDanger, categoryMeta, categoryIcon,
  loadingBlock, errorState, emptyState, toast, confirmDialog,
} from '../components.js';
import { rupiah, dateShort, timeHM } from '../format.js';

export default async function render(root, params) {
  await load(root, params.id);
}

async function load(root, id) {
  root.replaceChildren(shell(loadingBlock()));
  let e;
  try {
    e = await api.getExpense(id);
  } catch (err) {
    const body = err instanceof ApiError && err.status === 404
      ? emptyState({ title: 'Transaksi tidak ditemukan', action: { label: 'Ke daftar transaksi', href: '#/transaksi' } })
      : errorState(err.message, () => load(root, id));
    root.replaceChildren(shell(body));
    return;
  }
  root.replaceChildren(shell(detail(e)));
}

function shell(child) {
  return h('div', { class: 'p-5 md:max-w-xl' },
    h('div', { class: 'mb-4 flex items-center gap-3' },
      h('a', { href: '#/transaksi', class: 'inline-flex size-11 shrink-0 items-center justify-center rounded-full border border-line-strong bg-card text-ink', 'aria-label': 'Kembali' },
        icon('back', 'size-5')),
      h('h1', { class: 'text-title font-extrabold' }, 'Detail transaksi')),
    child);
}

function row(label, value) {
  return h('div', { class: 'flex items-start justify-between gap-4 p-4' },
    h('span', { class: 'shrink-0 text-caption font-semibold text-ink-muted' }, label),
    h('span', { class: 'min-w-0 text-right font-bold whitespace-pre-wrap break-words' }, value));
}

function detail(e) {
  const m = categoryMeta(e.category);
  const isOut = e.direction === 'out';

  const summary = h('div', { class: `${m.tint} ${m.ink} flex flex-col gap-3 rounded-card p-5` },
    h('div', { class: 'flex items-center gap-3' },
      // Ikon memakai warna tint yang sama dengan kartu, jadi diberi ubin kartu agar lingkarannya terlihat.
      h('span', { class: 'flex rounded-full bg-card p-0.5' }, categoryIcon(e.category, true)),
      h('p', { class: 'min-w-0 flex-1 truncate text-section font-extrabold' }, e.merchant || m.label)),
    h('p', { class: 'text-hero font-extrabold tabular-nums break-words' }, (isOut ? '−' : '+') + rupiah(e.amount_idr)),
    h('span', { class: 'self-start rounded-full bg-card px-3 py-1 text-caption font-extrabold' }, isOut ? 'Pengeluaran' : 'Pemasukan'));

  const rows = [
    row('Arah', isOut ? 'Keluar' : 'Masuk'),
    row('Kategori', m.label),
    row('Merchant', e.merchant || '—'),
    row('Tanggal', `${dateShort(e.occurred_at)} · ${timeHM(e.occurred_at)}`),
  ];
  if (e.note) rows.push(row('Catatan', e.note));
  rows.push(row('Dicatat', `${dateShort(e.created_at)} · ${timeHM(e.created_at)}`));

  const delBtn = h('button', {
    type: 'button',
    class: `${btnDanger} flex-1`,
    onclick: () => remove(delBtn, e.id),
  }, icon('trash', 'size-5'), 'Hapus');

  return h('div', { class: 'flex flex-col gap-4' },
    summary,
    h('div', { class: `${cardClass} divide-y divide-line` }, rows),
    h('div', { class: 'flex gap-3' },
      h('a', { href: `#/catat/${e.id}`, class: `${btnSecondary} flex-1` }, icon('edit', 'size-5'), 'Ubah'),
      delBtn));
}

async function remove(btn, id) {
  const ok = await confirmDialog({
    title: 'Hapus transaksi ini?',
    text: 'Transaksi tidak bisa dikembalikan.',
    confirmLabel: 'Hapus',
  });
  if (!ok) return;
  btn.disabled = true;
  try {
    await api.deleteExpense(id);
    toast('Transaksi dihapus');
    location.hash = '#/transaksi';
  } catch (err) {
    toast(err.message, 'error');
    btn.disabled = false;
  }
}
