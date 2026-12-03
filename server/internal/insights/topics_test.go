package insights

import (
	"testing"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

func TestEveryTopicHasASpanishLabel(t *testing.T) {
	for _, topic := range feedback.Topics {
		if label := TopicLabel(topic); label == "" || label == string(topic) {
			t.Errorf("topic %q has no Spanish label (got %q)", topic, label)
		}
	}
	if TopicLabel(feedback.TopicPacing) != "Ritmo" || TopicLabel(feedback.TopicMedia) != "Audio y vídeo" {
		t.Error("labels must keep the wording the dashboard already shows")
	}
	if got := TopicLabel("something-new"); got != "something-new" {
		t.Errorf("an unknown topic is shown as it is, got %q", got)
	}
}
