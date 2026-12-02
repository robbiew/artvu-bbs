package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/robbiew/artvu-bbs/internal/door"
	"github.com/robbiew/artvu-bbs/internal/library"
	"github.com/robbiew/artvu-bbs/internal/syncer"
	"github.com/robbiew/artvu-bbs/internal/terminal"
	gd "github.com/robbiew/godoors"
	"golang.org/x/term"
)

func main() {
	if e := run(); e != nil && !errors.Is(e, context.Canceled) {
		fmt.Fprintln(os.Stderr, "artvu:", e)
		os.Exit(1)
	}
}
func run() error {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if len(os.Args) > 1 && os.Args[1] == "sync" {
		return syncCommand(ctx, os.Args[2:])
	}
	f := flag.NewFlagSet("artvu", flag.ContinueOnError)
	root := f.String("art", "art", "fetch16c art directory")
	drop := f.String("drop", "", "Door32 directory or DOORDROP.INI path (empty: local or DOORDROP_INI)")
	local := f.Bool("local", false, "local preview; ignore dropfile environment")
	outputMode := f.String("output-mode", "auto", "terminal encoding: auto (UTF-8 locally, CP437 with dropfile), utf8, cp437")
	cfg := f.String("config", "", "UI configuration JSON")
	width := f.Int("width", 0, "terminal width override")
	height := f.Int("height", 0, "terminal height override")
	noICE := f.Bool("no-ice", false, "disable iCE bright-background interpretation and the C toggle")
	idle := f.Duration("idle", 5*time.Minute, "idle timeout (0 disables)")
	if e := f.Parse(os.Args[1:]); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return nil
		}
		return e
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", f.Arg(0))
	}
	if *idle < 0 {
		return fmt.Errorf("idle must be nonnegative")
	}
	if *local && *drop != "" {
		return fmt.Errorf("use either --local or --drop")
	}
	hasDrop := !*local && (*drop != "" || os.Getenv("DOORDROP_INI") != "")
	isLocal := *local || !hasDrop && term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
	mode, e := terminal.ResolveMode(*outputMode, isLocal, os.Getenv("TERM"))
	if e != nil {
		return e
	}
	config, e := door.LoadConfig(*cfg)
	if e != nil {
		return e
	}
	lib, e := library.Open(*root)
	if e != nil {
		return fmt.Errorf("open art library (run artvu sync first): %w", e)
	}
	d := door.Door{Lib: lib, Config: config, Idle: *idle, NoICE: *noICE, UTF8: mode == "utf8"}
	if hasDrop {
		info, e := gd.OpenSession(*drop)
		if e != nil {
			return e
		}
		defer gd.CloseSession()
		if info.Emulation != 1 {
			return fmt.Errorf("an ANSI-capable terminal is required")
		}
		unlimited := false
		remaining := time.Duration(info.TimeLeft) * time.Minute
		if info.INI != nil {
			if info.INI.TimeLeftSeconds == nil {
				unlimited = true
			} else {
				remaining = time.Duration(*info.INI.TimeLeftSeconds) * time.Second
			}
		}
		if remaining <= 0 && !unlimited {
			return fmt.Errorf("BBS time limit reached")
		}
		if remaining > 0 {
			d.Deadline = time.Now().Add(remaining)
		}
	}
	if *width < 0 || *height < 0 {
		return fmt.Errorf("terminal dimensions must be positive or zero for detection")
	}
	if *width == 0 || *height == 0 {
		d.H, d.W = gd.GetTermSize()
	}
	if *width > 0 {
		d.W = *width
	}
	if *height > 0 {
		d.H = *height
	}
	return d.Run(ctx)
}
func syncCommand(ctx context.Context, args []string) error {
	f := flag.NewFlagSet("artvu sync", flag.ContinueOnError)
	c := syncer.Config{}
	f.StringVar(&c.Root, "art", "art", "shared art directory")
	f.StringVar(&c.Binary, "fetch16c", "fetch16c", "fetch16c executable path")
	f.IntVar(&c.Years, "years", 1, "years backward from current year to fetch")
	f.DurationVar(&c.Interval, "interval", 6*time.Hour, "delay between completed fetches")
	f.DurationVar(&c.Timeout, "timeout", 2*time.Hour, "maximum duration of each fetch")
	watch := f.Bool("watch", false, "fetch immediately, then repeat until interrupted")
	if e := f.Parse(args); e != nil {
		if errors.Is(e, flag.ErrHelp) {
			return nil
		}
		return e
	}
	if f.NArg() != 0 {
		return fmt.Errorf("unexpected argument %q", f.Arg(0))
	}
	return c.Run(ctx, os.Stderr, *watch)
}
