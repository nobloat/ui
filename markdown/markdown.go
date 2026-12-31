package markdown

import (
	"errors"
	"html/template"
	"net/url"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode/utf8"
)

type Options struct {
	FilesURL   string
	Files      []string
	Ref        func(label string) (href string, ok bool)
	Checkboxes bool
}

var (
	mdHeading = regexp.MustCompile(`^ {0,3}(#{1,6})(?:[ \t]+(.*?))?(?:[ \t]+#+)?[ \t]*$`)
	mdFence   = regexp.MustCompile("^ {0,3}(`{3,}|~{3,})(.*)$")
	mdItem    = regexp.MustCompile(`^[ \t]*([-*+]|\d{1,9}[.)])(?:[ \t]+(.*?))?[ \t]*$`)
	mdTask    = regexp.MustCompile(`^[ \t]*(?:[-*+]|\d{1,9}[.)])[ \t]+\[([ xX])\](?:[ \t]|$)`)

	mdTableRule = regexp.MustCompile(`^\|?[ \t]*:?-+:?[ \t]*(\|[ \t]*:?-+:?[ \t]*)*\|?$`)
)

func cells(row string) []string {
	row = strings.TrimSpace(row)
	row = strings.TrimPrefix(row, "|")
	if strings.HasSuffix(row, "|") && !strings.HasSuffix(row, `\|`) {
		row = row[:len(row)-1]
	}
	var out []string
	var b strings.Builder
	for i := 0; i < len(row); i++ {
		if row[i] == '\\' && i+1 < len(row) && row[i+1] == '|' {
			b.WriteString(`\|`)
			i++
			continue
		}
		if row[i] == '|' {
			out = append(out, strings.TrimSpace(b.String()))
			b.Reset()
			continue
		}
		b.WriteByte(row[i])
	}
	return append(out, strings.TrimSpace(b.String()))
}

func (r *renderer) table(lines []string, i int) int {
	head, rule := cells(lines[i]), cells(lines[i+1])
	align := make([]string, len(head))
	for c := range align {
		if c < len(rule) {
			l, rt := strings.HasPrefix(rule[c], ":"), strings.HasSuffix(rule[c], ":")
			switch {
			case l && rt:
				align[c] = ` style="text-align:center"`
			case rt:
				align[c] = ` style="text-align:right"`
			}
		}
	}
	row := func(tag string, cs []string) {
		r.b.WriteString("<tr>")
		for c := range head {
			r.b.WriteString("<" + tag + align[c] + ">")
			if c < len(cs) {
				r.inline(cs[c], false)
			}
			r.b.WriteString("</" + tag + ">")
		}
		r.b.WriteString("</tr>\n")
	}
	r.b.WriteString("<table>\n<thead>\n")
	row("th", head)
	r.b.WriteString("</thead>\n<tbody>\n")
	for i += 2; i < len(lines) && strings.HasPrefix(strings.TrimSpace(lines[i]), "|"); i++ {
		row("td", cells(lines[i]))
	}
	r.b.WriteString("</tbody>\n</table>\n")
	return i
}

func mdFenceOpen(line string) (ch byte, n int, ok bool) {
	m := mdFence.FindStringSubmatch(line)
	if m == nil || m[1][0] == '`' && strings.Contains(m[2], "`") {
		return 0, 0, false
	}
	return m[1][0], len(m[1]), true
}

func mdFenceCloses(line string, ch byte, n int) bool {
	s := strings.TrimRight(strings.TrimLeft(line, " "), " \t")
	return len(line)-len(strings.TrimLeft(line, " ")) <= 3 && len(s) >= n && strings.Trim(s, string(ch)) == ""
}

func CodeLines(lines []string) []bool {
	code := make([]bool, len(lines))
	for i := 0; i < len(lines); i++ {
		ch, n, ok := mdFenceOpen(lines[i])
		if !ok {
			continue
		}
		code[i] = true
		for i++; i < len(lines); i++ {
			code[i] = true
			if mdFenceCloses(lines[i], ch, n) {
				break
			}
		}
	}
	return code
}

func Lines(src string) []string {
	return strings.Split(strings.ReplaceAll(src, "\r\n", "\n"), "\n")
}

func Progress(body string) (done, total int) {
	lines := Lines(body)
	code := CodeLines(lines)
	for i, l := range lines {
		if m := mdTask.FindStringSubmatch(l); m != nil && !code[i] {
			total++
			if m[1] != " " {
				done++
			}
		}
	}
	return done, total
}

func ToggleTask(body string, line int, done bool) (string, error) {
	lines := strings.Split(body, "\n")
	if line < 1 || line > len(lines) {
		return "", errors.New("no such line")
	}
	m := mdTask.FindStringSubmatchIndex(lines[line-1])
	if m == nil || CodeLines(lines)[line-1] {
		return "", errors.New("not a task-list item")
	}
	mark := " "
	if done {
		mark = "x"
	}
	l := lines[line-1]
	lines[line-1] = l[:m[2]] + mark + l[m[3]:]
	return strings.Join(lines, "\n"), nil
}

