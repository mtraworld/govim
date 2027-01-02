import fs from 'node:fs';
import path from 'node:path';
import { addFigures } from './figures.mjs';
import { addressRows, isGuide, keycap, markConfig, markSystems } from './reader.mjs';
import { base, changelogPath, demoModes, docId, docsDir, isPublished, mediaUrl, ref, repo } from '../site.mjs';

const repoRoot = path.dirname(docsDir);
const external = /^([a-z][a-z0-9+.-]*:|#|\/\/)/i;

// Renders docs/ as written for GitHub: drops the leading H1 (Starlight prints
// the title), turns GitHub alerts into asides, points links between published
// docs at their site routes, points links to anything else in the repo at
// GitHub, puts each table in a box that scrolls sideways, and swaps a mode's
// GIF for the site's own demo of it. reader.mjs holds what is not about links.
export default function remarkNeruDocs() {
  return (tree, file) => {
    if (!file.path?.startsWith(docsDir + path.sep) && file.path !== changelogPath) return;
    if (tree.children[0]?.type === 'heading' && tree.children[0].depth === 1) {
      tree.children.shift();
    }
    // Some docs use further H1s as top-level sections. Starlight's table of
    // contents starts at h2, so those pages shift every heading down a level.
    const headings = tree.children.filter((n) => n.type === 'heading');
    if (headings.some((h) => h.depth === 1)) {
      for (const h of headings) h.depth = Math.min(h.depth + 1, 6);
    }
    const dir = path.dirname(file.path);
    const rel = path.relative(docsDir, file.path).split(path.sep).join('/');
    if (rel === 'guide/using-neru.md') addDemos(tree);
    visit(tree, (node, next) => {
      if (node.type === 'blockquote') toAside(node);
      if (node.type === 'image') toDemo(node);
      if (node.type === 'inlineCode' && isGuide(rel)) keycap(node, next);
      // A flag stays on one line, or it breaks after its dashes.
      if (node.type === 'inlineCode' && /^--?[\w-]+$/.test(node.value)) node.data = { ...node.data, hProperties: { ...node.data?.hProperties, className: ['flag'] } };
      if (!['link', 'definition', 'image'].includes(node.type) || !node.url) return;
      // A bare address of someone's repository reads as the path in it.
      const said = node.children?.length === 1 && node.children[0];
      if (said?.value === node.url) said.value = node.url.replace(/^https:\/\/github\.com\/[^/]+\/([^/]+)(?:\/(?:blob|tree)\/[^/]+)?/, '$1');
      if (external.test(node.url)) return;
      node.url = rewrite(dir, node.url, node.type === 'image');
    });
    addressRows(tree, rel);
    addFigures(tree, rel);
    wrapTables(tree);
    if (isGuide(rel)) {
      markConfig(tree);
      markSystems(tree);
    }
  };
}

// The tour's GIFs are hosted on GitHub and show an older look. On the site a
// mode's GIF, found by its alt text, becomes the demo to play, which docs.ts
// puts over a picture of it.
function toDemo(node) {
  const mode = node.alt?.match(/^Animated demo of (.+) mode$/)?.[1];
  const id = demoModes[mode];
  if (!id) return;
  Object.assign(node, {
    type: 'html',
    value: `<div class="mode-demo" data-demo-src="${base}demo/${id}/" data-name="${mode}"><img src="${mediaUrl(`media/tour/${id}.webp`)}" width="1440" height="810" loading="lazy" alt="Neru in ${mode} mode"></div>`,
  });
}

// A mode the tour has no GIF of still has a demo here. It goes after the
// line with the mode's hotkey, where the GIFs are.
function addDemos(tree) {
  for (const mode of Object.keys(demoModes)) {
    const at = tree.children.findIndex((n) => n.type === 'heading' && n.depth === 2 && n.children[0]?.value?.toLowerCase() === mode);
    if (at < 0) continue;
    const end = tree.children.findIndex((n, i) => i > at && n.type === 'heading');
    const own = tree.children.slice(at, end < 0 ? undefined : end);
    if (own.some((n) => n.children?.some((c) => c.type === 'image'))) continue;
    tree.children.splice(at + 2, 0, { type: 'paragraph', children: [{ type: 'image', url: '', alt: `Animated demo of ${mode} mode` }] });
  }
}

// A table too wide for the column scrolls in its box, so the table itself can
// fill the column instead of Starlight's display: block.
function wrapTables(node) {
  node.children?.forEach((child, i) => {
    if (child.type !== 'table') return wrapTables(child);
    node.children[i] = {
      type: 'tableBox',
      data: { hName: 'div', hProperties: { className: ['table-box'] } },
      children: [child],
    };
  });
}

// Maps each GitHub alert kind to a Starlight aside variant, plus a title when
// the variant's own title would say something else.
const alerts = {
  NOTE: ['note'],
  TIP: ['tip'],
  IMPORTANT: ['note', 'Important'],
  WARNING: ['caution', 'Warning'],
  CAUTION: ['danger', 'Caution'],
};

// Turns a `> [!NOTE]` blockquote into the container directive Starlight's
// asides plugin renders, which runs after this one.
function toAside(node) {
  const text = node.children[0]?.children?.[0];
  const match = text?.type === 'text' && text.value.match(/^\[!([A-Z]+)\][ \t]*\n?/);
  if (!match || !alerts[match[1]]) return;
  const [variant, title] = alerts[match[1]];
  text.value = text.value.slice(match[0].length);
  const first = node.children[0];
  if (!text.value) first.children.shift();
  if (first.children[0]?.type === 'break') first.children.shift();
  if (!first.children.length) node.children.shift();
  const label = title
    ? [{ type: 'paragraph', data: { directiveLabel: true }, children: [{ type: 'text', value: title }] }]
    : [];
  Object.assign(node, {
    type: 'containerDirective',
    name: variant,
    attributes: {},
    children: [...label, ...node.children],
  });
}

// The links of a page's Markdown in full, since it gets pasted elsewhere.
// Those to other pages lead to their Markdown.
export function fullLinks(markdown, id, file, site) {
  const full = (url, isImage) => {
    const here = url.startsWith('#');
    if (!here && external.test(url)) return url;
    const to = here ? `${base}${id}/${url}` : rewrite(path.dirname(file), url, isImage);
    return to.startsWith(base) ? new URL(to.replace(/\/(?=#|$)/, '.md'), site).href : to;
  };
  return markdown
    .replace(/(!?)(\[(?:`[^`]*`|[^`\[\]]|\[[^\]]*\])*\]\()([^)\s]+)/g, (_, image, label, url) => `${image}${label}${full(url, !!image)}`)
    .replace(/^(\[[^\]]+\]: )(\S+)/gm, (_, label, url) => label + full(url));
}

function rewrite(dir, url, isImage) {
  const [target, hash = ''] = url.split(/(?=#)/);
  const abs = path.resolve(dir, target);
  const fromDocs = path.relative(docsDir, abs).split(path.sep).join('/');
  if (!isImage && !fromDocs.startsWith('..') && isPublished(fromDocs)) {
    return `${base}${docId(fromDocs)}/${hash}`;
  }
  if (!isImage && abs === changelogPath) return `${base}changelog/${hash}`;
  const fromRoot = path.relative(repoRoot, abs).split(path.sep).join('/');
  if (isImage) return `https://raw.githubusercontent.com/y3owk1n/neru/${ref}/${fromRoot}`;
  const kind = fs.statSync(abs, { throwIfNoEntry: false })?.isDirectory() ? 'tree' : 'blob';
  return `${repo}/${kind}/${ref}/${fromRoot}${hash}`;
}

function visit(node, fn, next) {
  fn(node, next);
  node.children?.forEach((child, i, all) => visit(child, fn, all[i + 1]));
}
