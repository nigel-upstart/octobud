package db

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/stretchr/testify/require"

	"github.com/octobud-hq/octobud/backend/internal/models"
)

func TestNullValuesToPointers(t *testing.T) {
	require.Nil(t, NullString{String: "ignored"}.Ptr())
	require.Equal(t, "a", *NullString{String: "a", Valid: true}.Ptr())
	require.Equal(t, "", NullString{String: "ignored"}.OrEmpty())
	require.Nil(t, NullInt64{}.Ptr())
	require.Equal(t, int64(7), *NullInt32{Int32: 7, Valid: true}.Int64Ptr())
	require.Nil(t, NullBool{Bool: true}.Ptr())
	require.False(t, *NullBool{Valid: true}.Ptr())
	require.Nil(t, NullTime{}.Ptr())
	require.Nil(t, NullRawMessage{RawMessage: json.RawMessage(`{}`)}.Raw())
}

func TestPointersToNullValues(t *testing.T) {
	blank := "  "
	padded := " x "
	require.Equal(t, NullString{}, NonBlankString(blank))
	require.Equal(t, NullString{String: padded, Valid: true}, NonBlankStringPtr(&padded))
	require.Equal(t, NullString{String: "x", Valid: true}, TrimmedStringPtr(&padded))
	require.Equal(t, NullString{}, TrimmedStringPtr(&blank))
	require.Equal(t, NullInt64{}, NonZeroInt64(0))
	zero := int64(0)
	require.Equal(t, NullInt64{Valid: true}, Int64Ptr(&zero))
	require.Equal(t, NullBool{}, BoolPtr(nil))
	local := time.Date(2024, 1, 2, 3, 4, 5, 0, time.FixedZone("x", 3600))
	require.Equal(t, NullTime{Time: local.UTC(), Valid: true}, TimePtr(&local))
}

func TestRecordsToModels(t *testing.T) {
	n := Notification{
		ID:            1,
		SubjectNumber: NullInt32{Int32: 9, Valid: true},
		SubjectRaw:    NullRawMessage{RawMessage: json.RawMessage(`{"a":1}`), Valid: true},
		Payload:       NullRawMessage{RawMessage: json.RawMessage(`{}`)},
	}.ToModel()
	require.Equal(t, int64(9), *n.SubjectNumber)
	require.JSONEq(t, `{"a":1}`, string(n.SubjectRaw))
	require.Nil(t, n.Payload)
	require.Nil(t, n.Reason)

	rule := Rule{
		ID:      "r",
		Query:   NullString{String: "ignored"},
		Actions: json.RawMessage(`not json`),
		ViewID:  NullString{String: "v", Valid: true},
	}.ToModel()
	require.Empty(t, rule.Query)
	require.Equal(t, "v", *rule.ViewID)
	require.Equal(t, models.RuleActions{}, rule.Actions)

	tag := Tag{ID: "t", Color: NullString{String: "#fff", Valid: true}}.ToModel()
	require.Equal(t, "#fff", *tag.Color)
	require.Nil(t, tag.Description)

	view := View{ID: "v", Query: NullString{String: "is:unread", Valid: true}}.ToModel()
	require.Equal(t, "is:unread", view.Query)
}
