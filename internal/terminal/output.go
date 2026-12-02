// Package terminal converts the rendered CP437 screen at the output boundary.
// Art parsing and viewport coordinates continue to operate on one-byte cells.
package terminal

import (
	"fmt"
	"io"
	"strings"

	"golang.org/x/text/encoding/charmap"
)

// ResolveMode mirrors ViSiON/3's explicit modes and conservative retro-terminal
// handling. A BBS session must never infer its caller's encoding from host TERM.
func ResolveMode(request string, local bool, termType string) (string, error) {
	switch strings.ToLower(strings.TrimSpace(request)) {
	case "utf8", "utf-8":
		return "utf8", nil
	case "cp437":
		return "cp437", nil
	case "auto":
		if !local {
			return "cp437", nil
		}
		t := strings.ToLower(strings.TrimSpace(termType))
		switch t {
		case "ansi", "ansi-bbs", "scoansi", "ansi-256color-rgb", "syncterm", "sync", "magiterm", "netrunner":
			return "cp437", nil
		}
		if strings.HasPrefix(t, "vt100") {
			return "cp437", nil
		}
		return "utf8", nil
	default:
		return "", fmt.Errorf("invalid output mode %q: use auto, utf8, or cp437", request)
	}
}

// Output leaves BBS bytes untouched unless UTF-8 was selected explicitly or by
// local-mode detection. Every drawing path, including chrome, uses this writer.
func Output(dst io.Writer, utf8 bool) io.Writer {
	if !utf8 {
		return dst
	}
	return &utf8Writer{dst: dst}
}

type utf8Writer struct{ dst io.Writer }

var controlGlyphs = strings.NewReplacer("\x1e", "▲", "\x1f", "▼")

func (w *utf8Writer) Write(p []byte) (int, error) {
	// Never guess that a CP437 byte pair is UTF-8: box drawing can form valid
	// UTF-8 by coincidence. The renderer's input encoding is known to be CP437.
	converted, e := charmap.CodePage437.NewDecoder().Bytes(p)
	if e != nil {
		return 0, e
	}
	// The codec preserves low controls, but these are intentional screen glyphs.
	text := controlGlyphs.Replace(string(converted))
	n, e := io.WriteString(w.dst, text)
	if e == nil && n != len(text) {
		e = io.ErrShortWrite
	}
	if e != nil {
		return 0, e
	}
	return len(p), nil
}
