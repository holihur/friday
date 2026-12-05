package api

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"friday/backend/internal/models"
)

func notificationEnabled(user *models.User, kind string) bool {
	prefs := user.NotificationPrefs
	if prefs == nil {
		return true
	}
	switch kind {
	case "assigned":
		return prefs.Assignments
	case "mentioned":
		return prefs.Mentions
	case "due":
		return prefs.Due
	}
	return true
}

func (s *Server) notifyAssignees(ctx context.Context, board *models.Board, item *models.Item, actor *models.User, recipients []string) {
	if actor == nil || len(recipients) == 0 {
		return
	}
	recipientIDs := make([]primitive.ObjectID, 0, len(recipients))
	for _, raw := range recipients {
		if userID, err := primitive.ObjectIDFromHex(raw); err == nil {
			recipientIDs = append(recipientIDs, userID)
		}
	}
	users := []models.User{}
	cur, _ := s.auth.Users().Find(ctx, bson.M{"_id": bson.M{"$in": recipientIDs}})
	if cur != nil {
		_ = cur.All(ctx, &users)
	}
	allowed := make(map[primitive.ObjectID]bool, len(users))
	for i := range users {
		allowed[users[i].ID] = notificationEnabled(&users[i], "assigned")
	}
	docs := make([]any, 0, len(recipients))
	seen := map[string]bool{}
	for _, raw := range recipients {
		if seen[raw] {
			continue
		}
		seen[raw] = true
		userID, err := primitive.ObjectIDFromHex(raw)
		if err != nil || userID == actor.ID || !allowed[userID] {
			continue
		}
		docs = append(docs, models.Notification{
			ID:          primitive.NewObjectID(),
			UserID:      userID,
			WorkspaceID: board.WorkspaceID,
			BoardID:     board.ID,
			ItemID:      item.ID,
			Type:        "assigned",
			ActorID:     actor.ID,
			ActorName:   actor.Name,
			ActorColor:  actor.AvatarColor,
			BoardName:   board.Name,
			ItemName:    item.Name,
			Read:        false,
			CreatedAt:   time.Now(),
		})
	}
	if len(docs) == 0 {
		return
	}
	_, _ = s.db.Database.Collection("notifications").InsertMany(ctx, docs)
}

func (s *Server) notifyMentions(ctx context.Context, board *models.Board, item *models.Item, actor *models.User, body string) {
	if actor == nil {
		return
	}
	lower := strings.ToLower(body)
	if !strings.Contains(lower, "@") {
		return
	}
	memberships := []models.WorkspaceMember{}
	cur, _ := s.workspaceMembers().Find(ctx, bson.M{"workspaceId": board.WorkspaceID})
	if cur != nil {
		_ = cur.All(ctx, &memberships)
	}
	ids := make([]primitive.ObjectID, 0, len(memberships))
	for _, member := range memberships {
		ids = append(ids, member.UserID)
	}
	if len(ids) == 0 {
		return
	}
	users := []models.User{}
	cur, _ = s.auth.Users().Find(ctx, bson.M{"_id": bson.M{"$in": ids}})
	if cur != nil {
		_ = cur.All(ctx, &users)
	}
	docs := make([]any, 0)
	for i := range users {
		user := &users[i]
		if user.ID == actor.ID || !notificationEnabled(user, "mentioned") {
			continue
		}
		local := strings.SplitN(user.Email, "@", 2)[0]
		handle := strings.ToLower(user.Name)
		if !strings.Contains(lower, "@"+handle) && !strings.Contains(lower, "@"+strings.ToLower(local)) {
			continue
		}
		docs = append(docs, models.Notification{
			ID:          primitive.NewObjectID(),
			UserID:      user.ID,
			WorkspaceID: board.WorkspaceID,
			BoardID:     board.ID,
			ItemID:      item.ID,
			Type:        "mentioned",
			ActorID:     actor.ID,
			ActorName:   actor.Name,
			ActorColor:  actor.AvatarColor,
			BoardName:   board.Name,
			ItemName:    item.Name,
			Body:        truncateRunes(body, 160),
			Read:        false,
			CreatedAt:   time.Now(),
		})
	}
	if len(docs) > 0 {
		_, _ = s.db.Database.Collection("notifications").InsertMany(ctx, docs)
	}
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max]) + "…"
}

func (s *Server) listNotifications(w http.ResponseWriter, r *http.Request) {
	a := authFrom(r)
	ctx := r.Context()
	notifications := []models.Notification{}
	cur, err := s.db.Database.Collection("notifications").Find(ctx,
		bson.M{"userId": a.User.ID},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(30),
	)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load notifications")
		return
	}
	_ = cur.All(ctx, &notifications)
	unread, _ := s.db.Database.Collection("notifications").CountDocuments(ctx, bson.M{"userId": a.User.ID, "read": false})
	writeJSON(w, http.StatusOK, map[string]any{"notifications": notifications, "unreadCount": unread})
}

func (s *Server) markNotificationsRead(w http.ResponseWriter, r *http.Request) {
	a := authFrom(r)
	var req struct {
		IDs []string `json:"ids"`
	}
	if r.ContentLength > 0 && !decodeJSON(w, r, &req) {
		return
	}
	filter := bson.M{"userId": a.User.ID, "read": false}
	if len(req.IDs) > 0 {
		ids := make([]primitive.ObjectID, 0, len(req.IDs))
		for _, raw := range req.IDs {
			id, err := primitive.ObjectIDFromHex(raw)
			if err == nil {
				ids = append(ids, id)
			}
		}
		filter["_id"] = bson.M{"$in": ids}
	}
	if _, err := s.db.Database.Collection("notifications").UpdateMany(r.Context(), filter, bson.M{"$set": bson.M{"read": true}}); err != nil {
		writeError(w, http.StatusInternalServerError, "could not update notifications")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func isNotFound(err error) bool {
	return errors.Is(err, mongo.ErrNoDocuments) || errors.Is(err, errNotFound)
}
