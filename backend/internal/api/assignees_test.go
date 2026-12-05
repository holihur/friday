package api

import (
	"reflect"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"

	"friday/backend/internal/models"
)

func TestBoardAssigneeIDsHandlesBSONAndJSONShapes(t *testing.T) {
	board := &models.Board{Columns: []models.Column{
		{ID: "owner", Type: "people"},
		{ID: "reviewer", Type: "people"},
		{ID: "notes", Type: "text"},
	}}
	values := map[string]any{
		"owner":    primitive.A{"u2", "u1", "u2"},
		"reviewer": []any{"u3"},
		"notes":    "u4",
	}
	got := boardAssigneeIDs(board, values)
	want := []string{"u1", "u2", "u3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("boardAssigneeIDs() = %v, want %v", got, want)
	}
}

func TestAddedStringsReturnsNewAssignees(t *testing.T) {
	got := addedStrings([]string{"u1", "u2"}, []string{"u2", "u3"})
	want := []string{"u3"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("addedStrings() = %v, want %v", got, want)
	}
	if !sameStringSet([]string{"u1", "u2"}, []string{"u2", "u1"}) {
		t.Fatal("expected sameStringSet to ignore order")
	}
}
