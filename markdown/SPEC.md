# markdown

## Requirements

- `Constructs`: headings, bold, italic, inline code, fenced code, links, flat and ordered lists, task lists, paragraphs with line breaks and tables render; anything else is text.
  - WHEN a table cell contains `\|` THEN it renders as a pipe.
- `EscapesHTML`: the only tags in the output are the ones the renderer writes.
  - WHEN the input contains raw HTML, entities or quotes in any construct THEN they are escaped.
- `RejectsJavascriptLinks`: links and images allow http, https, mailto and relative URLs only.
  - WHEN a URL is javascript:, data:, vbscript:, file: or contains control characters THEN it stays literal text.
- `TaskRefs`: `#KEY-n` becomes a link when Options.Ref resolves it.
  - WHEN it is inside code or a link, or follows a letter THEN it stays text.
- `CheckboxLines`: task checkboxes carry their 1-based source line with Options.Checkboxes, else they are disabled.
  - WHEN ToggleTask flips a line THEN only that mark changes, CRLF is kept, and lines that are not items or are in code are refused.
- `ImagesOnlyOwnFiles`: an image renders only for a name in Options.Files, under Options.FilesURL.
  - WHEN the image is anything else THEN it renders as a link.
- `Progress`: counts done and total task items.
  - WHEN items are inside a code block THEN they are not counted.
- `CodeLines`: Lines splits as Render numbers lines; CodeLines marks fences and the lines inside them.
  - WHEN a fence is unterminated THEN it runs to the end.
- `Pathological`: rendering stays linear.
  - WHEN the input is 50 000 repeated openers THEN it renders in linear time.
