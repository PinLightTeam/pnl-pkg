package topic

import "testing"

func TestTopicNames(t *testing.T) {
	if UserEvents != "user-service" || CommentEvents != "comment-service.events" || MarkEvents != "mark_action-service.events" || SocialEvents != "social-service.events" || FeedbackEvents != "feedback-service.events" || AdminEvents != "admin-service.events" || ModerationEvents != "moderation-service.events" {
		t.Fatalf("unexpected topic contract: user=%q comment=%q mark=%q social=%q feedback=%q admin=%q moderation=%q", UserEvents, CommentEvents, MarkEvents, SocialEvents, FeedbackEvents, AdminEvents, ModerationEvents)
	}
}
