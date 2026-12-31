---
name: nobloat-ui
description: How a nobloat app builds its pages with the shared ui package (typed pages, ui.css and ui.js from ui.Static, icons, keys, forms with autosave, app icons). Use when building, changing or reviewing any page, template, style or front-end behaviour of a nobloat app, or when working on nobloat/ui and its design system.
---

# nobloat-ui

The rules are in [`SPEC.md`](SPEC.md) ("Design rules", "Working on the design system"). This file says which API carries them.

## Setup

- `AppSetup`: import `github.com/nobloat/ui`, mount `ui.Static()` at `GET /static/ui.css` and `GET /static/ui.js`, and `ui.Icons(brand, "/", "")` at `favicon.svg`, `app-icon.svg` and `manifest.webmanifest` under `/static/`. Add `//go:generate go run github.com/nobloat/ui/cmd/appicons web/static <app>` to `main.go` for the PNGs (`Installable`).
- `AppAssets`: the app's own CSS and JS are file names in its static dir: `Page.Styles`, `Page.Scripts`. App CSS uses tokens only and never restyles a ui class. App scripts use `window.nb` (`nb.$`, `nb.toast`, `nb.morph`, `nb.refresh`, `nb.confirm`, `nb.each`).

## Pages

- `TypedPages`: a handler builds a `ui.Page` and calls `ui.Render(w, page)`; it returns an error instead of a page that breaks a rule (`Refusals`):

  ```go
  ui.Render(w, ui.Page{Title: "Invoices", Lang: "en", Brand: brand, Header: &hdr,
  	Head: &ui.PageHead{Title: "Invoices", Actions: []ui.Button{{Label: "New invoice", Icon: ui.IconPlus, Key: "c", Kind: ui.KindPrimary, Href: "/invoices/new"}}},
  	Main: ui.Table{…}})
  ```

- `Slots`: any type with `Render(io.Writer) error` is a `ui.Node`; text is `ui.Plain` or `ui.Code` (escaped), several nodes `ui.Nodes`, app-written markup `ui.HTML`.
- `Parts`: the Go types are the catalog: page and shell (`Page`, `Brand`, `Header`, `User`, `NavItem`, `PageHead`, `Breadcrumbs`, `Palette`, `Login`, `ErrorState`), blocks (`Card`, `Dashboard`, `StatTile`, `Dialog`, `Menu`, `Settings`, `Split`, `Facets`, `Board`, `Week`, `Month`, `Sync`), components (`Button`, `Link`, `Field`, `Form`, `Select`, `Segmented`, `Checkbox`, `Choices`, `Radios`, `Hidden`, `Drop`, `Editable`, `Table`, `RowList`, `InfoGrid`, `Facts`, `Tabs`, `Tag`, `Chips`, `Pager`, `Message`, `Empty`, `Status`, `ObjectID`, `Avatar`, `Chart`, `Meter`, `Progress`, `RankBars`, `QR`, `Image`, `Markdown`, `Para`, `Quote`, `Arrow`, `Busy`, `ThemeSwitch`).
- `Screens`: the app's test renders every screen with `ui.WriteScreens(dir, app, screens)` (`WriteScreens`).

## Behaviour from fields

- `Keys`: `Button.Key`, `NavItem.Key` (`g`+key), `Field.Key`, `MenuItem.Key`; `Page.Help` for a script's own keys, handled in `window.pageKeys` (`KeyShortcuts`).
- `FormModes`: `Form.Mode` is `ui.ModeGet`, `ui.ModeLive` (filters while typing), `ui.ModeAutosave` (`Autosave`, `Form.Rev` for concurrent edits), `ui.ModeUpload` or `ui.ModeReadOnly`. Field types: `ui.TextInput`, `Password`, `Email`, `Number`, `Tel`, `URL`, `Search`, `Textarea`, `Date`, `Time`, `OneTimeCode`; native attributes go in `Attr`.
- `Settings`: a value that saves on its own is a `ui.Editable` in `ui.Settings` rows; a form you fill in and send keeps plain fields.
- `Brand`: `Page.Brand{Name, Char, Color, ColorDark, Logo, LogoDark, Theme, Icons}`, set once; `Theme` is one of `ui.Themes()`.

## Design work

Change a part in its level's folder; it is done per `DoneMeansLooked`.
