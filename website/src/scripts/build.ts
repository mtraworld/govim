// The landing page's config builder: turning a feature on writes its lines,
// and the scene plays what it does.
import { type Pick, binds, features, hintsKey, themes } from '../features';
import { active, added, available, count, featureTaken, merge, onConfig, sections, setFeature, suited, textOf } from './config';
import { type Hint, boxIn, label, middle } from './labels';
import { onOs, os, primary } from './os';
import { still } from './player';

const root = document.querySelector<HTMLElement>('[data-build]')!;
const scene = root.querySelector<HTMLElement>('[data-scene]')!;
const find = (selector: string) => scene.querySelector<HTMLElement>(selector)!;
const all = (selector: string) => [...scene.querySelectorAll<HTMLElement>(selector)];
const detail = (id: string) => root.querySelector<HTMLElement>(`[data-detail="${id}"]`)!;

// The key and option each feature would write, and the ones turned on.
const picks = new Map<string, Pick>(features.map((f) => [f.id, suited(f.id, { key: f.key, option: f.options?.[0][1] })]));
// Takes over what the config has, which another tab may have changed.
const refresh = () => {
  for (const [id, pick] of active()) picks.set(id, { ...picks.get(id), ...pick });
};
refresh();
const on = { has: (id: string) => active().has(id) };
let shown = os() === 'linux' ? 'modes' : 'click';

// Key names as the page writes them.
const readable = (combo: string) => combo.split('+').map((k) => (k === 'Primary' ? primary() : k === 'Enter' ? 'Return' : k));

function caps(combo: string, own: boolean) {
  const keys = document.createElement('span');
  keys.className = 'keys';
  for (const k of readable(combo)) {
    const cap = document.createElement('kbd');
    cap.textContent = k;
    cap.toggleAttribute('data-own', own);
    keys.append(cap);
  }
  return keys;
}

// The file

const toml = root.querySelector<HTMLElement>('[data-toml]')!;
const copies = [...document.querySelectorAll<HTMLButtonElement>('[data-copy-config]')];
let before = new Set<string>();

function write() {
  const file = sections();
  // With the feature on show, whose lines are dim until it is added.
  const shownToo = merge(new Map([...picks].filter(([id]) => available(id) && (on.has(id) || id === shown))), added());
  const now = new Set<string>();
  const parts: (Node | string)[] = [];
  if (!file.length) {
    const empty = document.createElement('em');
    empty.textContent = `${os() === 'linux' ? '# Empty. Neru runs, but no key opens it yet.' : '# Empty, so Neru runs on its defaults.'}\n# The dim lines are what this one adds.\n`;
    parts.push(empty);
  }
  for (const { head, entries } of shownToo) {
    const table = file.find((t) => t.head === head);
    const title = document.createElement('i');
    title.textContent = head;
    title.toggleAttribute('data-ghost', !table);
    parts.push(parts.length ? '\n' : '', title, '\n');
    for (const { name, value, from } of entries) {
      const line = document.createElement('span');
      const v = document.createElement('u');
      v.textContent = value;
      line.append(`${name} = `, v);
      line.dataset.line = '';
      line.toggleAttribute('data-mine', from === shown);
      const key = `${head} ${line.textContent}`;
      const there = !!table?.entries.some((e) => e.name === name && e.value === value);
      line.toggleAttribute('data-ghost', !there);
      line.toggleAttribute('data-new', there && !before.has(key));
      if (there) now.add(key);
      parts.push(line);
    }
  }
  toml.replaceChildren(...parts);
  before = now;
  // Shows the new line. scrollIntoView would move the page too.
  const pane = toml.parentElement!;
  const box = pane.getBoundingClientRect();
  const line = toml.querySelector('[data-new]')?.getBoundingClientRect();
  if (line) pane.scrollTop += Math.max(line.bottom - box.bottom, 0) + Math.min(line.top - box.top, 0);
  root.querySelector('[data-count]')!.textContent = count() ? `${count()} added` : '';
  for (const b of copies) {
    b.dataset.copy = `${textOf(file)}\n`;
    b.disabled = !file.length;
    b.textContent = file.length ? 'Copy config' : 'Nothing to copy yet';
  }
  scene.toggleAttribute('data-marker', on.has('marker'));
  scene.toggleAttribute('data-smooth', on.has('smooth'));
}

