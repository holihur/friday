package api

import (
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"

	"friday/backend/internal/models"
)

func workspaceTrashFilter(workspaceID primitive.ObjectID, userID primitive.ObjectID, canManageAll bool) bson.M {
	filter := bson.M{"workspaceId": workspaceID, "deletedAt": bson.M{"$ne": nil}}
	if !canManageAll {
		filter["$or"] = []bson.M{
			{"ownerId": userID},
			{"members": bson.M{"$elemMatch": bson.M{"userId": userID, "role": "admin"}}},
		}
	}
	return filter
}

func (s *Server) listWorkspaceTrash(w http.ResponseWriter, r *http.Request) {
	wsID, ok := pathObjectID(w, r, "workspaceID")
	if !ok {
		return
	}
	role, ok := s.requireWorkspaceRole(w, r, wsID, WorkspaceRoleMember)
	if !ok {
		return
	}
	a := authFrom(r)
	canManageAll := role == WorkspaceRoleOwner || role == WorkspaceRoleAdmin
	boards := []models.Board{}
	cur, err := s.db.Database.Collection("boards").Find(r.Context(),
		workspaceTrashFilter(wsID, a.User.ID, canManageAll),
		options.Find().SetSort(bson.D{{Key: "deletedAt", Value: -1}}).SetLimit(100),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load deleted boards")
		return
	}
	_ = cur.All(r.Context(), &boards)
	writeJSON(w, http.StatusOK, map[string]any{"boards": boards})
}

func (s *Server) restoreWorkspaceTrash(w http.ResponseWriter, r *http.Request) {
	wsID, ok := pathObjectID(w, r, "workspaceID")
	if !ok {
		return
	}
	var req struct {
		BoardIDs []string `json:"boardIds"`
	}
	if !decodeJSON(w, r, &req) {
		return
	}
	role, ok := s.requireWorkspaceRole(w, r, wsID, WorkspaceRoleMember)
	if !ok {
		return
	}
	a := authFrom(r)
	canManageAll := role == WorkspaceRoleOwner || role == WorkspaceRoleAdmin
	ids := make([]primitive.ObjectID, 0, len(req.BoardIDs))
	for _, raw := range req.BoardIDs {
		if id, err := primitive.ObjectIDFromHex(raw); err == nil {
			ids = append(ids, id)
		}
	}
	if len(ids) == 0 {
		writeError(w, http.StatusBadRequest, "boardIds is required")
		return
	}
	filter := workspaceTrashFilter(wsID, a.User.ID, canManageAll)
	filter["_id"] = bson.M{"$in": ids}
	res, err := s.db.Database.Collection("boards").UpdateMany(r.Context(), filter, bson.M{
		"$unset": bson.M{"deletedAt": ""},
		"$set":   bson.M{"updatedAt": time.Now()},
		"$inc":   bson.M{"version": 1},
	})
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not restore boards")
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{"restored": res.ModifiedCount})
}
