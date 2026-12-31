package markdown

import (
	"strings"
	"testing"
)

type mdCase struct{ name, in, want string }

func checkMD(t *testing.T, opt Options, cases []mdCase) {
	t.Helper()
	for _, c := range cases {
		if got := strings.TrimSpace(string(Render(c.in, opt))); got != c.want {
			t.Errorf("%s:\n in   %q\n got  %q\n want %q", c.name, c.in, got, c.want)
		}
	}
}

func TestConstructs(t *testing.T) {
	checkMD(t, Options{}, []mdCase{
		{"empty", "", ""},
		{"paragraph", "a\nb\n\nc", "<p>a<br>\nb</p>\n<p>c</p>"},
		{"crlf", "a\r\nb", "<p>a<br>\nb</p>"},
		{"h1", "# Title", "<h1>Title</h1>"},
		{"h4 closing hashes", "#### Plan ##", "<h4>Plan</h4>"},
		{"h7 is text", "####### x", "<p>####### x</p>"},
		{"hash without space is text", "#tag", "<p>#tag</p>"},
		{"bold", "**b**", "<p><strong>b</strong></p>"},
		{"bold underscores", "__b__", "<p><strong>b</strong></p>"},
		{"italic", "*i* _j_", "<p><em>i</em> <em>j</em></p>"},
		{"bold in italic", "*a **b** c*", "<p><em>a <strong>b</strong> c</em></p>"},
		{"italic in bold", "**a *b***", "<p><strong>a <em>b</em></strong></p>"},
		{"triple", "***x***", "<p><strong><em>x</em></strong></p>"},
		{"unclosed", "**a *b", "<p>**a *b</p>"},
		{"space after opener", "a * b * c", "<p>a * b * c</p>"},
		{"intraword underscore", "snake_case_name", "<p>snake_case_name</p>"},
		{"intraword star", "a*b*c", "<p>a<em>b</em>c</p>"},
		{"empty emphasis", "****", "<p>****</p>"},
		{"escaped star", `\*no\*`, "<p>*no*</p>"},
		{"inline code", "a `x*y*` b", "<p>a <code>x*y*</code> b</p>"},
		{"double backtick code", "``a ` b``", "<p><code>a ` b</code></p>"},
		{"code strips one space", "`` `x` ``", "<p><code>`x`</code></p>"},
		{"unclosed backtick", "a `b", "<p>a `b</p>"},
		{"fence", "```go\nx := **1**\n```\nafter", "<pre tabindex=\"0\"><code>x := **1**\n</code></pre>\n<p>after</p>"},
		{"tilde fence", "~~~\na\n~~~", "<pre tabindex=\"0\"><code>a\n</code></pre>"},
		{"fence needs longer close", "````\n```\n````", "<pre tabindex=\"0\"><code>```\n</code></pre>"},
		{"unterminated fence", "```\na\n\nb", "<pre tabindex=\"0\"><code>a\n\nb\n</code></pre>"},
		{"fence interrupts paragraph", "p\n```\nc\n```", "<p>p</p>\n<pre tabindex=\"0\"><code>c\n</code></pre>"},
		{"link", "[a *b*](https://x.org/p?q=1&r=2)", `<p><a href="https://x.org/p?q=1&amp;r=2">a <em>b</em></a></p>`},
		{"relative link", "[f](/ZK-42/files/a.log)", `<p><a href="/ZK-42/files/a.log">f</a></p>`},
		{"mailto", "[m](mailto:a@b.c)", `<p><a href="mailto:a@b.c">m</a></p>`},
		{"link with parens", "[w](https://e.org/a_(b))", `<p><a href="https://e.org/a_(b)">w</a></p>`},
		{"no nested links", "[[a](http://b)](http://c)", `<p><a href="http://c">[a](http://b)</a></p>`},
		{"link url with space is text", "[a](b c)", "<p>[a](b c)</p>"},
		{"bracket without url", "[a] b", "<p>[a] b</p>"},
		{"list", "- a\n- b", "<ul>\n<li>a</li>\n<li>b</li>\n</ul>"},
		{"star list", "* a\n+ b", "<ul>\n<li>a</li>\n<li>b</li>\n</ul>"},
		{"ordered", "1. a\n2. b", "<ol>\n<li>a</li>\n<li>b</li>\n</ol>"},
		{"ordered start", "3) a", "<ol start=\"3\">\n<li>a</li>\n</ol>"},
		{"kind change", "- a\n1. b", "<ul>\n<li>a</li>\n</ul>\n<ol>\n<li>b</li>\n</ol>"},
		{"continuation", "- a\n  more\n- b", "<ul>\n<li>a<br>\nmore</li>\n<li>b</li>\n</ul>"},
		{"nested flat", "- a\n  - b", "<ul>\n<li>a</li>\n<li>b</li>\n</ul>"},
		{"list after paragraph", "p\n- a", "<p>p</p>\n<ul>\n<li>a</li>\n</ul>"},
		{"bold line is no list", "**b** x", "<p><strong>b</strong> x</p>"},
		{"task list disabled", "- [ ] a\n- [x] **b**", "<ul>\n<li class=\"task\"><label><input type=\"checkbox\" disabled> a</label></li>\n<li class=\"task\"><label><input type=\"checkbox\" disabled checked> <strong>b</strong></label></li>\n</ul>"},
		{"brackets without space is no task", "- [x]y", "<ul>\n<li>[x]y</li>\n</ul>"},
		{"table", "| a | b |\n|---|--:|\n| 1 | **2** |", "<table>\n<thead>\n<tr><th>a</th><th style=\"text-align:right\">b</th></tr>\n</thead>\n<tbody>\n<tr><td>1</td><td style=\"text-align:right\"><strong>2</strong></td></tr>\n</tbody>\n</table>"},
		{"table: an escaped pipe, a missing cell", "|a|b|\n|-|-|\n|x \\| y|", "<table>\n<thead>\n<tr><th>a</th><th>b</th></tr>\n</thead>\n<tbody>\n<tr><td>x | y</td><td></td></tr>\n</tbody>\n</table>"},
		{"a pipe line without the rule is text", "|a|b|\nnot a rule", "<p>|a|b|<br>\nnot a rule</p>"},
		{"quote is text", "> q", "<p>&gt; q</p>"},
		{"unicode", "ä *ö*", "<p>ä <em>ö</em></p>"},
	})
}

