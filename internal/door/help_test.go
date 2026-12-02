package door

import (
	"bytes"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/robbiew/artvu-bbs/internal/art"
	"github.com/robbiew/artvu-bbs/internal/terminal"
)

func TestContextualHelpPanels(t *testing.T) {
	for _, tc := range []struct {
		context        helpContext
		title, control string
	}{{helpGallery, "GALLERY HELP", "Left/Right"}, {helpContents, "PACK CONTENTS HELP", "COLS"}, {helpViewer, "VIEWER HELP", "Autoscroll"}} {
		d := Door{W: 80, H: 25}
		p := d.layoutHelp(tc.context)
		raw := d.panelScreen("", p, 0)
		if !strings.Contains(raw, tc.title) || !strings.Contains(raw, tc.control) {
			t.Fatalf("missing %s title/controls", tc.title)
		}
		if p.page != len(p.lines) {
			t.Fatalf("%s should fit at 80x25", tc.title)
		}
		c, e := art.Parse([]byte(raw), 80)
		if e != nil {
			t.Fatal(e)
		}
		if c.At(4, 0).Style.BG != 7 || c.At(0, 24).Style.BG != 6 || c.At(p.x, p.y-1).Ch != 0xc9 {
			t.Fatal("Help does not share gallery chrome and CP437 border")
		}
		if (d.H-2-p.page-2)-2*(p.y-2) > 1 {
			t.Fatal("Help panel not vertically centered")
		}
		var b bytes.Buffer
		_, e = terminal.Output(&b, true).Write([]byte(raw))
		if e != nil || !utf8.Valid(b.Bytes()) || !strings.Contains(b.String(), "╔") {
			t.Fatal("invalid UTF-8 Help output")
		}
	}
}
func TestHelpSmallTerminalsAndNoICE(t *testing.T) {
	for _, size := range [][2]int{{20, 8}, {40, 25}, {80, 25}, {132, 37}} {
		for _, context := range []helpContext{helpGallery, helpContents, helpViewer} {
			d := Door{W: size[0], H: size[1], NoICE: true}
			p := d.layoutHelp(context)
			for _, top := range []int{0, len(p.lines) - p.page} {
				raw := d.panelScreen("", p, top)
				c, e := art.Parse([]byte(raw), d.W)
				if e != nil {
					t.Fatal(e)
				}
				if c.Width >= d.W || c.Height > d.H {
					t.Fatalf("Help overflows %dx%d", d.W, d.H)
				}
			}
			if context == helpViewer {
				text := []string{}
				for _, line := range p.lines {
					text = append(text, line.value)
				}
				joined := strings.Join(text, " ")
				if !strings.Contains(joined, "--no-ice") {
					t.Fatal("Help must explain disabled iCE toggle")
				}
			}
		}
	}
}
