package ui

import (
	"bytes"
	"cmp"
	"crypto/sha256"
	"embed"
	"fmt"
	"html"
	"html/template"
	"image"
	"image/color"
	"image/png"
	"io"
	"io/fs"
	"maps"
	"math"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/nobloat/ui/markdown"
)

func Static() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		css, js := Assets()
		name := path.Base(r.URL.Path)
		var b []byte
		switch name {
		case "ui.css":
			b = css
		case "ui.js":
			b = js
		default:
			if strings.HasSuffix(name, ".woff2") || name == "comfortaa-OFL.txt" {
				if f, err := files.ReadFile("token/themes/" + name); err == nil {
					b = f
					break
				}
			}
			http.NotFound(w, r)
			return
		}
		sum := sha256.Sum256(b)
		w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sum[:8]))
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(b))
	})
}

var Assets = sync.OnceValues(func() (css, js []byte) { return Bundle(files) })

func Bundle(fsys fs.FS) (css, js []byte) {
	var out, script bytes.Buffer
	out.WriteString("/* nobloat/ui: every part, served by ui.Static: do not copy */\n")
	for _, f := range []string{"token/token.css", "token/base.css", "icons/icons.css"} {
		b, _ := fs.ReadFile(fsys, f)
		if f == "token/token.css" {
			for _, m := range themeImport.FindAllSubmatch(b, -1) {
				t, _ := fs.ReadFile(fsys, "token/themes/"+string(m[1])+".css")
				fmt.Fprintf(&out, "\n/* token/themes/%s.css */\n%s", m[1], t)
			}
			b = themeImport.ReplaceAll(b, nil)
		}
		fmt.Fprintf(&out, "\n/* %s */\n%s", f, b)
	}
	base, _ := fs.ReadFile(fsys, "nb.js")
	fmt.Fprintf(&script, "// nobloat/ui: every part, served by ui.Static: do not copy\n\n// nb.js\n%s", base)
	for _, l := range Levels {
		ents, _ := fs.ReadDir(fsys, l)
		var stems []string
		for _, e := range ents {
			if stem, ok := strings.CutSuffix(e.Name(), ".css"); ok {
				stems = append(stems, stem)
			} else if stem, ok := strings.CutSuffix(e.Name(), ".js"); ok {
				stems = append(stems, stem)
			}
		}
		slices.Sort(stems)
		stems = slices.Compact(stems)
		for _, stem := range stems {
			p := l + "/" + stem
			if b, err := fs.ReadFile(fsys, p+".css"); err == nil {
				fmt.Fprintf(&out, "\n/* %s */\n%s", p, b)
			}
			if b, err := fs.ReadFile(fsys, p+".js"); err == nil {
				fmt.Fprintf(&script, "\n// %s\n%s", p, b)
			}
		}
	}
	return out.Bytes(), script.Bytes()
}

var Levels = []string{"components", "blocks", "shell"}

var themeImport = regexp.MustCompile(`@import url\(themes/([a-z0-9]+)\.css\);\n?`)

func Themes() []string {
	b, _ := files.ReadFile("token/token.css")
	names := []string{"nobloat"}
	for _, m := range themeImport.FindAllSubmatch(b, -1) {
		names = append(names, string(m[1]))
	}
	return names
}

type HelpRow struct {
	Keys  string
	Label string
	Needs string
}

type Nodes []Node

func (ns Nodes) Render(w io.Writer) error {
	for i, n := range ns {
		if i > 0 {
			io.WriteString(w, " ")
		}
		if err := n.Render(w); err != nil {
			return err
		}
	}
	return nil
}

type HTML string

func (h HTML) Render(w io.Writer) error {
	_, err := io.WriteString(w, string(h))
	return err
}

//go:generate go run icons/gen.go

//go:embed token nb.js components/*.css components/*.js components/*.html blocks/*.css blocks/*.js blocks/*.html shell/*.css shell/*.js shell/*.html icons/icons.css marks
var files embed.FS

type Node interface {
	Render(w io.Writer) error
}

func CheckKey(k string) error {
	if strings.ContainsAny(k, `[]{}\@|~€²³µ`) {
		return fmt.Errorf("key %q needs AltGr on a German layout", k)
	}
	return nil
}

func chord(keys string) string {
	return strings.ReplaceAll(strings.Join(strings.Fields(keys), " + "), "Enter", "↵")
}

func Slot(n Node) (template.HTML, error) {
	if n == nil {
		return "", nil
	}
	var b bytes.Buffer
	err := n.Render(&b)
	return template.HTML(b.String()), err
}

func Slots(ns []Node) (template.HTML, error) {
	var s template.HTML
	for _, n := range ns {
		h, err := Slot(n)
		if err != nil {
			return "", err
		}
		s += h
	}
	return s, nil
}

var tmpl = map[string]*template.Template{}

func init() {
	fs.WalkDir(files, ".", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".html") {
			return err
		}
		key := strings.TrimSuffix(path, ".html")
		b, _ := files.ReadFile(path)
		tmpl[key] = template.Must(template.New(key).Parse(strings.TrimSpace(string(b))))
		return nil
	})
}

func Exec(w io.Writer, name string, v any) error {
	t := tmpl[name]
	if t == nil {
		return fmt.Errorf("no template %s", name)
	}
	return t.Execute(w, v)
}

func Render(w io.Writer, n Node) error {
	var b bytes.Buffer
	if err := n.Render(&b); err != nil {
		return err
	}
	_, err := w.Write(b.Bytes())
	return err
}

func MarkChar(app string) template.HTML {
	b, err := files.ReadFile("marks/" + app + ".svg")
	if err != nil {
		return ""
	}
	m := markCh.FindSubmatch(b)
	if m == nil {
		return ""
	}
	return template.HTML(m[1])
}

var markCh = regexp.MustCompile(`<g class="ch">(.*?)</g>`)

func MarkColours(app string) (light, dark string) {
	b, err := files.ReadFile("marks/" + app + ".svg")
	if err != nil {
		return "", ""
	}
	m := markColour.FindAllSubmatch(b, 2)
	if len(m) != 2 {
		return "", ""
	}
	return string(m[0][1]), string(m[1][1])
}

var markColour = regexp.MustCompile(`\.ch\{color:(#[0-9a-f]{6})`)

var radiusControl = regexp.MustCompile(`--radius-control:\s*([\d.]+)rem`)

func ControlRadius() float64 {
	b, _ := files.ReadFile("token/token.css")
	m := radiusControl.FindSubmatch(b)
	if m == nil {
		return 0
	}
	var r float64
	fmt.Sscan(string(m[1]), &r)
	return r
}

type State string

const (
	OK       State = "ok"
	Warn     State = "warn"
	Danger   State = "danger"
	Info     State = "info"
	Disabled State = "disabled"
)

type Icon string

type Board struct {
	Columns []BoardColumn
	Edit    bool
}

type BoardColumn struct {
	ID    string
	State State
	Name  string
	New   string
	Items []Node
}

func (b Board) Render(w io.Writer) error {
	type col struct {
		ID, State, Name, New, Plus string
		Count                      int
		Items                      template.HTML
	}
	cols := make([]col, len(b.Columns))
	for i, x := range b.Columns {
		items, err := Slots(x.Items)
		if err != nil {
			return err
		}
		cols[i] = col{x.ID, string(x.State), x.Name, x.New, "", len(x.Items), items}
		if x.New != "" {
			cols[i].Plus = string(IconPlus)
		}
	}
	return Exec(w, "blocks/board", struct {
		Edit bool
		Cols []col
	}{b.Edit, cols})
}

type BoardCard struct {
	ID, Href, Label, Meta string
}

func (c BoardCard) Render(w io.Writer) error {
	if c.ID == "" || c.Href == "" || c.Label == "" {
		return fmt.Errorf("board card %q: needs an id, a link and a label", c.ID)
	}
	return Exec(w, "blocks/board-card", c)
}

type Card struct {
	Title  string
	Icon   string
	Level  int
	Action *Button
	Href   string
	Note   string
	Body   []Node
}

func (k Card) Render(w io.Writer) error {
	body, err := Slots(k.Body)
	if err != nil {
		return err
	}
	if k.Href != "" && (k.Action != nil || strings.Contains(string(body), "<a ") || strings.Contains(string(body), "<button")) {
		return fmt.Errorf("card %q: a card that is a link holds no other link or button (Card)", k.Title)
	}
	var action template.HTML
	if k.Action != nil {
		a := *k.Action
		a.Look = LookIconOnly
		if action, err = Slot(a); err != nil {
			return err
		}
	}
	return Exec(w, "blocks/card", struct {
		Title, Icon, Href, Note string
		H3, Out                 bool
		Action, Body            template.HTML
	}{k.Title, k.Icon, k.Href, k.Note, k.Level == 3, strings.Contains(k.Href, "://"), action, body})
}

type Dashboard struct {
	Tiles []StatTile
	Cards []Card
}

func (d Dashboard) Render(w io.Writer) error {
	var tiles, cards bytes.Buffer
	for _, t := range d.Tiles {
		if err := t.Render(&tiles); err != nil {
			return err
		}
	}
	for _, k := range d.Cards {
		if err := k.Render(&cards); err != nil {
			return err
		}
	}
	return Exec(w, "blocks/dashboard", struct{ Tiles, Cards template.HTML }{template.HTML(tiles.String()), template.HTML(cards.String())})
}

type Dialog struct {
	ID      string
	Title   string
	Body    []Node
	Actions []Button
	Action  string
	Open    bool
}

func (d Dialog) Render(w io.Writer) error {
	id := d.ID
	body, err := Slots(d.Body)
	if err != nil {
		return err
	}
	var actions template.HTML
	for _, b := range d.Actions {
		if b.Href == "" {
			b = b.With("type", "submit")
		}
		h, err := Slot(b)
		if err != nil {
			return err
		}
		actions += h
	}
	return Exec(w, "blocks/dialog", struct {
		ID, Title, Action, X string
		Body, Actions        template.HTML
		Open                 bool
	}{id, d.Title, d.Action, string(IconX), body, actions, d.Open})
}

type ErrorState struct {
	Code   int
	Text   string
	Ref    string
	Action Button
}

var dotFont = [10][7]string{
	{"01110", "10001", "10011", "10101", "11001", "10001", "01110"},
	{"00100", "01100", "00100", "00100", "00100", "00100", "01110"},
	{"01110", "10001", "00001", "00010", "00100", "01000", "11111"},
	{"11110", "00001", "00001", "01110", "00001", "00001", "11110"},
	{"00010", "00110", "01010", "10010", "11111", "00010", "00010"},
	{"11111", "10000", "11110", "00001", "00001", "10001", "01110"},
	{"00110", "01000", "10000", "11110", "10001", "10001", "01110"},
	{"11111", "00001", "00010", "00100", "01000", "01000", "01000"},
	{"01110", "10001", "10001", "01110", "10001", "10001", "01110"},
	{"01110", "10001", "10001", "01111", "00001", "00010", "01100"},
}

func (e ErrorState) Render(w io.Writer) error {
	if e.Code < 100 || e.Code > 599 {
		return fmt.Errorf("error state: %d is not an HTTP status code", e.Code)
	}
	if e.Ref == "" {
		return fmt.Errorf("error state %d: needs a reference (id with the time) for the user to quote", e.Code)
	}
	digits := strconv.Itoa(e.Code)
	var dots strings.Builder
	for i, d := range digits {
		for y, row := range dotFont[d-'0'] {
			for x, c := range row {
				cls := "off"
				if c == '1' {
					cls = "on"
				}
				fmt.Fprintf(&dots, `<circle class="%s" cx="%.1f" cy="%.1f" r=".4"/>`, cls, float64(i*6+x)+.5, float64(y)+.5)
			}
		}
	}
	var act strings.Builder
	if err := e.Action.Render(&act); err != nil {
		return err
	}
	return Exec(w, "blocks/error-state", struct {
		Code, Text string
		Width      int
		Ref        string
		Dots       template.HTML
		Action     template.HTML
	}{digits, e.Text, len(digits)*6 - 1, e.Ref, template.HTML(dots.String()), template.HTML(act.String())})
}

type Facets struct {
	Plain                bool // only labels and choices: no frame, title or counts
	Title, Summary       string
	ClearLabel, ClearAll string
	ClearAllHref         string
	Total                int
	Rows                 []Facet
}

