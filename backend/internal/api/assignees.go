package api

import (
	"context"
	"sort"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"

	"friday/backend/internal/models"
)

// boardAssigneeIDs returns the deduplicated user ids stored in the board's
// people columns for the supplied item values.
func boardAssigneeIDs(board *models.Board, values map[string]any) []string {
	seen := map[string]bool{}
	out := make([]string, 0)
	for _, column := range board.Columns {
		if column.Type != "people" {
			continue
		}
		for _, id := range rawStringIDs(values[column.ID]) {
			if id != "" && !seen[id] {
				seen[id] = true
				out = append(out, id)
			}
		}
	}
	sort.Strings(out)
	return out
}

func rawStringIDs(raw any) []string {
	switch value := raw.(type) {
	case []string:
		return value
	case []any:
		out := make([]string, 0, len(value))
		for _, entry := range value {
			if id, ok := entry.(string); ok {
				out = append(out, id)
			}
		}
		return out
	case primitive.A:
		out := make([]string, 0, len(value))
		for _, entry := range value {
			if id, ok := entry.(string); ok {
				out = append(out, id)
			}
		}
		return out
	case string:
		if value != "" {
			return []string{value}
		}
	}
	return nil
}

func sameStringSet(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	seen := make(map[string]int, len(a))
	for _, value := range a {
		seen[value]++
	}
	for _, value := range b {
		seen[value]--
		if seen[value] < 0 {
			return false
		}
	}
	return true
}

// addedStrings returns entries present in next but not in previous.
func addedStrings(previous, next []string) []string {
	seen := make(map[string]bool, len(previous))
	for _, value := range previous {
		seen[value] = true
	}
	out := make([]string, 0)
	for _, value := range next {
		if !seen[value] {
			out = append(out, value)
		}
	}
	return out
}

// BackfillItemAssignees makes the denormalized assignees field available for
// items created before it existed. It is idempotent and safe to run at boot.
func (s *Server) BackfillItemAssignees(ctx context.Context) error {
	cursor, err := s.db.Database.Collection("boards").Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	boards := []models.Board{}
	if err := cursor.All(ctx, &boards); err != nil {
		return err
	}
	for i := range boards {
		board := &boards[i]
		itemCursor, err := s.db.Database.Collection("items").Find(ctx, bson.M{
			"boardId": board.ID,
			"$or": []bson.M{
				{"assignees": bson.M{"$exists": false}},
				{"assignees": bson.M{"$size": 0}},
			},
		}, options.Find().SetProjection(bson.M{"_id": 1, "values": 1, "assignees": 1}))
		if err != nil {
			return err
		}
		items := []models.Item{}
		if err := itemCursor.All(ctx, &items); err != nil {
			return err
		}
		for j := range items {
			assignees := boardAssigneeIDs(board, items[j].Values)
			if items[j].Assignees != nil && len(items[j].Assignees) == 0 && len(assignees) == 0 {
				continue
			}
			if _, err := s.db.Database.Collection("items").UpdateOne(ctx,
				bson.M{"_id": items[j].ID},
				bson.M{"$set": bson.M{"assignees": assignees}},
			); err != nil {
				return err
			}
		}
	}
	return nil
}

// BackfillItemFlags derives done/in-progress booleans for items created before
// the denormalized fields existed.
func (s *Server) BackfillItemFlags(ctx context.Context) error {
	cursor, err := s.db.Database.Collection("boards").Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	boards := []models.Board{}
	if err := cursor.All(ctx, &boards); err != nil {
		return err
	}
	for i := range boards {
		board := &boards[i]
		itemCursor, err := s.db.Database.Collection("items").Find(ctx, bson.M{
			"boardId": board.ID,
			"done":    bson.M{"$exists": false},
		}, options.Find().SetProjection(bson.M{"_id": 1, "values": 1}))
		if err != nil {
			return err
		}
		items := []models.Item{}
		if err := itemCursor.All(ctx, &items); err != nil {
			return err
		}
		for j := range items {
			done := itemIsDone(board, &items[j])
			inProgress := itemInProgress(board, &items[j])
			if _, err := s.db.Database.Collection("items").UpdateOne(ctx,
				bson.M{"_id": items[j].ID},
				bson.M{"$set": bson.M{"done": done, "inProgress": inProgress}},
			); err != nil {
				return err
			}
		}
	}
	return nil
}

func (s *Server) recomputeBoardItemFlags(ctx context.Context, board *models.Board) {
	cursor, err := s.db.Database.Collection("items").Find(ctx, bson.M{"boardId": board.ID, "deletedAt": nil},
		options.Find().SetProjection(bson.M{"_id": 1, "values": 1}))
	if err != nil {
		return
	}
	items := []models.Item{}
	if err := cursor.All(ctx, &items); err != nil {
		return
	}
	for i := range items {
		done := itemIsDone(board, &items[i])
		inProgress := itemInProgress(board, &items[i])
		_, _ = s.db.Database.Collection("items").UpdateOne(ctx,
			bson.M{"_id": items[i].ID},
			bson.M{"$set": bson.M{"done": done, "inProgress": inProgress}},
		)
	}
}

// BackfillBoardVersions makes the optimistic-locking counter explicit on
// boards created before it was introduced.
func (s *Server) BackfillBoardVersions(ctx context.Context) error {
	_, err := s.db.Database.Collection("boards").UpdateMany(ctx,
		bson.M{"version": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"version": 0}},
	)
	return err
}

// applyItemDates keeps the denormalized start/due timestamps in sync with the
// board's date columns.
func applyItemDates(board *models.Board, item *models.Item) {
	startCol, endCol := scheduleDateColumns(board)
	item.StartAt = nil
	item.DueAt = nil
	if startCol != nil {
		if value, ok := parseItemDate(item.Values[startCol.ID]); ok {
			item.StartAt = &value
		}
	}
	if endCol != nil {
		if value, ok := parseItemDate(item.Values[endCol.ID]); ok {
			item.DueAt = &value
		}
	}
}

// BackfillItemDates fills startAt/dueAt for legacy items and item versions for
// documents created before optimistic locking was introduced.
func (s *Server) BackfillItemDates(ctx context.Context) error {
	cursor, err := s.db.Database.Collection("boards").Find(ctx, bson.M{})
	if err != nil {
		return err
	}
	boards := []models.Board{}
	if err := cursor.All(ctx, &boards); err != nil {
		return err
	}
	for i := range boards {
		board := &boards[i]
		itemCursor, err := s.db.Database.Collection("items").Find(ctx, bson.M{
			"boardId": board.ID,
			"$or": []bson.M{
				{"startAt": bson.M{"$exists": false}},
				{"dueAt": bson.M{"$exists": false}},
			},
		}, options.Find().SetProjection(bson.M{"_id": 1, "values": 1}))
		if err != nil {
			return err
		}
		items := []models.Item{}
		if err := itemCursor.All(ctx, &items); err != nil {
			return err
		}
		for j := range items {
			applyItemDates(board, &items[j])
			set := bson.M{"startAt": items[j].StartAt, "dueAt": items[j].DueAt}
			if _, err := s.db.Database.Collection("items").UpdateOne(ctx, bson.M{"_id": items[j].ID}, bson.M{"$set": set}); err != nil {
				return err
			}
		}
	}
	_, err = s.db.Database.Collection("items").UpdateMany(ctx,
		bson.M{"version": bson.M{"$exists": false}},
		bson.M{"$set": bson.M{"version": 0}},
	)
	return err
}
