// Command build compiles the Windows desktop and stdio MCP executables.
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

const outputDir = "output/LiteratureAgent-windows-x64"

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
	build("LiteratureSearchAgent.exe", "./cmd/desktop", "-tags=desktop,production", "-ldflags=-s -w -H windowsgui")
	build("literature-mcp.exe", "./cmd/literature-mcp", "-ldflags=-s -w")
}

func build(name, pkg string, flags ...string) {
	output := filepath.Join(outputDir, name)
	args := []string{"build", "-mod=readonly", "-trimpath", "-o", output}
	args = append(args, flags...)
	cmd := exec.Command("go", append(args, pkg)...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		log.Fatalf("Build %s: %v", name, err)
	}
	fmt.Println(output)
}
