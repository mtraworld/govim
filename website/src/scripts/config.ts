// The config the reader is putting together, one for the whole site. The
// builder adds features, the guides add their examples, and every page shows
// the same file. It stays in this browser.
import { type Pick, compile, features, hintsKey, keyName, keyOn } from '../features';
import { onOs, os } from './os';

export type Block = { id: string; title: string; toml: string };
// One setting. `from` is the feature or block it belongs to.
export type Entry = { name: string; value: string; note?: string; from: string };
export type Section = { head: string; entries: Entry[] };

const store = 'neru-config';
const picked = new Map<string, Pick>();
let blocks: Block[] = [];
let offered = false; // the mode keys, which a Linux config needs first
const listeners: (() => void)[] = [];

function read() {
  try {
    const saved = JSON.parse(localStorage.getItem(store) ?? '{}');
    picked.clear();
    for (const [id, pick] of saved.features ?? []) if (features.some((f) => f.id === id)) picked.set(id, pick);
    blocks = saved.blocks ?? [];
    offered = !!saved.offered;
  } catch {}
}

function changed(keep = true) {
  if (keep) {
    try {
      localStorage.setItem(store, JSON.stringify({ features: [...picked], blocks, offered }));
    } catch {}
  }
  for (const run of listeners) run();
}

export const available = (id: string) => features.find((f) => f.id === id)!.only?.includes(os()) ?? true;
// A suggested key follows the system. One the reader chose stays.
export function suited(id: string, pick: Pick): Pick {
  const key = features.find((f) => f.id === id)!.key;
  return key && (pick.key === key || pick.key === keyOn(key, 'linux')) ? { ...pick, key: keyOn(key, os()) } : pick;
}
export const active = () => new Map([...picked].filter(([id]) => available(id)).map(([id, pick]) => [id, suited(id, pick)]));
export const added = () => blocks;
export const has = (id: string) => blocks.some((b) => b.id === id);
// What the reader added, so not the keys a Linux config starts with.
export const count = () => blocks.length + [...active().keys()].filter((id) => id !== 'modes').length;
export const onConfig = (run: () => void) => listeners.push(run);

export function setFeature(id: string, pick: Pick | undefined) {
  if (pick) picked.set(id, { ...pick });
  else picked.delete(id);
  if (id === 'modes') offered = true;
  changed();
}

export function setBlock(block: Block, yes: boolean) {
  blocks = blocks.filter((b) => b.id !== block.id);
  if (yes) blocks.push(block);
  changed();
}

export function clear() {
  picked.clear();
  blocks = [];
  offered = os() === 'linux'; // empty stays empty
  changed();
}

// Linux has no hotkeys of its own, so its config starts with some.
function offer() {
  if (os() !== 'linux' || offered) return;
  picked.set('modes', {});
}

