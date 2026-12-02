package door

import (
	"fmt"
	"path/filepath"
	"sort"
	"strconv"
	"strings"

	"github.com/robbiew/artvu-bbs/internal/library"
	gd "github.com/robbiew/godoors"
)

const galleryDim = "\x1b[0;90;40m"
const galleryLabel = "\x1b[0;37;40m"
const galleryBar = "\x1b[0;30;46m"
const galleryInactive = "\x1b[0;30;47m"

type panel struct {
	entries       []library.Entry
	selected, top int
}

func (p *panel) clamp(page int) {
	p.selected = max(0, min(p.selected, max(0, len(p.entries)-1)))
	p.top = max(0, min(p.top, max(0, len(p.entries)-page)))
	if p.selected < p.top {
		p.top = p.selected
	}
	if p.selected >= p.top+page {
		p.top = p.selected - page + 1
	}
}
func (p *panel) entry() *library.Entry {
	if len(p.entries) == 0 {
		return nil
	}
	return &p.entries[p.selected]
}

type browserFrame struct {
	path        string
	left, right panel
	focus       int
	filter      string
	contents    bool
}
type browser struct {
	lib *library.Library
	browserFrame
	stack     []browserFrame
	summaries map[string]library.Summary
}

func newBrowser(lib *library.Library) (*browser, error) {
	b := &browser{lib: lib, browserFrame: browserFrame{path: lib.Root}, summaries: map[string]library.Summary{}}
	return b, b.loadLeft("")
}
func (b *browser) loadLeft(selectedPath string) error {
	filter := ""
	if b.contents {
		filter = b.filter
	}
	entries, e := b.lib.List(b.path, filter)
	if e != nil {
		return e
	}
	if b.path == b.lib.Root { // newest year first, followed by ordinary folders/files
		sort.SliceStable(entries, func(i, j int) bool {
			a, ea := strconv.Atoi(entries[i].Name)
			z, ez := strconv.Atoi(entries[j].Name)
			ay := ea == nil && entries[i].Dir
			zy := ez == nil && entries[j].Dir
			if ay != zy {
				return ay
			}
			if ay && zy {
				return a > z
			}
			return false
		})
	}
	b.left.entries = entries
	b.left.selected = min(b.left.selected, max(0, len(entries)-1))
	for i, v := range entries {
		if v.Path == selectedPath {
			b.left.selected = i
			break
		}
	}
	if b.contents {
		b.right = panel{}
		return nil
	}
	return b.loadRight("")
}
func (b *browser) loadRight(selectedPath string) error {
	b.right.entries = nil
	if v := b.left.entry(); v != nil && v.Dir {
		entries, e := b.lib.List(v.Path, b.filter)
		if e != nil {
			return e
		}
		b.right.entries = entries
	}
	b.right.selected = min(b.right.selected, max(0, len(b.right.entries)-1))
	for i, v := range b.right.entries {
		if v.Path == selectedPath {
			b.right.selected = i
			break
		}
	}
	return nil
}
func (b *browser) years() bool {
	if b.path != b.lib.Root {
		return false
	}
	for _, v := range b.left.entries {
		if _, e := strconv.Atoi(v.Name); e == nil && v.Dir {
			return true
		}
	}
	return false
}

func (b *browser) summary(v library.Entry) library.Summary {
	if s, ok := b.summaries[v.Path]; ok {
		return s
	}
	var s library.Summary
	var e error
	if b.years() && filepath.Dir(v.Path) == b.lib.Root {
		s.Directories, e = b.lib.DirectoryCount(v.Path)
	} else {
		s, e = b.lib.Summary(v.Path)
	}
	if e == nil {
		b.summaries[v.Path] = s
	}
	return s
}
func (b *browser) move(k gd.Key, page int) error {
	if b.contents && (k == gd.KeyLeft || k == gd.KeyRight) {
		if k == gd.KeyLeft {
			b.back()
		}
		return nil
	}
	if k == gd.KeyRight {
		b.focus = 1
		return nil
	}
	if k == gd.KeyLeft {
		if b.focus == 1 {
			b.focus = 0
		} else {
			b.back()
		}
		return nil
	}
	p := &b.left
	if b.focus == 1 {
		p = &b.right
	}
	old := p.selected
	switch k {
	case gd.KeyUp:
		p.selected--
	case gd.KeyDown:
		p.selected++
	case gd.KeyPageUp:
		p.selected -= page
	case gd.KeyPageDown:
		p.selected += page
	case gd.KeyHome:
		p.selected = 0
	case gd.KeyEnd:
		p.selected = len(p.entries) - 1
	}
	p.clamp(page)
	if !b.contents && b.focus == 0 && old != p.selected {
		b.filter = ""
		b.right = panel{}
		return b.loadRight("")
	}
	return nil
}
func (b *browser) back() bool {
	if len(b.stack) == 0 {
		return false
	}
	b.browserFrame = b.stack[len(b.stack)-1]
	b.stack = b.stack[:len(b.stack)-1]
	return true
}