func Render(src string, opt Options) template.HTML {
	r := &renderer{opt: opt}
	lines := Lines(src)
	var para []string
	flush := func() {
		if len(para) > 0 {
			r.b.WriteString("<p>")
			r.inline(strings.Join(para, "\n"), false)
			r.b.WriteString("</p>\n")
			para = nil
		}
	}
	for i := 0; i < len(lines); {
		l := strings.TrimRight(lines[i], " \t")
		if strings.TrimSpace(l) == "" {
			flush()
			i++
			continue
		}
		if ch, n, ok := mdFenceOpen(l); ok {
			flush()
			r.b.WriteString(`<pre tabindex="0"><code>`)
			for i++; i < len(lines) && !mdFenceCloses(lines[i], ch, n); i++ {
				r.esc(lines[i] + "\n")
			}
			r.b.WriteString("</code></pre>\n")
			i++
			continue
		}
		if m := mdHeading.FindStringSubmatch(l); m != nil {
			flush()
			h := strconv.Itoa(len(m[1]))
			r.b.WriteString("<h" + h + ">")
			r.inline(m[2], false)
			r.b.WriteString("</h" + h + ">\n")
			i++
			continue
		}
		if i+1 < len(lines) && strings.HasPrefix(strings.TrimSpace(l), "|") && mdTableRule.MatchString(strings.TrimSpace(lines[i+1])) {
			flush()
			i = r.table(lines, i)
			continue
		}
		if mdItem.MatchString(l) {
			flush()
			i = r.list(lines, i)
			continue
		}
		para = append(para, strings.TrimLeft(l, " \t"))
		i++
	}
	flush()
	return template.HTML(r.b.String())
}

type renderer struct {
	opt Options
	b   strings.Builder
}

func (r *renderer) esc(s string) { r.b.WriteString(template.HTMLEscapeString(s)) }

func (r *renderer) list(lines []string, i int) int {
	first := mdItem.FindStringSubmatch(lines[i])
	ordered := first[1][0] >= '0' && first[1][0] <= '9'
	if ordered {
		if n, _ := strconv.Atoi(first[1][:len(first[1])-1]); n != 1 {
			r.b.WriteString(`<ol start="` + strconv.Itoa(n) + `">` + "\n")
		} else {
			r.b.WriteString("<ol>\n")
		}
	} else {
		r.b.WriteString("<ul>\n")
	}
	for i < len(lines) {
		m := mdItem.FindStringSubmatch(strings.TrimRight(lines[i], " \t"))
		if m == nil || (m[1][0] >= '0' && m[1][0] <= '9') != ordered {
			break
		}
		if _, _, fence := mdFenceOpen(lines[i]); fence {
			break
		}
		line, text := i+1, m[2]
		for i++; i < len(lines); i++ {
			l := lines[i]
			if strings.TrimSpace(l) == "" || (l[0] != ' ' && l[0] != '\t') || mdItem.MatchString(l) {
				break
			}
			if _, _, fence := mdFenceOpen(l); fence {
				break
			}
			text += "\n" + strings.TrimSpace(l)
		}
		if t := mdTask.FindStringSubmatch(lines[line-1]); t != nil {
			text = strings.TrimLeft(text[3:], " \t")
			r.b.WriteString(`<li class="task"><label><input type="checkbox"`)
			if r.opt.Checkboxes {
				r.b.WriteString(` data-line="` + strconv.Itoa(line) + `"`)
			} else {
				r.b.WriteString(" disabled")
			}
			if t[1] != " " {
				r.b.WriteString(" checked")
			}
			r.b.WriteString("> ")
			r.inline(text, false)
			r.b.WriteString("</label></li>\n")
			continue
		}
		r.b.WriteString("<li>")
		r.inline(text, false)
		r.b.WriteString("</li>\n")
	}
	if ordered {
		r.b.WriteString("</ol>\n")
	} else {
		r.b.WriteString("</ul>\n")
	}
	return i
}

const mdPunct = "!\"#$%&'()*+,-./:;<=>?@[\\]^_`{|}~"

func mdAlnum(c byte) bool {
	return c >= '0' && c <= '9' || c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= 0x80
}

func mdSpace(c byte) bool { return c == ' ' || c == '\t' || c == '\n' }

