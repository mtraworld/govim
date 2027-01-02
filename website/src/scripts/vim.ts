// The landing page's vim demo: a small part of vim's keys over real text.
import { noKeyboard, Player } from './player';

type Char = { el: HTMLElement; ch: string };

const root = document.querySelector<HTMLElement>('[data-vim]')!;
const part = (name: string) => root.querySelector<HTMLElement>(`[data-${name}]`)!;
const paragraphs = [...root.querySelectorAll<HTMLElement>('[data-text]')];

// Every character in an element of its own, words kept whole on a line.
const chars: Char[] = [];
for (const p of paragraphs) {
  const text = p.textContent!;
  p.replaceChildren();
  for (const run of `${text} `.match(/\S+|\s/g)!) {
    const word = document.createElement('span');
    word.className = 'word';
    for (const ch of run) {
      const el = document.createElement('span');
      el.textContent = ch;
      word.append(el);
      chars.push({ el, ch });
    }
    p.append(run === ' ' ? word.firstChild! : word);
  }
}
const text = chars.map((c) => c.ch).join('');

let at = 0;
let anchor: number | null = null; // where the selection starts
let pending = ''; // g or f, waiting for its next key
let search: string | null = null; // the pattern while it is typed
let pattern = '';
let note = '';
let off = false;
let used = false;

