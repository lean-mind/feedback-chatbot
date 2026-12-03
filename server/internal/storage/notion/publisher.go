package notion

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
)

// feedbackTitle is the title of the subpage the publisher keeps inside each course page.
const feedbackTitle = "Feedback"

// CoursePublisher implements insights.Publisher on Notion: for each course it finds the page of the
// course in a database of courses (by the "Course ID" column) and keeps a "Feedback" subpage inside
// it with the synthesis, replaced on every run. It never creates course pages.
type CoursePublisher struct {
	*client
	database string
	idKind   string // type of the Course ID column: rich_text or title
}

// NewCoursePublisher needs Options.Token and Options.DatabaseID, the id of the courses database.
func NewCoursePublisher(opts Options) (*CoursePublisher, error) {
	if strings.TrimSpace(opts.DatabaseID) == "" {
		return nil, errors.New("notion needs the id of the courses database")
	}
	client, err := newClient(opts)
	if err != nil {
		return nil, err
	}
	return &CoursePublisher{client: client, database: strings.TrimSpace(opts.DatabaseID)}, nil
}

// Check reads the courses database and verifies it has the "Course ID" column, so a wrong setup
// stops the command before anything is published.
func (p *CoursePublisher) Check(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.ensureSchema(ctx)
}

func (p *CoursePublisher) ensureSchema(ctx context.Context) error {
	if p.idKind != "" {
		return nil
	}
	var database struct {
		Properties map[string]struct {
			Type string `json:"type"`
		} `json:"properties"`
	}
	if err := p.do(ctx, http.MethodGet, "/v1/databases/"+p.database, nil, &database); err != nil {
		return fmt.Errorf("read the notion courses database: %w", err)
	}
	switch kind := database.Properties["Course ID"].Type; kind {
	case "rich_text", "title":
		p.idKind = kind
		return nil
	case "":
		return errors.New(`the notion courses database needs a column "Course ID" (text) holding the id of each course, like agentes-java (see the README, section Notion)`)
	default:
		return fmt.Errorf(`the column "Course ID" of the notion courses database must be text, it is %s (see the README, section Notion)`, kind)
	}
}

// Publish writes the Feedback subpage of every course that has a page. A course without a page is
// reported and skipped. One course failing does not stop the others; the failures are returned
// together.
func (p *CoursePublisher) Publish(ctx context.Context, result insights.Insights) ([]string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if err := p.ensureSchema(ctx); err != nil {
		return nil, err
	}
	var lines []string
	var failures []error
	for _, course := range result.Courses {
		line, err := p.publishCourse(ctx, course, result.GeneratedAt)
		if err != nil {
			failures = append(failures, fmt.Errorf("course %s: %w", course.CourseID, err))
			lines = append(lines, fmt.Sprintf("Failed: %s (%s)", course.CourseName, course.CourseID))
			continue
		}
		lines = append(lines, line...)
	}
	return lines, errors.Join(failures...)
}

func (p *CoursePublisher) publishCourse(ctx context.Context, course insights.Course, generatedAt time.Time) ([]string, error) {
	filter := map[string]any{"property": "Course ID", p.idKind: map[string]any{"equals": course.CourseID}}
	var found struct {
		Results []struct {
			ID string `json:"id"`
		} `json:"results"`
	}
	query := map[string]any{"filter": filter, "page_size": 2}
	if err := p.do(ctx, http.MethodPost, "/v1/databases/"+p.database+"/query", query, &found); err != nil {
		return nil, err
	}
	if len(found.Results) == 0 {
		return []string{fmt.Sprintf("Skipped %s (%s): no page with that Course ID in the Notion courses database", course.CourseName, course.CourseID)}, nil
	}
	var lines []string
	if len(found.Results) > 1 {
		lines = append(lines, fmt.Sprintf("Warning: several pages have the Course ID %s; using the first", course.CourseID))
	}
	coursePage := found.Results[0].ID

	blocks := courseBlocks(course, generatedAt)
	feedback, err := p.findFeedbackPage(ctx, coursePage)
	if err != nil {
		return nil, err
	}
	if feedback == "" {
		page, err := p.createFeedbackPage(ctx, coursePage, blocks)
		if err != nil {
			return nil, err
		}
		feedback = page
	} else if err := p.replaceContent(ctx, feedback, blocks); err != nil {
		return nil, err
	}
	return append(lines, fmt.Sprintf("Published %s: %s", course.CourseName, pageURL(feedback))), nil
}

