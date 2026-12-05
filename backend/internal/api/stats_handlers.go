package api

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"friday/backend/internal/models"
)

type BoardItem struct {
	models.Item
	BoardName    string          `json:"boardName"`
	BoardColor   string          `json:"boardColor"`
	BoardIcon    string          `json:"boardIcon"`
	BoardColumns []models.Column `json:"boardColumns"`
}

type BoardActivityItem struct {
	models.Activity
	BoardName  string `json:"boardName"`
	BoardColor string `json:"boardColor"`
}

func (s *Server) listUsers(w http.ResponseWriter, r *http.Request) {
	a := authFrom(r)
	memberships, err := s.listUserMemberships(r.Context(), a.User.ID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load people")
		return
	}
	wsFilter, err := s.workspaceIDFromQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	allowed := map[primitive.ObjectID]bool{}
	workspaceIDs := []primitive.ObjectID{}
	for _, m := range memberships {
		if wsFilter != nil && m.WorkspaceID != *wsFilter {
			continue
		}
		allowed[m.WorkspaceID] = true
		workspaceIDs = append(workspaceIDs, m.WorkspaceID)
	}
	if wsFilter != nil && !allowed[*wsFilter] {
		writeError(w, http.StatusForbidden, "you are not a member of this workspace")
		return
	}
	if len(workspaceIDs) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"users": []models.User{}})
		return
	}
	wmDocs := []models.WorkspaceMember{}
	cur, err := s.workspaceMembers().Find(r.Context(), bson.M{"workspaceId": bson.M{"$in": workspaceIDs}})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load people")
		return
	}
	_ = cur.All(r.Context(), &wmDocs)
	userIDs := []primitive.ObjectID{}
	seen := map[primitive.ObjectID]bool{}
	for _, m := range wmDocs {
		if !seen[m.UserID] {
			seen[m.UserID] = true
			userIDs = append(userIDs, m.UserID)
		}
	}
	users := []models.User{}
	cur, err = s.auth.Users().Find(r.Context(), bson.M{"_id": bson.M{"$in": userIDs}}, options.Find().SetSort(bson.D{{Key: "name", Value: 1}}))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load people")
		return
	}
	_ = cur.All(r.Context(), &users)
	for i := range users {
		users[i].OIDCConnected = users[i].OIDCIssuer != ""
	}
	writeJSON(w, http.StatusOK, map[string]any{"users": users})
}

func (s *Server) myItems(w http.ResponseWriter, r *http.Request) {
	a := authFrom(r)
	wsFilter, err := s.workspaceIDFromQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	boards, err := s.accessibleBoards(r.Context(), a.User.ID, wsFilter)
	if err != nil {
		if errors.Is(err, errForbidden) {
			writeError(w, http.StatusForbidden, "you are not a member of this workspace")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load your work")
		return
	}
	boardMap := make(map[primitive.ObjectID]*models.Board, len(boards))
	boardIDs := make([]primitive.ObjectID, 0, len(boards))
	for i := range boards {
		boardMap[boards[i].ID] = &boards[i]
		boardIDs = append(boardIDs, boards[i].ID)
	}
	if len(boardIDs) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"items": []BoardItem{}, "total": 0, "limit": 50, "offset": 0})
		return
	}
	limit := 50
	if raw := r.URL.Query().Get("limit"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil {
			limit = parsed
		}
	}
	if limit < 1 {
		limit = 1
	}
	if limit > 1000 {
		limit = 1000
	}
	offset := 0
	if raw := r.URL.Query().Get("offset"); raw != "" {
		if parsed, err := strconv.Atoi(raw); err == nil && parsed > 0 {
			offset = parsed
		}
	}
	filter := bson.M{
		"boardId":   bson.M{"$in": boardIDs},
		"deletedAt": nil,
		"assignees": a.User.ID.Hex(),
	}
	total, err := s.db.Database.Collection("items").CountDocuments(r.Context(), filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not count your work")
		return
	}
	cur, err := s.db.Database.Collection("items").Find(r.Context(), filter,
		options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}).SetSkip(int64(offset)).SetLimit(int64(limit)),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load your work")
		return
	}
	items := []models.Item{}
	if err := cur.All(r.Context(), &items); err != nil {
		writeError(w, http.StatusInternalServerError, "could not load your work")
		return
	}
	out := make([]BoardItem, 0, len(items))
	for _, it := range items {
		b := boardMap[it.BoardID]
		if b == nil {
			continue
		}
		out = append(out, BoardItem{Item: it, BoardName: b.Name, BoardColor: b.Color, BoardIcon: b.Icon, BoardColumns: b.Columns})
	}
	writeJSON(w, http.StatusOK, map[string]any{"items": out, "total": total, "limit": limit, "offset": offset})
}

