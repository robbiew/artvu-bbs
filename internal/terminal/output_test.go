package terminal

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"testing"
	"unicode/utf8"
)

func TestOutputMode(t *testing.T) {
	for _, tc := range []struct {
		request    string
		local      bool
		term, want string
	}{
		{"auto", true, "xterm-256color", "utf8"}, {"auto", true, "screen-256color", "utf8"},
		{"auto", true, "", "utf8"}, {"auto", true, "syncterm", "cp437"}, {"auto", true, "ansi", "cp437"},
		{"auto", true, "vt100", "cp437"}, {"auto", false, "xterm-256color", "cp437"},
		{"utf8", false, "ansi", "utf8"}, {"cp437", true, "xterm-256color", "cp437"},
	} {
		got, e := ResolveMode(tc.request, tc.local, tc.term)
		if e != nil || got != tc.want {
			t.Fatalf("%+v: %s %v", tc, got, e)
		}
	}
	if _, e := ResolveMode("bogus", true, ""); e == nil {
		t.Fatal("invalid mode accepted")
	}
}
func TestCP437ScreenConversion(t *testing.T) {
	for _, tc := range []struct{ name, input, want string }{
		{"chrome", "\xdb\xdc\xdf \xb1\xae\xaf", "█▄▀ ▒«»"},
		{"connectors", "\xc4\xbf\xb3\xc0\xd9\xda", "─┐│└┘┌"},
		{"ambiguous UTF8 pair", "\xc4\xbf", "─┐"},
		{"triangles", "\x1e\x1f100%", "▲▼100%"},
		{"accent", "caf\x82", "café"},
		{"ANSI and controls", "\x1b[1;36;46m\xdb\x1b[0m\r\n\t\b\a", "\x1b[1;36;46m█\x1b[0m\r\n\t\b\a"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var b bytes.Buffer
			w := Output(&b, true)
			for i := 0; i < len(tc.input); i++ {
				n, e := w.Write([]byte{tc.input[i]})
				if e != nil || n != 1 {
					t.Fatal(n, e)
				}
			}
			if b.String() != tc.want || !utf8.Valid(b.Bytes()) {
				t.Fatalf("got %q want %q", b.String(), tc.want)
			}
		})
	}
	var raw bytes.Buffer
	data := []byte("\x1b[31m\xdb\x1e\x1f")
	n, e := Output(&raw, false).Write(data)
	if e != nil || n != len(data) || !bytes.Equal(raw.Bytes(), data) {
		t.Fatal("CP437 mode changed output")
	}
}

type shortWriter struct{}

func (shortWriter) Write(p []byte) (int, error) { return len(p) / 2, nil }

type brokenWriter struct{}

func (brokenWriter) Write(p []byte) (int, error) { return 0, io.ErrClosedPipe }
func TestOutputErrors(t *testing.T) {
	for _, tc := range []struct {
		dst  io.Writer
		want error
	}{{shortWriter{}, io.ErrShortWrite}, {brokenWriter{}, io.ErrClosedPipe}} {
		if _, e := Output(tc.dst, true).Write([]byte("\xdb\xdb")); !errors.Is(e, tc.want) {
			t.Fatal(e)
		}
	}
}
func TestLargeFrame(t *testing.T) {
	var b bytes.Buffer
	src := strings.Repeat("\x1b[31m\xb1\xdb\xc4\xbf", 4000)
	n, e := Output(&b, true).Write([]byte(src))
	if e != nil || n != len(src) || strings.Count(b.String(), "▒█─┐") != 4000 {
		t.Fatal("large converted frame corrupted")
	}
}
