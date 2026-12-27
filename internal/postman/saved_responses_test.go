package postman

import (
	"errors"
	"testing"

	"github.com/jaforsgren/postOffice/internal/configdir"
)

const savedResponseTestItemID = "Collection/Folder/Request"

func newSavedResponseTestParser(t *testing.T, statuses ...string) *Parser {
	t.Helper()
	t.Setenv(configdir.EnvVar, t.TempDir())
	parser := NewParser()
	for _, status := range statuses {
		if err := parser.SaveResponse(savedResponseTestItemID, SavedResponse{Status: status}); err != nil {
			t.Fatal(err)
		}
	}
	return parser
}

func TestSetSavedResponseComment_SetsAndRemovesComment(t *testing.T) {
	parser := newSavedResponseTestParser(t, "200 OK", "404 Not Found")

	if err := parser.SetSavedResponseComment(savedResponseTestItemID, 1, "missing claim"); err != nil {
		t.Fatal(err)
	}
	responses, _ := parser.GetSavedResponses(savedResponseTestItemID)
	if responses[0].Comment != "" || responses[1].Comment != "missing claim" {
		t.Fatalf("comments = %q, %q; want only the second commented", responses[0].Comment, responses[1].Comment)
	}

	if err := parser.SetSavedResponseComment(savedResponseTestItemID, 1, ""); err != nil {
		t.Fatal(err)
	}
	responses, _ = parser.GetSavedResponses(savedResponseTestItemID)
	if responses[1].Comment != "" {
		t.Errorf("comment = %q after clearing, want none", responses[1].Comment)
	}
}

func TestSavedResponseIndexOutOfRange(t *testing.T) {
	parser := newSavedResponseTestParser(t, "200 OK")

	for _, index := range []int{-1, 1} {
		if err := parser.SetSavedResponseComment(savedResponseTestItemID, index, "note"); !errors.Is(err, ErrSavedResponseIndex) {
			t.Errorf("SetSavedResponseComment(%d) = %v, want ErrSavedResponseIndex", index, err)
		}
		if err := parser.DeleteSavedResponse(savedResponseTestItemID, index); !errors.Is(err, ErrSavedResponseIndex) {
			t.Errorf("DeleteSavedResponse(%d) = %v, want ErrSavedResponseIndex", index, err)
		}
	}
}
