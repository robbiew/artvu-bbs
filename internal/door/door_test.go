package door

import (
	"strings"
	"testing"

	"github.com/robbiew/artvu-bbs/internal/art"
)

func TestHeaderEscapesAndBounds(t *testing.T) {
	d := Door{W: 80, H: 25, Config: Config{BrowserTitle: "bad\x1b[2J"}}
	c := &art.Canvas{Width: 160, Height: 200, Sauce: art.Sauce{Title: "bad\x1b[2J", Author: "artist"}}
	raw := d.viewerScreen(c, "bad\x1b[2J.ans", 0, 0, 5, false)
	if strings.Count(raw, "\x1b[2J") != 1 {
		t.Fatal("untrusted header control escaped sanitization")
	}
}

func TestViewerChromeAndBackground(t *testing.T) {
	cfg, e := LoadConfig("")
	if e != nil {
		t.Fatal(e)
	}
	d := Door{W: 80, H: 25, Config: cfg}
	c, e := art.Parse([]byte("\x1b[44mART"), 80)
	if e != nil {
		t.Fatal(e)
	}
	c.Sauce = art.Sauce{Title: "Test", Author: "Artist"}
	for _, headers := range []int{5, 0} {
		// Simulate entering/redrawing the viewer after a blue-background screen.
		raw := "\x1b[44m" + strings.Repeat(strings.Repeat(" ", 80)+"\r\n", 25) + d.viewerScreen(c, "test.ans", 0, 0, headers, false)
		screen, e := art.Parse([]byte(raw), 80)
		if e != nil {
			t.Fatal(e)
		}
		if screen.At(0, headers).Ch != 'A' {
			t.Fatal("art does not begin directly below metadata")
		}
		if headers == 5 && (screen.At(4, 0).Ch != 'A' || screen.At(2, 2).Style.BG != 6) {
			t.Fatal("missing gallery banner or cyan metadata panel")
		}
		for y := 0; y < 25; y++ {
			if screen.At(79, y).Style.BG != 0 {
				t.Fatalf("background bleeds into column 80 at row %d", y+1)
			}
		}
		if screen.At(0, 24).Style.BG != 6 || screen.At(0, 24).Style.FG != 0 {
			t.Fatal("footer must match cyan gallery footer")
		}
		if screen.At(0, 24).Ch != ' ' {
			t.Fatal("footer should have a left margin")
		}
	}
}

func TestNoICEOverride(t *testing.T) {
	cfg, e := LoadConfig("")
	if e != nil {
		t.Fatal(e)
	}
	c, e := art.Parse([]byte("\x1b[5;44mA"), 80)
	if e != nil {
		t.Fatal(e)
	}
	for _, disabled := range []bool{false, true} {
		d := Door{W: 80, H: 25, Config: cfg, NoICE: disabled}
		screen, e := art.Parse([]byte(d.viewerScreen(c, "ice.ans", 0, 0, 5, true)), 80)
		if e != nil {
			t.Fatal(e)
		}
		want := 12
		if disabled {
			want = 4
		}
		if screen.At(0, 5).Style.BG != want {
			t.Fatalf("NoICE=%t: background=%d, want %d", disabled, screen.At(0, 5).Style.BG, want)
		}
	}
}

func TestRedesignedViewerScrollIndicators(t *testing.T) {
	cfg, e := LoadConfig("")
	if e != nil {
		t.Fatal(e)
	}
	c, e := art.Parse([]byte("ART"), 80)
	if e != nil {
		t.Fatal(e)
	}
	c.Width = 132
	c.Height = 97
	c.Sauce = art.Sauce{Present: true, DataType: 1, Title: "Calendar 2022 Cover", Author: "tainted whazzit k1", Group: "Blocktronics", Date: "20220107", Width: 132, Height: 97}
	d := Door{W: 80, H: 25, Config: cfg}
	screen := func(x, h int) *art.Canvas {
		t.Helper()
		v, e := art.Parse([]byte(d.viewerScreen(c, "02_2022.ans", x, 0, h, false)), d.W)
		if e != nil {
			t.Fatal(e)
		}
		return v
	}
	v := screen(0, 5)
	row := func(c *art.Canvas, y int) string {
		var s strings.Builder
		for x := 0; x < 80; x++ {
			s.WriteByte(c.At(x, y).Ch)
		}
		return s.String()
	}
	for _, text := range []string{"ArtVu Gallery", "02_2022.ans"} {
		if !strings.Contains(row(v, 0), text) {
			t.Fatal("missing banner field", text)
		}
	}
	if !strings.Contains(row(v, 2), "132") || !strings.Contains(row(v, 3), "01/07/2022") || !strings.Contains(row(v, 3), "97") {
		t.Fatal("metadata does not match design")
	}
	if v.At(52, 24).Ch != 0xae || v.At(53, 24).Ch != 0xdb || v.At(69, 24).Ch != 0xaf {
		t.Fatal("missing horizontal bar or initial thumb")
	}
	v = screen(52, 5)
	if v.At(53, 24).Ch != 0xb1 || v.At(68, 24).Ch != 0xdb {
		t.Fatal("thumb does not reach right edge")
	}
	c.Width = 80
	v = screen(0, 5)
	if strings.ContainsRune(row(v, 24), rune(0xae)) {
		t.Fatal("80-column art must fit an 80-column terminal without horizontal scrolling")
	}
	v = screen(0, 0)
	if v.At(0, 0).Ch != 'A' || strings.Contains(row(v, 0), "ArtVu") {
		t.Fatal("H must hide the entire header")
	}
	for _, w := range []int{20, 40, 80, 132} {
		d.W = w
		v = screen(0, 5)
		if v.Width > w || v.Height > 25 {
			t.Fatalf("viewer overflows %d-column terminal", w)
		}
	}
}

