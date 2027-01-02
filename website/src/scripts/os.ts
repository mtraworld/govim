// The system the page shows keys and steps for. CSS hides the parts marked for
// another one, and "Primary" reads as that system's key.
export type Os = 'mac' | 'win' | 'linux';

const listeners: (() => void)[] = [];

export const os = () => document.documentElement.dataset.os as Os;
export const primary = () => (os() === 'mac' ? 'Cmd' : 'Ctrl');
export const onOs = (run: () => void) => listeners.push(run);

const menu = document.querySelector<HTMLSelectElement>('[data-os-menu]');
const picks = [...document.querySelectorAll<HTMLButtonElement>('[data-os-pick]')];

function show(next: Os) {
  document.documentElement.dataset.os = next;
  for (const b of picks) b.setAttribute('aria-pressed', String(b.dataset.osPick === next));
  if (menu) menu.value = next;
  for (const key of document.querySelectorAll('[data-primary]')) key.textContent = primary();
  for (const run of listeners) run();
}

// Every page remembers the choice.
function choose(next: Os) {
  try {
    localStorage.setItem('neru-os', next);
  } catch {}
  show(next);
}

for (const b of picks) b.addEventListener('click', () => choose(b.dataset.osPick as Os));
menu?.addEventListener('change', () => choose(menu.value as Os));
// Another tab of the site changed it.
addEventListener('storage', (event) => {
  if (event.key === 'neru-os' && event.newValue) show(event.newValue as Os);
});
show(os());
