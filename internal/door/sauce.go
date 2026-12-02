package door

import (
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/robbiew/artvu-bbs/internal/art"
	gd "github.com/robbiew/godoors"
)

type panelLine struct {
	label, value string
	heading      bool
	continuation bool
}
type infoPanel struct {
	lines             []panelLine
	x, y, width, page int
	content           int
	title             string
}

func wrapPanelText(text string, width int) []string {
	text = safe(sauceValue(text))
	var lines []string
	for len(text) > width {
		cut := strings.LastIndexByte(text[:width+1], ' ')
		if cut < width/2 {
			cut = width
		}
		lines = append(lines, text[:cut])
		text = strings.TrimLeft(text[cut:], " ")
	}
	return append(lines, text)
}
func (d *Door) layoutSauce(c *art.Canvas) infoPanel {
	p := infoPanel{width: min(68, d.W-4), title: "SAUCE DETAILS"}
	inner := p.width - 4
	add := func(label, value string) { addPanelField(&p, label, value) }

	s := c.Sauce
	present := "Not recorded"
	if s.Present {
		present = "Present"
	}
	add("Record", present)
	add("Title", s.Title)
	add("Artist", s.Author)
	add("Group", s.Group)
	date := s.Date
	if t, e := time.Parse("20060102", date); e == nil {
		date = t.Format("01/02/2006")
	}
	add("Date", date)
	dimensions, data, flags, font := "-", "-", "-", "-"
	if s.Present {
		dimensions = sauceNumber(s.Width) + " x " + sauceNumber(s.Height)
		data = fmt.Sprintf("%d / %d", s.DataType, s.FileType)
		ice := "off"
		if s.Flags&1 != 0 {
			ice = "on"
		}
		flags = fmt.Sprintf("%d (iCE colors %s)", s.Flags, ice)
		font = sauceValue(s.Font)
	}
	add("SAUCE size", dimensions)
	add("Canvas size", fmt.Sprintf("%d x %d", c.Width, c.Height))
	add("Data / File", data)
	add("Flags", flags)
	add("Font", font)
	p.lines = append(p.lines, panelLine{value: fmt.Sprintf("Comments (%d)", len(s.Comments)), heading: true})
	comments := s.Comments
	if len(comments) == 0 {
		comments = []string{"-"}
	}
	for _, comment := range comments {
		for _, s := range wrapPanelText(comment, inner) {
			p.lines = append(p.lines, panelLine{value: s})
		}
	}
	return d.centerPanel(p)
}