// choose focuses a year's packs, drills into a pack/folder, or returns a file.
func (b *browser) choose() (*library.Entry, error) {
	p := &b.left
	if b.focus == 1 {
		p = &b.right
	}
	v := p.entry()
	if v == nil {
		return nil, nil
	}
	entry := *v
	if !entry.Dir {
		return &entry, nil
	}
	if !b.contents && b.focus == 0 {
		b.focus = 1
		return nil, nil
	}
	previous := b.browserFrame
	b.stack = append(b.stack, previous)
	b.browserFrame = browserFrame{path: entry.Path, contents: true}
	if e := b.loadLeft(""); e != nil {
		b.back()
		return nil, e
	}
	return nil, nil
}
func (b *browser) refresh() error {
	lp, rp := "", ""
	if v := b.left.entry(); v != nil {
		lp = v.Path
	}
	if v := b.right.entry(); v != nil {
		rp = v.Path
	}
	b.summaries = map[string]library.Summary{}
	if e := b.loadLeft(lp); e != nil {
		return e
	}
	if b.contents {
		return nil
	}
	return b.loadRight(rp)
}
func (d *Door) browse() error {
	b, e := newBrowser(d.Lib)
	if e != nil {
		return e
	}
	notice := ""
	for {
		b.left.clamp(d.H - 4)
		b.right.clamp(d.H - 4)
		if e := d.sendBrowser(b, notice); e != nil {
			return e
		}
		r, k, e := d.wait()
		if e != nil {
			return e
		}
		notice = ""
		switch {
		case r == 3:
			return nil
		case k == gd.KeyEsc || r == 'q' || r == 'Q':
			if !b.back() {
				return nil
			}
		case k == gd.KeyEnter:
			v, err := b.choose()
			if err != nil {
				notice = err.Error()
			} else if v != nil {
				data, err := d.Lib.Read(v.Path)
				if err != nil {
					notice = err.Error()
				} else if err = d.view(v.Name, data); err != nil {
					return err
				}
			}
		case r == 'r' || r == 'R':
			if e := b.refresh(); e != nil {
				notice = e.Error()
			}
		case r == '/':
			filter, e := d.prompt(b.filter)
			if e != nil {
				return e
			}
			b.filter = filter
			if b.contents {
				b.left = panel{}
				if e := b.loadLeft(""); e != nil {
					notice = e.Error()
				}
				continue
			}
			b.focus = 1
			b.right = panel{}
			if e := b.loadRight(""); e != nil {
				notice = e.Error()
			}
		case r == '?':
			if e := d.info([]string{"ArtVu Gallery", "Up/Down: move the active lightbar; Left/Right: change columns", "Enter on a year: focus its packs; Enter on a pack: browse art", "Opening a pack shows only its files; Enter views a file", "Enter on a file: view ANSI / text / DIZ", "PgUp/PgDn, Home/End: move within the active column", "Escape: previous screen; at the main screen, return to BBS", "Q/Esc: back one screen; exit only on main screen; R: refresh", "The active column is cyan; a dark parent row and connector mark its context."}); e != nil {
				return e
			}
		default:
			if e := b.move(k, d.H-4); e != nil {
				notice = e.Error()
			}
		}
	}
}

// Keep long names distinct from adjacent count/artist fields.
func browserLabel(s string, n int) string {
	s = safe(s)
	if len(s) > n && n >= 4 {
		s = s[:n-3] + "..."
	}
	return fit(s, n)
}

