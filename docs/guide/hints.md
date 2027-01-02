# Better hints

What to do when an app shows too few hints, too many, or none where you need
one. For the basics, see [Using Neru](using-neru.md#hints).

| What you see | Try |
| :----------- | :-- |
| Few or no hints in an app | [Change how Neru finds elements](#change-how-neru-finds-elements) |
| One kind of element never gets a hint | [Find a missing role and add it](#find-a-missing-role-and-add-it) |
| Too many labels to read | [Search hints by text](#search-hints-by-text) |
| Labels too long | [Get shorter labels](#get-shorter-labels) |
| No hints in the macOS menu bar or Dock | [Turn them on](troubleshooting.md#no-hints-in-the-menu-bar-or-dock) |

## Change how Neru finds elements

By default Neru asks the app what it has on screen, through the accessibility
tree. Some apps report little or nothing. Neru can look at a picture of the
window instead. The `strategy` decides which:

| Strategy | How it finds elements | Search works |
| :------- | :-------------------- | :----------- |
| `axtree` (default) | Asks the app | Yes |
| `vision` | Reads the text on the screen, and finds button shapes | Yes |
| `segment` | Splits the picture into controls, pictures and words | No |
| `contour` | Finds shapes by their edges | No |

Try one on an app before you change the config. Switch to the app before the
three seconds are up. On Windows, run it in PowerShell:

```bash
sleep 3; neru hints --strategy segment
```

If it helps, set it for that app only. `sleep 3; neru query app` prints the
app's `bundle_id`. Add the lines below, then run `neru config reload`. If you
have no config file yet, run `neru config init` first.

```toml
[[hints.app_configs]]
bundle_id = "com.example.App"
strategy = "segment"
```

On Windows the `bundle_id` is the path of the program. Put it in single quotes,
as in `bundle_id = 'C:\Program Files\App\app.exe'`, because a backslash in double
quotes makes the file fail to parse. Apps from the Microsoft Store share one
`bundle_id`, so an entry applies to all of them. See
[App identity](../reference/configuration.md#app-identity-across-platforms-bundle_id).

On macOS, all but `axtree` need the
[Screen Recording permission](getting-started.md#macos). KDE, COSMIC and GNOME
[ask once](linux-desktops.md#screen-sharing-consent) which screens Neru may read.
The options of each strategy are under
[`[hints]`](../reference/configuration.md#hints).

On Windows, an app that runs as administrator ignores Neru unless Neru runs as
administrator too. No strategy changes that.

A tool that finds an app's controls itself can also
[supply the targets](../reference/cli.md#supplying-your-own-targets).

## Find a missing role and add it

An app may report something you can click under a role that
[`clickable_roles`](../reference/configuration.md#clickable-roles) leaves out,
such as an image or plain text. Find that role, then add it for that app only.

1. Try the likely roles. `--role` applies to one run and changes no config.
   Switch to the app during the sleep:

   ```bash
   sleep 3; neru hints --role image
   ```

   Try `static_text` and `heading` too. `neru roles` lists the rest.

2. If none of them hints the element, look its role up in the accessibility
   tree. On macOS, use one of
   [these inspectors](#inspect-an-apps-accessibility-tree-macos). On Linux, use
   Accerciser. On Windows, use Accessibility Insights. Write a role that
   `neru roles` does not list with its
   [prefix](../reference/configuration.md#native-roles), as in
   `ax:AXDateTimeArea`.

3. Get the app's `bundle_id`. Switch to the app during the sleep again:

   ```bash
   sleep 3; neru query app
   ```

4. Add the role for that app. Neru refuses two `[[hints.app_configs]]` entries
   for one app, so if you already have one, add the role there. Finder, for
   example, reports the files in icon view as images:

   ```toml
   [[hints.app_configs]]
   bundle_id = "com.apple.finder"
   additional_clickable_roles = ["image"]
   ```

5. Run `neru config reload` and show hints in the app again.

Avoid adding `static_text` or `image` to the global `clickable_roles`. Most
apps use them for things you cannot click, and each one would get a label.

If the role is right and the element still has no hint, try
`ignore_clickable_check = true` in the same entry. If the element is not in the
accessibility tree at all, no role can reach it. Use a
[hint strategy](../reference/configuration.md#hints) that reads the screen, such
as `segment`.

### Inspect an app's accessibility tree (macOS)

Find an element's role and text for `clickable_roles` or `--role` with one of:

- **UIElementInspector**, an Apple sample app that needs no Xcode:
  [UIElementInspector.zip](https://developer.apple.com/library/mac/samplecode/UIElementInspector/UIElementInspector.zip)
- **Accessibility Inspector**, under **Xcode > Open Developer Tool**

## Search hints by text

Press `/` in hints mode, type part of the text, and press `Return`. To open
hints with search showing:

```toml
[hotkeys]
"Primary+Shift+Space" = "hints --search"
```

- Typing filters by element title, description or value. `Space` is allowed.
  Type text in another script by its romanization, so `shenzhen` finds 深圳
  and `boris` finds Борис.
- The initials of words match too, so `orf` finds "openRecentFile" and `sz`
  finds 深圳. You can type more than the first letter of a word, so `sas` finds
  "Save As".
- `Return` takes the best match. That is a full-title match, then a title that
  starts with the text, then a word that does, then initials, and last a match
  inside a word.
- To pick among several matches, type a space and then the label. `save a`
  keeps the `save` matches whose label starts with `A`. Text that contains
  `save a` still matches too. Once one is left, `Return` acts on it.

  With `--confirm-on-label`, it acts as soon as one is left, without
  `Return`. A single match by text alone still waits for `Return`. To turn
  this on only for searches opened with `/`, bind
  `"/" = "action search_hints --confirm-on-label"` under `[hints.hotkeys]`.
- `Backspace` deletes a character. `Escape` cancels and restores all hints.
- After `Return` closes the search, `Tab` (`action cycle_hint`) moves between the
  matches without running the action.

`Return` closes the search. What else it does depends on the matches:

| Matches | With `--action`                                   | Without `--action`                      |
| ------- | ------------------------------------------------- | --------------------------------------- |
| None    | Every hint comes back                             | Every hint comes back                   |
| One     | Moves the cursor to it and runs the action        | Moves the cursor to it                  |
| Several | The matches keep their labels, so type one        | Moves the cursor to the best match      |

Search needs element text, so it does not work with the `contour` or `segment`
strategy.

## Get shorter labels

Labels use the letters in `hint_characters`, `asdfghjkl` by default. With more
letters, more labels fit in one key:

```toml
[hints]
hint_characters = "asdfghjklqwertyuiop"
```

[Choosing a label direction](../reference/configuration.md#choosing-a-label-direction)
and [Alternating hands](../reference/configuration.md#alternating-hands) change
which letters a longer label uses.
