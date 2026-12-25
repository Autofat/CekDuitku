import { h, icon } from '../dom.js';
import { api } from '../api.js';
import { state, loadCategories } from '../state.js';
import {
  field, inputClass, labelClass, cardClass, btnPrimary, btnSecondary, segmented, toast,
  loadingBlock, errorState, PALETTES, PALETTE_NAMES, categoryIcon, categoriesFor, confirmDialog,
} from '../components.js';

const COLOR_NAMES = {
  makan: 'Oranye',
  tagihan: 'Biru',
  belanja: 'Kuning',
  transportasi: 'Hijau kebiruan',
  hiburan: 'Merah muda',
  lainnya: 'Abu-abu',
  hijau: 'Hijau',
  limau: 'Limau',
  terakota: 'Terakota',
  baja: 'Baja',
  langit: 'Langit',
};

const DIRECTIONS = [{ value: 'out', label: 'Keluar' }, { value: 'in', label: 'Masuk' }];
const SECTIONS = [{ direction: 'out', title: 'Pengeluaran' }, { direction: 'in', title: 'Pemasukan' }];
const EMPTY_HINT = 'Belum ada kategori. Tambahkan satu supaya bisa dipakai saat mencatat.';
const ICON_BTN = 'inline-flex size-11 shrink-0 items-center justify-center rounded-full border border-line-strong bg-card text-ink';
const DELETE_BTN = 'inline-flex size-11 shrink-0 items-center justify-center rounded-full border border-line-strong bg-card text-expense';

// Isi kotak pesan galat. Kosong msg berarti kotak dikosongkan.
function setAlert(box, msg) {
  box.replaceChildren();
  if (msg) {
    box.append(h('p', {
      role: 'alert',
      class: 'rounded-field border border-danger-line bg-danger-tint p-3 font-bold text-danger-ink',
    }, msg));
  }
}

// Pemilih warna. value dibaca lewat picker.value.
function colorPicker(initial) {
  let current = initial;
  const buttons = PALETTE_NAMES.map((name) => h('button', {
    type: 'button',
    'aria-label': COLOR_NAMES[name],
    onclick: () => { current = name; paint(); },
    class: 'flex size-11 items-center justify-center rounded-full',
  }));
  const paint = () => buttons.forEach((b, i) => {
    const name = PALETTE_NAMES[i];
    const on = name === current;
    b.setAttribute('aria-pressed', String(on));
    b.className = `flex size-11 items-center justify-center rounded-full ${PALETTES[name].solid} ${on ? 'ring-2 ring-brand ring-offset-2 ring-offset-card' : ''}`;
    b.replaceChildren();
    if (on) b.append(icon('check', 'size-5 text-ink'));
  });
  paint();
  return {
    el: h('div', { class: 'flex flex-col' },
      h('span', { class: labelClass }, 'Warna'),
      h('div', { class: 'flex flex-wrap gap-2', role: 'group', 'aria-label': 'Warna' }, buttons)),
    get value() { return current; },
  };
}

const EMOJI_IDEAS = ['🍜', '☕', '🚌', '🛍️', '🧾', '🎬', '🏠', '💊', '📚', '🎁', '💰', '🐾'];

// Kolom emoji + deretan saran. Keyboard emoji di HP juga bisa dipakai langsung. value dibaca lewat picker.value.
function emojiPicker(initial) {
  const input = h('input', {
    type: 'text', name: 'emoji', maxlength: '16', placeholder: 'Opsional', class: inputClass, value: initial,
    'aria-label': 'Emoji',
  });
  const ideas = EMOJI_IDEAS.map((e) => h('button', {
    type: 'button',
    class: 'size-11 rounded-full border border-line-strong bg-card text-xl',
    'aria-label': `Pakai ${e}`,
    onclick: () => { input.value = e; },
  }, e));
  return {
    el: h('div', { class: 'flex flex-col gap-2' },
      field('Emoji', input),
      h('div', { class: 'flex flex-wrap gap-2' }, ideas)),
    get value() { return input.value.trim(); },
  };
}

// Warna awal kategori baru: palet pertama yang belum dipakai; kalau semua terpakai, berurutan menurut jumlah kategori.
function defaultColor() {
  const used = new Set(state.categories.map((c) => c.color));
  const free = PALETTE_NAMES.find((n) => !used.has(n));
  return free || PALETTE_NAMES[state.categories.length % PALETTE_NAMES.length];
}