type Facet struct {
	Label     string
	ClearHref string
	Values    []FacetValue
}

type FacetValue struct {
	Label, Href string
	Count       int
	On, Add     bool
	Default     bool // picked while nothing else is, so it has no x
}

func (f Facets) Render(w io.Writer) error {
	if f.Plain {
		for _, r := range f.Rows {
			for _, c := range r.Values {
				if r.Label == "" || c.Label == "" || c.Href == "" {
					return fmt.Errorf("facets %q: a row needs a label, its values a label and a link", r.Label)
				}
			}
		}
		if f.ClearAllHref != "" && f.ClearAll == "" {
			return fmt.Errorf("facets: need the Clear all text")
		}
		return Exec(w, "blocks/filters", f)
	}
	if f.Title == "" || f.ClearLabel == "" || f.ClearAll == "" {
		return fmt.Errorf("facets: need a title and the Clear and Clear all texts")
	}
	type chip struct {
		Href, Label, Count string
		On, Add            bool
	}
	type row struct {
		Label, ClearHref string
		Chips            []chip
	}
	var rows []row
	for _, r := range f.Rows {
		if r.Label == "" || len(r.Values) == 0 {
			return fmt.Errorf("facets: a row needs a label and values")
		}
		v, picked, choice := row{Label: r.Label, ClearHref: r.ClearHref}, false, false
		for _, c := range r.Values {
			if c.Label == "" || c.Href == "" {
				return fmt.Errorf("facets %q: a value needs a label and a link", r.Label)
			}
			picked = picked || c.On
			choice = choice || c.Count != f.Total
			n := "(" + strconv.Itoa(c.Count) + ")"
			if c.Add {
				n = "(+" + strconv.Itoa(c.Count) + ")"
			}
			v.Chips = append(v.Chips, chip{c.Href, c.Label, n, c.On, c.Add})
		}
		if picked != (r.ClearHref != "") {
			return fmt.Errorf("facets %q: a row has a clear link exactly when a value is picked", r.Label)
		}
		if picked || choice {
			rows = append(rows, v)
		}
	}
	if len(rows) == 0 {
		return fmt.Errorf("facets: no row left to show")
	}
	return Exec(w, "blocks/facets", struct {
		Facets
		Rows []row
	}{f, rows})
}

type Header struct {
	Brand     Brand
	Home      string
	Commands  bool
	Theme     bool // a button for the theme, also beside the user menu
	User      *User
	Nav       []NavItem
	Sync      Node
	ID        string
	Version   string
	Changelog string
}

func (h Header) Render(w io.Writer) error {
	v := struct {
		ID, App, Char, Logo, LogoDark, Home, Terminal, Initial, Name, Email, Settings, SignOut, Cog, LogOut string
		Drawn                                                                                               template.HTML
		Commands                                                                                            bool
		User                                                                                                bool
		Theme, Next, Langs                                                                                  template.HTML
		Sync                                                                                                template.HTML
		Version, Changelog                                                                                  string
		Nav                                                                                                 []template.HTML
		Places                                                                                              template.HTML
		MenuOn                                                                                              bool
	}{App: h.Brand.Name, Char: cmp.Or(h.Brand.Char, "◆"), Logo: h.Brand.Logo, LogoDark: h.Brand.LogoDark, Home: cmp.Or(h.Home, "/"), ID: cmp.Or(h.ID, "nb"), Commands: h.Commands, Drawn: MarkChar(h.Brand.Name)}
	if h.Sync != nil {
		var err error
		if v.Sync, err = Slot(h.Sync); err != nil {
			return err
		}
	}
	if h.Version != "" {
		v.Version, v.Changelog = h.Version, cmp.Or(h.Changelog, "/changelog")
	}
	if h.Commands {
		v.Terminal = string(IconCommands)
	}
	if u := h.User; u != nil {
		if u.Login == "" {
			return fmt.Errorf("header: the user needs a login")
		}
		v.User, v.Initial, v.Name, v.Email, v.Settings, v.SignOut = true, initials(cmp.Or(u.Name, u.Login)), cmp.Or(u.Name, u.Login), u.Email, cmp.Or(u.Settings, "/settings"), u.SignOut
		v.Cog = string(IconCog)
		if u.SignOut != "" {
			v.LogOut = string(IconLogOut)
		}
		var err error
		if v.Theme, err = Slot(themeSwitch(u.Theme)); err != nil {
			return err
		}
		if len(u.Langs) > 1 {
			if v.Langs, err = Slot(Segmented{Name: "lang", Label: "Language", Options: u.langs()}); err != nil {
				return err
			}
		}
	}
	if h.Theme && h.User == nil {
		var err error
		if v.Theme, err = Slot(ThemeSwitch{Cycle: true}); err != nil {
			return err
		}
	}
	if h.Theme && h.User != nil {
		var err error
		if v.Next, err = Slot(Button{Label: "Theme", Icon: IconContrast, Look: LookIconOnly, Key: "T"}.With("data-theme-next", "")); err != nil {
			return err
		}
	}
	gs := map[string]bool{}
	for _, n := range h.Nav {
		if n.Key != "" {
			if len(n.Key) != 1 || n.Key[0] < 'a' || n.Key[0] > 'z' || gs[n.Key] {
				return fmt.Errorf("nav %q: key %q is not one letter a–z of its own", n.Label, n.Key)
			}
			gs[n.Key] = true
		}
		item, err := Slot(n)
		if err != nil {
			return err
		}
		v.Nav = append(v.Nav, item)
	}
	if len(h.Nav) > 4 {
		m := Menu{ID: v.ID + "-places"}
		for i, n := range h.Nav {
			m.Items = append(m.Items, MenuItem{Href: n.Href, Icon: n.Icon, Label: n.Label})
			v.MenuOn = v.MenuOn || i >= 4 && n.On
		}
		var err error
		if v.Places, err = Slot(m); err != nil {
			return err
		}
		for _, n := range h.Nav {
			if n.On {
				v.Places = template.HTML(strings.Replace(string(v.Places), `<a href="`+template.HTMLEscapeString(n.Href)+`">`, `<a href="`+template.HTMLEscapeString(n.Href)+`" aria-current="page">`, 1))
			}
		}
	}
	return Exec(w, "blocks/header", v)
}

func initials(name string) string {
	w := strings.Fields(name)
	s := string([]rune(w[0])[:1])
	if len(w) > 1 {
		s += string([]rune(w[len(w)-1])[:1])
	}
	return strings.ToUpper(s)
}

type MenuItem struct {
	Href   string
	Icon   Icon
	Label  string
	Key    string
	Danger bool
	Line   bool
	Attr   map[string]string
}

type menuItem struct {
	Href, Icon, Label, Key, Type string
	Danger, Line, Press          bool
	Attrs                        template.HTMLAttr
}

func menuItems(items []MenuItem) ([]menuItem, error) {
	v := make([]menuItem, len(items))
	for i, x := range items {
		if x.Icon == "" || x.Label == "" {
			return nil, fmt.Errorf("menu row %q: needs an icon and a label", x.Label)
		}
		if x.Key != "" {
			if err := CheckKey(x.Key); err != nil {
				return nil, fmt.Errorf("menu row %q: %w", x.Label, err)
			}
		}
		a, err := Attrs(fmt.Sprintf("menu row %q", x.Label), x.Attr, "type")
		if err != nil {
			return nil, err
		}
		_, form := x.Attr["form"]
		_, dialog := x.Attr["commandfor"]
		if _, cmd := x.Attr["data-command"]; cmd && (x.Href != "" || form || dialog) {
			return nil, fmt.Errorf("menu row %q: a command is a button of its own, not a link, form or dialog", x.Label)
		}
		v[i] = menuItem{Href: x.Href, Icon: string(x.Icon), Label: x.Label, Key: x.Key, Type: "button", Danger: x.Danger, Line: x.Line, Press: x.Key != "" && !form && !dialog, Attrs: a}
		if form {
			v[i].Type = "submit"
		}
	}
	return v, nil
}

type Menu struct {
	ID    string
	Items []MenuItem
}

func (m Menu) Render(w io.Writer) error {
	id := m.ID
	items, err := menuItems(m.Items)
	if err != nil {
		return err
	}
	return Exec(w, "blocks/menu", struct {
		ID    string
		Items []menuItem
	}{id, items})
}

type Month struct {
	Title    string
	Weekdays []string
	Days     []MonthDay
}

type MonthDay struct {
	Date   string
	Href   string
	Label  string
	Sub    string
	Out    bool
	Closed bool
	Today  bool
	Bars   []MonthBar
}

type MonthBar struct {
	Color string
	Share int
}

var weekdays = []string{"Mon", "Tue", "Wed", "Thu", "Fri", "Sat", "Sun"}

func (m Month) Render(w io.Writer) error {
	if len(m.Days) == 0 || len(m.Days)%7 != 0 {
		return fmt.Errorf("month %q: needs whole weeks of days", m.Title)
	}
	if m.Weekdays != nil && len(m.Weekdays) != 7 {
		return fmt.Errorf("month %q: needs seven weekday names", m.Title)
	}
	type day struct {
		MonthDay
		Number int
		Class  string
		Bars   []template.CSS
	}
	days := make([]day, len(m.Days))
	for i, d := range m.Days {
		t, err := time.Parse(time.DateOnly, d.Date)
		if err != nil || d.Href == "" || d.Label == "" {
			return fmt.Errorf("month %q: day %q needs a yyyy-mm-dd date, a link and a label", m.Title, d.Date)
		}
		if i == 0 && t.Weekday() != time.Monday {
			return fmt.Errorf("month %q: the first day %s is not a Monday", m.Title, d.Date)
		}
		var cls []string
		for c, on := range map[string]bool{"out": d.Out, "closed": d.Closed, "today": d.Today} {
			if on {
				cls = append(cls, c)
			}
		}
		slices.Sort(cls)
		days[i] = day{MonthDay: d, Number: t.Day(), Class: strings.Join(cls, " ")}
		for _, b := range d.Bars {
			if !HexColor(b.Color) || b.Share <= 0 {
				return fmt.Errorf("month day %s: a bar needs a #rrggbb colour and a share above 0", d.Date)
			}
			days[i].Bars = append(days[i].Bars, template.CSS(fmt.Sprintf("--c:%s;--n:%d", b.Color, b.Share)))
		}
	}
	wd := m.Weekdays
	if wd == nil {
		wd = weekdays
	}
	return Exec(w, "blocks/month", struct {
		Title    string
		Weekdays []string
		Days     []day
	}{m.Title, wd, days})
}

type PageHead struct {
	Crumbs  Breadcrumbs
	Title   string
	State   *Status
	Actions []Button
	More    []MenuItem
}

func (p PageHead) Render(w io.Writer) error {
	v := struct {
		Title                  string
		Crumbs, State, Actions template.HTML
	}{Title: p.Title}
	var err error
	if len(p.Crumbs) > 0 {
		if v.Crumbs, err = Slot(p.Crumbs); err != nil {
			return err
		}
	}
	if p.State != nil {
		if v.State, err = Slot(*p.State); err != nil {
			return err
		}
	}
	var acts strings.Builder
	for _, b := range p.Actions {
		if b.Kind != KindPrimary {
			if err := b.Render(&acts); err != nil {
				return err
			}
		}
	}
	if len(p.More) > 0 {
		if err := (Button{Label: "More", Icon: IconMore, Look: LookIconOnly, Attr: map[string]string{"popovertarget": "nb-more"}}).Render(&acts); err != nil {
			return err
		}
		if err := (Menu{ID: "nb-more", Items: p.More}).Render(&acts); err != nil {
			return err
		}
	}
	for _, b := range p.Actions {
		if b.Kind == KindPrimary {
			if err := b.Render(&acts); err != nil {
				return err
			}
		}
	}
	v.Actions = template.HTML(acts.String())
	return Exec(w, "blocks/page-head", v)
}

type Palette struct {
	Groups []PaletteGroup
	Search string // answers ?q= with PaletteHits
	Page   string // shows every result for ?q=
}

type PaletteHits []PaletteHit

type PaletteHit struct {
	Href  string `json:"href"`
	Label string `json:"label"`
	Icon  Icon   `json:"icon"`
}

type PaletteGroup struct {
	Label string
	Items []MenuItem
}