func TestEscapesHTML(t *testing.T) {
	opt := Options{FilesURL: "/ZK-42/files/", Files: []string{"a.png"}, Ref: func(string) (string, bool) { return "/x", true }, Checkboxes: true}
	checkMD(t, opt, []mdCase{
		{"script", "<script>alert(1)</script>", "<p>&lt;script&gt;alert(1)&lt;/script&gt;</p>"},
		{"img onerror", `<img src=x onerror="alert(1)">`, "<p>&lt;img src=x onerror=&#34;alert(1)&#34;&gt;</p>"},
		{"in heading", "# <b>x</b>", "<h1>&lt;b&gt;x&lt;/b&gt;</h1>"},
		{"in bold", "**<i>x</i>**", "<p><strong>&lt;i&gt;x&lt;/i&gt;</strong></p>"},
		{"in code", "`<script>`", "<p><code>&lt;script&gt;</code></p>"},
		{"in fence", "```\n</code></pre><script>x</script>\n```", "<pre tabindex=\"0\"><code>&lt;/code&gt;&lt;/pre&gt;&lt;script&gt;x&lt;/script&gt;\n</code></pre>"},
		{"in unterminated fence", "```\n<script>", "<pre tabindex=\"0\"><code>&lt;script&gt;\n</code></pre>"},
		{"in link text", "[<img src=x onerror=alert(1)>](http://a)", `<p><a href="http://a">&lt;img src=x onerror=alert(1)&gt;</a></p>`},
		{"quote breaks out of href", `[x](http://a"onmouseover="alert(1))`, `<p><a href="http://a&#34;onmouseover=&#34;alert(1)">x</a></p>`},
		{"single quote href", `[x](/a'onclick='b)`, `<p><a href="/a&#39;onclick=&#39;b">x</a></p>`},
		{"img alt", `![a"onerror="x](/ZK-42/files/a.png)`, `<p><img src="/ZK-42/files/a.png" alt="a&#34;onerror=&#34;x" loading="lazy"></p>`},
		{"img src quote", `![a](/ZK-42/files/a.png"onerror="x)`, `<p><a href="/ZK-42/files/a.png&#34;onerror=&#34;x">a</a></p>`},
		{"entity", "&lt; &amp;", "<p>&amp;lt; &amp;amp;</p>"},
		{"task item html", "- [ ] <svg onload=x>", "<ul>\n<li class=\"task\"><label><input type=\"checkbox\" data-line=\"1\"> &lt;svg onload=x&gt;</label></li>\n</ul>"},
		{"nested emphasis html", "*a **<b>** c*", "<p><em>a <strong>&lt;b&gt;</strong> c</em></p>"},
		{"unbalanced emphasis keeps tags balanced", "**a *b** c*", "<p><strong>a *b</strong> c*</p>"},
	})

	for _, in := range []string{"<", "*<*", "[<](<)", "`<", "![<](/ZK-42/files/<)", "#<ZK-1", "- [ ] <", "```\n<"} {
		out := string(Render(in, opt))
		if strings.Contains(strings.NewReplacer("<p>", "", "</p>", "", "<br>", "", "<em>", "", "</em>", "", "<code>", "", "</code>", "", `<pre tabindex="0">`, "", "</pre>", "", "<ul>", "", "</ul>", "", "<li", "", "</li>", "", "<label>", "", "</label>", "", "<input", "", "<a ", "", "</a>", "").Replace(out), "<") {
			t.Errorf("%q → %q contains a raw <", in, out)
		}
	}
}

