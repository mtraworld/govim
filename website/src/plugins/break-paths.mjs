// Gives a path, address or other long string in a code block places to wrap,
// after its punctuation. Without them it breaks in the middle of a word on a
// phone. One that fits a phone's line stays whole.
const long = /\S{20,}/g;
const after = /(?<=[/\\|,=:;(&])(?![/\\|,=:;)\]}])|(?<=[a-z0-9][._])(?=[a-z0-9])/gi;

export default function breakPaths() {
  const places = (line) => {
    const at = new Set();
    for (const { 0: word, index } of line.matchAll(long)) {
      for (const m of word.matchAll(after)) if (m.index) at.add(index + m.index);
    }
    return at;
  };
  const textOf = (node) => node.value ?? (node.children ?? []).map(textOf).join('');
  return {
    name: 'Break paths',
    hooks: {
      postprocessRenderedLine({ renderData }) {
        const at = places(textOf(renderData.lineAst));
        let pos = 0;
        const split = (node) => {
          node.children = node.children?.flatMap((child) => {
            if (child.type !== 'text') {
              split(child);
              return [child];
            }
            const parts = [];
            let from = 0;
            for (let i = 0; i < child.value.length; i++) {
              if (!at.has(pos + i)) continue;
              if (i > from) parts.push({ type: 'text', value: child.value.slice(from, i) });
              parts.push({ type: 'element', tagName: 'wbr', properties: {}, children: [] });
              from = i;
            }
            pos += child.value.length;
            return [...parts, { type: 'text', value: child.value.slice(from) }];
          });
        };
        split(renderData.lineAst);
      },
    },
  };
}
