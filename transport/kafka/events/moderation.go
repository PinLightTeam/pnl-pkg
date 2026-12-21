package events

import (
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"
)

const ModerationRejected = "moderation.rejected"

type ModerationRejectedPayload struct {
	CaseID     uint   `json:"caseId"`
	EntityType string `json:"entityType"`
	EntityID   uint   `json:"entityId"`
	AuthorID   uint   `json:"authorId"`
	Verdict    string `json:"verdict"`
}

type ModerationRejectedEvent struct {
	Envelop
	Payload ModerationRejectedPayload `json:"payload"`
}

func NewModerationRejected(payload ModerationRejectedPayload, decidedAt time.Time) ModerationRejectedEvent {
	return ModerationRejectedEvent{Envelop: Envelop{ID: fmt.Sprintf("moderation.rejected:%d", payload.CaseID), Type: ModerationRejected, Timestamp: decidedAt}, Payload: payload}
}

func ParseModerationRejected(raw []byte) (ModerationRejectedPayload, error) {
	var p ModerationRejectedPayload
	if err := json.Unmarshal(raw, &p); err != nil {
		return p, err
	}
	if p.CaseID == 0 || p.EntityID == 0 || p.AuthorID == 0 || strings.TrimSpace(p.Verdict) == "" || (p.EntityType != "mark" && p.EntityType != "comment") {
		return p, errors.New("invalid moderation.rejected payload")
	}
	return p, nil
}