func (s *Server) dashboard(w http.ResponseWriter, r *http.Request) {
	a := authFrom(r)
	wsFilter, err := s.workspaceIDFromQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	boards, err := s.accessibleBoards(r.Context(), a.User.ID, wsFilter)
	if err != nil {
		if errors.Is(err, errForbidden) {
			writeError(w, http.StatusForbidden, "you are not a member of this workspace")
			return
		}
		writeError(w, http.StatusInternalServerError, "could not load dashboard")
		return
	}
	// Sort most recently updated first.
	sort.Slice(boards, func(i, j int) bool { return boards[i].UpdatedAt.After(boards[j].UpdatedAt) })
	boardMap := make(map[primitive.ObjectID]*models.Board, len(boards))
	boardIDs := make([]primitive.ObjectID, 0, len(boards))
	for i := range boards {
		boardMap[boards[i].ID] = &boards[i]
		boardIDs = append(boardIDs, boards[i].ID)
	}

	total, done, inProgress, mine := int64(0), int64(0), int64(0), int64(0)
	myBoardItems := []BoardItem{}
	summaries := []models.BoardSummary{}
	activity := []BoardActivityItem{}
	if len(boardIDs) > 0 {
		scope := bson.M{"boardId": bson.M{"$in": boardIDs}, "deletedAt": nil}
		items := s.db.Database.Collection("items")
		total, _ = items.CountDocuments(r.Context(), scope)
		done, _ = items.CountDocuments(r.Context(), bson.M{
			"boardId":   bson.M{"$in": boardIDs},
			"deletedAt": nil,
			"done":      true,
		})
		inProgress, _ = items.CountDocuments(r.Context(), bson.M{
			"boardId":    bson.M{"$in": boardIDs},
			"deletedAt":  nil,
			"inProgress": true,
		})
		userID := a.User.ID.Hex()
		mine, _ = items.CountDocuments(r.Context(), bson.M{
			"boardId":   bson.M{"$in": boardIDs},
			"deletedAt": nil,
			"assignees": userID,
		})
		cursor, err := items.Find(r.Context(), bson.M{
			"boardId":   bson.M{"$in": boardIDs},
			"deletedAt": nil,
			"assignees": userID,
		}, options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}).SetLimit(5))
		if err == nil {
			recent := []models.Item{}
			_ = cursor.All(r.Context(), &recent)
			for _, it := range recent {
				b := boardMap[it.BoardID]
				if b == nil {
					continue
				}
				myBoardItems = append(myBoardItems, BoardItem{Item: it, BoardName: b.Name, BoardColor: b.Color, BoardIcon: b.Icon, BoardColumns: b.Columns})
			}
		}

		cur, err := items.Aggregate(r.Context(), mongo.Pipeline{
			{{Key: "$match", Value: bson.M{"boardId": bson.M{"$in": boardIDs}, "deletedAt": nil}}},
			{{Key: "$group", Value: bson.M{
				"_id":   "$boardId",
				"total": bson.M{"$sum": 1},
				"done":  bson.M{"$sum": bson.M{"$cond": []any{"$done", 1, 0}}},
			}}},
		})
		if err == nil {
			type boardCount struct {
				ID    primitive.ObjectID `bson:"_id"`
				Total int                `bson:"total"`
				Done  int                `bson:"done"`
			}
			counts := []boardCount{}
			_ = cur.All(r.Context(), &counts)
			byID := make(map[primitive.ObjectID]boardCount, len(counts))
			for _, count := range counts {
				byID[count.ID] = count
			}
			for i := range boards {
				count := byID[boards[i].ID]
				summaries = append(summaries, models.BoardSummary{Board: boards[i], ItemCount: count.Total, DoneCount: count.Done})
			}
		}

		cur, err = s.db.Database.Collection("activities").Find(r.Context(),
			bson.M{"boardId": bson.M{"$in": boardIDs}},
			options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(10),
		)
		if err == nil {
			acts := []models.Activity{}
			_ = cur.All(r.Context(), &acts)
			for _, act := range acts {
				b := boardMap[act.BoardID]
				if b == nil {
					continue
				}
				activity = append(activity, BoardActivityItem{Activity: act, BoardName: b.Name, BoardColor: b.Color})
			}
		}
	}
	if len(summaries) > 6 {
		summaries = summaries[:6]
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"stats": map[string]int64{
			"boards":     int64(len(boards)),
			"items":      total,
			"myItems":    mine,
			"inProgress": inProgress,
			"done":       done,
		},
		"boards":   summaries,
		"myItems":  myBoardItems,
		"activity": activity,
	})
}

