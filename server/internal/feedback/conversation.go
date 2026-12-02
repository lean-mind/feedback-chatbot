// Package feedback holds the domain of the Sirvi feedback chatbot: conversations with
// students, the prompt that drives the language model and the structured reports it produces.
package feedback

import (
	"errors"
	"fmt"
	"regexp"
	"unicode/utf8"
)

// Moment is the point of the course at which Sirvi asks for feedback.
type Moment string

const (
	CourseStart      Moment = "course-start"
	ModuleCompleted  Moment = "module-completed"
	OpenConversation Moment = "open-conversation"
)

const (
	MaxMessages      = 30
	MaxMessageLength = 2000
	maxNameLength    = 120
)

var (
	ErrInvalidConversation = errors.New("invalid conversation")
	ErrModelUnavailable    = errors.New("language model unavailable")
	ErrInvalidModelOutput  = errors.New("invalid language model output")

	identifierPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)
)

// Context tells Sirvi where the student is: which course, which moment and which module.
type Context struct {
	Moment     Moment `json:"moment"`
	CourseID   string `json:"courseId"`
	CourseName string `json:"courseName"`
	ModuleID   string `json:"moduleId,omitempty"`
	ModuleName string `json:"moduleName,omitempty"`
}

// Message is one turn of the conversation. Only students and Sirvi speak: the system
// prompt is always built on the server.
type Message struct {
	Role    string `json:"role"`
	Content string `json:"content"`
}

type Conversation struct {
	Context  Context   `json:"context"`
	Messages []Message `json:"messages"`
}

func (c Conversation) Validate() error {
	switch c.Context.Moment {
	case CourseStart, ModuleCompleted, OpenConversation:
	default:
		return invalid("unknown moment %q", c.Context.Moment)
	}
	if !identifierPattern.MatchString(c.Context.CourseID) {
		return invalid("courseId must match %s", identifierPattern)
	}
	if c.Context.ModuleID != "" && !identifierPattern.MatchString(c.Context.ModuleID) {
		return invalid("moduleId must match %s", identifierPattern)
	}
	for _, name := range []string{c.Context.CourseName, c.Context.ModuleName} {
		if utf8.RuneCountInString(name) > maxNameLength {
			return invalid("names are limited to %d characters", maxNameLength)
		}
	}
	if len(c.Messages) == 0 || len(c.Messages) > MaxMessages {
		return invalid("between 1 and %d messages are required", MaxMessages)
	}
	for _, message := range c.Messages {
		if message.Role != "user" && message.Role != "assistant" {
			return invalid("role %q is not allowed", message.Role)
		}
		if utf8.RuneCountInString(message.Content) > MaxMessageLength {
			return invalid("messages are limited to %d characters", MaxMessageLength)
		}
	}
	return nil
}

func invalid(format string, args ...any) error {
	return fmt.Errorf("%w: %s", ErrInvalidConversation, fmt.Sprintf(format, args...))
}
