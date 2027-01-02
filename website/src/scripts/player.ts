// Runs a playable demo. A tour presses the demo's keys until the reader takes
// over, and waits while the demo is off screen or paused.
import { primary } from './os';

export interface Act {
  // One key press. Returns whether the demo uses the key.
  press(key: string): boolean;
  // Whether the reader left the mode. The page's own keys work then.
  idle(): boolean;
  // Puts the demo in its starting state for the reader.
  begin(): void;
  // Presses keys forever. Every wait goes through the player, which ends the
  // tour by rejecting one.
  tour(player: Player): Promise<void>;
  // What the line next to the demo says.
  say(driver: 'tour' | 'reader', focused: boolean): string;
  // A mouse click, in shares of the stage.
  click?(x: number, y: number): void;
  // The keys that do something next, and the hotkey about to be pressed. A
  // demo with a keyboard marks them.
  lit?(): { live: string[]; bound: string[] };
  // Keys as typed, for vim, where a capital is its own key.
  raw?: boolean;
}

class Stopped extends Error {}

export const noKeyboard = matchMedia('(hover: none)').matches;
export const still = matchMedia('(prefers-reduced-motion: reduce)').matches;

const capNames: Record<string, string> = { Escape: 'Esc', 'Shift+L': 'Shift L', 'Shift+G': 'Shift G', Enter: 'Return' };

export class Player {
  driver: 'tour' | 'reader' = 'tour';
  private run = 0;
  private rest: string[] = [];
  private paused = false;
  private inView = false;
  private wake = () => {};
  private fade = 0;
  private stage: HTMLElement;
  private board: HTMLElement | null;
  private caps = new Map<string, HTMLElement>();
  private shift = false; // held by a click on the keyboard

  constructor(
    private root: HTMLElement,
    private act: Act,
  ) {
    this.stage = this.part('stage');
    this.board = root.querySelector('[data-board]');
    for (const cap of this.board?.querySelectorAll<HTMLElement>('[data-key]') ?? []) {
      this.caps.set(cap.dataset.key!, cap);
      // Keep the focus on the desktop.
      cap.addEventListener('mousedown', (event) => event.preventDefault());
      cap.addEventListener('click', () => this.touch(cap.dataset.key!));
    }
    for (const key of root.querySelectorAll<HTMLElement>('[data-tap]')) {
      key.addEventListener('mousedown', (event) => event.preventDefault());
      key.addEventListener('click', () => this.type(key.dataset.tap!.split(' ')));
    }
    this.part('take').addEventListener('click', () => this.take());
    this.part('play').addEventListener('click', () => {
      if (this.driver === 'reader') this.play();
      else this.pause(!this.paused);
    });
    this.stage.addEventListener('keydown', (event) => this.key(event));
    this.stage.addEventListener('click', (event) => {
      // The first click only takes over.
      if (this.driver === 'tour') return this.take();
      const s = this.stage.getBoundingClientRect();
      this.act.click?.((event.clientX - s.left) / s.width, (event.clientY - s.top) / s.height);
      this.tell();
    });
    this.stage.addEventListener('focus', () => this.tell());
    this.stage.addEventListener('blur', () => this.tell());
    new IntersectionObserver(
      (entries) => {
        const { intersectionRatio, isIntersecting } = entries.at(-1)!;
        this.inView = intersectionRatio >= 0.25;
        if (this.inView) this.wake();
        // Keys for a demo out of sight go to the page again.
        if (!isIntersecting) this.stage.blur();
      },
      { threshold: [0, 0.25] },
    ).observe(this.stage);
    document.addEventListener('visibilitychange', () => document.hidden || this.wake());
  }

  private part(name: string) {
    return this.root.querySelector<HTMLElement>(`[data-${name}]`)!;
  }

  get focused() {
    return document.activeElement === this.stage;
  }

  // The first tour, which waits for Play under reduced motion.
  start() {
    this.play();
    if (still) this.pause(true);
  }

  // Starts the tour from the top.
  play() {
    this.drive('tour');
    this.run++;
    this.act.tour(this).catch((error) => {
      if (!(error instanceof Stopped)) throw error;
    });
    this.tell();
  }

  pause(paused: boolean) {
    this.paused = paused;
    this.part('play').textContent = paused ? 'Play' : 'Pause';
    if (!paused) this.wake();
  }

