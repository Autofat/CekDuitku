import { h, icon } from '../dom.js';
import { api } from '../api.js';
import { state } from '../state.js';
import { cardClass, btnSecondary, categoryMeta, txRow, loadingBlock, emptyState, errorState } from '../components.js';
import { rupiah, cycleLabel, dateInputValue, dayLabel, todayWIB } from '../format.js';

const NAV_BTN = 'inline-flex size-11 shrink-0 items-center justify-center rounded-item border border-line-strong bg-card text-ink';
const PILL = 'h-11 shrink-0 rounded-full px-4 text-sm font-extrabold';
const PILL_ON = 'bg-brand-tint text-brand-ink';
const PILL_OFF = 'bg-card border border-line-strong text-ink-soft';

// "YYYY-MM-DD" ditambah n hari. Dihitung di UTC supaya tidak terpengaruh zona lokal.
function addDays(str, n) {
  const d = new Date(str + 'T00:00:00Z');
  d.setUTCDate(d.getUTCDate() + n);
  return d.toISOString().slice(0, 10);
}

function statBox(label, text, cls) {
  return h('div', { class: `${cardClass} flex flex-col gap-1 p-3` },
    h('span', { class: 'text-caption font-semibold text-ink-muted' }, label),
    h('span', { class: `text-section font-extrabold tabular-nums ${cls}` }, text));
}

export default async function render(root) {
  let cycle; // undefined = siklus berjalan
  let category = '';
  let token = 0; // membuang respons yang sudah tidak relevan

  const title = h('h1', { class: 'text-title font-extrabold' }, 'Transaksi');
  const nav = h('div', { class: 'flex items-center gap-2' });
  const totals = h('div', { class: 'grid grid-cols-2 gap-3' });
  const list = h('div', { class: 'flex flex-col gap-4' });

  // Semua kategori dari server. Kategori pemasukan diberi keterangan karena namanya bisa sama dengan pengeluaran.
  const CATS = ['', ...state.categories.map((c) => c.key)];
  const pillLabel = (c) => {
    if (!c) return 'Semua';
    const cat = state.categories.find((x) => x.key === c);
    const name = cat.direction === 'in' ? `${cat.label} (masuk)` : cat.label;
    return cat.emoji ? `${cat.emoji} ${name}` : name;
  };
  const pills = CATS.map((c) => h('button', {
    type: 'button',
    onclick: () => {
      if (category === c) return;
      category = c;
      paintPills();
      load();
    },
  }, pillLabel(c)));
  const pillRow = h('div', { class: 'flex gap-2 overflow-x-auto pb-1', role: 'group', 'aria-label': 'Filter kategori' }, pills);

  function paintPills() {
    pills.forEach((b, i) => {
      const on = CATS[i] === category;
      b.setAttribute('aria-pressed', String(on));
      b.className = `${PILL} ${on ? PILL_ON : PILL_OFF}`;
    });
  }

  function paintNav(s) {
    const today = todayWIB();
    const inCurrent = s.cycle_end >= today && s.cycle_start <= today;
    nav.replaceChildren(
      h('button', {
        type: 'button',
        class: NAV_BTN,
        'aria-label': 'Siklus sebelumnya',
        onclick: () => { cycle = addDays(s.cycle_start, -1); load(); },
      }, icon('back', 'size-5')),
      h('p', { class: 'min-w-0 flex-1 text-center text-section font-extrabold' }, cycleLabel(s.cycle_start, s.cycle_end)),
      h('button', {
        type: 'button',
        class: inCurrent ? `${NAV_BTN} opacity-40` : NAV_BTN,
        disabled: inCurrent,
        'aria-label': 'Siklus berikutnya',
        onclick: () => { cycle = addDays(s.cycle_end, 1); load(); },
      }, icon('back', 'size-5 rotate-180')));
  }

  function paintTotals(s) {
    totals.replaceChildren(
      statBox('Masuk', '+' + rupiah(s.in), 'text-leaf-ink'),
      statBox('Keluar', '\u2212' + rupiah(s.out), 'text-expense'));
  }

  function paintList(expenses) {
    if (!expenses.length) {
      if (category) {
        list.replaceChildren(h('div', { class: 'flex flex-col gap-3' },
          emptyState({ title: `Tidak ada transaksi ${categoryMeta(category).label}` }),
          h('button', {
            type: 'button',
            class: btnSecondary,
            onclick: () => { category = ''; paintPills(); load(); },
          }, 'Tampilkan semua')));
      } else {
        list.replaceChildren(emptyState({
          title: 'Belum ada transaksi di siklus ini',
          text: 'Catat pengeluaran atau pemasukan untuk melihatnya di sini.',
          action: { label: 'Catat transaksi', href: '#/catat' },
        }));
      }
      return;
    }
    // Data sudah terbaru dulu, jadi cukup kelompokkan per hari sambil menjaga urutan.
    const groups = new Map();
    for (const e of expenses) {
      const key = dateInputValue(e.occurred_at);
      if (!groups.has(key)) groups.set(key, []);
      groups.get(key).push(e);
    }
    list.replaceChildren(...[...groups.values()].map((items) =>
      h('section', { class: 'flex flex-col gap-2' },
        h('h2', { class: 'text-caption font-extrabold text-ink-muted' }, dayLabel(items[0].occurred_at)),
        items.map((e) => txRow(e)))));
  }

  async function load() {
    const my = ++token;
    list.replaceChildren(loadingBlock());
    try {
      const [s, expenses] = await Promise.all([api.summary(cycle), api.listExpenses(cycle, category)]);
      if (my !== token) return;
      paintNav(s);
      paintTotals(s);
      paintList(expenses);
    } catch (err) {
      if (my !== token) return;
      nav.replaceChildren();
      totals.replaceChildren();
      list.replaceChildren(errorState(err.message, load));
    }
  }

  paintPills();
  root.append(h('div', { class: 'flex flex-col gap-4 p-5 md:max-w-3xl' },
    title, nav, totals, pillRow, list));
  load();
}
