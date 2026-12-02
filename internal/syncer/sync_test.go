package syncer

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestMain(m *testing.M) {
	if os.Getenv("ARTVU_FETCH_HELPER") == "1" && len(os.Args) > 1 && os.Args[1] == "--years" {
		if e := os.WriteFile(os.Getenv("ARTVU_ARGS"), []byte(strings.Join(os.Args[1:], "\n")), 0600); e != nil {
			os.Exit(2)
		}
		os.Exit(0)
	}
	os.Exit(m.Run())
}
func TestFetchInvocationAndLock(t *testing.T) {
	dir := t.TempDir()
	args := filepath.Join(dir, "args")
	t.Setenv("ARTVU_FETCH_HELPER", "1")
	t.Setenv("ARTVU_ARGS", args)
	exe, e := os.Executable()
	if e != nil {
		t.Fatal(e)
	}
	c := Config{Root: filepath.Join(dir, "art with spaces"), Binary: exe, Years: 2, Timeout: time.Second * 10, Interval: time.Hour}
	if e = c.Run(context.Background(), io.Discard, false); e != nil {
		t.Fatal(e)
	}
	b, e := os.ReadFile(args)
	if e != nil {
		t.Fatal(e)
	}
	canonical, err := filepath.EvalSymlinks(c.Root)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "--years\n2\n--art-only\n--path\n"+canonical {
		t.Fatalf("incorrect argv: %q", b)
	}
	lock := filepath.Join(c.Root, ".artvu-sync.lock")
	if e = os.Mkdir(lock, 0700); e != nil {
		t.Fatal(e)
	}
	if e = c.Run(context.Background(), io.Discard, false); e == nil {
		t.Fatal("concurrent sync allowed")
	}
}