func (p Palette) Render(w io.Writer) error {
	type group struct {
		Label string
		Items []menuItem
	}
	gs := make([]group, len(p.Groups))
	for i, g := range p.Groups {
		items, err := menuItems(g.Items)
		if err != nil {
			return err
		}
		gs[i] = group{g.Label, items}
	}
	return Exec(w, "blocks/palette", struct {
		Palette
		Groups []group
	}{p, gs})
}

type Settings struct {
	Action   string
	Sections []SettingsSection
}

type SettingsSection struct {
	Title   string
	Text    string
	Danger  bool
	Rows    []Setting
	Actions []Button
}

type Setting struct {
	Label string
	Value Node
}

func (s Settings) Render(w io.Writer) error {
	type row struct {
		Label string
		Value template.HTML
	}
	type section struct {
		Title, Text string
		Danger      bool
		Rows        []row
		Actions     template.HTML
	}
	ss := make([]section, len(s.Sections))
	for i, x := range s.Sections {
		ss[i] = section{Title: x.Title, Text: x.Text, Danger: x.Danger}
		for _, r := range x.Rows {
			h, err := Slot(r.Value)
			if err != nil {
				return err
			}
			ss[i].Rows = append(ss[i].Rows, row{r.Label, h})
		}
		for _, b := range x.Actions {
			h, err := Slot(b)
			if err != nil {
				return err
			}
			ss[i].Actions += h
		}
	}
	return Exec(w, "blocks/settings", struct {
		Action   string
		Sections []section
	}{s.Action, ss})
}

func Account(u User, authURL string) SettingsSection {
	groups := make(Nodes, len(u.Groups))
	for i, g := range u.Groups {
		groups[i] = Tag{Label: g, Icon: IconUsers}
	}
	return SettingsSection{Title: "Account", Rows: []Setting{
		{Label: "User", Value: Code(u.Login)},
		{Label: "E-mail", Value: Plain(u.Email)},
		{Label: "Name", Value: Plain(u.Name)},
		{Label: "Groups", Value: groups},
		{Label: "Via", Value: Link{Href: authURL, Label: string(strings.TrimPrefix(strings.TrimPrefix(authURL, "https://"), "http://")), External: true}},
		{Label: "Language", Value: Segmented{Name: "lang", Label: "Language", Options: u.langs()}},
		{Label: "Theme", Value: themeSwitch(u.Theme)},
	}}
}

type Split struct{ Main, Side []Node }

func (s Split) Render(w io.Writer) error {
	if len(s.Main) == 0 || len(s.Side) == 0 {
		return fmt.Errorf("split: needs a main and a side")
	}
	m, err := Slots(s.Main)
	if err != nil {
		return err
	}
	side, err := Slots(s.Side)
	if err != nil {
		return err
	}
	return Exec(w, "blocks/split", struct{ Main, Side template.HTML }{m, side})
}

type StatTile struct {
	Href   string
	Label  string
	Value  string
	Delta  string
	State  State
	Spark  []float64
	Period string
	Meter  *Meter
}

func (s StatTile) Render(w io.Writer) error {
	if len(s.Spark) > 0 && s.Period == "" {
		return fmt.Errorf("stat tile %q: a sparkline needs its period", s.Label)
	}
	var meter template.HTML
	if s.Meter != nil {
		var err error
		if meter, err = Slot(*s.Meter); err != nil {
			return err
		}
	}
	arrow := IconArrowUp
	if strings.HasPrefix(s.Delta, "-") || strings.HasPrefix(s.Delta, "−") {
		arrow = IconArrowDown
	}
	v := struct {
		Href, Label, Value, Delta, State, Icon, Points, Period string
		Meter                                                  template.HTML
	}{Href: s.Href, Label: s.Label, Value: s.Value, Delta: s.Delta, State: string(s.State), Period: s.Period, Meter: meter}
	if s.Delta != "" {
		v.Icon = string(arrow)
	}
	if len(s.Spark) > 1 {
		lo, hi := s.Spark[0], s.Spark[0]
		for _, x := range s.Spark {
			lo, hi = min(lo, x), max(hi, x)
		}
		var p []string
		for i, x := range s.Spark {
			y := 20.0
			if hi > lo {
				y = 36 - (x-lo)/(hi-lo)*32
			}
			p = append(p, fmt.Sprintf("%g,%g", float64(i*100/(len(s.Spark)-1)), float64(int(y*10))/10))
		}
		v.Points = strings.Join(p, " ")
	}
	return Exec(w, "blocks/stat-tile", v)
}

type Sync struct {
	State   State
	Text    string
	Title   string
	Percent int
}

func (s Sync) Render(w io.Writer) error {
	if s.Text == "" {
		return fmt.Errorf("sync: needs its text")
	}
	if s.Percent > 0 && s.Title == "" {
		return fmt.Errorf("sync %q: a progress needs a title naming it", s.Text)
	}
	p := max(0, min(100, s.Percent))
	return Exec(w, "blocks/sync", struct {
		State, Text, Title string
		Percent            int
		Style              template.CSS
	}{string(s.State), s.Text, s.Title, p, template.CSS(fmt.Sprintf("--value:%d%%", p))})
}

type User struct {
	Login, Name, Email string
	Groups             []string
	Lang               string
	Langs              []string
	Theme              string
	Settings           string
	SignOut            string
}

func (u User) langs() []Option { return LangOptions(u.Lang, u.Langs) }

func themeSwitch(theme string) Segmented {
	return Segmented{Name: "theme", Label: "Theme", Options: []Option{
		{Value: "auto", Icon: IconContrast, Label: "auto", Checked: theme == ""}, {Value: "light", Icon: IconSun, Label: "light", Checked: theme == "light"},
		{Value: "dark", Icon: IconMoon, Label: "dark", Checked: theme == "dark"}}}
}

func LangOptions(lang string, langs []string) []Option {
	var os []Option
	for _, l := range langs {
		os = append(os, Option{Value: l, Label: string(strings.ToUpper(l)), Checked: l == lang})
	}
	return os
}

type Week struct {
	Start int
	Now   int
	Edit  bool
	Days  []WeekDay
	None  string
}

type WeekDay struct {
	Date    string
	Label   string
	Sub     string
	Today   bool
	Closed  bool
	Entries []WeekEntry
}

type WeekEntry struct {
	ID, Href   string
	Start, End int
	Title      string
	Sub        string
	Color      string
	ReadOnly   bool
	Selected   bool
	Data       map[string]string
}

var dataName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func hm(m int) string { return fmt.Sprintf("%d:%02d", m/60, m%60) }

func (wk Week) Render(w io.Writer) error {
	if len(wk.Days) != 7 || wk.Start < 0 || wk.Start > 23 || wk.Now < 0 || wk.Now >= 1440 {
		return fmt.Errorf("week: needs seven days, a start hour 0–23 and now within the day")
	}
	first, err := time.Parse(time.DateOnly, wk.Days[0].Date)
	if err != nil {
		return fmt.Errorf("week: the days are yyyy-mm-dd: %w", err)
	}
	_, number := first.ISOWeek()
	last := first.AddDate(0, 0, 6)
	rng := first.Format("02.") + "–" + last.Format("02.01.2006")
	if first.Month() != last.Month() {
		rng = first.Format("02.01.") + "–" + last.Format("02.01.2006")
	}
	if first.Year() != last.Year() {
		rng = first.Format("02.01.2006") + "–" + last.Format("02.01.2006")
	}
	type entry struct {
		WeekEntry
		Time       string
		Style, Dot template.CSS
		Cont, Grip bool
	}
	type day struct {
		WeekDay
		Entries []entry
		Now     template.CSS
	}
	days := make([]day, 7)
	firstDay, lastDay := map[string]int{}, map[string]int{}
	for i, d := range wk.Days {
		for _, e := range d.Entries {
			if _, ok := firstDay[e.ID]; !ok {
				firstDay[e.ID] = i
			}
			lastDay[e.ID] = i
		}
	}
	for i, d := range wk.Days {
		days[i].WeekDay = d
		es := slices.Clone(d.Entries)
		slices.SortStableFunc(es, func(a, b WeekEntry) int { return a.Start - b.Start })
		lane, lanes := lanes(es)
		for j, e := range es {
			if e.Start < 0 || e.End <= e.Start || e.End > 1440 || e.Href == "" || e.Title == "" {
				return fmt.Errorf("week day %s: entry %q needs a link, a title and a time within the day", d.Date, e.ID)
			}
			if e.Color != "" && !HexColor(e.Color) {
				return fmt.Errorf("week entry %q: colour %q is not #rrggbb", e.ID, e.Color)
			}
			for k := range e.Data {
				if !dataName.MatchString(k) || k == "id" {
					return fmt.Errorf("week entry %q: %q is not a data attribute of its own", e.ID, k)
				}
			}
			style := fmt.Sprintf("top:%.3f%%;height:%.3f%%", float64(e.Start)/14.4, float64(e.End-e.Start)/14.4)
			if lanes[j] > 1 {
				style += fmt.Sprintf(";left:%.3f%%;width:%.3f%%", float64(lane[j])*100/float64(lanes[j]), 100/float64(lanes[j]))
			}
			dot := ""
			if e.Color != "" {
				dot = "--c:" + e.Color
				style += ";" + dot
			}
			days[i].Entries = append(days[i].Entries, entry{e, hm(e.Start) + "–" + hm(e.End), template.CSS(style), template.CSS(dot), e.ID != "" && firstDay[e.ID] < i, wk.Edit && !e.ReadOnly && (e.ID == "" || lastDay[e.ID] == i)})
		}
		if d.Today {
			days[i].Now = template.CSS(fmt.Sprintf("top:%.3f%%", float64(wk.Now)/14.4))
		}
	}
	return Exec(w, "blocks/week", struct {
		Number, Start, Now int
		Range, None        string
		Edit               bool
		Hours              []string
		Days               []day
	}{number, wk.Start, wk.Now, rng, cmp.Or(wk.None, "nothing"), wk.Edit, hours, days})
}

var hours = func() []string {
	h := make([]string, 24)
	for i := range h {
		h[i] = fmt.Sprintf("%02d", i)
	}
	return h
}()

func lanes(es []WeekEntry) (lane, n []int) {
	lane, n = make([]int, len(es)), make([]int, len(es))
	var ends []int
	from, end := 0, 0
	group := func(to int) {
		for k := from; k < to; k++ {
			n[k] = len(ends)
		}
	}
	for i, e := range es {
		if e.Start >= end {
			group(i)
			from, ends = i, nil
		}
		l := slices.IndexFunc(ends, func(x int) bool { return x <= e.Start })
		if l < 0 {
			l, ends = len(ends), append(ends, 0)
		}
		lane[i], ends[l], end = l, e.End, max(end, e.End)
	}
	group(len(es))
	return lane, n
}

type ArrowDir string

const (
	Right     ArrowDir = "right"
	Left      ArrowDir = "left"
	Down      ArrowDir = "down"
	Up        ArrowDir = "up"
	LeftRight ArrowDir = "left-right"
	UpDown    ArrowDir = "up-down"
)

type Arrow struct {
	Dir          ArrowDir
	Dashed       bool
	Above, Below string
}

func (a Arrow) Render(w io.Writer) error {
	if !slices.Contains([]ArrowDir{Right, Left, Down, Up, LeftRight, UpDown}, a.Dir) {
		return fmt.Errorf("arrow: direction %q is none of right, left, down, up, left-right, up-down", a.Dir)
	}
	return Exec(w, "components/arrow", a)
}

var attrName = regexp.MustCompile(`^[a-z][a-z0-9-]*$`)

func Attrs(part string, m map[string]string, own ...string) (template.HTMLAttr, error) {
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(m)) {
		if !attrName.MatchString(k) || strings.HasPrefix(k, "on") || k == "class" || k == "style" || k == "href" || slices.Contains(own, k) {
			return "", fmt.Errorf("%s: %q is not an attribute of its own", part, k)
		}
		fmt.Fprintf(&b, ` %s="%s"`, k, html.EscapeString(m[k]))
	}
	return template.HTMLAttr(b.String()), nil
}

type Avatar struct {
	Initial, Img, Label string
	Small               bool
}

func (a Avatar) Render(w io.Writer) error {
	if a.Initial == "" && a.Img == "" {
		return fmt.Errorf("avatar %q: needs initials or a picture", a.Label)
	}
	return Exec(w, "components/avatar", a)
}

