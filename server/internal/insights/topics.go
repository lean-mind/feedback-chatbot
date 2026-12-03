package insights

import "github.com/lean-mind/feedback-chatbot/server/internal/feedback"

var topicLabels = map[feedback.Topic]string{
	feedback.TopicContent:       "Contenido",
	feedback.TopicPacing:        "Ritmo",
	feedback.TopicDifficulty:    "Dificultad",
	feedback.TopicExercises:     "Ejercicios",
	feedback.TopicExplanations:  "Explicaciones",
	feedback.TopicTooling:       "Herramientas",
	feedback.TopicApplicability: "Aplicación práctica",
	feedback.TopicSupport:       "Soporte",
	feedback.TopicMedia:         "Audio y vídeo",
	feedback.TopicOther:         "Otros",
}

// TopicLabel is the Spanish name of a topic, the same in every place the insights are shown. An
// unknown topic is shown as it is.
func TopicLabel(topic feedback.Topic) string {
	if label, ok := topicLabels[topic]; ok {
		return label
	}
	return string(topic)
}