// Also called from the sections above the builder.
export function set(id: string, yes: boolean, option?: string) {
  if (option) picks.get(id)!.option = option;
  setFeature(id, yes ? picks.get(id) : undefined);
}

// A new key or option, kept if the feature is in the config.
function repick(id: string) {
  if (on.has(id)) setFeature(id, picks.get(id));
  else sync();
}

function sync() {
  refresh();
  for (const box of root.querySelectorAll<HTMLInputElement>('[data-toggle]')) box.checked = on.has(box.dataset.toggle!);
  for (const b of document.querySelectorAll<HTMLElement>('[data-add]')) {
    const added = on.has(b.dataset.add!);
    b.toggleAttribute('data-added', added);
    b.textContent = added ? 'Remove' : 'Add to config';
  }
  for (const { id, options } of features) {
    const { key, option } = picks.get(id)!;
    detail(id).querySelector('[data-taken]')!.textContent = featureTaken(id);
    if (key) for (const el of document.querySelectorAll(`[data-bind="${id}"] [data-combo], [data-key-of="${id}"]`)) el.replaceChildren(caps(key, true));
    if (options) for (const b of detail(id).querySelectorAll<HTMLElement>('[data-option]')) b.setAttribute('aria-pressed', String(b.dataset.option === option));
  }
  write();
}

function show(id: string) {
  shown = id;
  for (const item of root.querySelectorAll<HTMLElement>('[data-item]')) item.toggleAttribute('data-on', item.dataset.item === id);
  for (const d of root.querySelectorAll<HTMLElement>('[data-detail]')) d.hidden = d.dataset.detail !== id;
  for (const line of toml.querySelectorAll('[data-new]')) line.removeAttribute('data-new');
  write();
  play();
}

for (const b of root.querySelectorAll<HTMLElement>('[data-show]')) b.addEventListener('click', () => show(b.dataset.show!));
for (const box of root.querySelectorAll<HTMLInputElement>('[data-toggle]')) {
  box.addEventListener('change', () => {
    set(box.dataset.toggle!, box.checked);
    show(box.dataset.toggle!);
  });
}
for (const b of document.querySelectorAll<HTMLElement>('[data-add]')) b.addEventListener('click', () => {
  set(b.dataset.add!, !on.has(b.dataset.add!));
  if (!root.contains(b)) show(b.dataset.add!);
});
for (const b of root.querySelectorAll<HTMLElement>('[data-option]')) {
  b.addEventListener('click', () => {
    picks.get(shown)!.option = b.dataset.option;
    repick(shown);
    play();
  });
}

// Choosing a key

const named: Record<string, string> = { Space: 'Space', Enter: 'Enter', Tab: 'Tab', Backspace: 'Backspace', ArrowUp: 'Up', ArrowDown: 'Down', ArrowLeft: 'Left', ArrowRight: 'Right', Semicolon: ';', Comma: ',', Period: '.', Slash: '/', Quote: "'", Minus: '-', Equal: '=', BracketLeft: '[', BracketRight: ']' };
const defaults: Record<string, string> = { 'Primary+Shift+G': 'grid', 'Primary+Shift+C': 'recursive grid', 'Primary+Shift+B': 'bisect', 'Primary+Shift+S': 'scroll' };
const modeKeys: Record<string, string> = { 'Ctrl+Alt+Space': 'hints', 'Ctrl+Alt+G': 'grid', 'Ctrl+Alt+C': 'recursive grid', 'Ctrl+Alt+B': 'bisect', 'Ctrl+Alt+S': 'scroll' };

function combo(event: KeyboardEvent): string | null {
  const key = named[event.code] ?? event.code.match(/^(?:Key|Digit)(.)$/)?.[1] ?? event.code.match(/^F\d+$/)?.[0];
  if (!key) return null;
  const mac = os() === 'mac';
  return [(mac ? event.metaKey : event.ctrlKey) && (os() === 'linux' ? 'Ctrl' : 'Primary'), mac && event.ctrlKey && 'Ctrl', event.altKey && 'Alt', event.shiftKey && 'Shift', key].filter(Boolean).join('+');
}