type Breadcrumbs []Crumb

type Crumb struct {
	Href  string
	Icon  Icon
	Label string
}

func (b Breadcrumbs) Render(w io.Writer) error {
	type item struct{ Href, Icon, Label string }
	items := make([]item, len(b))
	for i, x := range b {
		items[i] = item{x.Href, "", x.Label}
		if x.Icon != "" && i < len(b)-1 {
			items[i].Icon = string(x.Icon)
		}
	}
	return Exec(w, "components/breadcrumbs", items)
}

type Busy string

func (b Busy) Render(w io.Writer) error {
	if b == "" {
		return fmt.Errorf("busy: needs a word, e.g. Saving…")
	}
	return Exec(w, "components/busy", string(b))
}

type Kind string

type Look string

const (
	KindPrimary   Kind = "primary"
	KindDanger    Kind = "danger"
	LookIconOnly  Look = "icon-only"
	LookPhoneIcon Look = "phone-icon"
)

type Button struct {
	Label string
	Icon  Icon
	Off   bool
	Kind  Kind
	Look  Look
	Key   string
	Href  string
	Badge string
	Attr  map[string]string
}

func (b Button) With(k, v string) Button {
	m := maps.Clone(b.Attr)
	if m == nil {
		m = map[string]string{}
	}
	m[k] = v
	b.Attr = m
	return b
}

func (b Button) Render(w io.Writer) error {
	if b.Icon == "" || b.Label == "" {
		return fmt.Errorf("button %q: needs an icon and a label", b.Label)
	}
	if err := CheckKey(b.Key); err != nil {
		return fmt.Errorf("button %q: %w", b.Label, err)
	}
	v := struct {
		Button
		Class, Type, Title, Chord string
		Attrs                     template.HTMLAttr
		IconOnly                  bool
	}{Button: b, Chord: chord(b.Key), Class: "button", Type: "button", IconOnly: b.Look == LookIconOnly}
	for _, x := range []string{string(b.Kind), string(b.Look)} {
		if x != "" {
			v.Class += " " + x
		}
	}
	rest := maps.Clone(b.Attr)
	if t, ok := rest["type"]; ok {
		v.Type = t
		delete(rest, "type")
	}
	var err error
	if v.Attrs, err = Attrs(fmt.Sprintf("button %q", b.Label), rest); err != nil {
		return err
	}
	if v.IconOnly {
		v.Title = string(v.Label)
		if b.Key != "" {
			v.Title += " (" + chord(b.Key) + ")"
		}
	}
	if b.Off {
		v.Icon += " off"
	}
	return Exec(w, "components/button", v)
}

func columns(title string, labels []string, vals []float64, format func(float64) string) template.HTML {
	if len(vals) == 0 || len(labels) != len(vals) {
		return ""
	}
	lo, hi := minmax(append([]float64{0}, vals...))
	const step, bw, top, plot = 56.0, 36.0, 24.0, 120.0
	w, zero := step*float64(len(vals)), top+hi/span(lo, hi)*plot
	var b strings.Builder
	fmt.Fprintf(&b, `<figure class="chart"><svg viewBox="0 0 %g %g" width="%g" height="%g" role="img" aria-label="%s">`, w, top+plot+18, w, top+plot+18, html.EscapeString(title))
	fmt.Fprintf(&b, `<line class="base" x1="0" x2="%g" y1="%g" y2="%g"/>`, w, zero, zero)
	for i, v := range vals {
		x, hgt := float64(i)*step+(step-bw)/2, math.Abs(v)/span(lo, hi)*plot
		r := math.Min(4, hgt/2)
		cur := ""
		if i == len(vals)-1 {
			cur = " cur"
		}
		tip := html.EscapeString(labels[i] + " · " + format(v))
		fmt.Fprintf(&b, `<g class="col%s" tabindex="0" data-tip="%s"><title>%s</title>`, cur, tip, tip)
		switch {
		case v > 0:
			fmt.Fprintf(&b, `<path d="M%.1f %.1fv%.1fq0 -%.1f %.1f -%.1fh%.1fq%.1f 0 %.1f %.1fv%.1fz"/>`, x, zero, -(hgt - r), r, r, r, bw-2*r, r, r, r, hgt-r)
		case v < 0:
			fmt.Fprintf(&b, `<path d="M%.1f %.1fv%.1fq0 %.1f %.1f %.1fh%.1fq%.1f 0 %.1f -%.1fv-%.1fz"/>`, x, zero, hgt-r, r, r, r, bw-2*r, r, r, r, hgt-r)
		}
		fmt.Fprintf(&b, `<rect class="hit" x="%.1f" y="0" width="%g" height="%g"/>`, float64(i)*step, step, top+plot)
		fmt.Fprintf(&b, `<text x="%.1f" y="%g" text-anchor="middle">%s</text>`, x+bw/2, top+plot+14, html.EscapeString(labels[i]))
		if cur != "" {
			fmt.Fprintf(&b, `<text class="val" x="%.1f" y="%g" text-anchor="end">%s</text>`, x+bw, top-10, html.EscapeString(format(v)))
		}
		b.WriteString(`</g>`)
	}
	fmt.Fprintf(&b, `</svg><details><summary>%s</summary><table class="keep"><tbody>`, html.EscapeString(title))
	for i, v := range vals {
		fmt.Fprintf(&b, `<tr><td>%s</td><td class="num">%s</td></tr>`, html.EscapeString(labels[i]), html.EscapeString(format(v)))
	}
	b.WriteString(`</tbody></table></details></figure>`)
	return template.HTML(b.String())
}

func minmax(v []float64) (lo, hi float64) {
	lo, hi = v[0], v[0]
	for _, x := range v {
		lo, hi = math.Min(lo, x), math.Max(hi, x)
	}
	return
}

func span(lo, hi float64) float64 {
	if hi == lo {
		return 1
	}
	return hi - lo
}

type Chart struct {
	Title  string
	Labels []string
	Values []float64
	Format func(float64) string
}

func (ch Chart) Render(w io.Writer) error {
	if ch.Title == "" || len(ch.Values) == 0 || len(ch.Labels) != len(ch.Values) {
		return fmt.Errorf("chart %q: needs a title and one label per value", ch.Title)
	}
	f := ch.Format
	if f == nil {
		f = func(v float64) string { return strconv.FormatFloat(v, 'f', -1, 64) }
	}
	return Exec(w, "components/chart", columns(ch.Title, ch.Labels, ch.Values, f))
}

type Chips struct {
	Label string
	Items []Chip
}

type Chip struct {
	Href  string
	Icon  Icon
	Label string
	Count string
	On    bool
}

func (c Chips) Render(w io.Writer) error {
	if c.Label == "" || len(c.Items) == 0 {
		return fmt.Errorf("chips: need a label and at least one chip")
	}
	for _, i := range c.Items {
		if i.Icon == "" || i.Label == "" || i.Href == "" {
			return fmt.Errorf("chip %q: needs a link, an icon and a label", i.Label)
		}
	}
	return Exec(w, "components/chips", c)
}

type Option struct {
	Value   string
	Label   string
	Icon    Icon
	Checked bool
}

type optionView struct {
	Value, Label, Icon string
	Checked            bool
}

func options(os []Option) []optionView {
	v := make([]optionView, len(os))
	for i, o := range os {
		v[i] = optionView{Value: o.Value, Label: o.Label, Checked: o.Checked}
		if o.Icon != "" {
			v[i].Icon = string(o.Icon)
		}
	}
	return v
}

type Checkbox struct {
	Name     string
	Value    string
	Label    string
	Checked  bool
	Disabled bool
	Required bool
}

func (b Checkbox) Render(w io.Writer) error {
	if b.Name == "" || b.Label == "" {
		return fmt.Errorf("checkbox %q: needs a name and a label", b.Name)
	}
	return Exec(w, "components/choice", struct {
		Type, Name, Value, Label string
		Checked, Disabled        bool
		Required                 bool
	}{"checkbox", b.Name, b.Value, b.Label, b.Checked, b.Disabled, b.Required})
}

type Choices []Checkbox

func (cs Choices) Render(w io.Writer) error {
	var b strings.Builder
	for _, x := range cs {
		if err := x.Render(&b); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, `<div class="choices">`+b.String()+`</div>`)
	return err
}

type Drop struct {
	Label    string // with a label the drop area lists the chosen files
	Key      string
	Name     string
	Accept   string
	Multiple bool
	What     string
	Allowed  string
}

func (d Drop) Render(w io.Writer) error {
	if d.Name == "" || d.What == "" || d.Allowed == "" {
		return fmt.Errorf("drop %q: needs a name, what to drop and what is allowed", d.Name)
	}
	if err := CheckKey(d.Key); err != nil || d.Key != "" && d.Label == "" {
		return fmt.Errorf("drop %q: a key needs a label and must not need AltGr", d.Name)
	}
	return Exec(w, "components/drop", d)
}

var nonID = regexp.MustCompile(`[^A-Za-z0-9_.-]+`)

var Elements = map[string]any{"nb-editable": Editable{}}

type Editable struct {
	Label   string `attr:"label"`
	Value   string `attr:"value"`
	Type    string `attr:"type"`
	Unit    string `attr:"unit"`
	Min     string `attr:"min"`
	Pattern string `attr:"pattern"`
	Error   string `attr:"error"`
	Name    string `attr:"name"`
	Action  string `attr:"action"`
	Hint    string
}

func (e Editable) Render(w io.Writer) error {
	if e.Label == "" || e.Name == "" {
		return fmt.Errorf("editable %q: needs a label and a name", e.Label)
	}
	if e.Pattern != "" && e.Error == "" {
		return fmt.Errorf("editable %q: a pattern needs an error naming a valid example", e.Label)
	}
	id := strings.Trim(nonID.ReplaceAllString(e.Action+"-"+e.Name, "-"), "-") + "-hint"
	shown := e.Value
	if e.Unit != "" {
		shown += " " + e.Unit
	}
	return Exec(w, "components/editable", struct {
		Label, Value, Shown, Type, Unit, Min, Pattern, Error, Name, Action, Hint, ID, Icon, Edit string
	}{e.Label, e.Value, shown, e.Type, e.Unit, e.Min, e.Pattern, e.Error, e.Name, e.Action, e.Hint, id,
		string(IconEdit), "Edit " + e.Label})
}

type Empty struct {
	Icon   Icon
	Title  string
	Text   string
	Action *Button
}

func (e Empty) Render(w io.Writer) error {
	if e.Icon == "" || e.Title == "" {
		return fmt.Errorf("empty state %q: needs an icon and a title", e.Title)
	}
	v := struct {
		Icon, Title, Text string
		Action            template.HTML
	}{string(e.Icon), e.Title, e.Text, ""}
	if e.Action != nil {
		if e.Action.Href == "" {
			return fmt.Errorf("empty state %q: the action is a link", e.Title)
		}
		h, err := Slot(*e.Action)
		if err != nil {
			return err
		}
		v.Action = h
	}
	return Exec(w, "components/empty", v)
}

type FieldType string

const (
	TextInput   FieldType = "text"
	Password    FieldType = "password"
	Email       FieldType = "email"
	Number      FieldType = "number"
	Tel         FieldType = "tel"
	URL         FieldType = "url"
	Search      FieldType = "search"
	Textarea    FieldType = "textarea"
	Date        FieldType = "date"
	Time        FieldType = "time"
	OneTimeCode FieldType = "code"
)

var typed = map[FieldType]struct {
	kind     string
	defaults map[string]string
}{
	Textarea:    {"textarea", nil},
	Date:        {"date field", map[string]string{"placeholder": "31.12.2026", "pattern": `\d{2}\.\d{2}\.\d{4}`, "title": "dd.mm.yyyy, e.g. 31.12.2026", "inputmode": "numeric"}},
	Time:        {"time field", map[string]string{"placeholder": "14:30", "pattern": `([01]\d|2[0-3]):[0-5]\d`, "title": "hh:mm, 24 hours, e.g. 14:30", "inputmode": "numeric"}},
	OneTimeCode: {"code field", map[string]string{"inputmode": "numeric", "autocomplete": "one-time-code", "maxlength": "6", "pattern": "[0-9]{6}", "title": "6 digits, e.g. 123456"}},
}

