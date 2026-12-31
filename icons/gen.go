//go:build ignore

package main

import (
	"flag"
	"fmt"
	"go/format"
	"log"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

const style = `fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="square" stroke-linejoin="miter"`

func main() {
	check := flag.Bool("check", false, "fail when the generated files are stale instead of writing them")
	flag.Parse()
	files, _ := filepath.Glob("icons/*.svg")
	if len(files) == 0 {
		log.Fatal("no icons")
	}
	tag := regexp.MustCompile(`^<svg ([^>]*)>(.*)</svg>\s*$`)
	var vars, classes, consts strings.Builder
	for _, f := range files {
		b, _ := os.ReadFile(f)
		m := tag.FindStringSubmatch(string(b))
		name := strings.TrimSuffix(filepath.Base(f), ".svg")
		if m == nil || !strings.Contains(m[1], `viewBox="0 0 16 16" `+style) || strings.Contains(m[2], "stroke-width") {
			log.Fatalf("%s: <svg xmlns=… viewBox=\"0 0 16 16\" %s> exactly, no other stroke widths inside (design-system.md: Adding an icon)", f, style)
		}
		uri := strings.NewReplacer(`"`, "'", "#", "%23", "<", "%3C", ">", "%3E").Replace(strings.TrimSpace(string(b)))
		fmt.Fprintf(&vars, "  --icon-%s: url(\"data:image/svg+xml,%s\");\n", name, uri)
		fmt.Fprintf(&classes, ".icon-%s { --icon: var(--icon-%s); }\n", name, name)
		ident := "Icon"
		for _, w := range strings.Split(name, "-") {
			ident += strings.ToUpper(w[:1]) + w[1:]
		}
		fmt.Fprintf(&consts, "\t%s Icon = %q\n", ident, name)
	}
	base, err := os.ReadFile("icons/base.css")
	if err != nil {
		log.Fatal(err)
	}
	rule := regexp.MustCompile(`(?m)^:is\(.*\n`).FindString(string(base))
	css := rule + ":where(:root) {\n" + vars.String() + "}\n" + classes.String()
	src, err := format.Source([]byte("package ui\n\nconst (\n" + consts.String() + ")\n"))
	if err != nil {
		log.Fatal(err)
	}
	for path, want := range map[string]string{"icons/icons.css": css, "icons.go": string(src)} {
		old, _ := os.ReadFile(path)
		switch {
		case string(old) == want:
		case *check:
			log.Fatalf("%s is stale: run go generate", path)
		default:
			if err := os.WriteFile(path, []byte(want), 0o644); err != nil {
				log.Fatal(err)
			}
		}
	}
}