// Why a key cannot be used, if it cannot.
function problem(id: string, key: string): string | undefined {
  const feature = features.find((f) => f.id === id)!;
  const text = readable(key).join(' ');
  if (feature.inMode) {
    if (/^(Shift\+)?[A-Z]$/.test(key) || ['Space', 'Backspace', 'Up', 'Down', 'Left', 'Right'].includes(key)) return `The recursive grid uses ${text}. Try Tab or Return.`;
    return;
  }
  if (!/Primary|Ctrl|Alt|^F\d/.test(key)) return `Add ${primary()} or Alt. ${text} alone would stop working in your other apps.`;
  if (os() !== 'linux' && defaults[key]) return `${text} opens ${defaults[key]} by default. Pick another.`;
  if (os() !== 'linux' && key === hintsKey && id !== 'click') return `${text} opens hints by default. Pick another.`;
  if (os() === 'linux' && on.has('modes') && modeKeys[key] && id !== 'click') return `${text} opens ${modeKeys[key]} in Mode keys. Pick another.`;
  // Right click with Alt needs these, and apps use them too.
  if (/^Alt\+(Shift\+)?[^+]$/.test(key)) return `${text} types a character or opens a menu in other apps. Add ${primary()}.`;
  if (/^(Primary|Ctrl)\+[^+]$/.test(key)) return `${text} is a shortcut in many apps. Add Shift or Alt.`;
  const other = features.find((f) => f.id !== id && f.id !== 'modes' && binds(f.id, picks.get(f.id)!, key, os()));
  if (other) return `${text} is the key for ${other.name}. Pick another.`;
}

for (const b of root.querySelectorAll<HTMLElement>('[data-bind]')) {
  const id = b.dataset.bind!;
  const say = (text: string) => (detail(id).querySelector('[data-message]')!.textContent = text);
  const stop = () => {
    b.removeAttribute('data-listening');
    b.querySelector('.change')!.textContent = 'Change';
  };
  b.addEventListener('click', () => {
    // Safari does not focus a clicked button.
    b.focus();
    b.setAttribute('data-listening', '');
    b.querySelector('.change')!.textContent = 'Press keys';
    say('');
  });
  b.addEventListener('blur', stop);
  b.addEventListener('keydown', (event) => {
    if (!b.hasAttribute('data-listening')) return;
    event.preventDefault();
    event.stopPropagation();
    if (event.key === 'Escape') return stop();
    const key = combo(event);
    if (!key) return;
    const why = problem(id, key);
    say(why ?? '');
    if (why) return;
    picks.get(id)!.key = key;
    stop();
    repick(id);
    play();
  });
}

// The scene

// The window again, for what a screen share shows.
const copy = find('.files').cloneNode(true) as HTMLElement;
for (const el of copy.querySelectorAll('*')) for (const name of ['data-file', 'data-tool']) el.removeAttribute(name);
find('[data-mirror]').append(copy);

const file = (name: string) => find(`[data-file="${name}"]`);
const tools = all('[data-tool]');
const words = all('[data-word]');
let turn = 0;
let seen = false;
let hints: Hint[] = [];
let fade = 0;

const light = (el: HTMLElement, yes = true) => el.toggleAttribute('data-on', yes);
const place = (x: number, y: number) => {
  scene.style.setProperty('--x', String(x));
  scene.style.setProperty('--y', String(y));
};
const go = (el: HTMLElement, dx = 0, dy = 0) => {
  // Nothing to point at when large text pushes it out of the scene.
  const box = boxIn(scene, el);
  if (!box) return;
  const p = middle(box);
  place(p.x + dx, p.y + dy);
};

function press(combo: string) {
  if (!combo) return;
  const box = find('[data-pressed]');
  box.replaceChildren(...caps(combo, false).children);
  light(box);
  clearTimeout(fade);
  fade = window.setTimeout(() => light(box, false), 800);
}

function click() {
  if (!on.has('marker') && shown !== 'marker') return;
  const ring = find('[data-ring]');
  light(ring, false);
  void ring.offsetWidth; // restarts the ring
  light(ring);
}

