// Package terminal converts the rendered CP437 screen at the output boundary.
// Art parsing and viewport coordinates continue to operate on one-byte cells.
package terminal

import (
	"fmt"
	"io"
	"strings"
	"unicode/utf8"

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

type utf8Writer struct {
	dst     io.Writer
	pending []byte // remainder of an already-consumed CP437 cell's UTF-8 rune
}

func (w *utf8Writer) Write(p []byte) (int, error) {
	// A previous partial write may have split a Unicode character. Finish it
	// before accepting more source bytes, including when p is empty.
	if len(w.pending) > 0 {
		n, e := w.dst.Write(w.pending)
		if n < 0 || n > len(w.pending) {
			return 0, fmt.Errorf("invalid destination write count %d", n)
		}
		w.pending = w.pending[n:]
		if e == nil && len(w.pending) > 0 {
			e = io.ErrShortWrite
		}
		if e != nil {
			return 0, e
		}
	}
	if len(p) == 0 {
		return 0, nil
	}
	converted := make([]byte, 0, len(p)*2)
	ends := make([]int, len(p))
	for i, b := range p {
		// The source is known CP437, even when adjacent bytes form valid UTF-8.
		r := charmap.CodePage437.DecodeByte(b)
		switch b {
		case 0x1e:
			r = '▲'
		case 0x1f:
			r = '▼'
		}
		converted = utf8.AppendRune(converted, r)
		ends[i] = len(converted)
	}
	written, e := w.dst.Write(converted)
	if written < 0 || written > len(converted) {
		return 0, fmt.Errorf("invalid destination write count %d", written)
	}
	if written < len(converted) && e == nil {
		e = io.ErrShortWrite
	}
	if written == 0 {
		return 0, e
	}
	// A source cell is consumed as soon as any of its encoded bytes are sent.
	// Buffer only that cell's unfinished suffix; callers retry the remaining
	// source at p[consumed:] without duplicating output or splitting a rune.
	last := 0
	for ends[last] < written {
		last++
	}
	consumed := last + 1
	if written < ends[last] {
		w.pending = append(w.pending[:0], converted[written:ends[last]]...)
	}
	return consumed, e
}
