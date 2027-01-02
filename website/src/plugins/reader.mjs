// What the site adds to docs/ for the person reading: keys drawn as keys, parts
// marked with the system they are for, an address for each option and flag, and
// TOML that can go into a config. GitHub still shows the Markdown as written.
import fs from 'node:fs';
import path from 'node:path';
import { repoRoot } from '../site.mjs';

const schemaPath = path.join(repoRoot, 'schemas/config.schema.json');
const schema = fs.existsSync(schemaPath) ? JSON.parse(fs.readFileSync(schemaPath, 'utf8')) : null;

const element = (name, props, children) => ({ type: 'site', data: { hName: name, hProperties: props }, children });
const text = (value) => ({ type: 'text', value });
const textOf = (node) => node.value ?? (node.children ?? []).map(textOf).join('');

export const isGuide = (rel) => rel.startsWith('guide/') || rel.startsWith('concepts/');

// Keys

const modifiers = ['Primary', 'Cmd', 'Ctrl', 'Alt', 'Shift', 'Option', 'Super'];
const names = [...modifiers, 'Enter', 'Return', 'Escape', 'Space', 'Tab', 'Backspace', 'Delete'];

// Primary is a name for config files. A reader is shown the key it stands for.
function cap(name, sys) {
  const key = (...label) => element('kbd', { className: ['key'] }, label);
  if (name !== 'Primary') return key(text(name.length === 1 ? name.toUpperCase() : name));
  if (sys) return key(text(sys === 'mac' ? 'Cmd' : 'Ctrl'));
  return key(
    element('span', { 'data-no-os': '', 'data-pagefind-ignore': '' }, [text('Cmd/Ctrl')]),
    element('span', { 'data-for': 'mac' }, [text('Cmd')]),
    element('span', { 'data-for': 'win linux', 'data-pagefind-ignore': '' }, [text('Ctrl')]),
  );
}

// Inline code that is only a key or a chord. Modifiers alone stay as the file
// has them. "Primary+Alt+H on macOS" is the same key for every reader.
export function keycap(node, next) {
  const keys = node.value.split('+');
  const chord = keys.length > 1 && keys.slice(0, -1).every((k) => modifiers.includes(k)) && !modifiers.includes(keys.at(-1)) && /^(\w|[A-Z]\w+)$/.test(keys.at(-1));
  const alone = keys.length === 1 && names.includes(keys[0]) && keys[0] !== 'Primary';
  if (!chord && !alone) return;
  const sys = ids[next?.value?.match(/^\s+on (macOS|Windows|Linux)\b/)?.[1]];
  // "Primary+Shift+Space, where Primary is ..." needs the name it explains.
  const named = /^,\s+where\s+$/.test(next?.value ?? '');
  const { hName, hProperties } = element('span', { className: ['chord'] }).data;
  const caps = keys.map((k) => (named && k === 'Primary' ? element('kbd', { className: ['key'] }, [text(k)]) : cap(k, sys)));
  Object.assign(node, { type: 'site', value: undefined, data: { hName, hProperties }, children: caps });
}

// Systems

const ids = { macOS: 'mac', Windows: 'win', Linux: 'linux' };

// "macOS and Windows" as "mac win", or nothing when it names anything else.
function systems(label) {
  const parts = label.replace(/:$/, '').split(/,? and |, /);
  return parts.every((p) => ids[p]) ? parts.map((p) => ids[p]).join(' ') : undefined;
}