function clear() {
  for (const { tag } of hints) tag.remove();
  hints = [];
}

const letters = () => {
  const own = on.has('letters') || shown === 'letters' ? picks.get('letters')!.option! : '';
  return own && own !== 'halves' ? own : 'asdfghjkl';
};
function draw(els = [...tools, ...all('.files [data-file]')]) {
  clear();
  hints = label(scene, find('[data-layer]'), els, letters());
}

function reset() {
  for (const el of all('[data-on]')) light(el, false);
  for (const w of words) for (const name of ['data-at', 'data-sel']) w.removeAttribute(name);
  clear();
  scene.removeAttribute('data-glide');
  find('[data-displays]').removeAttribute('data-asking');
  const colors = themes[on.has('colors') || shown === 'colors' ? picks.get('colors')!.option! : 'Indigo'];
  ['bg', 'border', 'match', 'text'].forEach((name, i) => scene.style.setProperty(`--neru-hint-${name}`, colors[i]));
}

const toast = (text: string) => {
  find('[data-toast]').textContent = text;
  light(find('[data-toast]'));
};

// Opens the context menu of a file.
function open(el: HTMLElement) {
  const menu = find('[data-context]');
  const box = boxIn(scene, el);
  if (box) {
    const p = middle(box);
    menu.style.left = `${p.x * 100 + 4}%`;
    menu.style.top = `${p.y * 100}%`;
  }
  light(menu);
  return menu;
}

type Wait = (ms: number) => Promise<void>;

// Opens hints, types an element's label and goes there.
async function hint(wait: Wait, open: string, el: HTMLElement) {
  press(open);
  await wait(250);
  draw();
  await wait(1300);
  press(labelOf(el));
  clear();
  go(el);
}

const labelOf = (el: HTMLElement) => hints.find((h) => h.el === el)?.label.toUpperCase() ?? '';

const plain = () => (os() === 'linux' ? 'Ctrl+Alt+Space' : hintsKey);
const key = (id: string) => picks.get(id)!.key!;

