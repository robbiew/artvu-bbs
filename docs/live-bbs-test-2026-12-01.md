# ArtVu live BBS acceptance — 2026-12-01

Passed through the running test BBS at `127.0.0.1:2323` using a Telnet
client advertising ANSI/CP437 and an 80x25 terminal. A dedicated `ArtVuTest`
account was created through normal registration. This was a live BBS launch,
not a standalone door process with a synthetic dropfile.

## Door32 launch

Entered Main → D (Doors) → R (ArtVu). The BBS log recorded per-node
DOOR32.SYS generation and `starting door with PTY/Raw mode` on node 2.
Browsed 2022 → blocktronicsonice and opened `mrb-ice.ans`.

## Horizontal scrolling

Passed Right, Left, and `]` (far right). Checked view origins X=1, X=21,
X=82 (rightmost), and X=72. All 79 columns of each checked viewport
matched the expected source cells and colors, including iCE backgrounds.
Coordinates are one-based.

## Vertical scrolling

Passed Down, Up, and Page Down. Checked view origins (X,Y):
(1,1), (21,1), (21,31), (82,52), and (72,47). At each position,
all 1,659 art cells (79 columns × 21 rows) received over Telnet matched
the source viewport. Comparison used ArtVu's cell interpreter on the source
and the received screen output, with source iCE flags applied.

## SAUCE details

The I overlay displayed fields matching the original 128-byte trailer:

- Title: ICE
- Author: Mr.R0b070
- Group: Blocktronics
- Date: 20220315
- SAUCE dimensions: 160x420
- Data type: 1; file type: 1; flags: 3
- iCE colors: true
- Font: IBM VGA

The rendered canvas is 160x416. Original SAUCE dimensions and rendered
extents are reported separately. Escape closed the overlay and preserved
origin (82,52); its visible cells were checked again successfully.

## Return to the BBS

Escape returned to the filtered pack browser. Q exited ArtVu and restored
the BBS Doors menu and prompt. The BBS log recorded `door completed` and
re-entered DOORSM. Q followed by Enter then returned to Main; subsequent
keyboard input was accepted normally. The test session was logged off.

This verifies the running macOS BBS's Telnet/PTY route and received terminal
output. It does not establish native Windows socket behavior or visual font
rendering in a graphical terminal client.

## Two-column gallery follow-up

After the gallery redesign, repeated the launch through Main → D → R using
ArtVuTest. Confirmed the grey banner, cyan lightbars on both selections, and
YEAR/PACKS plus NAME/FILES columns in the received terminal cells. The newest
year (2022 in this library) is first. Down selected 1995 and immediately
replaced the right panel with `[ice] ice9509a`; Up restored 2022. Right and Down
selected Blocktronics on iCE, and Enter opened packs/files columns. Counts were
15 and 45 viewable files for the two 2022 packs, and 20 for the 1995 pack.
Filtered the right panel to `mrb`, opened `mrb-ice.ans`, panned horizontally and
vertically, and displayed SAUCE metadata. Escape returned through the file and
pack screens, preserving selections. Q restored the BBS Doors menu. Launched
the final binary once more to verify the installed gallery banner and layout.