// Layar Kelola kategori. Mengisi root sendiri; daftar ada di state.categories.
export default async function render(root) {
  root.append(loadingBlock());
  if (!state.categories.length) {
    try {
      await loadCategories();
    } catch (err) {
      root.replaceChildren(errorState(err.message, () => { root.replaceChildren(); render(root); }));
      return;
    }
  }

  let openKey = null;      // key kategori yang formulir ubahnya terbuka
  let addOpen = false;     // formulir tambah terbuka
  let focusFirst = false;  // fokus ke input nama setelah render ulang

  const body = h('div', { class: 'flex flex-col gap-4' });

  // Render ulang seluruh daftar dan formulir di tempat.
  function draw() {
    const sections = SECTIONS.map(({ direction, title }) => {
      const list = categoriesFor(direction);
      return h('section', { class: `${cardClass} flex flex-col gap-2 p-4` },
        h('h2', { class: 'text-section font-extrabold' }, title),
        list.length
          ? h('ul', { class: 'flex flex-col gap-2' }, list.map(row))
          : h('p', { class: 'text-sm font-semibold text-ink-muted' }, EMPTY_HINT));
    });
    const tail = addOpen
      ? addForm()
      : h('button', {
        type: 'button',
        class: `${btnSecondary} self-start`,
        onclick: () => { addOpen = true; openKey = null; focusFirst = true; draw(); },
      }, icon('plus', 'size-5'), 'Tambah kategori');
    body.replaceChildren(...sections, tail);
    if (focusFirst) {
      body.querySelector('input[name="label"]')?.focus();
      focusFirst = false;
    }
  }

  function row(cat) {
    const open = openKey === cat.key;
    return h('li', { class: 'flex flex-col' },
      h('div', { class: 'flex min-h-14 items-center gap-3' },
        categoryIcon(cat.key),
        h('span', { class: 'min-w-0 flex-1 truncate font-bold' }, cat.label),
        h('button', {
          type: 'button',
          class: ICON_BTN,
          'aria-label': `Ubah ${cat.label}`,
          'aria-expanded': String(open),
          onclick: () => { openKey = cat.key; addOpen = false; focusFirst = true; draw(); },
        }, icon('edit', 'size-5')),
        h('button', {
          type: 'button',
          class: DELETE_BTN,
          'aria-label': `Hapus ${cat.label}`,
          onclick: () => removeCat(cat),
        }, icon('trash', 'size-5'))),
      open && editForm(cat));
  }

  function editForm(cat) {
    const nameInput = h('input', { type: 'text', name: 'label', maxlength: '30', class: inputClass, value: cat.label });
    const picker = colorPicker(cat.color);
    const emoji = emojiPicker(cat.emoji);
    const alertBox = h('div');
    const saveBtn = h('button', { type: 'submit', class: `${btnPrimary} flex-1` }, 'Simpan');
    const cancelBtn = h('button', {
      type: 'button',
      class: `${btnSecondary} flex-1`,
      onclick: () => { openKey = null; draw(); },
    }, 'Batal');

    return h('form', {
      class: 'mt-3 flex flex-col gap-4 border-t border-line pt-4',
      novalidate: true,
      onsubmit: async (e) => {
        e.preventDefault();
        const label = nameInput.value.trim();
        if (!label) {
          setAlert(alertBox, 'Isi nama kategori.');
          nameInput.focus();
          return;
        }
        setAlert(alertBox, '');
        saveBtn.disabled = true;
        try {
          await api.updateCategory(cat.key, { label, color: picker.value, emoji: emoji.value });
          await loadCategories();
          openKey = null;
          toast('Kategori disimpan');
          draw();
        } catch (err) {
          setAlert(alertBox, err.message);
          saveBtn.disabled = false;
        }
      },
    },
      field('Nama', nameInput),
      emoji.el,
      picker.el,
      alertBox,
      h('div', { class: 'flex gap-3' }, saveBtn, cancelBtn));
  }

  function addForm() {
    let direction = 'out';
    const nameInput = h('input', {
      type: 'text', name: 'label', maxlength: '30', placeholder: 'Nama kategori', class: inputClass,
    });
    const picker = colorPicker(defaultColor());
    const emoji = emojiPicker('');
    const dirControl = segmented({
      options: DIRECTIONS,
      value: direction,
      variant: 'direction',
      ariaLabel: 'Arah',
      onChange: (v) => { direction = v; },
    });
    const alertBox = h('div');
    const addBtn = h('button', { type: 'submit', class: `${btnPrimary} flex-1` }, 'Tambah');
    const cancelBtn = h('button', {
      type: 'button',
      class: `${btnSecondary} flex-1`,
      onclick: () => { addOpen = false; draw(); },
    }, 'Batal');

    return h('form', {
      class: `${cardClass} flex flex-col gap-4 p-4`,
      novalidate: true,
      onsubmit: async (e) => {
        e.preventDefault();
        const label = nameInput.value.trim();
        if (!label) {
          setAlert(alertBox, 'Isi nama kategori.');
          nameInput.focus();
          return;
        }
        setAlert(alertBox, '');
        addBtn.disabled = true;
        try {
          await api.createCategory({ label, direction, color: picker.value, emoji: emoji.value });
          await loadCategories();
          addOpen = false;
          toast('Kategori ditambah');
          draw();
        } catch (err) {
          setAlert(alertBox, err.message);
          addBtn.disabled = false;
        }
      },
    },
      field('Nama', nameInput),
      h('div', { class: 'flex flex-col' },
        h('span', { class: labelClass }, 'Arah'),
        dirControl),
      emoji.el,
      picker.el,
      alertBox,
      h('div', { class: 'flex gap-3' }, addBtn, cancelBtn));
  }

  async function removeCat(cat) {
    const ok = await confirmDialog({
      title: `Hapus kategori "${cat.label}"?`,
      text: 'Kategori yang masih dipakai transaksi tidak bisa dihapus.',
      confirmLabel: 'Hapus',
    });
    if (!ok) return;
    try {
      await api.deleteCategory(cat.key);
      await loadCategories();
      if (openKey === cat.key) openKey = null;
      toast('Kategori dihapus');
      draw();
    } catch (err) {
      toast(err.message, 'error');
    }
  }

  root.replaceChildren(h('div', { class: 'p-5' },
    h('div', { class: 'flex flex-col gap-4 md:max-w-xl' },
      h('div', { class: 'flex items-center gap-3' },
        h('a', { href: '#/pengaturan', class: ICON_BTN, 'aria-label': 'Kembali' }, icon('back', 'size-5')),
        h('h1', { class: 'text-title font-extrabold' }, 'Kategori')),
      h('p', { class: 'text-sm font-semibold text-ink-muted' },
        'Mengganti nama, emoji, atau warna tidak mengubah transaksi lama. Kategori yang masih dipakai tidak bisa dihapus.'),
      body)));
  draw();
}
