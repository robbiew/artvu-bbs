package door

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/robbiew/artvu-bbs/internal/art"
	"github.com/robbiew/artvu-bbs/internal/library"
	gd "github.com/robbiew/godoors"
)

func testBrowser(t *testing.T) *browser {
	t.Helper()
	root := t.TempDir()
	for _, dir := range []string{"1995/old", "2026/alpha", "2026/beta"} {
		p := filepath.Join(root, dir)
		if e := os.MkdirAll(p, 0755); e != nil {
			t.Fatal(e)
		}
		if e := os.WriteFile(filepath.Join(p, "file_id.diz"), []byte("test"), 0644); e != nil {
			t.Fatal(e)
		}
	}
	for _, name := range []string{"wide.ans", "notes.txt", "ignored.exe"} {
		if e := os.WriteFile(filepath.Join(root, "2026/alpha", name), []byte("test"), 0644); e != nil {
			t.Fatal(e)
		}
	}
	if e := os.WriteFile(filepath.Join(root, "2026/alpha/.fetch16c.json"), []byte(`{"groups":["Blocktronics"],"file_count":99}`), 0644); e != nil {
		t.Fatal(e)
	}
	l, e := library.Open(root)
	if e != nil {
		t.Fatal(e)
	}
	b, e := newBrowser(l)
	if e != nil {
		t.Fatal(e)
	}
	return b
}
func TestLinkedPanelsAndBack(t *testing.T) {
	b := testBrowser(t)
	if b.left.entry().Name != "2026" || len(b.right.entries) != 2 {
		t.Fatal("newest year not linked to its packs")
	}
	if e := b.move(gd.KeyDown, 10); e != nil {
		t.Fatal(e)
	}
	if b.left.entry().Name != "1995" || b.right.entry().Name != "old" {
		t.Fatal("changing year did not update packs")
	}
	if e := b.move(gd.KeyUp, 10); e != nil {
		t.Fatal(e)
	}
	if _, e := b.choose(); e != nil {
		t.Fatal(e)
	}
	if b.focus != 1 {
		t.Fatal("Enter on year did not focus packs")
	}
	if e := b.move(gd.KeyDown, 10); e != nil {
		t.Fatal(e)
	}
	if _, e := b.choose(); e != nil {
		t.Fatal(e)
	}
	if !b.contents || filepath.Base(b.path) != "beta" || len(b.left.entries) != 1 || len(b.right.entries) != 0 {
		t.Fatal("opening a pack must show only its contents")
	}
	v, e := b.choose()
	if e != nil || v == nil || v.Name != "file_id.diz" {
		t.Fatal("Enter on file did not open it")
	}
	if !b.back() || b.left.entry().Name != "2026" || b.right.entry().Name != "beta" || b.focus != 1 {
		t.Fatal("back lost year/pack selections")
	}
	if e := b.move(gd.KeyUp, 10); e != nil {
		t.Fatal(e)
	}
	if _, e := b.choose(); e != nil {
		t.Fatal(e)
	}
	if !b.contents || len(b.left.entries) != 3 {
		t.Fatal("alpha contents include sibling packs or unsupported files")
	}
	b.filter = "notes"
	if e := b.loadLeft(""); e != nil {
		t.Fatal(e)
	}
	if len(b.left.entries) != 1 || b.left.entry().Name != "notes.txt" {
		t.Fatal("contents filtering failed")
	}
	if e := b.refresh(); e != nil {
		t.Fatal(e)
	}
	if b.left.entry().Name != "notes.txt" {
		t.Fatal("contents refresh lost selection")
	}
	d := Door{W: 80, H: 25}
	frame := d.browserScreen(b, "")
	if strings.Contains(frame, "beta") || strings.Contains(frame, "PACKS") || !strings.Contains(frame, "FILENAME") {
		t.Fatal("contents screen displays pack navigation")
	}
	if e := b.move(gd.KeyLeft, 10); e != nil {
		t.Fatal(e)
	}
	if b.contents || b.right.entry().Name != "alpha" {
		t.Fatal("Left should return to pack selection")
	}

}
func TestBrowserCountsAndStyle(t *testing.T) {
	b := testBrowser(t)
	d := Door{W: 80, H: 25}
	s, e := art.Parse([]byte(d.browserScreen(b, "")), 80)
	if e != nil {
		t.Fatal(e)
	}
	row := func(y int) string {
		var b strings.Builder
		for x := 0; x < 79; x++ {
			b.WriteByte(s.At(x, y).Ch)
		}
		return b.String()
	}
	if !strings.Contains(row(0), "ArtVu Gallery v1.0") || !strings.Contains(row(2), "YEAR") || !strings.Contains(row(2), "PACKS") {
		t.Fatal("missing reference layout labels")
	}
	if !strings.Contains(row(3), "[Blocktronics] alpha") {
		t.Fatal("missing pack group from manifest")
	}
	if s.At(3, 3).Style.BG != 6 || s.At(23, 3).Style.BG != 0 {
		t.Fatal("only the active left column should have a cyan lightbar")
	}
	if b.summary(*b.left.entry()).Directories != 2 || b.summary(*b.right.entry()).Files != 3 {
		t.Fatal("counts included unsupported files or used archive manifest total")
	}
	for _, w := range []int{20, 40, 80, 132} {
		d.W = w
		c, e := art.Parse([]byte(d.browserScreen(b, "")), w)
		if e != nil {
			t.Fatal(e)
		}
		if c.Width >= w || c.Height > 25 {
			t.Fatalf("layout overflow at width %d: %dx%d", w, c.Width, c.Height)
		}
	}
}
func TestPanelPagingEmptyAndRefresh(t *testing.T) {
	b := testBrowser(t)
	if e := b.move(gd.KeyEnd, 1); e != nil {
		t.Fatal(e)
	}
	if b.left.top != 1 {
		t.Fatal("page did not follow selection")
	}
	if e := b.move(gd.KeyRight, 1); e != nil {
		t.Fatal(e)
	}
	b.filter = "missing"
	if e := b.loadRight(""); e != nil {
		t.Fatal(e)
	}
	if e := b.move(gd.KeyDown, 1); e != nil {
		t.Fatal(e)
	}
	if v, e := b.choose(); e != nil || v != nil {
		t.Fatal("empty panel opened entry")
	}
	b.filter = ""
	if e := b.refresh(); e != nil {
		t.Fatal(e)
	}
	if b.left.entry().Name != "1995" || b.right.entry().Name != "old" {
		t.Fatal("refresh lost selected year")
	}
	if e := b.move(gd.KeyHome, 1); e != nil {
		t.Fatal(e)
	}
	if b.right.selected != 0 {
		t.Fatal("Home did not select first entry")
	}
}