  // Hands the keys to the reader.
  take() {
    this.run++;
    this.drive('reader');
    this.act.begin();
    this.stage.focus({ preventScroll: true });
    // On a phone the keys can be below the screen.
    if (noKeyboard) this.root.querySelector('[data-board], [data-pad]')?.scrollIntoView({ block: 'nearest', behavior: still ? 'auto' : 'smooth' });
    this.tell();
  }

  private drive(driver: 'tour' | 'reader') {
    this.driver = this.root.dataset.driver = driver;
    this.pause(false);
    this.part('say').setAttribute('aria-live', driver === 'reader' ? 'polite' : 'off');
    this.part('take').hidden = driver === 'reader';
    if (driver === 'reader') this.part('play').textContent = 'Watch';
  }

  tell() {
    const text = this.act.say(this.driver, this.focused);
    if (this.part('say').textContent !== text) this.part('say').textContent = text;
    this.stage.toggleAttribute('data-typing', this.driver === 'reader' && !this.act.idle());
    this.light();
  }

  private light() {
    if (!this.act.lit) return;
    const { live, bound } = this.act.lit();
    for (const [key, cap] of this.caps) {
      cap.toggleAttribute('data-live', live.includes(key));
      cap.toggleAttribute('data-bound', bound.includes(key) || (key === 'Shift' && this.shift));
    }
  }

  // A key of the keyboard on the page.
  private touch(key: string) {
    if (this.driver === 'tour') this.take();
    this.stage.focus({ preventScroll: true });
    if (key === 'Shift') {
      this.shift = !this.shift;
      return this.light();
    }
    if (this.shift && key.length === 1) key = `Shift+${key.toUpperCase()}`;
    this.shift = false;
    this.act.press(key);
    this.show(key);
    this.tell();
  }

  // Keys to tap next to a demo that has no keyboard, one after the other. A tap
  // in between first types what is left of the last one.
  private async type(keys: string[]) {
    if (this.driver === 'tour') this.take();
    for (const key of this.rest.splice(0)) this.act.press(key);
    const run = ++this.run;
    const rest = (this.rest = [...keys]);
    while (rest.length) {
      const key = rest.shift()!;
      this.act.press(key);
      this.show(key);
      this.tell();
      if (rest.length) await new Promise((resolve) => setTimeout(resolve, 140));
      if (run !== this.run) rest.length = 0;
    }
  }

  sleep(ms: number) {
    const { run } = this;
    return new Promise<void>((resolve, reject) => {
      const step = () => {
        if (run !== this.run) reject(new Stopped());
        else if (this.paused || !this.inView || document.hidden) this.wake = step;
        else resolve();
      };
      setTimeout(step, ms);
    });
  }

  // A key press of the tour, and the wait after it.
  async tap(key: string, ms: number) {
    this.act.press(key);
    this.show(key);
    this.light();
    await this.sleep(ms);
  }

  // Presses the keyboard's keys, or shows them as caps without one.
  show(key: string) {
    if (this.board) {
      for (const name of key.split('+')) {
        const cap = this.caps.get(name === 'Primary' ? primary() : name.length === 1 ? name.toLowerCase() : name);
        if (!cap) continue;
        cap.dataset.down = '';
        setTimeout(() => delete cap.dataset.down, 170);
      }
      return;
    }
    const caps = (capNames[key] ?? (key.length === 1 && !this.act.raw ? key.toUpperCase() : key)).split(' ').filter(Boolean);
    const box = this.part('pressed');
    box.replaceChildren(
      ...caps.map((cap) => {
        const el = document.createElement('kbd');
        el.textContent = cap;
        return el;
      }),
    );
    box.dataset.on = '';
    clearTimeout(this.fade);
    this.fade = window.setTimeout(() => delete box.dataset.on, 700);
  }

  private key(event: KeyboardEvent) {
    if (event.metaKey || event.ctrlKey || event.altKey || event.key === 'Tab' || event.key === 'Shift') return;
    if (this.driver === 'tour') {
      if (event.key !== 'Enter' && event.key !== ' ') return;
      event.preventDefault();
      return this.take();
    }
    let key = event.key === ' ' ? 'Space' : event.key.replace('Arrow', '');
    if (!this.act.raw && key.length === 1) key = event.shiftKey ? `Shift+${key.toUpperCase()}` : key.toLowerCase();
    // An open mode takes every letter, so none reaches the browser's own find.
    if (!this.act.idle() && event.key.length === 1) event.preventDefault();
    if (!this.act.press(key)) return;
    event.preventDefault();
    this.show(key);
    this.tell();
  }
}
