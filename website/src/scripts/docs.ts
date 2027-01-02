// What a docs page does for its reader: shows one system's steps, adds its
// examples to the config, links and copies options, and filters them.
import { count, has, onConfig, setBlock } from './config';
import { onOs, os } from './os';

const html = document.documentElement;
const body = document.querySelector<HTMLElement>('.sl-markdown-content');

// Steps for one system

// The parts around an element that are for other systems. One can hold another.
function others(el: Element | null): HTMLElement[] {
  const part = el?.closest<HTMLElement>('[data-sys]');
  if (!part || html.hasAttribute('data-sys-every')) return [];
  const rest = others(part.parentElement);
  return part.hasAttribute('data-shown') || part.dataset.sys!.split(' ').includes(os()) ? rest : [part, ...rest];
}
const hidden = (el: Element | null) => others(el).length > 0;

// Takes the headings of other systems out of the contents.
function contents() {
  for (const a of document.querySelectorAll<HTMLAnchorElement>(':is(starlight-toc, mobile-starlight-toc) a[href^="#"]')) {
    const target = document.getElementById(decodeURIComponent(a.hash.slice(1)));
    // "macOS" is no help in the contents of a page that is all macOS.
    const named = !html.hasAttribute('data-sys-every') && target?.closest('[data-named] > :first-child');
    a.parentElement!.hidden = hidden(target) || (!!named && !named.parentElement!.hasAttribute('data-shown'));
  }
}

const every = document.querySelector<HTMLButtonElement>('[data-sys-all]');
every?.addEventListener('click', () => {
  const all = html.toggleAttribute('data-sys-every');
  every.textContent = all ? 'Show only mine' : 'Show every system';
  contents();
});

// A link into a part for another system opens that part.
function reveal() {
  const target = document.getElementById(decodeURIComponent(location.hash.slice(1)));
  if (!target || !hidden(target)) return;
  for (const part of others(target)) part.setAttribute('data-shown', '');
  contents();
  target.scrollIntoView({ behavior: 'instant' });
}
addEventListener('hashchange', reveal);
onOs(contents);
contents();
reveal();

// Examples for the config

for (const el of body?.querySelectorAll<HTMLElement>('[data-recipe]') ?? []) {
  const page = el.dataset.page ?? location.pathname.split('/').filter(Boolean).at(-1);
  const block = { id: `${page}/${el.dataset.recipe}`, title: el.dataset.title!, toml: el.dataset.toml! };
  const button = document.createElement('button');
  button.type = 'button';
  button.className = 'add';
  const draw = () => {
    const yes = has(block.id);
    button.textContent = yes ? 'Added' : 'Add to config';
    button.setAttribute('aria-pressed', String(yes));
    button.title = yes ? `Take it out again. Your config has ${count()} added.` : `Puts this in your config, under "${block.title}"`;
  };
  button.addEventListener('click', () => setBlock(block, !has(block.id)));
  onConfig(draw);
  draw();
  el.append(button);
}

// Options and flags

const isToml = /^(true|false|-?\d+(\.\d+)?|"[^"]*"|\[.*\])$/;
const rows = [...(body?.querySelectorAll<HTMLTableRowElement>('[data-row]') ?? [])];
for (const row of rows) {
  if (row.dataset.row !== 'option' || !navigator.clipboard) continue;
  // Some defaults are a description, such as "derived".
  const value = row.cells[2]?.textContent!.trim();
  if (!value || !isToml.test(value)) continue;
  const button = document.createElement('button');
  button.type = 'button';
  button.className = 'row-copy';
  button.textContent = 'Copy';
  button.setAttribute('aria-label', `Copy ${row.dataset.name} with its default`);
  button.addEventListener('click', async () => {
    await navigator.clipboard.writeText(`${row.dataset.name!.split('.').at(-1)} = ${value}`);
    button.textContent = 'Copied';
    setTimeout(() => (button.textContent = 'Copy'), 1200);
  });
  row.lastElementChild!.append(button);
}

