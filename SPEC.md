# ui

The shared look and the typed pages of nobloat apps: a page is a Go value, ui renders it, refuses what the design rules forbid and serves one `ui.css` and one `ui.js` shared by all pages.

## Non-features

- No framework, no npm, no build tool other than Go, no web fonts, no icon library.
- One design and one shell for every app; an app never restyles a ui part.

## Design

- **Layers:** `token/` (0), `components/` (1), `blocks/` (2), `shell/` (3). A part is `<part>.css`, `<part>.html` (a template, only when it computes something) and `<part>.js` (only with behaviour) in its level's folder. A layer is built only from the ones below.
- **Pages are Go values:** texts are plain strings (the app translates first), icons are generated constants (`ui.IconX`), slots are `ui.Node`, so any type with `Render(io.Writer) error` fits. Forms are plain `<form>` posts; the handler renders the page again with the error on the field.
- **Assets:** `ui.Static` serves one `ui.css` and one `ui.js` (tokens, then the layers, then `nb.js` and the part scripts) and the theme fonts, the same bytes for every app.
- **Icons:** `icons/*.svg` is the only source; `go generate` writes `icons/icons.css` and `icons.go`.
- **Marks:** `marks/<app>.svg`, `<app>-light.svg`, `<app>-dark.svg`; `ui.Icons` and `cmd/appicons` draw the favicon, app icons and manifest from them.

## Requirements

