package door

import (
	"context"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"

	"github.com/robbiew/artvu-bbs/internal/art"
	"github.com/robbiew/artvu-bbs/internal/library"
	"github.com/robbiew/artvu-bbs/internal/terminal"
	gd "github.com/robbiew/godoors"
)

type Door struct {
	Lib      *library.Library
	Config   Config
	W, H     int
	Deadline time.Time
	Idle     time.Duration
	NoICE    bool
	UTF8     bool
	last     time.Time
	ctx      context.Context
	out      io.Writer
}

func (d *Door) Run(ctx context.Context) error {
	d.ctx = ctx
	d.out = terminal.Output(gd.Output(), d.UTF8)
	d.last = time.Now()
	d.W = max(20, min(300, d.W))
	d.H = max(8, min(120, d.H))
	if e := gd.OpenInput(); e != nil {
		return e
	}
	defer gd.CloseInput()
	defer fmt.Fprint(d.out, "\x1b[0m\x1b[?7h\x1b[?25h\x1b[2J\x1b[H")
	if _, e := fmt.Fprint(d.out, "\x1b[?25l\x1b[?7l"); e != nil {
		return e
	}
	return d.browse()
}
func safe(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 32 && r < 127 {
			b.WriteByte(byte(r))
		} else {
			b.WriteByte('?')
		}
	}
	return b.String()
}
func fit(s string, n int) string {
	s = safe(s)
	if len(s) > n {
		return s[:n]
	}
	return s + strings.Repeat(" ", n-len(s))
}
func (d *Door) line(b *strings.Builder, row int, text, color string) {
	fmt.Fprintf(b, "\x1b[%d;1H%s%s", row, color, fit(text, d.W-1))
}
func (d *Door) send(b *strings.Builder) error { _, e := io.WriteString(d.out, b.String()); return e }
func (d *Door) key() (rune, gd.Key, error) {
	if e := d.ctx.Err(); e != nil {
		return 0, 0, e
	}
	now := time.Now()
	if !d.Deadline.IsZero() && !now.Before(d.Deadline) {
		return 0, 0, fmt.Errorf("BBS time limit reached")
	}
	if d.Idle > 0 && now.Sub(d.last) >= d.Idle {
		return 0, 0, fmt.Errorf("idle timeout")
	}
	r, k, e := gd.ReadKeyTimeout(100 * time.Millisecond)
	if e == nil {
		d.last = time.Now()
	}
	return r, k, e
}
func (d *Door) wait() (rune, gd.Key, error) {
	for {
		r, k, e := d.key()
		if errors.Is(e, gd.ErrInputTimeout) {
			continue
		}
		return r, k, e
	}
}

const blue = "\x1b[0;97;44m"
const normal = "\x1b[0;37;40m"

