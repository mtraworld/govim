// Each page's Markdown, as written in docs/ but with full links.
import type { APIContext } from 'astro';
import { type CollectionEntry, getCollection } from 'astro:content';
import { fullLinks } from '../plugins/remark-neru-docs.mjs';

export const getStaticPaths = async () => (await getCollection('docs')).map((entry) => ({ params: { page: entry.id }, props: { entry } }));

export const GET = ({ props: { entry }, site }: APIContext<{ entry: CollectionEntry<'docs'> }>) =>
  new Response(`${fullLinks(entry.body?.trim() ?? '', entry.id, entry.filePath!, site!)}\n`, { headers: { 'content-type': 'text/markdown; charset=utf-8' } });