func (d *Door) centerPanel(p infoPanel) infoPanel {
	inner := p.width - 4
	for _, line := range p.lines {
		n := len(line.value)
		if line.label != "" {
			if inner < 36 {
				n = len(line.label) + 1
			} else {
				n += 13
			}
		} else if line.continuation {
			n += 13
		}
		p.content = max(p.content, n)
	}
	p.content = min(inner, p.content)
	p.page = min(len(p.lines), d.H-4)
	height := p.page + 2
	p.x = (d.W - 1 - p.width) / 2
	p.y = 2 + (d.H-2-height)/2 // body is between the banner and footer
	return p
}
func (d *Door) panelScreen(name string, p infoPanel, top int) string {
	top = max(0, min(top, max(0, len(p.lines)-p.page)))
	var b strings.Builder
	b.WriteString("\x1b[0;37;40m\x1b[2J")
	d.galleryBanner(&b, name)
	move := func(x, y int) { fmt.Fprintf(&b, "\x1b[%d;%dH", y, x+1) }
	border := func(y int, left, right byte, title string) {
		move(p.x, y)
		b.WriteString("\x1b[0;36;40m")
		b.WriteByte(left)
		for i := 0; i < p.width-2; i++ {
			b.WriteByte(0xcd)
		}
		b.WriteByte(right)
		if title != "" {
			title = fit(title, min(len(title), p.width-4))
			move(p.x+(p.width-len(title))/2, y)
			b.WriteString("\x1b[1;37;40m")
			b.WriteString(title)
		}
	}
	border(p.y, 0xc9, 0xbb, " "+p.title+" ")
	inner := p.width - 4
	for row := 0; row < p.page; row++ {
		y := p.y + row + 1
		move(p.x, y)
		b.WriteString("\x1b[0;36;40m")
		b.WriteByte(0xba)
		b.WriteString(strings.Repeat(" ", p.width-2))
		b.WriteByte(0xba)
		move(p.x+2+(inner-p.content)/2, y)
		line := p.lines[top+row]
		if line.heading {
			b.WriteString("\x1b[1;37;40m")
			b.WriteString(fit(line.value, p.content))
		} else if inner < 36 {
			if line.label != "" {
				b.WriteString("\x1b[1;36;40m")
				b.WriteString(fit(line.label+":", p.content))
			} else {
				color := "\x1b[0;37;40m"
				if line.value == "-" {
					color = galleryDim
				}
				b.WriteString(color)
				b.WriteString(fit(line.value, p.content))
			}
		} else if line.label != "" {
			b.WriteString("\x1b[1;36;40m")
			b.WriteString(fmt.Sprintf("%11s", line.label))
			b.WriteString("\x1b[1;37;40m: ")
			color := "\x1b[0;37;40m"
			if line.value == "-" {
				color = galleryDim
			}
			b.WriteString(color)
			b.WriteString(fit(line.value, p.content-13))
		} else {
			b.WriteString("\x1b[0;37;40m")
			if line.continuation {
				b.WriteString(strings.Repeat(" ", 13))
				b.WriteString(fit(line.value, p.content-13))
			} else {
				b.WriteString(fit(line.value, p.content))
			}
		}
	}
	status := ""
	if len(p.lines) > p.page {
		status = fmt.Sprintf(" %d-%d / %d ", top+1, top+p.page, len(p.lines))
	}
	border(p.y+p.page+1, 0xc8, 0xbc, status)
	shortcuts := []struct{ key, label string }{{"Arrows", "Scroll"}, {"PgUp/PgDn", "Page"}, {"Q/ESC", "Back"}}
	if d.W < 60 {
		shortcuts = []struct{ key, label string }{{"Q/ESC", "Back"}}
	}
	plain := []string{}
	for _, s := range shortcuts {
		plain = append(plain, s.key+"/"+s.label)
	}
	text := strings.Join(plain, "  ")
	margin := max(0, (d.W-1-len(text))/2)
	d.line(&b, d.H, "", galleryBar)
	move(margin, d.H)
	for i, s := range shortcuts {
		if i > 0 {
			b.WriteString(galleryBar + "  ")
		}
		for _, ch := range s.key {
			if ch == '/' {
				b.WriteString("\x1b[1;37;46m")
			} else {
				b.WriteString("\x1b[1;36;46m")
			}
			b.WriteRune(ch)
		}
		b.WriteString("\x1b[1;37;46m/" + galleryBar + s.label)
	}
	b.WriteString("\x1b[0;37;40m")
	return b.String()
}
func (d *Door) sauceDetails(name string, c *art.Canvas) error {
	return d.showPanel(name, d.layoutSauce(c))
}
func (d *Door) showPanel(name string, p infoPanel) error {
	top := 0
	for {
		if _, e := io.WriteString(d.out, d.panelScreen(name, p, top)); e != nil {
			return e
		}
		r, k, e := d.wait()
		if e != nil {
			return e
		}
		switch {
		case k == gd.KeyEsc || k == gd.KeyEnter || r == 'q' || r == 'Q':
			return nil
		case k == gd.KeyUp:
			top--
		case k == gd.KeyDown:
			top++
		case k == gd.KeyPageUp:
			top -= p.page
		case k == gd.KeyPageDown:
			top += p.page
		case k == gd.KeyHome:
			top = 0
		case k == gd.KeyEnd:
			top = len(p.lines) - p.page
		}
		top = max(0, min(top, max(0, len(p.lines)-p.page)))
	}
}

func addPanelField(p *infoPanel, label, value string) {
	inner := p.width - 4
	if inner < 36 {
		p.lines = append(p.lines, panelLine{label: label})
		for _, s := range wrapPanelText(value, inner) {
			p.lines = append(p.lines, panelLine{value: s})
		}
	} else {
		for i, s := range wrapPanelText(value, inner-13) {
			l := ""
			if i == 0 {
				l = label
			}
			p.lines = append(p.lines, panelLine{label: l, value: s, continuation: i > 0})
		}
	}
}
