package door

import (
	"bytes"
	"fmt"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/robbiew/artvu-bbs/internal/art"
	"github.com/robbiew/artvu-bbs/internal/terminal"
)

func TestSaucePanelCenteredAndStyled(t *testing.T) {
	d := Door{W: 80, H: 25}
	c := &art.Canvas{Width: 160, Height: 416, Sauce: art.Sauce{Present: true, Title: "ICE", Author: "Mr.R0b070", Group: "Blocktronics", Date: "20220315", Width: 160, Height: 420, DataType: 1, FileType: 1, Flags: 3, Font: "IBM VGA"}}
	p := d.layoutSauce(c)
	raw := d.panelScreen("mrb-ice.ans", p, 0)
	v, e := art.Parse([]byte(raw), 80)
	if e != nil {
		t.Fatal(e)
	}
	if p.width != 68 || abs((d.W-1-p.width)-2*p.x) > 1 || abs((d.H-2-(p.page+2))-2*(p.y-2)) > 1 {
		t.Fatal("panel not centered")
	}
	if v.At(p.x, p.y-1).Ch != 0xc9 || v.At(p.x+p.width-1, p.y+p.page).Ch != 0xbc {
		t.Fatal("missing CP437 double border")
	}
	if !strings.Contains(raw, "SAUCE DETAILS") || !strings.Contains(raw, "mrb-ice.ans") || !strings.Contains(raw, "03/15/2022") {
		t.Fatal("missing title, filename or formatted date")
	}
	if !strings.Contains(raw, "160 x 420") || !strings.Contains(raw, "160 x 416") {
		t.Fatal("SAUCE and rendered extents must remain distinct")
	}
	if v.At(0, 24).Style.BG != 6 || v.At(4, 0).Style.BG != 7 {
		t.Fatal("header/footer do not match gallery")
	}
	var b bytes.Buffer
	_, e = terminal.Output(&b, true).Write([]byte(raw))
	if e != nil || !utf8.Valid(b.Bytes()) || !strings.Contains(b.String(), "╔") || !strings.Contains(b.String(), "╝") {
		t.Fatal("box not converted to UTF-8")
	}
}
func TestSaucePanelScrollingAndBounds(t *testing.T) {
	c := &art.Canvas{Width: 80, Height: 1, Sauce: art.Sauce{Present: true, Title: strings.Repeat("X", 35)}}
	for i := 0; i < 40; i++ {
		c.Sauce.Comments = append(c.Sauce.Comments, fmt.Sprintf("Comment %02d %s", i, strings.Repeat("word ", 11)))
	}
	for _, size := range [][2]int{{20, 8}, {40, 25}, {80, 25}, {132, 37}} {
		d := Door{W: size[0], H: size[1]}
		p := d.layoutSauce(c)
		if p.page >= len(p.lines) {
			t.Fatal("long comments should scroll")
		}
		for _, top := range []int{0, len(p.lines) - p.page} {
			raw := d.panelScreen("comments.ans", p, top)
			v, e := art.Parse([]byte(raw), d.W)
			if e != nil {
				t.Fatal(e)
			}
			if v.Width >= d.W || v.Height > d.H {
				t.Fatalf("panel overflow at %dx%d: %dx%d", d.W, d.H, v.Width, v.Height)
			}
			if !strings.Contains(raw, " / ") {
				t.Fatal("scroll range missing")
			}
		}
	}
}
func TestSaucePanelMissingAndUntrustedValues(t *testing.T) {
	d := Door{W: 80, H: 25}
	c := &art.Canvas{Width: 80, Height: 1}
	p := d.layoutSauce(c)
	raw := d.panelScreen("none.ans", p, 0)
	if !strings.Contains(raw, "Not recorded") {
		t.Fatal("missing record status")
	}
	for _, line := range p.lines {
		if line.label == "Title" && line.value != "-" {
			t.Fatal("missing fields need dash")
		}
	}
	c.Sauce = art.Sauce{Present: true, Title: "bad\x1b[2J", Comments: []string{"\x1b]52;payload\a"}}
	raw = d.panelScreen("bad\x1b[2J.ans", d.layoutSauce(c), 0)
	if strings.Count(raw, "\x1b[2J") != 1 || strings.Contains(raw, "\x1b]52") {
		t.Fatal("untrusted controls escaped")
	}
}
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
