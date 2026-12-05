package architecture

import (
	"encoding/json"
	"fmt"
	"os/exec"
	"slices"
	"sort"
	"strings"
	"testing"
)

const module = "github.com/octobud-hq/octobud/backend/"

// Layers, as package patterns relative to the module. "x/..." means x and
// everything below it. See docs/adr/0001-hexagonal-architecture.md.
var (
	domain      = []string{"internal/models", "internal/query/..."}
	application = []string{"internal/core/...", "internal/sync", "internal/jobs/..."}
	// Driven adapters implement ports for the outside world.
	drivenAdapters = []string{
		"internal/db/sqlite", "internal/github", "internal/xcrypto", "internal/osactions",
		"internal/tray",
	}
	// Driving adapters translate requests into application calls.
	drivingAdapters = []string{"internal/api/...", "internal/server", "internal/changes"}
	// Clients are separate programs that only speak the HTTP/SSE API.
	clients = []string{"internal/tui/...", "cmd/octobud-tui"}
	// Persistence types: the store port and its sqlc row models.
	persistence = []string{"internal/db/..."}
	ioPackages  = []string{"net/http", "database/sql"}
)

type rule struct {
	name   string
	from   []string
	forbid []string
	// allow exempts targets that would otherwise match forbid.
	allow []string
	why   string
}

var rules = []rule{
	{
		name:   "clients-use-the-api",
		from:   clients,
		forbid: []string{"internal/...", "cmd/..."},
		allow:  clients,
		why:    "the GUI and TUI may depend only on the HTTP/SSE API contract, never on backend internals",
	},
	{
		name:   "core-has-no-adapters",
		from:   concat(domain, application),
		forbid: concat(drivenAdapters, drivingAdapters, clients, []string{"cmd/..."}, ioPackages),
		why: "domain and application code depend on ports they own; " +
			"adapters, HTTP and SQL stay outside the hexagon",
	},
	{
		name:   "domain-is-pure",
		from:   domain,
		forbid: concat(persistence, application),
		why:    "domain types must not depend on persistence rows or on application services",
	},
	{
		name:   "application-is-persistence-agnostic",
		from:   application,
		forbid: []string{"internal/db/sqlite"},
		why:    "the application uses storage ports, never the SQLite implementation",
	},
	{
		name:   "driving-adapters-call-the-application",
		from:   drivingAdapters,
		forbid: concat(persistence, []string{"internal/github"}, clients),
		why:    "HTTP handlers call application services; they don't reach into storage or GitHub",
	},
	{
		name:   "driven-adapters-dont-drive",
		from:   drivenAdapters,
		forbid: concat(drivingAdapters, clients, application),
		why:    "adapters implement ports and must not call back into handlers or services",
	},
}

// allowed lists today's violations, each with the plan step that removes it.
// The test fails on any violation not listed here, and on entries that no
// longer occur, so this list can only shrink.
var allowed = map[string]string{
	"internal/api -> internal/db":                   "composition-root",
	"internal/api/notifications -> internal/db":     "app-services",
	"internal/api/notifications -> internal/github": "github-port",
	"internal/api/user -> internal/db":              "app-services",
	"internal/core/auth -> database/sql":            "domain-types",
	"internal/core/github -> database/sql":          "domain-types",
	"internal/core/github -> internal/github":       "github-port",
	"internal/core/github -> internal/xcrypto":      "github-port",
	"internal/core/github -> net/http":              "github-port",
	"internal/core/notification -> database/sql":    "domain-types",
	"internal/core/rules -> database/sql":           "domain-types",
	"internal/core/syncstate -> database/sql":       "domain-types",
	"internal/core/tag -> database/sql":             "domain-types",
	"internal/core/update -> net/http":              "composition-root",
	"internal/core/view -> database/sql":            "domain-types",
	"internal/jobs -> database/sql":                 "jobs-adapter",
	"internal/jobs -> internal/db/sqlite":           "jobs-adapter",
	"internal/jobs -> internal/github":              "github-port",
	"internal/jobs/handlers -> database/sql":        "domain-types",
	"internal/models -> database/sql":               "domain-types",
	"internal/models -> internal/db":                "domain-types",
	"internal/query -> internal/db":                 "domain-types",
	"internal/query/eval -> internal/db":            "domain-types",
	"internal/query/sql -> internal/db":             "domain-types",
	"internal/sync -> database/sql":                 "domain-types",
	"internal/sync -> internal/github":              "github-port",
	"internal/tray -> internal/api/navigation":      "composition-root",
	"internal/tui -> internal/github/types":         "api-contract",
	"internal/tui -> internal/models":               "api-contract",
}

