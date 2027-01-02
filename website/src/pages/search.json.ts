// The names the search palette knows: pages, headings, options and flags, and
// what people list on the community pages.
// Read from the rendered pages, so every link goes to an id that exists.
import fs from 'node:fs';
import type { MarkdownHeading } from 'astro';
import { getCollection } from 'astro:content';
import { optionRows } from '../rows';
import { base, changelogPath } from '../site.mjs';

export async function GET() {
  const pages = [];
  const headings = [];
  const rows = [];
  for (const entry of await getCollection('docs')) {
    const { id, data, rendered } = entry;
    const href = `${base}${id}/`;
    pages.push({ name: data.title, kind: 'page', in: '', text: data.description, href });
    let above = '';
    for (const { depth, slug, text } of (rendered?.metadata?.headings ?? []) as MarkdownHeading[]) {
      if (depth === 2) above = text;
      headings.push({ name: text, kind: 'heading', in: depth > 2 && above ? `${data.title}, ${above}` : data.title, href: `${href}#${slug}` });
    }
    for (const [, name, author] of id.startsWith('project/') ? (entry.body ?? '').matchAll(/^- \[([^\]]+)\]\(https:\/\/github\.com\/([^/)]+)/gm) : []) {
      const person = name === `@${author}`;
      headings.push({ name: person ? `Configuration by ${name}` : name, kind: 'heading', in: data.title, text: person ? '' : `By @${author}`, href });
    }
    rows.push(...optionRows(entry).map(({ value, ...row }) => row));
  }
  if (fs.existsSync(changelogPath)) pages.push({ name: 'Changelog', kind: 'page', in: 'Project', text: 'What changed in each release.', href: `${base}changelog/` });
  // What only the landing page says.
  pages.push(
    { name: 'Privacy', kind: 'page', in: 'Neru', text: 'No account and no telemetry. The log never holds what you type.', href: `${base}#privacy` },
    { name: 'Is it free?', kind: 'page', in: 'Questions', text: 'Yes. Neru is free and open source under the MIT license.', href: `${base}#license` },
  );
  return new Response(JSON.stringify([...pages, ...rows, ...headings]), { headers: { 'content-type': 'application/json' } });
}