type Field struct {
	Name      string
	Label     string
	Value     string
	Type      FieldType
	Hint      string
	Err       string
	Required  bool
	Autofocus bool
	Disabled  bool
	Key       string
	ID        string
	Attr      map[string]string
	Suggest   []string
	Link      *Link
	Inline    bool
	Optional  bool
	Buttons   []Button
}

type fieldView struct {
	Name, Label, Value, Type, Hint, Err, Line, Icon, Class, Picker, PickIcon, PickLabel, Step, List, Key, ID string
	Required, Area, Autofocus, Disabled, Inline, Optional                                                    bool
	NButtons                                                                                                 int
	Buttons                                                                                                  template.HTML
	Suggest                                                                                                  []string
	Link                                                                                                     template.HTML
	Attrs                                                                                                    template.HTMLAttr
}

var own = []string{"name", "type", "value", "id", "list", "required", "autofocus", "disabled", "data-key"}

func (in Field) view(kind string, defaults map[string]string) (fieldView, error) {
	if in.Name == "" || in.Label == "" {
		return fieldView{}, fmt.Errorf("%s %q: needs a name and a label", kind, in.Name)
	}
	if in.Key != "" {
		if err := CheckKey(in.Key); err != nil {
			return fieldView{}, fmt.Errorf("%s %q: %w", kind, in.Name, err)
		}
	}
	m := in.Attr
	if defaults != nil {
		m = maps.Clone(defaults)
		maps.Copy(m, in.Attr)
	}
	a, err := Attrs(fmt.Sprintf("%s %q", kind, in.Name), m, own...)
	if err != nil {
		return fieldView{}, err
	}
	v := fieldView{Name: in.Name, Label: in.Label, Value: in.Value, Hint: in.Hint, Err: in.Err, Required: in.Required,
		Autofocus: in.Autofocus, Disabled: in.Disabled, Key: in.Key, ID: in.ID, Attrs: a}
	if in.Hint != "" || in.Err != "" {
		v.Line = cmp.Or(in.ID, in.Name) + "-line"
	}
	if in.Err != "" {
		v.Icon = string(IconError)
	}
	return v, nil
}

func (f Field) Render(w io.Writer) error {
	kind, defaults := "field", map[string]string(nil)
	if t, ok := typed[f.Type]; ok {
		kind, defaults = t.kind, t.defaults
	}
	v, err := f.view(kind, defaults)
	if err != nil {
		return err
	}
	if f.Inline {
		if f.Type != "" && f.Type != TextInput && f.Type != Number || f.Hint != "" || f.Err != "" || f.Link != nil {
			return fmt.Errorf("field %q: an inline field is a plain input without hint, error or link (its label is aria-label)", f.Name)
		}
		v.Inline = true
	}
	switch f.Type {
	case TextInput:
	case Textarea:
		v.Area = true
	case Date:
		v.Picker, v.PickIcon, v.PickLabel = "date", string(IconCalendar), "Pick a date"
	case Time:
		v.Picker, v.PickIcon, v.PickLabel, v.Step = "time", string(IconClock), "Pick a time", "900"
	case OneTimeCode:
		v.Class, v.Type = "otp-code", "text"
	default:
		v.Type = string(f.Type)
	}
	if f.Link != nil {
		if f.Link.External {
			return fmt.Errorf("field %q: the link beside a label stays on the site", f.Name)
		}
		if v.Link, err = Slot(*f.Link); err != nil {
			return err
		}
	}
	if f.Optional {
		if f.Required || f.Inline || f.Disabled {
			return fmt.Errorf("field %q: optional is for a field a person may leave empty, not a required, inline or disabled one", f.Name)
		}
		v.Optional = true
	}
	for _, b := range f.Buttons {
		if b.Look != LookIconOnly || b.Kind != "" {
			return fmt.Errorf("field %q: a field's buttons are plain icon-only buttons, %q is not", f.Name, b.Label)
		}
		if v.Area || v.Picker != "" {
			return fmt.Errorf("field %q: a textarea, date or time field has no buttons of its own", f.Name)
		}
		h, err := Slot(b)
		if err != nil {
			return err
		}
		v.Buttons += h
	}
	v.NButtons = len(f.Buttons)
	if len(f.Suggest) > 0 {
		if _, special := typed[f.Type]; special || f.Type == Password {
			return fmt.Errorf("field %q: suggestions are for a plain field, not a %s", f.Name, kind)
		}
		v.Suggest, v.List = f.Suggest, f.Name+"-suggest"
	}
	return Exec(w, "components/field", v)
}

const DateLayout = "02.01.2006"

// LocalTime shows a moment in the time zone of the browser, and in UTC without JavaScript.
type LocalTime struct {
	At       time.Time
	Relative bool // "5m ago" for a week, then the date
	Seconds  bool
	Empty    string
}

func (t LocalTime) Render(w io.Writer) error {
	at, layout := t.At.UTC(), DateLayout+" 15:04 UTC"
	if at.IsZero() || at.Year() < 1 || at.Year() > 9999 {
		return Plain(cmp.Or(t.Empty, "—")).Render(w)
	}
	if t.Seconds {
		layout = DateLayout + " 15:04:05 UTC"
	}
	return Exec(w, "components/local-time", struct {
		LocalTime
		Exact, Text string
	}{t, at.Format(time.RFC3339Nano), at.Format(layout)})
}

func ParseDate(s string) (time.Time, error) {
	return time.Parse(DateLayout, strings.TrimSpace(s))
}

type Mode string

const (
	ModeGet      Mode = "get"
	ModeUpload   Mode = "upload"
	ModeAutosave Mode = "autosave"
	ModeLive     Mode = "live"
	ModeReadOnly Mode = "read-only"
)

type Form struct {
	Action  string
	Mode    Mode
	Fields  []Node
	Actions []Button
	Rev     string
	ID      string
	Attr    map[string]string
	Row     bool
}

func (f Form) Render(w io.Writer) error {
	switch {
	case f.Mode == ModeReadOnly && len(f.Actions) > 0:
		return fmt.Errorf("form %q: a read-only form has no actions", f.Action)
	case f.Mode == ModeAutosave && f.Action == "":
		return fmt.Errorf("form: autosave needs a POST action")
	case f.Rev != "" && f.Mode != ModeAutosave:
		return fmt.Errorf("form %q: Rev is for ModeAutosave", f.Action)
	case f.Row && f.Mode != ModeGet:
		return fmt.Errorf("form %q: a row is a filter, ModeGet", f.Action)
	}
	attrs, err := Attrs(fmt.Sprintf("form %q", f.Action), f.Attr, "action", "method", "id", "enctype", "role", "data-autosave", "data-live")
	if err != nil {
		return err
	}
	fields, err := Slots(f.Fields)
	if err != nil {
		return err
	}
	var actions template.HTML
	for _, b := range f.Actions {
		if b.Href == "" {
			b = b.With("type", "submit")
		}
		h, err := Slot(b)
		if err != nil {
			return err
		}
		actions += h
	}
	method := "post"
	if f.Mode == ModeGet || f.Mode == ModeLive {
		method = "get"
	}
	return Exec(w, "components/form", struct {
		Action, Method, Rev, ID                  string
		Autosave, Live, Multipart, ReadOnly, Row bool
		Attrs                                    template.HTMLAttr
		Fields, Actions                          template.HTML
	}{f.Action, method, f.Rev, f.ID, f.Mode == ModeAutosave, f.Mode == ModeLive, f.Mode == ModeUpload, f.Mode == ModeReadOnly, f.Row, attrs, fields, actions})
}

type Hidden struct{ Name, Value string }

func (h Hidden) Render(w io.Writer) error {
	if h.Name == "" {
		return fmt.Errorf("hidden: needs a name")
	}
	if h.Value == "" {
		return nil
	}
	return Exec(w, "components/hidden", h)
}

type Image struct {
	Src, Alt      string
	Width, Height int
}

func (m Image) Render(w io.Writer) error {
	if m.Src == "" || m.Alt == "" || m.Width <= 0 || m.Height <= 0 {
		return fmt.Errorf("image %q: needs a source, an alt text and its width and height", m.Src)
	}
	return Exec(w, "components/image", m)
}

type InfoGrid []Fact

type Fact struct {
	Label string
	Value Node
	Wide  bool // Facts only: takes the whole row
}

func (g InfoGrid) Render(w io.Writer) error { return renderFacts(w, "info-grid", g) }

// Facts is an InfoGrid with the labels above the values, in as many columns as fit.
type Facts []Fact

func (g Facts) Render(w io.Writer) error { return renderFacts(w, "facts", g) }

func renderFacts(w io.Writer, name string, g []Fact) error {
	if len(g) == 0 {
		return fmt.Errorf("%s: no facts", name)
	}
	type fact struct {
		Label string
		Value template.HTML
		Wide  bool
	}
	fs := make([]fact, len(g))
	for i, f := range g {
		if f.Label == "" || f.Value == nil {
			return fmt.Errorf("%s: fact %d needs a label and a value", name, i+1)
		}
		h, err := Slot(f.Value)
		if err != nil {
			return err
		}
		fs[i] = fact{f.Label, h, f.Wide}
	}
	return Exec(w, "components/"+name, fs)
}

type Link struct {
	Href     string
	Label    string
	External bool
}

func (l Link) Render(w io.Writer) error {
	return Exec(w, "components/link", struct {
		Href, Label string
		External    bool
	}{l.Href, l.Label, l.External})
}

type Markdown string

func (m Markdown) Render(w io.Writer) error {
	return Exec(w, "components/markdown", markdown.Render(string(m), markdown.Options{}))
}

type Message struct {
	State    State
	Title    string
	Text     string
	Auto     bool
	Inline   bool
	Icon     Icon
	NoScript bool
}

func (m Message) Render(w io.Writer) error {
	if m.Auto && m.State == Danger {
		return fmt.Errorf("message %q: an error never closes by itself", m.Text)
	}
	if m.Auto && m.Inline {
		return fmt.Errorf("message %q: an inline message stays", m.Text)
	}
	icon := cmp.Or(m.Icon, map[State]Icon{OK: IconOk, Warn: IconWarning, Danger: IconError, Info: IconInfo, Disabled: IconInfo}[m.State])
	role := "status"
	if m.State == Danger {
		role = "alert"
	}
	if m.NoScript && m.Auto {
		return fmt.Errorf("message %q: a no-script message cannot close by itself", m.Text)
	}
	x := ""
	if !m.Inline && !m.NoScript {
		x = string(IconX)
	}
	return Exec(w, "components/message", struct {
		State, Role, Icon, X, Title, Text string
		Auto, Inline, NoScript            bool
	}{string(m.State), role, string(icon), x, m.Title, m.Text, m.Auto, m.Inline, m.NoScript})
}

func HexColor(s string) bool {
	if len(s) != 7 || s[0] != '#' {
		return false
	}
	for _, r := range s[1:] {
		if !strings.ContainsRune("0123456789abcdefABCDEF", r) {
			return false
		}
	}
	return true
}

func pct(n int) template.CSS { return template.CSS(fmt.Sprintf("--value:%d%%", max(0, min(100, n)))) }

type Meter struct {
	Label   string
	Value   string
	Percent int
	State   State
}

func (m Meter) Render(w io.Writer) error {
	return Exec(w, "components/meter", struct {
		Label, Value, State string
		Style               template.CSS
	}{m.Label, m.Value, string(m.State), pct(m.Percent)})
}

type NavItem struct {
	Href       string
	Icon       Icon
	Label      string
	Badge      string
	BadgeLabel string
	On         bool
	small      bool
	Key        string
}

func (n NavItem) Render(w io.Writer) error {
	label := n.Label
	pre, key, post := label, "", ""
	if n.Key != "" {
		if i := strings.IndexFunc(label, func(r rune) bool { return unicode.ToLower(r) == rune(n.Key[0]) }); i >= 0 {
			_, w := utf8.DecodeRuneInString(label[i:])
			pre, key, post = label[:i], label[i:i+w], label[i+w:]
		}
	}
	return Exec(w, "components/nav-item", struct {
		Href, Icon, Label, Badge, BadgeLabel, Key, Pre, KeyChar, Post string
		On, Small                                                     bool
	}{n.Href, string(n.Icon), label, n.Badge, n.BadgeLabel, n.Key, pre, key, post, n.On, n.small})
}

