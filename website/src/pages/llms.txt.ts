// The docs as a list of Markdown links, for agents. See llmstxt.org.
import { getCollection } from 'astro:content';
import { base, docsMap, site } from '../site.mjs';

export async function GET() {
  const pages = new Map((await getCollection('docs')).map((p) => [`${base}${p.id}/`, p]));
  const groups = docsMap().map(({ label, links }) => {
    const lines = links.flatMap(({ href, label }) => {
      const page = pages.get(href);
      return page ? [`- [${label}](${new URL(`${base}${page.id}.md`, site).href}): ${page.data.description ?? ''}`] : [];
    });
    return lines.length ? `## ${label}\n\n${lines.join('\n')}\n` : '';
  });
  return new Response(`# Neru\n\n> Control the mouse with your keyboard. Hints, grids and vim keys for every app on macOS, Linux and Windows.\n\n${groups.filter(Boolean).join('\n')}`, {
    headers: { 'content-type': 'text/plain; charset=utf-8' },
  });
}
