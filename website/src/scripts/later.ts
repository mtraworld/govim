// Pictures the page does not show at first. Each part with data-later gets
// them as it comes near, and not before the page has loaded.
const near = new IntersectionObserver(
  (entries) => {
    for (const { target, isIntersecting } of entries) {
      if (!isIntersecting) continue;
      near.unobserve(target);
      const el = target as HTMLElement;
      el.style.cssText += `; ${el.dataset.later}`;
    }
  },
  { rootMargin: '1200px' },
);
const start = () => document.querySelectorAll('[data-later]').forEach((el) => near.observe(el));
if (document.readyState === 'complete') start();
else addEventListener('load', start, { once: true });
