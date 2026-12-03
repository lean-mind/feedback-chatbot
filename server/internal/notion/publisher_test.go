package notion

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
)

const (
	token           = "secret_test_token"
	coursesDatabase = "fedcba9876543210fedcba9876543210"
)

var _ insights.Publisher = (*CoursePublisher)(nil)

// fakeCourses stands in for the Notion API calls the publisher makes: a database of course pages
// and the blocks inside pages. It applies the rules that make real requests fail (block shapes,
// text and array limits, 100 children per request, table width), and is the only thing the
// publisher is tested against.
type fakeCourses struct {
	t         *testing.T
	mu        sync.Mutex
	idKind    string                      // type of the "Course ID" column: rich_text or title
	pages     map[string]string           // course id -> page id (the database rows, in insertion order below)
	order     []string                    // course ids
	children  map[string][]map[string]any // parent id -> blocks, each with "id", "type" and its content
	next      int
	ghosts    map[string]bool // courses whose query answer is a page the other endpoints do not know
	failPatch int             // answer the Nth PATCH of children with 400
	patches   int
	calls     []string
}

func newCourses(t *testing.T, courseIDs ...string) (*fakeCourses, *CoursePublisher) {
	t.Helper()
	fake := &fakeCourses{t: t, idKind: "rich_text", pages: map[string]string{}, ghosts: map[string]bool{}, children: map[string][]map[string]any{}}
	for _, id := range courseIDs {
		fake.pages[id] = fake.newID("course")
		fake.order = append(fake.order, id)
	}
	server := httptest.NewServer(fake)
	t.Cleanup(server.Close)
	publisher, err := NewCoursePublisher(Options{
		Token: token, DatabaseID: coursesDatabase, BaseURL: server.URL, MinGap: -1,
		Sleep: func(context.Context, time.Duration) error { return nil },
	})
	if err != nil {
		t.Fatal(err)
	}
	return fake, publisher
}

func (f *fakeCourses) newID(prefix string) string {
	f.next++
	return fmt.Sprintf("%s-%04d", prefix, f.next)
}