func TestRejectsJavascriptLinks(t *testing.T) {
	opt := Options{FilesURL: "/ZK-42/files/", Files: []string{"a.png"}}
	for _, in := range []string{
		"[x](javascript:alert(1))",
		"[x](JaVaScRiPt:alert(1))",
		"[x](data:text/html;base64,PHNjcmlwdD4=)",
		"[x](vbscript:msgbox)",
		"[x](file:///etc/passwd)",
		"[x](\x01javascript:alert(1))",
		"[x](java\tscript:alert(1))",
		"![x](javascript:alert(1))",
		"[**x**](javascript:alert(1))",
	} {
		out := string(Render(in, opt))
		if strings.Contains(out, "<a") || strings.Contains(out, "<img") {
			t.Errorf("%q rendered a link: %s", in, out)
		}
	}

	if out := string(Render("[x](javascript&#58;alert(1))", opt)); strings.Contains(out, "javascript:") {
		t.Errorf("entity scheme: %s", out)
	}
	checkMD(t, opt, []mdCase{{"rejected link is literal text", "[x](javascript:alert(1))", "<p>[x](javascript:alert(1))</p>"}})
}

func TestTaskRefs(t *testing.T) {
	ref := func(label string) (string, bool) {
		if label == "ZK-17" || label == "ZK-42" {
			return "/" + label, true
		}
		return "", false
	}
	checkMD(t, Options{Ref: ref}, []mdCase{
		{"ref", "see #ZK-17.", `<p>see <a class="ref" href="/ZK-17">#ZK-17</a>.</p>`},
		{"lower case", "#zk-42", `<p><a class="ref" href="/ZK-42">#ZK-42</a></p>`},
		{"unknown", "#ZK-99", "<p>#ZK-99</p>"},
		{"not inside code", "`#ZK-17`", "<p><code>#ZK-17</code></p>"},
		{"not inside fence", "```\n#ZK-17\n```", "<pre tabindex=\"0\"><code>#ZK-17\n</code></pre>"},
		{"not after a letter", "a#ZK-17", "<p>a#ZK-17</p>"},
		{"not followed by letters", "#ZK-17a #ZK-17_", "<p>#ZK-17a #ZK-17_</p>"},
		{"not inside a link", "[#ZK-17](/x)", `<p><a href="/x">#ZK-17</a></p>`},
		{"in heading", "## #ZK-17", `<h2><a class="ref" href="/ZK-17">#ZK-17</a></h2>`},
		{"in bold", "**#ZK-17**", `<p><strong><a class="ref" href="/ZK-17">#ZK-17</a></strong></p>`},
		{"issue number", "#1234", "<p>#1234</p>"},
	})
	checkMD(t, Options{}, []mdCase{{"no resolver", "#ZK-17", "<p>#ZK-17</p>"}})
}

