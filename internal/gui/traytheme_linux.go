package gui

import (
	"bytes"
	"crypto/sha256"
	"fmt"
	"image"
	"image/png"
	"os"
	"path/filepath"
	"strings"

	"github.com/godbus/dbus/v5/prop"
)

// setTrayIconProperties publishes the tray's images before NewIcon is sent
func setTrayIconProperties(props *prop.Properties, pixmaps any, birds []*image.NRGBA, root string) error {
	const iface = "org.kde.StatusNotifierItem"
	props.SetMust(iface, "IconPixmap", pixmaps)
	path, name, err := trayIconTheme(root, birds)
	// A failed write must let the host use the new scheme's pixmaps
	props.SetMust(iface, "IconThemePath", path)
	props.SetMust(iface, "IconName", name)
	return err
}

// trayIconTheme publishes a complete hicolor theme before naming it on D-Bus
// Its content names both the folder and icon so hosts discard cached colours
func trayIconTheme(root string, birds []*image.NRGBA) (string, string, error) {
	if len(birds) == 0 {
		return "", "", fmt.Errorf("no tray birds")
	}
	var images [][]byte
	var dirs []string
	hash := sha256.New()
	for _, bird := range birds {
		var data bytes.Buffer
		if err := png.Encode(&data, bird); err != nil {
			return "", "", err
		}
		images = append(images, data.Bytes())
		hash.Write(data.Bytes())
		n := bird.Bounds().Dx()
		dirs = append(dirs, fmt.Sprintf("%dx%d/apps", n, n))
	}
	id := fmt.Sprintf("%x", hash.Sum(nil))
	name := "magpie-tray-" + id
	path := filepath.Join(root, id)
	if info, err := os.Stat(path); err == nil && info.IsDir() {
		return path, name, nil
	}
	if err := os.MkdirAll(root, 0700); err != nil {
		return "", "", err
	}
	stage, err := os.MkdirTemp(root, ".theme-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(stage)
	var index strings.Builder
	fmt.Fprintf(&index, "[Icon Theme]\nName=magpie tray\nDirectories=%s\n", strings.Join(dirs, ","))
	for i, dir := range dirs {
		folder := filepath.Join(stage, "hicolor", dir)
		if err := os.MkdirAll(folder, 0700); err != nil {
			return "", "", err
		}
		if err := os.WriteFile(filepath.Join(folder, name+".png"), images[i], 0600); err != nil {
			return "", "", err
		}
		fmt.Fprintf(&index, "\n[%s]\nSize=%d\nType=Fixed\nContext=Applications\n", dir, birds[i].Bounds().Dx())
	}
	if err := os.WriteFile(filepath.Join(stage, "hicolor", "index.theme"), []byte(index.String()), 0600); err != nil {
		return "", "", err
	}
	if err := os.Rename(stage, path); err != nil {
		// Another app instance can publish the same immutable theme first
		if info, statErr := os.Stat(path); statErr != nil || !info.IsDir() {
			return "", "", err
		}
	}
	return path, name, nil
}
