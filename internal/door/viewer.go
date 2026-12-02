package door

import (
	"fmt"
	"strings"
	"time"

	"github.com/robbiew/artvu-bbs/internal/art"
)

// Reset before clearing so unpainted cells never inherit the previous screen's
// background. Autowrap is disabled by Run, allowing art to use every column.
func (d *Door) viewerScreen(c *art.Canvas, name string, x, y, hrows int, ice bool) string {
	ice = ice && !d.NoICE
	var b strings.Builder
	b.WriteString("\x1b[0;37;40m\x1b[2J")
	if hrows > 0 {
		d.viewerHeader(&b, c, name)
	}
	vh := d.H - 1 - hrows
	for row := 0; row < vh; row++ {
		fmt.Fprintf(&b, "\x1b[%d;1H", row+hrows+1)
		last := art.Style{FG: -1}
		for col := 0; col < d.W; col++ {
			cell := c.At(x+col, y+row)
			if cell.Style != last {
				b.WriteString(cell.Style.ANSI(ice))
				last = cell.Style
			}
			ch := cell.Ch
			if ch == 0 {
				ch = ' '
			}
			b.WriteByte(ch)
		}
	}
	d.viewerFooter(&b, c, x, y, vh)
	b.WriteString("\x1b[0;37;40m")
	return b.String()
}

func (d *Door) galleryBanner(b *strings.Builder, name string) {
	w := d.W - 1
	area := w - 6
	title := d.Config.BrowserTitle
	if title == "" {
		title = "ArtVu Gallery v1.0"
	}
	filename := browserLabel(name, min(len(safe(name)), max(4, area/2)))
	titleText := fit(" "+title, max(0, area-len(filename)-2)) + " " + filename + " "
	fmt.Fprint(b, "\x1b[1;1H\x1b[0;36;47m\xdb\x1b[1;36m\xdb\x1b[1;37m\xdb\x1b[0;30;47m")
	if i := strings.Index(titleText, "v1.0"); i >= 0 {
		b.WriteString(titleText[:i])
		b.WriteString("\x1b[1;37m")
		b.WriteString(titleText[i : i+4])
		b.WriteString("\x1b[0;30;47m")
		b.WriteString(titleText[i+4:])
	} else {
		b.WriteString(titleText)
	}
	b.WriteString("\x1b[1;37;47m\xdb\x1b[1;36m\xdb\x1b[0;36m\xdb")
}

func (d *Door) viewerHeader(b *strings.Builder, c *art.Canvas, name string) {
	d.galleryBanner(b, name)
	w := d.W - 1
	inner := w - 4
	fmt.Fprint(b, "\x1b[2;3H\x1b[1;36;40m")
	b.WriteString(strings.Repeat("\xdc", inner))
	field := func(label, value string, n, labelWidth, indent int) {
		if n <= 0 {
			return
		}
		label = strings.Repeat(" ", indent) + fmt.Sprintf("%*s", labelWidth, label) + ": "
		if len(label) > n {
			label = label[:n]
		}
		b.WriteString("\x1b[1;36;46m")
		b.WriteString(label)
		b.WriteString("\x1b[0;30;46m")
		b.WriteString(browserLabel(value, n-len(label)))
	}
	s := c.Sauce
	date := s.Date
	if parsed, e := time.Parse("20060102", date); e == nil {
		date = parsed.Format("01/02/2006")
	}
	cols, rows := "-", "-"
	if s.Present && s.DataType == 1 {
		cols = sauceNumber(s.Width)
		rows = sauceNumber(s.Height)
	}
	widths := []int{inner * 46 / 100, inner * 37 / 100, 0}
	widths[2] = inner - widths[0] - widths[1]
	labels := [][]string{{"Title", "Group", "Cols"}, {"Artist", "Date", "Rows"}}
	values := [][]string{{sauceValue(s.Title), sauceValue(s.Group), cols}, {sauceValue(s.Author), sauceValue(date), rows}}
	for row := 0; row < 2; row++ {
		fmt.Fprintf(b, "\x1b[%d;2H\x1b[1;36;40m\xdb", row+3)
		if d.W < 60 {
			field(labels[row][0], values[row][0], inner, 6, 2)
		} else {
			for col := 0; col < 3; col++ {
				labelWidth, indent := len(labels[row][col]), 0
				if col == 0 {
					labelWidth, indent = 6, 2
				} else if col == 1 {
					labelWidth = 5
				}
				field(labels[row][col], values[row][col], widths[col], labelWidth, indent)
			}
		}
		b.WriteString("\x1b[1;36;40m\xdb")
	}
	fmt.Fprint(b, "\x1b[5;2H\x1b[1;36;40m")
	b.WriteString(strings.Repeat("\xdf", inner+2))
}

