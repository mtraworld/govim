// The landing page's hint search: typing keeps the labels whose text matches,
// by a part of a word or by the initials of the words.
import { label } from './labels';

const root = document.querySelector<HTMLElement>('[data-search]')!;
const input = root.querySelector<HTMLInputElement>('input')!;
const stage = root.querySelector<HTMLElement>('[data-menu]')!;
const none = root.querySelector<HTMLElement>('[data-none]')!;
const items = [...stage.querySelectorAll<HTMLElement>('[data-t]')];

// Each letter starts the next word or follows the letter before it, so "sas"
// finds Save As.
function initials(words: string[], query: string): boolean {
  if (!query) return true;
  const [word, ...rest] = words;
  if (!word) return false;
  for (let n = 1; n <= query.length && word.startsWith(query.slice(0, n)); n++) {
    if (initials(rest, query.slice(n))) return true;
  }
  return false;
}

// Lower is better, and -1 is no match.
function rank(name: string, query: string): number {
  const n = name.toLowerCase();
  if (!query || n === query) return 0;
  if (n.startsWith(query)) return 1;
  const words = n.split(/\s+/);
  if (words.some((w) => w.startsWith(query))) return 2;
  if (words.some((_, i) => initials(words.slice(i), query))) return 3;
  return n.includes(query) ? 4 : -1;
}

function draw() {
  for (const tag of stage.querySelectorAll('.neru-hint')) tag.remove();
  const query = input.value.trim().toLowerCase();
  // data-latin is how Neru lets you type a name in another script.
  const ranks = items.map((el) => rank(el.dataset.latin ?? el.textContent!.trim(), query));
  const matches = items.filter((_, i) => ranks[i] >= 0);
  const best = query ? items[ranks.indexOf(Math.min(...ranks.filter((r) => r >= 0)))] : undefined;
  for (const el of items) {
    el.toggleAttribute('data-off', !matches.includes(el));
    el.toggleAttribute('data-best', el === best);
  }
  none.hidden = matches.length > 0;
  label(stage, stage, matches, 'asdfghjkl');
}

input.addEventListener('input', draw);
for (const b of root.querySelectorAll<HTMLElement>('[data-try]')) {
  b.addEventListener('click', () => {
    input.value = b.dataset.try!;
    draw();
  });
}
new ResizeObserver(draw).observe(stage);
input.addEventListener('keydown', (event) => {
  if (event.key !== 'Enter') return;
  const best = stage.querySelector<HTMLElement>('[data-best]');
  best?.animate([{ background: '#8fa2f0', color: '#0b0d1a' }, {}], 500);
});
document.fonts.ready.then(draw);
draw();
