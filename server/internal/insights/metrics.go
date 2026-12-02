// Package insights turns the stored feedback into per-course numbers and an LLM synthesis, the
// data behind the dashboard. Numbers are always computed here; the model only writes prose.
package insights

import (
	"cmp"
	"math"
	"slices"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
)

// MinRatings is the number of ratings an average needs before it is ranked as reliable.
const MinRatings = 3

// TopicCount says how many feedback items of a course fall under one topic.
type TopicCount struct {
	Topic feedback.Topic `json:"topic"`
	Count int            `json:"count"`
}

// Funnel follows students from seeing Sirvi to finishing a conversation. Conversations are
// counted once each, however many events they recorded.
type Funnel struct {
	InvitationsShown       int `json:"invitationsShown"`
	ChatsOpened            int `json:"chatsOpened"`
	ConversationsStarted   int `json:"conversationsStarted"`
	ConversationsCompleted int `json:"conversationsCompleted"`
	Learners               int `json:"learners"`
}

type ModuleStats struct {
	ModuleID            string   `json:"moduleId"`
	ModuleName          string   `json:"moduleName"`
	Reports             int      `json:"reports"`
	Ratings             int      `json:"ratings"`
	AverageSatisfaction *float64 `json:"averageSatisfaction"`
}

// Course gathers everything the dashboard shows for one course.
type Course struct {
	CourseID            string   `json:"courseId"`
	CourseName          string   `json:"courseName"`
	Reports             int      `json:"reports"`
	Ratings             int      `json:"ratings"`
	AverageSatisfaction *float64 `json:"averageSatisfaction"`
	// FewRatings marks an average from fewer than MinRatings ratings: shown, but ranked lower.
	FewRatings bool           `json:"fewRatings"`
	Sentiment  map[string]int `json:"sentiment"`
	// Problems counts pain points, concerns and suggestions; Strengths counts highlights.
	Problems  []TopicCount  `json:"problems"`
	Strengths []TopicCount  `json:"strengths"`
	Modules   []ModuleStats `json:"modules"`
	Funnel    Funnel        `json:"funnel"`
	Synthesis *Synthesis    `json:"synthesis"`
	// SynthesisError is a short Spanish cause for the page and insights.json; the raw provider
	// error (which can carry request ids) stays in SynthesisCause for the command to log.
	SynthesisError string `json:"synthesisError,omitempty"`
	SynthesisCause error  `json:"-"`
}

// Compute builds the numbers of every course seen in reports or events: reliable averages first
// (best rated on top), then averages from few ratings, then courses without ratings. Reports must already be one per conversation.
func Compute(reports []feedback.Report, events []feedback.Event) []Course {
	byCourse := map[string][]feedback.Report{}
	for _, report := range reports {
		byCourse[report.CourseID] = append(byCourse[report.CourseID], report)
	}
	eventsByCourse := map[string][]feedback.Event{}
	for _, event := range events {
		eventsByCourse[event.CourseID] = append(eventsByCourse[event.CourseID], event)
	}
	ids := map[string]bool{}
	for id := range byCourse {
		ids[id] = true
	}
	for id := range eventsByCourse {
		ids[id] = true
	}

	courses := make([]Course, 0, len(ids))
	for id := range ids {
		courses = append(courses, course(id, byCourse[id], eventsByCourse[id]))
	}
	slices.SortFunc(courses, func(a, b Course) int {
		if a.FewRatings != b.FewRatings && a.AverageSatisfaction != nil && b.AverageSatisfaction != nil {
			if a.FewRatings {
				return 1
			}
			return -1
		}
		if c := compareAverage(a.AverageSatisfaction, b.AverageSatisfaction); c != 0 {
			return c
		}
		if c := cmp.Compare(b.Reports, a.Reports); c != 0 {
			return c
		}
		return cmp.Compare(a.CourseName, b.CourseName)
	})
	return courses
}

func course(id string, reports []feedback.Report, events []feedback.Event) Course {
	result := Course{CourseID: id, CourseName: id, Reports: len(reports), Sentiment: map[string]int{}}
	problems, strengths := map[feedback.Topic]int{}, map[feedback.Topic]int{}
	var ratings []int
	modules := map[string][]feedback.Report{}
	var moduleOrder []string
	for _, report := range reports {
		if report.CourseName != "" {
			result.CourseName = report.CourseName
		}
		result.Sentiment[report.Sentiment]++
		if report.Satisfaction != nil {
			ratings = append(ratings, *report.Satisfaction)
		}
		for _, list := range [][]feedback.Item{report.PainPoints, report.Concerns, report.Suggestions} {
			for _, item := range list {
				problems[item.Topic]++
			}
		}
		for _, item := range report.Highlights {
			strengths[item.Topic]++
		}
		if report.ModuleID != "" {
			if _, seen := modules[report.ModuleID]; !seen {
				moduleOrder = append(moduleOrder, report.ModuleID)
			}
			modules[report.ModuleID] = append(modules[report.ModuleID], report)
		}
	}
	result.Ratings, result.AverageSatisfaction = len(ratings), average(ratings)
	result.FewRatings = result.Ratings > 0 && result.Ratings < MinRatings
	result.Problems, result.Strengths = ranked(problems), ranked(strengths)
	for _, moduleID := range moduleOrder {
		result.Modules = append(result.Modules, moduleStats(moduleID, modules[moduleID]))
	}
	result.Funnel = funnel(reports, events)
	return result
}

func moduleStats(id string, reports []feedback.Report) ModuleStats {
	stats := ModuleStats{ModuleID: id, ModuleName: id, Reports: len(reports)}
	var ratings []int
	for _, report := range reports {
		if report.ModuleName != "" {
			stats.ModuleName = report.ModuleName
		}
		if report.Satisfaction != nil {
			ratings = append(ratings, *report.Satisfaction)
		}
	}
	stats.Ratings, stats.AverageSatisfaction = len(ratings), average(ratings)
	return stats
}

func funnel(reports []feedback.Report, events []feedback.Event) Funnel {
	var result Funnel
	started, completed, learners := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, event := range events {
		learners[event.LearnerID] = true
		switch event.Type {
		case feedback.EventInvitationShown:
			result.InvitationsShown++
		case feedback.EventChatOpened:
			result.ChatsOpened++
		case feedback.EventConversationStarted:
			started[event.ConversationID] = true
		case feedback.EventConversationCompleted:
			completed[event.ConversationID] = true
		}
	}
	for _, report := range reports {
		learners[report.LearnerID] = true
	}
	delete(learners, "")
	result.ConversationsStarted, result.ConversationsCompleted = len(started), len(completed)
	result.Learners = len(learners)
	return result
}

func ranked(counts map[feedback.Topic]int) []TopicCount {
	list := make([]TopicCount, 0, len(counts))
	for topic, count := range counts {
		list = append(list, TopicCount{Topic: topic, Count: count})
	}
	slices.SortFunc(list, func(a, b TopicCount) int {
		if c := cmp.Compare(b.Count, a.Count); c != 0 {
			return c
		}
		return cmp.Compare(a.Topic, b.Topic)
	})
	return list
}

func average(values []int) *float64 {
	if len(values) == 0 {
		return nil
	}
	sum := 0
	for _, v := range values {
		sum += v
	}
	rounded := math.Round(float64(sum)/float64(len(values))*100) / 100
	return &rounded
}

// compareAverage sorts higher averages first and courses without an average last.
func compareAverage(a, b *float64) int {
	switch {
	case a == nil && b == nil:
		return 0
	case a == nil:
		return 1
	case b == nil:
		return -1
	}
	return cmp.Compare(*b, *a)
}
