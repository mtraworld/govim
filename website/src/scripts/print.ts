// Paper is white, so a page prints in the light theme.
const page = document.documentElement;
let before: string | undefined;

addEventListener('beforeprint', () => {
  before = page.dataset.theme;
  page.dataset.theme = 'light';
});
addEventListener('afterprint', () => {
  if (before) page.dataset.theme = before;
});
