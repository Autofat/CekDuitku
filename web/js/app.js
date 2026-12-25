// Router hash dan kerangka (navigasi). Setiap layar adalah modul di screens/ dengan
// `export default async function render(root, params)`: ia mengisi root sendiri (termasuk keadaan memuat,
// kosong, dan error) dan mengembalikan Promise saat selesai. params = { id } untuk route ber-id.

import { api, ApiError, setUnauthorizedHandler } from './api.js';
import { h, icon } from './dom.js';
import { errorState, loadingBlock, btnPrimary } from './components.js';
import { applyTheme } from './theme.js';
import { state, logout } from './state.js';

const routes = [
  { re: /^\/$/, nav: 'beranda', title: 'Beranda', load: () => import('./screens/home.js') },
  { re: /^\/masuk$/, shell: false, title: 'Masuk', load: () => import('./screens/login.js') },
  { re: /^\/transaksi$/, nav: 'transaksi', title: 'Transaksi', load: () => import('./screens/list.js') },
  { re: /^\/transaksi\/(\d+)$/, nav: 'transaksi', title: 'Detail transaksi', load: () => import('./screens/detail.js') },
  { re: /^\/catat$/, nav: 'catat', title: 'Catat', load: () => import('./screens/catat.js') },
  { re: /^\/catat\/(\d+)$/, nav: 'catat', title: 'Ubah transaksi', load: () => import('./screens/catat.js') },
  { re: /^\/analitik$/, nav: 'analitik', title: 'Analitik', load: () => import('./screens/analitik.js') },
  { re: /^\/tagihan$/, nav: 'tagihan', title: 'Tagihan', name: 'Tagihan', load: () => import('./screens/segera.js') },
  { re: /^\/gaji$/, nav: 'gaji', title: 'Bagi gaji', name: 'Bagi gaji', load: () => import('./screens/segera.js') },
  { re: /^\/pengaturan$/, nav: 'pengaturan', title: 'Pengaturan', load: () => import('./screens/settings.js') },
  { re: /^\/kategori$/, nav: 'pengaturan', title: 'Kategori', load: () => import('./screens/kategori.js') },
];

const app = document.getElementById('app');
const main = document.getElementById('main');
let navId = 0;

setUnauthorizedHandler(() => {
  state.settings = null;
  if (location.hash !== '#/masuk') location.hash = '#/masuk';
});

async function ensureSession() {
  if (state.settings) return;
  [state.settings, state.categories] = await Promise.all([api.getSettings(), api.getCategories()]);
  applyTheme(state.settings.theme);
}

async function route() {
  const path = location.hash.slice(1) || '/';
  let params = {};
  const r = routes.find((x) => {
    const m = x.re.exec(path);
    if (m) params = { id: m[1], name: x.name };
    return m;
  });
  const token = ++navId;
  app.dataset.shell = r && r.shell === false ? 'off' : 'on';
  main.replaceChildren(loadingBlock());
  paintNav(r && r.nav);
  document.title = (r ? r.title : 'Tidak ditemukan') + ' · CekDuitku';
  try {
    if (!r) {
      await ensureSession();
      main.replaceChildren(h('div', { class: 'p-5 text-center' },
        h('p', { class: 'mb-4 font-bold' }, 'Halaman tidak ditemukan.'),
        h('a', { href: '#/', class: btnPrimary }, 'Ke Beranda')));
      return;
    }
    if (r.shell !== false) await ensureSession();
    const mod = await r.load();
    if (token !== navId) return;
    main.replaceChildren();
    await mod.default(main, params);
  } catch (err) {
    if (token !== navId) return;
    if (err instanceof ApiError && err.status === 401) return; // handler sudah mengarahkan ke layar masuk
    main.replaceChildren(h('div', { class: 'p-5' }, errorState(err.message || 'Terjadi kesalahan.', route)));
  }
  if (token === navId) {
    window.scrollTo(0, 0);
    // Pindahkan fokus ke konten untuk pembaca layar, kecuali layar sudah memberi fokus sendiri (mis. nominal).
    if (!main.contains(document.activeElement)) main.focus({ preventScroll: true });
  }
}

