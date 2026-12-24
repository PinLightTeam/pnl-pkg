package events

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestConstructorsSetEnvelopeAndPayload(t *testing.T) {
	constructors := []struct {
		name      string
		eventType string
		make      func() Envelop
	}{
		{"bug confirmed", BugConfirmed, func() Envelop { return NewBugConfirmed(BugPayload{BugID: 1}).Envelop }},
		{"bug created", BugCreated, func() Envelop { return NewBugCreated(BugCreatedPayload{BugID: 1}).Envelop }},
		{"chat created", ChatMessageCreated, func() Envelop { return NewChatMessageCreated(ChatMessagePayload{MessageID: 1}).Envelop }},
		{"comment created", CommentCreated, func() Envelop { return NewCommentCreated(CommentPayload{CommentID: 1}).Envelop }},
		{"comment updated", CommentUpdated, func() Envelop { return NewCommentUpdated(CommentPayload{CommentID: 1}).Envelop }},
		{"integration updated", IntegrationUpdated, func() Envelop { return NewIntegrationEvent(IntegrationPayload{Version: 1}).Envelop }},
		{"mark created", MarkCreated, func() Envelop { return NewMarkCreate(NewMarkPayload(1, 2, 3, "name", nil)).Envelop }},
		{"mark time", MarkCreatedAtNight, func() Envelop { return NewMarkTimeOfDayEvent(MarkCreatedAtNight, MarkPayload{}).Envelop }},
		{"profile updated", ProfileUpdated, func() Envelop { return NewProfileUpdated(ProfilePayload{UserID: 1}).Envelop }},
		{"subscription created", SubscriptionCreated, func() Envelop { return NewSubscriptionCreated(SubscriptionPayload{TargetID: 1}).Envelop }},
		{"post", PostPublished, func() Envelop { return NewPostEvent(PostPublished, PostPayload{PostID: 1}).Envelop }},
		{"user created", UserCreated, func() Envelop { return NewUserCreated(1).Envelop }},
	}
	for _, tt := range constructors {
		t.Run(tt.name, func(t *testing.T) {
			e := tt.make()
			if e.Type != tt.eventType || e.ID == "" || e.Timestamp.IsZero() || e.Timestamp.Location() != time.UTC {
				t.Fatalf("envelope = %+v; want type %q and populated UTC metadata", e, tt.eventType)
			}
		})
	}
	deleted := NewCommentDeleted(CommentPayload{Content: "must not be retained"})
	if deleted.Type != CommentDeleted || deleted.Payload.Content != "" {
		t.Fatalf("deleted comment retained content: %+v", deleted)
	}
	if payload := NewMarkPayload(1, 2, 3, "x", nil); payload.IsEnded {
		t.Fatal("new mark unexpectedly ended")
	}
}

func TestModerationRejected(t *testing.T) {
	decided := time.Date(2026, 1, 2, 3, 4, 5, 0, time.UTC)
	payload := ModerationRejectedPayload{CaseID: 1, EntityType: "mark", EntityID: 2, AuthorID: 3, Verdict: "reject"}
	event := NewModerationRejected(payload, decided)
	if event.ID != "moderation.rejected:1" || event.Type != ModerationRejected || !event.Timestamp.Equal(decided) || event.Payload != payload {
		t.Fatalf("event = %+v", event)
	}
	for _, tc := range []struct {
		raw     string
		wantErr bool
	}{
		{`{"caseId":1,"entityType":"mark","entityId":2,"authorId":3,"verdict":" reject "}`, false},
		{`{`, true},
		{`{"caseId":0,"entityType":"mark","entityId":2,"authorId":3,"verdict":"reject"}`, true},
		{`{"caseId":1,"entityType":"unknown","entityId":2,"authorId":3,"verdict":"reject"}`, true},
		{`{"caseId":1,"entityType":"mark","entityId":2,"authorId":3,"verdict":"  "}`, true},
	} {
		_, err := ParseModerationRejected([]byte(tc.raw))
		if (err != nil) != tc.wantErr {
			t.Errorf("ParseModerationRejected(%s) error=%v wantErr=%v", tc.raw, err, tc.wantErr)
		}
	}
}

func TestEventJSONEnvelopeContract(t *testing.T) {
	value, err := json.Marshal(NewUserCreated(7))
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(value, &got); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"id", "type", "timestamp", "payload"} {
		if _, ok := got[key]; !ok {
			t.Errorf("event JSON lacks %q: %s", key, value)
		}
	}
	var raw RawEvent
	if err := json.Unmarshal(value, &raw); err != nil || raw.EventType() != UserCreated || !strings.Contains(string(raw.Payload), "7") {
		t.Fatalf("RawEvent = %+v, err=%v", raw, err)
	}
}

func TestEnvelopEventType(t *testing.T) {
	if got := (Envelop{Type: "x"}).EventType(); got != "x" {
		t.Fatalf("EventType() = %q", got)
	}
}

func TestMarkTimeOutOfRange(t *testing.T) {
	for _, hour := range []int{-1, 8, 24} {
		if got := MarkTimeOfDayEvent(hour); got != "" {
			t.Errorf("hour %d produced %q", hour, got)
		}
	}
}

func TestUserRegisteredOptionalFieldsJSON(t *testing.T) {
	payload := UserRegisteredPayload{UserID: 1, Username: "name", Email: "e@example.test"}
	data, err := json.Marshal(payload)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(data), `"phone"`) {
		t.Fatalf("empty optional phone emitted: %s", data)
	}
}

var _ = time.UTC
