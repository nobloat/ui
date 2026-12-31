# ui

A minimal alternative to a UI framework and component library for nobloat apps: a page is a Go value, `ui` renders it, refuses what the design rules forbid (a button without an icon, a field without a label) and serves one `ui.css` and one `ui.js` shared by all apps. Standard library only, no npm.

## Use

```sh
go get github.com/nobloat/ui
```

```go
mux.Handle("GET /static/ui.css", ui.Static())
mux.Handle("GET /static/ui.js", ui.Static())

err := ui.Render(w, ui.Page{Title: "Users", Header: &header,
	Head: &ui.PageHead{Title: "Users", Actions: []ui.Button{{Label: "New user", Icon: ui.IconPlus, Key: "c", Kind: ui.KindPrimary, Href: "/users/new"}}},
	Main: ui.Table{…},
})
```

Texts are plain strings, icons are `ui.IconX` constants, and any type with `Render(io.Writer) error` fits a slot. App icons and the manifest: `ui.Icons` and `go run github.com/nobloat/ui/cmd/appicons <static-dir> <app>`. How to build pages: [SKILL.md](SKILL.md); the rules: [SPEC.md](SPEC.md).

## Non-features

- No framework, no Node, no build step; one design for every app, and an app never restyles a ui part.

## Develop

```sh
go test ./...
go generate .    # regenerate icons/icons.css and icons.go from icons/*.svg
```

The earlier copy-in version and its showcase are on the [`v2`](https://github.com/nobloat/ui/tree/v2) branch.

## License

[MIT](LICENSE). The bundled Comfortaa fonts are under the [SIL Open Font License 1.1](token/themes/comfortaa-OFL.txt); `ui.Static()` serves the notice as `comfortaa-OFL.txt`.
