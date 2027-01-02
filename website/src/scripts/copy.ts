// Buttons that copy the text in their data-copy.
for (const button of document.querySelectorAll<HTMLButtonElement>('[data-copy]')) {
  button.hidden = !navigator.clipboard;
  button.addEventListener('click', async () => {
    await navigator.clipboard.writeText(button.dataset.copy!);
    const text = button.textContent;
    button.textContent = 'Copied';
    setTimeout(() => (button.textContent = text === 'Copied' ? 'Copy' : text), 1500);
  });
}
