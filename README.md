# ArtVu

A GoDoors BBS door for browsing 16 Colors art packs and viewing CP437 ANSI,
ASCII, text, NFO, and FILE_ID.DIZ files.

ArtVu renders art into a virtual canvas, then displays a terminal-sized window.
Move both horizontally and vertically without losing colors or cursor-positioned
content. Terminal size is detected through GoDoors; a missing response defaults
to 80x25. The interface adapts to 20–300 columns and 8–120 rows. Gallery chrome reserves one terminal column to avoid wrapping; the art viewport
uses the full width with autowrap disabled.

## Screenshots

80×25 terminal captures. Click an image to view it at full size.

| Year and pack browser | Pack contents |
| --- | --- |
| [![Year and pack browser with a connector linking the selected year to its pack](docs/screenshots/pack-browser.png)](docs/screenshots/pack-browser.png) | [![Pack contents with filename, artist, group, and SAUCE width columns](docs/screenshots/pack-contents.png)](docs/screenshots/pack-contents.png) |
| Choose a year and browse its packs with linked lightbars. | Browse artwork and check its width before opening it. |

| ANSI viewer | SAUCE details |
| --- | --- |
| [![Wide ANSI artwork with the metadata header and horizontal scroll indicator](docs/screenshots/ansi-viewer.png)](docs/screenshots/ansi-viewer.png) | [![SAUCE details showing the title, artist, group, dimensions, color flags, and font](docs/screenshots/sauce-details.png)](docs/screenshots/sauce-details.png) |
| Pan wide artwork horizontally and vertically; H hides the header. | Press I to inspect the original SAUCE record. |

