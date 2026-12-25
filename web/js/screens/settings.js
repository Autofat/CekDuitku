import { h, icon } from '../dom.js';
import { api } from '../api.js';
import { state, logout } from '../state.js';
import { applyTheme } from '../theme.js';
import { field, inputClass, btnPrimary, btnSecondary, cardClass, segmented, toast, loadingBlock, errorState } from '../components.js';

const THEME_OPTIONS = [
  { value: 'light', label: 'Terang' },
  { value: 'dark', label: 'Gelap' },
  { value: 'system', label: 'Ikuti sistem' },
];

function alertBox(message) {
  return h('p', {
    role: 'alert',
    class: 'rounded-field border border-danger-line bg-danger-tint p-3 font-bold text-danger-ink',
  }, message);
}

// Layar Pengaturan. Mengisi root sendiri; memuat settings bila belum ada di state.
export default async function render(root) {
  root.append(loadingBlock());
  if (!state.settings) {
    try {
      state.settings = await api.getSettings();
    } catch (err) {
      root.replaceChildren(errorState(err.message, () => { root.replaceChildren(); render(root); }));
      return;
    }
  }
  const settings = state.settings;

  // ---- Siklus ----
  const cycleInput = h('input', {
    type: 'text', name: 'cycle_start_day', inputmode: 'numeric', maxlength: '2',
    class: inputClass, value: String(settings.cycle_start_day),
  });
  const cycleAlert = h('div');
  const cycleButton = h('button', { type: 'submit', class: btnPrimary }, 'Simpan');
  const cycleForm = h('form', { class: 'flex flex-col gap-3', novalidate: true, onsubmit: saveCycle },
    field('Tanggal mulai siklus', cycleInput,
      'Antara 1 dan 28. Contoh: 25 berarti siklus berjalan dari tanggal 25 sampai 24 bulan berikutnya.'),
    cycleAlert,
    cycleButton);

  async function saveCycle(e) {
    e.preventDefault();
    const raw = cycleInput.value.trim();
    const n = Number(raw);
    cycleAlert.replaceChildren();
    if (!/^\d+$/.test(raw) || n < 1 || n > 28) {
      cycleAlert.replaceChildren(alertBox('Isi angka antara 1 dan 28.'));
      return;
    }
    cycleButton.disabled = true;
    try {
      state.settings = await api.putSettings({ cycle_start_day: n });
      toast('Tanggal siklus disimpan');
    } catch (err) {
      toast(err.message, 'error');
    } finally {
      cycleButton.disabled = false;
    }
  }

  // ---- Tampilan ----
  // segmented menyimpan pilihannya sendiri, jadi saat gagal kontrol dibuat ulang dengan nilai lama.
  let themeControl;
  function makeThemeControl(value) {
    return segmented({
      options: THEME_OPTIONS,
      value,
      variant: 'time',
      ariaLabel: 'Tampilan',
      onChange: setTheme,
    });
  }

  async function setTheme(value) {
    const before = state.settings.theme;
    applyTheme(value);
    try {
      state.settings = await api.putSettings({ theme: value });
      toast('Tampilan disimpan');
    } catch (err) {
      applyTheme(before);
      const fresh = makeThemeControl(before);
      themeControl.replaceWith(fresh);
      themeControl = fresh;
      toast(err.message, 'error');
    }
  }
  themeControl = makeThemeControl(settings.theme);

  root.replaceChildren(h('div', { class: 'p-5' },
    h('div', { class: 'flex flex-col gap-4 md:max-w-xl' },
      h('h1', { class: 'mb-4 text-title font-extrabold' }, 'Pengaturan'),
      h('section', { class: `${cardClass} flex flex-col gap-4 p-4` },
        h('h2', { class: 'text-section font-extrabold' }, 'Siklus'),
        cycleForm),
      h('section', { class: `${cardClass} flex flex-col gap-4 p-4` },
        h('h2', { class: 'text-section font-extrabold' }, 'Tampilan'),
        themeControl),
      h('section', { class: `${cardClass} flex flex-col gap-3 p-4` },
        h('h2', { class: 'text-section font-extrabold' }, 'Kategori'),
        h('p', { class: 'text-sm font-semibold text-ink-muted' }, 'Tambah, ganti nama, atau ganti warna kategori pengeluaran dan pemasukan.'),
        h('a', { href: '#/kategori', class: `${btnSecondary} self-start` }, 'Kelola kategori')),
      h('section', { class: `${cardClass} flex flex-col gap-4 p-4` },
        h('h2', { class: 'text-section font-extrabold' }, 'Akun'),
        h('button', { type: 'button', class: `${btnSecondary} self-start`, onclick: () => logout() },
          icon('logout', 'size-5'),
          'Keluar')))));
}
