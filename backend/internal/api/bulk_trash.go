package api

import (
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"

	"friday/backend/internal/models"
)

func (s *Server) bulkItems(w http.ResponseWriter, r *http.Request) {
	boardID, ok := pathObjectID(w, r, "boardID")
	if !ok {
		return
	}
	var req struct {
		ItemIDs []string       `json:"itemIds"`
		Action  string         `json:"action"`
		GroupID *string        `json:"groupId"`
		Values  map[string]any `json:"values"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	board, _, ok := s.requireBoardAccess(w, r, boardID, "write")
	if !ok {
		return
	}
	if len(req.ItemIDs) == 0 {
		writeError(w, http.StatusBadRequest, "itemIds is required")
		return
	}
	if len(req.ItemIDs) > 200 {
		writeError(w, http.StatusBadRequest, "too many items in one request")
		return
	}
	ids := make([]primitive.ObjectID, 0, len(req.ItemIDs))
	for _, raw := range req.ItemIDs {
		id, err := primitive.ObjectIDFromHex(raw)
		if err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		writeError(w, http.StatusBadRequest, "itemIds is invalid")
		return
	}
	items := []models.Item{}
	cur, err := s.db.Database.Collection("items").Find(r.Context(), bson.M{
		"_id":       bson.M{"$in": ids},
		"boardId":   boardID,
		"deletedAt": nil,
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load items")
		return
	}
	_ = cur.All(r.Context(), &items)
	if len(items) == 0 {
		writeError(w, http.StatusNotFound, "no matching items")
		return
	}

	a := authFrom(r)
	now := time.Now()
	switch req.Action {
	case "delete":
		deleted := make([]string, 0, len(items))
		for i := range items {
			_, _ = s.db.Database.Collection("items").UpdateOne(r.Context(),
				bson.M{"_id": items[i].ID},
				bson.M{"$set": bson.M{"deletedAt": now, "updatedAt": now}},
			)
			s.logActivity(r.Context(), boardID, items[i].ID, a.User, "deleted item", items[i].Name, "")
			deleted = append(deleted, items[i].ID.Hex())
		}
		removed := make(map[string]bool, len(deleted))
		for _, id := range deleted {
			removed[id] = true
		}
		s.removeDependencyReferences(r.Context(), boardID, removed)
		_, _ = s.db.Database.Collection("boards").UpdateOne(r.Context(), bson.M{"_id": boardID}, bson.M{"$set": bson.M{"updatedAt": now}})
		s.publishBoardEvent(r, boardID, "items.deleted", "")
		writeJSON(w, http.StatusOK, map[string]any{"action": "delete", "deletedIds": deleted})
	case "move":
		if req.GroupID == nil {
			writeError(w, http.StatusBadRequest, "groupId is required")
			return
		}
		groupID, err := primitive.ObjectIDFromHex(*req.GroupID)
		if err != nil {
			writeError(w, http.StatusBadRequest, "invalid groupId")
			return
		}
		var group models.Group
		if err := s.db.Database.Collection("groups").FindOne(r.Context(), bson.M{"_id": groupID, "boardId": boardID, "deletedAt": nil}).Decode(&group); err != nil {
			writeError(w, http.StatusBadRequest, "group does not belong to this board")
			return
		}
		res, err := s.db.Database.Collection("items").UpdateMany(r.Context(),
			bson.M{"_id": bson.M{"$in": ids}, "boardId": boardID},
			bson.M{"$set": bson.M{"groupId": groupID, "updatedAt": now}},
		)
		if err != nil {
			writeError(w, http.StatusInternalServerError, "could not move items")
			return
		}
		for i := range items {
			s.logActivity(r.Context(), boardID, items[i].ID, a.User, "moved item", items[i].Name, group.Title)
		}
		s.publishBoardEvent(r, boardID, "items.moved", "")
		writeJSON(w, http.StatusOK, map[string]any{"action": "move", "updated": res.ModifiedCount})
	case "set":
		validCols := map[string]string{}
		for _, column := range board.Columns {
			validCols[column.ID] = column.Title
		}
		updated := 0
		for i := range items {
			item := &items[i]
			if item.Values == nil {
				item.Values = map[string]any{}
			}
			oldAssignees := item.Assignees
			if oldAssignees == nil {
				oldAssignees = boardAssigneeIDs(board, item.Values)
			}
			wasDone := itemIsDone(board, item)
			set := bson.M{"updatedAt": now}
			unset := bson.M{}
			changed := []string{}
			for key, value := range req.Values {
				title, ok := validCols[key]
				if !ok {
					continue
				}
				if value == nil {
					delete(item.Values, key)
					unset["values."+key] = ""
				} else {
					item.Values[key] = value
					set["values."+key] = value
				}
				changed = append(changed, title)
			}
			if len(changed) == 0 {
				continue
			}
			newAssignees := boardAssigneeIDs(board, item.Values)
			if !sameStringSet(oldAssignees, newAssignees) {
				if len(newAssignees) == 0 {
					unset["assignees"] = ""
				} else {
					set["assignees"] = newAssignees
				}
			}
			item.Assignees = newAssignees
			nowDone := itemIsDone(board, item)
			item.Done = nowDone
			item.InProgress = itemInProgress(board, item)
			set["done"] = nowDone
			set["inProgress"] = item.InProgress
			if nowDone && !wasDone {
				set["completedAt"] = now
			}
			if !nowDone {
				unset["completedAt"] = ""
			}
			update := bson.M{"$set": set}
			if len(unset) > 0 {
				update["$unset"] = unset
			}
			if _, err := s.db.Database.Collection("items").UpdateOne(r.Context(), bson.M{"_id": item.ID}, update); err != nil {
				writeError(w, http.StatusInternalServerError, "could not update item")
				return
			}
			if added := addedStrings(oldAssignees, newAssignees); len(added) > 0 {
				s.notifyAssignees(r.Context(), board, item, a.User, added)
			}
			s.logActivity(r.Context(), boardID, item.ID, a.User, "updated item", item.Name, joinTitles(changed))
			updated++
		}
		s.publishBoardEvent(r, boardID, "items.updated", "")
		writeJSON(w, http.StatusOK, map[string]any{"action": "set", "updated": updated})
	default:
		writeError(w, http.StatusBadRequest, "unsupported bulk action")
	}
}

func joinTitles(values []string) string {
	out := ""
	seen := map[string]bool{}
	for _, value := range values {
		if seen[value] {
			continue
		}
		seen[value] = true
		if out != "" {
			out += ", "
		}
		out += value
	}
	return out
}

func (s *Server) listTrash(w http.ResponseWriter, r *http.Request) {
	boardID, ok := pathObjectID(w, r, "boardID")
	if !ok {
		return
	}
	board, _, ok := s.requireBoardAccess(w, r, boardID, "read")
	if !ok {
		return
	}
	items := []models.Item{}
	cur, _ := s.db.Database.Collection("items").Find(r.Context(),
		bson.M{"boardId": boardID, "deletedAt": bson.M{"$ne": nil}},
		options.Find().SetSort(bson.D{{Key: "deletedAt", Value: -1}}).SetLimit(200),
	)
	if cur != nil {
		_ = cur.All(r.Context(), &items)
	}
	groups := []models.Group{}
	cur, _ = s.db.Database.Collection("groups").Find(r.Context(),
		bson.M{"boardId": boardID, "deletedAt": bson.M{"$ne": nil}},
		options.Find().SetSort(bson.D{{Key: "deletedAt", Value: -1}}).SetLimit(100),
	)
	if cur != nil {
		_ = cur.All(r.Context(), &groups)
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": items, "groups": groups, "columns": board.DeletedColumns})
}

func (s *Server) restoreTrash(w http.ResponseWriter, r *http.Request) {
	boardID, ok := pathObjectID(w, r, "boardID")
	if !ok {
		return
	}
	var req struct {
		ItemIDs   []string `json:"itemIds"`
		GroupIDs  []string `json:"groupIds"`
		ColumnIDs []string `json:"columnIds"`
		Version   *int     `json:"version"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	board, _, ok := s.requireBoardAccess(w, r, boardID, "write")
	if !ok {
		return
	}
	if len(req.ColumnIDs) > 0 && req.Version != nil && *req.Version != board.Version {
		writeError(w, http.StatusConflict, "board was changed by someone else, reload and try again")
		return
	}
	itemIDs := make([]primitive.ObjectID, 0, len(req.ItemIDs))
	for _, raw := range req.ItemIDs {
		if id, err := primitive.ObjectIDFromHex(raw); err == nil {
			itemIDs = append(itemIDs, id)
		}
	}
	groupIDSet := map[primitive.ObjectID]bool{}
	groupIDs := make([]primitive.ObjectID, 0, len(req.GroupIDs))
	for _, raw := range req.GroupIDs {
		if id, err := primitive.ObjectIDFromHex(raw); err == nil && !groupIDSet[id] {
			groupIDSet[id] = true
			groupIDs = append(groupIDs, id)
		}
	}
	// Restoring an item must also bring back its group, otherwise it would stay invisible.
	if len(itemIDs) > 0 {
		cur, err := s.db.Database.Collection("items").Find(r.Context(),
			bson.M{"_id": bson.M{"$in": itemIDs}, "boardId": boardID},
			options.Find().SetProjection(bson.M{"groupId": 1}),
		)
		if err == nil {
			var docs []struct {
				GroupID primitive.ObjectID `bson:"groupId"`
			}
			_ = cur.All(r.Context(), &docs)
			for _, doc := range docs {
				if doc.GroupID != primitive.NilObjectID && !groupIDSet[doc.GroupID] {
					groupIDSet[doc.GroupID] = true
					groupIDs = append(groupIDs, doc.GroupID)
				}
			}
		}
	}
	restoredItems := int64(0)
	if len(itemIDs) > 0 {
		res, err := s.db.Database.Collection("items").UpdateMany(r.Context(),
			bson.M{"_id": bson.M{"$in": itemIDs}, "boardId": boardID},
			bson.M{"$unset": bson.M{"deletedAt": ""}, "$set": bson.M{"updatedAt": time.Now()}},
		)
		if err == nil {
			restoredItems = res.ModifiedCount
		}
	}
	restoredGroups := int64(0)
	if len(groupIDs) > 0 {
		res, err := s.db.Database.Collection("groups").UpdateMany(r.Context(),
			bson.M{"_id": bson.M{"$in": groupIDs}, "boardId": boardID},
			bson.M{"$unset": bson.M{"deletedAt": ""}, "$set": bson.M{"updatedAt": time.Now()}},
		)
		if err == nil {
			restoredGroups = res.ModifiedCount
		}
	}
	restoredColumns := int64(0)
	if len(req.ColumnIDs) > 0 {
		wanted := map[string]bool{}
		for _, raw := range req.ColumnIDs {
			wanted[raw] = true
		}
		restored := make([]models.Column, 0, len(wanted))
		stillDeleted := make([]models.Column, 0, len(board.DeletedColumns))
		for _, column := range board.DeletedColumns {
			if wanted[column.ID] {
				restored = append(restored, column)
			} else {
				stillDeleted = append(stillDeleted, column)
			}
		}
		if len(restored) > 0 {
			columns := append(append([]models.Column{}, board.Columns...), restored...)
			res, err := s.db.Database.Collection("boards").UpdateOne(r.Context(),
				bson.M{"_id": boardID, "version": board.Version},
				bson.M{"$set": bson.M{"columns": columns, "deletedColumns": stillDeleted, "updatedAt": time.Now()}, "$inc": bson.M{"version": 1}},
			)
			if err != nil {
				writeError(w, http.StatusInternalServerError, "could not restore column")
				return
			}
			if res.MatchedCount == 0 {
				writeError(w, http.StatusConflict, "board was changed by someone else, reload and try again")
				return
			}
			board.Columns = columns
			board.DeletedColumns = stillDeleted
			board.Version++
			restoredColumns = int64(len(restored))
			s.recomputeBoardItemFlags(r.Context(), board)
		}
	}
	if restoredItems > 0 || restoredGroups > 0 || restoredColumns > 0 {
		_, _ = s.db.Database.Collection("boards").UpdateOne(r.Context(), bson.M{"_id": boardID}, bson.M{"$set": bson.M{"updatedAt": time.Now()}})
		s.publishBoardEvent(r, boardID, "items.restored", "")
	}
	writeJSON(w, http.StatusOK, map[string]any{"restoredItems": restoredItems, "restoredGroups": restoredGroups, "restoredColumns": restoredColumns})
}