// children lists the direct children blocks of a page or block.
func (p *CoursePublisher) children(ctx context.Context, parent string) ([]block, error) {
	var all []block
	cursor := ""
	for {
		path := "/v1/blocks/" + parent + "/children?page_size=100"
		if cursor != "" {
			path += "&start_cursor=" + url.QueryEscape(cursor)
		}
		var page struct {
			Results    []block `json:"results"`
			HasMore    bool    `json:"has_more"`
			NextCursor string  `json:"next_cursor"`
		}
		if err := p.do(ctx, http.MethodGet, path, nil, &page); err != nil {
			return nil, err
		}
		all = append(all, page.Results...)
		if !page.HasMore || page.NextCursor == "" {
			return all, nil
		}
		cursor = page.NextCursor
	}
}

type block struct {
	ID        string `json:"id"`
	Type      string `json:"type"`
	ChildPage struct {
		Title string `json:"title"`
	} `json:"child_page"`
}

func (p *CoursePublisher) findFeedbackPage(ctx context.Context, coursePage string) (string, error) {
	blocks, err := p.children(ctx, coursePage)
	if err != nil {
		return "", err
	}
	for _, b := range blocks {
		if b.Type == "child_page" && b.ChildPage.Title == feedbackTitle {
			return b.ID, nil
		}
	}
	return "", nil
}

// createFeedbackPage makes the subpage with the first blocks in the same request and appends the
// rest (Notion accepts 100 children per request).
func (p *CoursePublisher) createFeedbackPage(ctx context.Context, coursePage string, blocks []any) (string, error) {
	first, rest := split(blocks)
	body := map[string]any{
		"parent":     map[string]any{"page_id": coursePage},
		"properties": map[string]any{"title": map[string]any{"title": text(feedbackTitle)}},
		"children":   first,
	}
	var created struct {
		ID string `json:"id"`
	}
	if err := p.do(ctx, http.MethodPost, "/v1/pages", body, &created); err != nil {
		return "", err
	}
	if err := p.appendBlocks(ctx, created.ID, rest); err != nil {
		return "", err
	}
	return created.ID, nil
}

// replaceContent writes the new blocks first and removes the old ones after, so a failure while
// writing never leaves the page empty: the previous content stays until the new one is in.
func (p *CoursePublisher) replaceContent(ctx context.Context, page string, blocks []any) error {
	old, err := p.children(ctx, page)
	if err != nil {
		return err
	}
	if err := p.appendBlocks(ctx, page, blocks); err != nil {
		return err
	}
	for _, b := range old {
		if err := p.do(ctx, http.MethodDelete, "/v1/blocks/"+b.ID, nil, nil); err != nil {
			return fmt.Errorf("remove the previous content: %w", err)
		}
	}
	return nil
}

func (p *CoursePublisher) appendBlocks(ctx context.Context, parent string, blocks []any) error {
	for len(blocks) > 0 {
		chunk, rest := split(blocks)
		if err := p.do(ctx, http.MethodPatch, "/v1/blocks/"+parent+"/children", map[string]any{"children": chunk}, nil); err != nil {
			return err
		}
		blocks = rest
	}
	return nil
}

// split cuts the first 100 blocks, the most Notion takes in one request.
func split(blocks []any) (first, rest []any) {
	if len(blocks) <= 100 {
		return blocks, nil
	}
	return blocks[:100], blocks[100:]
}

// pageURL is an address that opens a page given only its id.
func pageURL(id string) string { return "https://www.notion.so/" + strings.ReplaceAll(id, "-", "") }

