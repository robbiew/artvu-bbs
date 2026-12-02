package art

import (
	"encoding/binary"
	"strings"
	"testing"
)

func TestCursorAndColorSurvivePanning(t *testing.T) {
	c, e := Parse([]byte("\x1b[31mABC\x1b[2;130HZ"), 160)
	if e != nil {
		t.Fatal(e)
	}
	if c.At(129, 1).Ch != 'Z' || c.At(129, 1).Style.FG != 1 || c.Width != 130 {
		t.Fatalf("incorrect positioned cell: %+v", c.At(129, 1))
	}
	if c.At(128, 1).Ch != ' ' {
		t.Fatal("cursor gap not blank")
	}
}
func TestWrapAndCRLF(t *testing.T) {
	for _, in := range []string{"ABCD\r\nE", "ABCDE"} {
		c, e := Parse([]byte(in), 4)
		if e != nil {
			t.Fatal(e)
		}
		if c.At(0, 1).Ch != 'E' || c.Height != 2 {
			t.Fatalf("wrap/CRLF: %+v", c)
		}
	}
}
func TestEraseAndRestore(t *testing.T) {
	c, e := Parse([]byte("ABC\x1b[s\x1b[1;1H\x1b[2K\x1b[uZ"), 80)
	if e != nil {
		t.Fatal(e)
	}
	if c.At(0, 0).Ch != ' ' || c.At(3, 0).Ch != 'Z' {
		t.Fatal("erase/restore failed")
	}
}
func TestSauceComments(t *testing.T) {
	r := make([]byte, 128)
	copy(r, "SAUCE00")
	copy(r[7:42], "A title")
	r[94] = 1
	r[95] = 1
	binary.LittleEndian.PutUint16(r[96:98], 160)
	r[104] = 1
	r[105] = 1
	data := []byte("ART\x1aCOMNT" + strings.Repeat("C", 64))
	data = append(data, r...)
	s, b := ParseSauce(data)
	if string(b) != "ART" || s.Title != "A title" || s.Width != 160 || len(s.Comments) != 1 || s.Flags != 1 {
		t.Fatalf("bad SAUCE: %+v %q", s, b)
	}
	c, e := Parse(data, 0)
	if e != nil || c.Sauce.Width != 160 {
		t.Fatal(e)
	}
}
func TestUntrustedControlsAndLimits(t *testing.T) {
	c, e := Parse([]byte("A\x1b]52;c;evil\aB\x1bPpayload\x1b\\C"), 80)
	if e != nil {
		t.Fatal(e)
	}
	if c.Width != 3 || c.At(1, 0).Ch != 'B' || c.At(2, 0).Ch != 'C' {
		t.Fatalf("control payload leaked: %+v", c)
	}
	for _, s := range []string{"\x1b[999999;1HX", "\x1b[1;999999HX"} {
		if _, e := Parse([]byte(s), 80); e == nil {
			t.Fatal("unbounded cursor accepted")
		}
	}
	if _, e := Parse(make([]byte, MaxFileSize+1), 80); e == nil {
		t.Fatal("oversize accepted")
	}
}
func TestICEAndExtendedColors(t *testing.T) {
	c, e := Parse([]byte("\x1b[5;44mA\x1b[38;2;1;2;3mB"), 80)
	if e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(c.At(0, 0).Style.ANSI(true), "104") {
		t.Fatal("missing bright background")
	}
	if !strings.Contains(c.At(1, 0).Style.ANSI(false), "38;2;1;2;3") {
		t.Fatal("missing truecolor")
	}
}
