package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// ---------- Users ----------

type NotificationPrefs struct {
	Assignments bool `bson:"assignments" json:"assignments"`
	Mentions    bool `bson:"mentions" json:"mentions"`
	Due         bool `bson:"due" json:"due"`
}

type User struct {
	ID                primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Email             string             `bson:"email" json:"email"`
	Name              string             `bson:"name" json:"name"`
	AvatarColor       string             `bson:"avatarColor" json:"avatarColor"`
	PasswordHash      string             `bson:"passwordHash,omitempty" json:"-"`
	TOTPSecret        string             `bson:"totpSecret,omitempty" json:"-"`
	TOTPEnabled       bool               `bson:"totpEnabled" json:"totpEnabled"`
	TOTPRecoveryCodes []string           `bson:"totpRecoveryCodes,omitempty" json:"-"`
	OIDCIssuer        string             `bson:"oidcIssuer,omitempty" json:"oidcIssuer,omitempty"`
	OIDCSubject       string             `bson:"oidcSubject,omitempty" json:"-"`
	LastLoginAt       *time.Time         `bson:"lastLoginAt,omitempty" json:"lastLoginAt,omitempty"`
	CreatedAt         time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt         time.Time          `bson:"updatedAt" json:"updatedAt"`
	OIDCConnected     bool               `bson:"-" json:"oidcConnected"`
	NotificationPrefs *NotificationPrefs `bson:"notificationPrefs,omitempty" json:"notificationPrefs,omitempty"`
}

func (u *User) HasPassword() bool { return u.PasswordHash != "" }

// ---------- AI / BYOK ----------

type UserAIConfig struct {
	ID              primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID          primitive.ObjectID `bson:"userId" json:"userId"`
	Provider        string             `bson:"provider" json:"provider"`
	BaseURL         string             `bson:"baseUrl" json:"baseUrl"`
	Model           string             `bson:"model" json:"model"`
	APIKeyEncrypted string             `bson:"apiKeyEncrypted" json:"-"`
	APIKeyLast4     string             `bson:"apiKeyLast4" json:"apiKeyLast4"`
	CreatedAt       time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt       time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type AgentChange struct {
	Field string `bson:"field" json:"field"`
	Value string `bson:"value" json:"value"`
}

type AgentActionPayload struct {
	BoardID  primitive.ObjectID `bson:"boardId" json:"boardId"`
	GroupID  primitive.ObjectID `bson:"groupId,omitempty" json:"groupId,omitempty"`
	ItemID   primitive.ObjectID `bson:"itemId,omitempty" json:"itemId,omitempty"`
	ItemName string             `bson:"itemName" json:"itemName"`
	Values   map[string]any     `bson:"values,omitempty" json:"values,omitempty"`
	Changes  []AgentChange      `bson:"changes,omitempty" json:"changes,omitempty"`
}

type AgentAction struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      primitive.ObjectID `bson:"userId" json:"userId"`
	WorkspaceID primitive.ObjectID `bson:"workspaceId" json:"workspaceId"`
	BoardID     primitive.ObjectID `bson:"boardId,omitempty" json:"boardId,omitempty"`
	Type        string             `bson:"type" json:"type"`
	Summary     string             `bson:"summary" json:"summary"`
	Payload     AgentActionPayload `bson:"payload" json:"payload"`
	Status      string             `bson:"status" json:"status"`
	Error       string             `bson:"error,omitempty" json:"error,omitempty"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	ExecutedAt  *time.Time         `bson:"executedAt,omitempty" json:"executedAt,omitempty"`
}

// ---------- Sessions & tokens ----------

type Session struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	TokenHash string             `bson:"tokenHash" json:"-"`
	UserID    primitive.ObjectID `bson:"userId" json:"userId"`
	UserAgent string             `bson:"userAgent,omitempty" json:"userAgent,omitempty"`
	IP        string             `bson:"ip,omitempty" json:"ip,omitempty"`
	ExpiresAt time.Time          `bson:"expiresAt" json:"expiresAt"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

type PersonalAccessToken struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID     primitive.ObjectID `bson:"userId" json:"userId"`
	Name       string             `bson:"name" json:"name"`
	Prefix     string             `bson:"prefix" json:"prefix"`
	TokenHash  string             `bson:"tokenHash" json:"-"`
	Scopes     []string           `bson:"scopes" json:"scopes"`
	ExpiresAt  *time.Time         `bson:"expiresAt,omitempty" json:"expiresAt,omitempty"`
	LastUsedAt *time.Time         `bson:"lastUsedAt,omitempty" json:"lastUsedAt,omitempty"`
	CreatedAt  time.Time          `bson:"createdAt" json:"createdAt"`
}

type PasswordResetToken struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	UserID    primitive.ObjectID `bson:"userId"`
	TokenHash string             `bson:"tokenHash"`
	ExpiresAt time.Time          `bson:"expiresAt"`
	CreatedAt time.Time          `bson:"createdAt"`
}

