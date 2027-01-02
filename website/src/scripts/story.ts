// Scrolling the landing page moves the desktop to one side and walks it
// through the modes, listed beside it. Small screens and reduced motion get
// the same content as a plain page.
import { type Mode, follow, picks } from './desktop';

const story = document.querySelector<HTMLElement>('[data-story]')!;
const steps = [...story.querySelectorAll<HTMLElement>('[data-mode]')];
const pinned = matchMedia('(min-width: 64rem) and (min-height: 40rem) and (prefers-reduced-motion: no-preference) and (scripting: enabled)');

// How long each step is, in screen heights. landing.css sets the story's
// height from the same number.
const length = 0.6;

let step = -1;
let heading = -1; // the step a click is scrolling to

function update() {
  if (!pinned.matches) {
    story.style.removeProperty('--p');
    return;
  }
  const top = story.getBoundingClientRect().top;
  const t = Math.min(Math.max(scrollY / (scrollY + top), 0), 1);
  story.style.setProperty('--p', String(t * t * (3 - 2 * t)));
  const next = t < 0.55 ? -1 : Math.min(Math.max(Math.floor(-top / innerHeight / length), 0), steps.length - 1);
  if (heading >= 0 && next !== heading) return;
  const jumped = heading >= 0;
  heading = -1;
  if (next === step) return;
  step = next;
  story.toggleAttribute('data-moved', step >= 0);
  if (!jumped) follow((steps[step]?.dataset.mode as Mode) ?? null);
}

picks.addEventListener('pick', (event) => {
  if (!pinned.matches) {
    const top = story.getBoundingClientRect().top;
    if (top < 0) scrollTo({ top: scrollY + top - 72, behavior: 'smooth' });
    return;
  }
  if (step < 0) return;
  const i = steps.findIndex((el) => el.dataset.mode === (event as CustomEvent<Mode>).detail);
  if (i === step) return;
  heading = i;
  const top = scrollY + story.getBoundingClientRect().top + length * (i + 0.5) * innerHeight;
  scrollTo({ top, behavior: 'smooth' });
});

let queued = false;
addEventListener(
  'scroll',
  () => {
    if (queued) return;
    queued = true;
    requestAnimationFrame(() => {
      queued = false;
      update();
    });
  },
  { passive: true },
);
addEventListener('wheel', () => (heading = -1), { passive: true });
addEventListener('resize', update);
pinned.addEventListener('change', update);
update();
