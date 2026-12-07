// Package tui_test holds module-level checks for the terminal inbox.
package tui_test

import (
	"encoding/json"
	"errors"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// backend is the server's module. The TUI may only speak its HTTP/SSE API
// (see docs/adr/0001-hexagonal-architecture.md), never import it.
const backend = "github.com/octobud-hq/octobud/backend"

func isBackend(path string) bool {
	return path == backend || strings.HasPrefix(path, backend+"/")
}

func goCmd(t *testing.T, args ...string) []byte {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "go", args...)
	// Check this module on its own, not a workspace someone has locally.
	cmd.Env = append(os.Environ(), "GOWORK=off")
	out, err := cmd.Output()
	if err != nil {
		var stderr []byte
		if exitErr := (*exec.ExitError)(nil); errors.As(err, &exitErr) {
			stderr = exitErr.Stderr
		}
		t.Fatalf("go %s: %v\n%s", strings.Join(args, " "), err, stderr)
	}
	return out
}

func TestGoModDoesNotDependOnBackend(t *testing.T) {
	var mod struct {
		Require []struct{ Path string }
		Replace []struct{ Old, New struct{ Path string } }
	}
	if err := json.Unmarshal(goCmd(t, "mod", "edit", "-json"), &mod); err != nil {
		t.Fatal(err)
	}
	for _, r := range mod.Require {
		if isBackend(r.Path) {
			t.Errorf("go.mod requires %s", r.Path)
		}
	}
	for _, r := range mod.Replace {
		t.Errorf("go.mod replaces %s with %s; the TUI must build on its own", r.Old.Path, r.New.Path)
	}
}

func TestPackagesDoNotImportBackend(t *testing.T) {
	out := goCmd(t, "list", "-deps", "-test", "-f", "{{.ImportPath}} {{with .Module}}{{.Path}}{{end}}", "./...")
	for line := range strings.Lines(string(out)) {
		pkg, module, _ := strings.Cut(strings.TrimSpace(line), " ")
		if isBackend(pkg) || isBackend(module) {
			t.Errorf("depends on backend package %s", pkg)
		}
	}
}
