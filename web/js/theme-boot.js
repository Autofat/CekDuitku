// Dipasang di <head> tanpa defer supaya tema benar sebelum halaman tampil (tanpa kedip).
// Nilai di localStorage hanya cache; sumber kebenarannya setting "theme" di server.
(function () {
  var p = localStorage.getItem('theme') || 'system';
  if (p === 'dark' || (p === 'system' && matchMedia('(prefers-color-scheme: dark)').matches)) {
    document.documentElement.classList.add('dark');
  }
})();
