// Package fakellm is a tiny OpenAI-compatible chat endpoint for local development. It answers in
// the JSON formats the server expects so the whole product can be tried without an API key. The
// answers are canned: the point is to exercise the flow, not to be smart.
package fakellm

import (
	"encoding/json"
	"net/http"
	"regexp"
	"strings"
)

type message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

// Handler serves POST /chat/completions.
func Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /chat/completions", complete)
	return mux
}

func complete(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Messages []message `json:"messages"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&request); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}
	var content any
	if len(request.Messages) > 0 && strings.Contains(request.Messages[0].Content, "analyse student feedback") {
		content = synthesis()
	} else {
		content = chatTurn(request.Messages)
	}
	encoded, _ := json.Marshal(content)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(map[string]any{
		"choices": []any{map[string]any{
			"finish_reason": "stop",
			"message":       map[string]string{"role": "assistant", "content": string(encoded)},
		}},
	})
}

func synthesis() map[string]any {
	return map[string]any{
		"headline": "Respuesta de prueba del modelo falso: configura LLM_API_KEY para una síntesis real",
		"improve": []any{map[string]string{
			"title": "Revisar el ritmo del curso", "detail": "Texto de ejemplo generado en local.", "topic": "pacing",
		}},
		"works": []any{map[string]string{
			"title": "Ejercicios prácticos", "detail": "Texto de ejemplo generado en local.", "topic": "exercises",
		}},
	}
}

const turnsBeforeClosing = 3

var (
	rating   = regexp.MustCompile(`\b([1-5])\b`)
	positive = regexp.MustCompile(`(?i)\b(bien|bueno|buena|buenos|buenas|genial|claro|útil|util|gusta\w*|great|good)\b`)
	topics   = []struct {
		topic    string
		keywords []string
	}{
		{"pacing", []string{"rápido", "rapido", "lento", "ritmo", "tiempo"}},
		{"exercises", []string{"ejercicio", "lab", "práctic", "practic"}},
		{"tooling", []string{"instal", "entorno", "windows", "herramienta"}},
		{"explanations", []string{"explica", "ejemplo", "claro"}},
		{"difficulty", []string{"difícil", "dificil", "fácil", "facil", "nivel"}},
		{"content", []string{"contenido", "tema", "módulo", "modulo"}},
	}
)

func topicOf(text string) string {
	lower := strings.ToLower(text)
	for _, candidate := range topics {
		for _, keyword := range candidate.keywords {
			if strings.Contains(lower, keyword) {
				return candidate.topic
			}
		}
	}
	return "other"
}

func chatTurn(messages []message) map[string]any {
	var learner []string
	for _, m := range messages {
		if m.Role == "user" {
			learner = append(learner, m.Content)
		}
	}
	if len(learner) < turnsBeforeClosing {
		return map[string]any{
			"reply":                "(modelo falso) Gracias. ¿Qué es lo que más te ha costado o te ha gustado hasta ahora?",
			"conversationComplete": false,
		}
	}

	report := map[string][]any{"painPoints": {}, "highlights": {}}
	satisfaction := any(nil)
	for _, text := range learner {
		if m := rating.FindStringSubmatch(text); m != nil && len(strings.Fields(text)) <= 6 {
			satisfaction = int(m[1][0] - '0')
			continue
		}
		kind := "painPoints"
		if positive.MatchString(text) {
			kind = "highlights"
		}
		report[kind] = append(report[kind], map[string]string{"text": strings.TrimSpace(text), "topic": topicOf(text)})
	}
	return map[string]any{
		"reply":                "(modelo falso) ¡Gracias por tu feedback! Ya lo he registrado.",
		"conversationComplete": true,
		"feedback": map[string]any{
			"painPoints":      report["painPoints"],
			"highlights":      report["highlights"],
			"expectations":    []any{},
			"concerns":        []any{},
			"suggestions":     []any{},
			"experienceLevel": "unknown",
			"sentiment":       "neutral",
			"satisfaction":    satisfaction,
			"summary":         "Conversación generada con el modelo falso de desarrollo.",
		},
	}
}