func TestCheckboxLines(t *testing.T) {
	body := "Plan\n\n- [x] reproduce\n- [ ] fix\n  details\n\n```\n- [ ] not a task\n```\n1. [X] numbered"
	out := string(Render(body, Options{Checkboxes: true}))
	for _, want := range []string{
		`<input type="checkbox" data-line="3" checked> reproduce`,
		`<input type="checkbox" data-line="4"> fix<br>`,
		`<input type="checkbox" data-line="10" checked> numbered`,
		"- [ ] not a task",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing %q in\n%s", want, out)
		}
	}
	if strings.Count(out, "<input") != 3 {
		t.Errorf("want 3 checkboxes:\n%s", out)
	}

	got, err := ToggleTask(body, 4, true)
	if err != nil || got != strings.Replace(body, "- [ ] fix", "- [x] fix", 1) {
		t.Errorf("toggle on: %q %v", got, err)
	}
	if got, err := ToggleTask(body, 3, false); err != nil || !strings.Contains(got, "- [ ] reproduce") {
		t.Errorf("toggle off: %q %v", got, err)
	}
	if got, err := ToggleTask("a\r\n- [ ] b\r\n", 2, true); err != nil || got != "a\r\n- [x] b\r\n" {
		t.Errorf("crlf: %q %v", got, err)
	}
	for _, line := range []int{0, 1, 5, 8, 11, -1} {
		if _, err := ToggleTask(body, line, true); err == nil {
			t.Errorf("line %d: want an error", line)
		}
	}
}

func TestImagesOnlyOwnFiles(t *testing.T) {
	opt := Options{FilesURL: "/ZK-42/files/", Files: []string{"a.png", "my shot.png"}}
	checkMD(t, opt, []mdCase{
		{"own", "![a](/ZK-42/files/a.png)", `<p><img src="/ZK-42/files/a.png" alt="a" loading="lazy"></p>`},
		{"own escaped name", "![s](/ZK-42/files/my%20shot.png)", `<p><img src="/ZK-42/files/my%20shot.png" alt="s" loading="lazy"></p>`},
		{"other task", "![a](/ZK-41/files/a.png)", `<p><a href="/ZK-41/files/a.png">a</a></p>`},
		{"unknown file", "![b](/ZK-42/files/b.png)", `<p><a href="/ZK-42/files/b.png">b</a></p>`},
		{"external", "![t](https://evil.example/t.gif)", `<p><a href="https://evil.example/t.gif">t</a></p>`},
		{"traversal", "![a](/ZK-42/files/x/../a.png)", `<p><a href="/ZK-42/files/x/../a.png">a</a></p>`},
		{"alt is not markdown", "![*a*](/ZK-42/files/a.png)", `<p><img src="/ZK-42/files/a.png" alt="*a*" loading="lazy"></p>`},
	})
	checkMD(t, Options{}, []mdCase{{"no files url", "![a](/ZK-42/files/a.png)", `<p><a href="/ZK-42/files/a.png">a</a></p>`}})
}

