// Generate a Windows icon and a per-monitor DPI manifest for the desktop binary.
package main

import (
	"fmt"
	"image"
	"image/png"
	"os"

	"github.com/tc-hib/winres"
)

func writeResources() error {
	var images []image.Image
	for _, size := range []int{16, 20, 24, 32, 40, 48, 64, 96, 128, 256} {
		path := fmt.Sprintf("assets/icon-%d.png", size)
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		img, err := png.Decode(f)
		f.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if img.Bounds().Size() != image.Pt(size, size) {
			return fmt.Errorf("%s: expected %dx%d", path, size, size)
		}
		images = append(images, img)
	}
	icon, err := winres.NewIconFromImages(images)
	if err != nil {
		return err
	}
	var resources winres.ResourceSet
	// Wails v2 loads the main window icon from winc.AppIconID (3).
	if err = resources.SetIcon(winres.ID(3), icon); err != nil {
		return err
	}
	resources.SetManifest(winres.AppManifest{DPIAwareness: winres.DPIPerMonitorV2})
	out, err := os.Create("cmd/desktop/resources_windows_amd64.syso")
	if err != nil {
		return err
	}
	if err = resources.WriteObject(out, winres.ArchAMD64); err != nil {
		_ = out.Close()
		return err
	}
	return out.Close()
}
