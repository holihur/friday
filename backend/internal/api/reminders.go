package api

import (
	"context"
	"fmt"
	"html"
	"log/slog"
	"strings"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo/options"

	"friday/backend/internal/mail"
	"friday/backend/internal/models"
)

// RunDueReminders periodically notifies assignees about items that are due
// today, tomorrow or already overdue. Notifications are deduped per item,
// user and due date.
func (s *Server) RunDueReminders(ctx context.Context, interval time.Duration) {
	if interval <= 0 {
		interval = 6 * time.Hour
	}
	s.sendDueReminders(ctx)
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			s.sendDueReminders(ctx)
		}
	}
}

func (s *Server) sendDueReminders(ctx context.Context) {
	boards := []models.Board{}
	cursor, err := s.db.Database.Collection("boards").Find(ctx, bson.M{"deletedAt": nil})
	if err != nil {
		slog.Warn("due reminders: could not load boards", "error", err)
		return
	}
	if err := cursor.All(ctx, &boards); err != nil {
		return
	}
	users := []models.User{}
	userCursor, err := s.auth.Users().Find(ctx, bson.M{})
	if err != nil {
		return
	}
	if err := userCursor.All(ctx, &users); err != nil {
		return
	}
	userByID := make(map[primitive.ObjectID]*models.User, len(users))
	for i := range users {
		userByID[users[i].ID] = &users[i]
	}
	now := time.Now().UTC().Truncate(24 * time.Hour)
	notifications := s.db.Database.Collection("notifications")
	digests := map[primitive.ObjectID][]string{}

	for i := range boards {
		board := &boards[i]
		_, endCol := scheduleDateColumns(board)
		if endCol == nil {
			continue
		}
		items := []models.Item{}
		itemCursor, err := s.db.Database.Collection("items").Find(ctx, bson.M{
			"boardId":     board.ID,
			"deletedAt":   nil,
			"assignees.0": bson.M{"$exists": true},
		}, options.Find().SetProjection(bson.M{"_id": 1, "name": 1, "values": 1, "assignees": 1}))
		if err != nil {
			continue
		}
		if err := itemCursor.All(ctx, &items); err != nil {
			continue
		}
		for j := range items {
			item := &items[j]
			due, ok := parseItemDate(item.Values[endCol.ID])
			if !ok {
				continue
			}
			days := int(due.Sub(now).Hours() / 24)
			if days > 1 {
				continue
			}
			dueKey := due.Format("2006-01-02")
			for _, raw := range item.Assignees {
				userID, err := primitive.ObjectIDFromHex(raw)
				if err != nil {
					continue
				}
				user := userByID[userID]
				if user == nil || !notificationEnabled(user, "due") {
					continue
				}
				count, _ := notifications.CountDocuments(ctx, bson.M{
					"userId": userID,
					"itemId": item.ID,
					"type":   "due",
					"body":   dueKey,
				})
				if count > 0 {
					continue
				}
				digests[userID] = append(digests[userID], fmt.Sprintf("%s — due %s", item.Name, dueKey))
				_, _ = notifications.InsertOne(ctx, models.Notification{
					ID:          primitive.NewObjectID(),
					UserID:      userID,
					WorkspaceID: board.WorkspaceID,
					BoardID:     board.ID,
					ItemID:      item.ID,
					Type:        "due",
					BoardName:   board.Name,
					ItemName:    item.Name,
					Body:        dueKey,
					Read:        false,
					CreatedAt:   time.Now(),
				})
			}
		}
	}
	s.sendDueDigests(ctx, userByID, digests)
}

func (s *Server) sendDueDigests(ctx context.Context, users map[primitive.ObjectID]*models.User, digests map[primitive.ObjectID][]string) {
	if !s.mail.Enabled() {
		return
	}
	for userID, lines := range digests {
		user := users[userID]
		if user == nil || user.Email == "" || len(lines) == 0 {
			continue
		}
		subject := fmt.Sprintf("Friday: %d item%s due soon", len(lines), pluralSuffix(len(lines)))
		text := "Here is your Friday due-date digest:\n\n- " + strings.Join(lines, "\n- ") + "\n\nOpen Friday to review and update these items."
		var htmlLines strings.Builder
		for _, line := range lines {
			htmlLines.WriteString("<li>" + html.EscapeString(line) + "</li>")
		}
		body := "<p>Here is your Friday due-date digest:</p><ul>" + htmlLines.String() + "</ul><p>Open Friday to review and update these items.</p>"
		if err := s.mail.Send(ctx, mail.Message{To: user.Email, Subject: subject, Text: text, HTML: body}); err != nil {
			slog.Warn("due digest email failed", "user", user.Email, "error", err)
		}
	}
}

func pluralSuffix(count int) string {
	if count == 1 {
		return ""
	}
	return "s"
}
