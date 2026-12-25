// Satu-satunya tempat yang memanggil API. Semua error dijadikan ApiError dengan pesan siap tampil.

export class ApiError extends Error {
  constructor(status, message) {
    super(message);
    this.status = status;
  }
}

let onUnauthorized = () => {};

// app.js memasang fungsi ini untuk membawa pengguna ke layar masuk saat sesi berakhir.
export function setUnauthorizedHandler(fn) {
  onUnauthorized = fn;
}

async function request(method, path, body) {
  let res;
  try {
    res = await fetch(path, {
      method,
      credentials: 'same-origin',
      headers: body === undefined ? {} : { 'Content-Type': 'application/json' },
      body: body === undefined ? undefined : JSON.stringify(body),
    });
  } catch {
    throw new ApiError(0, 'Tidak bisa terhubung ke server. Periksa koneksi, lalu coba lagi.');
  }
  const data = res.status === 204 ? null : await res.json().catch(() => null);
  if (res.ok) return data;
  if (res.status === 401 && path !== '/api/login') onUnauthorized();
  throw new ApiError(res.status, (data && data.error) || 'Terjadi kesalahan. Coba lagi.');
}

const q = (params) => {
  const s = new URLSearchParams(Object.entries(params).filter(([, v]) => v)).toString();
  return s ? '?' + s : '';
};

// cycle = "YYYY-MM-DD", tanggal mana pun di dalam siklus yang dimaksud. Kosong berarti siklus berjalan.
export const api = {
  login: (username, password) => request('POST', '/api/login', { username, password }),
  logout: () => request('POST', '/api/logout'),

  listExpenses: (cycle, category) => request('GET', '/api/expenses' + q({ cycle, category })),
  getExpense: (id) => request('GET', `/api/expenses/${id}`),
  createExpense: (body) => request('POST', '/api/expenses', body),
  updateExpense: (id, body) => request('PUT', `/api/expenses/${id}`, body),
  deleteExpense: (id) => request('DELETE', `/api/expenses/${id}`),

  summary: (cycle) => request('GET', '/api/summary' + q({ cycle })),
  daily: (days = 7) => request('GET', `/api/summary/daily?days=${days}`),
  weekly: (cycle) => request('GET', '/api/summary/weekly' + q({ cycle })),
  merchants: (cycle) => request('GET', '/api/summary/merchants' + q({ cycle })),

  getCategories: () => request('GET', '/api/categories'),
  createCategory: (body) => request('POST', '/api/categories', body),
  updateCategory: (key, body) => request('PUT', `/api/categories/${key}`, body),
  deleteCategory: (key) => request('DELETE', `/api/categories/${key}`),

  getSettings: () => request('GET', '/api/settings'),
  putSettings: (body) => request('PUT', '/api/settings', body),
};