type LoginChallenge struct {
	ID        primitive.ObjectID `bson:"_id,omitempty"`
	TokenHash string             `bson:"tokenHash"`
	UserID    primitive.ObjectID `bson:"userId"`
	Attempts  int                `bson:"attempts"`
	ExpiresAt time.Time          `bson:"expiresAt"`
	CreatedAt time.Time          `bson:"createdAt"`
}

// ---------- Boards ----------

type BoardMember struct {
	UserID primitive.ObjectID `bson:"userId" json:"userId"`
	Role   string             `bson:"role" json:"role"`
}

type Label struct {
	ID    string `bson:"id" json:"id"`
	Name  string `bson:"name" json:"name"`
	Color string `bson:"color" json:"color"`
}

type Column struct {
	ID     string  `bson:"id" json:"id"`
	Title  string  `bson:"title" json:"title"`
	Type   string  `bson:"type" json:"type"`
	Width  int     `bson:"width" json:"width"`
	Labels []Label `bson:"labels,omitempty" json:"labels,omitempty"`
}

type Board struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID    primitive.ObjectID `bson:"workspaceId,omitempty" json:"workspaceId"`
	Name           string             `bson:"name" json:"name"`
	Description    string             `bson:"description" json:"description"`
	Color          string             `bson:"color" json:"color"`
	Icon           string             `bson:"icon" json:"icon"`
	Visibility     string             `bson:"visibility,omitempty" json:"visibility"`
	OwnerID        primitive.ObjectID `bson:"ownerId" json:"ownerId"`
	Members        []BoardMember      `bson:"members" json:"members"`
	Columns        []Column           `bson:"columns" json:"columns"`
	DeletedColumns []Column           `bson:"deletedColumns,omitempty" json:"deletedColumns,omitempty"`
	Version        int                `bson:"version" json:"version"`
	CreatedAt      time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt      time.Time          `bson:"updatedAt" json:"updatedAt"`
	DeletedAt      *time.Time         `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
}

type Group struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	BoardID   primitive.ObjectID `bson:"boardId" json:"boardId"`
	Title     string             `bson:"title" json:"title"`
	Color     string             `bson:"color" json:"color"`
	Position  float64            `bson:"position" json:"position"`
	Collapsed bool               `bson:"collapsed" json:"collapsed"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updatedAt"`
	DeletedAt *time.Time         `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
}

type ItemSchedule struct {
	Start string `json:"start"`
	End   string `json:"end"`
	Auto  bool   `json:"auto"`
}

type Item struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	BoardID     primitive.ObjectID `bson:"boardId" json:"boardId"`
	GroupID     primitive.ObjectID `bson:"groupId" json:"groupId"`
	Name        string             `bson:"name" json:"name"`
	Position    float64            `bson:"position" json:"position"`
	Values      map[string]any     `bson:"values" json:"values"`
	Assignees   []string           `bson:"assignees" json:"assignees"`
	StartAt     *time.Time         `bson:"startAt,omitempty" json:"startAt,omitempty"`
	DueAt       *time.Time         `bson:"dueAt,omitempty" json:"dueAt,omitempty"`
	Done        bool               `bson:"done" json:"done"`
	InProgress  bool               `bson:"inProgress" json:"inProgress"`
	Version     int                `bson:"version" json:"version"`
	CreatedBy   primitive.ObjectID `bson:"createdBy" json:"createdBy"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt"`
	DeletedAt   *time.Time         `bson:"deletedAt,omitempty" json:"deletedAt,omitempty"`
	CompletedAt *time.Time         `bson:"completedAt,omitempty" json:"completedAt,omitempty"`

	// Schedule is a read-time finish-to-start projection. It is never stored.
	Schedule *ItemSchedule `bson:"-" json:"schedule,omitempty"`
}

type Comment struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	ItemID      primitive.ObjectID `bson:"itemId" json:"itemId"`
	BoardID     primitive.ObjectID `bson:"boardId" json:"boardId"`
	UserID      primitive.ObjectID `bson:"userId" json:"userId"`
	AuthorName  string             `bson:"authorName" json:"authorName"`
	AuthorColor string             `bson:"authorColor" json:"authorColor"`
	Body        string             `bson:"body" json:"body"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}

type Activity struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	BoardID   primitive.ObjectID `bson:"boardId" json:"boardId"`
	ItemID    primitive.ObjectID `bson:"itemId,omitempty" json:"itemId,omitempty"`
	UserID    primitive.ObjectID `bson:"userId" json:"userId"`
	UserName  string             `bson:"userName" json:"userName"`
	UserColor string             `bson:"userColor" json:"userColor"`
	Action    string             `bson:"action" json:"action"`
	ItemName  string             `bson:"itemName,omitempty" json:"itemName,omitempty"`
	Detail    string             `bson:"detail,omitempty" json:"detail,omitempty"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
}

// ---------- Workspaces ----------