func (d *Door) viewerFooter(b *strings.Builder, c *art.Canvas, x, y, vh int) {
	w := d.W - 1
	progress := 100
	if c.Height > vh {
		progress = min(100, (y+vh)*100/c.Height)
	}
	vertical := fmt.Sprintf("\x1e\x1f%3d%%", progress)
	if w < 40 {
		vertical = fmt.Sprintf("%d%%", progress)
	}
	vx := w - len(vertical) - 1
	fmt.Fprintf(b, "\x1b[%d;1H%s%s", d.H, galleryBar, strings.Repeat(" ", w))
	helpLimit := vx - 1
	if c.Width > d.W {
		total := min(18, max(5, w/4))
		hx := vx - total - 2
		helpLimit = hx - 1
		track := total - 2
		thumb := max(1, track*d.W/c.Width)
		position := 0
		if c.Width > d.W {
			position = (track - thumb) * max(0, min(x, c.Width-d.W)) / (c.Width - d.W)
		}
		fmt.Fprintf(b, "\x1b[%d;%dH%s", d.H, hx+1, galleryBar)
		// CP437 double chevrons, shaded track, solid proportional thumb.
		b.WriteByte(0xae)
		for i := 0; i < track; i++ {
			if i >= position && i < position+thumb {
				b.WriteString("\x1b[1;36;40m")
				b.WriteByte(0xdb)
			} else {
				b.WriteString(galleryBar)
				b.WriteByte(0xb1)
			}
		}
		b.WriteString(galleryBar)
		b.WriteByte(0xaf)
	}
	// CP437 0x1e/0x1f are the up/down triangles used by the reference ANSI.
	if w >= 40 {
		fmt.Fprintf(b, "\x1b[%d;%dH%s", d.H, vx+1, galleryBar)
		b.WriteString("\x1e\x1f")
		// Position the percentage explicitly as well for terminal parsers that do
		// not advance on CP437 low graphics characters.
		fmt.Fprintf(b, "\x1b[%d;%dH%s%s", d.H, vx+3, galleryBar, vertical[2:])
	} else {
		fmt.Fprintf(b, "\x1b[%d;%dH%s%s", d.H, vx+1, galleryBar, vertical)
	}
	fmt.Fprintf(b, "\x1b[%d;1H%s", d.H, galleryBar)
	remaining := max(0, helpLimit)
	write := func(text, color string) {
		if len(text) > remaining {
			text = text[:remaining]
		}
		b.WriteString(color)
		b.WriteString(text)
		remaining -= len(text)
	}
	compact := helpLimit < 35
	shortcuts := []struct{ key, label string }{{"I", "SAUCE"}, {"H", "Header"}, {"?", "Help"}, {"ESC", "Back"}}
	for i, s := range shortcuts {
		if i == 0 {
			write(" ", galleryBar)
		} else {
			write("  ", galleryBar)
		}
		write(s.key, "\x1b[1;36;46m")
		if !compact {
			write("/", "\x1b[1;37;46m")
			write(s.label, galleryBar)
		}
	}
	write(strings.Repeat(" ", remaining), galleryBar)
}
