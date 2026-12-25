import { h, icon } from '../dom.js';
import { api } from '../api.js';
import { cardClass, categoryIcon, categoryMeta, txRow, loadingBlock, emptyState, errorState, barChart, progressBar } from '../components.js';
import { rupiah, percent, cycleLabel, parseDate } from '../format.js';

const dayFmt = new Intl.DateTimeFormat('id-ID', { weekday: 'short', timeZone: 'Asia/Jakarta' });

async function load(root) {
  root.replaceChildren(loadingBlock());
  try {
    const [summary, daily, expenses] = await Promise.all([api.summary(), api.daily(7), api.listExpenses()]);
    root.replaceChildren(view(summary, daily, expenses));
  } catch (err) {
    root.replaceChildren(errorState(err.message, () => load(root)));
  }
}

export default async function render(root) {
  await load(root);
}

function view(summary, daily, expenses) {
  const cats = summary.by_category || [];
  const out = summary.out;
  const diff = summary.in - summary.out;

  const hero = h('section', { class: `hero-bg rounded-b-[40px] px-5 ${cats.length ? 'pb-16' : 'pb-8'} pt-5 text-ink` },
    h('div', { class: 'flex items-center justify-between' },
      h('div', { class: 'flex items-center gap-3' },
        h('span', { class: 'flex size-[46px] items-center justify-center rounded-2xl bg-tile' },
          h('img', { src: '/static/logo.svg', alt: '', class: 'h-7 w-auto' })),
        h('span', { class: 'text-title font-extrabold' }, 'Cek', h('span', { class: 'text-brand-text' }, 'Duitku'))),
      h('a', { href: '#/pengaturan', 'aria-label': 'Pengaturan', class: 'flex size-11 items-center justify-center rounded-full bg-tile text-on-brand' },
        icon('sliders', 'size-5'))),
    h('p', { class: 'mt-6 text-caption font-semibold text-ink-soft' }, cycleLabel(summary.cycle_start, summary.cycle_end)),
    h('p', { class: 'mt-2 text-section font-bold text-ink-soft' }, 'Total keluar'),
    h('p', { class: 'text-hero font-extrabold tabular-nums tracking-tight' }, rupiah(out)),
    h('div', { class: 'mt-3 flex flex-wrap gap-2' },
      h('span', { class: 'rounded-full bg-leaf-tint px-3 py-1 text-caption font-extrabold text-leaf-ink' },
        `Masuk +${rupiah(summary.in)}`),
      h('span', { class: `rounded-full px-3 py-1 text-caption font-extrabold ${diff < 0 ? 'bg-danger-tint text-danger-ink' : 'bg-card text-ink'}` },
        `Selisih ${diff < 0 ? '−' : '+'}${rupiah(Math.abs(diff))}`)));

  const catSection = cats.length ? h('section', { class: '-mt-12 px-5' },
    h('div', { class: 'grid grid-cols-2 gap-3 md:grid-cols-4' },
      cats.slice(0, 4).map((c) => catCard(c, out)))) : null;

  const chartSection = h('section', { class: 'flex flex-col gap-3' },
    h('h2', { class: 'text-section font-extrabold' }, 'Pengeluaran 7 hari terakhir'),
    h('div', { class: `${cardClass} p-4` },
      barChart({
        items: daily.map((d, i) => ({ label: dayFmt.format(parseDate(d.date)), value: d.total, highlight: i === daily.length - 1 })),
        ariaLabel: 'Pengeluaran 7 hari terakhir dalam rupiah',
      })));

  const recent = expenses.slice(0, 5);
  const txSection = h('section', { class: 'flex flex-col gap-3' },
    h('div', { class: 'flex items-center justify-between' },
      h('h2', { class: 'text-section font-extrabold' }, 'Transaksi terbaru'),
      h('a', { href: '#/transaksi', class: 'flex min-h-11 items-center text-sm font-extrabold text-brand-link' }, 'Lihat semua')),
    recent.length
      ? h('div', { class: 'flex flex-col gap-2' }, recent.map((e) => txRow(e, { showDay: true })))
      : emptyState({
        title: 'Belum ada transaksi',
        text: 'Catat pengeluaran atau pemasukan pertamamu.',
        action: { label: 'Catat transaksi', href: '#/catat' },
      }));

  const detail = cats.length ? h('section', { class: `${cardClass} hidden p-4 md:block` },
    h('h2', { class: 'mb-2 text-section font-extrabold' }, 'Rincian per kategori'),
    cats.map(({ category, total }) => {
      const meta = categoryMeta(category);
      const pct = percent(total, out);
      return h('div', { class: 'flex flex-col gap-2 py-2' },
        h('div', { class: 'flex items-center gap-3' },
          categoryIcon(category),
          h('span', { class: 'min-w-0 flex-1 font-bold' }, meta.label),
          h('span', { class: 'font-extrabold tabular-nums' }, rupiah(total)),
          h('span', { class: 'w-12 text-right text-caption font-semibold text-ink-muted' }, `${pct}%`)),
        progressBar(pct, meta.solid));
    })) : null;

  return h('div', { class: 'pb-6' },
    hero,
    catSection,
    h('div', { class: 'flex flex-col gap-5 px-5 pt-4' },
      h('div', { class: 'flex flex-col gap-5 md:grid md:grid-cols-2 md:gap-5' }, chartSection, txSection),
      detail));
}

function catCard({ category, total }, out) {
  const meta = categoryMeta(category);
  const pct = percent(total, out);
  return h('div', { class: 'flex flex-col gap-2 rounded-item border border-line bg-card p-3 shadow-float' },
    categoryIcon(category),
    h('p', { class: 'text-sm font-bold' }, meta.label),
    h('p', { class: 'text-section font-extrabold tabular-nums' }, rupiah(total)),
    h('p', { class: 'text-caption font-semibold text-ink-muted' }, `${pct}% dari pengeluaran`),
    progressBar(pct, meta.solid));
}
