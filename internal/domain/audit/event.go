package audit

import (
	"encoding/json"
	"errors"
	"time"
)

type Source string

const (
	HTTP   Source = "http"
	Worker Source = "worker"
	System Source = "system"
)

type Event struct {
	ID, ActorID, Action, ResourceType, ResourceID, Reason, RequestID string
	Source                                                           Source
	Before, After                                                    json.RawMessage
	CreatedAt                                                        time.Time
}

func New(id, actor, action, resourceType, resourceID, reason, requestID string, source Source, before, after any, now time.Time) (Event, error) {
	if id == "" || actor == "" || action == "" || resourceType == "" || resourceID == "" || reason == "" || requestID == "" {
		return Event{}, errors.New("incomplete audit event")
	}
	oldBytes, err := json.Marshal(before)
	if err != nil {
		return Event{}, err
	}
	newBytes, err := json.Marshal(after)
	if err != nil {
		return Event{}, err
	}
	return Event{ID: id, ActorID: actor, Action: action, ResourceType: resourceType, ResourceID: resourceID, Reason: reason, RequestID: requestID, Source: source, Before: oldBytes, After: newBytes, CreatedAt: now.UTC()}, nil
}
