// The landing page's demo desktop, driven by Neru's default keys for hints,
// grid, recursive grid, bisect and scroll.
import { type Box, type Hint, type Point, boxIn, holds, label, middle, narrow } from './labels';
import { os, primary } from './os';
import { Player, still } from './player';

export type Mode = 'hints' | 'grid' | 'recursive' | 'bisect' | 'scroll';

const hintKeys = 'asdfghjkl'; // hints.hint_characters
const whole: Box = { x: 0, y: 0, w: 1, h: 1 };
const alphabet = 'abcdefghijklmnpqrstuvwxyz'; // grid.characters, without o
const inCell = 'abcdefghi'; // the first nine of grid.sublayer_keys

// The part of the region each key keeps.
const cuts: Partial<Record<Mode, Record<string, Box>>> = {
  recursive: Object.fromEntries([...'rtyfghvbn'].map((key, i) => [key, { x: (i % 3) / 3, y: Math.floor(i / 3) / 3, w: 1 / 3, h: 1 / 3 }])),
  bisect: {
    h: { x: 0, y: 0, w: 0.5, h: 1 },
    l: { x: 0.5, y: 0, w: 0.5, h: 1 },
    k: { x: 0, y: 0, w: 1, h: 0.5 },
    j: { x: 0, y: 0.5, w: 1, h: 0.5 },
    y: { x: 0, y: 0, w: 0.5, h: 0.5 },
    u: { x: 0.5, y: 0, w: 0.5, h: 0.5 },
    b: { x: 0, y: 0.5, w: 0.5, h: 0.5 },
    n: { x: 0.5, y: 0.5, w: 0.5, h: 0.5 },
  },
};

const demo = document.querySelector<HTMLElement>('[data-demo]')!;
const part = (name: string) => demo.querySelector<HTMLElement>(`[data-${name}]`)!;
const stage = part('stage');
const layer = part('labels');
const cells = part('cells');
const squares = part('squares');
const pickers = [...document.querySelectorAll<HTMLButtonElement>('[data-mode]')];
const controls = [...stage.querySelectorAll<HTMLElement>('[data-do]')];
const panes = [...stage.querySelectorAll<HTMLElement>('[data-pane]')];

let mode: Mode | null = null;
let last: Mode = 'hints';
let hints: Hint[] = [];
let typed = '';
let regions: Box[] = [];
let used = false; // the reader has pressed a key of this mode
let armed = false; // the tour is about to press the mode's hotkey
let at: Point = { x: 0.56, y: 0.7 };
let space = 'mail';

const region = () => regions.at(-1) ?? whole;
const within = (b: Box, c: Box): Box => ({ x: b.x + c.x * b.w, y: b.y + c.y * b.h, w: b.w * c.w, h: b.h * c.h });
const boxOf = (el: HTMLElement) => boxIn(stage, el);

function moveTo(p: Point) {
  at = { x: Math.min(Math.max(p.x, 0), 1), y: Math.min(Math.max(p.y, 0), 1) };
  stage.style.setProperty('--x', String(at.x));
  stage.style.setProperty('--y', String(at.y));
}

function draw() {
  for (const { tag } of hints) tag.remove();
  hints = mode === 'hints' ? label(stage, layer, controls, hintKeys) : [];
  squares.hidden = mode !== 'grid';
  if (mode === 'grid') drawSquares();
  cells.hidden = !(mode === 'recursive' || mode === 'bisect' || (mode === 'grid' && regions.length));
  part('badge').hidden = mode !== 'scroll';
  if (!cells.hidden) drawRegion();
  for (const b of pickers) b.setAttribute('aria-expanded', String(b.dataset.mode === last));
}