Viewer artwork: *Jadzia* by Kirkman. Metadata example: *ICE* by Mr.R0b070.
Both are from [Blocktronics on iCE](https://16colo.rs/pack/blocktronicsonice).

## Build and launch

Requires Go 1.26+ and [fetch16c](https://github.com/robbiew/fetch16c) on the
maintenance host. GoDoors is pinned in go.mod; no sibling checkout is required.

```sh
go build -o artvu ./cmd/artvu
# From your existing fetch16c checkout:
go build -C /Users/robbie/GitHub/fetch16c -o /tmp/fetch16c .
./artvu sync --fetch16c /tmp/fetch16c --art ./art
./artvu --local --art ./art
```

To try the bundled original 160x60 test chart without downloading any packs:

```sh
./artvu --local --art ./examples/demo-art
```

For a BBS, use absolute paths and pass the directory containing DOOR32.SYS:

```sh
/opt/artvu/artvu --drop /bbs/node1 --art /srv/art --config /opt/artvu/artvu.json
```

`--drop /bbs/node1/DOORDROP.INI` or the `DOORDROP_INI` environment variable
selects GoDoors' experimental DOORDROP.INI support. `--local` ignores that
variable. On Unix the BBS must wire the caller to standard input/output; on
Windows GoDoors can use an inherited Door32 socket. BBS launches with a dropfile
default to CP437 output for clients such as SyncTERM, regardless of the host
server’s TERM setting. Standalone local terminals default to UTF-8 output, with
known retro terminal names retaining CP437.
A supplied dropfile must identify an ANSI terminal. BBS time remaining and idle
time are enforced during navigation, overlays, filtering, and autoscroll. Expired
sessions return immediately. `--idle 5m` is the default; `--idle 0` disables it.
`--width 80 --height 25` overrides geometry detection. Local preview has no BBS
time limit. Concurrent nodes run separate reader processes against one library.

## Local UTF-8 viewing

Run ArtVu in a modern local terminal without a BBS or dropfile:

```sh
./artvu --local --art ./art
```

`--output-mode auto` is the default. It selects UTF-8 for a standalone local TTY
(or `--local`), except for known retro terminal names such as `ansi`, `syncterm`,
and `netrunner`. A dropfile launch always defaults to CP437; the BBS host's
locale or TERM must not determine a remote caller's encoding. Without a dropfile,
piped standard I/O also defaults to CP437 unless `--local` is specified.

Override the output mode when needed:

```sh
./artvu --local --art ./art --output-mode utf8
./artvu --local --art ./art --output-mode cp437
```

UTF-8 mode converts CP437 artwork, block borders, connectors, shaded scroll bars,
and `▲▼` glyphs to Unicode using Go's `golang.org/x/text/encoding/charmap`.
ANSI cursor and color sequences pass through unchanged. Use a monospaced font
with box-drawing and block characters. Source packs are still interpreted as
CP437; this option selects terminal output encoding, not UTF-8 source art support.

## Pack maintenance

ArtVu delegates API discovery, resumable downloads, extraction, and manifests to
fetch16c. It reads the existing `art/YEAR/PACK/...` layout, including nested pack
folders. Run one updater independently of door sessions:

```sh
./artvu sync --art /srv/art --fetch16c /usr/local/bin/fetch16c --watch --interval 6h
```

This fetches the current year's packs immediately, then waits six hours after
each completed fetch. The year range is recalculated by fetch16c on every run,
including at New Year. Use `--years 2` to keep the previous year current too.
`--timeout 2h` limits each subprocess. Errors are logged to stderr and retried
at the next interval in watch mode; one-shot failures return a nonzero status.
Ctrl-C cancels maintenance and releases its lock. A service manager should
restart the watcher if it exits.

### Set it and forget it

Use cron or your BBS event scheduler to run a one-shot update on a schedule.
Install fetch16c at a permanent path first; do not schedule the temporary
`/tmp/fetch16c` binary from the build example. Use absolute paths for both
executables, the art library, and the log because cron has a limited environment.

For a daily check at **3:15 AM**, run `crontab -e` as the account that owns the
art library and add:

```cron
15 3 * * * /opt/artvu/artvu sync --art /srv/art --fetch16c /usr/local/bin/fetch16c --years 2 >> /opt/artvu/sync.log 2>&1
```

Ensure that account can write to the art directory and log location. The
`--years 2` option checks the current and previous year, automatically advancing
at New Year. Previously downloaded historical packs remain available. Completed
packs are skipped, new packs are added automatically, and the updater lock
prevents overlapping ArtVu sync jobs. No dropfile is needed for maintenance.

For the local test BBS, first build fetch16c into the door's permanent directory:

```sh
go build -C /Users/robbie/GitHub/fetch16c -o /Users/robbie/vision-3-test/doors/artvu/fetch16c .
```

Its equivalent daily crontab entry is:

```cron
15 3 * * * /Users/robbie/vision-3-test/doors/artvu/artvu sync --fetch16c /Users/robbie/vision-3-test/doors/artvu/fetch16c --art /Users/robbie/vision-3-test/doors/artvu/art --years 2 >> /Users/robbie/vision-3-test/doors/artvu/sync.log 2>&1
```

For an interval of **X days**, use the continuous watcher with an interval of
`24 × X` hours. For example, every three days:

```sh
/opt/artvu/artvu sync --fetch16c /usr/local/bin/fetch16c --art /srv/art --years 2 --watch --interval 72h >> /opt/artvu/sync.log 2>&1
```

The watcher checks immediately, then waits 72 hours after each completed run.
Use hours such as `72h`, not `3d`. Run it under a service manager such as launchd
on macOS or systemd on Linux so it starts after reboot and restarts if it exits.
Choose either the watcher or scheduled one-shot runs for a library. Cron's
day-of-month steps, such as `*/3`, reset each month and are not a consistent
three-day interval.

New ArtVu sessions see downloaded packs automatically. Users already browsing
can press **R** to refresh. Check `sync.log` for download failures or packs the
archive lists without an available download.

The updater creates `/srv/art/.artvu-sync.lock` to prevent overlapping ArtVu
updates. After a crash or forced kill, verify no updater remains before removing
that directory. All updaters must use ArtVu's wrapper to share this lock. For a
historical backfill, run fetch16c separately while the updater is stopped:

```sh
fetch16c --all --art-only --path /srv/art
```

Fetching is additive by default: completed packs are skipped. Existing packs
without fetch16c manifests need a deliberate `fetch16c --overwrite` migration.
Press R in the browser to see newly fetched packs. The door does not start a
network request or archive extractor on a caller's behalf.

## Browsing and viewing

The main screen uses two linked lightbars: years and pack counts on the left,
with `[group] pack name` and file counts on the right. Years are newest first.
Up/Down moves the active lightbar; Left/Right changes the active column. Enter
on a year focuses its packs. Enter on a pack opens a full-width list containing only that pack’s files and
subfolders, with artist, group, and COLS columns. COLS shows the width recorded
in character-art SAUCE metadata (for example 80, 132, or 160), or `-` when no
width is recorded. Enter on a file opens the viewer.
Escape returns to the year/pack screen with the previous selections preserved. The active column has a cyan lightbar. While the right column is active, the
selected left row has a grey lightbar with black text and a cyan connector links the two selections.
Moving left removes the connector and right highlight, and restores the left
lightbar to cyan. Escape returns to the previous
screen, preserving its selections. Q also goes back one screen; Q or Escape
on the main year/pack screen returns to the BBS.

The grey title strip, dim grey rows, cyan lightbars, and cyan footer follow the
provided `artvu-main.ans` design and adapt to the caller's terminal dimensions.
Pack groups come from fetch16c completion manifests. File counts include only
viewable formats, including files in nested folders, rather than all archive members.

Extensions are case insensitive: ANS, ANSI, ASC, TXT, NFO, DIZ, MEM, LIT, ICE.
Unsupported binary formats, hidden files, and symlinks are omitted. `/` filters
the pack list or the opened pack’s contents by filename, title, artist, or group; it is a folder-local
filter. R refreshes the catalog and counts after fetching packs. Nested folders
and libraries without the usual year/pack structure remain browsable.

| Key | Browser | Viewer |
| --- | --- | --- |
| Up / Down | Move the active lightbar | Pan vertically |
| Left / Right | Change active column | Pan horizontally |
| PgUp / PgDn | Select a page | Pan vertically one page |
| Home / End | First / last entry | Origin / bottom |
| Enter | Focus packs / open pack or file | — |
| Esc / Q | Previous screen; exit only on main screen | Return to file list |
| [ / ] | — | Far left / far right |
| Space | — | Toggle automatic vertical scrolling |
| + / - | — | Slower / faster autoscroll |
| H | — | Hide/show the entire five-row header |
| I | — | Full SAUCE record and comments |
| 8 / 3 / 6 | — | Re-render at 80 / 132 / 160 columns |
| C | — | Toggle iCE bright backgrounds |
| R | Refresh | — |
| / | Filter the right column | — |
| ? | Help | Help |

The viewer uses a five-row header: a grey gallery/filename banner, a cyan
panel with title, artist, group, date, columns and rows, and block borders.
H hides all five rows and expands the art viewport; H restores them. Missing SAUCE values are shown as `-`, including unrecorded dimensions.
The information overlay shows the rendered canvas dimensions separately.

The cyan footer contains I/SAUCE, H/Header, ?/Help, and ESC/Back shortcuts,
vertical progress, and a proportional horizontal scroll track when the art is
wider than the terminal. Its thumb moves as you pan. Art uses the full terminal
width, so 80-column art fits an 80-column terminal without horizontal scrolling.
The footer stays visible when the header is hidden.

SAUCE width determines wrapping when available; otherwise files wrap at 80
columns. Width override keys allow unusual files to be interpreted differently.
The I overlay displays original SAUCE fields, flags, font and comments in a
centered CP437 panel with the gallery header and footer. Long comments wrap;
Arrows and Page Up/Down scroll, and Home/End jump to the first/last page.
Q, Escape, or Enter returns to the artwork at its previous scroll position.

Press ? for a centered Help panel matching the SAUCE screen. Help is specific
to the gallery, pack contents, or artwork viewer and groups the available controls
into sections. It wraps and scrolls on smaller terminals; Q, Escape, or Enter
returns to the screen that opened it.

## Gallery title

Copy `examples/artvu.json` and pass `--config /path/to/artvu.json` to set
`browser_title` for both gallery and viewer banners. Filenames and metadata are
sanitized and clipped to the caller's width. The redesigned five-row viewer
replaces the previous `title`, `header`, and `status` templates; old config files
remain readable, but those fields no longer alter the layout.

iCE interpretation follows the file's SAUCE flag by default; C toggles it for
unflagged or incorrectly flagged art. Terminal iCE capability is not automatically
detected. Use `--no-ice` (or `-no-ice`) to disable blink-to-bright-background
conversion and lock out the C toggle for terminals that need it:

```sh
./artvu --drop /bbs/node1 --art /srv/art --no-ice
```

This override affects iCE interpretation; explicit ANSI bright background colors
remain as encoded in the artwork. ANSI blink is otherwise displayed statically.

## Rendering scope and limits

Supported: CP437 glyphs, standard/bright/256/RGB SGR colors, bold foreground,
iCE backgrounds, CR/LF/tab/backspace, cursor positioning/movement, save/restore,
and erase line/display. ANSI blink is shown statically. OSC/DCS/APC/PM controls
are discarded. Files are interpreted into cells and never sent as raw terminal
commands. A canvas can be up to 1,024 columns by 20,000 rows, with at most four
million allocated cells; input files are limited to 8 MiB. Over-limit files show
an error and return to browsing.

This first version does not render XBin, binary text, RIP, Avatar, PCBoard color
codes, raster graphics, ANSI animation, music, or custom fonts. SAUCE font data
is displayed as metadata; terminal font/aspect changes are not applied. No
file-download protocol is included. Limits prevent oversized allocation, but
this is not a complete VT terminal emulator.

## Validation

```sh
go test -race ./...
go vet ./...
GOOS=windows GOARCH=amd64 go build -o artvu.exe ./cmd/artvu
GOOS=linux GOARCH=amd64 go build -o /tmp/artvu-linux ./cmd/artvu
```

Tests cover positioned colors and horizontal coordinates, wrapping, erasure,
SAUCE comments, iCE/truecolor output, control-string removal, oversized inputs,
library containment and metadata filtering, and updater arguments/locking.
The macOS test BBS's live Telnet/PTY path has been verified; see the
[acceptance report](docs/live-bbs-test-2026-12-01.md). Native Windows inherited
sockets and unusual historical ANSI dialects still need live acceptance testing.

## License

ArtVu is licensed under the [MIT License](LICENSE).

Copyright (c) 2026 Robbie Whiting. Downloaded art packs remain the work of their
respective creators and are not covered by ArtVu's license.

## Shout-outs

Thanks to [XQTR](https://github.com/xqtr) for his ANSI viewer work and the
inspiration for ArtVu's scrolling controls. Check out his
[xAnsiViewer repository](https://github.com/xqtr/xAnsiViewer).

ArtVu is an independent Go implementation; no XQTR source or artwork is bundled.