- `Layers`: tokens → components → blocks → shell → pages. The part files use tokens for every length, duration, opacity, weight and colour, every `var(--x)` is defined, and a part's CSS styles only classes of its own level or below (a class belongs to the lowest level whose templates, scripts or Go strings emit it). An app's own CSS is the app's.
  - WHEN `components/button.css` has `padding: 7px` or `#fff` THEN the test fails with its file and line.
  - WHEN a part uses `var(--nope)` THEN the test fails naming it.
  - WHEN `blocks/week.css` styles `.app-page` (shell's) THEN the test fails.

## Design rules

The rules the ui code implements or enforces. Values live in `token/token.css`; a rule names the token, never the value.

### Typed pages

- `Refusals`: `Render` returns an error instead of a page that breaks a rule: a button without an icon or with a handler, style or class in `Attr`; a field without name or label; an `Editable` with a pattern and no error naming an example; a page without a title; a brand colour that is not `#rrggbb`; a theme not in `ui.Themes()`; `Brand.LogoDark` without `Brand.Logo`; a style or script that is not a plain file name in `Page.Static`; a key behind AltGr or a place key used twice; a login page with `Header`, `Head`, `Main` or `Narrow`.
- `Elements`: a custom element's `observedAttributes` are exactly the `attr` tags of its Go type in `ui.Elements` (today `nb-editable`).
- `HeadLinks`: `Brand.Color` and `Brand.ColorDark` reach `<html>` as `--brand` and `--brand-dark`; with `Brand.Icons` the page links `favicon.svg`, `app-icon.png` and `manifest.webmanifest` from `Page.Static`; `Page.Styles` and `Page.Scripts` link after `ui.css` and `ui.js`.
- `ThemeBeforePaint`: `ui.js` loads with `blocking="render"`, so the pinned theme shows from the first paint.
- `TitleTag`: the document title is `{Page.Title} · {Brand.Name}`.
- `Installable`: `ui.Icons(brand, start, extra)` serves `favicon.svg` (the mark), `app-icon.svg` (the mark in white on a square in the brand colour) and `manifest.webmanifest` (`extra` merged in); a brand without a mark draws its `Char`. `go run github.com/nobloat/ui/cmd/appicons <static-dir> <app> [#colour]` writes `app-icon-192.png`, `app-icon-512.png` and `app-icon.png` (180) with `ui.IconPNG`; apps run it from `go generate` and git ignores the PNGs.
- `WriteScreens`: `ui.WriteScreens(dir, app, screens)` renders every screen and an `index.html` that open from disk: links go to `static/`, which holds `ui.css`, `ui.js` and a copy of the app's `web/static` or `static`.

### Behaviour (`ui.js`)

- `StaticInert`: a part's script does nothing on a page without its markup; scripts set up markup added later too (`nb.each`).
- `SubmitBusy`: after 100 ms a submitter is `aria-busy` and `aria-disabled`; a second submit of the same form within 3 s is dropped; `pageshow` clears both. Not for autosave or dialog forms.
- `Autosave`: `Form{Mode: ModeAutosave}` posts every valid change, one at a time per form; the answer is `{rev}` or an error `{error, field, hint}` shown at the field; `409` offers a reload. There is no Save button.
- `Refresh`: `nb.refresh(selector = '#main')` fetches the current URL and morphs the region into the page (`nb.morph` keeps focus, caret and the selected row); it answers `false` on a failed fetch or a missing region. The server renders whole pages, never fragments.
- `LiveFilter`: `Form{Mode: ModeLive}` re-fetches while typing and replaces what follows the form, and puts the query in the URL.
- `KeyShortcuts`: on pages with a header or `body[data-keys]` (no header, no login): `[data-key]` clicks or focuses, `g`+`NavItem.Key` goes there, `/` search, `j`/`k` select a row, `Enter` and a click open it (`data-href`, for `Enter` else its first link), the keys inside a row work and show only while it is selected, `s` goes to the column headers, `h`/`l` tabs, `p`/`n` pager or table pages, `1`…`9` chips, `Esc` blurs or goes one breadcrumb up, `Ctrl ,` settings, `Ctrl K` the palette, `?` the help (`Page.Help` adds rows; `Needs` hides a row while nothing matches). `window.pageKeys` handles a page's own keys. Keys never need AltGr on a German layout. The selected row is the hash.
- `TablePages`: `Table{Pages: true}` with more than 10 rows shows 10, 25, 50 or 100 at a time; the choice is kept in `localStorage` and survives `nb.morph`. A script that sorts the rows fires `table:first` on the table to go to the first page.
- `TableSort`: a `Column` with `Sorts` sorts in the browser: times by their moment, numbers with one common unit by value, other text by the browser's language, empty cells and dashes last. The order survives `nb.morph`, also while the table is away. A column with `Href` is sorted by the server.
- `LocalTime`: shows a moment in the browser's time zone, `Relative` as "5m ago" for a week; UTC without JavaScript. A script that morphs calls `nb.localTimes(next)` first; `nb.refresh` does.
- `PaletteSearch`: `Palette.Search` answers `?q=` with `ui.PaletteHits` as JSON; the hits follow the matching commands and only links to the same origin are shown. `Palette.Page` adds "Search for …" at the end.
- `PlainFacets`: `Facets{Plain: true}` shows only labels and choices; a `Default` choice has no x.
- `ThemeButton`: `Header.Theme` with a `User` adds a button (`T`) that steps through auto, light and dark.
- `DropList`: `Drop` with a `Label` lists the chosen files, adds to them and removes them one by one; a file dropped beside the area does not leave the page.
- `DialogKeys`: an opened dialog focuses its first field, else its action; `Ctrl Enter` confirms it; a held `Enter` does not.
- `Messages`: `nb.toast(text, ok)`; errors are `role="alert"` and stay until closed, others are `role="status"` and may close after `--duration-read` (`Message.Auto`) with a bar running down; reduced motion hides the bar. `Message.Inline` stays in the page without a close button.
- `FieldErrorsAria`: a field error sets `aria-invalid` and `aria-describedby` to the error line, which takes the hint's place.
- `Confirm`: a submit `Button` with `data-confirm` naming a `Dialog` submits only through that dialog's action; `nb.confirm(id, text, title)` asks in it from a script.
- `DatesEntered`: `Field{Type: Date}` and `Time` are text fields in `dd.mm.yyyy` and `hh:mm` with a pattern and a sample; a picker button opens the browser's own picker and writes back in the same form (`ui.ParseDate`).
- `CalendarJS`: `Week{Edit: true}` draws, moves and resizes entries and fires `cal:create`, `cal:change`, `cal:open`, `cal:delete`; the app saves and re-renders. Entries are links without JS.

### Tokens

- `OnlyTokens`: parts use tokens only; there are no component tokens.
- `Themes`: a theme is `token/themes/<name>.css`, imported by `token.css`: one rule `:root[data-theme="<name>"]` that sets tokens `token.css` defines, after the `@font-face` rules of fonts it ships beside it. `Brand.Theme` picks one; empty is nobloat. Reduced motion beats a theme.
- `LightAndDark`: light and dark come from the same tokens through `light-dark()`, never from component variants; the theme switch pins one in `localStorage`.
- `AppPalette`: each app has `--app-<name>` and `--app-<name>-dark`; the marks take their colours from these and the `--mark` tokens.
- `States`: `ok`, `warn`, `danger`, `info`, `disabled` (`ui.State`), named by meaning, never by hue.

### Icons and buttons

- `IconsFromSet`: icons come only from `icons/` (16×16, stroke 1.25, square ends, current colour), as `ui.IconX`; a missing one is added there and `go generate` is run.
- `EveryButtonIcon`: every `ui.Button` has an icon before its text (`Refusals`); an icon-only button (`ui.LookIconOnly`) carries its name as `aria-label` and `title`.
- `IconsAria`: an icon next to a word is `aria-hidden="true"`.

## Working on the design system

- `DoneMeansLooked`: a released or changed part is done when `go test ./...` passes and it was looked at in light and dark, at desktop and 393 px.