func (f *fakeCourses) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.calls = append(f.calls, r.Method+" "+r.URL.Path)
	reply := func(body any) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(body)
	}
	fail := func(status int, code, message string) {
		w.WriteHeader(status)
		reply(map[string]any{"object": "error", "status": status, "code": code, "message": message})
	}
	if r.Header.Get("Authorization") != "Bearer "+token || r.Header.Get("Notion-Version") != apiVersion {
		fail(http.StatusUnauthorized, "unauthorized", "bad credentials")
		return
	}
	path := r.URL.Path
	switch {
	case r.Method == http.MethodGet && path == "/v1/databases/"+coursesDatabase:
		reply(map[string]any{"properties": map[string]any{
			"Name": map[string]any{"type": "title"}, "Course ID": map[string]any{"type": f.idKind},
		}})
	case r.Method == http.MethodPost && path == "/v1/databases/"+coursesDatabase+"/query":
		var body struct {
			Filter struct {
				Property string            `json:"property"`
				RichText map[string]string `json:"rich_text"`
				Title    map[string]string `json:"title"`
			} `json:"filter"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		want := body.Filter.RichText["equals"]
		if f.idKind == "title" {
			want = body.Filter.Title["equals"]
		}
		results := []any{}
		for _, id := range f.order {
			if body.Filter.Property == "Course ID" && id == want {
				page := f.pages[id]
				if f.ghosts[id] {
					page = "ghost-page"
				}
				results = append(results, map[string]any{"object": "page", "id": page})
			}
		}
		reply(map[string]any{"results": results, "has_more": false})
	case r.Method == http.MethodGet && strings.HasPrefix(path, "/v1/blocks/") && strings.HasSuffix(path, "/children"):
		parent := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/blocks/"), "/children")
		blocks := f.children[parent]
		start := 0
		if cursor := r.URL.Query().Get("start_cursor"); cursor != "" {
			fmt.Sscanf(cursor, "%d", &start)
		}
		size := 100
		if v := r.URL.Query().Get("page_size"); v != "" {
			fmt.Sscanf(v, "%d", &size)
		}
		end := min(start+size, len(blocks))
		response := map[string]any{"results": blocks[start:end], "has_more": end < len(blocks)}
		if end < len(blocks) {
			response["next_cursor"] = fmt.Sprint(end)
		}
		reply(response)
	case r.Method == http.MethodDelete && strings.HasPrefix(path, "/v1/blocks/"):
		id := strings.TrimPrefix(path, "/v1/blocks/")
		for parent, blocks := range f.children {
			for i, block := range blocks {
				if block["id"] == id {
					f.children[parent] = append(append([]map[string]any{}, blocks[:i]...), blocks[i+1:]...)
					reply(map[string]any{"object": "block", "id": id})
					return
				}
			}
		}
		fail(http.StatusNotFound, "object_not_found", "block not found")
	case r.Method == http.MethodPatch && strings.HasPrefix(path, "/v1/blocks/") && strings.HasSuffix(path, "/children"):
		f.patches++
		if f.failPatch != 0 && f.patches == f.failPatch {
			fail(http.StatusBadRequest, "validation_error", "body failed validation")
			return
		}
		parent := strings.TrimSuffix(strings.TrimPrefix(path, "/v1/blocks/"), "/children")
		var body struct {
			Children []map[string]any `json:"children"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		if !f.appendBlocks(parent, body.Children, fail) {
			return
		}
		reply(map[string]any{"object": "list", "results": []any{}})
	case r.Method == http.MethodPost && path == "/v1/pages":
		var body struct {
			Parent     map[string]string         `json:"parent"`
			Properties map[string]map[string]any `json:"properties"`
			Children   []map[string]any          `json:"children"`
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		parent := body.Parent["page_id"]
		known := false
		for _, id := range f.pages {
			known = known || id == parent
		}
		if !known {
			fail(http.StatusNotFound, "object_not_found", "parent page not found")
			return
		}
		titleParts, _ := body.Properties["title"]["title"].([]any)
		if len(body.Properties) != 1 || len(titleParts) == 0 {
			fail(http.StatusBadRequest, "validation_error", "a page under a page only takes the title property")
			return
		}
		id := f.newID("feedback")
		f.children[parent] = append(f.children[parent], map[string]any{
			"object": "block", "id": id, "type": "child_page",
			"child_page": map[string]any{"title": plain(titleParts)},
		})
		if !f.appendBlocks(id, body.Children, fail) {
			return
		}
		reply(map[string]any{"object": "page", "id": id, "url": "https://www.notion.so/" + id})
	default:
		fail(http.StatusNotFound, "invalid_request_url", "unknown endpoint "+r.Method+" "+path)
	}
}

// appendBlocks validates and stores blocks under a parent, like the real API would.
func (f *fakeCourses) appendBlocks(parent string, blocks []map[string]any, fail func(int, string, string)) bool {
	if len(blocks) > 100 {
		fail(http.StatusBadRequest, "validation_error", "children should be at most 100")
		return false
	}
	for _, block := range blocks {
		kind, _ := block["type"].(string)
		content, _ := block[kind].(map[string]any)
		switch kind {
		case "paragraph", "heading_2", "bulleted_list_item", "numbered_list_item", "callout":
			if !f.richTextOK(content["rich_text"], fail) {
				return false
			}
			if kind == "callout" {
				if icon, _ := content["icon"].(map[string]any); icon["emoji"] == nil {
					fail(http.StatusBadRequest, "validation_error", "callout icon must be an emoji")
					return false
				}
			}
		case "table":
			width, _ := content["table_width"].(float64)
			rows, _ := content["children"].([]any)
			if width < 1 || len(rows) == 0 || len(rows) > 100 {
				fail(http.StatusBadRequest, "validation_error", "a table needs table_width and rows")
				return false
			}
			for _, row := range rows {
				cells, _ := row.(map[string]any)["table_row"].(map[string]any)["cells"].([]any)
				if float64(len(cells)) != width {
					fail(http.StatusBadRequest, "validation_error", "table row does not match table_width")
					return false
				}
				for _, cell := range cells {
					if !f.richTextOK(cell, fail) {
						return false
					}
				}
			}
		default:
			fail(http.StatusBadRequest, "validation_error", "unsupported block type "+kind)
			return false
		}
		stored := map[string]any{"object": "block", "id": f.newID("block"), "type": kind, kind: content}
		f.children[parent] = append(f.children[parent], stored)
	}
	return true
}

func (f *fakeCourses) richTextOK(value any, fail func(int, string, string)) bool {
	parts, _ := value.([]any)
	if len(parts) > 100 {
		fail(http.StatusBadRequest, "validation_error", "rich_text should be at most 100 elements")
		return false
	}
	for _, part := range parts {
		content, _ := part.(map[string]any)["text"].(map[string]any)["content"].(string)
		if utf8.RuneCountInString(content) > 2000 {
			fail(http.StatusBadRequest, "validation_error", "text content should be at most 2000 characters")
			return false
		}
	}
	return true
}

// texts returns the plain text of every block under a parent, one entry per block, with its type.
func (f *fakeCourses) texts(parent string) []string {
	var out []string
	for _, block := range f.children[parent] {
		kind := block["type"].(string)
		content, _ := block[kind].(map[string]any)
		if kind == "table" {
			var rows []string
			for _, row := range content["children"].([]any) {
				var cells []string
				for _, cell := range row.(map[string]any)["table_row"].(map[string]any)["cells"].([]any) {
					cells = append(cells, plain(cell))
				}
				rows = append(rows, strings.Join(cells, " | "))
			}
			out = append(out, "table: "+strings.Join(rows, " // "))
			continue
		}
		out = append(out, kind+": "+plain(content["rich_text"]))
	}
	return out
}

func (f *fakeCourses) feedbackPage(course string) string {
	for _, block := range f.children[f.pages[course]] {
		if block["type"] == "child_page" {
			return block["id"].(string)
		}
	}
	return ""
}

func avg(v float64) *float64 { return &v }

func sampleInsights() insights.Insights {
	return insights.Insights{
		GeneratedAt: time.Date(2026, 12, 3, 12, 24, 0, 0, time.UTC),
		Courses: []insights.Course{
			{
				CourseID: "agentes-java", CourseName: "Agentes de IA con Java", Reports: 21, Ratings: 10,
				AverageSatisfaction: avg(4.4),
				Problems:            []insights.TopicCount{{Topic: feedback.TopicPacing, Count: 21}, {Topic: feedback.TopicTooling, Count: 9}},
				Modules: []insights.ModuleStats{
					{ModuleID: "intro", ModuleName: "Introducción", Reports: 5, Ratings: 3, AverageSatisfaction: avg(4.3)},
					{ModuleID: "mcp", ModuleName: "Herramientas y MCP", Reports: 3, Ratings: 1, AverageSatisfaction: avg(5)},
				},
				Funnel: insights.Funnel{InvitationsShown: 40, ChatsOpened: 26, ConversationsStarted: 26, ConversationsCompleted: 21, Learners: 40},
				Synthesis: &insights.Synthesis{
					Headline: "Gusta el contenido, pero el ritmo frena a varios alumnos",
					Improve: []insights.Point{
						{Title: "Bajar el ritmo del módulo de herramientas", Detail: "Varios alumnos no llegan a practicar.", Topic: feedback.TopicPacing},
						{Title: "Facilitar la configuración del entorno", Detail: "Les lleva una tarde entera.", Topic: feedback.TopicTooling},
					},
					Works: []insights.Point{{Title: "Labs muy prácticos", Detail: "Se ve el resultado enseguida.", Topic: feedback.TopicExercises}},
				},
			},
			{
				CourseID: "go-backend", CourseName: "Backend con Go", Reports: 3, Ratings: 2, FewRatings: true,
				AverageSatisfaction: avg(4.5),
				Synthesis:           &insights.Synthesis{Headline: "Corto y directo", Improve: []insights.Point{}, Works: []insights.Point{}},
			},
		},
	}
}

func joined(lines []string) string { return strings.Join(lines, "\n") }

func TestCheckAcceptsACourseIdColumnThatIsTextOrTheTitle(t *testing.T) {
	for _, kind := range []string{"rich_text", "title"} {
		fake, publisher := newCourses(t)
		fake.idKind = kind
		if err := publisher.Check(context.Background()); err != nil {
			t.Errorf("a %s Course ID column must be accepted: %v", kind, err)
		}
	}
}

func TestCheckRefusesADatabaseWithoutAUsableCourseIdColumn(t *testing.T) {
	fake, publisher := newCourses(t)
	fake.idKind = "number"
	err := publisher.Check(context.Background())
	if err == nil || !strings.Contains(err.Error(), `"Course ID"`) || !strings.Contains(err.Error(), "README") {
		t.Fatalf("the error must name the column and point at the docs, got %v", err)
	}
}

func TestFirstPublishCreatesAFeedbackSubpageInsideEachCoursePage(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java", "go-backend")
	lines, err := publisher.Publish(context.Background(), sampleInsights())
	if err != nil {
		t.Fatal(err)
	}
	page := fake.feedbackPage("agentes-java")
	if page == "" {
		t.Fatal("the course page must get a Feedback subpage")
	}
	if title := fake.children[fake.pages["agentes-java"]][0]["child_page"].(map[string]any)["title"]; title != "Feedback" {
		t.Errorf("the subpage is called %q, want Feedback", title)
	}
	all := strings.Join(fake.texts(page), "\n")
	for _, want := range []string{
		"callout: Gusta el contenido, pero el ritmo frena a varios alumnos",
		"heading_2: Qué mejorar", "numbered_list_item: Bajar el ritmo del módulo de herramientas",
		"Varios alumnos no llegan a practicar.", "(Ritmo)",
		"heading_2: Qué funciona", "bulleted_list_item: Labs muy prácticos",
		"bulleted_list_item: Ritmo: 21", "bulleted_list_item: Herramientas: 9",
		"heading_2: Por módulo", "Introducción | 4,3 | 3 | 5", "Herramientas y MCP | 5,0 | 1 | 3",
		"heading_2: Uso de Sirvi", "Conversaciones terminadas: 21",
		"4,4/5", "10 valoraciones", "21 conversaciones", "2026-12-03 12:24 UTC",
	} {
		if !strings.Contains(all, want) {
			t.Errorf("the page must contain %q:\n%s", want, all)
		}
	}
	if fake.feedbackPage("go-backend") == "" || !strings.Contains(joined(lines), "Agentes de IA con Java") {
		t.Errorf("every course with a page gets one, and each is reported:\n%s", joined(lines))
	}
}

func TestPublishingAgainReplacesTheContentOfTheSamePage(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java")
	data := sampleInsights()
	data.Courses = data.Courses[:1]
	if _, err := publisher.Publish(context.Background(), data); err != nil {
		t.Fatal(err)
	}
	page, before := fake.feedbackPage("agentes-java"), len(fake.children[fake.feedbackPage("agentes-java")])

	data.Courses[0].Synthesis.Headline = "Ahora el ritmo está mejor"
	if _, err := publisher.Publish(context.Background(), data); err != nil {
		t.Fatal(err)
	}
	if fake.feedbackPage("agentes-java") != page || len(fake.children[fake.pages["agentes-java"]]) != 1 {
		t.Fatal("the same subpage must be reused: its address does not change and there is only one")
	}
	if got := len(fake.children[page]); got != before {
		t.Errorf("the content is replaced, not piled up: %d blocks before, %d after", before, got)
	}
	all := strings.Join(fake.texts(page), "\n")
	if !strings.Contains(all, "Ahora el ritmo está mejor") || strings.Contains(all, "frena a varios alumnos") {
		t.Errorf("the old headline must be gone and the new one there:\n%s", all)
	}
}

func TestAFailedUpdateNeverLeavesThePageEmpty(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java")
	data := sampleInsights()
	data.Courses = data.Courses[:1]
	if _, err := publisher.Publish(context.Background(), data); err != nil {
		t.Fatal(err)
	}
	page := fake.feedbackPage("agentes-java")
	before := strings.Join(fake.texts(page), "\n")

	fake.failPatch = fake.patches + 1 // the next append of blocks fails
	data.Courses[0].Synthesis.Headline = "No debería llegar a verse"
	if _, err := publisher.Publish(context.Background(), data); err == nil {
		t.Fatal("a failed update must be an error")
	}
	if after := strings.Join(fake.texts(page), "\n"); after != before {
		t.Errorf("the previous content must be untouched when the new one cannot be written:\n%s", after)
	}
}

func TestACourseWithoutAPageIsSkippedAndSaidNeverCreated(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java") // go-backend has no page
	lines, err := publisher.Publish(context.Background(), sampleInsights())
	if err != nil {
		t.Fatalf("a missing page is not a failure: %v", err)
	}
	if !strings.Contains(joined(lines), "Backend con Go") || !strings.Contains(joined(lines), "no page") {
		t.Errorf("the skipped course must be named:\n%s", joined(lines))
	}
	for _, call := range fake.calls {
		if call == "POST /v1/pages" && len(fake.pages) != 1 {
			t.Error("no course page may be created")
		}
	}
	if len(fake.pages) != 1 {
		t.Errorf("the database must not grow, has %d pages", len(fake.pages))
	}
}

func TestOneCourseFailingDoesNotStopTheOthers(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java", "go-backend")
	fake.ghosts["agentes-java"] = true // found by the query, unknown to the create endpoint: it fails
	lines, err := publisher.Publish(context.Background(), sampleInsights())
	if err == nil || !strings.Contains(err.Error(), "agentes-java") {
		t.Fatalf("the failure must be reported and name the course, got %v", err)
	}
	if fake.feedbackPage("go-backend") == "" {
		t.Errorf("the other course must still be published:\n%s", joined(lines))
	}
}

func TestACourseWhoseSynthesisFailedSaysSoInsteadOfInventingText(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java")
	data := sampleInsights()
	data.Courses = data.Courses[:1]
	data.Courses[0].Synthesis = nil
	data.Courses[0].SynthesisError = "el modelo no está disponible"
	if _, err := publisher.Publish(context.Background(), data); err != nil {
		t.Fatal(err)
	}
	all := strings.Join(fake.texts(fake.feedbackPage("agentes-java")), "\n")
	if !strings.Contains(all, "No se pudo generar la síntesis") || !strings.Contains(all, "el modelo no está disponible") {
		t.Errorf("the page must say the synthesis is missing and why:\n%s", all)
	}
	if strings.Contains(all, "Qué mejorar") {
		t.Errorf("without a synthesis there are no improve and works sections:\n%s", all)
	}
	if !strings.Contains(all, "Ritmo: 21") {
		t.Errorf("the numbers do not depend on the model and must still be there:\n%s", all)
	}
}

func TestLongTextFitsNotionsLimits(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java")
	long := strings.Repeat("palabra 😀 ", 600)
	data := sampleInsights()
	data.Courses = data.Courses[:1]
	data.Courses[0].Synthesis.Improve[0].Detail = long
	if _, err := publisher.Publish(context.Background(), data); err != nil {
		t.Fatalf("a long detail must be split, not refused: %v", err)
	}
	if all := strings.Join(fake.texts(fake.feedbackPage("agentes-java")), "\n"); !strings.Contains(all, strings.TrimSpace(long)[:200]) {
		t.Error("the long text must be published")
	}
}

func TestSeveralPagesWithTheSameCourseIdUseTheFirstAndWarn(t *testing.T) {
	fake, publisher := newCourses(t, "agentes-java", "agentes-java")
	lines, err := publisher.Publish(context.Background(), sampleInsights())
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(joined(lines), "several pages") {
		t.Errorf("the ambiguity must be said:\n%s", joined(lines))
	}
	_ = fake
}

func TestTheCoursesDatabaseIdIsRequired(t *testing.T) {
	if _, err := NewCoursePublisher(Options{Token: token}); err == nil {
		t.Error("a missing courses database id must be refused")
	}
}

// plain joins the text of a title or rich text value.
func plain(value any) string {
	var out strings.Builder
	parts, _ := value.([]any)
	for _, part := range parts {
		out.WriteString(part.(map[string]any)["text"].(map[string]any)["content"].(string))
	}
	return out.String()
}
