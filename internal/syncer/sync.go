// Package syncer delegates archive discovery and extraction to fetch16c.
package syncer

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"time"
)

type Config struct {
	Root, Binary      string
	Years             int
	Interval, Timeout time.Duration
}

func (c Config) Run(ctx context.Context, log io.Writer, watch bool) error {
	if c.Years < 1 || c.Years > 200 || c.Timeout <= 0 || c.Interval <= 0 {
		return fmt.Errorf("years must be 1..200; timeout and interval must be positive")
	}
	root, e := filepath.Abs(c.Root)
	if e != nil {
		return e
	}
	if e = os.MkdirAll(root, 0755); e != nil {
		return e
	}
	root, e = filepath.EvalSymlinks(root)
	if e != nil {
		return e
	}
	lock := filepath.Join(root, ".artvu-sync.lock")
	if e = os.Mkdir(lock, 0700); e != nil {
		return fmt.Errorf("acquire sync lock (another updater may be running): %w", e)
	}
	defer os.Remove(lock)
	for {
		runCtx, cancel := context.WithTimeout(ctx, c.Timeout)
		cmd := exec.CommandContext(runCtx, c.Binary, "--years", strconv.Itoa(c.Years), "--art-only", "--path", root)
		cmd.Stdout = log
		cmd.Stderr = log
		fmt.Fprintf(log, "%s: fetching art packs\n", time.Now().Format(time.RFC3339))
		e = cmd.Run()
		cancel()
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if e != nil {
			if !watch {
				return fmt.Errorf("fetch16c: %w", e)
			}
			fmt.Fprintf(log, "fetch16c failed: %v; retrying next interval\n", e)
		}
		if !watch {
			return nil
		}
		timer := time.NewTimer(c.Interval)
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}