// The cells of grid mode. Their first letter names a block eight wide and three
// tall, and the second one the cell in it.
function drawSquares() {
  const across = stage.clientWidth > stage.clientHeight ? 2 : 1;
  const columns = across * 8;
  if (squares.children.length !== columns * 9) {
    squares.style.setProperty('--columns', String(columns));
    squares.replaceChildren(
      ...Array.from({ length: columns * 9 }, (_, i) => {
        const [x, y] = [i % columns, Math.floor(i / columns)];
        const el = document.createElement('span');
        el.dataset.name = alphabet[Math.floor(y / 3) * across + Math.floor(x / 8)] + alphabet[(y % 3) * 8 + (x % 8)];
        return el;
      }),
    );
  }
  for (const el of squares.children as HTMLCollectionOf<HTMLElement>) {
    const name = el.dataset.name!;
    const done = document.createElement('b');
    done.textContent = typed;
    el.toggleAttribute('data-out', !!regions.length || !name.startsWith(typed));
    el.replaceChildren(...(name.startsWith(typed) ? [done, name.slice(typed.length)] : [name]));
  }
}

const square = (name: string) => boxOf(squares.querySelector<HTMLElement>(`[data-name="${name}"]`)!)!;

function drawRegion() {
  const b = region();
  const side = mode === 'bisect' ? 2 : 3;
  const keys = mode === 'grid' ? inCell : mode === 'recursive' ? 'rtyfghvbn' : 'yubn';
  if (cells.textContent !== keys) {
    cells.replaceChildren(
      ...[...keys].map((key) => {
        const cell = document.createElement('span');
        cell.textContent = key;
        return cell;
      }),
    );
  }
  cells.style.setProperty('--side', String(side));
  cells.style.left = `${b.x * 100}%`;
  cells.style.top = `${b.y * 100}%`;
  cells.style.width = `${b.w * 100}%`;
  cells.style.height = `${b.h * 100}%`;
  // Keys shrink with their cells and go once they cannot be read.
  const room = ((b.h * stage.clientHeight) / side) * 0.6;
  cells.style.setProperty('--room', room < 7 ? '0px' : `${room}px`);
}

function enter(next: Mode) {
  mode = last = next;
  armed = false;
  typed = '';
  regions = [];
  used = false;
  go(spaceOf[next]);
  if (next === 'scroll' && !paneAt()) moveTo(middle(boxOf(part('book'))!));
  draw();
}

function leave() {
  mode = null;
  typed = '';
  regions = [];
  draw();
}

function press(key: string): boolean {
  if (!mode) {
    if (key !== 'Space' && key !== 'Enter') return false;
    enter(last);
    return true;
  }
  const arrow = { Left: [-1, 0], Right: [1, 0], Up: [0, -1], Down: [0, 1] }[key];
  if (arrow) {
    moveTo({ x: at.x + (arrow[0] * 10) / stage.clientWidth, y: at.y + (arrow[1] * 10) / stage.clientHeight });
  } else if (key === 'Escape') {
    leave();
  } else if (key === 'Shift+L') {
    click();
  } else if (mode === 'scroll') {
    return scroll(key);
  } else if (mode === 'hints') {
    return type(key);
  } else if (mode === 'grid') {
    return pick(key);
  } else {
    return cut(key);
  }
  return true;
}

function type(key: string): boolean {
  if (key === 'Backspace') typed = typed.slice(0, -1);
  else if (!hintKeys.includes(key)) return false;
  else {
    const left = hints.filter((h) => h.label.startsWith(typed + key));
    if (!left.length) return true;
    typed += key;
    if (left[0].label === typed) {
      moveTo(middle(boxOf(left[0].el)!));
      typed = '';
      used = true;
    }
  }
  narrow(hints, typed);
  return true;
}

// Two letters pick a cell, and one more a part of it.
function pick(key: string): boolean {
  if (key === 'Space') {
    typed = '';
    regions = [];
  } else if (key === 'Backspace') {
    if (regions.length) regions = [];
    else typed = typed.slice(0, -1);
  } else if (regions.length) {
    const i = inCell.indexOf(key);
    if (key.length > 1 || i < 0) return false;
    moveTo(middle(within(region(), { x: (i % 3) / 3, y: Math.floor(i / 3) / 3, w: 1 / 3, h: 1 / 3 })));
    return true;
  } else {
    if (key.length > 1 || !alphabet.includes(key)) return false;
    if (!squares.querySelector(`[data-name^="${typed + key}"]`)) return true;
    typed += key;
    if (typed.length === 2) {
      regions = [square(typed)];
      typed = '';
      moveTo(middle(region()));
    }
  }
  used = regions.length > 0;
  draw();
  return true;
}

