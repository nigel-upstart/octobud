package tui

import (
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/query"
)

// The help's query section must only document syntax the backend accepts.
func TestHelpQuerySyntaxIsValid(t *testing.T) {
	start := -1
	for i, line := range helpLines {
		if strings.Contains(line, "QUERY SYNTAX") {
			start = i
		}
	}
	require.GreaterOrEqual(t, start, 0)
	section := helpLines[start:]

	valid := func(q string) {
		t.Helper()
		_, err := query.BuildQuery(q, 10, 0)
		require.NoError(t, err, q)
	}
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
			valid(name + ":" + value)
		}
	}
	require.Len(t, seen, 23, "update this test when documenting another field")

	// Enumerated values, the operators, and the closing examples.
	for _, q := range []string{
		"in:inbox,archive,snoozed,filtered,anywhere",
		"is:read,unread,starred,snoozed,archived,muted",
		"type:PullRequest,Issue,Release,Discussion",
		"reason:review_requested,mention,author,comment,assign,team_mention,subscribed",
		"state:open,closed", "updated:>7d", `title:"two words"`, "a OR b", "-a", "NOT a",
		"(a OR b) c", "plain text",
	} {
		valid(q)
	}
	examples := section[len(section)-3:]
	valid(strings.Join(examples, " "))
}