func TestFocusConnector(t *testing.T) {
	b := testBrowser(t)
	d := Door{W: 80, H: 25}
	screen := func() *art.Canvas {
		t.Helper()
		raw := d.browserScreen(b, "")
		if strings.Contains(raw, "<>") {
			t.Fatal("obsolete focus marker")
		}
		c, e := art.Parse([]byte(raw), 80)
		if e != nil {
			t.Fatal(e)
		}
		return c
	}
	check := func(c *art.Canvas, x, y int, ch byte) {
		t.Helper()
		if c.At(x, y).Ch != ch {
			t.Fatalf("connector (%d,%d): got %x want %x", x, y, c.At(x, y).Ch, ch)
		}
	}
	if e := b.move(gd.KeyRight, 21); e != nil {
		t.Fatal(e)
	}
	c := screen()
	if c.At(3, 3).Style.BG != 7 || c.At(3, 3).Style.FG != 0 || c.At(23, 3).Style.BG != 6 {
		t.Fatal("inactive parent must have a grey lightbar with black text; active child cyan")
	}
	for x := 20; x < 23; x++ {
		check(c, x, 3, 0xc4)
	}
	if e := b.move(gd.KeyDown, 21); e != nil {
		t.Fatal(e)
	}
	c = screen()
	check(c, 20, 3, 0xc4)
	check(c, 21, 3, 0xbf)
	check(c, 21, 4, 0xc0)
	check(c, 22, 4, 0xc4)
	if e := b.move(gd.KeyLeft, 21); e != nil {
		t.Fatal(e)
	}
	c = screen()
	if c.At(3, 3).Style.BG != 6 || c.At(23, 4).Style.BG != 0 {
		t.Fatal("returning left must restore only the left lightbar")
	}
	for y := 3; y <= 4; y++ {
		for x := 20; x < 23; x++ {
			check(c, x, y, ' ')
		}
	}
	if e := b.move(gd.KeyRight, 21); e != nil {
		t.Fatal(e)
	}
	c = screen()
	check(c, 21, 4, 0xc0)
	if c.At(23, 4).Style.BG != 6 {
		t.Fatal("right selection was not restored")
	}
	// A selected parent can appear below its child after scrolling the left panel.
	b.left.selected = 1
	b.right.selected = 0
	c = screen()
	check(c, 21, 4, 0xd9)
	check(c, 21, 3, 0xda)
	b.right.entries = nil
	c = screen()
	for x := 20; x < 23; x++ {
		check(c, x, 4, ' ')
	}
}