func (n NavItem) Folded() NavItem {
	n.small = true
	return n
}

type ObjectID string

func (id ObjectID) Render(w io.Writer) error {
	if id == "" {
		return fmt.Errorf("object id: empty")
	}
	v := struct {
		ID     string
		Groups []string
	}{ID: string(id)}
	if g := strings.Fields(v.ID); len(g) > 1 {
		v.Groups = g
	}
	return Exec(w, "components/object-id", v)
}

type Pager struct {
	Base, Param       string
	Page, Size, Total int
}

func (p Pager) Render(w io.Writer) error {
	if p.Size < 1 || p.Page < 1 || p.Total < 1 {
		return fmt.Errorf("pager: needs a page, a size and a total")
	}
	pages := (p.Total + p.Size - 1) / p.Size
	if p.Page > pages {
		return fmt.Errorf("pager: page %d of %d", p.Page, pages)
	}
	param := p.Param
	if param == "" {
		param = "page"
	}
	href := func(n int) string { return fmt.Sprintf("%s%s=%d", p.Base, param, n) }
	type item struct {
		Href string
		N    int
		On   bool
		Gap  bool
	}
	v := struct {
		Prev, Next      string
		Items           []item
		From, To, Total int
	}{From: (p.Page-1)*p.Size + 1, To: min(p.Page*p.Size, p.Total), Total: p.Total}
	if p.Page > 1 {
		v.Prev = href(p.Page - 1)
	}
	if p.Page < pages {
		v.Next = href(p.Page + 1)
	}
	last := 0
	for n := 1; n <= pages; n++ {
		if n != 1 && n != pages && (n < p.Page-1 || n > p.Page+1) && !(p.Page <= 2 && n <= 3) {
			continue
		}
		if n > last+1 {
			v.Items = append(v.Items, item{Gap: true})
		}
		v.Items = append(v.Items, item{Href: href(n), N: n, On: n == p.Page})
		last = n
	}
	return Exec(w, "components/pager", v)
}

type Para []Node

func (p Para) Render(w io.Writer) error {
	inner, err := Slots(p)
	if err != nil {
		return err
	}
	return Exec(w, "components/para", inner)
}

type Progress struct {
	Label, Value string
	Percent      int
}

func (p Progress) Render(w io.Writer) error {
	if p.Label == "" {
		return fmt.Errorf("progress: needs a label")
	}
	return Exec(w, "components/progress", struct {
		Label, Value string
		Percent      int
		Style        template.CSS
	}{p.Label, p.Value, max(0, min(100, p.Percent)), pct(p.Percent)})
}

type RankBar struct {
	Label, Number string
	Percent       int
}

type RankBars []RankBar

func (r RankBars) Render(w io.Writer) error {
	type bar struct {
		Label, Number string
		Style         template.CSS
	}
	bars := make([]bar, len(r))
	for i, b := range r {
		if b.Label == "" {
			return fmt.Errorf("rank bar %d: needs a label", i)
		}
		bars[i] = bar{b.Label, b.Number, pct(b.Percent)}
	}
	return Exec(w, "components/rank-bars", bars)
}

type QR struct {
	Size          int
	Black         func(x, y int) bool
	Scheme, Label string
	Brand         bool
}

func (q QR) Render(w io.Writer) error {
	if q.Size < 1 || q.Black == nil {
		return fmt.Errorf("qr: needs a size and a Black func")
	}
	if q.Label == "" {
		q.Label = "QR code"
	}
	box, in := q.Size+2*(qrGap+1), qrGap+1
	framed := func(x, y int) bool {
		cx, cy := x-in, y-in
		return x == 0 || y == 0 || x == box-1 || y == box-1 || 0 <= cx && cx < q.Size && 0 <= cy && cy < q.Size && q.Black(cx, cy)
	}
	r := min(ControlRadius(), .5)
	return Exec(w, "components/qr", struct {
		QR
		Box  int
		R    float64
		Path string
	}{q, box, r, qrPath(box, framed, r)})
}

const qrGap = 2

func qrPath(size int, black func(x, y int) bool, r float64) string {
	in := black
	black = func(x, y int) bool { return 0 <= x && x < size && 0 <= y && y < size && in(x, y) }
	var b strings.Builder
	arc := func(rad, dx, dy float64) {
		if rad > 0 {
			fmt.Fprintf(&b, "a%g %g 0 0 1 %g %g", rad, rad, dx, dy)
		}
	}
	corner := func(a, o bool) float64 {
		if !a && !o {
			return r
		}
		return 0
	}
	for y := range size {
		for x := range size {
			if !black(x, y) {
				continue
			}
			u, d, l, rt := black(x, y-1), black(x, y+1), black(x-1, y), black(x+1, y)
			tl, tr, br, bl := corner(u, l), corner(u, rt), corner(d, rt), corner(d, l)
			fx, fy := float64(x), float64(y)
			fmt.Fprintf(&b, "M%g %gH%g", fx+tl, fy, fx+1-tr)
			arc(tr, tr, tr)
			fmt.Fprintf(&b, "V%g", fy+1-br)
			arc(br, -br, br)
			fmt.Fprintf(&b, "H%g", fx+bl)
			arc(bl, -bl, -bl)
			fmt.Fprintf(&b, "V%g", fy+tl)
			arc(tl, tl, -tl)
			b.WriteString("z")
		}
	}
	return b.String()
}

type Quote struct {
	Text, Author, Source string
}

func (q Quote) Render(w io.Writer) error {
	if q.Text == "" {
		return fmt.Errorf("quote: needs its text")
	}
	return Exec(w, "components/quote", q)
}

type Radio struct {
	Value, Label string
	Checked      bool
	Field        *RadioField
}

type RadioField struct {
	Name, Label, Placeholder string
	Suggest                  []string
}

type Radios struct {
	Name, Label string
	Options     []Radio
}

func (r Radios) Render(w io.Writer) error {
	if r.Name == "" || r.Label == "" || len(r.Options) < 2 {
		return fmt.Errorf("radios %q: needs a name, a label and two options at least", r.Name)
	}
	for _, o := range r.Options {
		if o.Label == "" || o.Field != nil && (o.Field.Name == "" || o.Field.Label == "") {
			return fmt.Errorf("radios %q: an option needs a label, its field a name and a label", r.Name)
		}
	}
	return Exec(w, "components/radios", r)
}

type RowList []RowItem

type RowItem struct {
	ID      string
	Href    string
	Label   string
	Main    Node
	State   State
	Meta    string
	Number  string
	Snippet string
	Marks   [][2]int
}

func (l RowList) Render(w io.Writer) error {
	if len(l) == 0 {
		return fmt.Errorf("row list: no rows")
	}
	type row struct {
		RowItem
		Main, Snippet template.HTML
	}
	rs := make([]row, len(l))
	for i, r := range l {
		if (r.Label == "") == (r.Main == nil) || (r.Main != nil && r.Href != "") {
			return fmt.Errorf("row list: row %d needs a label (a link with Href) or a main node, not both", i+1)
		}
		rs[i].RowItem = r
		if r.Main != nil {
			h, err := Slot(r.Main)
			if err != nil {
				return err
			}
			rs[i].Main = h
		}
		s, err := marked(r.Snippet, r.Marks)
		if err != nil {
			return fmt.Errorf("row list: row %d: %w", i+1, err)
		}
		rs[i].Snippet = s
	}
	return Exec(w, "components/row-list", rs)
}

func marked(s string, marks [][2]int) (template.HTML, error) {
	var b strings.Builder
	at := 0
	for _, m := range marks {
		if m[0] < at || m[1] <= m[0] || m[1] > len(s) {
			return "", fmt.Errorf("mark %v is outside the snippet or out of order", m)
		}
		b.WriteString(template.HTMLEscapeString(s[at:m[0]]) + "<mark>" + template.HTMLEscapeString(s[m[0]:m[1]]) + "</mark>")
		at = m[1]
	}
	b.WriteString(template.HTMLEscapeString(s[at:]))
	return template.HTML(b.String()), nil
}

type Segmented struct {
	Name     string
	Label    string
	Options  []Option
	Disabled bool
}

func (s Segmented) Render(w io.Writer) error {
	if s.Name == "" || s.Label == "" || len(s.Options) < 2 || len(s.Options) > 5 {
		return fmt.Errorf("segmented %q: needs a name, a label and two to five options", s.Name)
	}
	return Exec(w, "components/segmented", struct {
		Name, Label string
		Options     []optionView
		Disabled    bool
	}{s.Name, s.Label, options(s.Options), s.Disabled})
}

type Select struct {
	Name     string
	Label    string
	Prompt   string
	Options  []Option
	Required bool
	Disabled bool
	Form     string
	Inline   bool
}

func (s Select) Render(w io.Writer) error {
	if s.Name == "" || s.Label == "" || len(s.Options) == 0 {
		return fmt.Errorf("select %q: needs a name, a label and options", s.Name)
	}
	return Exec(w, "components/select", s)
}

type Status struct {
	State State
	Label string
}

func (s Status) Render(w io.Writer) error {
	if s.Label == "" {
		return fmt.Errorf("status %q: needs a word", s.State)
	}
	return Exec(w, "components/status", struct{ State, Label string }{string(s.State), s.Label})
}

type Table struct {
	Columns []Column
	Rows    []Row
	Keep    bool
	Pages   bool // shows long tables 10, 25, 50 or 100 rows at a time
	Total   string
	Totals  []Node
	Attr    map[string]string
}

type Column struct {
	Label  string
	Number bool
	Href   string
	Sort   string // the order the server sorted by, needs Href
	Sorts  bool   // the browser sorts by this column
}

type Row struct {
	ID    string
	Href  string
	Cells []Node
}

func (t Table) Render(w io.Writer) error {
	n := len(t.Columns)
	if n == 0 {
		return fmt.Errorf("table: needs columns")
	}
	for _, c := range t.Columns {
		if c.Label == "" {
			return fmt.Errorf("table: every column needs a label")
		}
		if c.Sort != "" && (c.Sort != "ascending" && c.Sort != "descending" || c.Href == "") {
			return fmt.Errorf("table column %q: Sort is ascending or descending and needs an Href", c.Label)
		}
		if c.Sorts && c.Href != "" {
			return fmt.Errorf("table column %q: Sorts and Href exclude each other", c.Label)
		}
	}
	type cell struct {
		Label, Class string
		Body         template.HTML
	}
	type row struct {
		ID, Href string
		Cells    []cell
	}
	cells := func(ns []Node, first int) ([]cell, error) {
		out := make([]cell, len(ns))
		for i, x := range ns {
			h, err := Slot(x)
			if err != nil {
				return nil, err
			}
			c := t.Columns[first+i]
			out[i] = cell{Label: c.Label, Body: h}
			if c.Number {
				out[i].Class = "number"
			}
		}
		return out, nil
	}
	rows := make([]row, len(t.Rows))
	for i, r := range t.Rows {
		if len(r.Cells) != n {
			return fmt.Errorf("table row %d: %d cells for %d columns", i+1, len(r.Cells), n)
		}
		cs, err := cells(r.Cells, 0)
		if err != nil {
			return err
		}
		rows[i] = row{r.ID, r.Href, cs}
	}
	if len(t.Totals) >= n || len(t.Totals) > 0 && t.Total == "" {
		return fmt.Errorf("table: Totals need a Total label and fewer cells than columns")
	}
	var totals []cell
	if t.Total != "" {
		var err error
		if totals, err = cells(t.Totals, n-len(t.Totals)); err != nil {
			return err
		}
	}
	attr, err := Attrs("table", t.Attr)
	if err != nil {
		return err
	}
	return Exec(w, "components/table", struct {
		Columns []Column
		Rows    []row
		Keep    bool
		Pages   bool
		Total   string
		Span    int
		Totals  []cell
		Attr    template.HTMLAttr
	}{t.Columns, rows, t.Keep, t.Pages, t.Total, n - len(t.Totals), totals, attr})
}

type Tabs struct {
	Label string
	Key   string // goes to the other tab, for two tabs
	Items []Tab
}

type Tab struct {
	Href  string
	Icon  Icon
	Label string
	On    bool
}