function cut(key: string): boolean {
  const keep = cuts[mode!]![key];
  if (key === 'Space') regions = [];
  else if (key === 'Backspace') regions.pop();
  else if (!keep) return false;
  else if (region().w * stage.clientWidth > 4) regions.push(within(region(), keep));
  used = regions.length > 0;
  moveTo(middle(region()));
  drawRegion();
  return true;
}

// Where each moving pane is heading.
const goals = new Map<HTMLElement, number>();

const paneAt = () => panes.find((el) => {
  const box = boxOf(el);
  return box && holds(box, at);
});

// Scrolls the pane under the cursor. The steps are Neru's, in pixels of a
// screen 1600 wide.
function scroll(key: string): boolean {
  if (key === 'g' && typed !== 'g') {
    typed = 'g';
    return true;
  }
  const px = stage.clientWidth / 1600;
  const by = { j: 50, k: -50, d: 400, u: -400, PageDown: 400, PageUp: -400, 'Shift+G': 1e6, g: -1e6 }[key];
  typed = '';
  if (!by) return false;
  used = true;
  const pane = paneAt();
  if (!pane) return true;
  // From where the last press is heading, so quick presses add up.
  const goal = (goals.get(pane) ?? pane.scrollTop) + by * px;
  goals.set(pane, Math.min(Math.max(goal, 0), pane.scrollHeight - pane.clientHeight));
  pane.scrollTo({ top: goals.get(pane), behavior: still ? 'auto' : 'smooth' });
  return true;
}

// The bar at a pane's side, while it scrolls.
for (const pane of panes) {
  const thumb = document.createElement('i');
  thumb.className = 'thumb';
  layer.append(thumb);
  let hide = 0;
  pane.addEventListener('scroll', () => {
    const box = boxOf(pane);
    if (!box) return;
    const size = pane.clientHeight / pane.scrollHeight;
    thumb.style.left = `${(box.x + box.w) * 100}%`;
    thumb.style.top = `${(box.y + (box.h * pane.scrollTop) / pane.scrollHeight) * 100}%`;
    thumb.style.height = `${box.h * size * 100}%`;
    thumb.dataset.on = '';
    clearTimeout(hide);
    hide = window.setTimeout(() => {
      delete thumb.dataset.on;
      goals.delete(pane);
    }, 500);
  });
}

function click() {
  const ring = document.createElement('i');
  ring.className = 'ring';
  ring.style.left = `${at.x * 100}%`;
  ring.style.top = `${at.y * 100}%`;
  layer.append(ring);
  setTimeout(() => ring.remove(), 400);
  const under = (els: HTMLElement[]) => els.find((el) => {
    const box = boxOf(el);
    return box && holds(box, at);
  });
  const win = under(all('[data-win]'));
  if (win) raise(win.dataset.win!);
  const hit = under(controls);
  if (hit) act(hit);
  used = false;
  typed = '';
  regions = [];
  draw();
}

// The apps.

const all = (selector: string) => [...stage.querySelectorAll<HTMLElement>(selector)];
const find = (selector: string) => stage.querySelector<HTMLElement>(selector)!;
const win = (app: string): HTMLElement | null => find(`[data-win="${app}"]`);
const select = (selector: string, i: string | undefined) => {
  for (const el of all(selector)) el.toggleAttribute('data-on', el.dataset.i === i);
};

// Each mode starts in an app that suits it. They sit side by side.
const spaceOf: Record<Mode, string> = { hints: 'mail', grid: 'photos', recursive: 'map', bisect: 'stars', scroll: 'guide' };
const spaces = Object.values(spaceOf);

function go(next: string) {
  if (!spaces.includes(next)) next = 'mail';
  if (next === space) return;
  space = next;
  demo.dataset.ready = '';
  layout();
  raise(next === 'mail' ? (find('[data-win][data-front]:not([data-shut])')?.dataset.win ?? 'mail') : next);
}

function layout() {
  for (const el of all('[data-space]')) {
    el.toggleAttribute('data-shut', el.dataset.space !== space);
    el.style.translate = `${(spaces.indexOf(el.dataset.space!) - spaces.indexOf(space)) * 100}%`;
  }
}

