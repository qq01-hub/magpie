package cli

import "testing"

// A build with no GUI writes no login record that opens it in the tray: at
// login that record would only print "this build has no GUI" and exit, so
// magpie never opened while `magpie autostart` said it did. The app's build
// writes one everywhere, and Android's terminal build writes its own, which
// starts `serve`.
func TestAutostartOnNeedsAGUI(t *testing.T) {
	for _, c := range []struct {
		goos    string
		gui     bool
		refused bool
	}{
		{"windows", false, true},
		{"darwin", false, true},
		{"linux", false, true},
		{"android", false, false},
		{"windows", true, false},
		{"darwin", true, false},
		{"linux", true, false},
	} {
		err := autostartNeedsGUI(c.goos, c.gui)
		if (err != nil) != c.refused {
			t.Errorf("autostartNeedsGUI(%s, gui=%v) = %v; refused want %v", c.goos, c.gui, err, c.refused)
		}
	}
}
