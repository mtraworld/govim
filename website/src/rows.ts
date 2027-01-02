// The options and flags of a docs page, read from its rendered tables, so
// every link goes to an id that exists.
import type { CollectionEntry } from 'astro:content';
import { base } from './site.mjs';

const entities: Record<string, string> = { '&lt;': '<', '&gt;': '>', '&amp;': '&', '&quot;': '"', '&#x27;': "'", '&#39;': "'", '&#x26;': '&', '&#x3C;': '<' };
// The text between the tags.
const plain = (html: string) => (html.match(/(?<=^|>)[^<]+/g) ?? []).join('').replace(/&[#\w]+;/g, (e) => entities[e] ?? e).replace(/\s+/g, ' ').trim();

export const optionRows = ({ id, rendered }: CollectionEntry<'docs'>) =>
  [...(rendered?.html ?? '').matchAll(/<tr id="([^"]+)" data-row="(\w+)" data-name="([^"]+)" data-in="([^"]*)">([^]*?)<\/tr>/g)].map(([, anchor, kind, name, place, html]) => {
    const cells = html.split('</td>').slice(0, -1).map(plain);
    return { name: plain(name), kind, in: plain(place), text: cells.at(-1) ?? '', value: cells[2] ?? '', href: `${base}${id}/#${anchor}` };
  });
