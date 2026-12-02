// Package art interprets untrusted CP437 ANSI into cells. Source escape
// sequences are never sent to the caller's terminal.
package art

import (
	"fmt"
	"strconv"
	"strings"
)

const MaxWidth = 1024
const MaxHeight = 20000
const MaxCells = 4000000
const MaxFileSize = 8 << 20

type Style struct {
	FG, BG               int
	Bold, Blink, Reverse bool
}

var Default = Style{FG: 7, BG: 0}

type Cell struct {
	Ch    byte
	Style Style
}
type Canvas struct {
	Rows          [][]Cell
	Width, Height int
	Sauce         Sauce
	cells         int
}

func (c *Canvas) At(x, y int) Cell {
	if y >= 0 && y < len(c.Rows) && x >= 0 && x < len(c.Rows[y]) {
		return c.Rows[y][x]
	}
	return Cell{' ', Default}
}
func (c *Canvas) put(x, y int, b byte, s Style) error {
	if x < 0 || y < 0 || x >= MaxWidth || y >= MaxHeight {
		return fmt.Errorf("art exceeds %dx%d canvas limit", MaxWidth, MaxHeight)
	}
	for len(c.Rows) <= y {
		c.Rows = append(c.Rows, nil)
	}
	row := c.Rows[y]
	if x >= len(row) {
		n := x + 1 - len(row)
		if c.cells+n > MaxCells {
			return fmt.Errorf("art exceeds %d cell limit", MaxCells)
		}
		c.cells += n
		for i := 0; i < n; i++ {
			row = append(row, Cell{' ', Default})
		}
		c.Rows[y] = row
	}
	row[x] = Cell{b, s}
	c.Width = max(c.Width, x+1)
	c.Height = max(c.Height, y+1)
	return nil
}
func Parse(data []byte, forceWidth int) (*Canvas, error) {
	if len(data) > MaxFileSize {
		return nil, fmt.Errorf("file exceeds 8 MiB")
	}
	s, body := ParseSauce(data)
	width := 80
	if s.Present && s.DataType == 1 && s.Width > 0 {
		width = s.Width
	}
	if forceWidth > 0 {
		width = forceWidth
	}
	if width < 1 || width > MaxWidth {
		return nil, fmt.Errorf("unsupported canvas width %d (maximum %d)", width, MaxWidth)
	}
	c := &Canvas{Sauce: s}
	x, y, sx, sy := 0, 0, 0, 0
	work := 0
	st := Default
	saved := Default
	wrap := func() {
		if x >= width {
			x = 0
			y++
		}
	}
	for i := 0; i < len(body); i++ {
		b := body[i]
		if b == 27 {
			if i+1 >= len(body) {
				break
			}
			i++
			intro := body[i]
			if intro == '[' {
				start := i + 1
				j := start
				for j < len(body) && j-start < 128 && !(body[j] >= 0x40 && body[j] <= 0x7e) {
					j++
				}
				if j >= len(body) {
					break
				}
				if j-start >= 128 {
					return nil, fmt.Errorf("oversized ANSI sequence")
				}
				i = j
				raw := string(body[start:j])
				if strings.HasPrefix(raw, "?") || strings.HasPrefix(raw, "=") {
					continue
				}
				p := strings.Split(raw, ";")
				vals := make([]int, len(p))
				for k, v := range p {
					n, e := strconv.Atoi(v)
					if v != "" && (e != nil || n < 0 || n > 1<<24) {
						return nil, fmt.Errorf("invalid ANSI parameter")
					}
					vals[k] = n
				}
				arg := func(k, def int) int {
					if k >= len(vals) || vals[k] == 0 {
						return def
					}
					return vals[k]
				}
				switch body[j] {
				case 'm':
					st = sgr(st, vals)
				case 'H', 'f':
					y = arg(0, 1) - 1
					x = arg(1, 1) - 1
				case 'A':
					y = max(0, y-arg(0, 1))
				case 'B':
					y += arg(0, 1)
				case 'C':
					x += arg(0, 1)
				case 'D':
					x = max(0, x-arg(0, 1))
				case 'E':
					y += arg(0, 1)
					x = 0
				case 'F':
					y = max(0, y-arg(0, 1))
					x = 0
				case 'G':
					x = arg(0, 1) - 1
				case 'd':
					y = arg(0, 1) - 1
				case 's':
					sx, sy, saved = x, y, st
				case 'u':
					x, y, st = sx, sy, saved
				case 'J', 'K':
					mode := vals[0]
					for ry, row := range c.Rows {
						for rx := range row {
							work++
							if work > 50000000 {
								return nil, fmt.Errorf("ANSI erase work limit exceeded")
							}
							erase := false
							if body[j] == 'J' {
								erase = mode == 2 || (mode == 0 && (ry > y || ry == y && rx >= x)) || (mode == 1 && (ry < y || ry == y && rx <= x))
							} else {
								erase = ry == y && (mode == 2 || mode == 0 && rx >= x || mode == 1 && rx <= x)
							}
							if erase {
								row[rx] = Cell{' ', st}
							}
						}
					}
				}
				if x >= MaxWidth || y >= MaxHeight {
					return nil, fmt.Errorf("ANSI cursor exceeds canvas limit")
				}
			} else if intro == ']' || intro == 'P' || intro == '_' || intro == '^' {
				// consume OSC/DCS/APC/PM, including embedded controls
				for i++; i < len(body); i++ {
					if body[i] == 7 {
						break
					}
					if body[i] == 27 && i+1 < len(body) && body[i+1] == '\\' {
						i++
						break
					}
				}
			} else if intro == '7' {
				sx, sy, saved = x, y, st
			} else if intro == '8' {
				x, y, st = sx, sy, saved
			} else if intro == '(' || intro == ')' {
				if i+1 < len(body) {
					i++
				}
			}
			continue
		}
		switch b {
		case '\r':
			x = 0
		case '\n':
			y++
			x = 0
		case '\t':
			wrap()
			end := min(width, ((x/8)+1)*8)
			for x < end {
				if err := c.put(x, y, ' ', st); err != nil {
					return nil, err
				}
				x++
			}
		case '\b':
			x = max(0, x-1)
		case 0, 7, 26, 127: // nonprinting controls
		default:
			if b < 32 {
				continue
			}
			wrap()
			if err := c.put(x, y, b, st); err != nil {
				return nil, err
			}
			x++
		}
	}
	c.Width = max(1, c.Width)
	c.Height = max(1, c.Height)
	return c, nil
}
func sgr(s Style, p []int) Style {
	for i := 0; i < len(p); i++ {
		n := p[i]
		switch {
		case n == 0:
			s = Default
		case n == 1:
			s.Bold = true
		case n == 22:
			s.Bold = false
		case n == 5 || n == 6:
			s.Blink = true
		case n == 25:
			s.Blink = false
		case n == 7:
			s.Reverse = true
		case n == 27:
			s.Reverse = false
		case n == 30 || n >= 31 && n <= 37:
			s.FG = n - 30
		case n >= 40 && n <= 47:
			s.BG = n - 40
		case n >= 90 && n <= 97:
			s.FG = n - 90 + 8
		case n >= 100 && n <= 107:
			s.BG = n - 100 + 8
		case n == 39:
			s.FG = 7
		case n == 49:
			s.BG = 0
		case n == 38 || n == 48:
			color := -1
			if i+2 < len(p) && p[i+1] == 5 {
				color = min(255, p[i+2])
				i += 2
			} else if i+4 < len(p) && p[i+1] == 2 {
				color = 1<<24 | min(255, p[i+2])<<16 | min(255, p[i+3])<<8 | min(255, p[i+4])
				i += 4
			}
			if color >= 0 {
				if n == 38 {
					s.FG = color
				} else {
					s.BG = color
				}
			}
		}
	}
	return s
}
func (s Style) ANSI(ice bool) string {
	fg, bg := s.FG, s.BG
	if s.Bold && fg < 8 {
		fg += 8
	}
	if ice && s.Blink && bg < 8 {
		bg += 8
	}
	if s.Reverse {
		fg, bg = bg, fg
	}
	color := func(n int, back bool) string {
		base := 30
		if back {
			base = 40
		}
		if n < 8 {
			return strconv.Itoa(base + n)
		}
		if n < 16 {
			return strconv.Itoa(base + 60 + n - 8)
		}
		if n < 1<<24 {
			return fmt.Sprintf("%d;5;%d", base+8, n)
		}
		return fmt.Sprintf("%d;2;%d;%d;%d", base+8, (n>>16)&255, (n>>8)&255, n&255)
	}
	// Blink is intentionally rendered statically; iCE uses the bright background.
	return "\x1b[0;" + color(fg, false) + ";" + color(bg, true) + "m"
}
