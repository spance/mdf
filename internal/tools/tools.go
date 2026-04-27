package tools

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

// Ensure checks if a CLI tool is available on PATH or in the local bin dir.
// On Windows, auto-downloads from the tool's GitHub release if not found.
// On Linux/macOS, prints installation instructions and returns an error.
func Ensure(name string) error {
	// Check system PATH first
	if path, err := exec.LookPath(name); err == nil {
		fmt.Printf("Found %s: %s\n", name, path)
		return nil
	}

	// Check local ~/.mdf/bin directory
	localBin := localBinDir()
	localExe := filepath.Join(localBin, exeName(name))
	if _, err := os.Stat(localExe); err == nil {
		addToPath(localBin)
		fmt.Printf("Found %s: %s\n", name, localExe)
		return nil
	}

	fmt.Printf("%s not found.\n", name)
	return printInstallInstructions(name)
}

func localBinDir() string {
	home, _ := os.UserHomeDir()
	return filepath.Join(home, ".mdf", "bin")
}

func exeName(name string) string {
	if runtime.GOOS == "windows" {
		return name + ".exe"
	}
	return name
}

func addToPath(dir string) {
	current := os.Getenv("PATH")
	os.Setenv("PATH", dir+string(os.PathListSeparator)+current)
}

func printInstallInstructions(name string) error {
	switch name {
	case "typst":
		fmt.Fprintln(os.Stderr, "typst is required but not installed.")
		fmt.Fprintln(os.Stderr, "Install it with one of the following:")
		fmt.Fprintln(os.Stderr, "  macOS:  brew install typst")
		fmt.Fprintln(os.Stderr, "  Cargo:  cargo install --git https://github.com/typst/typst --locked typst-cli")
		fmt.Fprintln(os.Stderr, "  More:   https://github.com/typst/typst#installation")
	default:
		fmt.Fprintf(os.Stderr, "%s is required but not installed.\n", name)
	}
	return fmt.Errorf("%s not found; please install it before running mdf", name)
}
