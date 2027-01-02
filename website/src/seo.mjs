// What a search result shows for each page. Headings in docs/ are short, since
// a reader of the docs knows what they are about. A searcher does not. A page
// that is not listed keeps its heading and its first sentence.
import { base, latestVersion, repo, site, siteTitle } from './site.mjs';

/** @type {Record<string, [title: string, description: string]>} */
const results = {
  docs: ['Documentation', 'Guides and reference for Neru, the keyboard tool that moves, clicks and scrolls the mouse. Install it, learn the modes, look up an option or fix a problem.'],
  changelog: ['Changelog', 'What was added, changed and fixed in each release of Neru on macOS, Linux and Windows.'],
  'guide/getting-started': ['Get started without a mouse', 'Start Neru, allow its permissions and make your first click from the keyboard. Covers macOS and Windows, and the hotkeys to add on Linux.'],
  'guide/installation': ['Install on macOS, Linux and Windows', 'Install Neru with one command, or with Homebrew, Nix or oku. Also how to start it at login, update it and uninstall it.'],
  'guide/install-other': ['Install with Nix, oku, a zip or from source', 'Install Neru with the Nix module or oku, unpack a prebuilt binary, or build it from source with Go. Includes shell completions.'],
  'guide/using-neru': ['Move, click, drag and scroll from the keyboard', 'How hints, grid, recursive grid, bisect, scroll and vim mode work, with the keys for each. Click, drag and scroll without touching the mouse.'],
  'guide/configuring': ['Change hotkeys and settings', 'Create a config.toml for Neru, change one value from the shell, apply it without a restart, and find where the file goes on each system.'],
  'guide/recipes': ['Config examples to copy', 'Config examples for Neru. Click as soon as a hint is typed, put the cursor back after a click, snap to the nearest button, and switch modes with one key.'],
  'guide/hints': ['Fix missing click hints in an app', 'An app shows too few hints, too many, or none. Pick another way to find its buttons, add the role that is missing, or search the hints by text.'],
  'guide/linux': ['Linux setup for Wayland and X11', 'Set up Neru on Debian, Ubuntu, Fedora or Arch. The libraries to install, the input group and udev rule for Wayland, and a systemd service.'],
  'guide/linux-desktops': ['Setup for KDE, GNOME, COSMIC, Sway and Hyprland', 'What Neru needs on each Linux desktop, including KDE Plasma, GNOME, COSMIC, Sway, Hyprland and niri, and how to bind its modes in your compositor.'],
  'guide/key-remappers': ['Use with kanata, keyd and other key remappers', 'Run Neru next to kanata, keyd, xremap, KMonad, input-remapper or AutoHotkey, so that both tools get the keys they need.'],
  'guide/scripting': ['Control the mouse from shell scripts', 'Every Neru hotkey is also a shell command. Click an element by its label, react when a mode opens, and keep a status bar in sync.'],
  'guide/integrations': ['Build tools on Neru', 'Build a status bar, a launcher or voice control on Neru. Compares the command line, hooks, the event stream, the JSON socket and the Go client.'],
  'guide/ai-agents': ['Set up Neru with an AI agent', 'Have Claude Code, Codex or Cursor write your Neru config, answer questions about it, or build a tool on it. Installs as agent skills.'],
  'guide/troubleshooting': ['Fix hints, hotkeys and permissions', 'Fixes for Neru by symptom. No hints in a browser or Electron app, a hotkey that does nothing, missing permissions, and error messages.'],
  'concepts/bindings': ['How key bindings work', 'What goes on each side of a Neru key binding, how to run several steps from one key, and which binding wins when two use the same key.'],
  'concepts/glossary': ['Glossary', 'What the words in the Neru docs mean, such as hint, mode, binding, macro, hook, snap and daemon.'],
  'reference/cli': ['CLI reference with every command and flag', 'Every neru command, flag and action, with examples. Open a mode, click, scroll, query what is on screen, or change the config from a shell.'],
  'reference/configuration': ['Every config.toml option', 'Every option in Neru\'s config.toml with its type, default and platforms. Hotkeys, hints, grids, scrolling, vim mode, themes, hooks and macros.'],
  'reference/ipc': ['IPC protocol for the JSON socket', 'The JSON requests, responses and event stream of the Neru daemon, over a Unix socket or a Windows named pipe, with schemas and a Go client.'],
  'reference/platform-support': ['What works on macOS, Linux and Windows', 'Which Neru features work on macOS, Windows, and Linux with X11, KDE, GNOME and wlroots compositors, and the limits of each.'],
  'reference/install-script': ['Install script flags and files', 'Every flag of the Neru install script, the files it writes on macOS, Linux and Windows, and how to remove them by hand.'],
  'project/comparison': ['Compared with Homerow, Mouseless and warpd', 'Neru next to Homerow, Mouseless, warpd, mousemaster and over 30 other tools that click from the keyboard. What each does, costs and runs on.'],
  'project/community-projects': ['Tools and setups built with Neru', 'Launchers, terminal tools, window manager setups and a practice game that other people built with Neru.'],
  'project/showcases': ['Example configs from the community', 'Neru configurations that people share, to read or to copy from.'],
  'project/roadmap': ['Roadmap', 'What Neru plans to work on next, in what order, and the ideas that are open to discuss.'],
};

const json = (data) => JSON.stringify({ '@context': 'https://schema.org', ...data }).replaceAll('<', '\\u003c');

// The head tags of a page. Starlight replaces its own with these.
/** @param {string} id @param {{ title: string, description?: string }} page */
export function searchHead(id, page) {
  const [name, description] = results[id] ?? [page.title, page.description];
  const title = `${name} | ${siteTitle}`;
  const trail = [['Docs', 'docs'], ...(id === 'docs' ? [] : [[page.title, id]])];
  /** @type {{ tag: 'title' | 'meta' | 'script', attrs?: Record<string, string>, content?: string }[]} */
  const head = [
    { tag: 'title', content: title },
    { tag: 'meta', attrs: { property: 'og:title', content: title } },
    {
      tag: 'script',
      attrs: { type: 'application/ld+json' },
      content: json({
        '@type': 'BreadcrumbList',
        itemListElement: trail.map(([name, page], i) => ({ '@type': 'ListItem', position: i + 1, name, item: new URL(`${base}${page}/`, site).href })),
      }),
    },
  ];
  if (description) {
    head.push({ tag: 'meta', attrs: { name: 'description', content: description } }, { tag: 'meta', attrs: { property: 'og:description', content: description } });
  }
  return head;
}

// The app, for the landing page of the latest channel.
/** @param {string} description */
export const appData = (description) => {
  const url = new URL(base, site).href;
  return json({
    '@graph': [
      { '@type': 'WebSite', name: 'Neru', url },
      {
        '@type': 'SoftwareApplication',
        name: 'Neru',
        description,
        url,
        image: new URL(`${base}apple-touch-icon.png`, site).href,
        applicationCategory: 'UtilitiesApplication',
        operatingSystem: 'macOS, Linux, Windows',
        softwareVersion: latestVersion.replace(/^v/, ''),
        downloadUrl: `${repo}/releases`,
        license: `${repo}/blob/main/LICENSE`,
        offers: { '@type': 'Offer', price: 0, priceCurrency: 'USD' },
        sameAs: repo,
      },
    ],
  });
};