func concat(groups ...[]string) []string {
	var all []string
	for _, g := range groups {
		all = append(all, g...)
	}
	return all
}

func matches(pkg string, patterns []string) bool {
	for _, p := range patterns {
		if base, ok := strings.CutSuffix(p, "/..."); ok {
			if pkg == base || strings.HasPrefix(pkg, base+"/") {
				return true
			}
		} else if pkg == p {
			return true
		}
	}
	return false
}

type listedPackage struct {
	ImportPath string
	Imports    []string
}

func packages(t *testing.T) []listedPackage {
	t.Helper()
	// Production imports only: tests may use fakes and adapters freely.
	out, err := exec.CommandContext(t.Context(), "go", "list", "-json=ImportPath,Imports", module+"...").
		Output()
	if err != nil {
		t.Fatalf("go list: %v", err)
	}
	var pkgs []listedPackage
	dec := json.NewDecoder(strings.NewReader(string(out)))
	for dec.More() {
		var p listedPackage
		if err := dec.Decode(&p); err != nil {
			t.Fatalf("decode go list output: %v", err)
		}
		pkgs = append(pkgs, p)
	}
	return pkgs
}

func local(path string) string { return strings.TrimPrefix(path, module) }

func TestImportBoundaries(t *testing.T) {
	found := map[string]string{} // "from -> to" -> rule name
	for _, p := range packages(t) {
		from := local(p.ImportPath)
		// Generated mocks and the integration harness wire real adapters on purpose.
		if strings.Contains(from, "/mocks") || matches(from, []string{"integration/..."}) {
			continue
		}
		for _, imp := range p.Imports {
			to := local(imp)
			isLocal := to != imp
			if !isLocal && !slices.Contains(ioPackages, imp) {
				continue
			}
			for _, r := range rules {
				if matches(from, r.from) && matches(to, r.forbid) && !matches(to, r.allow) &&
					from != to {
					found[from+" -> "+to] = r.name
				}
			}
		}
	}

	ruleWhy := map[string]string{}
	for _, r := range rules {
		ruleWhy[r.name] = r.why
	}
	var unexpected, stale []string
	for edge, name := range found {
		if _, ok := allowed[edge]; !ok {
			unexpected = append(unexpected, fmt.Sprintf("%s  [%s: %s]", edge, name, ruleWhy[name]))
		}
	}
	for edge, step := range allowed {
		if _, ok := found[edge]; !ok {
			stale = append(stale, fmt.Sprintf("%s  (fixed by %s)", edge, step))
		}
	}
	sort.Strings(unexpected)
	sort.Strings(stale)
	if len(unexpected) > 0 {
		t.Errorf("imports cross an architecture boundary:\n  %s\n"+
			"Depend on a port instead, or see docs/adr/0001-hexagonal-architecture.md.",
			strings.Join(unexpected, "\n  "))
	}
	if len(stale) > 0 {
		t.Errorf("allowlisted violations no longer occur; remove them from allowed:\n  %s",
			strings.Join(stale, "\n  "))
	}
}

func TestPatterns(t *testing.T) {
	for _, tc := range []struct {
		pkg  string
		want bool
	}{
		{"internal/api", true}, {"internal/api/views", true}, {"internal/apiary", false},
		{"internal/github", false}, {"internal/github/types", false},
	} {
		if got := matches(
			tc.pkg,
			[]string{"internal/api/...", "internal/github/client"},
		); got != tc.want {
			t.Errorf("matches(%q) = %v, want %v", tc.pkg, got, tc.want)
		}
	}
}