func TestProgress(t *testing.T) {
	for _, c := range []struct {
		in          string
		done, total int
	}{
		{"", 0, 0},
		{"- [ ] a\n- [x] b\n* [X] c\n1. [ ] d", 2, 4},
		{"```\n- [x] a\n```\n- [ ] b", 0, 1},
		{"~~~\n- [x] unterminated", 0, 0},
		{"- [x]b\n- [] c\n[x] d", 0, 0},
		{"  - [x] nested\r\n", 1, 1},
	} {
		if d, n := Progress(c.in); d != c.done || n != c.total {
			t.Errorf("%q: %d/%d, want %d/%d", c.in, d, n, c.done, c.total)
		}
	}
}

func TestPathological(t *testing.T) {
	for _, in := range []string{strings.Repeat("*a ", 50000), strings.Repeat("[", 50000), strings.Repeat("`a ", 50000), strings.Repeat("[a](", 20000), strings.Repeat("_a ", 50000)} {
		Render(in, Options{})
	}
}

func TestCodeLines(t *testing.T) {
	lines := Lines("a\r\n```\n# x\n```\n~~~\nopen")
	if len(lines) != 6 || lines[0] != "a" {
		t.Fatalf("%q", lines)
	}
	want := []bool{false, true, true, true, true, true}
	for i, c := range CodeLines(lines) {
		if c != want[i] {
			t.Errorf("line %d: code %v", i+1, c)
		}
	}
}

var allowedTags = strings.NewReplacer("<p>", "", "</p>", "", "<br>", "", "<em>", "", "</em>", "", "<strong>", "", "</strong>", "",
	"<code>", "", "</code>", "", `<pre tabindex="0">`, "", "</pre>", "", "<ul>", "", "</ul>", "", "<ol>", "", `<ol start="`, "", "</ol>", "",
	"<li", "", "</li>", "", "<label>", "", "</label>", "", "<input", "", "<a ", "", "</a>", "", "<img ", "",
	"<h1>", "", "</h1>", "", "<h2>", "", "</h2>", "", "<h3>", "", "</h3>", "", "<h4>", "", "</h4>", "", "<h5>", "", "</h5>", "", "<h6>", "", "</h6>", "")

func FuzzEscapesHTML(f *testing.F) {
	for _, s := range []string{"<script>alert(1)</script>", "# <b>x</b>", "- [ ] <svg onload=x>\n1. [x] *a*", "```\n<\n```", "[x](javascript:alert(1))",
		"![a](/ZK-42/files/a.png\"onerror=\"x)", "**a *b** c*", `#ZK-1 x \*`, "[[a](http://b)](http://c)", "~~~\n- [ ] x"} {
		f.Add(s)
	}
	opt := Options{FilesURL: "/ZK-42/files/", Files: []string{"a.png"}, Ref: func(string) (string, bool) { return "/x\"<", true }, Checkboxes: true}
	f.Fuzz(func(t *testing.T, in string) {
		out := string(Render(in, opt))
		if rest := allowedTags.Replace(out); strings.Contains(rest, "<") {
			t.Fatalf("%q → %q contains a raw <", in, out)
		}
		if strings.Contains(strings.ToLower(out), "href=\"javascript") {
			t.Fatalf("%q → %q", in, out)
		}
		done, total := Progress(in)
		if done > total || strings.Count(out, "data-line=") != total {
			t.Fatalf("%q: progress %d/%d, %d checkboxes", in, done, total, strings.Count(out, "data-line="))
		}
		for i, l := range Lines(in) {
			if got, err := ToggleTask(in, i+1, true); err == nil {
				if d, n := Progress(got); n != total || d < done {
					t.Fatalf("toggling line %d (%q) of %q: %d/%d", i+1, l, in, d, n)
				}
			}
		}
	})
}