func (d *Door) sendBrowser(b *browser, notice string) error {
	s := d.browserScreen(b, notice)
	_, e := fmt.Fprint(d.out, s)
	return e
}
func (d *Door) browserScreen(b *browser, notice string) string {
	var out strings.Builder
	out.WriteString("\x1b[0;40m\x1b[2J")
	w := d.W - 1
	// The supplied ANSI's cyan/white stripes and grey title strip, fitted to the caller.
	fmt.Fprint(&out, "\x1b[1;1H\x1b[0;36;47m\xdb\x1b[1;36m\xdb\x1b[1;37m\xdb\x1b[0;30;47m")
	title := d.Config.BrowserTitle
	if title == "" {
		title = "ArtVu Gallery v1.0"
	}
	titleText := fit(" "+title, w-6)
	if i := strings.LastIndex(titleText, " v1.0"); i >= 0 {
		out.WriteString(titleText[:i+1])
		out.WriteString("\x1b[1;37m")
		out.WriteString(titleText[i+1 : i+5])
		out.WriteString("\x1b[0;30;47m")
		out.WriteString(titleText[i+5:])
	} else {
		out.WriteString(titleText)
	}
	out.WriteString("\x1b[1;37;47m\xdb\x1b[1;36m\xdb\x1b[0;36m\xdb")
	if b.contents {
		d.drawContents(&out, b, notice)
		return out.String()
	}
	years := b.years()
	leftW := max(8, min(26, (d.W-7)/4))
	if !years {
		leftW = max(8, min(40, (d.W-7)*2/5))
	}
	leftX := 2
	rightX := leftX + leftW + 3
	rightW := w - rightX
	text := func(row, x, n int, s, color string) { fmt.Fprintf(&out, "\x1b[%d;%dH%s%s", row, x+1, color, fit(s, n)) }
	if len(b.stack) > 0 {
		rel, _ := filepath.Rel(b.lib.Root, b.path)
		if v := b.left.entry(); v != nil {
			rel = filepath.Join(rel, v.Name)
		}
		text(2, leftX, w-leftX, rel, galleryDim)
	}
	if b.filter != "" {
		text(2, leftX, w-leftX, "Filter: "+b.filter, galleryDim)
	}
	leftTitle := "PACK"
	countTitle := "FILES"
	if years {
		leftTitle = "YEAR"
		countTitle = "PACKS"
	}
	withCount := func(name, count string, n int) string {
		if n < 14 {
			return fit(name, n)
		}
		return browserLabel(name, n-7) + " " + fit(count, 6)
	}
	text(3, leftX, leftW, withCount(" "+leftTitle, countTitle, leftW), galleryLabel)
	rightTitle := "NAME"
	directories := false
	for _, v := range b.right.entries {
		if v.Dir {
			directories = true
			break
		}
	}
	if directories {
		rightTitle = withCount("NAME", "FILES", rightW)
	} else if rightW >= 30 {
		rightTitle = fit("NAME", rightW*2/3) + "ARTIST"
	}
	text(3, rightX, rightW, rightTitle, galleryLabel)
	for row := 0; row < d.H-4; row++ {
		i := b.left.top + row
		if i < len(b.left.entries) {
			v := b.left.entries[i]
			count := ""
			if v.Dir {
				s := b.summary(v)
				n := s.Files
				if years {
					n = s.Directories
				}
				count = strconv.Itoa(n)
			}
			color := galleryDim
			if i == b.left.selected {
				color = galleryBar
				if b.focus == 1 {
					color = galleryInactive
				}
			}
			text(row+4, leftX, leftW, withCount(" "+v.Name, count, leftW), color)
		}
		i = b.right.top + row
		if i < len(b.right.entries) {
			v := b.right.entries[i]
			name := v.Name
			if v.Dir {
				s := b.summary(v)
				if len(s.Groups) > 0 {
					name = "[" + strings.Join(s.Groups, ",") + "] " + name
				}
				name = withCount(name, strconv.Itoa(s.Files), rightW)
			} else if rightW >= 30 {
				name = browserLabel(name, rightW*2/3-1) + " " + sauceValue(v.Sauce.Author)
			}
			color := galleryDim
			if i == b.right.selected && b.focus == 1 {
				color = galleryBar
			}
			text(row+4, rightX, rightW, name, color)
		}
	}
	// Connect the visible parent selection to the active child lightbar. Draw
	// CP437 line glyphs directly; UI text sanitization deliberately rejects them.
	if b.focus == 1 && b.left.entry() != nil && b.right.entry() != nil {
		ly := b.left.selected - b.left.top + 4
		ry := b.right.selected - b.right.top + 4
		if ly >= 4 && ly < d.H && ry >= 4 && ry < d.H {
			cell := func(x, y int, ch byte) { fmt.Fprintf(&out, "\x1b[%d;%dH\x1b[0;36;40m", y, x+1); out.WriteByte(ch) }
			x := leftX + leftW
			if ly == ry {
				for col := x; col < rightX; col++ {
					cell(col, ly, 0xc4)
				}
			} else {
				cell(x, ly, 0xc4)
				if ry > ly {
					cell(x+1, ly, 0xbf)
					cell(x+1, ry, 0xc0)
				} else {
					cell(x+1, ly, 0xd9)
					cell(x+1, ry, 0xda)
				}
				for y := min(ly, ry) + 1; y < max(ly, ry); y++ {
					cell(x+1, y, 0xb3)
				}
				cell(x+2, ry, 0xc4)
			}
		}
	}
	footer := "Arrows Move. Enter Selects. Q/ESC Quits."
	if len(b.stack) > 0 {
		footer = "Arrows Move. Enter Views. Q/ESC Back."
	}
	if len(b.left.entries) == 0 {
		footer = "No packs. Run artvu sync. R Refreshes. Q Quits."
	} else if v := b.left.entry(); len(b.right.entries) == 0 && v != nil && v.Dir {
		footer = "No matches. / Filter. R Refresh. Q/ESC Back."
	}
	if notice != "" {
		footer = notice
	}
	if len(footer) < w {
		footer = strings.Repeat(" ", (w-len(footer))/2) + footer
	}
	d.line(&out, d.H, footer, galleryBar)
	return out.String()
}