func (t Tabs) Render(w io.Writer) error {
	if t.Label == "" || len(t.Items) == 0 {
		return fmt.Errorf("tabs: need a label and at least one tab")
	}
	if err := CheckKey(t.Key); err != nil || t.Key != "" && len(t.Items) != 2 {
		return fmt.Errorf("tabs %q: a key needs exactly two tabs and must not need AltGr", t.Label)
	}
	for _, i := range t.Items {
		if i.Icon == "" || i.Label == "" || i.Href == "" {
			return fmt.Errorf("tab %q: needs a link, an icon and a label", i.Label)
		}
	}
	return Exec(w, "components/tabs", t)
}

type Tag struct {
	Label string
	Href  string
	Color string
	Icon  Icon
	On    bool
}

func (t Tag) Render(w io.Writer) error {
	switch {
	case t.Label == "":
		return fmt.Errorf("tag: needs a label")
	case t.Color != "" && !HexColor(t.Color):
		return fmt.Errorf("tag %q: colour %q is not #rrggbb", t.Label, t.Color)
	case t.On && t.Href == "":
		return fmt.Errorf("tag %q: only a linked tag is on (its link takes it out of the filter)", t.Label)
	}
	v := struct {
		Label, Href, Icon string
		Style             template.CSS
		On                bool
	}{t.Label, t.Href, string(cmp.Or(t.Icon, IconTag)), "", t.On}
	if t.Color != "" {
		v.Style = template.CSS("--c:" + t.Color)
	}
	if t.Href == "" {
		return Exec(w, "components/tag-group", v)
	}
	return Exec(w, "components/tag", v)
}

type Plain string

type Code string

func (p Plain) Render(w io.Writer) error {
	_, err := io.WriteString(w, template.HTMLEscapeString(string(p)))
	return err
}

func (s Code) Render(w io.Writer) error {
	_, err := io.WriteString(w, "<code>"+template.HTMLEscapeString(string(s))+"</code>")
	return err
}

type ThemeSwitch struct {
	Saved string
	Cycle bool
}

func (t ThemeSwitch) Render(w io.Writer) error {
	return Exec(w, "components/theme-switch", t)
}

const (
	iconColour = "#18181b"
	markPath   = `M1 5h4v22H1M12.5 5h-4v22h4`
	markFont   = `ui-monospace, SFMono-Regular, Menlo, Consolas, 'Liberation Mono', monospace`
)

func (b Brand) check() error {
	for _, c := range []string{b.Color, b.ColorDark} {
		if c != "" && !HexColor(c) {
			return fmt.Errorf("brand %q: colour %q is not #rrggbb", b.Name, c)
		}
	}
	if b.Name == "" || b.Char == "" {
		return fmt.Errorf("brand: the icons need a Name and a Char")
	}
	return nil
}

func (b Brand) colours() (light, dark string) {
	ml, md := MarkColours(b.Name)
	light = cmp.Or(b.Color, ml, iconColour)
	return light, cmp.Or(b.ColorDark, b.Color, md, "#e4e4e7")
}

func AppIconSVG(b Brand) (string, error) {
	if err := b.check(); err != nil {
		return "", err
	}
	if d := MarkChar(b.Name); d != "" {
		light, _ := b.colours()
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><rect width="512" height="512" fill="` + light +
			`"/><svg x="112" y="112" width="288" height="288" viewBox="0 0 32 32" fill="none" stroke="#fff" color="#fff" stroke-width="2.5" stroke-linecap="square" stroke-linejoin="miter"><path d="` +
			markPath + `"/><g>` + string(d) + `</g></svg></svg>`, nil
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 512 512"><rect width="512" height="512" fill="` + cmp.Or(b.Color, iconColour) +
		`"/><svg x="112" y="112" width="288" height="288" viewBox="-2.5 0 32 32"><path d="` + markPath + `" fill="none" stroke="#fff" stroke-width="2.5"/><text x="14.5" y="24" fill="#fff" font-family="` +
		markFont + `" font-weight="700" font-size="20">` + html.EscapeString(b.Char) + `</text></svg></svg>`, nil
}

func FaviconSVG(b Brand) (string, error) {
	if err := b.check(); err != nil {
		return "", err
	}
	light, dark := b.colours()
	if d := MarkChar(b.Name); d != "" {
		return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32" fill="none" stroke-width="2.5" stroke-linecap="square" stroke-linejoin="miter"><style>.br{stroke:#8b8b94}.ch{color:` +
			light + `;stroke:` + light + `}@media (prefers-color-scheme:dark){.ch{color:` + dark + `;stroke:` + dark + `}}</style><path class="br" d="` + markPath + `"/><g class="ch">` +
			string(d) + `</g></svg>`, nil
	}
	return `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 32 32"><style>path{stroke:#8b8b94}text{fill:` + light + `}@media (prefers-color-scheme:dark){text{fill:` + dark +
		`}}</style><path d="` + markPath + `" fill="none" stroke-width="2.5"/><text x="14.5" y="24" font-family="ui-monospace,Menlo,monospace" font-size="20" font-weight="700">` +
		html.EscapeString(b.Char) + `</text></svg>`, nil
}

func Manifest(b Brand, start, extra string) (string, error) {
	if err := b.check(); err != nil {
		return "", err
	}
	if extra != "" {
		extra = ",\n " + extra
	}
	return fmt.Sprintf(`{"name": "nobloat/%[1]s", "short_name": "%[1]s", "start_url": "%[2]s", "scope": "/", "display": "standalone",
 "background_color": "#f6f6f5", "theme_color": "#ffffff",
 "icons": [{"src": "/static/app-icon-192.png", "sizes": "192x192", "type": "image/png"},
  {"src": "/static/app-icon-512.png", "sizes": "512x512", "type": "image/png"},
  {"src": "/static/app-icon-512.png", "sizes": "512x512", "type": "image/png", "purpose": "maskable"},
  {"src": "/static/app-icon.svg", "sizes": "any", "type": "image/svg+xml"}]%[3]s}`, b.Name, cmp.Or(start, "/"), extra), nil
}

func Icons(b Brand, start, extra string) (http.Handler, error) {
	files := map[string]struct {
		body, kind string
	}{}
	for name, gen := range map[string]func() (string, error){
		"app-icon.svg":         func() (string, error) { return AppIconSVG(b) },
		"favicon.svg":          func() (string, error) { return FaviconSVG(b) },
		"manifest.webmanifest": func() (string, error) { return Manifest(b, start, extra) },
	} {
		body, err := gen()
		if err != nil {
			return nil, err
		}
		kind := "image/svg+xml"
		if strings.HasSuffix(name, ".webmanifest") {
			kind = "application/manifest+json"
		}
		files[name] = struct{ body, kind string }{body, kind}
	}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		f, ok := files[path.Base(r.URL.Path)]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Content-Type", f.kind)
		w.Header().Set("Cache-Control", "no-cache")
		http.ServeContent(w, r, "", time.Time{}, bytes.NewReader([]byte(f.body)))
	}), nil
}

type Shortcuts []HelpRow

func (s Shortcuts) Render(w io.Writer) error {
	type row struct {
		Keys         []string
		Label, Needs string
	}
	v := make([]row, len(s))
	for i, r := range s {
		if err := CheckKey(r.Keys); err != nil || r.Keys == "" || r.Label == "" {
			return fmt.Errorf("help row %q: needs keys a German layout types without AltGr and a label", r.Keys)
		}
		keys := strings.Fields(r.Keys)
		if keys[0] == "Ctrl" {
			keys = []string{chord(r.Keys)}
		}
		v[i] = row{keys, r.Label, r.Needs}
	}
	return Exec(w, "shell/keys-help", v)
}

type Login struct {
	Lang    string
	Langs   []string
	Theme   string
	Back    *Link
	Heading string
	Step    string
	Who     string
	Form    Node
	Note    string
	Error   *Message
}

func (l Login) render(title string, brand Brand) (template.HTML, error) {
	if l.Form == nil {
		return "", fmt.Errorf("login: needs a form")
	}
	if e := l.Error; e != nil && (!e.Inline || e.State != Danger || e.Auto) {
		return "", fmt.Errorf("login: the error is an inline danger message that stays")
	}
	if l.Step != "" && l.Heading == "" {
		return "", fmt.Errorf("login: a step belongs to a heading")
	}
	if l.Back != nil && l.Back.External {
		return "", fmt.Errorf("login: Back goes to step 1, on the site")
	}
	v := struct {
		App, Char, Logo, LogoDark, Title, Back, BackLabel, BackIcon, Heading, Step, Who, Note string
		Drawn                                                                                 template.HTML
		Langs, Theme, Form, Error                                                             template.HTML
	}{App: brand.Name, Char: cmp.Or(brand.Char, "◆"), Logo: brand.Logo, LogoDark: brand.LogoDark, Title: title, Heading: l.Heading, Step: l.Step, Who: l.Who, Note: l.Note, Drawn: MarkChar(brand.Name)}
	var err error
	if len(l.Langs) > 1 {
		if v.Langs, err = Slot(Segmented{Name: "lang", Label: "Language", Options: LangOptions(l.Lang, l.Langs)}); err != nil {
			return "", err
		}
	}
	if v.Theme, err = Slot(ThemeSwitch{Saved: l.Theme, Cycle: true}); err != nil {
		return "", err
	}
	if l.Back != nil {
		v.Back, v.BackLabel, v.BackIcon = l.Back.Href, l.Back.Label, string(IconArrowLeft)
	}
	if v.Form, err = Slot(l.Form); err != nil {
		return "", err
	}
	if strings.Contains(string(v.Form), `class="error-state"`) {
		return "", fmt.Errorf("login: an error page is never a login page, it keeps the app's header (ErrorPages)")
	}
	if l.Error != nil {
		if v.Error, err = Slot(*l.Error); err != nil {
			return "", err
		}
	}
	var b bytes.Buffer
	err = Exec(&b, "shell/login", v)
	return template.HTML(b.String()), err
}

const helpRows = "main :is(tbody > tr, .row-list > li):is([data-href], :has(a[href], [data-key], [data-row-key]))"

func (p Page) help() (template.HTML, error) {
	var rows []HelpRow
	if h := p.Header; p.Login == nil {
		if h == nil {
			h = &Header{}
		}
		for _, n := range h.Nav {
			if n.Key != "" {
				rows = append(rows, HelpRow{Keys: "g " + n.Key, Label: n.Label})
			}
		}
		rows = append(rows, HelpRow{Keys: "/", Label: "Search", Needs: "main input[type=search]"},
			HelpRow{Keys: "j k", Label: "Select a row; its keys then show on its buttons", Needs: helpRows},
			HelpRow{Keys: "Enter", Label: "Open the row", Needs: helpRows},
			HelpRow{Keys: "s", Label: "Go to the column headers to sort", Needs: "main th :is(a, button)"},
			HelpRow{Keys: "h l", Label: "Previous or next tab", Needs: "main .tab-bar a"},
			HelpRow{Keys: "p n", Label: "Previous or next page", Needs: "main :is(.page-nav a, .table-pages)"},
			HelpRow{Keys: "1 … 9", Label: "Filter", Needs: "main .filter-chip"})
		if p.Palette != nil {
			rows = append(rows, HelpRow{Keys: "Ctrl K", Label: "Commands"})
		}
		if h.Theme && h.User != nil {
			rows = append(rows, HelpRow{Keys: "T", Label: "Change the theme"})
		}
		if h.User != nil {
			rows = append(rows, HelpRow{Keys: "Ctrl ,", Label: "Settings"})
		}
		rows = append(rows, HelpRow{Keys: "Ctrl Enter", Label: "Confirm the open dialog"}, HelpRow{Keys: "Esc", Label: "Leave the field, close, or one level up"})
	}
	return Slot(Dialog{ID: "nb-help", Title: "Keyboard shortcuts", Body: []Node{Shortcuts(append(rows, p.Help...))}})
}

type Page struct {
	Lang    string
	Title   string
	Static  string
	Header  *Header
	Head    *PageHead
	Main    Node
	Login   *Login
	Palette *Palette
	Narrow  bool
	Brand   Brand
	Notices []Message
	Scripts []string
	Styles  []string
	Help    []HelpRow
}

type Brand struct {
	Name, Char, Color, ColorDark, Logo, LogoDark, Theme string
	Icons                                               bool
}

var assetName = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

