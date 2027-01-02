// The search palette. Typing ranks the names in search.json at once, and the
// text of the pages follows from Pagefind where the site is built.
import { answers } from './answers';
import { os } from './os';

type Entry = { name: string; kind: 'option' | 'flag' | 'page' | 'heading'; in: string; text?: string; href: string };
type Found = { url: string; meta: { title: string }; sub_results: { title: string; url: string; excerpt: string }[] };
type Pagefind = { search: (query: string) => Promise<{ results: { data: () => Promise<Found> }[] }> };

const dialog = document.querySelector<HTMLDialogElement>('[data-palette]')!;
const input = dialog.querySelector('input')!;
const list = dialog.querySelector<HTMLElement>('[data-palette-list]')!;
const none = dialog.querySelector<HTMLElement>('[data-palette-none]')!;
const status = dialog.querySelector<HTMLElement>('[data-palette-status]')!;
const first = dialog.querySelector<HTMLTemplateElement>('[data-palette-first]')!;
const base = dialog.dataset.base!;

let entries: Entry[] = [];
let names: Promise<void> | undefined;
let texts: Promise<void> | undefined;
let pagefind: Pagefind | undefined;
let run = 0;

// Each part works without the other, and the names do not wait for the text.
function load() {
  names ??= fetch(`${base}search.json`).then((r) => r.json()).then((all) => void (entries = all), () => {});
  texts ??= import.meta.env.DEV ? Promise.resolve() : import(/* @vite-ignore */ `${base}pagefind/pagefind.js`).then((p) => void (pagefind = p), () => {});
  return names;
}

// Pagefind shortens a word it does not know until something fits, so "zzz"
// finds "z". Such a match is no help.
const near = (excerpt: string, words: string[]) =>
  [...excerpt.matchAll(/<mark>([^<]+)/g)].some(([, mark]) => words.some((w) => mark.toLowerCase().startsWith(w.slice(0, Math.max(3, w.length - 3)))));

const squash = (text: string) => text.replace(/[\s._-]/g, '');
const letters = (text: string) => text.toLowerCase().replace(/[^\p{L}\p{N}]/gu, '');

// One letter wrong, missing, extra or swapped with the next one.
function typo(a: string, b: string): boolean {
  if (Math.abs(a.length - b.length) > 1) return false;
  let i = 0;
  while (i < a.length && a[i] === b[i]) i++;
  const [x, y] = [a.slice(i), b.slice(i)];
  return x.slice(1) === y.slice(1) || x === y.slice(1) || x.slice(1) === y || (x[0] === y[1] && x[1] === y[0] && x.slice(2) === y.slice(2));
}

// For a query nothing fits: each word is in the name, or a typo of one there.
function loose(entry: Entry, words: string[]): boolean {
  const name = entry.name.toLowerCase();
  const parts = name.split(/[\s._-]+/);
  return words.length > 0 && words.every((w) => name.includes(w) || (w.length > 3 && parts.some((p) => typo(w, p) || typo(w, p.slice(0, w.length)))));
}

