package ui

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

func TestLayers_tokens(t *testing.T) {
	for _, file := range layerFiles() {
		tokensOnly(t, file)
	}
}

func tokensOnly(t *testing.T, file string) {
	b, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(b), "")
	css = regexp.MustCompile(`@(container|media) [^{]*\([^)]*\)`).ReplaceAllString(css, "")
	css = strings.ReplaceAll(css, "width: 1px; height: 1px", "")
	raw := regexp.MustCompile(`(?:^|[^\w.-])(-?\d*\.?\d+(?:px|rem|em|ms|s))\b|opacity:\s*(\.\d+|0\.\d+)|font-weight:\s*(\d+|bold|bolder|lighter)`)

	colour := regexp.MustCompile(`(#[0-9a-fA-F]{3,8}\b|\b(?:rgba?|hsla?|hwb|lab|lch|oklab|oklch)\(|(?:^|[^\w-])(?:white|black|gr[ae]y|red|green|blue|yellow|orange|purple|pink)(?:[^\w-]|$))`)
	for i, line := range strings.Split(css, "\n") {
		for _, m := range raw.FindAllStringSubmatch(line, -1) {
			if v := m[1] + m[2] + m[3]; v != "1em" {
				t.Errorf("%s:%d: %s is not a token", file, i+1, v)
			}
		}
		for _, m := range colour.FindAllString(line, -1) {
			t.Errorf("%s:%d: colour %q is not a token", file, i+1, strings.Trim(m, " ,;:()"))
		}
	}
}

func TestLayers_defined(t *testing.T) {
	var all strings.Builder
	for _, g := range []string{"*.go", "token/*.css", "icons/icons.css", "components/*.css", "blocks/*.css", "shell/*.css"} {
		files, _ := filepath.Glob(g)
		for _, f := range files {
			b, _ := os.ReadFile(f)
			all.Write(b)
		}
	}
	defined := map[string]bool{}
	for _, m := range regexp.MustCompile(`(--[\w-]+)\s*:`).FindAllStringSubmatch(all.String(), -1) {
		defined[m[1]] = true
	}
	for _, file := range layerFiles() {
		b, _ := os.ReadFile(file)
		for i, line := range strings.Split(string(b), "\n") {
			for _, m := range regexp.MustCompile(`var\((--[\w-]+)\)`).FindAllStringSubmatch(line, -1) {
				if !defined[m[1]] {
					t.Errorf("%s:%d: %s is not defined", file, i+1, m[1])
				}
			}
		}
	}
}

func layerFiles() []string {
	files := []string{"token/base.css"}
	for _, level := range Levels {
		parts, _ := filepath.Glob(level + "/*.css")
		files = append(files, parts...)
	}
	return files
}

func TestLayers_upward(t *testing.T) {
	owner := map[string]int{}
	tmpl := regexp.MustCompile(`\{\{.*?\}\}`)
	attr := regexp.MustCompile(`class="([^"]*)"`)
	for i := len(Levels) - 1; i >= 0; i-- {
		files, _ := filepath.Glob(Levels[i] + "/*.*")
		for _, f := range files {
			b, _ := os.ReadFile(f)
			for _, m := range attr.FindAllStringSubmatch(tmpl.ReplaceAllString(string(b), " "), -1) {
				for _, c := range strings.Fields(m[1]) {
					owner[c] = i
				}
			}
		}
	}
	src, _ := os.ReadFile("ui.go")
	for _, m := range regexp.MustCompile(`"([a-z][a-z0-9-]*)"`).FindAllStringSubmatch(string(src), -1) {
		owner[m[1]] = 0
	}
	sel := regexp.MustCompile(`(?:^|[{}])([^{}@]+)\{`)
	class := regexp.MustCompile(`\.([a-zA-Z][\w-]*)`)
	for i, level := range Levels {
		files, _ := filepath.Glob(level + "/*.css")
		for _, f := range files {
			b, _ := os.ReadFile(f)
			css := regexp.MustCompile(`(?s)/\*.*?\*/`).ReplaceAllString(string(b), "")
			for _, s := range sel.FindAllStringSubmatch(css, -1) {
				for _, c := range class.FindAllStringSubmatch(s[1], -1) {
					if o, ok := owner[c[1]]; ok && o > i {
						t.Errorf("%s: .%s belongs to %s, a level above", f, c[1], Levels[o])
					}
				}
			}
		}
	}
}