func (r *renderer) inline(s string, inLink bool) {
	noCode := map[int]bool{}
	noEmph := map[string]bool{}
	for i := 0; i < len(s); {
		c := s[i]
		switch {
		case c == '\\' && i+1 < len(s) && strings.IndexByte(mdPunct, s[i+1]) >= 0:
			r.esc(s[i+1 : i+2])
			i += 2
			continue
		case c == '\n':
			r.b.WriteString("<br>\n")
			i++
			continue
		case c == '`':
			n := mdRun(s, i)
			if !noCode[n] {
				if j := mdCodeClose(s, i+n, n); j >= 0 {
					code := strings.ReplaceAll(s[i+n:j], "\n", " ")
					if len(code) > 1 && code[0] == ' ' && code[len(code)-1] == ' ' && strings.Trim(code, " ") != "" {
						code = code[1 : len(code)-1]
					}
					r.b.WriteString("<code>")
					r.esc(code)
					r.b.WriteString("</code>")
					i = j + n
					continue
				}
				noCode[n] = true
			}
			r.esc(s[i : i+n])
			i += n
			continue
		case c == '*' || c == '_':
			n := mdRun(s, i)
			d := min(n, 2)
			key := s[i : i+d]
			if !noEmph[key] && i+n < len(s) && !mdSpace(s[i+n]) && (c == '*' || i == 0 || !mdAlnum(s[i-1])) {
				if j := mdEmphClose(s, i+d, c, d); j >= 0 {
					tag := map[int]string{1: "em", 2: "strong"}[d]
					r.b.WriteString("<" + tag + ">")
					r.inline(s[i+d:j], inLink)
					r.b.WriteString("</" + tag + ">")
					i = j + d
					continue
				}
				noEmph[key] = true
			}
			r.esc(s[i : i+n])
			i += n
			continue
		case !inLink && (c == '[' || c == '!' && strings.HasPrefix(s[i+1:], "[")):
			if n := r.link(s[i:]); n > 0 {
				i += n
				continue
			}
		case !inLink && c == '#' && (i == 0 || !mdAlnum(s[i-1])):
			if n := r.ref(s[i+1:]); n > 0 {
				i += 1 + n
				continue
			}
		}
		_, size := utf8.DecodeRuneInString(s[i:])
		r.esc(s[i : i+size])
		i += size
	}
}

func mdRun(s string, i int) int {
	j := i
	for j < len(s) && s[j] == s[i] {
		j++
	}
	return j - i
}

func mdCodeClose(s string, i, n int) int {
	for i < len(s) {
		if s[i] != '`' {
			i++
			continue
		}
		k := mdRun(s, i)
		if k == n {
			return i
		}
		i += k
	}
	return -1
}

func mdEmphClose(s string, from int, c byte, d int) int {
	for j := from; j < len(s); {
		if s[j] != c {
			j++
			continue
		}
		k := mdRun(s, j)
		e := j + k
		if j > from && !mdSpace(s[j-1]) && k >= d && !(d == 1 && k == 2) && (c == '*' || e == len(s) || !mdAlnum(s[e])) {
			return e - d
		}
		j = e
	}
	return -1
}

func (r *renderer) link(s string) int {
	img := s[0] == '!'
	o := 0
	if img {
		o = 1
	}

	depth, end := 0, -1
	for j := o; j < len(s) && j < o+1000 && end < 0; j++ {
		switch s[j] {
		case '\\':
			j++
		case '[':
			depth++
		case ']':
			if depth--; depth == 0 {
				end = j
			}
		}
	}
	if end < 0 || end+1 >= len(s) || s[end+1] != '(' {
		return 0
	}
	depth, close := 0, -1
	for j := end + 2; j < len(s) && j < end+2+2048 && close < 0; j++ {
		switch c := s[j]; {
		case c <= ' ' || c == 0x7f:
			return 0
		case c == '(':
			depth++
		case c == ')':
			if depth == 0 {
				close = j
			}
			depth--
		}
	}
	if close < 0 {
		return 0
	}
	text, href := s[o+1:end], s[end+2:close]
	if href == "" || !mdSafeURL(href) {
		return 0
	}
	if img && r.ownFile(href) {
		r.b.WriteString(`<img src="`)
		r.esc(href)
		r.b.WriteString(`" alt="`)
		r.esc(text)
		r.b.WriteString(`" loading="lazy">`)
		return close + 1
	}
	r.b.WriteString(`<a href="`)
	r.esc(href)
	r.b.WriteString(`">`)
	if img {
		r.esc(text)
	} else {
		r.inline(text, true)
	}
	r.b.WriteString("</a>")
	return close + 1
}

func mdSafeURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && (u.Scheme == "" || u.Scheme == "http" || u.Scheme == "https" || u.Scheme == "mailto")
}

func (r *renderer) ownFile(href string) bool {
	p := r.opt.FilesURL
	if p == "" || len(href) <= len(p) || !strings.EqualFold(href[:len(p)], p) {
		return false
	}
	name, err := url.PathUnescape(href[len(p):])
	return err == nil && !strings.ContainsAny(name, "/?#") && slices.Contains(r.opt.Files, name)
}

func (r *renderer) ref(s string) int {
	j := 0
	for j < len(s) && j < 5 && (s[j]|0x20 >= 'a' && s[j]|0x20 <= 'z') {
		j++
	}
	if j == 0 || j >= len(s) || s[j] != '-' {
		return 0
	}
	k := j + 1
	for k < len(s) && s[k] >= '0' && s[k] <= '9' {
		k++
	}
	if k == j+1 || k < len(s) && (mdAlnum(s[k]) || s[k] == '_') || r.opt.Ref == nil {
		return 0
	}
	label := strings.ToUpper(s[:k])
	href, ok := r.opt.Ref(label)
	if !ok {
		return 0
	}
	r.b.WriteString(`<a class="ref" href="`)
	r.esc(href)
	r.b.WriteString(`">#` + label + "</a>")
	return k
}