// A problem in the reader's own words, such as "hints not showing in chrome",
// next to how Troubleshooting puts it.
const filler = /^(the|and|not|when|after|before|how|why|what|too|are|is|has|have|with|from|keeps?|does\w*|can|you|its?|this|neru|dont|don't|wont|won't|cant|can't|cannot|isnt|isn't)$/;
// Small words in a question, such as "change the hint colors".
const small = /^(a|an|the|to|my|of|in|on|for|at|with|from|and|is|are|do|i|can|how|what|where|change|set|make|use|using|it|its|does|work|works|neru|with|this|you|me|there|get|want|need|should|turn|off)$/;
const plain = (words: string[]) => words.filter((w) => !small.test(w)).map((w) => (w.length > 3 ? w.replace(/(?<!s)s$/, '') : w));
// Whether the reader describes something that goes wrong.
const complaint = /\b(no|not|never|nothing|problem|error|conflict\w*|clash\w*|permission\w*|responding|misaligned|cannot|\w+n['’]t|(?:wo|ca|do|does|did|is|are)nt|why|wrong|slow\w*|lag\w*|stuck|froze\w*|hang\w*|broken?|missing|crash\w*|fail\w*|stop\w*|too|tiny)\b/;
const alike: [RegExp, string][] = [
  [/^(chrome|chromium|firefox|safari|brave|arc|edge)$/, 'browser'],
  [/^(slack|discord|vscode|code|notion|obsidian|figma)$/, 'electron'],
  [/^(show\w*|visible|see)$/, 'appear'],
  [/^(work\w*|respond\w*)$/, 'nothing'],
  [/^(shortcut|keybind\w*|key)$/, 'hotkey'],
  [/^(label|labels|hint)$/, 'hints'],
  [/^lag\w*$/, 'slow'],
  [/^crash\w*$/, 'exits'],
  [/^(stuck|froze\w*|hang\w*)$/, 'responding'],
  [/^(permission|permissions|accessibility)$/, 'granted'],
  [/^(conflicts?|taken|overlaps?)$/, 'clashes'],
  [/^(overlay|overlays|boxes)$/, 'hints or grids'],
  [/^(typ\w*|keyboard)$/, 'type the wrong'],
  [/^(start\w*|launch\w*|open\w*)$/, 'startup'],
  [/^(display|screen)$/, 'monitor'],
  [/^(quit|kill|close)$/, 'quit'],
];

// Complaints an option answers.
const sizes: [RegExp, string][] = [
  [/^(tiny|small\w*|big\w*|large\w*|size|huge)$/, 'font_size'],
  [/^(fast\w*|speed|slower)$/, 'scroll_step'],
];

// What Troubleshooting says about a Mac is no help on another system.
const elsewhere = (entry: Entry) => os() !== 'mac' && /^Troubleshooting/.test(entry.in) && /macos/i.test(entry.name);

function problems(words: string[]): Entry[] {
  const size = sizes.find(([from]) => words.some((w) => from.test(w)))?.[1];
  const settings = entries.filter((e) => size && e.kind === 'option' && e.name.split('.').at(-1)!.startsWith(size));
  const named = settings.filter((e) => words.some((w) => e.name.includes(w.replace(/s$/, ''))));
  // Labels are those of hints, unless the reader named another mode.
  const about = named.length ? named : settings.filter((e) => words.some((w) => /^labels?$/.test(w)) && e.name.startsWith('hints'));
  if (about.length) return about.slice(0, 6);
  const asked = words.filter((w) => w.length > 2 && !filler.test(w)).map((w) => alike.find(([from]) => from.test(w))?.[1] ?? w);
  return entries
    .filter((entry) => entry.kind === 'heading' && /^Troubleshooting,/.test(entry.in) && !elsewhere(entry))
    .map((entry) => ({ entry, hits: asked.filter((w) => ` ${entry.name.toLowerCase()}`.includes(` ${w}`)).length }))
    .filter((r) => r.hits)
    .sort((a, b) => b.hits - a.hits)
    .slice(0, 6)
    .map((r) => r.entry);
}

// Lower is better. Every word has to be somewhere in the entry.
function rank(entry: Entry, query: string, words: string[]): number {
  const name = entry.name.toLowerCase();
  const rest = `${entry.in} ${entry.text ?? ''}`.toLowerCase();
  // In a text only whole words count, or the start of the one being typed.
  const told = new Set(rest.split(/[^\p{L}\p{N}_]+/u));
  const said = (w: string) => told.has(w) || told.has(`${w}s`) || (w === words.at(-1) && [...told].some((t) => t.startsWith(w))) || (/[^\p{L}\p{N}_]/u.test(w) && rest.includes(w));
  if (!words.every((w) => name.includes(w) || said(w))) return query.length > 3 && squash(name).includes(squash(query)) ? 2.5 : -1;
  const last = name.split('.').at(-1)!.replace(/^--/, '');
  const spaced = last.replaceAll(/[_-]/g, ' ');
  const kind = { option: 0, page: 1, flag: 2, heading: 3 }[entry.kind] / 10;
  if (name === query || last === query || spaced === query) return kind;
  // A whole word, such as "click" in "Click with Return", before "clickable".
  if (name.startsWith(`${query} `) || spaced.startsWith(`${query} `)) return 1 + kind;
  if (name.startsWith(query) || last.startsWith(query) || spaced.startsWith(query)) return 1.5 + kind;
  if (name.includes(query) || spaced.includes(query)) return 2 + kind;
  const missing = words.filter((w) => !name.includes(w)).length;
  return (missing ? 4 + 2 * missing : 3) + kind;
}

function marked(text: string, words: string[]): (Node | string)[] {
  const parts: (Node | string)[] = [];
  // A short word such as "in" is marked where a word starts, not inside one.
  const at = new RegExp(`(${words.map((w) => (/^\w{1,3}$/.test(w) ? '\\b' : '') + w.replace(/[.*+?^${}()|[\]\\]/g, '\\$&')).join('|')})`, 'gi');
  text.split(at).forEach((part, i) => {
    if (i % 2 === 0) return parts.push(part);
    const mark = document.createElement('mark');
    mark.textContent = part;
    parts.push(mark);
  });
  return parts;
}

function row(href: string, name: (Node | string)[], place: string, text: (Node | string)[], code = false) {
  const a = document.createElement('a');
  a.href = href;
  const b = document.createElement('b');
  b.append(...name);
  b.classList.toggle('code', code);
  // A long name breaks after a dot or an underscore.
  if (code) {
    const texts = document.createNodeIterator(b, NodeFilter.SHOW_TEXT);
    const all: Text[] = [];
    for (let t = texts.nextNode(); t; t = texts.nextNode()) all.push(t as Text);
    for (const t of all) t.replaceWith(...t.data.split(/(?<=[._])/).flatMap((part) => [part, ...(/[._]$/.test(part) ? [document.createElement('wbr')] : [])]));
  }
  const where = document.createElement('i');
  where.textContent = place;
  a.append(b, where);
  if (text.length) {
    const span = document.createElement('span');
    span.append(...text);
    a.append(span);
  }
  return a;
}

const rows = () => [...list.querySelectorAll<HTMLAnchorElement>('a')].filter((a) => a.checkVisibility());
const picked = () => list.querySelector<HTMLAnchorElement>('[aria-selected="true"]');

function pick(a: HTMLAnchorElement | undefined, scroll = true) {
  for (const other of rows()) other.setAttribute('aria-selected', String(other === a));
  if (!a) return input.removeAttribute('aria-activedescendant');
  input.setAttribute('aria-activedescendant', a.id);
  if (scroll) a.scrollIntoView({ block: 'nearest', behavior: 'instant' });
}

function ready() {
  rows().forEach((a, i) => {
    a.id = `palette-${i}`;
    a.setAttribute('role', 'option');
    a.tabIndex = -1;
  });
}

async function draw() {
  const mine = ++run;
  const query = input.value.trim().toLowerCase().replace(/^how (?:to|do i|do you|can i)\s+(?=\S)/, '');
  none.hidden = true;
  if (!query) {
    list.replaceChildren(first.content.cloneNode(true));
    ready();
    pick(rows()[0]);
    list.scrollTop = 0;
    return;
  }
  await load();
  if (mine !== run) return;
  const words = query.split(/\s+/);
  const ranks = (said: string[]) => (said.length ? entries.map((entry, i) => ({ entry, i, at: rank(entry, said.join(' '), said) })).filter((r) => r.at >= 0) : []);
  const wrong = complaint.test(query) && !/\b(undo|cancel)\b/.test(query);
  const exact = ranks(words);
  // A question goes by its main words, after the names that hold all of it. A
  // problem someone else has is rarely the answer to it.
  const named = exact.filter((r) => r.at < 3);
  const asked = ranks(plain(words))
    .filter((r) => !named.some((n) => n.entry === r.entry) && !elsewhere(r.entry))
    .map((r) => ({ ...r, at: r.at + 3 + (/^Troubleshooting/.test(r.entry.in) ? 4 : 0) }));
  const ranked = wrong ? exact : [...named, ...asked];
  const close = ranked.length || !wrong ? ranked : problems(words).map((entry, i) => ({ entry, i, at: 0 }));
  const ways = answers.find(([from]) => from.test(query))?.[1] ?? [];
  // A name typed or pasted as it is written comes before any of these, and a
  // problem is answered by Troubleshooting only.
  const typed = letters(query);
  const whole = entries.filter((e) => typed && (letters(e.name) === typed || (words.length > 2 && e.name.toLowerCase().includes(query))))
    .sort((a, b) => Number(/^\W/.test(query) && b.name.toLowerCase() === query) - Number(/^\W/.test(query) && a.name.toLowerCase() === query));
  const known = ways.map((way) => entries.find((e) => e.href.endsWith(way))).find(Boolean);
  const answer = whole.length || (wrong && !/troubleshooting/.test(known?.href ?? '')) ? undefined : known;
  const top = answer ? [answer] : whole;
  const others = (close.length ? close : entries.map((entry, i) => ({ entry, i, at: 0 })).filter((r) => loose(r.entry, plain(words))))
    .sort((a, b) => a.at - b.at || a.i - b.i)
    .filter((r) => !top.includes(r.entry));
  const best = [...top.map((entry) => ({ entry })), ...others].slice(0, 12);
  list.replaceChildren(
    ...best.map(({ entry }) => row(entry.href, marked(entry.name, words), entry.in, entry.text ? marked(entry.text, words) : [], entry.kind === 'option' || entry.kind === 'flag')),
  );
  list.scrollTop = 0;
  ready();
  pick(rows()[0]);
  status.textContent = best.length ? `${best.length} results` : '';

  if (!best.length) {
    none.hidden = false;
    none.textContent = 'Searching the text of every page';
  }

  // Pages that say it somewhere in their text. Far apart, the words count only
  // when nothing else has them.
  await texts;
  if (mine !== run) return;
  const found = pagefind ? await pagefind.search(query) : undefined;
  const pages = await Promise.all((found?.results ?? []).slice(0, 6).map((r) => r.data()));
  if (mine !== run) return;
  const seen = new Set(best.map(({ entry }) => entry.href));
  const inText = pages
    .flatMap((page) => page.sub_results.slice(0, 2).map((s) => ({ ...s, page: page.meta.title })))
    // What changed in old releases is rarely the answer.
    .sort((a, b) => Number(/changelog/.test(a.url)) - Number(/changelog/.test(b.url)))
    .filter((s) => !seen.has(s.url) && (near(s.excerpt, words) || (!best.length && words.length > 1)))
    .slice(0, 8);
  if (inText.length) {
    const head = document.createElement('h3');
    head.textContent = 'In the text';
    const keep = picked();
    list.append(
      head,
      ...inText.map((s) => {
        // The excerpt is text with <mark> around the matches.
        const excerpt = new DOMParser().parseFromString(s.excerpt, 'text/html').body;
        return row(s.url, [s.title], s.title === s.page ? '' : s.page, [...excerpt.childNodes]);
      }),
    );
    ready();
    pick(keep ?? rows()[0], false);
  }
  none.hidden = rows().length > 0;
  status.textContent = `${rows().length} results`;
  none.textContent = `Nothing matches "${input.value.trim()}". Try one word of it, such as scroll or font.`;
}

function open() {
  if (dialog.open) return;
  dialog.showModal();
  input.select();
  draw();
  load();
}

for (const b of document.querySelectorAll<HTMLElement>('[data-palette-open]')) {
  b.addEventListener('click', open);
  b.addEventListener('pointerenter', load, { once: true });
}
dialog.querySelector('[data-palette-close]')!.addEventListener('click', () => dialog.close());
dialog.addEventListener('click', (event) => {
  const a = (event.target as Element).closest('a');
  if (a?.dataset.command && !a.hasAttribute('data-copied') && navigator.clipboard) {
    event.preventDefault();
    navigator.clipboard.writeText(a.dataset.command);
    a.setAttribute('data-copied', '');
    a.querySelector('b')!.textContent = 'Copied. Paste it into a terminal';
    a.querySelector('span')!.textContent = 'Press Enter again for the next steps';
    status.textContent = 'Install command copied';
  } else if (a || event.target === dialog) dialog.close();
});
input.addEventListener('input', draw);
list.addEventListener('pointermove', (event) => {
  const a = (event.target as Element).closest('a');
  if (a && a !== picked()) pick(a, false);
});

input.addEventListener('keydown', (event) => {
  if (event.isComposing) return;
  const all = rows();
  const at = all.indexOf(picked()!);
  const down = event.key === 'ArrowDown' || (event.ctrlKey && event.key === 'n');
  const up = event.key === 'ArrowUp' || (event.ctrlKey && event.key === 'p');
  if (down || up) {
    event.preventDefault();
    if (all.length) pick(all[(at + (down ? 1 : -1) + all.length) % all.length]);
  } else if (event.key === 'Enter' && at >= 0) {
    event.preventDefault();
    if (event.metaKey || event.ctrlKey) window.open(all[at].href, '_blank', 'noopener');
    else all[at].click();
  }
});

addEventListener('keydown', (event) => {
  if ((event.metaKey || event.ctrlKey) && !event.shiftKey && !event.altKey && event.key.toLowerCase() === 'k') {
    event.preventDefault();
    if (dialog.open) dialog.close();
    else open();
  }
});
