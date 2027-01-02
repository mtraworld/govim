// What the landing page's config builder can add, and the lines each one
// writes. Keep the syntax in step with docs/guide/recipes.md.
import type { Os } from './scripts/os';

export type Pick = { key?: string; option?: string };
export type Line = { table: string; name: string; value: string; id: string };
export type Feature = {
  id: string;
  group: string;
  name: string;
  text: string;
  doc: [file: string, anchor: string];
  // The suggested key. One bound inside a mode needs no modifier.
  key?: string;
  inMode?: boolean;
  // Keys the lines name that the reader cannot change here.
  keys?: string[];
  options?: [name: string, value: string][];
  // The systems it works on, when not all of them.
  only?: Os[];
};

const recipes = 'guide/recipes.md';
const reference = 'reference/configuration.md';

export const themes: Record<string, string[]> = {
  // surface, accent, accent_alt and text
  Indigo: ['#0A1338', '#6E82D6', '#8FA2F0', '#E8EEFF'],
  Ember: ['#3A130B', '#F0814F', '#F7A57D', '#FFF0E8'],
  Moss: ['#0B2A1B', '#4DB883', '#7FD3A8', '#E6FBEF'],
  Paper: ['#FFFDF5', '#B9A26A', '#A48B4C', '#2B2413'],
};

export const features: Feature[] = [
  { id: 'modes', group: 'Start here', name: 'Mode keys', text: 'Linux has no hotkeys until you bind some. These open the five modes. If your desktop uses one of them already, change it in the file.', doc: ['guide/getting-started.md', 'linux'], keys: ['Ctrl+Alt+Space', 'G', 'C', 'B', 'S'], only: ['linux'] },
  { id: 'click', group: 'Clicking', name: 'Click on the last letter', text: 'Typing a label clicks it, so you skip Shift L. This replaces the plain hints that use the same key.', doc: [recipes, 'click-as-soon-as-a-hint-is-typed'], key: 'Primary+Shift+Space' },
  { id: 'return', group: 'Clicking', name: 'Click with Return', text: 'In hints, Return clicks and Alt Return double clicks. Shift L keeps working.', doc: [recipes, 'click-with-return'], keys: ['Enter', 'Alt+Enter'] },
  { id: 'select', group: 'Clicking', name: 'Right click with Alt', text: 'Hold Alt on the last letter of a label to right click there, or Ctrl to copy its text.', doc: [reference, 'select-with-modifiers'], keys: ['Alt', 'Ctrl'] },
  { id: 'marker', group: 'Clicking', name: 'Show each click', text: 'Draws a ring where a click lands. For screen shares and recordings.', doc: [reference, 'mouse_action_indicator'] },
  { id: 'snap', group: 'Moving', name: 'Snap to a control', text: 'Get close with the recursive grid, then press this. The cursor lands on the nearest button or link.', doc: [recipes, 'land-a-grid-selection-on-the-element'], key: 'Tab', inMode: true },
  { id: 'walk', group: 'Moving', name: 'Walk between controls', text: 'Steps from one control to the next, left, down, up or right. Hold the key to keep going.', doc: [recipes, 'walk-from-element-to-element'], keys: ['Primary+Alt+Shift+H', 'J', 'K', 'L'] },
  { id: 'glide', group: 'Moving', name: 'Glide with the arrows', text: 'Holding an arrow moves the cursor smoothly, and faster the longer you hold. Without this, each press moves it 10 pixels.', doc: [reference, 'held_repeat'] },
  { id: 'monitors', group: 'Moving', name: 'Switch monitors', text: 'Shows a number on each display. Type it and the cursor moves there.', doc: ['guide/using-neru.md', 'several-monitors'], key: 'Primary+Shift+M' },
  { id: 'smooth', group: 'Moving', name: 'Animate the cursor', text: 'The cursor travels to its target, so you can follow it with your eyes. Without this, it appears there at once.', doc: [reference, 'smooth_cursor'] },
  { id: 'vim', group: 'Text', name: 'Vim mode', text: 'Puts a vim cursor in the text of the focused window. Move, search, select and copy without the mouse.', doc: ['guide/using-neru.md', 'vim'], key: 'Primary+Shift+V' },
  { id: 'copy', group: 'Text', name: "Copy a label's text", text: 'Opens hints that copy. Type a label and the text of that button, link or file is on your clipboard.', doc: ['reference/cli.md', 'neru-action-copy_text'], key: 'Primary+Shift+Y' },
  { id: 'strategy', group: 'Hints', name: 'Read the screen', text: 'For apps that do not report their buttons. Neru then finds them in a picture of the window.', doc: [reference, 'hints.strategy'], options: [['OCR', 'vision'], ['Shapes', 'contour'], ['Layout', 'segment']] },
  { id: 'refresh', group: 'Hints', name: 'Keep hints up to date', text: 'Hints scan again when a menu opens or a page changes, without closing.', doc: [reference, 'auto-refresh-options'] },
  { id: 'letters', group: 'Hints', name: 'Label letters', text: 'The default is the home row of a QWERTY keyboard. Both hands keeps it, and two-letter labels then use one key from each hand.', doc: [reference, 'hints.hint_characters'], options: [['Both hands', 'halves'], ['Colemak', 'arstneio'], ['Left hand', 'asdfqwert'], ['Right hand', 'jkl;uiop']] },
  { id: 'menubar', group: 'Hints', name: 'Menu bar and Dock', text: 'Hints also cover the menu bar and the Dock, whichever app you are in.', doc: [reference, 'hints-options'], only: ['mac'] },
  { id: 'share', group: 'Hints', name: 'Hide while you share', text: 'The people on your call do not see the labels. Newer versions of macOS limit this.', doc: ['reference/cli.md', 'neru-toggle-screen-share'], only: ['mac', 'win'] },
  { id: 'colors', group: 'Hints', name: 'Colors', text: 'A few colors set the look of every overlay. Light and dark can differ.', doc: [reference, 'theme'], options: Object.keys(themes).filter((t) => t !== 'Indigo').map((t) => [t, t]) },
];

