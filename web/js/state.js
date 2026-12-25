import { api } from './api.js';

// Pengaturan hasil GET /api/settings; null berarti belum masuk atau belum dimuat.
// Layar pengaturan memperbarui nilai ini setelah menyimpan.
export const state = { settings: null };

export async function logout() {
  await api.logout().catch(() => {}); // sesi sudah berakhir pun tetap keluar
  state.settings = null;
  location.hash = '#/masuk';
}
