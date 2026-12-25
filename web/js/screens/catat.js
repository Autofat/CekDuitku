import { h, icon } from '../dom.js';
import { api, ApiError } from '../api.js';
import {
  field, inputClass, labelClass, btnPrimary, categoryMeta, categoriesFor,
  loadingBlock, errorState, emptyState, toast, segmented,
} from '../components.js';
import { todayWIB, dateInputValue, occurredAtFor } from '../format.js';

const idNum = new Intl.NumberFormat('id-ID');
const DIRECTIONS = [{ value: 'out', label: 'Keluar' }, { value: 'in', label: 'Masuk' }];
const listFor = (dir) => categoriesFor(dir).map((c) => c.key);

// params.id kosong = tambah, ada = ubah.
export default async function render(root, params) {
  if (!params.id) {
    root.replaceChildren(shell('#/', 'Catat transaksi', form(null)));
    root.querySelector('input[inputmode="numeric"]').focus();
    return;
  }
  await loadEdit(root, params.id);
}

async function loadEdit(root, id) {
  root.replaceChildren(shell(`#/transaksi/${id}`, 'Ubah transaksi', loadingBlock()));
  let original;
  try {
    original = await api.getExpense(id);
  } catch (err) {
    const body = err instanceof ApiError && err.status === 404
      ? emptyState({ title: 'Transaksi tidak ditemukan', action: { label: 'Ke daftar transaksi', href: '#/transaksi' } })
      : errorState(err.message, () => loadEdit(root, id));
    root.replaceChildren(shell(`#/transaksi/${id}`, 'Ubah transaksi', body));
    return;
  }
  root.replaceChildren(shell(`#/transaksi/${id}`, 'Ubah transaksi', form(original, id)));
}

function shell(backHref, title, child) {
  return h('div', { class: 'p-5 md:max-w-xl' },
    h('div', { class: 'mb-4 flex items-center gap-3' },
      h('a', { href: backHref, class: 'inline-flex size-11 shrink-0 items-center justify-center rounded-full border border-line-strong bg-card text-ink', 'aria-label': 'Kembali' },
        icon('back', 'size-5')),
      h('h1', { class: 'text-title font-extrabold' }, title)),
    child);
}

function form(original, id) {
  const isEdit = Boolean(original);
  let direction = original ? original.direction : 'out';
  let category = original ? original.category : listFor('out')[0];
  if (!listFor(direction).includes(category)) category = listFor(direction)[0];

  // Nominal: hanya digit, tampilan ribuan. Nilai asli = angka dari digit.
  const amountInput = h('input', {
    type: 'text',
    inputmode: 'numeric',
    autocomplete: 'off',
    placeholder: '0',
    class: 'h-16 w-full rounded-field border border-line-strong bg-card pl-14 pr-4 text-stat font-extrabold tabular-nums text-ink placeholder:text-ink-muted',
  });
  amountInput.value = original ? idNum.format(original.amount_idr) : '';
  amountInput.addEventListener('input', () => {
    const digits = amountInput.value.replace(/\D/g, '').slice(0, 13);
    amountInput.value = digits ? idNum.format(Number(digits)) : '';
  });

  const catBox = h('div', { class: 'flex flex-wrap gap-2' });
  const paintCats = () => catBox.replaceChildren(...listFor(direction).map((c) => {
    const m = categoryMeta(c);
    const on = c === category;
    return h('button', {
      type: 'button',
      'aria-pressed': String(on),
      class: `h-11 rounded-full px-4 text-sm font-extrabold ${on ? `${m.tint} ${m.ink} ring-2 ring-brand` : 'border border-line-strong bg-card text-ink-soft'}`,
      onclick: () => { category = c; paintCats(); },
    }, m.emoji ? `${m.emoji} ${m.label}` : m.label);
  }));
  paintCats();

  const dirControl = segmented({
    options: DIRECTIONS,
    value: direction,
    variant: 'direction',
    ariaLabel: 'Arah transaksi',
    onChange: (v) => {
      direction = v;
      if (!listFor(v).includes(category)) category = listFor(v)[0];
      paintCats();
    },
  });

  const merchantInput = h('input', { type: 'text', maxlength: '100', placeholder: 'Nama toko atau tempat', class: inputClass });
  merchantInput.value = original?.merchant || '';

  const dateInput = h('input', { type: 'date', class: inputClass });
  dateInput.value = original ? dateInputValue(original.occurred_at) : todayWIB();

  const noteInput = h('textarea', {
    rows: '2',
    maxlength: '500',
    class: 'min-h-12 w-full rounded-field border border-line-strong bg-card px-4 py-3 font-bold text-ink placeholder:text-ink-muted',
  });
  noteInput.value = original?.note || '';

  const alertBox = h('p', {
    role: 'alert',
    hidden: true,
    class: 'rounded-field border border-danger-line bg-danger-tint p-3 font-bold text-danger-ink',
  });
  const showError = (msg) => {
    alertBox.textContent = msg;
    alertBox.hidden = !msg;
  };

  const saveBtn = h('button', { type: 'submit', class: `${btnPrimary} w-full` }, 'Simpan');

  async function onSubmit(e) {
    e.preventDefault();
    showError('');
    const amount = Number(amountInput.value.replace(/\D/g, ''));
    if (!(amount > 0)) {
      showError('Isi nominal lebih dari nol.');
      amountInput.focus();
      return;
    }
    if (!dateInput.value) {
      showError('Isi tanggal transaksi.');
      dateInput.focus();
      return;
    }
    const body = {
      amount_idr: amount,
      direction,
      category,
      merchant: merchantInput.value.trim(),
      note: noteInput.value.trim(),
      occurred_at: occurredAtFor(dateInput.value, original?.occurred_at),
    };
    saveBtn.disabled = true;
    saveBtn.textContent = 'Menyimpan…';
    try {
      if (isEdit) {
        await api.updateExpense(id, body);
        toast('Perubahan disimpan');
        location.hash = `#/transaksi/${id}`;
      } else {
        await api.createExpense(body);
        toast('Transaksi disimpan');
        location.hash = '#/';
      }
    } catch (err) {
      showError(err.message);
      saveBtn.disabled = false;
      saveBtn.textContent = 'Simpan';
    }
  }

  return h('form', { novalidate: true, class: 'flex flex-col gap-4', onsubmit: onSubmit },
    dirControl,
    field('Nominal',
      h('span', { class: 'relative block' },
        h('span', { class: 'pointer-events-none absolute inset-y-0 left-4 flex items-center text-section font-extrabold text-ink-muted', 'aria-hidden': 'true' }, 'Rp'),
        amountInput)),
    h('div', { role: 'group', 'aria-label': 'Kategori', class: 'flex flex-col' },
      h('span', { class: labelClass }, 'Kategori'),
      catBox),
    field('Merchant', merchantInput, 'Opsional'),
    field('Tanggal', dateInput),
    field('Catatan', noteInput, 'Opsional'),
    h('div', { class: 'sticky bottom-24 md:static flex flex-col gap-3 bg-bg' },
      alertBox,
      saveBtn));
}