func TestContentsSauceWidthColumn(t *testing.T) {
	b := testBrowser(t)
	b.contents = true
	b.focus = 0
	b.left = panel{entries: []library.Entry{
		{Name: "wide.ans", Sauce: art.Sauce{Present: true, DataType: 1, Width: 132}},
		{Name: "plain.txt"},
		{Name: "zero.ans", Sauce: art.Sauce{Present: true, DataType: 1}},
		{Name: "folder", Dir: true},
	}}
	for _, width := range []int{20, 40, 80, 132} {
		d := Door{W: width, H: 25}
		c, e := art.Parse([]byte(d.browserScreen(b, "")), width)
		if e != nil {
			t.Fatal(e)
		}
		field := func(y int) string {
			var s strings.Builder
			for x := width - 6; x < width-1; x++ {
				s.WriteByte(c.At(x, y).Ch)
			}
			return strings.TrimSpace(s.String())
		}
		if field(2) != "COLS" || field(3) != "132" || field(4) != "-" || field(5) != "-" || field(6) != "-" {
			t.Fatalf("incorrect width fields at terminal width %d", width)
		}
		if c.Width >= width {
			t.Fatal("width column wraps the terminal")
		}
	}
}

func TestContentsMetadataSpaceAndMissingValues(t *testing.T) {
	b := testBrowser(t)
	b.contents = true
	b.left = panel{entries: []library.Entry{
		{Name: "avg-backstreetboys.ans", Sauce: art.Sauce{Present: true, Author: "ABCDEFGHIJKLMNOPQRST", Group: "abcdefghijklmnopqrst"}},
		{Name: "plain.txt"},
	}}
	d := Door{W: 80, H: 25}
	c, e := art.Parse([]byte(d.browserScreen(b, "")), 80)
	if e != nil {
		t.Fatal(e)
	}
	row := func(y int) string {
		var s strings.Builder
		for x := 0; x < 80; x++ {
			s.WriteByte(c.At(x, y).Ch)
		}
		return s.String()
	}
	if !strings.Contains(row(3), "avg-backstreetboys.ans") {
		t.Fatal("filename should fit without truncation")
	}
	if !strings.Contains(row(3), "ABCDEFGHIJKLMNOPQRST") || !strings.Contains(row(3), "abcdefghijklmnopqrst") {
		t.Fatal("SAUCE artist/group must fit their full 20-character fields")
	}
	if strings.Count(row(4), "-") != 3 {
		t.Fatal("missing artist, group, and columns must each show a dash")
	}
}
