# Neru documentation

New to Neru? Read the three pages under **Start here** in order. After that,
look up what you need:

| You want to | Go to |
| :---------- | :---- |
| Copy a config that does one thing | [Recipes](guide/recipes.md) |
| Get hints in an app that shows few or none | [Better hints](guide/hints.md) |
| Fix something that does not work | [Troubleshooting](guide/troubleshooting.md) |
| Look up an option or a command | [Configuration](reference/configuration.md), [CLI](reference/cli.md) |
| Know what works on your system | [Platform support](reference/platform-support.md) |

## Start here

- [Installation](guide/installation.md): install, update and remove Neru.
- [Getting started](guide/getting-started.md): from a fresh install to your
  first click.
- [Using Neru](guide/using-neru.md): a ten-minute tour of each mode.

<a id="guides"></a><a id="concepts"></a>

## Customize

- [Configuring Neru](guide/configuring.md): create the config file, change it
  and apply the changes.
- [Recipes](guide/recipes.md): ready-to-copy configs for common goals.
- [Better hints](guide/hints.md): for apps with too few hints, or too many.
- [How bindings work](concepts/bindings.md): write your own hotkeys.
- [Key remappers](guide/key-remappers.md): use Neru with kanata, keyd and
  others.

## Linux

- [Linux setup](guide/linux.md): libraries, permissions and the login service.
- [Linux desktops](guide/linux-desktops.md): notes for KDE Plasma, COSMIC,
  wlroots compositors, GNOME and X11.

## Automate

- [Scripting](guide/scripting.md): drive Neru from scripts, hooks and other
  hotkey tools.
- [Build on Neru](guide/integrations.md): which interface to use for a status
  bar, a launcher, voice control or a Go program.
- [Use an AI agent](guide/ai-agents.md): have a coding agent set up Neru or
  answer questions about it.

## Help

- [Troubleshooting](guide/troubleshooting.md): symptoms, causes and fixes.

## Reference

- [Configuration](reference/configuration.md): every option in `config.toml`.
- [CLI](reference/cli.md): every `neru` command and flag.
- [IPC protocol](reference/ipc.md): the JSON format the CLI and daemon use,
  its versioning, JSON schemas and the Go client.
- [Platform support](reference/platform-support.md): what works on macOS,
  Linux and Windows.
- [Other ways to install](guide/install-other.md): oku, Nix, prebuilt binaries
  and building from source.
- [Install script](reference/install-script.md): its flags, the files it writes
  and how to remove them by hand.
- [Glossary](concepts/glossary.md): the words these docs use.

## Project

- [Roadmap](project/roadmap.md): what comes next.
- [Similar tools](project/comparison.md): how Neru compares with Homerow,
  Mouseless, warpd and others.
- [Community projects](project/community-projects.md): tools and setups built
  with Neru.
- [Community configurations](project/showcases.md): setups shared by users.
- [Changelog](../CHANGELOG.md): what changed in each release.

## Contributing

These stay on GitHub. Start with [CONTRIBUTING.md](../CONTRIBUTING.md).

- [Development](contributing/development.md): set up, build, test and debug.
- [Architecture](contributing/architecture.md): how Neru is put together.
- [Platform porting](contributing/porting.md): where platform code goes, and
  which doc holds which fact.
- [Platform internals](contributing/platform-internals.md): how each platform
  implements each capability.
- [Objective-C style](contributing/objective-c.md): conventions for the macOS
  bridge.
- [Decision records](adr/): why the larger design choices went the way they
  did.