func (d *Door) prompt(value string) (string, error) {
	for {
		var b strings.Builder
		d.line(&b, d.H, "Filter: "+value+"_ (Enter apply / Esc cancel)", blue)
		if e := d.send(&b); e != nil {
			return "", e
		}
		r, k, e := d.wait()
		if e != nil {
			return "", e
		}
		if k == gd.KeyEsc {
			return "", nil
		}
		if k == gd.KeyEnter {
			return value, nil
		}
		if r == 8 || r == 127 {
			if len(value) > 0 {
				value = value[:len(value)-1]
			}
		} else if r >= 32 && r < 127 && len(value) < 80 {
			value += string(r)
		}
	}
}
func (d *Door) info(lines []string) error {
	top := 0
	for {
		var b strings.Builder
		b.WriteString("\x1b[2J")
		d.line(&b, 1, "ArtVu / Information", blue)
		for y := 0; y < d.H-2; y++ {
			s := ""
			if top+y < len(lines) {
				s = lines[top+y]
			}
			d.line(&b, y+2, s, normal)
		}
		d.line(&b, d.H, "Up/Down PgUp/PgDn: scroll  Q/Esc/Enter: back", blue)
		if e := d.send(&b); e != nil {
			return e
		}
		r, k, e := d.wait()
		if e != nil {
			return e
		}
		switch {
		case k == gd.KeyEsc || k == gd.KeyEnter || r == 'q' || r == 'Q':
			return nil
		case k == gd.KeyDown:
			top++
		case k == gd.KeyUp:
			top--
		case k == gd.KeyPageDown:
			top += d.H - 2
		case k == gd.KeyPageUp:
			top -= d.H - 2
		}
		top = max(0, min(top, max(0, len(lines)-(d.H-2))))
	}
}
func metadata(c *art.Canvas) []string {
	s := c.Sauce
	out := []string{fmt.Sprintf("Rendered canvas: %d x %d", c.Width, c.Height)}
	if !s.Present {
		return append(out, "No SAUCE record")
	}
	out = append(out, "Title: "+sauceValue(s.Title), "Author: "+sauceValue(s.Author), "Group: "+sauceValue(s.Group), "Date: "+sauceValue(s.Date), fmt.Sprintf("SAUCE dimensions: %s x %s", sauceNumber(s.Width), sauceNumber(s.Height)), fmt.Sprintf("Data type: %d | File type: %d | Flags: %d", s.DataType, s.FileType, s.Flags), fmt.Sprintf("iCE colors: %t", s.Flags&1 != 0), "Font: "+sauceValue(s.Font), "Comments:")
	if len(s.Comments) == 0 {
		return append(out, "-")
	}
	for _, comment := range s.Comments {
		out = append(out, sauceValue(comment))
	}
	return out
}
func (d *Door) view(name string, data []byte) error {
	c, e := art.Parse(data, 0)
	if e != nil {
		return d.info([]string{"Cannot render " + name, e.Error()})
	}
	x, y := 0, 0
	header := true
	auto := false
	delay := 150 * time.Millisecond
	next := time.Now()
	dirty := true
	ice := c.Sauce.Flags&1 != 0 && !d.NoICE
	for {
		hrows := 0
		if header {
			hrows = min(5, d.H-2)
		}
		vh := d.H - 1 - hrows
		vw := d.W
		x = max(0, min(x, max(0, c.Width-vw)))
		y = max(0, min(y, max(0, c.Height-vh)))
		if dirty {
			if _, e := io.WriteString(d.out, d.viewerScreen(c, name, x, y, hrows, ice)); e != nil {
				return e
			}
			dirty = false
		}
		r, k, e := d.key()
		if errors.Is(e, gd.ErrInputTimeout) {
			if auto && !time.Now().Before(next) {
				if y < c.Height-vh {
					y++
					dirty = true
				} else {
					auto = false
				}
				next = time.Now().Add(delay)
			}
			continue
		}
		if e != nil {
			return e
		}
		dirty = true
		switch {
		case k == gd.KeyEsc || r == 'q' || r == 'Q':
			return nil
		case k == gd.KeyUp:
			y--
		case k == gd.KeyDown:
			y++
		case k == gd.KeyLeft:
			x--
		case k == gd.KeyRight:
			x++
		case k == gd.KeyPageUp:
			y -= vh
		case k == gd.KeyPageDown:
			y += vh
		case k == gd.KeyHome:
			x, y = 0, 0
		case k == gd.KeyEnd:
			y = c.Height - vh
		case r == '[':
			x = 0
		case r == ']':
			x = c.Width - vw
		case r == 'h' || r == 'H':
			header = !header
		case r == ' ':
			auto = !auto
			next = time.Now().Add(delay)
		case r == '+':
			delay = min(time.Second*2, delay+25*time.Millisecond)
		case r == '-':
			delay = max(25*time.Millisecond, delay-25*time.Millisecond)
		case r == 'c' || r == 'C':
			if !d.NoICE {
				ice = !ice
			}
		case r == '8' || r == '3' || r == '6':
			w := 80
			if r == '3' {
				w = 132
			}
			if r == '6' {
				w = 160
			}
			v, err := art.Parse(data, w)
			if err == nil {
				c = v
				x, y = 0, 0
			} else {
				if e := d.info([]string{err.Error()}); e != nil {
					return e
				}
			}
		case r == 'i' || r == 'I':
			auto = false
			if e := d.sauceDetails(name, c); e != nil {
				return e
			}
		case r == '?':
			auto = false
			if e := d.info([]string{"ArtVu ANSI viewer", "Arrows: pan horizontally and vertically", "PgUp/PgDn: vertical page; Home: origin; End: bottom", "[ / ]: far left / right", "Space: toggle automatic vertical scrolling; +/-: slower / faster", "H: hide/show all five header rows; I: full SAUCE and comments", "8 / 3 / 6: re-render at 80 / 132 / 160 columns", "C: toggle iCE (unless --no-ice); Esc / Q: file list", "Art control codes are interpreted locally, never replayed.", "Raster, RIP, XBin, animation, music, and executable files unsupported."}); e != nil {
				return e
			}
		}
	}
}

func sauceValue(s string) string {
	s = strings.TrimSpace(strings.Trim(s, "\x00"))
	if s == "" || s == "00000000" {
		return "-"
	}
	return s
}
func sauceNumber(n int) string {
	if n <= 0 {
		return "-"
	}
	return fmt.Sprint(n)
}
