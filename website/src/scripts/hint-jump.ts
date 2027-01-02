// Neru's hints mode for this site. f puts a label on every link and control
// in view, typing a label follows it, and Escape leaves. A reader can turn
// the f key off, and the Jump button still works. The labels use
// Neru's default hint characters and are all one length, so no label is the
// start of another.

const chars = 'asdfghjkl';
const targetSelector = 'a[href], button, summary, select, input, textarea, [data-stage]';

type Hint = { label: string; el: HTMLElement; tag: HTMLElement };

let hints: Hint[] = [];
let typed = '';
let layer: HTMLElement | null = null;
// Where the page was when the labels came up.
let from = 0;

function labels(count: number): string[] {
  let length = 1;
  while (chars.length ** length < count) length++;
  return Array.from({ length: count }, (_, i) => {
    let label = '';
    for (let n = i, k = 0; k < length; k++, n = Math.floor(n / chars.length)) {
      label = chars[n % chars.length] + label;
    }
    return label;
  });
}

function inView(el: HTMLElement): DOMRect | null {
  if (!el.checkVisibility({ visibilityProperty: true, opacityProperty: true })) return null;
  const rect = el.getBoundingClientRect();
  if (rect.width < 1 || rect.height < 1) return null;
  if (rect.bottom < 0 || rect.right < 0 || rect.top > innerHeight || rect.left > innerWidth) return null;
  // Skip an element covered by another one, such as a link under the header.
  const x = Math.min(Math.max(rect.left + 2, 0), innerWidth - 1);
  const y = Math.min(Math.max(rect.top + rect.height / 2, 0), innerHeight - 1);
  const top = document.elementFromPoint(x, y);
  return top && (el.contains(top) || top.contains(el)) ? rect : null;
}

// Where the words in a node are.
function words(node: Node): DOMRect[] {
  const range = document.createRange();
  const text = document.createTreeWalker(node, NodeFilter.SHOW_TEXT);
  const found: DOMRect[] = [];
  for (let n = node.nodeType === Node.TEXT_NODE ? node : text.nextNode(); n; n = text.nextNode()) {
    if (!n.textContent!.trim()) continue;
    range.selectNodeContents(n);
    found.push(...range.getClientRects());
  }
  return found;
}

const hit = (a: DOMRect, b: DOMRect) => a.left < b.right && a.right > b.left && a.top < b.bottom && a.bottom > b.top;

function show() {
  from = scrollY;
  const found: { el: HTMLElement; rect: DOMRect }[] = [];
  for (const el of document.querySelectorAll<HTMLElement>(targetSelector)) {
    // A demo draws labels of its own, which would look the same.
    if (el.closest('[data-demo]') && !el.closest('[data-demo-bar]')) continue;
    if (el.closest('[inert], [aria-hidden="true"]') || (el as HTMLButtonElement).disabled) continue;
    const rect = inView(el);
    if (rect) found.push({ el, rect });
  }
  if (!found.length) return;
  layer = document.createElement('div');
  layer.className = 'neru-hints';
  layer.setAttribute('aria-hidden', 'true');
  const names = labels(found.length);
  hints = found.map(({ el }, i) => {
    const tag = document.createElement('span');
    tag.className = 'neru-hint';
    layer!.append(tag);
    return { label: names[i], el, tag };
  });
  typed = '';
  render();
  document.body.append(layer);
  // Before the target where that is free, then after its words, and else below
  // them, which is where Neru puts a label by default. Kept on screen.
  const taken: DOMRect[] = [];
  hints.forEach(({ el, tag }, i) => {
    const { rect } = found[i];
    const [w, h] = [tag.offsetWidth, tag.offsetHeight];
    const middle = rect.top + rect.height / 2;
    const inset = parseFloat(getComputedStyle(el).paddingLeft) || 0;
    const before = new DOMRect(rect.left + Math.min(inset, 8) - w - 4, middle - h / 2, w, h);
    // A sidebar group is as wide as its column, so its label follows the name.
    const end = Math.min(rect.right, Math.max(...words(el).map((r) => r.right)) + (el.matches('summary') ? 0 : 12));
    const after = new DOMRect(end + 6, middle - h / 2, w, h);
    const beside = words(el.parentElement!).filter((r) => !hit(r, rect));
    const others = [...taken, ...beside, ...found.filter((f) => f.el !== el && !f.el.contains(el)).map((f) => f.rect)];
    const fits = (r: DOMRect) => r.left > 1 && r.right < innerWidth - 1 && !others.some((o) => hit(o, r));
    const block = getComputedStyle(el).display !== 'inline';
    const side = [before, ...(el.matches('summary, button') ? [after] : [])].find((r) => block && fits(r));
    const text = Math.min(rect.height / 2, parseFloat(getComputedStyle(el).fontSize) * 0.55);
    const at = side ?? new DOMRect(rect.left + rect.width / 2 - w / 2, middle + text + 2, w, h);
    taken.push(at);
    tag.toggleAttribute('data-before', !!side);
    tag.style.left = `${Math.min(Math.max(at.left, 2), innerWidth - w - 2)}px`;
    tag.style.top = `${Math.min(at.top, innerHeight - h - 2)}px`;
  });
  document.documentElement.dataset.hints = 'open';
  addEventListener('scroll', moved, { passive: true });
  addEventListener('resize', hide, { once: true });
  addEventListener('pointerdown', hide, { once: true });
}

