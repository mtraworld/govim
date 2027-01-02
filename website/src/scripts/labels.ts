// Hint labels for the landing page's demos.

export type Point = { x: number; y: number };
// A box in shares of the stage it is in, so it holds at any size.
export type Box = Point & { w: number; h: number };
export type Hint = { label: string; el: HTMLElement; tag: HTMLElement };

export const middle = (b: Box): Point => ({ x: b.x + b.w / 2, y: b.y + b.h / 2 });
export const holds = (b: Box, p: Point) => p.x >= b.x && p.x <= b.x + b.w && p.y >= b.y && p.y <= b.y + b.h;

// Neru's label order: as many one-key labels as fit, and no label is the start
// of another. Two keys are enough for any demo here.
export function names(count: number, keys: string): string[] {
  const n = keys.length;
  const short = count <= n ? count : Math.floor((n * n - count) / (n - 1));
  return Array.from({ length: count }, (_, i) => {
    if (i < short) return keys[i];
    const k = short * n + i - short;
    return keys[Math.floor(k / n)] + keys[k % n];
  });
}

// An element's box in the stage, or null while it is not on screen. A row
// scrolled mostly out of its pane counts as off screen.
export function boxIn(stage: HTMLElement, el: HTMLElement): Box | null {
  if (el.closest('[data-shut]')) return null;
  const { offsetWidth: w, offsetHeight: h } = el;
  if (!w || !h) return null;
  const r = place(stage, el);
  const pane = el.closest<HTMLElement>('[data-pane]');
  const edge = pane && place(stage, pane).y;
  const top = Math.max(r.y, edge ?? r.y);
  const bottom = Math.min(r.y + h, edge === null ? Infinity : edge + pane!.offsetHeight);
  if (bottom - top < h * 0.6 && el !== pane) return null;
  const box = { x: r.x / stage.clientWidth, y: top / stage.clientHeight, w: w / stage.clientWidth, h: (bottom - top) / stage.clientHeight };
  return holds(whole, middle(box)) ? box : null;
}

const whole: Box = { x: 0, y: 0, w: 1, h: 1 };

// Where layout puts an element in the stage. Transforms do not count, so this
// holds while a screen slides.
function place(stage: HTMLElement, el: HTMLElement): Point {
  const p = { x: 0, y: 0 };
  for (let at: HTMLElement | null = el; at && at !== stage; at = at.offsetParent as HTMLElement | null) {
    p.x += at.offsetLeft - (at === el ? 0 : at.scrollLeft);
    p.y += at.offsetTop - (at === el ? 0 : at.scrollTop);
  }
  return p;
}

// Labels every element on screen, just below its centre. --drop moves the
// labels toward the bottom edge, so they do not cover short text, and
// data-drop sets it for one element.
export function label(stage: HTMLElement, layer: HTMLElement, els: HTMLElement[], keys: string): Hint[] {
  const found = els.flatMap((el) => {
    const box = boxIn(stage, el);
    return box ? [{ el, at: middle(box), half: box.h / 2 }] : [];
  });
  const labels = names(found.length, keys);
  return found.map(({ el, at, half }, i) => {
    const tag = document.createElement('span');
    tag.className = 'neru-hint';
    tag.style.left = `${at.x * 100}%`;
    tag.style.top = `calc(${at.y * 100}% + var(--drop, 0) * ${half * 100}%)`;
    if (el.dataset.drop) tag.style.setProperty('--drop', el.dataset.drop);
    tag.textContent = labels[i];
    layer.append(tag);
    return { label: labels[i], el, tag };
  });
}

// Dims the typed keys and hides the labels they rule out.
export function narrow(hints: Hint[], typed: string) {
  for (const { label, tag } of hints) {
    const done = document.createElement('b');
    done.textContent = label.slice(0, typed.length);
    tag.replaceChildren(done, label.slice(typed.length));
    tag.style.visibility = label.startsWith(typed) ? '' : 'hidden';
  }
}
