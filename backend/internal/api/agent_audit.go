package api

import (
	"context"
	"net/http"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"

	"friday/backend/internal/ai"
	"friday/backend/internal/models"
)

const agentToolContentLimit = 64000

func (s *Server) agentConversations() *mongo.Collection {
	return s.db.Database.Collection("agent_conversations")
}

func (s *Server) agentMessages() *mongo.Collection {
	return s.db.Database.Collection("agent_messages")
}

func (s *Server) createAgentConversation(ctx context.Context, user *models.User, workspaceID, boardID primitive.ObjectID, systemPrompt, title string) (*models.AgentConversation, error) {
	now := time.Now()
	conversation := &models.AgentConversation{
		ID:           primitive.NewObjectID(),
		WorkspaceID:  workspaceID,
		BoardID:      boardID,
		UserID:       user.ID,
		UserName:     user.Name,
		UserEmail:    user.Email,
		Title:        truncateRunes(title, 120),
		Provider:     "openai-compatible",
		SystemPrompt: truncateRunes(systemPrompt, 8000),
		CreatedAt:    now,
		UpdatedAt:    now,
	}
	if _, err := s.agentConversations().InsertOne(ctx, conversation); err != nil {
		return nil, err
	}
	return conversation, nil
}

func (s *Server) updateAgentConversation(ctx context.Context, conversation *models.AgentConversation, patch bson.M) {
	if len(patch) == 0 {
		return
	}
	patch["updatedAt"] = time.Now()
	_, _ = s.agentConversations().UpdateOne(ctx, bson.M{"_id": conversation.ID}, bson.M{"$set": patch})
}

type agentMessageInput struct {
	Role       string
	Content    string
	ToolCalls  []models.AgentToolCall
	ToolCallID string
	Name       string
	ActionIDs  []primitive.ObjectID
	Usage      ai.Usage
}

func (s *Server) appendAgentMessage(ctx context.Context, conversation *models.AgentConversation, input agentMessageInput) {
	message := models.AgentMessage{
		ID:               primitive.NewObjectID(),
		ConversationID:   conversation.ID,
		WorkspaceID:      conversation.WorkspaceID,
		BoardID:          conversation.BoardID,
		UserID:           conversation.UserID,
		Role:             input.Role,
		Content:          truncateRunes(input.Content, 8000),
		ToolCalls:        input.ToolCalls,
		ToolCallID:       input.ToolCallID,
		Name:             input.Name,
		ActionIDs:        input.ActionIDs,
		PromptTokens:     input.Usage.PromptTokens,
		CompletionTokens: input.Usage.CompletionTokens,
		CreatedAt:        time.Now(),
	}
	_, _ = s.agentMessages().InsertOne(ctx, message)
	_, _ = s.agentConversations().UpdateOne(ctx, bson.M{"_id": conversation.ID}, bson.M{
		"$inc": bson.M{"messageCount": 1},
		"$set": bson.M{"updatedAt": time.Now()},
	})
}

func (s *Server) loadAgentHistory(ctx context.Context, conversationID primitive.ObjectID, limit int) []ai.Message {
	if limit <= 0 {
		limit = 10
	}
	messages := []models.AgentMessage{}
	cur, err := s.agentMessages().Find(ctx, bson.M{
		"conversationId": conversationID,
		"role":           bson.M{"$in": []string{"user", "assistant"}},
		"content":        bson.M{"$ne": ""},
	}, options.Find().SetSort(bson.D{{Key: "createdAt", Value: -1}}).SetLimit(int64(limit)))
	if err != nil {
		return nil
	}
	_ = cur.All(ctx, &messages)
	out := make([]ai.Message, 0, len(messages))
	for i := len(messages) - 1; i >= 0; i-- {
		out = append(out, ai.Message{Role: messages[i].Role, Content: messages[i].Content})
	}
	return out
}

func (s *Server) listBoardAgentConversations(w http.ResponseWriter, r *http.Request) {
	boardID, ok := pathObjectID(w, r, "boardID")
	if !ok {
		return
	}
	if _, access, ok := s.requireBoardAccess(w, r, boardID, "admin"); !ok || !access.CanAdmin {
		return
	}
	conversations := []models.AgentConversation{}
	cur, err := s.agentConversations().Find(r.Context(), bson.M{"boardId": boardID},
		options.Find().SetSort(bson.D{{Key: "updatedAt", Value: -1}}).SetLimit(50))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load agent conversations")
		return
	}
	_ = cur.All(r.Context(), &conversations)
	writeJSON(w, http.StatusOK, map[string]any{"conversations": conversations})
}

func (s *Server) getAgentConversation(w http.ResponseWriter, r *http.Request) {
	conversationID, err := primitive.ObjectIDFromHex(r.PathValue("conversationID"))
	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid conversation id")
		return
	}
	var conversation models.AgentConversation
	if err := s.agentConversations().FindOne(r.Context(), bson.M{"_id": conversationID}).Decode(&conversation); err != nil {
		writeError(w, http.StatusNotFound, "conversation not found")
		return
	}
	a := authFrom(r)
	if conversation.UserID != a.User.ID {
		if conversation.BoardID == primitive.NilObjectID {
			writeError(w, http.StatusForbidden, "you do not have access to this conversation")
			return
		}
		if _, access, ok := s.requireBoardAccess(w, r, conversation.BoardID, "admin"); !ok || !access.CanAdmin {
			return
		}
	}
	messages := []models.AgentMessage{}
	cur, err := s.agentMessages().Find(r.Context(), bson.M{"conversationId": conversation.ID},
		options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
	if err != nil {
		writeError(w, http.StatusInternalServerError, "could not load conversation")
		return
	}
	_ = cur.All(r.Context(), &messages)
	actionIDs := []primitive.ObjectID{}
	for _, message := range messages {
		actionIDs = append(actionIDs, message.ActionIDs...)
	}
	actions := []models.AgentAction{}
	if len(actionIDs) > 0 {
		actionCur, err := s.agentActions().Find(r.Context(), bson.M{"_id": bson.M{"$in": actionIDs}},
			options.Find().SetSort(bson.D{{Key: "createdAt", Value: 1}}))
		if err == nil {
			_ = actionCur.All(r.Context(), &actions)
		}
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"conversation": conversation,
		"messages":     messages,
		"actions":      actions,
	})
}
