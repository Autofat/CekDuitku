import { h } from '../dom.js';
import { api, ApiError } from '../api.js';
import { field, inputClass, btnPrimary } from '../components.js';

// Layar masuk. Router sudah menyembunyikan navigasi; layar ini hanya mengisi root.
export default async function render(root) {
  const username = h('input', {
    type: 'text', name: 'username', class: inputClass,
    autocomplete: 'username', autocapitalize: 'none', spellcheck: 'false',
    maxlength: '64', required: true,
  });
  const password = h('input', {
    type: 'password', name: 'password', class: inputClass,
    autocomplete: 'current-password', maxlength: '256', required: true,
  });
  const button = h('button', { type: 'submit', class: `${btnPrimary} w-full` }, 'Masuk');
  const form = h('form', { class: 'flex flex-col gap-4', novalidate: true, onsubmit: onSubmit },
    field('Username', username),
    field('Password', password),
    button);

  let alertEl = null;

  function clearError() {
    if (alertEl) alertEl.remove();
    alertEl = null;
  }

  function showError(message) {
    clearError();
    alertEl = h('div', {
      role: 'alert',
      class: 'rounded-field border border-danger-line bg-danger-tint p-3 font-bold text-danger-ink',
    }, message);
    form.insertBefore(alertEl, button);
  }

  async function onSubmit(e) {
    e.preventDefault();
    clearError();
    const u = username.value.trim();
    const p = password.value;
    if (!u || !p) {
      showError('Isi username dan password.');
      return;
    }
    button.disabled = true;
    button.textContent = 'Memeriksa…';
    try {
      await api.login(u, p);
      location.hash = '#/';
    } catch (err) {
      showError(err instanceof ApiError ? err.message : 'Terjadi kesalahan. Coba lagi.');
      button.disabled = false;
      button.textContent = 'Masuk';
      password.value = '';
      password.focus();
    }
  }

  root.append(h('div', { class: 'flex min-h-dvh items-center justify-center p-5' },
    h('div', { class: 'flex w-full max-w-90 flex-col gap-6' },
      h('div', { class: 'flex flex-col items-center gap-3' },
        h('span', { class: 'rounded-2xl border border-line bg-tile p-3' },
          h('img', { src: '/static/logo.svg', alt: '', class: 'h-10 w-auto' })),
        h('p', { class: 'text-title font-extrabold' },
          h('span', { class: 'text-ink' }, 'Cek'),
          h('span', { class: 'text-brand-text' }, 'Duitku'))),
      h('div', { class: 'flex flex-col gap-1' },
        h('h1', { class: 'text-title font-extrabold' }, 'Masuk'),
        h('p', { class: 'font-semibold text-ink-muted' }, 'Catatan keuangan pribadi.')),
      form)));

  requestAnimationFrame(() => username.focus());
}
