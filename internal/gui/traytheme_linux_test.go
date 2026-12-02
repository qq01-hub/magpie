package gui

import (
	"bytes"
	"embed"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"net"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

//go:embed traylinux/*.png
var trayThemeFixtures embed.FS

func trayThemeProperties(t *testing.T) *prop.Properties {
	t.Helper()
	client, server := net.Pipe()
	t.Cleanup(func() { server.Close() })
	conn, err := dbus.NewConn(client)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { conn.Close() })
	props, err := prop.Export(conn, "/StatusNotifierItem", prop.Map{
		"org.kde.StatusNotifierItem": {
			"IconPixmap":    {Value: []byte{}},
			"IconName":      {Value: ""},
			"IconThemePath": {Value: ""},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	return props
}

func trayThemeBirds(t *testing.T, ink uint8) []*image.NRGBA {
	t.Helper()
	var birds []*image.NRGBA
	for _, size := range []int{16, 20, 22, 24, 32, 40, 44, 48, 64} {
		data, err := trayThemeFixtures.ReadFile(fmt.Sprintf("traylinux/bird-%d.png", size))
		if err != nil {
			t.Fatal(err)
		}
		src, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		bird := image.NewNRGBA(src.Bounds())
		for y := range size {
			for x := range size {
				a := color.NRGBAModel.Convert(src.At(x, y)).(color.NRGBA).A
				bird.SetNRGBA(x, y, color.NRGBA{ink, ink, ink, a})
			}
		}
		birds = append(birds, bird)
	}
	return birds
}

// The published theme must let a bar load the hinted bird at its own size
func TestTrayThemeHintedSizes(t *testing.T) {
	props := trayThemeProperties(t)
	birds := trayThemeBirds(t, 255)
	if err := setTrayIconProperties(props, []byte{1, 2, 3}, birds, t.TempDir()); err != nil {
		t.Fatal(err)
	}
	const iface = "org.kde.StatusNotifierItem"
	name := props.GetMust(iface, "IconName").(string)
	root := props.GetMust(iface, "IconThemePath").(string)
	if name == "" || root == "" {
		t.Fatalf("hinted birds have no theme: IconName=%q IconThemePath=%q", name, root)
	}
	if strings.HasSuffix(name, "-symbolic") {
		t.Fatal("the bar would recolour the supplied ink")
	}
	index, err := os.ReadFile(filepath.Join(root, "hicolor", "index.theme"))
	if err != nil {
		t.Fatal(err)
	}
	for _, bird := range birds {
		size := bird.Bounds().Dx()
		dir := fmt.Sprintf("%dx%d/apps", size, size)
		if !strings.Contains(string(index), "["+dir+"]\nSize="+fmt.Sprint(size)+"\nType=Fixed") {
			t.Errorf("theme does not declare a fixed %dpx directory", size)
		}
		data, err := os.ReadFile(filepath.Join(root, "hicolor", dir, name+".png"))
		if err != nil {
			t.Fatal(err)
		}
		got, err := png.Decode(bytes.NewReader(data))
		if err != nil {
			t.Fatal(err)
		}
		if got.Bounds() != bird.Bounds() {
			t.Fatalf("%dpx bird has bounds %v", size, got.Bounds())
		}
		for y := range size {
			for x := range size {
				if color.NRGBAModel.Convert(got.At(x, y)) != bird.NRGBAAt(x, y) {
					t.Fatalf("%dpx pixel (%d,%d) lost its hinted alpha or ink", size, x, y)
				}
			}
		}
	}
	if got := props.GetMust(iface, "IconPixmap").([]byte); !bytes.Equal(got, []byte{1, 2, 3}) {
		t.Fatalf("pixmap fallback = %v", got)
	}
}

func TestTrayThemeSchemeAndFallback(t *testing.T) {
	props := trayThemeProperties(t)
	root := t.TempDir()
	const iface = "org.kde.StatusNotifierItem"
	var names []string
	for _, ink := range []uint8{255, 31, 255} {
		if err := setTrayIconProperties(props, []byte{ink}, trayThemeBirds(t, ink), root); err != nil {
			t.Fatal(err)
		}
		names = append(names, props.GetMust(iface, "IconName").(string))
	}
	if names[0] == "" || names[0] == names[1] || names[0] != names[2] {
		t.Fatalf("scheme changes must invalidate the bar's cached icon and reuse the original: %q", names)
	}
	blocked := filepath.Join(t.TempDir(), "file")
	if err := os.WriteFile(blocked, []byte("blocked"), 0600); err != nil {
		t.Fatal(err)
	}
	if err := setTrayIconProperties(props, []byte{9}, trayThemeBirds(t, 31), blocked); err == nil {
		t.Fatal("unwritable theme path was not reported")
	}
	if props.GetMust(iface, "IconName") != "" || props.GetMust(iface, "IconThemePath") != "" {
		t.Fatal("failed theme write leaves the previous scheme's named icon ahead of the pixmap")
	}
	if got := props.GetMust(iface, "IconPixmap").([]byte); !bytes.Equal(got, []byte{9}) {
		t.Fatalf("failed theme write lost the current pixmap: %v", got)
	}
}
