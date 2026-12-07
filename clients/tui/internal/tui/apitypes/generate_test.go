package apitypes

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// The generated types must match the committed API contract.
func TestGeneratedTypesAreUpToDate(t *testing.T) {
	config, err := os.ReadFile("oapi-codegen.yaml")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	out := filepath.Join(dir, "apitypes.gen.go")
	tmpConfig := filepath.Join(dir, "oapi-codegen.yaml")
	rewritten := strings.Replace(string(config), "output: apitypes.gen.go", "output: "+out, 1)
	if err = os.WriteFile(tmpConfig, []byte(rewritten), 0o600); err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "go", "tool", "-modfile=../../../tools/go.mod",
		"oapi-codegen", "-config", tmpConfig, "../../../../../api/openapi.json")
	if output, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("oapi-codegen: %v\n%s", err, output)
	}
	want, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile("apitypes.gen.go")
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(want) {
		t.Fatal("apitypes.gen.go is stale; run `make generate-api` from the repository root")
	}
}
