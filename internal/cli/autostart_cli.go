package cli

import (
	"fmt"
	"runtime"

	"github.com/yetone/magpie/internal/autostart"
)

var autostartSet = autostart.Set
var autostartEnabled = autostart.Enabled

// magpie autostart [on|off]: whether magpie opens at login, in the tray.
func autostartCmd(args []string) error {
	if len(args) > 1 {
		return fmt.Errorf("usage: magpie autostart [on|off]")
	}
	if len(args) == 1 {
		switch args[0] {
		case "on", "off":
			if args[0] == "on" {
				if err := autostartNeedsGUI(runtime.GOOS, hasGUI); err != nil {
					return err
				}
			}
			if err := autostartSet(args[0] == "on"); err != nil {
				return err
			}
		default:
			return fmt.Errorf("usage: magpie autostart [on|off]")
		}
	}
	switch autostartEnabled() {
	case autostart.NeedsAllowing:
		// the record is there, and Set(true) can't undo the user's switch
		fmt.Println("magpie is set to open at login, but it is switched off in System Settings › General › Login Items › Allow in the Background: switch it on there")
	case autostart.On:
		if runtime.GOOS == "android" {
			fmt.Println(green.Render("✓"), "magpie starts the gateway at boot (requires Termux:Boot)")
		} else {
			fmt.Println(green.Render("✓"), "magpie opens at login, in the tray")
		}
	default:
		fmt.Println("magpie doesn't open at login")
	}
	return nil
}

// autostartNeedsGUI refuses `magpie autostart on` from a build with no GUI
// (magpie-cli, Docker): the record it writes opens this binary with `tray`,
// which such a build can't open, so magpie would fail at every login while
// the command said it opens. Android's record starts `serve` instead, which
// needs none.
func autostartNeedsGUI(goos string, gui bool) error {
	if gui || goos == "android" {
		return nil
	}
	return fmt.Errorf("this build of magpie has no GUI, so it can't open in the tray at login: run `magpie autostart on` with the magpie app instead, or turn on Open at login in its Settings")
}