const kind = (i: number) => (/\s/.test(text[i]) ? 0 : /[\w']/.test(text[i]) ? 1 : 2);
const end = text.trimEnd().length - 1;
const clamp = (i: number) => Math.min(Math.max(i, 0), end);

function hits(): number[] {
  const found: number[] = [];
  if (!pattern) return found;
  const low = text.toLowerCase();
  for (let i = low.indexOf(pattern.toLowerCase()); i >= 0; i = low.indexOf(pattern.toLowerCase(), i + 1)) found.push(i);
  return found;
}

function nextWord(i: number): number {
  const k = kind(i);
  while (i < end && k && kind(i) === k) i++;
  while (i < end && !kind(i)) i++;
  return i;
}

function wordEnd(i: number): number {
  i++;
  while (i < end && !kind(i)) i++;
  while (i < end && kind(i + 1) === kind(i)) i++;
  return i;
}

function wordStart(i: number): number {
  i--;
  while (i > 0 && !kind(i)) i--;
  while (i > 0 && kind(i - 1) === kind(i)) i--;
  return i;
}

// The characters on one line of the screen.
const line = (i: number) => {
  const top = chars[i].el.getBoundingClientRect().top;
  return chars.flatMap(({ el, ch }, n) => (ch !== ' ' && Math.abs(el.getBoundingClientRect().top - top) < 4 ? [n] : []));
};

function vertical(way: 1 | -1): number {
  const row = line(at);
  const next = way > 0 ? nextWord(row.at(-1)!) : row[0] - 1;
  if (way > 0 ? row.includes(end) : next < 0) return at;
  const x = chars[at].el.getBoundingClientRect().left;
  const gap = (n: number) => Math.abs(chars[n].el.getBoundingClientRect().left - x);
  return line(way > 0 ? next : wordStart(row[0])).reduce((best, n) => (gap(n) < gap(best) ? n : best));
}

const motions: Record<string, () => number> = {
  h: () => at - 1,
  l: () => at + 1,
  Left: () => at - 1,
  Right: () => at + 1,
  j: () => vertical(1),
  k: () => vertical(-1),
  Down: () => vertical(1),
  Up: () => vertical(-1),
  w: () => nextWord(at),
  e: () => wordEnd(at),
  b: () => wordStart(at),
  '0': () => line(at)[0],
  $: () => line(at).at(-1)!,
  G: () => end,
  n: () => hits().find((i) => i > at) ?? hits()[0] ?? at,
  N: () => hits().findLast((i) => i < at) ?? hits().at(-1) ?? at,
};

function press(key: string): boolean {
  note = '';
  if (off) {
    if (key !== 'Space' && key !== 'Enter' && !noKeyboard) return false;
    off = false;
  } else if (search !== null) {
    if (key === 'Escape' || key === 'Enter') search = null;
    else {
      if (key === 'Backspace') search = search.slice(0, -1);
      else if (key === 'Space') search += ' ';
      else if (key.length === 1) search += key;
      pattern = search;
      at = hits().find((i) => i >= at) ?? hits()[0] ?? at;
    }
  } else if (pending) {
    if (pending === 'g' && key === 'g') at = 0;
    if (pending === 'f' && key.length === 1) {
      const i = text.indexOf(key, at + 1);
      if (i >= 0) at = i;
    }
    pending = '';
  } else if (key === 'g' || key === 'f') {
    pending = key;
  } else if (key === '/') {
    search = pattern = '';
  } else if (key === 'v') {
    anchor = anchor === null ? at : null;
  } else if (key === 'y' && anchor !== null) {
    const from = Math.min(anchor, at);
    note = `Copied "${text.slice(from, Math.max(anchor, at) + 1)}"`;
    at = from;
    anchor = null;
  } else if (key === 'Escape') {
    if (anchor !== null) anchor = null;
    else if (pattern) pattern = '';
    else off = true;
  } else if (motions[key]) {
    at = clamp(motions[key]());
  } else {
    return false;
  }
  used = true;
  draw();
  return true;
}

function draw() {
  const found = hits();
  const from = anchor === null ? -1 : Math.min(anchor, at);
  const to = anchor === null ? -1 : Math.max(anchor, at);
  chars.forEach(({ el }, i) => {
    el.toggleAttribute('data-at', !off && i === at);
    el.toggleAttribute('data-sel', i >= from && i <= to);
    el.toggleAttribute('data-hit', found.some((n) => i >= n && i < n + pattern.length));
  });
  for (const p of paragraphs) p.toggleAttribute('data-in', !off && p.contains(chars[at].el));
  const state = part('state');
  state.parentElement!.style.visibility = off ? 'hidden' : '';
  state.textContent = anchor === null ? 'NORMAL' : 'VISUAL';
  state.toggleAttribute('data-visual', anchor !== null);
  part('command').textContent = note || (search !== null ? `/${search}` : pending);
  part('count').textContent = pattern ? `[${found.filter((i) => i <= at).length}/${found.length}]` : '';
}

function reset() {
  at = 4;
  anchor = search = null;
  pending = pattern = note = '';
  off = used = false;
  draw();
}

async function tour(p: Player) {
  for (;;) {
    reset();
    await p.sleep(1200);
    for (const key of 'www') await p.tap(key, 320);
    await p.tap('j', 500);
    await p.sleep(300);
    for (const key of '/label') await p.tap(key, 230);
    await p.tap('Enter', 900);
    await p.tap('v', 600);
    for (const key of 'eeee') await p.tap(key, 300);
    await p.tap('y', 2200);
    await p.tap('G', 700);
    for (const key of 'bbb') await p.tap(key, 320);
    await p.tap('v', 500);
    await p.tap('$', 700);
    await p.tap('y', 2200);
  }
}

new Player(root, {
  press,
  tour,
  raw: true,
  idle: () => off,
  begin: reset,
  say(driver, focused) {
    if (driver === 'tour') return 'w, b and e move by word.';
    if (noKeyboard) {
      if (off) return 'You left vim mode. Tap a key to start it again.';
      if (anchor !== null) return 'Move to the end of what you want, then tap y.';
      return note ? 'Copied. Tap w, j or /label to go on.' : 'Tap w, j or /label, then v to select.';
    }
    if (!focused) return 'Click the text to keep going.';
    if (off) return 'You left vim mode. Press Space to start it again.';
    if (anchor !== null) return 'Move to the end of what you want, then press y.';
    return used ? 'v selects, y copies, / searches, f finds a letter.' : 'Try w, b, j, k or /label.';
  },
}).start();
reset();
