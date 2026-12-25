import { h } from '../dom.js';
import { cardClass, btnSecondary } from '../components.js';

// Tagihan dan Bagi gaji ada di rencana tahap 2 (Fase 5 dan 7). Layar ini jujur bahwa fiturnya belum ada.
export default async function render(root, { name }) {
  root.append(h('div', { class: 'p-5' },
    h('h1', { class: 'mb-4 text-title font-extrabold' }, name),
    h('div', { class: `${cardClass} flex flex-col items-start gap-3 p-5` },
      h('p', { class: 'text-section font-extrabold' }, 'Fitur ini belum tersedia'),
      h('p', { class: 'font-semibold text-ink-muted' }, `${name} dikerjakan setelah pencatatan transaksi berjalan.`),
      h('a', { href: '#/', class: btnSecondary }, 'Ke Beranda'))));
}