// A suggested key on this system. Linux gets Ctrl+Alt, as for the five modes,
// because Ctrl+Shift+V pastes in a terminal.
export const keyOn = (key: string, os: Os) => (os === 'linux' ? key.replace(/^Primary\+Shift\+(\w+)$/, 'Ctrl+Alt+$1') : key);

// A key under one name. It has several, as in internal/domain/keyvocab: Enter is
// Return, and Primary+Shift+A is Shift+Cmd+A on a Mac.
const aliases: Record<string, string> = { enter: 'return', esc: 'escape', backspace: 'delete', command: 'cmd', super: 'cmd', meta: 'cmd', control: 'ctrl', option: 'alt' };
export function keyName(name: string, os: Os): string {
  const parts = name.replace(/^["']|["']$/g, '').toLowerCase().split('+').map((k) => (k === 'primary' ? (os === 'mac' ? 'cmd' : 'ctrl') : (aliases[k] ?? k)));
  return [...parts.slice(0, -1).sort(), parts.at(-1)].join('+');
}

const quote = (s: string) => `"${s}"`;

function linesOf(id: string, { key = '', option = '' }: Pick): [table: string, name: string, value: string][] {
  const bind = (table: string, k: string, step: string): [string, string, string] => [table, quote(k), quote(step)];
  switch (id) {
    case 'modes':
      return [bind('hotkeys', 'Ctrl+Alt+Space', 'hints'), bind('hotkeys', 'Ctrl+Alt+G', 'grid'), bind('hotkeys', 'Ctrl+Alt+C', 'recursive_grid'), bind('hotkeys', 'Ctrl+Alt+B', 'bisect'), bind('hotkeys', 'Ctrl+Alt+S', 'scroll')];
    case 'click':
      return [bind('hotkeys', key, 'hints --action left_click')];
    case 'return':
      return [bind('hints.hotkeys', 'Enter', 'action left_click'), bind('hints.hotkeys', 'Alt+Enter', 'action left_click,left_click')];
    case 'select':
      return [['hints.select_with', 'alt', quote('action right_click')], ['hints.select_with', 'ctrl', '["action copy_text", "idle"]']];
    case 'menubar':
      return [['hints', 'include_menubar_hints', 'true'], ['hints', 'include_dock_hints', 'true']];
    case 'share':
      return [['general', 'hide_overlay_in_screen_share', 'true']];
    case 'marker':
      return [['mouse_action_indicator', 'enabled', 'true']];
    case 'snap':
      return [bind('recursive_grid.hotkeys', key, 'action snap')];
    case 'walk':
      return [...Object.entries({ H: 'left', J: 'down', K: 'up', L: 'right' }).map(([k, to]) => bind('hotkeys', `Primary+Alt+Shift+${k}`, `action snap --direction ${to}`)), ['held_repeat', 'enabled', 'true']];
    case 'glide':
      return [['held_repeat', 'enabled', 'true'], ['held_repeat', 'accel_enabled', 'true']];
    case 'monitors':
      return [bind('hotkeys', key, 'monitor_select'), ['monitor_select', 'enabled', 'true']];
    case 'smooth':
      return [['smooth_cursor', 'move_mouse_enabled', 'true']];
    case 'vim':
      return [bind('hotkeys', key, 'vim')];
    case 'copy':
      return [bind('hotkeys', key, 'hints --action copy_text')];
    case 'strategy':
      return [['hints', 'strategy', quote(option)]];
    case 'refresh':
      return [['hints.auto_refresh', 'enabled', 'true']];
    case 'letters':
      return [option === 'halves' ? ['hints', 'label_alternation', quote(option)] : ['hints', 'hint_characters', quote(option)]];
    case 'colors':
      return ['surface', 'accent', 'accent_alt', 'text'].map((name, i) => ['theme.dark', name, quote(themes[option][i])]);
  }
  return [];
}

// Whether a feature has this key as a global hotkey.
export const binds = (id: string, pick: Pick, key: string, os: Os) =>
  linesOf(id, pick).some(([table, name]) => table === 'hotkeys' && keyName(name, os) === keyName(key, os));

// The default hints key. Binding another key to hints takes this one away, so
// the file has to name it again.
export const hintsKey = 'Primary+Shift+Space';

// The whole file, one table after another. A table must not appear twice.
export function compile(on: Map<string, Pick>, os: Os): Map<string, Line[]> {
  const same = (a: Line, b: Line) => a.table === b.table && (a.table.endsWith('hotkeys') ? keyName(a.name, os) === keyName(b.name, os) : a.name === b.name);
  const all = features.flatMap(({ id }) => {
    const pick = on.get(id);
    return pick ? linesOf(id, pick).map(([table, name, value]) => ({ table, name, value, id })) : [];
  });
  // A key the reader gave to something else is not a mode key any more.
  const lines = all.filter((l) => l.id !== 'modes' || !all.some((m) => m.id !== 'modes' && same(m, l)));
  const bound = lines.filter((l) => l.table === 'hotkeys');
  const moved = bound.find((l) => l.value.startsWith('"hints'));
  if (os !== 'linux' && moved && !bound.some((l) => keyName(l.name, os) === keyName(hintsKey, os))) {
    lines.unshift({ table: 'hotkeys', name: quote(hintsKey), value: '"hints"', id: moved.id });
  }
  const tables = new Map<string, Line[]>();
  for (const name of ['hotkeys', 'hints', ...lines.map((l) => l.table)]) {
    const own = lines.filter((l, i) => l.table === name && lines.findIndex((m) => same(m, l)) === i);
    if (own.length) tables.set(name, own);
  }
  return tables;
}
