// Generate a Windows icon and a per-monitor DPI manifest for the desktop binary.
package main

import (
	"os"

	"github.com/tc-hib/winres"
)

func writeResources() error {
	f, err := os.Open("assets/icon.ico")
	if err != nil {
		return err
	}
	defer f.Close()
	icon, err := winres.LoadICO(f)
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