// The event of a scroll from before the labels can come after them.
function moved() {
  if (Math.abs(scrollY - from) > 1) hide();
}

function hide() {
  layer?.remove();
  layer = null;
  hints = [];
  delete document.documentElement.dataset.hints;
  removeEventListener('scroll', moved);
  removeEventListener('resize', hide);
  removeEventListener('pointerdown', hide);
}

function render() {
  for (const { label, tag } of hints) {
    const match = label.startsWith(typed);
    tag.hidden = !match;
    if (!match) continue;
    const done = document.createElement('b');
    done.textContent = label.slice(0, typed.length);
    tag.replaceChildren(done, label.slice(typed.length));
  }
}

function follow(el: HTMLElement, newTab: boolean) {
  hide();
  el.focus({ preventScroll: true });
  if (el instanceof HTMLAnchorElement && newTab) {
    window.open(el.href, '_blank', 'noopener');
  } else if (el.matches('a[href], button, summary')) {
    el.click();
  }
}

// Whether the reader turned off the keys that need no modifier.
export const keysOff = () => document.documentElement.dataset.hintKey === 'off';

export function typing(target: EventTarget | null): boolean {
  const el = target as HTMLElement | null;
  return !!el?.closest?.('input, textarea, select, [contenteditable=""], [contenteditable="true"], [data-typing]');
}

addEventListener('keydown', (event) => {
  if (event.defaultPrevented || event.isComposing || event.metaKey || event.ctrlKey || event.altKey) return;
  if (!layer) {
    if (event.key !== 'f' || keyOff || event.repeat || typing(event.target) || document.querySelector('dialog[open]')) return;
    event.preventDefault();
    show();
    return;
  }
  event.preventDefault();
  event.stopPropagation();
  if (event.key === 'Escape') return hide();
  if (event.key === 'Backspace') {
    typed = typed.slice(0, -1);
    return render();
  }
  const key = event.key.toLowerCase();
  if (!chars.includes(key)) return;
  const next = typed + key;
  const left = hints.filter((h) => h.label.startsWith(next));
  if (!left.length) return;
  typed = next;
  if (left.length === 1 && left[0].label === typed) return follow(left[0].el, event.shiftKey);
  render();
}, { capture: true });

// The f key's switch, kept across pages and visits where the browser allows
// storage, and for this page where it does not.
const store = 'neru-hint-key';
let keyOff = false;
try {
  keyOff = localStorage.getItem(store) === 'off';
} catch {}

function applyKey() {
  if (keyOff) document.documentElement.dataset.hintKey = 'off';
  else delete document.documentElement.dataset.hintKey;
  for (const button of document.querySelectorAll('[data-hint-jump]')) {
    if (keyOff) button.removeAttribute('aria-keyshortcuts');
    else button.setAttribute('aria-keyshortcuts', 'f');
  }
  for (const button of document.querySelectorAll('[data-hint-key-toggle]')) {
    button.textContent = keyOff ? 'Turn the keys on' : 'Turn the keys off';
  }
}

for (const button of document.querySelectorAll('[data-hint-key-toggle]')) {
  button.addEventListener('click', () => {
    keyOff = !keyOff;
    try {
      if (keyOff) localStorage.setItem(store, 'off');
      else localStorage.removeItem(store);
    } catch {}
    applyKey();
  });
}
applyKey();

// The header button does what f does.
for (const button of document.querySelectorAll<HTMLButtonElement>('[data-hint-jump]')) {
  button.addEventListener('click', (event) => {
    event.stopPropagation();
    requestAnimationFrame(show);
  });
}