func (s *Server) search(w http.ResponseWriter, r *http.Request) {
	a := authFrom(r)
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	if len([]rune(q)) < 1 {
		writeJSON(w, http.StatusOK, map[string]any{"results": []any{}})
		return
	}
	if len([]rune(q)) > 100 {
		q = string([]rune(q)[:100])
	}
	wsFilter, err := s.workspaceIDFromQuery(r)
	if err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	boards, err := s.accessibleBoards(r.Context(), a.User.ID, wsFilter)
	if err != nil {
		if errors.Is(err, errForbidden) {
			writeError(w, http.StatusForbidden, "you are not a member of this workspace")
			return
		}
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	boardMap := make(map[primitive.ObjectID]*models.Board, len(boards))
	boardIDs := make([]primitive.ObjectID, 0, len(boards))
	for i := range boards {
		boardMap[boards[i].ID] = &boards[i]
		boardIDs = append(boardIDs, boards[i].ID)
	}
	results := []map[string]any{}
	if len(boardIDs) == 0 {
		writeJSON(w, http.StatusOK, map[string]any{"results": results})
		return
	}
	filter := bson.M{
		"boardId":   bson.M{"$in": boardIDs},
		"deletedAt": nil,
		"name":      bson.M{"$regex": regexp.QuoteMeta(q), "$options": "i"},
	}
	cur, err := s.db.Database.Collection("items").Find(r.Context(), filter,
		options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}).SetLimit(25),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "search failed")
		return
	}
	items := []models.Item{}
	_ = cur.All(r.Context(), &items)
	for _, it := range items {
		b := boardMap[it.BoardID]
		if b == nil {
			continue
		}
		results = append(results, map[string]any{
			"itemId":     it.ID.Hex(),
			"name":       it.Name,
			"boardId":    b.ID.Hex(),
			"boardName":  b.Name,
			"boardColor": b.Color,
			"boardIcon":  b.Icon,
			"updatedAt":  it.UpdatedAt,
		})
	}
	writeJSON(w, http.StatusOK, map[string]any{"results": results})
}

// ---------- helpers ----------

func (s *Server) loadWorkspace(ctx context.Context, userID primitive.ObjectID, workspaceFilter *primitive.ObjectID) (map[primitive.ObjectID]*models.Board, []models.Item, error) {
	boards, err := s.accessibleBoards(ctx, userID, workspaceFilter)
	if err != nil {
		return nil, nil, err
	}
	boardMap := make(map[primitive.ObjectID]*models.Board, len(boards))
	boardIDs := make([]primitive.ObjectID, 0, len(boards))
	for i := range boards {
		boardMap[boards[i].ID] = &boards[i]
		boardIDs = append(boardIDs, boards[i].ID)
	}
	if len(boardIDs) == 0 {
		return boardMap, []models.Item{}, nil
	}
	items := []models.Item{}
	cur, err := s.db.Database.Collection("items").Find(ctx, bson.M{"boardId": bson.M{"$in": boardIDs}, "deletedAt": nil}, options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}))
	if err != nil {
		return nil, nil, err
	}
	if err := cur.All(ctx, &items); err != nil {
		return nil, nil, err
	}
	return boardMap, items, nil
}

func itemAssignedTo(board *models.Board, item *models.Item, userID string) bool {
	for _, col := range board.Columns {
		if col.Type != "people" {
			continue
		}
		raw, ok := item.Values[col.ID]
		if !ok {
			continue
		}
		switch val := raw.(type) {
		case []string:
			for _, id := range val {
				if id == userID {
					return true
				}
			}
		case []any:
			for _, x := range val {
				if id, ok := x.(string); ok && id == userID {
					return true
				}
			}
		case primitive.A:
			for _, x := range val {
				if id, ok := x.(string); ok && id == userID {
					return true
				}
			}
		case string:
			if val == userID {
				return true
			}
		}
	}
	return false
}
