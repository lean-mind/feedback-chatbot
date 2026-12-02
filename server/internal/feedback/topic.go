package feedback

import "encoding/json"

// Topic classifies one piece of feedback so reports can be aggregated and charted.
type Topic string

const (
	TopicContent       Topic = "content"       // what the course covers
	TopicPacing        Topic = "pacing"        // speed and time needed
	TopicDifficulty    Topic = "difficulty"    // level, prerequisites
	TopicExercises     Topic = "exercises"     // labs, challenges, practice
	TopicExplanations  Topic = "explanations"  // clarity of explanations and examples
	TopicTooling       Topic = "tooling"       // setup, environment, tools, platform
	TopicApplicability Topic = "applicability" // use at work or in real projects
	TopicSupport       Topic = "support"       // help, questions, community
	TopicMedia         Topic = "media"         // audio, video, slides and other materials
	TopicOther         Topic = "other"
)

// Topics is the fixed taxonomy offered to the model, in display order.
var Topics = []Topic{
	TopicContent, TopicPacing, TopicDifficulty, TopicExercises, TopicExplanations,
	TopicTooling, TopicApplicability, TopicSupport, TopicMedia, TopicOther,
}

// Item is one expectation, concern, highlight, pain point or suggestion.
type Item struct {
	Text  string `json:"text"`
	Topic Topic  `json:"topic"`
}

// UnmarshalJSON also reads plain strings, the format reports had before topics existed, so older
// stored reports stay readable (their topic becomes "other").
func (i *Item) UnmarshalJSON(data []byte) error {
	var text string
	if err := json.Unmarshal(data, &text); err == nil {
		*i = Item{Text: text, Topic: TopicOther}
		return nil
	}
	type plain Item
	var item plain
	if err := json.Unmarshal(data, &item); err != nil {
		return err
	}
	*i = Item(item)
	return nil
}
