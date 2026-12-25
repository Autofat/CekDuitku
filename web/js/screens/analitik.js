import { h } from '../dom.js';
import { api } from '../api.js';
import { cardClass, segmented, barChart, progressBar, categoryIcon, categoryMeta, emptyState, errorState, loadingBlock } from '../components.js';
import { rupiah, dateShort, cycleLabel, todayWIB, parseDate, percent } from '../format.js';

const SECTION = 'text-section font-extrabold';
const CAPTION = 'text-caption font-semibold text-ink-muted';
const CHART_TITLE = {
  minggu: 'Pengeluaran per minggu',
  siklus: 'Pengeluaran 6 siklus terakhir',
  tahun: 'Pengeluaran 12 siklus terakhir',
};

// "YYYY-MM-DD" mundur n bulan, tanggal (hari) tetap. Di UTC supaya tidak terpengaruh zona lokal.
function monthsBack(str, n) {
  const d = new Date(str + 'T00:00:00Z');
  d.setUTCMonth(d.getUTCMonth() - n);
  return d.toISOString().slice(0, 10);
}

function monthName(str) {
  return new Intl.DateTimeFormat('id-ID', { month: 'short', timeZone: 'Asia/Jakarta' }).format(parseDate(str));
}

function emptyDetail() {
  return emptyState({
    title: 'Belum ada pengeluaran di siklus ini',
    text: 'Rinciannya muncul setelah ada transaksi keluar.',
    action: { label: 'Catat transaksi', href: '#/catat' },
  });
}

function detailRow(name, total, pct, fillClass, ikon) {
  return h('div', { class: `${cardClass} flex flex-col gap-2 p-3` },
    h('div', { class: 'flex items-center gap-3' },
      ikon,
      h('span', { class: 'min-w-0 flex-1 truncate text-sm font-bold' }, name),
      h('span', { class: 'shrink-0 text-sm font-extrabold tabular-nums' }, rupiah(total)),
      h('span', { class: 'w-11 shrink-0 text-right text-caption font-extrabold tabular-nums' }, `${pct}%`)),
    progressBar(pct, fillClass));
}

export default async function render(root) {
  const page = h('div', { class: 'flex flex-col gap-4 p-5 md:max-w-3xl' });
  root.append(page);

  const sums = new Map();   // cache summary per tanggal awal siklus (dipakai bersama grafik siklus dan tahun)
  const charts = {};        // cache data grafik per mode
  let current;              // summary siklus berjalan
  let weeklyData;           // hasil api.weekly() awal
  let merchantsP = null;    // api.merchants() diambil sekali
  let chartToken = 0;
  let detailToken = 0;

  const chartTitle = h('h2', { class: SECTION }, CHART_TITLE.minggu);
  const chartEl = h('div', { class: `${cardClass} p-4` });
  const detailEl = h('div', { class: 'flex flex-col gap-2' });

  function summaryAt(date) {
    if (!sums.has(date)) {
      const p = api.summary(date);
      sums.set(date, p);
      p.catch(() => sums.delete(date));
    }
    return sums.get(date);
  }

  async function chartItems(m) {
    if (m === 'minggu') {
      const today = todayWIB();
      return weeklyData.map((w, i) => ({
        label: `M${i + 1}`,
        value: w.total,
        highlight: today >= w.start && today <= w.end,
      }));
    }
    // Urutan lama ke baru; batang terakhir adalah siklus berjalan.
    const n = m === 'tahun' ? 12 : 6;
    const dates = Array.from({ length: n }, (_, k) => monthsBack(current.cycle_start, n - 1 - k));
    const list = await Promise.all(dates.map((d) => summaryAt(d)));
    return list.map((s, k) => ({
      label: m === 'tahun' ? monthName(s.cycle_start) : dateShort(s.cycle_start),
      value: s.out,
      highlight: k === n - 1,
    }));
  }

  async function showChart(m) {
    const my = ++chartToken;
    chartTitle.textContent = CHART_TITLE[m];
    if (charts[m]) return paintChart(m, charts[m]);
    chartEl.replaceChildren(loadingBlock());
    try {
      const items = await chartItems(m);
      charts[m] = items;
      if (my === chartToken) paintChart(m, items);
    } catch (err) {
      if (my === chartToken) {
        chartEl.replaceChildren(errorState(err.message, () => showChart(m)));
      }
    }
  }

  function paintChart(m, items) {
    chartEl.replaceChildren(barChart({ items, ariaLabel: CHART_TITLE[m] }));
  }

  function paintCategories() {
    if (!current.by_category.length) return detailEl.replaceChildren(emptyDetail());
    detailEl.replaceChildren(...current.by_category.map((c) => {
      const meta = categoryMeta(c.category);
      return detailRow(meta.label, c.total, percent(c.total, current.out), meta.solid, categoryIcon(c.category));
    }));
  }

  async function showDetail(m) {
    const my = ++detailToken;
    if (m === 'kategori') return paintCategories();
    detailEl.replaceChildren(loadingBlock());
    if (!merchantsP) {
      merchantsP = api.merchants();
      merchantsP.catch(() => { merchantsP = null; });
    }
    try {
      const list = await merchantsP;
      if (my !== detailToken) return;
      if (!list.length) return detailEl.replaceChildren(emptyDetail());
      detailEl.replaceChildren(...list.map((x) =>
        detailRow(x.merchant || '(tanpa nama)', x.total, percent(x.total, current.out), 'bg-brand-soft', null)));
    } catch (err) {
      if (my === detailToken) {
        detailEl.replaceChildren(errorState(err.message, () => showDetail('merchant')));
      }
    }
  }

  function build() {
    page.replaceChildren(
      h('h1', { class: 'text-title font-extrabold' }, 'Analitik'),
      h('div', { class: 'flex flex-col gap-3' },
        chartTitle,
        segmented({
          options: [
            { value: 'minggu', label: 'Minggu' },
            { value: 'siklus', label: 'Siklus' },
            { value: 'tahun', label: 'Tahun' },
          ],
          value: 'minggu',
          variant: 'time',
          ariaLabel: 'Rentang grafik',
          onChange: showChart,
        }),
        chartEl),
      h('div', { class: 'flex flex-col gap-3' },
        h('div', { class: 'flex flex-col gap-1' },
          h('h2', { class: SECTION }, 'Rincian siklus ini'),
          h('p', { class: CAPTION }, cycleLabel(current.cycle_start, current.cycle_end))),
        segmented({
          options: [
            { value: 'kategori', label: 'Kategori' },
            { value: 'merchant', label: 'Merchant' },
          ],
          value: 'kategori',
          variant: 'time',
          ariaLabel: 'Jenis rincian',
          onChange: showDetail,
        }),
        detailEl));
    showChart('minggu');
    showDetail('kategori');
  }

  async function load() {
    page.replaceChildren(loadingBlock());
    try {
      const [s, w] = await Promise.all([api.summary(), api.weekly()]);
      current = s;
      weeklyData = w;
      sums.set(s.cycle_start, Promise.resolve(s));
      build();
    } catch (err) {
      page.replaceChildren(errorState(err.message, load));
    }
  }

  load();
}