function raise(app: string) {
  if (space === 'mail') for (const el of all('[data-win]')) el.toggleAttribute('data-front', el.dataset.win === app);
  for (const el of all('.dock .t')) el.toggleAttribute('data-on', !win(el.dataset.app!)?.hasAttribute('data-shut'));
  part('app-name').textContent = app[0].toUpperCase() + app.slice(1);
}

function open(i: string | undefined) {
  select('.msg', i);
  select('article', i);
  goals.delete(part('letters'));
  part('letters').scrollTop = 0;
  find('.star').toggleAttribute('data-on', !!find('.msg[data-on]')?.hasAttribute('data-star'));
}

function act(el: HTMLElement) {
  const { do: what, app, i } = el.dataset;
  switch (what) {
    case 'sky':
      demo.dataset.sky = demo.dataset.sky === 'night' ? 'day' : 'night';
      break;
    case 'dock':
      go(app!);
      if (space !== 'mail') break;
      if (app === 'mail' && win('mail')!.hasAttribute('data-empty')) {
        for (const m of all('.msg')) m.hidden = false;
        win('mail')!.removeAttribute('data-empty');
        open('0');
      }
      win(app!)!.removeAttribute('data-shut');
      raise(app!);
      break;
    case 'close':
      win(app!)!.setAttribute('data-shut', '');
      raise(all('[data-win]:not([data-shut])')[0]?.dataset.win ?? 'desktop');
      break;
    case 'open':
      open(i);
      break;
    case 'flag':
      el.toggleAttribute('data-on');
      find('.msg[data-on]')?.toggleAttribute('data-star');
      break;
    case 'archive': {
      const gone = find('.msg[data-on]');
      if (gone) gone.hidden = true;
      const next = find('.msg:not([hidden])');
      win('mail')!.toggleAttribute('data-empty', !next);
      open(next?.dataset.i);
      break;
    }
    case 'play':
      win('music')!.toggleAttribute('data-playing');
      break;
    case 'track':
      select('.track', i);
      part('song').textContent = el.dataset.name!;
      win('music')!.setAttribute('data-playing', '');
      break;
    case 'pin':
      select('.pin', i);
      select('.place', i);
      break;
    case 'star':
      el.toggleAttribute('data-on');
      join();
      break;
    case 'photo':
      el.toggleAttribute('data-on');
      count();
      break;
    case 'task':
      el.toggleAttribute('data-on');
  }
}

function count() {
  const n = all('.shot[data-on]').length;
  part('picked').textContent = n ? `${n} selected` : '15 photos';
}

// Joins the lit stars next to each other.
function join() {
  const lit = all('.star-at').map((el) => el.hasAttribute('data-on'));
  for (const [i, line] of [...stage.querySelectorAll('.joins path')].entries()) {
    line.toggleAttribute('data-on', lit[i] && lit[(i + 1) % lit.length]);
  }
  find('[data-win="stars"]').toggleAttribute('data-whole', lit.every(Boolean));
}

// The tour.

let only: Mode | null = null; // the one mode it shows, or all of them

// A phone cuts off the sides of the map, so that stop has pins to spare.
const stops: { mode: Mode; go: string[] }[] = [
  { mode: 'hints', go: ['.play', '.task[data-i="3"]', '.msg[data-i="1"]'] },
  { mode: 'grid', go: ['.shot[data-i="8"]', '.shot[data-i="5"]'] },
  { mode: 'recursive', go: ['.pin[data-i="4"]', '.pin[data-i="0"]', '.pin[data-i="3"]', '.pin[data-i="1"]'] },
  { mode: 'bisect', go: ['.star-at[data-i="5"]', '.star-at[data-i="6"]'] },
  { mode: 'scroll', go: [] },
];

// The mode's default hotkey. Linux has none.
const hotkeyOf = (m: Mode) => (os() === 'linux' ? undefined : pickers.find((b) => b.dataset.mode === m)!.dataset.hotkey);

