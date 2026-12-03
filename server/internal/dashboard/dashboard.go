// Package dashboard renders the insights as one self-contained HTML page: styles inline, no
// external resources and only a tiny inline script for the theme button, so it opens with a
// double click and can be sent by email.
package dashboard

import (
	"bytes"
	"context"
	_ "embed"
	"encoding/json"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
)

//go:embed dashboard.html.tmpl
var source string

var months = []string{"enero", "febrero", "marzo", "abril", "mayo", "junio", "julio", "agosto",
	"septiembre", "octubre", "noviembre", "diciembre"}

var page = template.Must(template.New("dashboard").Funcs(template.FuncMap{
	"inc": func(i int) int { return i + 1 },
	// plural picks the singular form for exactly one item: "1 valoración", "2 valoraciones".
	"plural": func(n int, one, many string) string {
		if n == 1 {
			return one
		}
		return many
	},
	"minRatings": func() int { return insights.MinRatings },
	// Spanish decimal comma, one decimal: 4,5.
	"score":   func(v *float64) string { return strings.Replace(strconv.FormatFloat(*v, 'f', 1, 64), ".", ",", 1) },
	"percent": func(v *float64) string { return strconv.FormatFloat(*v/5*100, 'f', 0, 64) },
	"topic":   insights.TopicLabel,
	"date": func(t time.Time) string {
		return fmt.Sprintf("%d de %s de %d a las %02d:%02d UTC", t.Day(), months[t.Month()-1], t.Year(), t.Hour(), t.Minute())
	},
	"failedCourses": func(courses []insights.Course) int {
		return sum(courses, func(c insights.Course) int {
			if c.SynthesisError != "" {
				return 1
			}
			return 0
		})
	},
	"totalReports": func(courses []insights.Course) int {
		return sum(courses, func(c insights.Course) int { return c.Reports })
	},
	"totalRatings": func(courses []insights.Course) int {
		return sum(courses, func(c insights.Course) int { return c.Ratings })
	},
}).Parse(source))

// Render writes the dashboard page. Every value is escaped by html/template.
func Render(w io.Writer, data insights.Insights) error {
	return page.Execute(w, data)
}

func sum(courses []insights.Course, value func(insights.Course) int) int {
	total := 0
	for _, c := range courses {
		total += value(c)
	}
	return total
}

// Paths are the files WriteFiles creates.
type Paths struct{ JSON, HTML string }

// WriteFiles saves insights.json (for other tools) and dashboard.html in dir. Both hold student
// feedback, so they are readable by the owner and group only.
func WriteFiles(dir string, data insights.Insights) (Paths, error) {
	paths := Paths{JSON: filepath.Join(dir, "insights.json"), HTML: filepath.Join(dir, "dashboard.html")}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return Paths{}, err
	}
	encoded, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return Paths{}, err
	}
	var html bytes.Buffer
	if err := Render(&html, data); err != nil {
		return Paths{}, err
	}
	for path, content := range map[string][]byte{paths.JSON: append(encoded, '\n'), paths.HTML: html.Bytes()} {
		if err := os.WriteFile(path, content, 0o640); err != nil {
			return Paths{}, err
		}
		// WriteFile keeps the mode of an existing file; force it on every run.
		if err := os.Chmod(path, 0o640); err != nil {
			return Paths{}, err
		}
	}
	return paths, nil
}

// Publisher is the dashboard as an adapter of insights.Publisher: it writes insights.json and
// dashboard.html into a folder.
type Publisher struct{ dir string }

func NewPublisher(dir string) *Publisher { return &Publisher{dir: dir} }

func (p *Publisher) Publish(_ context.Context, result insights.Insights) ([]string, error) {
	paths, err := WriteFiles(p.dir, result)
	if err != nil {
		return nil, err
	}
	reports := 0
	for _, course := range result.Courses {
		reports += course.Reports
	}
	return []string{paths.JSON, fmt.Sprintf("%s  (%d courses, %d reports)", paths.HTML, len(result.Courses), reports)}, nil
}
