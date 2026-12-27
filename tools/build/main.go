// Command build compiles one Windows application with desktop and stdio MCP entry points.
// Run it from the repository root with go run ./tools/build.
package main

import (
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

const outputDir = "output"

func main() {
	log.SetFlags(0)
	if runtime.GOOS != "windows" || runtime.GOARCH != "amd64" {
		log.Fatal("Use the Windows x64 Go toolchain.")
	}
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		log.Fatal(err)
	}
	if err := writeResources(); err != nil {
		log.Fatalf("Windows resources: %v", err)
	}
	output := filepath.Join(outputDir, "LiteratureSearchAgent.exe")
	cmd := exec.Command("go", "build", "-mod=readonly", "-trimpath", "-tags=desktop,production", "-ldflags=-s -w -H windowsgui", "-o", output, "./cmd/desktop")
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatal(err)
	}
	fmt.Println(output)
}