// courseBlocks is the content of the Feedback subpage of one course.
func courseBlocks(course insights.Course, generatedAt time.Time) []any {
	var blocks []any
	switch {
	case course.Synthesis != nil:
		blocks = append(blocks, callout("💡", course.Synthesis.Headline))
	default:
		cause := course.SynthesisError
		if cause == "" {
			cause = "no había comentarios que sintetizar"
		}
		blocks = append(blocks, callout("⚠️", "No se pudo generar la síntesis: "+cause+"."))
	}
	summary := fmt.Sprintf("Generado el %s · %d %s", generatedAt.UTC().Format("2006-01-02 15:04 UTC"), course.Reports, plural(course.Reports, "conversación", "conversaciones"))
	if course.AverageSatisfaction != nil {
		summary += fmt.Sprintf(" · %d %s · media %s/5", course.Ratings, plural(course.Ratings, "valoración", "valoraciones"), score(*course.AverageSatisfaction))
		if course.FewRatings {
			summary += fmt.Sprintf(" (pocas valoraciones: con menos de %d la media aún no es fiable)", insights.MinRatings)
		}
	}
	blocks = append(blocks, paragraph(summary))

	if synthesis := course.Synthesis; synthesis != nil {
		blocks = append(blocks, heading("Qué mejorar"))
		if len(synthesis.Improve) == 0 {
			blocks = append(blocks, paragraph("Nada urgente que mejorar según los comentarios."))
		}
		for _, point := range synthesis.Improve {
			blocks = append(blocks, listItem("numbered_list_item", point))
		}
		blocks = append(blocks, heading("Qué funciona"))
		if len(synthesis.Works) == 0 {
			blocks = append(blocks, paragraph("Todavía no hay nada destacado."))
		}
		for _, point := range synthesis.Works {
			blocks = append(blocks, listItem("bulleted_list_item", point))
		}
	}
	if len(course.Problems) > 0 {
		blocks = append(blocks, heading("Temas de los problemas y sugerencias"))
		for _, topic := range course.Problems {
			blocks = append(blocks, bullet(fmt.Sprintf("%s: %d", insights.TopicLabel(topic.Topic), topic.Count)))
		}
	}
	if len(course.Modules) > 0 {
		blocks = append(blocks, heading("Por módulo"), moduleTable(course.Modules))
	}
	f := course.Funnel
	blocks = append(blocks, heading("Uso de Sirvi"),
		bullet(fmt.Sprintf("Invitaciones vistas: %d", f.InvitationsShown)),
		bullet(fmt.Sprintf("Chats abiertos: %d", f.ChatsOpened)),
		bullet(fmt.Sprintf("Conversaciones empezadas: %d", f.ConversationsStarted)),
		bullet(fmt.Sprintf("Conversaciones terminadas: %d", f.ConversationsCompleted)),
		bullet(fmt.Sprintf("Alumnos distintos: %d", f.Learners)))
	return blocks
}

func callout(emoji, content string) map[string]any {
	return map[string]any{"object": "block", "type": "callout", "callout": map[string]any{
		"rich_text": text(content), "icon": map[string]any{"type": "emoji", "emoji": emoji},
	}}
}

func paragraph(content string) map[string]any {
	return map[string]any{"object": "block", "type": "paragraph", "paragraph": map[string]any{"rich_text": text(content)}}
}

func heading(content string) map[string]any {
	return map[string]any{"object": "block", "type": "heading_2", "heading_2": map[string]any{"rich_text": text(content)}}
}

func bullet(content string) map[string]any {
	return map[string]any{"object": "block", "type": "bulleted_list_item", "bulleted_list_item": map[string]any{"rich_text": text(content)}}
}

// listItem is a point of the synthesis: its title in bold, then the detail and its topic.
func listItem(kind string, point insights.Point) map[string]any {
	parts := bold(point.Title)
	if point.Detail != "" {
		parts = append(parts, text(" — "+point.Detail)...)
	}
	if label := insights.TopicLabel(point.Topic); point.Topic != "" {
		parts = append(parts, text(" ("+label+")")...)
	}
	return map[string]any{"object": "block", "type": kind, kind: map[string]any{"rich_text": parts}}
}

func bold(content string) []any {
	parts := text(content)
	for _, part := range parts {
		part.(map[string]any)["annotations"] = map[string]any{"bold": true}
	}
	return parts
}

func moduleTable(modules []insights.ModuleStats) map[string]any {
	row := func(cells ...string) map[string]any {
		out := make([]any, len(cells))
		for i, cell := range cells {
			out[i] = text(cell)
		}
		return map[string]any{"object": "block", "type": "table_row", "table_row": map[string]any{"cells": out}}
	}
	rows := []any{row("Módulo", "Valoración media", "Valoraciones", "Conversaciones")}
	for _, module := range modules {
		average := "—"
		if module.AverageSatisfaction != nil {
			average = score(*module.AverageSatisfaction)
		}
		name := module.ModuleName
		if name == "" {
			name = module.ModuleID
		}
		rows = append(rows, row(name, average, strconv.Itoa(module.Ratings), strconv.Itoa(module.Reports)))
	}
	return map[string]any{"object": "block", "type": "table", "table": map[string]any{
		"table_width": 4, "has_column_header": true, "has_row_header": false, "children": rows,
	}}
}

// score writes a rating with a Spanish decimal comma and one decimal: 4,5.
func score(value float64) string {
	return strings.Replace(strconv.FormatFloat(value, 'f', 1, 64), ".", ",", 1)
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}
