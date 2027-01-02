// Figures the site adds to the docs, which stay plain Markdown. They are HTML
// and CSS alone, so they work without scripts.

const cap = (key) => `<kbd class="key">${key}</kbd>`;
const on = (sys, html) => `<span data-for="${sys}">${html}</span>`;
const grid = on('mac', cap('Cmd') + cap('Shift') + cap('G')) + on('win', cap('Ctrl') + cap('Shift') + cap('G')) + on('linux', cap('Ctrl') + cap('Alt') + cap('G'));

// Each key with the rung that answers it in a mode, and what it does there.
const keys = [
  ['tap', 'Ctrl alone', cap('Ctrl'), 1],
  ['click', 'Shift and L', cap('Shift') + cap('L'), 2],
  ['grid', 'The hotkey for grid', grid, 3],
  ['leave', 'Shift and Escape', cap('Shift') + cap('Escape'), 4],
  ['label', 'A', cap('A'), 5],
];
const rungs = [
  ['A modifier by itself', 'Ctrl stays held for your next click'],
  ['<code>[hints.hotkeys]</code>', 'Left click'],
  ['<code>[hotkeys]</code>', `Opens the grid${on('linux', ', if you bound it')}`],
  ['<code>Escape</code>, with any modifier', 'Leaves hints'],
  ['Hint labels', 'Picks the labels that start with A'],
  ['Your app', 'The app gets the key'],
];

const radio = (name, id, label, checked, body) =>
  `<label><input type="radio" name="wins-${name}" value="${id}" aria-label="${label}"${checked ? ' checked' : ''}>${body}</label>`;

const wins = `<figure class="fig wins" aria-label="Where a key goes">
<div class="wins-pick"><fieldset><legend>Neru is</legend>${radio('mode', 'open', 'In hints', true, 'In hints')}${radio('mode', 'idle', 'Idle', false, 'Idle')}</fieldset>
<fieldset><legend>You press</legend>${keys.map(([id, label, body], i) => radio('key', id, label, i === 1, body)).join('')}</fieldset></div>
<ol aria-live="polite">${rungs.map(([name, does], i) => `<li class="r${i + 1}"><b>${name}</b><span class="does">${does}</span></li>`).join('')}</ol>
</figure>`;

const message = (way, code, note) => `<li class="${way}"><code>${code}</code><span>${note}</span></li>`;
const talk = `<figure class="fig talk" aria-label="What a program and the daemon send each other">
<div class="ends"><b>Your program</b><b>Neru daemon</b></div>
<ol>
${message('ask', '{ "action": "hints" }', 'One request')}
${message('reply', '{ "protocol": 2, "success": true, … }', 'One response')}
</ol>
<ol>
${message('ask', '{ "action": "watch" }', 'A stream starts the same way')}
${message('reply', '{ "protocol": 2, "success": true, … }', 'The response')}
${message('reply', '{ "seq": 0, "event": "snapshot", … }', 'The state right now')}
${message('reply more', '{ "seq": 1, "event": "mode_enter", "mode": "hints" }', 'Then each event')}
</ol>
</figure>`;

const places = {
  'concepts/bindings.md': (tree) => [tree.children.findIndex((n) => n.type === 'heading' && n.children[0]?.value === 'Which binding wins') + 1, wins],
  'reference/ipc.md': (tree) => [tree.children.findIndex((n) => n.type === 'heading' && n.depth === 2), talk],
};

export function addFigures(tree, rel) {
  const [at, value] = places[rel]?.(tree) ?? [];
  if (at > 0) tree.children.splice(at, 0, { type: 'html', value: value.replaceAll('\n', '') });
}
