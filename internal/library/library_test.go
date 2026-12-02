package library

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBrowseAndContainment(t *testing.T) {
	root := t.TempDir()
	pack := filepath.Join(root, "2026", "pack")
	if e := os.MkdirAll(pack, 0755); e != nil {
		t.Fatal(e)
	}
	for _, name := range []string{"file_id.diz", "ART.ANS", "notes.txt", "virus.exe", ".fetch16c.json"} {
		if e := os.WriteFile(filepath.Join(pack, name), []byte("text"), 0644); e != nil {
			t.Fatal(e)
		}
	}
	l, e := Open(root)
	if e != nil {
		t.Fatal(e)
	}
	list, e := l.List(pack, "")
	if e != nil || len(list) != 3 {
		t.Fatalf("files: %+v %v", list, e)
	}
	list, e = l.List(pack, "diz")
	if e != nil || len(list) != 1 {
		t.Fatal(list, e)
	}
	outside := t.TempDir()
	if _, e = l.List(outside, ""); e == nil {
		t.Fatal("outside directory accepted")
	}
	if e = os.Symlink(outside, filepath.Join(pack, "escape")); e == nil {
		list, e = l.List(pack, "")
		if e != nil || len(list) != 3 {
			t.Fatal("symlink listed")
		}
		if _, e = l.Read(filepath.Join(pack, "escape", "secret.txt")); e == nil {
			t.Fatal("symlink escaped root")
		}
	}
}
func TestMetadataFilter(t *testing.T) {
	root := t.TempDir()
	b := make([]byte, 128)
	copy(b, "SAUCE00")
	copy(b[42:], "Tetamus")
	copy(b[62:], "Blocktronics")
	if e := os.WriteFile(filepath.Join(root, "test.ans"), b, 0644); e != nil {
		t.Fatal(e)
	}
	l, e := Open(root)
	if e != nil {
		t.Fatal(e)
	}
	for _, q := range []string{"tetamus", "BLOCKTRONICS"} {
		list, e := l.List(root, q)
		if e != nil || len(list) != 1 {
			t.Fatalf("filter %s: %+v %v", q, list, e)
		}
	}
}
