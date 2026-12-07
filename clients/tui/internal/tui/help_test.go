package tui

import (
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

var updateGolden = flag.Bool("update", false, "rewrite golden files in testdata")

// helpQueriesFile lists one query per line for every piece of syntax the help
// documents. The backend's query package test parses each line, so the help
// only documents syntax the backend accepts without the TUI importing it.
const helpQueriesFile = "testdata/help-queries.txt"

func helpQueries(t *testing.T) []string {
	t.Helper()
	start := -1
	for i, line := range helpLines {
		if strings.Contains(line, "QUERY SYNTAX") {
			start = i
		}
	}
	require.GreaterOrEqual(t, start, 0)
	section := helpLines[start:]

	var queries []string
	field := regexp.MustCompile(`\b([a-z_]+):`)
	values := map[string]string{
		"in": "inbox", "is": "read", "state": "open",
		"updated": "<2h", "merged": "true", "draft": "true", "read": "true",
		"archived": "true", "muted": "true", "snoozed": "true", "filtered": "true",
	}
	seen := map[string]bool{}
	for _, line := range section {
		for _, m := range field.FindAllStringSubmatch(line, -1) {
			name := m[1]
			if name == "field" || seen[name] { // "field:x,y" is a placeholder.
				continue
			}
			seen[name] = true
			value, ok := values[name]
			if !ok {
				value = "x"
			}
			queries = append(queries, name+":"+value)
		}
	}
	require.Len(t, seen, 23, "update this test when documenting another field")

	// Enumerated values, the operators, and the closing examples.
	queries = append(queries,
		"in:inbox,archive,snoozed,filtered,anywhere",
		"is:read,unread,starred,snoozed,archived,muted",
		"type:PullRequest,Issue,Release,Discussion",
		"reason:review_requested,mention,author,comment,assign,team_mention,subscribed",
		"state:open,closed", "updated:>7d", `title:"two words"`, "a OR b", "-a", "NOT a",
		"(a OR b) c", "plain text",
	)
	examples := section[len(section)-3:]
	return append(queries, strings.TrimSpace(strings.Join(examples, " ")))
}

// The help's query section must only document syntax the backend accepts.
// The backend checks the queries in helpQueriesFile; this test keeps that file
// in step with the help. Run `go test ./internal/tui -run HelpQueries -update`
// after changing the help.
func TestHelpQueriesAreUpToDate(t *testing.T) {
	want := strings.Join(helpQueries(t), "\n") + "\n"
	if *updateGolden {
		require.NoError(t, os.MkdirAll(filepath.Dir(helpQueriesFile), 0o750))
		require.NoError(t, os.WriteFile(helpQueriesFile, []byte(want), 0o600))
	}
	got, err := os.ReadFile(helpQueriesFile)
	require.NoError(t, err)
	require.Equal(t, want, string(got),
		"%s is stale; run `go test ./internal/tui -run HelpQueries -update`", helpQueriesFile)
}