// Whether every bracket and string that opens in the text also closes.
function whole(text: string): boolean {
  const bare = text.replace(/"""[^]*?"""|'''[^]*?'''/g, '').replace(/"(?:[^"\\\n]|\\.)*"|'[^'\n]*'/g, '').replace(/#.*$/gm, '');
  return !/"""|'''/.test(bare) && (bare.match(/[[{]/g)?.length ?? 0) <= (bare.match(/[\]}]/g)?.length ?? 0);
}

// An example from the docs as sections. A comment stays with the setting it
// comes before or after.
export function parse({ id, toml }: Block): Section[] {
  const sections: Section[] = [];
  let note = '';
  const lines = toml.split('\n');
  for (let i = 0; i < lines.length; i++) {
    const line = lines[i];
    const head = line.match(/^\s*(\[\[?[^\]]+\]\]?)\s*(?:#.*)?$/)?.[1];
    if (head) {
      sections.push({ head, entries: [] });
      note = '';
    } else if (/^\s*#/.test(line)) {
      note += `${line.trim()}\n`;
    } else {
      const entry = line.match(/^\s*((?:"(?:[^"\\]|\\.)*"|'[^']*'|[\w-]+)(?:\s*\.\s*(?:"[^"]*"|[\w-]+))*)\s*=\s*(.*)$/);
      if (!entry || !sections.length) continue;
      let value = entry[2].trimEnd();
      while (!whole(value) && i + 1 < lines.length) value += `\n${lines[++i]}`;
      sections.at(-1)!.entries.push({ name: entry[1], value, note, from: id });
      note = '';
    }
  }
  return sections;
}

// Whether two settings of a table are the same one.
const nameIn = (head: string, name: string) => (head.endsWith('hotkeys]') ? keyName(name, os()) : name);
const same = (head: string, a: Entry, b: Entry) => nameIn(head, a.name) === nameIn(head, b.name);

// Two inline tables of one name, such as the hotkeys of an app, as one.
function both(a: Entry, b: Entry): Entry {
  if (![a, b].every((e) => e.value.startsWith('{'))) return b;
  const head = a.name === 'hotkeys' ? '[hotkeys]' : '';
  const pairs = new Map<string, string>();
  for (const { value } of [a, b]) {
    for (const [pair, name] of value.matchAll(/("(?:[^"\\]|\\.)*"|[\w-]+)\s*=\s*(?:"(?:[^"\\]|\\.)*"|'[^']*'|\[[^\]]*\]|[^\s,}]+)/g)) pairs.set(nameIn(head, name), pair);
  }
  return { ...b, value: `{\n    ${[...pairs.values()].join(',\n    ')}\n}` };
}

// Puts a section into a list, where a table comes once and the last one to set
// a key wins.
function join(into: Section[], section: Section) {
  const table = into.find((t) => t.head === section.head);
  if (!table) return into.push({ head: section.head, entries: [...section.entries] });
  for (const entry of section.entries) {
    const at = table.entries.findIndex((e) => same(table.head, e, entry));
    if (at >= 0) table.entries[at] = both(table.entries[at], entry);
    else table.entries.push(entry);
  }
}

// An array table, [[app_configs]], with the tables below that belong to it.
// Two for the same app are one.
type Item = { name: string; app?: string; sections: Section[] };

// Whether an example has this hotkey table with nothing in it, which turns off
// the default keys. That only works while the table stays empty.
const clears = (block: Block, head: string) => head.endsWith('hotkeys]') && parse(block).some((s) => s.head === head && !s.entries.length);

// Everything as one file.
export function merge(chosen: Map<string, Pick>, extra: Block[]): Section[] {
  const tables: Section[] = [...compile(chosen, os())].map(([table, lines]) => ({
    head: `[${table}]`,
    entries: lines.map(({ name, value, id }) => ({ name, value, from: id })),
  }));
  const items: Item[] = [];
  for (const block of extra) {
    let item: Item | undefined;
    for (const section of parse(block)) {
      const name = section.head.replace(/[[\]]/g, '');
      if (section.head.startsWith('[[')) {
        const app = section.entries.find((e) => e.name === 'bundle_id')?.value;
        item = app ? items.find((i) => i.name === name && i.app === app) : undefined;
        if (!item) items.push((item = { name, app, sections: [] }));
      } else if (!item || !name.startsWith(`${item.name}.`)) item = undefined;
      join(item?.sections ?? tables, section);
    }
  }
  const empty = (t: Section) => extra.some((block) => clears(block, t.head));
  for (const t of tables) if (empty(t)) t.entries = [];
  // A key for another way to open hints takes the default one away.
  const hotkeys = tables.find((t) => t.head === '[hotkeys]');
  const moved = hotkeys?.entries.find((e) => /^"hints\b/.test(e.value));
  const named = hotkeys?.entries.some((e) => keyName(e.name, os()) === keyName(hintsKey, os()) || /^"hints"/.test(e.value));
  if (os() !== 'linux' && moved && !named) hotkeys!.entries.unshift({ name: `"${hintsKey}"`, value: '"hints"', from: moved.from });
  return [...tables.filter((t) => t.entries.length || empty(t)), ...items.flatMap((i) => i.sections)];
}

export const sections = () => merge(active(), blocks);

export const textOf = (all: Section[]) =>
  all.map(({ head, entries }) => [head, ...entries.map((e) => `${e.note ?? ''}${e.name} = ${e.value}`)].join('\n')).join('\n\n');

// A value without the comment after it.
const bare = (value: string) => value.replace(/^((?:"(?:[^"\\\n]|\\.)*"|'[^'\n]*'|[^"'#])*)#.*$/gm, '$1').replace(/\s+/g, '');

// What a feature or a block asked for and did not get, since another one sets
// it, as a sentence for the reader.
function taken(asked: Section[], id: string): string {
  const all = sections();
  const byOwner = new Map<string, string[]>();
  const empty = new Set<string>();
  for (const { head, entries } of asked) {
    const clearing = entries.length && blocks.find((b) => clears(b, head));
    if (clearing) {
      empty.add(`"${clearing.title}" keeps ${head} empty, so the keys there are left out.`);
      continue;
    }
    for (const e of entries) {
      const set = all.find((t) => t.head === head)?.entries.find((o) => same(head, o, e));
      if (!set || set.from === id || bare(set.value) === bare(e.value)) continue;
      const { from } = set;
      const recipe = blocks.find((b) => b.id === from)?.title;
      const name = recipe ?? features.find((f) => f.id === from)!.name;
      const mine = blocks.find((b) => b.id === id)?.title ?? features.find((f) => f.id === id)?.name;
      const owner = name === mine && recipe ? `The example "${name}"` : `"${name}"`;
      byOwner.set(owner, [...(byOwner.get(owner) ?? []), e.name.replaceAll('"', '')]);
    }
  }
  return [...empty, ...[...byOwner].map(([owner, names]) => `${owner} sets ${names.join(' and ')} instead.`)].join(' ');
}
export const blockTaken = (block: Block) => taken(parse(block).filter((s) => !s.head.startsWith('[[')), block.id);
export function featureTaken(id: string): string {
  const pick = active().get(id);
  // The mode keys step aside for a key the reader gave to something else, and
  // the line for plain hints is only there when nothing else has that key.
  if (!pick || (id === 'modes' && !blocks.some((b) => clears(b, '[hotkeys]')))) return '';
  const own = merge(new Map([[id, pick]]), []).map((s) => ({ ...s, entries: s.entries.filter((e) => e.value !== '"hints"') }));
  return taken(own, id);
}

read();
offer();
onOs(() => {
  offer();
  changed(false);
});
// Another tab of the site changed it.
addEventListener('storage', (event) => {
  if (event.key !== store) return;
  read();
  offer();
  changed(false);
});
