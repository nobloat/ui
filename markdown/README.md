# markdown

Renders a small markdown subset to safe HTML on the server, a replacement for a markdown library.

```go
html := markdown.Render(src, markdown.Options{FilesURL: "/files/", Files: names, Ref: refLink, Checkboxes: true})
done, total := markdown.Progress(body)
body, err = markdown.ToggleTask(body, line, true)
code := markdown.CodeLines(markdown.Lines(src))
```

The zero Options render without attachments, references or clickable checkboxes.

**Non-features:** raw HTML, quotes, nested lists, footnotes, client-side rendering.