const acts: Record<string, (wait: Wait) => Promise<void>> = {
  async modes(wait) {
    await hint(wait, 'Ctrl+Alt+Space', file('Notes.txt'));
    await wait(2000);
  },
  async click(wait) {
    await hint(wait, key('click'), file('Notes.txt'));
    await wait(150);
    click();
    light(file('Notes.txt'));
    await wait(2200);
  },
  async return(wait) {
    await hint(wait, plain(), file('Notes.txt'));
    await wait(700);
    press('Enter');
    click();
    light(file('Notes.txt'));
    await wait(1200);
    press('Alt+Enter');
    click();
    light(find('[data-preview-file]'));
    await wait(2200);
  },
  async select(wait) {
    press(plain());
    await wait(250);
    draw();
    await wait(1300);
    const el = file('Report.pdf');
    press(`Alt+${labelOf(el)}`);
    clear();
    go(el);
    open(el);
    await wait(2400);
  },
  async menubar(wait) {
    light(find('[data-menubar]'));
    light(find('[data-dock]'));
    await wait(700);
    press(plain());
    await wait(250);
    draw([...all('[data-menubar] span'), ...all('[data-dock] span')]);
    await wait(1500);
    const el = all('[data-dock] span')[2];
    press(labelOf(el));
    clear();
    go(el);
    await wait(1700);
  },
  async share(wait) {
    light(find('[data-mirror]'));
    await wait(900);
    press(plain());
    await wait(250);
    draw();
    await wait(3400);
  },
  async marker(wait) {
    for (const name of ['Report.pdf', 'Budget.csv', 'Photo.jpg']) {
      go(file(name));
      await wait(600);
      press('Shift+L');
      click();
      for (const f of all('[data-file]')) light(f, f === file(name));
      await wait(1000);
    }
  },
  async snap(wait) {
    go(tools[2], -0.05, 0.09);
    await wait(1300);
    press(key('snap'));
    go(tools[2]);
    light(tools[2]);
    await wait(2200);
  },
  async walk(wait) {
    go(tools[0]);
    light(tools[0]);
    await wait(900);
    for (const tool of tools.slice(1)) {
      press('Primary+Alt+Shift+L');
      for (const t of tools) light(t, t === tool);
      go(tool);
      await wait(750);
    }
    await wait(900);
  },
  async glide(wait) {
    place(0.16, 0.56);
    await wait(900);
    scene.dataset.glide = '';
    place(0.8, 0.56);
    press('→');
    await wait(650);
    press('→');
    await wait(1700);
  },
  async monitors(wait) {
    const desk = find('[data-displays]');
    const displays = all('[data-display]');
    light(desk);
    go(displays[1], 0.05, 0.08);
    for (const n of [2, 0, 1]) {
      await wait(700);
      press(key('monitors'));
      desk.setAttribute('data-asking', '');
      await wait(1000);
      press(String(n + 1));
      desk.removeAttribute('data-asking');
      go(displays[n]);
      await wait(600);
    }
  },
  async smooth(wait) {
    scene.setAttribute('data-smooth', '');
    for (const name of ['Archive', 'Invoice.pdf', 'Photo.jpg']) {
      go(file(name));
      await wait(1100);
    }
  },
  async vim(wait) {
    const at = (i: number) => words.forEach((w, n) => w.toggleAttribute('data-at', n === i));
    light(find('[data-preview-file]'));
    go(file('Budget.csv'), 0.2, 0.05);
    await wait(700);
    press(key('vim'));
    at(0);
    await wait(900);
    for (const [k, i] of [['w', 1], ['j', 3], ['w', 4]] as const) {
      press(k);
      at(i);
      await wait(700);
    }
    press('v');
    await wait(500);
    press('b');
    words[4].setAttribute('data-sel', '');
    at(3);
    await wait(800);
    press('y');
    toast('Copied "the plumber"');
    await wait(1900);
  },
  async copy(wait) {
    await hint(wait, key('copy'), file('Invoice.pdf'));
    toast('Copied Invoice.pdf');
    await wait(2200);
  },
  async strategy(wait) {
    press(plain());
    await wait(250);
    // Shapes have no text, so the title gets a label from the other two.
    draw([...(picks.get('strategy')!.option === 'contour' ? [] : [find('.files header b')]), ...tools, ...all(picks.get('strategy')!.option === 'contour' ? '.files [data-file] i' : '.files [data-file] :is(i, span)')]);
    await wait(3200);
  },
  async refresh(wait) {
    press(plain());
    await wait(250);
    draw();
    await wait(1100);
    go(file('Archive'));
    const menu = open(file('Archive'));
    await wait(450);
    draw([...menu.querySelectorAll<HTMLElement>('span')]);
    await wait(2400);
  },
  async letters(wait) {
    press(plain());
    await wait(250);
    if (picks.get('letters')!.option === 'halves') {
      // Neru's own labels for sixteen hints with this on.
      draw([...tools, ...all('.files .file :is(i, span)')]);
      'a s d f g h j ka ks kd kf la ls ld lf lg'.split(' ').forEach((text, i) => (hints[i].tag.textContent = text));
    } else draw();
    await wait(3000);
  },
  async colors(wait) {
    press(plain());
    await wait(250);
    draw();
    await wait(3000);
  },
};

const stopped = new Error('stopped');

async function play() {
  const me = ++turn;
  const wait: Wait = (ms) =>
    new Promise((resolve, reject) => {
      const step = () => {
        if (me !== turn) reject(stopped);
        else if (!seen || document.hidden) setTimeout(step, 300);
        else resolve();
      };
      setTimeout(step, ms);
    });
  try {
    do {
      reset();
      scene.toggleAttribute('data-smooth', on.has('smooth'));
      await acts[shown](wait);
    } while (!still);
  } catch (error) {
    if (error !== stopped) throw error;
  }
}

new IntersectionObserver((entries) => (seen = entries.at(-1)!.isIntersecting), { threshold: 0.35 }).observe(scene);
function start() {
  for (const [id, pick] of picks) picks.set(id, suited(id, pick));
  if (!available(shown)) shown = 'click';
  if (os() === 'linux' && !count()) shown = 'modes';
  sync();
  show(shown);
}
onOs(start);
onConfig(sync);
go(file('Report.pdf'));
start();