type Workspace struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Name      string             `bson:"name" json:"name"`
	Slug      string             `bson:"slug" json:"slug"`
	OwnerID   primitive.ObjectID `bson:"ownerId" json:"ownerId"`
	CreatedAt time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type WorkspaceMember struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID primitive.ObjectID `bson:"workspaceId" json:"workspaceId"`
	UserID      primitive.ObjectID `bson:"userId" json:"userId"`
	Role        string             `bson:"role" json:"role"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt   time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type Invitation struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID primitive.ObjectID `bson:"workspaceId" json:"workspaceId"`
	Email       string             `bson:"email" json:"email"`
	Role        string             `bson:"role" json:"role"`
	TokenHash   string             `bson:"tokenHash" json:"-"`
	InvitedBy   primitive.ObjectID `bson:"invitedBy" json:"invitedBy"`
	ExpiresAt   time.Time          `bson:"expiresAt" json:"expiresAt"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}

// ---------- API payloads ----------

type BoardSummary struct {
	Board
	ItemCount int `json:"itemCount"`
	DoneCount int `json:"doneCount"`
}

type BoardPermissions struct {
	Role       string `json:"role"`
	CanComment bool   `json:"canComment"`
	CanEdit    bool   `json:"canEdit"`
	CanAdmin   bool   `json:"canAdmin"`
}

type BoardPayload struct {
	Board       Board             `json:"board"`
	Groups      []Group           `json:"groups"`
	Items       []Item            `json:"items"`
	GroupCounts map[string]int    `json:"groupCounts,omitempty"`
	Activity    []Activity        `json:"activity"`
	Permissions *BoardPermissions `json:"permissions,omitempty"`
}

// ---------- Agent audit ----------

type AgentToolCall struct {
	ID        string `bson:"id" json:"id"`
	Name      string `bson:"name" json:"name"`
	Arguments string `bson:"arguments" json:"arguments"`
}

type AgentConversation struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	WorkspaceID  primitive.ObjectID `bson:"workspaceId" json:"workspaceId"`
	BoardID      primitive.ObjectID `bson:"boardId,omitempty" json:"boardId,omitempty"`
	UserID       primitive.ObjectID `bson:"userId" json:"userId"`
	UserName     string             `bson:"userName" json:"userName"`
	UserEmail    string             `bson:"userEmail" json:"userEmail"`
	Title        string             `bson:"title" json:"title"`
	Provider     string             `bson:"provider" json:"provider"`
	Model        string             `bson:"model" json:"model"`
	SystemPrompt string             `bson:"systemPrompt,omitempty" json:"systemPrompt,omitempty"`
	LastError    string             `bson:"lastError,omitempty" json:"lastError,omitempty"`
	MessageCount int                `bson:"messageCount" json:"messageCount"`
	CreatedAt    time.Time          `bson:"createdAt" json:"createdAt"`
	UpdatedAt    time.Time          `bson:"updatedAt" json:"updatedAt"`
}

type AgentMessage struct {
	ID               primitive.ObjectID   `bson:"_id,omitempty" json:"id"`
	ConversationID   primitive.ObjectID   `bson:"conversationId" json:"conversationId"`
	WorkspaceID      primitive.ObjectID   `bson:"workspaceId" json:"workspaceId"`
	BoardID          primitive.ObjectID   `bson:"boardId,omitempty" json:"boardId,omitempty"`
	UserID           primitive.ObjectID   `bson:"userId" json:"userId"`
	Role             string               `bson:"role" json:"role"`
	Content          string               `bson:"content,omitempty" json:"content,omitempty"`
	ToolCalls        []AgentToolCall      `bson:"toolCalls,omitempty" json:"toolCalls,omitempty"`
	ToolCallID       string               `bson:"toolCallId,omitempty" json:"toolCallId,omitempty"`
	Name             string               `bson:"name,omitempty" json:"name,omitempty"`
	ActionIDs        []primitive.ObjectID `bson:"actionIds,omitempty" json:"actionIds,omitempty"`
	PromptTokens     int                  `bson:"promptTokens,omitempty" json:"promptTokens,omitempty"`
	CompletionTokens int                  `bson:"completionTokens,omitempty" json:"completionTokens,omitempty"`
	CreatedAt        time.Time            `bson:"createdAt" json:"createdAt"`
}

// ---------- Notifications ----------

type Notification struct {
	ID          primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	UserID      primitive.ObjectID `bson:"userId" json:"userId"`
	WorkspaceID primitive.ObjectID `bson:"workspaceId,omitempty" json:"workspaceId,omitempty"`
	BoardID     primitive.ObjectID `bson:"boardId,omitempty" json:"boardId,omitempty"`
	ItemID      primitive.ObjectID `bson:"itemId,omitempty" json:"itemId,omitempty"`
	Type        string             `bson:"type" json:"type"`
	ActorID     primitive.ObjectID `bson:"actorId,omitempty" json:"actorId,omitempty"`
	ActorName   string             `bson:"actorName,omitempty" json:"actorName,omitempty"`
	ActorColor  string             `bson:"actorColor,omitempty" json:"actorColor,omitempty"`
	BoardName   string             `bson:"boardName,omitempty" json:"boardName,omitempty"`
	ItemName    string             `bson:"itemName,omitempty" json:"itemName,omitempty"`
	Body        string             `bson:"body,omitempty" json:"body,omitempty"`
	Read        bool               `bson:"read" json:"read"`
	CreatedAt   time.Time          `bson:"createdAt" json:"createdAt"`
}
