// pref: "light" | "dark" | "system". Disimpan di server (settings) dan dicache di localStorage untuk theme-boot.js.

const media = matchMedia('(prefers-color-scheme: dark)');
let current = 'system';

function paint() {
  const dark = current === 'dark' || (current === 'system' && media.matches);
  document.documentElement.classList.toggle('dark', dark);
  document.querySelector('meta[name="theme-color"]').content = dark ? '#1A1612' : '#E97010';
}

export function applyTheme(pref) {
  current = pref;
  localStorage.setItem('theme', pref);
  paint();
}

media.addEventListener('change', paint);