const input = body?.querySelector<HTMLInputElement>('[data-filter] input');
if (body && input) {
  // The page as a flat list: each part with its heading above and its rows.
  const note = body.querySelector<HTMLElement>('[data-filter] span')!;
  const bar = input.closest('[data-filter]')!;
  type Part = { el: HTMLElement; level: number; above: Part[]; rows: HTMLTableRowElement[]; section?: Part; name: string; text: string };
  const text = new Map(rows.map((r) => [r, `${r.dataset.name} ${r.textContent}`.toLowerCase()]));
  const open: Part[] = [];
  const used = new Set<Part>();
  const parts = [...body.children].filter((el) => el !== bar).map((el) => {
    const heading = el.querySelector(':scope > :is(h2, h3, h4)');
    const level = Number(heading?.tagName[1] ?? 0);
    while (level && open.length && open.at(-1)!.level >= level) open.pop();
    const section = open.at(-1);
    const name = heading?.textContent!.trim().toLowerCase() ?? '';
    const part: Part = { el: el as HTMLElement, level, above: [...open], rows: [...el.querySelectorAll<HTMLTableRowElement>('[data-row]')], section, name, text: name };
    // A command is also found by what is in its usage line.
    const usage = el.querySelector('pre');
    if (!level && usage && section?.text.startsWith('neru ') && !used.has(section)) {
      used.add(section);
      section.text += ` ${usage.textContent!.toLowerCase()}`;
    }
    if (level) open.push(part);
    return part;
  });
  const kinds = (of: Part[]) => {
    const names = of.filter((p) => p.level).map((p) => p.name);
    const commands = names.filter((n) => n.startsWith('neru ')).flatMap((n) => n.split(', ')).length;
    const flags = names.filter((n) => n.startsWith('-')).length;
    return { commands, flags, sections: names.length - names.filter((n) => /^(neru |-)/.test(n)).length };
  };
  const say = (n: number, what: string) => (n ? [`${n} ${what}${n === 1 ? '' : 's'}`] : []);
  const none = document.createElement('p');
  none.hidden = true;
  none.className = 'filter-none';
  none.append('Nothing here matches. ');
  const everywhere = document.createElement('button');
  everywhere.type = 'button';
  everywhere.className = 'text';
  everywhere.textContent = 'Search the whole site';
  everywhere.addEventListener('click', () => {
    document.querySelector<HTMLElement>('[data-palette-open]')!.click();
    const field = document.querySelector<HTMLInputElement>('[data-palette] input')!;
    field.value = input.value;
    field.dispatchEvent(new Event('input'));
  });
  none.append(everywhere);
  bar.after(none);
  const unit = rows[0]?.dataset.row === 'flag' ? 'flag' : 'option';
  // How many of each are on the page, or match.
  const tally = (of: Part[], found: number, all: boolean) => {
    const { commands, flags, sections } = kinds(of);
    const said = [...say(commands, 'command'), ...say(found + flags, unit)];
    return (said.length || all ? said : say(sections, 'section')).join(', ');
  };
  const filter = () => {
    const words = input.value.trim().toLowerCase().split(/\s+/).filter(Boolean);
    html.toggleAttribute('data-filtering', words.length > 0);
    const fits = (s: string) => words.every((w) => s.includes(w));
    const keep = new Set<Part>();
    const named: Part[] = [];
    let found = 0;
    let inText: string | undefined;
    for (const part of parts) {
      if (!words.length) break;
      // A heading that fits brings its own text along, and a command also the
      // headings under it.
      const own = fits(part.level ? part.text : (part.section?.text ?? '')) || part.above.some((p) => p.level > 2 && fits(p.text));
      const hits = part.rows.filter((r) => fits(text.get(r)!));
      for (const r of part.rows) r.hidden = !own && !hits.includes(r);
      found += own ? part.rows.length : hits.length;
      if (!own && !hits.length) continue;
      keep.add(part);
      if (part.level && fits(part.text)) named.push(part);
      for (const p of part.above) keep.add(p);
    }
    // No name fits, so look in the text.
    if (!keep.size && words.length) {
      const sections = new Set<Part>();
      for (const part of parts) {
        if (part.level || !fits(part.el.textContent!.toLowerCase())) continue;
        for (const r of part.rows) r.hidden = false;
        keep.add(part);
        for (const p of part.above) keep.add(p);
        if (part.section) sections.add(part.section);
      }
      if (keep.size) inText = say(sections.size, 'section')[0] ?? '';
    }
    for (const part of parts) part.el.toggleAttribute('data-miss', words.length > 0 && !keep.has(part));
    if (!words.length) for (const r of rows) r.hidden = false;
    none.hidden = !words.length || keep.size > 0;
    note.textContent = words.length ? (keep.size ? (inText ?? tally(named, found, false)) : 'No match') : tally(parts, rows.length, true);
  };
  input.addEventListener('input', () => {
    // Results start at the top, wherever the reader was.
    const below = bar.getBoundingClientRect().top < 200;
    filter();
    if (input.value && below) scrollTo({ top: Math.max(0, body.getBoundingClientRect().top + scrollY - 130), behavior: 'instant' });
  });
  input.addEventListener('keydown', (event) => {
    if (event.key === 'Enter') {
      if (!none.hidden) everywhere.click();
      else rows.find((r) => input.value && r.checkVisibility())?.querySelector('a')?.focus();
    }
    if (event.key !== 'Escape') return;
    input.value = '';
    filter();
    input.blur();
  });
  // A link to a row the filter hides.
  addEventListener('hashchange', () => {
    const target = document.getElementById(decodeURIComponent(location.hash.slice(1)));
    if (target?.checkVisibility()) return;
    input.value = '';
    filter();
    target?.scrollIntoView({ behavior: 'instant' });
  });
  filter();
}

// Demos in the tour. Each loads as its section comes near, and replaces the
// clip once it knows its height.

const near = new IntersectionObserver(
  (entries) => {
    for (const { target, isIntersecting } of entries) {
      if (!isIntersecting) continue;
      near.unobserve(target);
      const { demoSrc, name } = (target as HTMLElement).dataset;
      const frame = document.createElement('iframe');
      frame.src = demoSrc!;
      frame.title = `Try ${name} mode`;
      target.append(frame);
    }
  },
  { rootMargin: '400px' },
);
for (const el of body?.querySelectorAll('[data-demo-src]') ?? []) near.observe(el);

// The page as Markdown

for (const button of document.querySelectorAll<HTMLButtonElement>('[data-copy-page]')) {
  button.hidden = !navigator.clipboard;
  button.addEventListener('click', async () => {
    const text = await (await fetch(button.dataset.copyPage!)).text();
    // A person follows these, so to the pages and not to their Markdown.
    await navigator.clipboard.writeText(text.replace(/(https:\/\/neru\.kylewong\.my\/[^\s)#]+)\.md/g, '$1/'));
    button.textContent = 'Copied';
    setTimeout(() => (button.textContent = 'Copy as Markdown'), 1500);
  });
}