// The keys that put the cursor on a control.
function route(el: HTMLElement): string[] {
  const target = boxOf(el)!;
  const goal = middle(target);
  if (mode === 'grid') {
    const name = [...squares.children as HTMLCollectionOf<HTMLElement>].map((s) => s.dataset.name!).find((n) => holds(square(n), goal))!;
    const cell = square(name);
    const part = (from: number, size: number, to: number) => Math.min(Math.floor(((to - from) / size) * 3), 2);
    return [...name, inCell[part(cell.y, cell.h, goal.y) * 3 + part(cell.x, cell.w, goal.x)]];
  }
  const keys: string[] = [];
  let b = whole;
  do {
    const m = middle(b);
    const inX = m.x > target.x && m.x < target.x + target.w;
    const inY = m.y > target.y && m.y < target.y + target.h;
    // In bisect, cut only across the side that is still off. A target already
    // in the middle takes a quarter.
    const [key, keep] = Object.entries(cuts[mode!]!).find(
      ([, c]) => holds(within(b, c), goal) && (mode === 'recursive' || (inX && inY ? c.w < 1 && c.h < 1 : (c.w === 1) === inX && (c.h === 1) === inY)),
    )!;
    keys.push(key);
    b = within(b, keep);
  } while (!holds(target, middle(b)));
  return keys;
}

async function tour(p: Player) {
  leave();
  for (let stop = stops.find((s) => s.mode === (only ?? 'hints'))!; ; ) {
    last = stop.mode;
    armed = true;
    reset(stop.mode);
    go(spaceOf[stop.mode]);
    draw();
    p.tell();
    await p.sleep(750);
    const hotkey = hotkeyOf(last);
    if (hotkey) {
      p.show(hotkey);
      await p.sleep(120);
    }
    enter(stop.mode);
    p.tell();
    await p.sleep(1100);
    const targets = stop.go.map(find).filter(boxOf);
    for (const el of stop.mode === 'recursive' ? targets.slice(0, 2) : targets) {
      const keys = stop.mode === 'hints' ? [...hints.find((h) => h.el === el)!.label] : route(el);
      for (const key of keys) await p.tap(key, stop.mode === 'hints' ? 480 : 560);
      await p.sleep(250);
      await p.tap('Shift+L', 1100);
    }
    if (stop.mode === 'scroll') {
      for (let i = 0; i < 6; i++) await p.tap('j', 130);
      await p.sleep(500);
      for (const [key, ms] of [['d', 1000], ['d', 1000], ['d', 1200], ['u', 900], ['g', 160], ['g', 1300]] as const) await p.tap(key, ms);
    }
    await p.tap('Escape', 600);
    stop = stops[only ? stops.findIndex((s) => s.mode === only) : (stops.indexOf(stop) + 1) % stops.length];
  }
}

// An app as the tour expects to find it.
function reset(next: Mode) {
  if (next === 'grid') {
    for (const el of all('.shot')) el.toggleAttribute('data-on', el.dataset.i === '1');
    count();
  }
  if (next === 'recursive') act(find('.pin[data-i="2"]'));
  if (next === 'scroll') {
    goals.clear();
    part('book').scrollTop = 0;
    moveTo({ x: 0.62, y: 0.5 });
  }
  if (next === 'bisect') {
    for (const el of all('.star-at')) el.toggleAttribute('data-on', Number(el.dataset.i) < 5);
    join();
  }
}

const lines: Record<Mode, [tour: string, start: string, used: string]> = {
  hints: ['Every control gets a label. Type it to go there.', 'Type any label you see.', 'Press Shift L to click, or type another label.'],
  grid: ['Type the two letters of a cell, then a letter inside it.', 'Type the two letters of any cell.', 'A letter picks a spot in the cell. Shift L clicks.'],
  recursive: ['Pick the cell your target is in, then repeat.', 'Press the key of the cell you want.', 'Shift L clicks. Backspace goes back a step.'],
  bisect: ['Keep the part your target is in, then repeat.', 'h j k l keep a half, y u b n a quarter.', 'Shift L clicks. Backspace goes back a step.'],
  scroll: ['j and k scroll whatever is under the cursor.', 'Press j and k, or d and u for more.', 'd and u go further, and gg goes back to the top.'],
};