func (p Page) Render(w io.Writer) error {
	if p.Title == "" {
		return fmt.Errorf("page: needs a title")
	}
	switch {
	case len(p.Help) > 0 && p.Login != nil:
		return fmt.Errorf("page %q: the login has no ? help for help rows", p.Title)
	case p.Login != nil && (p.Header != nil || p.Head != nil || p.Main != nil || p.Narrow):
		return fmt.Errorf("page %q: the login is the whole page: no Header, Head, Main or Narrow", p.Title)
	}
	for _, f := range append(slices.Clone(p.Styles), p.Scripts...) {
		if !assetName.MatchString(f) {
			return fmt.Errorf("page %q: %q is not a file name in the static dir", p.Title, f)
		}
	}
	style := ""
	for _, b := range []struct{ name, v string }{{"--brand", p.Brand.Color}, {"--brand-dark", p.Brand.ColorDark}} {
		if b.v == "" {
			continue
		}
		if !HexColor(b.v) {
			return fmt.Errorf("page %q: brand colour %q is not #rrggbb", p.Title, b.v)
		}
		style += b.name + ":" + b.v + ";"
	}
	if p.Brand.Theme != "" && !slices.Contains(Themes(), p.Brand.Theme) {
		return fmt.Errorf("page %q: theme %q is none of %v", p.Title, p.Brand.Theme, Themes())
	}
	if p.Brand.LogoDark != "" && p.Brand.Logo == "" {
		return fmt.Errorf("page %q: a dark logo needs the light one", p.Title)
	}
	brand := p.Brand
	v := struct {
		Lang, Title, App, Static, Theme          string
		Narrow, Keys, Icons                      bool
		Header, Head, Main, Palette, Help, Login template.HTML
		Notices                                  template.HTML
		Style                                    template.CSS
		Scripts, Styles                          []string
	}{Lang: cmp.Or(p.Lang, "en"), Theme: p.Brand.Theme, Title: p.Title, App: p.Brand.Name, Static: cmp.Or(p.Static, "/static/"), Narrow: p.Narrow, Keys: p.Header == nil,
		Icons: p.Brand.Icons, Style: template.CSS(style), Scripts: p.Scripts, Styles: p.Styles}
	var err error
	if p.Login != nil {
		v.Login, err = p.Login.render(p.Title, brand)
	}
	if err == nil && p.Header != nil {
		h := *p.Header
		h.Brand, h.Commands = brand, p.Palette != nil
		v.Header, err = Slot(h)
	}
	if err == nil && p.Head != nil {
		v.Head, err = Slot(p.Head)
	}
	if err == nil && p.Main != nil {
		v.Main, err = Slot(p.Main)
	}
	if err == nil && p.Palette != nil {
		v.Palette, err = Slot(p.Palette)
	}
	if err == nil && p.Login == nil {
		v.Help, err = p.help()
	}
	for _, m := range p.Notices {
		if err == nil {
			var n template.HTML
			if n, err = Slot(m); err == nil {
				v.Notices += n
			}
		}
	}
	if err != nil {
		return err
	}
	return Exec(w, "shell/page", v)
}

func IconPNG(b Brand, size int) ([]byte, error) {
	d := MarkChar(b.Name)
	if d == "" {
		return nil, fmt.Errorf("brand %q: no mark to draw (marks/%s.svg)", b.Name, b.Name)
	}
	if b.Color != "" && !HexColor(b.Color) {
		return nil, fmt.Errorf("brand %q: colour %q is not #rrggbb", b.Name, b.Color)
	}
	light, _ := b.colours()
	bg, err := parseHex(light)
	if err != nil {
		return nil, err
	}
	k := float64(size) / 512 * 9
	off := float64(size) / 512 * 112
	const ss = 4
	n := size * ss
	cover := make([]bool, n*n)
	hw := 1.25 * k * ss
	var segs [][4]float64
	for _, p := range append([]string{markPath}, dAttrs(string(d))...) {
		s, err := flatten(p)
		if err != nil {
			return nil, err
		}
		segs = append(segs, s...)
	}
	for _, s := range segs {
		x0, y0, x1, y1 := (off+s[0]*k)*ss, (off+s[1]*k)*ss, (off+s[2]*k)*ss, (off+s[3]*k)*ss
		l := math.Hypot(x1-x0, y1-y0)
		if l == 0 {
			continue
		}
		ux, uy := (x1-x0)/l, (y1-y0)/l
		minx, maxx := int(math.Floor(math.Min(x0, x1)-hw)), int(math.Ceil(math.Max(x0, x1)+hw))
		miny, maxy := int(math.Floor(math.Min(y0, y1)-hw)), int(math.Ceil(math.Max(y0, y1)+hw))
		for y := max(miny, 0); y < min(maxy, n); y++ {
			for x := max(minx, 0); x < min(maxx, n); x++ {
				px, py := float64(x)+.5-x0, float64(y)+.5-y0
				if t, w := px*ux+py*uy, px*-uy+py*ux; t >= -hw && t <= l+hw && math.Abs(w) <= hw {
					cover[y*n+x] = true
				}
			}
		}
	}
	img := image.NewRGBA(image.Rect(0, 0, size, size))
	for y := 0; y < size; y++ {
		for x := 0; x < size; x++ {
			c := 0
			for j := 0; j < ss; j++ {
				for i := 0; i < ss; i++ {
					if cover[(y*ss+j)*n+x*ss+i] {
						c++
					}
				}
			}
			f := float64(c) / (ss * ss)
			mix := func(v uint8) uint8 { return uint8(math.Round(float64(v)*(1-f) + 255*f)) }
			img.SetRGBA(x, y, color.RGBA{mix(bg[0]), mix(bg[1]), mix(bg[2]), 255})
		}
	}
	var out bytes.Buffer
	err = png.Encode(&out, img)
	return out.Bytes(), err
}

func parseHex(s string) ([3]uint8, error) {
	h := strings.TrimPrefix(s, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	v, err := strconv.ParseUint(h, 16, 32)
	if len(h) != 6 || err != nil {
		return [3]uint8{}, fmt.Errorf("colour %q is not #rrggbb", s)
	}
	return [3]uint8{uint8(v >> 16), uint8(v >> 8), uint8(v)}, nil
}

var dAttr = regexp.MustCompile(`\sd="([^"]*)"`)

func dAttrs(s string) (ds []string) {
	for _, m := range dAttr.FindAllStringSubmatch(s, -1) {
		ds = append(ds, m[1])
	}
	return ds
}

var pathTok = regexp.MustCompile(`[a-zA-Z]|-?(?:\d+\.?\d*|\.\d+)`)

func flatten(d string) (segs [][4]float64, err error) {
	toks := pathTok.FindAllString(d, -1)
	var cx, cy, sx, sy float64
	var cmd byte
	num := func() float64 {
		if len(toks) == 0 {
			err = fmt.Errorf("path %q: missing number", d)
			return 0
		}
		v, e := strconv.ParseFloat(toks[0], 64)
		if e != nil {
			err = fmt.Errorf("path %q: %q is not a number", d, toks[0])
		}
		toks = toks[1:]
		return v
	}
	line := func(x, y float64) {
		segs = append(segs, [4]float64{cx, cy, x, y})
		cx, cy = x, y
	}
	for len(toks) > 0 && err == nil {
		if t := toks[0]; t[0] >= 'A' && t[0] <= 'z' {
			cmd, toks = t[0], toks[1:]
		} else if cmd == 'M' || cmd == 'm' {
			cmd -= 'M' - 'L'
		}
		rel := cmd >= 'a'
		ox, oy := 0.0, 0.0
		if rel {
			ox, oy = cx, cy
		}
		switch cmd {
		case 'M', 'm':
			cx, cy = ox+num(), oy+num()
			sx, sy = cx, cy
		case 'L', 'l':
			x := ox + num()
			line(x, oy+num())
		case 'H', 'h':
			line(ox+num(), cy)
		case 'V', 'v':
			line(cx, oy+num())
		case 'A', 'a':
			rx, ry, rot, large, sweep := num(), num(), num(), num(), num()
			x := ox + num()
			y := oy + num()
			if err == nil {
				arc(&segs, cx, cy, rx, ry, rot, large != 0, sweep != 0, x, y)
				cx, cy = x, y
			}
		case 'Z', 'z':
			line(sx, sy)
		default:
			return nil, fmt.Errorf("path %q: command %q is not drawn", d, cmd)
		}
	}
	return segs, err
}

func arc(segs *[][4]float64, x0, y0, rx, ry, rot float64, large, sweep bool, x1, y1 float64) {
	if rx == 0 || ry == 0 || (x0 == x1 && y0 == y1) {
		*segs = append(*segs, [4]float64{x0, y0, x1, y1})
		return
	}
	rx, ry = math.Abs(rx), math.Abs(ry)
	phi := rot * math.Pi / 180
	cp, sp := math.Cos(phi), math.Sin(phi)
	dx, dy := (x0-x1)/2, (y0-y1)/2
	x1p, y1p := cp*dx+sp*dy, -sp*dx+cp*dy
	if l := x1p*x1p/(rx*rx) + y1p*y1p/(ry*ry); l > 1 {
		rx, ry = rx*math.Sqrt(l), ry*math.Sqrt(l)
	}
	num := rx*rx*ry*ry - rx*rx*y1p*y1p - ry*ry*x1p*x1p
	co := math.Sqrt(math.Max(0, num/(rx*rx*y1p*y1p+ry*ry*x1p*x1p)))
	if large == sweep {
		co = -co
	}
	cxp, cyp := co*rx*y1p/ry, -co*ry*x1p/rx
	cx, cy := cp*cxp-sp*cyp+(x0+x1)/2, sp*cxp+cp*cyp+(y0+y1)/2
	ang := func(ux, uy, vx, vy float64) float64 {
		return math.Atan2(ux*vy-uy*vx, ux*vx+uy*vy)
	}
	t0 := ang(1, 0, (x1p-cxp)/rx, (y1p-cyp)/ry)
	dt := ang((x1p-cxp)/rx, (y1p-cyp)/ry, (-x1p-cxp)/rx, (-y1p-cyp)/ry)
	if !sweep && dt > 0 {
		dt -= 2 * math.Pi
	} else if sweep && dt < 0 {
		dt += 2 * math.Pi
	}
	const steps = 48
	px, py := x0, y0
	for i := 1; i <= steps; i++ {
		t := t0 + dt*float64(i)/steps
		x, y := cx+rx*math.Cos(t)*cp-ry*math.Sin(t)*sp, cy+rx*math.Cos(t)*sp+ry*math.Sin(t)*cp
		if i == steps {
			x, y = x1, y1
		}
		*segs = append(*segs, [4]float64{px, py, x, y})
		px, py = x, y
	}
}

func Screens(app string, set map[string]Page) (map[string][]byte, error) {
	out := map[string][]byte{}
	names := make([]string, 0, len(set))
	for n, p := range set {
		var b bytes.Buffer
		if err := Render(&b, p); err != nil {
			return nil, fmt.Errorf("%s: %w", n, err)
		}
		out[n+".html"] = bytes.ReplaceAll(b.Bytes(), []byte(`"/static/`), []byte(`"static/`))
		names = append(names, n)
	}
	slices.Sort(names)
	var list strings.Builder
	list.WriteString("<ul>")
	for _, n := range names {
		fmt.Fprintf(&list, `<li><a href="%s.html">%s</a> <span class="t-small">%s</span></li>`, n, n, template.HTMLEscapeString(string(set[n].Title)))
	}
	index := Page{Title: string(app + " screens"), Brand: Brand{Name: app}, Static: "static/", Main: HTML(list.String() + "</ul>")}
	var b bytes.Buffer
	if err := Render(&b, index); err != nil {
		return nil, err
	}
	out["index.html"] = b.Bytes()
	out["static/ui.css"], out["static/ui.js"] = Assets()
	return out, nil
}

func WriteScreens(dir, app string, set map[string]Page) error {
	files, err := Screens(app, set)
	if err != nil {
		return err
	}
	if err := os.RemoveAll(dir); err != nil {
		return err
	}
	for _, src := range []string{"web/static", "static"} {
		if fi, err := os.Stat(src); err == nil && fi.IsDir() {
			if err := os.CopyFS(filepath.Join(dir, "static"), os.DirFS(src)); err != nil {
				return err
			}
			break
		}
	}
	for name, b := range files {
		path := filepath.Join(dir, filepath.FromSlash(name))
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(path, b, 0o644); err != nil {
			return err
		}
	}
	return nil
}
