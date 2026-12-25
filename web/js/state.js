import { api } from './api.js';

// settings: hasil GET /api/settings; categories: hasil GET /api/categories ([{key, label, direction, color}]).
// null atau kosong berarti belum masuk atau belum dimuat. Layar yang mengubahnya memperbarui nilai ini.
export const state = { settings: null, categories: [] };

export async function loadCategories() {
  state.categories = await api.getCategories();
}

export async function logout() {
  await api.logout().catch(() => {}); // sesi sudah berakhir pun tetap keluar
  state.settings = null;
  state.categories = [];
  location.hash = '#/masuk';
}