const player = new Player(demo, {
  press,
  tour,
  lit(): { live: string[]; bound: string[] } {
    if (!mode) {
      const bound = armed ? (hotkeyOf(last) ?? '').split('+').map((k) => (k === 'Primary' ? primary() : k.length === 1 ? k.toLowerCase() : k)) : [];
      return { live: player.driver === 'reader' ? ['Space'] : [], bound };
    }
    const live = {
      hints: () => hints.filter((h) => h.label.startsWith(typed)).map((h) => h.label[typed.length]),
      grid: () => (regions.length ? [...inCell] : [...squares.children as HTMLCollectionOf<HTMLElement>].map((s) => s.dataset.name!).filter((n) => n.startsWith(typed)).map((n) => n[typed.length])),
      recursive: () => Object.keys(cuts.recursive!),
      bisect: () => Object.keys(cuts.bisect!),
      scroll: () => [...'jkdug'],
    }[mode]();
    return { live: used && mode !== 'scroll' ? [...live, 'Shift', 'l'] : live, bound: [] };
  },
  idle: () => !mode,
  begin() {
    // The pictures a demo of one mode did without.
    if (demo.dataset.rest) demo.style.cssText += `; ${demo.dataset.rest}`;
    delete demo.dataset.rest;
    enter(last);
  },
  click(x, y) {
    moveTo({ x, y });
    if (mode !== 'scroll') click();
    if (!mode) enter(last);
  },
  say(driver, focused) {
    if (driver === 'tour') return lines[last][0];
    if (!focused) return 'Click the desktop to keep going.';
    if (!mode) return 'You left the mode. Press Space to start it again.';
    return lines[mode][used ? 2 : 1];
  },
});

export const picks = new EventTarget();

// Shows one mode, or all of them in turn. A reader at the keys keeps them.
export function follow(next: Mode | null) {
  only = next;
  if (player.driver === 'reader' && player.focused && mode) {
    if (next) enter(next);
    player.tell();
  } else if (next && next !== last) {
    player.play();
  }
}

// The real hotkeys. The one for hints works anywhere on the landing page, and
// the rest, which browsers use too, only while the reader is at the keys.
const trial = document.querySelector<HTMLButtonElement>('[data-try-hotkey]');
if (trial) {
  const turn = document.querySelector<HTMLElement>('[data-turn]')!;
  const say = demo.querySelector<HTMLElement>('[data-say]')!;
  const start = (next: Mode) => {
    if (boxOut()) scrollTo({ top: 0, behavior: still ? 'instant' : 'smooth' });
    last = next;
    player.take();
    picks.dispatchEvent(new CustomEvent('pick', { detail: next }));
  };
  const boxOut = () => {
    const { top, bottom } = stage.getBoundingClientRect();
    return bottom < 120 || top > innerHeight - 120;
  };
  const keys: Record<string, Mode> = { Space: 'hints', KeyG: 'grid', KeyC: 'recursive', KeyB: 'bisect', KeyS: 'scroll' };
  trial.addEventListener('click', () => start('hints'));
  addEventListener('keydown', (event) => {
    const held = os() === 'linux' ? event.ctrlKey && event.altKey && !event.shiftKey : event.shiftKey && !event.altKey && (os() === 'mac' ? event.metaKey && !event.ctrlKey : event.ctrlKey && !event.metaKey);
    const next = keys[event.code];
    if (!held || !next || document.querySelector('dialog[open]')) return;
    if (next !== 'hints' && !(player.driver === 'reader' && player.focused)) return;
    event.preventDefault();
    start(next);
  });
  // What to press next, where the button was.
  const tell = () => {
    const mine = player.driver === 'reader' && player.focused;
    trial.hidden = mine;
    turn.hidden = !mine;
    if (mine) turn.textContent = say.textContent;
  };
  new MutationObserver(tell).observe(say, { childList: true, characterData: true, subtree: true });
  for (const on of ['focus', 'blur']) stage.addEventListener(on, tell);
}

// A mode picked in the bar. The story scrolls to it.
for (const b of pickers) {
  b.addEventListener('click', () => {
    last = b.dataset.mode as Mode;
    player.take();
    picks.dispatchEvent(new CustomEvent('pick', { detail: last }));
  });
}

moveTo(at);
layout();
raise('mail');
join();
new ResizeObserver(draw).observe(stage);
// A page with one demo shows one mode.
const alone = document.body.dataset.only as Mode | undefined;
if (alone) {
  only = last = alone;
  go(spaceOf[alone]);
}
player.start();
if (still) enter(alone ?? 'hints');