func TestMissingSauceFields(t *testing.T) {
	c := &art.Canvas{Width: 80, Height: 25, Sauce: art.Sauce{Present: true, DataType: 1, Date: "00000000", Author: "   "}}
	text := strings.Join(metadata(c), "\n")
	for _, want := range []string{"Title: -", "Author: -", "Group: -", "Date: -", "SAUCE dimensions: - x -", "Font: -", "Comments:\n-"} {
		if !strings.Contains(text, want) {
			t.Fatal("missing placeholder:", want)
		}
	}
	d := Door{W: 80, H: 25}
	screen, e := art.Parse([]byte(d.viewerScreen(c, "plain.ans", 0, 0, 5, false)), 80)
	if e != nil {
		t.Fatal(e)
	}
	for _, row := range []int{2, 3} {
		count := 0
		for x := 0; x < 79; x++ {
			if screen.At(x, row).Ch == '-' {
				count++
			}
		}
		if count != 3 {
			t.Fatalf("metadata row %d should have three missing-field dashes", row)
		}
	}
}

func TestViewerAlignmentAndFooterColors(t *testing.T) {
	d := Door{W: 80, H: 25}
	c := &art.Canvas{Width: 80, Height: 97, Sauce: art.Sauce{Present: true, DataType: 1, Title: "Calendar 2022 Cover", Author: "tainted whazzit k1", Group: "Blocktronics", Date: "20220107", Width: 80, Height: 97}}
	raw := d.viewerScreen(c, "00_2022.ans", 0, 0, 5, false)
	v, e := art.Parse([]byte(raw), 80)
	if e != nil {
		t.Fatal(e)
	}
	if v.At(75, 0).Ch != ' ' || v.At(76, 0).Ch != 0xdb || v.At(74, 0).Ch != 's' {
		t.Fatal("filename must have exactly one blank column before white block")
	}
	row := func(y int) string {
		var s strings.Builder
		for x := 0; x < 79; x++ {
			s.WriteByte(v.At(x, y).Ch)
		}
		return s.String()
	}
	title, artist := row(2), row(3)
	if strings.Index(title, ":") != strings.Index(artist, ":") {
		t.Fatal("Title/Artist colons must align")
	}
	if !strings.Contains(title, "   Title: Calendar") || !strings.Contains(artist, "  Artist: tainted") {
		t.Fatal("missing metadata inset")
	}
	if strings.Index(title, "Group:")+5 != strings.Index(artist, "Date:")+4 {
		t.Fatal("Group/Date colons must align")
	}
	footer := row(24)
	for x, ch := range []byte(footer) {
		if ch == '/' {
			s := v.At(x, 24).Style
			if s.FG != 7 || !s.Bold {
				t.Fatal("footer slashes must be white")
			}
		}
	}
	esc := strings.Index(footer, "ESC/")
	if esc < 0 {
		t.Fatal("missing ESC shortcut")
	}
	for x := esc; x < esc+3; x++ {
		s := v.At(x, 24).Style
		if s.FG != 6 || !s.Bold {
			t.Fatal("entire ESC shortcut must be bright cyan")
		}
	}
	if !strings.Contains(raw, "\x1e\x1f") || strings.Contains(raw, "^v") {
		t.Fatal("vertical indicator must use reference CP437 triangle bytes")
	}
}