function systemOf(node, next) {
  // "On Linux, ..." with nothing in it about the others. A paragraph has to be
  // that one sentence, since the next may be for everyone.
  if (node.type === 'paragraph' || node.type === 'containerDirective') {
    const said = textOf(node).trim();
    // "Windows:" before a block.
    if (said.endsWith(':') && systems(said)) return systems(said);
    const on = (node.type === 'containerDirective' || !/[.:]\s+\S/.test(said)) && said.match(/^On (macOS|Windows|Linux)\b/)?.[1];
    return on && Object.keys(ids).every((name) => name === on || !said.includes(name)) ? ids[on] : undefined;
  }
  if (node.type === 'heading') {
    const title = textOf(node);
    // A section can also open with "macOS only."
    const only = next?.type === 'paragraph' && textOf(next).match(/^(\w+) only\./)?.[1];
    // An error message only one system gives, which the text opens with.
    const error = /^["“]/.test(title) && next?.type === 'paragraph' ? textOf(next).match(/^(?:On )?(macOS|Windows|Linux)\b/)?.[1] : undefined;
    return systems(title) ?? (only && systems(only)) ?? systems(error ?? '') ?? systems(title.match(/(?:\((\w+)\)|\bon (\w+))$/)?.slice(1).find(Boolean) ?? '');
  }
  if (node.type === 'listItem') {
    const lead = node.children[0]?.children?.[0];
    return lead?.type === 'strong' && textOf(lead).endsWith(':') ? systems(textOf(lead)) : undefined;
  }
  if (node.type === 'code') {
    if (node.lang === 'powershell') return 'win';
    // The same step for the other shells comes right before the PowerShell one.
    return systems(node.value.match(/^# ?(.+)/)?.[1] ?? '') ?? (next?.type === 'code' && next.lang === 'powershell' && node.lang === 'bash' ? 'mac linux' : undefined);
  }
}

// The systems a marked block is for, or a list whose every item is marked.
function shownOn(node) {
  const own = node.data?.hProperties?.['data-sys'];
  if (own || node.type !== 'list') return own;
  const each = node.children.map(shownOn);
  return each.every(Boolean) ? [...new Set(each.join(' ').split(' '))].join(' ') : undefined;
}

// Marks list items and code, and wraps a section whose heading names a system.
export function markSystems(tree) {
  let marked = false;
  const walk = (parent) => {
    for (let i = 0; i < parent.children.length; i++) {
      const node = parent.children[i];
      const sys = systemOf(node, parent.children[i + 1]);
      if (sys) marked = true;
      if (sys && node.type === 'listItem') {
        // A reader who sees one item needs no bullet and no "macOS:" before it.
        const rest = node.children[0].children[1];
        const own = parent.children.every((n) => systemOf(n)) && parent.children.filter((n) => systemOf(n).split(' ').some((s) => sys.includes(s))).length === 1;
        node.data = { ...node.data, hProperties: { ...node.data?.hProperties, 'data-sys': sys, ...(own && { 'data-only': '' }), ...(own && /^\s*[a-z]/.test(rest?.value ?? '') && { 'data-start': '' }) } };
      } else if (sys && node.type === 'paragraph') {
        node.data = { ...node.data, hProperties: { ...node.data?.hProperties, 'data-sys': sys } };
      } else if (sys && ['code', 'containerDirective'].includes(node.type)) {
        parent.children[i] = element('div', { 'data-sys': sys }, [node]);
      } else if (sys && node.type === 'heading' && parent === tree) {
        let end = i + 1;
        while (end < tree.children.length && !(tree.children[end].type === 'heading' && tree.children[end].depth <= node.depth)) end++;
        tree.children.splice(i, end - i, element('section', { 'data-sys': sys, ...(systems(textOf(node)) && { 'data-named': '' }) }, tree.children.slice(i, end)));
      } else if (node.children && ['list', 'listItem', 'blockquote'].includes(node.type)) {
        walk(node);
      }
    }
    // A paragraph that leads into steps goes where they go.
    parent.children.forEach((node, i) => {
      if (node.type !== 'paragraph' || node.data?.hProperties?.['data-sys'] || !textOf(node).trim().endsWith(':')) return;
      const rest = parent.children.slice(i + 1);
      const end = rest.findIndex((n) => !shownOn(n));
      const on = new Set(rest.slice(0, end < 0 ? undefined : end).flatMap((n) => shownOn(n).split(' ')));
      if (on.size && on.size < 3) node.data = { ...node.data, hProperties: { ...node.data?.hProperties, 'data-sys': [...on].join(' ') } };
    });
  };
  walk(tree);
  if (!marked) return;
  // A heading with nothing under it but other systems' sections.
  for (let i = tree.children.length - 1; i >= 0; i--) {
    const node = tree.children[i];
    if (node.type !== 'heading') continue;
    let end = i + 1;
    while (end < tree.children.length && !(tree.children[end].type === 'heading' && tree.children[end].depth <= node.depth)) end++;
    const on = tree.children.slice(i + 1, end).map(shownOn);
    if (!on.length || !on.every(Boolean)) continue;
    const all = [...new Set(on.join(' ').split(' '))];
    if (all.length < 3) tree.children.splice(i, end - i, element('section', { 'data-sys': all.join(' ') }, tree.children.slice(i, end)));
  }
  const name = (id, label) => element('b', { 'data-for': id }, [text(label)]);
  tree.children.unshift(
    element('p', { className: ['sys-note'], 'data-pagefind-ignore': '' }, [
      element('span', { 'data-sys-one': '' }, [text('Steps for '), name('mac', 'macOS'), name('win', 'Windows'), name('linux', 'Linux'), text('. ')]),
      element('span', { 'data-sys-every': '' }, [text('Steps for every system. ')]),
      element('button', { type: 'button', 'data-sys-all': '' }, [text('Show every system')]),
    ]),
  );
}

// Options and flags

// The options of a table named in the schema, such as hints.vision.
function optionsOf(table) {
  let at = schema;
  for (const part of table.split('.')) {
    at = at?.properties?.[part] ?? (typeof at?.additionalProperties === 'object' ? at.additionalProperties : undefined);
    if (at?.$ref) at = schema.definitions[at.$ref.split('/').at(-1)];
    if (at?.items && at.type === 'array') at = at.items;
  }
  return at?.properties ? Object.keys(at.properties) : [];
}

// Table names a node mentions, in code such as [hints.ui].
function mentioned(node, found = []) {
  if (node.type === 'inlineCode' || node.type === 'code') {
    for (const m of node.value.matchAll(/^\s*\[\[?([a-z_.<>]+)\]?\]/gm)) found.push(m[1]);
  }
  if (node.type === 'heading') for (const m of textOf(node).matchAll(/\[([a-z_.]+)\]/g)) found.push(m[1]);
  node.children?.forEach((child) => mentioned(child, found));
  return found;
}

const slug = (s) => s.toLowerCase().replace(/[^\w\s-]/g, '').trim().replace(/\s/g, '-');

// Gives each row of an option or flag table an id. An option's is its full
// name, and a flag's is its command and the flag.
export function addressRows(tree, rel) {
  const taken = new Set();
  let top = '';
  let heading = null;
  let near = [];
  tree.children.forEach((node, i) => {
    if (node.type === 'heading') {
      heading = node;
      near = [];
      if (node.depth === 2) top = mentioned(node)[0] ?? '';
    }
    if (node.type !== 'table') return void near.push(...mentioned(node));
    const [head, ...rows] = node.children;
    const first = textOf(head.children[0]);
    const names = rows.map((r) => r.children[0].children.find((c) => c.type === 'inlineCode')?.value);
    if (first === 'Option' && schema && rel === 'reference/configuration.md') {
      // The table whose options these are. What the section names comes first,
      // then an example right below, then the tables inside the section's own.
      const below = tree.children[i + 1] ? mentioned(tree.children[i + 1]) : [];
      const inside = top ? [top, ...optionsOf(top).map((o) => `${top}.${o}`)] : [];
      const tables = [...new Set([...near.toReversed(), ...below, ...inside])];
      const score = (t) => names.filter((n) => n && optionsOf(t).includes(n)).length;
      const table = tables.reduce((best, t) => (score(t) > score(best) ? t : best), tables[0] ?? '');
      if (!table || !score(table)) return;
      rows.forEach((r, n) => address(r, names[n] && `${table}.${names[n]}`, 'option', names[n] && `${table}.${names[n]}`, 'Configuration'));
    }
    if (first === 'Flag' && rel === 'reference/cli.md') {
      const command = textOf(heading);
      rows.forEach((r, n) => address(r, names[n] && `${slug(command)}--${names[n].split(/[ =]/)[0].replace(/^-+/, '')}`, 'flag', names[n], command));
    }
    near = [];
  });
  if (taken.size) {
    const what = rel === 'reference/cli.md' ? 'commands and flags' : 'options';
    tree.children.unshift(
      element('div', { 'data-filter': '', 'data-pagefind-ignore': '' }, [
        element('input', { type: 'search', placeholder: `Filter ${what}`, 'aria-label': `Filter ${what}`, autocomplete: 'off', spellcheck: 'false' }, []),
        element('span', { role: 'status' }, []),
      ]),
    );
  }

  // The name links to its own row, so its address can be copied or opened.
  function address(row, id, kind, name, place) {
    if (!id || taken.has(id)) return;
    taken.add(id);
    const cell = row.children[0];
    const at = cell.children.findIndex((c) => c.type === 'inlineCode');
    cell.children[at] = { type: 'link', url: `#${id}`, children: [cell.children[at]] };
    row.data = { ...row.data, hProperties: { ...row.data?.hProperties, id, 'data-row': kind, 'data-name': name, 'data-in': place } };
  }
}

// Config

const tables = schema ? Object.keys(schema.properties) : [];

// Wraps TOML for Neru's own config, so the page can offer to add it.
export function markConfig(tree) {
  let title = '';
  const count = {};
  tree.children.forEach((node, i) => {
    if (node.type === 'heading') title = textOf(node);
    if (node.type !== 'code' || node.lang !== 'toml') return;
    const heads = [...node.value.matchAll(/^\[\[?([\w-]+)/gm)].map((m) => m[1]);
    const first = node.value.split('\n').find((line) => line.trim() && !line.startsWith('#'));
    if (!first?.startsWith('[') || !heads.length || !heads.every((h) => tables.includes(h))) return;
    const n = (count[title] = (count[title] ?? 0) + 1);
    tree.children[i] = element('div', { 'data-recipe': `${slug(title)}-${n}`, 'data-title': title, 'data-toml': node.value }, [node]);
  });
}