// ---- Navigasi ----
const tab = 'flex h-14 min-w-11 flex-col items-center justify-center gap-0.5 rounded-item text-caption font-semibold text-ink-muted';
const tabOn = 'flex h-14 min-w-11 flex-col items-center justify-center gap-0.5 rounded-item bg-brand-tint text-caption font-extrabold text-ink';
const side = 'flex h-11 items-center gap-3 rounded-field px-3 text-sm font-bold text-ink-soft';
const sideOn = 'flex h-11 items-center gap-3 rounded-field bg-brand-tint px-3 text-sm font-extrabold text-ink';

const links = []; // { key, el, on, off }

function link(key, href, ico, label, base, active, extra) {
  const el = h('a', { href, class: base }, icon(ico), h('span', null, label), extra);
  links.push({ key, el, base, active });
  return el;
}

function paintNav(key) {
  for (const l of links) {
    const on = l.key === key;
    l.el.className = on ? l.active : l.base;
    if (on) l.el.setAttribute('aria-current', 'page');
    else l.el.removeAttribute('aria-current');
  }
}

function buildNav() {
  const bottom = document.getElementById('bottom-nav');
  const catat = h('a', {
    href: '#/catat', 'aria-label': 'Catat transaksi',
    class: 'mx-auto -mt-[30px] flex size-14 items-center justify-center rounded-full border-4 border-card bg-brand text-on-brand shadow-fab',
  }, icon('plus', 'size-6'));
  links.push({
    key: 'catat', el: catat,
    base: catat.className,
    active: catat.className + ' ring-4 ring-brand-tint',
  });
  bottom.append(h('div', { class: 'mx-auto grid max-w-lg grid-cols-5 items-end px-2 pb-1 pt-1' },
    link('beranda', '#/', 'home', 'Beranda', tab, tabOn),
    link('tagihan', '#/tagihan', 'bill', 'Tagihan', tab, tabOn),
    catat,
    link('analitik', '#/analitik', 'chart', 'Analitik', tab, tabOn),
    link('gaji', '#/gaji', 'split', 'Bagi gaji', tab, tabOn)));

  const soon = () => h('span', { class: 'ml-auto rounded-full bg-line px-2 py-0.5 text-caption font-extrabold text-ink-muted' }, 'Segera');
  document.getElementById('sidebar').append(
    h('a', { href: '#/', class: 'mb-6 flex items-center gap-2', 'aria-label': 'CekDuitku, ke Beranda' },
      h('img', { src: '/static/logo.svg', alt: '', class: 'h-8 w-auto' }),
      h('span', { class: 'text-xl font-extrabold' }, 'Cek', h('span', { class: 'text-brand-text' }, 'Duitku'))),
    h('a', { href: '#/catat', class: `${btnPrimary} mb-4` }, icon('plus'), 'Catat transaksi'),
    h('div', { class: 'flex flex-col gap-1' },
      link('beranda', '#/', 'home', 'Beranda', side, sideOn),
      link('transaksi', '#/transaksi', 'list', 'Transaksi', side, sideOn),
      link('analitik', '#/analitik', 'chart', 'Analitik', side, sideOn),
      link('tagihan', '#/tagihan', 'bill', 'Tagihan', side, sideOn, soon()),
      link('gaji', '#/gaji', 'split', 'Bagi gaji', side, sideOn, soon()),
      link('pengaturan', '#/pengaturan', 'sliders', 'Pengaturan', side, sideOn)),
    h('button', { type: 'button', class: `${side} mt-auto`, onclick: logout }, icon('logout'), 'Keluar'));
}

buildNav();
window.addEventListener('hashchange', route);
route();

if ('serviceWorker' in navigator) navigator.serviceWorker.register('/sw.js').catch(() => {});