// A selected pack gets its own contents list; sibling packs remain on the
// preceding year/pack screen and never appear alongside the artwork.
func (d *Door) drawContents(out *strings.Builder, b *browser, notice string) {
	w := d.W - 3
	text := func(row int, s, color string) { fmt.Fprintf(out, "\x1b[%d;3H%s%s", row, color, fit(s, w)) }
	rel, _ := filepath.Rel(b.lib.Root, b.path)
	label := rel
	if b.filter != "" {
		label += " | Filter: " + b.filter
	}
	text(2, label, galleryLabel)
	columns := func(name, author, group, cols string) string {
		available := w - 6 // five digits plus a gutter, always visible even on narrow terminals
		details := browserLabel(name, available)
		if available >= 36 {
			nw := available * 3 / 10
			if available >= 65 {
				// Keep full SAUCE artist/group fields while returning spare
				// space to modern, longer filenames.
				nw = min(40, available-44)
			}
			aw := (available - nw) / 2
			details = browserLabel(name, nw-1) + " " + browserLabel(author, aw-1) + " " + browserLabel(group, available-nw-aw)
		}
		return details + " " + fmt.Sprintf("%5s", cols)
	}
	text(3, columns("FILENAME", "ARTIST", "GROUP", "COLS"), galleryLabel)
	for row := 0; row < d.H-4; row++ {
		i := b.left.top + row
		if i >= len(b.left.entries) {
			break
		}
		v := b.left.entries[i]
		name := v.Name
		if v.Dir {
			name = "[" + name + "]"
		}
		color := galleryDim
		if i == b.left.selected {
			color = galleryBar
		}
		cols := "-"
		if !v.Dir && v.Sauce.Present && v.Sauce.DataType == 1 && v.Sauce.Width > 0 {
			cols = strconv.Itoa(v.Sauce.Width)
		}
		text(row+4, columns(name, sauceValue(v.Sauce.Author), sauceValue(v.Sauce.Group), cols), color)
	}
	footer := "Arrows Move. Enter Views. Q/ESC Back."
	if len(b.left.entries) == 0 {
		footer = "No matching files. / Filter. R Refresh. Q/ESC Back."
	}
	if notice != "" {
		footer = notice
	}
	if len(footer) < d.W-1 {
		footer = strings.Repeat(" ", (d.W-1-len(footer))/2) + footer
	}
	d.line(out, d.H, footer, galleryBar)
}
