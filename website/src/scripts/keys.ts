// Neru's own scroll keys on this site, next to the f key in hint-jump.ts:
// j and k scroll, d and u go half a page, gg and G go to the ends. / opens
// the page's filter, or search.
import { keysOff, typing } from './hint-jump';

const still = matchMedia('(prefers-reduced-motion: reduce)').matches;
let way = 0;
let speed = 0;
let last = 0;
let frame = 0;
let goal: number | undefined;
let at = 0;
let g = 0;

// Scrolls for as long as the key is down, and comes to rest after it.
function roll(now: number) {
  if (document.documentElement.dataset.hints) return halt();
  const dt = Math.min((now - last) / 1000, 0.05);
  last = now;
  speed += (way * 1500 - speed) * Math.min(1, dt * 11);
  if (!way && Math.abs(speed) < 12) return void (speed = 0);
  scrollBy({ top: speed * dt, behavior: 'instant' });
  frame = requestAnimationFrame(roll);
}

// Goes half a page. Stops for labels and for a reader who scrolls meanwhile,
// which the browser's own smooth scroll does not. Safari reports a position a
// few pixels behind, so that cannot tell whether the reader scrolls.
function glide(now: number) {
  if (goal === undefined || document.documentElement.dataset.hints) return halt();
  const left = goal - at;
  // A frame can carry a time from before the key press.
  const dt = Math.max(now - last, 0) / 1000;
  at = Math.abs(left) < 1 ? goal : at + left * Math.min(1, dt * 12);
  last = now;
  scrollTo({ top: at, behavior: 'instant' });
  if (at === goal) return halt();
  frame = requestAnimationFrame(glide);
}

function page(n: number) {
  const top = (goal ?? scrollY) + (innerHeight * n) / 2;
  halt();
  if (still) return scrollTo({ top, behavior: 'instant' });
  goal = Math.min(Math.max(top, 0), document.documentElement.scrollHeight - innerHeight);
  at = scrollY;
  last = performance.now();
  frame = requestAnimationFrame(glide);
}

// Ends either at once.
function halt() {
  cancelAnimationFrame(frame);
  way = speed = 0;
  goal = undefined;
}

// Ends the half page only.
function rest() {
  if (goal !== undefined) halt();
}

function start(next: number) {
  if (still) return scrollBy({ top: next * 90, behavior: 'instant' });
  rest();
  const idle = !way && !speed;
  way = next;
  if (!idle) return;
  last = performance.now();
  frame = requestAnimationFrame(roll);
}

addEventListener('keydown', (event) => {
  if (!/^[du]$/.test(event.key)) rest();
  if (event.defaultPrevented || event.isComposing || event.metaKey || event.ctrlKey || event.altKey) return;
  if (keysOff() || typing(event.target) || document.documentElement.dataset.hints || document.querySelector('dialog[open]')) return;
  const twice = event.key === 'g' && event.timeStamp - g < 600;
  g = event.key === 'g' && !twice ? event.timeStamp : 0;
  if (event.key === 'G' || twice) halt();
  if (event.key === 'j') start(1);
  else if (event.key === 'k') start(-1);
  else if (event.key === 'd') page(1);
  else if (event.key === 'u') page(-1);
  else if (twice) scrollTo({ top: 0, behavior: 'instant' });
  else if (event.key === 'G') scrollTo({ top: document.documentElement.scrollHeight, behavior: 'instant' });
  else if (event.key === '/') {
    const filter = document.querySelector<HTMLInputElement>('[data-filter] input');
    if (filter) filter.focus();
    else document.querySelector<HTMLElement>('[data-palette-open]')?.click();
  } else return;
  event.preventDefault();
});
const stop = () => (way = 0);
addEventListener('keyup', (event) => {
  // J, when Shift went down in between.
  if (/^[jk]$/i.test(event.key)) stop();
});
addEventListener('blur', stop);
for (const type of ['wheel', 'touchstart', 'mousedown']) addEventListener(type, rest, { passive: true });
