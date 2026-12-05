package query

import (
	"os"
	"strings"
	"testing"
)

// The terminal inbox's help documents the query syntax. It lives in its own
// module and can't import this package, so its tests write every documented
// query to a file (kept up to date by the TUI's TestHelpQueriesAreUpToDate)
// and this test checks that the backend accepts each one.
const tuiHelpQueries = "../../../clients/tui/internal/tui/testdata/help-queries.txt"

func TestTUIHelpQueriesAreValid(t *testing.T) {
	data, err := os.ReadFile(tuiHelpQueries)
	if err != nil {
		t.Fatal(err)
	}
	var n int
	for line := range strings.Lines(string(data)) {
		q := strings.TrimSpace(line)
		if q == "" {
			continue
		}
		n++
		if _, err := BuildQuery(q, 10, 0); err != nil {
			t.Errorf("BuildQuery(%q): %v", q, err)
		}
	}
	if n == 0 {
		t.Fatalf("%s lists no queries", tuiHelpQueries)
	}
}
