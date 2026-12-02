package door

// Help is scoped to the screen that opened it; controls that do not apply to
// pack contents are not presented as column-navigation keys there.
type helpContext int

const (
	helpGallery helpContext = iota
	helpContents
	helpViewer
)

func (d *Door) layoutHelp(context helpContext) infoPanel {
	p := infoPanel{width: min(68, d.W-4)}
	section := func(title string) {
		if len(p.lines) > 0 {
			p.lines = append(p.lines, panelLine{})
		}
		p.lines = append(p.lines, panelLine{value: title, heading: true})
	}
	key := func(key, text string) { addPanelField(&p, key, text) }
	switch context {
	case helpViewer:
		p.title = "VIEWER HELP"
		section("Navigation")
		key("Arrows", "Pan horizontally and vertically")
		key("PgUp/PgDn", "Scroll one page")
		key("Home/End", "Origin / bottom of artwork")
		key("[ / ]", "Far left / far right")
		section("Viewing")
		key("I", "View SAUCE details and comments")
		key("H", "Hide/show all five header rows")
		key("8 / 3 / 6", "Re-render at 80 / 132 / 160 columns")
		ice := "Toggle iCE bright backgrounds"
		if d.NoICE {
			ice = "Disabled by the --no-ice option"
		}
		key("C", ice)
		section("Autoscroll")
		key("Space", "Start / stop automatic scrolling")
		key("+ / -", "Slower / faster")
		section("Return")
		key("Q / ESC", "Back to the pack's file list")
	case helpContents:
		p.title = "PACK CONTENTS HELP"
		section("Navigation")
		key("Up/Down", "Select a file or subfolder")
		key("PgUp/PgDn", "Select a page")
		key("Home/End", "First / last entry")
		key("Enter", "View a file or open a subfolder")
		key("Left", "Back one screen")
		section("Files")
		key("/", "Filter by filename, title, artist or group")
		key("R", "Refresh the file list")
		key("COLS", "Width recorded in SAUCE; '-' if missing")
		section("Return")
		key("Q / ESC", "Back one screen")
	default:
		p.title = "GALLERY HELP"
		section("Navigation")
		key("Up/Down", "Move the active lightbar")
		key("Left/Right", "Switch between years and packs")
		key("PgUp/PgDn", "Select a page")
		key("Home/End", "First / last entry")
		key("Enter", "Choose a year, then open a pack")
		section("Packs")
		key("/", "Filter the selected year's packs")
		key("R", "Refresh packs and file counts")
		key("Colors", "Cyan: active; grey: selected parent")
		section("Return")
		key("Q / ESC", "Exit ArtVu from this main screen")
	}
	return d.centerPanel(p)
}
func (d *Door) help(context helpContext, name string) error {
	return d.showPanel(name, d.layoutHelp(context))
}
