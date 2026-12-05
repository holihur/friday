package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type boardEvent struct {
	Type    string    `json:"type"`
	BoardID string    `json:"boardId"`
	ItemID  string    `json:"itemId,omitempty"`
	ActorID string    `json:"actorId,omitempty"`
	At      time.Time `json:"at"`
}

type eventBroker struct {
	mu   sync.Mutex
	subs map[string]map[chan boardEvent]struct{}
}

func newEventBroker() *eventBroker {
	return &eventBroker{subs: map[string]map[chan boardEvent]struct{}{}}
}

func (b *eventBroker) subscribe(boardID string) (<-chan boardEvent, func()) {
	ch := make(chan boardEvent, 16)
	b.mu.Lock()
	if b.subs[boardID] == nil {
		b.subs[boardID] = map[chan boardEvent]struct{}{}
	}
	b.subs[boardID][ch] = struct{}{}
	b.mu.Unlock()
	cancel := func() {
		b.mu.Lock()
		if current := b.subs[boardID]; current != nil {
			delete(current, ch)
			if len(current) == 0 {
				delete(b.subs, boardID)
			}
		}
		b.mu.Unlock()
	}
	return ch, cancel
}

func (b *eventBroker) publish(event boardEvent) {
	b.mu.Lock()
	defer b.mu.Unlock()
	for ch := range b.subs[event.BoardID] {
		select {
		case ch <- event:
		default:
			// Slow consumers reconnect and get a fresh snapshot.
		}
	}
}

func (s *Server) publishBoardEvent(r *http.Request, boardID primitive.ObjectID, eventType, itemID string) {
	actorID := ""
	if a := authFrom(r); a != nil {
		actorID = a.User.ID.Hex()
	}
	s.events.publish(boardEvent{
		Type:    eventType,
		BoardID: boardID.Hex(),
		ItemID:  itemID,
		ActorID: actorID,
		At:      time.Now(),
	})
}

func (s *Server) boardEvents(w http.ResponseWriter, r *http.Request) {
	boardID, ok := pathObjectID(w, r, "boardID")
	if !ok {
		return
	}
	if _, _, ok := s.requireBoardAccess(w, r, boardID, "read"); !ok {
		return
	}
	flusher, ok := w.(http.Flusher)
	if !ok {
		writeError(w, http.StatusInternalServerError, "streaming is not supported")
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache, no-transform")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")

	events, cancel := s.events.subscribe(boardID.Hex())
	defer cancel()

	_, _ = fmt.Fprint(w, ": connected\n\n")
	flusher.Flush()

	keepAlive := time.NewTicker(20 * time.Second)
	defer keepAlive.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case <-keepAlive.C:
			_, _ = fmt.Fprint(w, ": ping\n\n")
			flusher.Flush()
		case event := <-events:
			payload, err := json.Marshal(event)
			if err != nil {
				continue
			}
			_, _ = fmt.Fprintf(w, "data: %s\n\n", payload)
			flusher.Flush()
		}
	}
}
