// The drawer with the reader's config.
import { features } from '../features';
import { active, added, blockTaken, clear, count, onConfig, featureTaken, sections, setBlock, setFeature, textOf } from './config';

const dialog = document.querySelector<HTMLDialogElement>('[data-drawer]')!;
const part = (name: string) => dialog.querySelector<HTMLElement>(`[data-drawer-${name}]`)!;
const badge = document.querySelector<HTMLElement>('[data-drawer-count]')!;
const file = part('file');
let before: Set<string> | undefined;

function item(name: string, remove: () => void, note = '') {
  const li = document.createElement('li');
  const text = document.createElement('span');
  text.textContent = name;
  if (note) {
    const small = document.createElement('small');
    small.textContent = note;
    text.append(small);
  }
  const button = document.createElement('button');
  button.type = 'button';
  button.textContent = 'Remove';
  button.setAttribute('aria-label', `Remove ${name}`);
  button.addEventListener('click', () => {
    const at = [...part('items').children].indexOf(li);
    remove();
    said(`Removed ${name}`, at);
  });
  li.append(text, button);
  return li;
}

// Says what went, and puts the focus on the next one, since the button the
// reader pressed is gone.
function said(text: string, at = 0) {
  part('status').textContent = text;
  const left = part('items').querySelectorAll('button');
  (left[Math.min(at, left.length - 1)] ?? part('close')).focus();
}

function draw() {
  const n = count();
  badge.hidden = !n;
  badge.textContent = String(n);
  const all = sections();
  part('empty').hidden = all.length > 0;
  part('full').hidden = !all.length;
  part('items').replaceChildren(
    ...[...active()].map(([id]) => item(features.find((f) => f.id === id)!.name, () => setFeature(id, undefined), featureTaken(id))),
    ...added().map((block) => item(block.title, () => setBlock(block, false), blockTaken(block))),
  );
  const now = new Set<string>();
  const parts: (Node | string)[] = [];
  for (const { head, entries } of all) {
    const title = document.createElement('i');
    title.textContent = head;
    parts.push(parts.length ? '\n' : '', title, '\n');
    for (const e of entries) {
      if (e.note) {
        const note = document.createElement('em');
        note.textContent = e.note;
        parts.push(note);
      }
      const line = document.createElement('span');
      line.textContent = `${e.name} = ${e.value}`;
      const key = `${head} ${line.textContent}`;
      now.add(key);
      // Marks what came in since the drawer was last open.
      line.toggleAttribute('data-new', !!before && !before.has(key));
      parts.push(line, '\n');
    }
  }
  file.replaceChildren(...parts);
  if (dialog.open || !before) before = now;
}

for (const b of document.querySelectorAll('[data-drawer-open]')) {
  b.addEventListener('click', () => {
    dialog.showModal();
    file.querySelector('[data-new]')?.scrollIntoView({ block: 'center', behavior: 'instant' });
    file.parentElement!.scrollLeft = file.scrollLeft = 0;
  });
}
dialog.addEventListener('close', () => {
  before = undefined;
  draw();
});
part('close').addEventListener('click', () => dialog.close());
dialog.addEventListener('click', (event) => {
  if (event.target === dialog || (event.target as Element).closest('a')) dialog.close();
});
part('clear').addEventListener('click', () => {
  clear();
  said('Config cleared');
});
part('copy').addEventListener('click', async () => {
  const button = part('copy');
  await navigator.clipboard?.writeText(`${textOf(sections())}\n`);
  button.textContent = navigator.clipboard ? 'Copied' : 'Select the text above';
  setTimeout(() => (button.textContent = 'Copy config'), 1500);
});
onConfig(draw);
draw();
