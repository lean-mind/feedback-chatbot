package dashboard

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/feedback"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
)

func avg(v float64) *float64 { return &v }

func sample() insights.Insights {
	return insights.Insights{
		GeneratedAt: time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC),
		Courses: []insights.Course{
			{CourseID: "java", CourseName: "Agentes en Java", Reports: 12, Ratings: 9, AverageSatisfaction: avg(4.5),
				Problems: []insights.TopicCount{{Topic: feedback.TopicPacing, Count: 5}},
				Modules:  []insights.ModuleStats{{ModuleID: "modelos", ModuleName: "Modelos", Reports: 4, Ratings: 3, AverageSatisfaction: avg(4)}},
				Funnel:   insights.Funnel{InvitationsShown: 40, ChatsOpened: 15, ConversationsStarted: 13, ConversationsCompleted: 12, Learners: 20},
				Synthesis: &insights.Synthesis{Headline: "Gusta mucho, pero el lab 3 va rápido",
					Improve: []insights.Point{{Title: "Bajar el ritmo del lab 3", Detail: "Varios alumnos no llegan.", Topic: feedback.TopicPacing}},
					Works:   []insights.Point{{Title: "Labs prácticos", Detail: "Van al grano.", Topic: feedback.TopicExercises}}}},
			{CourseID: "go", CourseName: `Testing <script>alert(1)</script>`, Reports: 2, Ratings: 2, AverageSatisfaction: avg(2), FewRatings: true,
				SynthesisError: "language model unavailable"},
			{CourseID: "python", CourseName: "python"},
		},
	}
}

func render(t *testing.T) string {
	t.Helper()
	var out bytes.Buffer
	if err := Render(&out, sample()); err != nil {
		t.Fatal(err)
	}
	return out.String()
}

func TestRenderRanksCoursesAndShowsWhatToImprove(t *testing.T) {
	page := render(t)
	java, goCourse := strings.Index(page, "Agentes en Java"), strings.Index(page, "Testing &lt;script&gt;")
	if java < 0 || goCourse < 0 || java > goCourse {
		t.Fatal("courses must appear best rated first, with their names escaped")
	}
	for _, want := range []string{
		`<html lang="es"`, "4,5", "Lo más urgente", `tabindex="0"`, "9 valoraciones", "Bajar el ritmo del lab 3", "Labs prácticos",
		"Ritmo", "Modelos", "Sin valoraciones", "Pocas valoraciones", "No se pudo sintetizar",
		"2 de diciembre de 2026", `style="width: 90%"`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("dashboard does not show %q", want)
		}
	}
	if strings.Contains(page, "<script>alert") {
		t.Fatal("course names must be HTML-escaped")
	}
}

func TestRenderWarnsAtTheTopWhenSomeCoursesHaveNoSynthesis(t *testing.T) {
	page := render(t) // the sample has one course whose synthesis failed
	banner := strings.Index(page, "sin resumen")
	ranking := strings.Index(page, `id="ranking-title"`)
	if banner < 0 || banner > ranking {
		t.Fatal("a banner before the ranking must say that a course has no synthesis")
	}
	if strings.Contains(page, "request_id") {
		t.Fatal("provider details must not appear in the page")
	}

	data := sample()
	data.Courses[1].SynthesisError = ""
	data.Courses[1].Reports = 0
	var out bytes.Buffer
	if err := Render(&out, data); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "sin resumen") {
		t.Fatal("no banner when every synthesis worked")
	}
}

func TestRenderTellsApartWhyThereIsNothingUrgent(t *testing.T) {
	data := insights.Insights{
		GeneratedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
		Courses: []insights.Course{
			{CourseID: "ok", CourseName: "Con mejoras", Reports: 3, Ratings: 3, AverageSatisfaction: avg(4),
				Synthesis: &insights.Synthesis{Headline: "Va bien", Improve: []insights.Point{{Title: "Bajar el ritmo", Topic: feedback.TopicPacing}}}},
			{CourseID: "happy", CourseName: "Todo bien", Reports: 3, Ratings: 3, AverageSatisfaction: avg(5),
				Synthesis: &insights.Synthesis{Headline: "Encantados", Works: []insights.Point{{Title: "Todo", Topic: feedback.TopicContent}}}},
			{CourseID: "broken", CourseName: "Sin modelo", Reports: 3, Ratings: 3, AverageSatisfaction: avg(3),
				SynthesisError: "El modelo no respondió. Revisa la clave y el saldo."},
			{CourseID: "silent", CourseName: "Sin comentarios", Reports: 1},
		},
	}
	var out bytes.Buffer
	if err := Render(&out, data); err != nil {
		t.Fatal(err)
	}
	page := out.String()
	for _, want := range []string{"Bajar el ritmo", "Nada urgente", "No disponible", "Sin comentarios aún",
		"nada que mejorar", "El modelo no respondió. Revisa la clave y el saldo."} {
		if !strings.Contains(page, want) {
			t.Errorf("dashboard does not show %q", want)
		}
	}
	if strings.Count(page, "Nada urgente") != 1 {
		t.Error(`"Nada urgente" must only appear for the course that has a synthesis with no improvements`)
	}
}

func TestRenderExplainsAnEmptyDashboard(t *testing.T) {
	var out bytes.Buffer
	if err := Render(&out, insights.Insights{GeneratedAt: time.Now()}); err != nil {
		t.Fatal(err)
	}
	page := out.String()
	if !strings.Contains(page, "Aún no hay feedback") || strings.Contains(page, "<table") {
		t.Fatal("with no courses the page must explain it instead of showing an empty table")
	}
}

func TestRenderSurvivesHugeUnbrokenNamesAndPrints(t *testing.T) {
	page := render(t)
	for _, want := range []string{"overflow-wrap: anywhere", "@media print"} {
		if !strings.Contains(page, want) {
			t.Errorf("stylesheet lacks %q", want)
		}
	}
}

// The title id ends in _titulo: course ids only use a-z, 0-9 and "-", so "curso-<id>_titulo" can
// never equal "curso-<another id>", which a "-title" suffix could (ids "ranking" and "ranking-title").
func TestRenderCourseIdsCannotCollideWithThePagesOwnIds(t *testing.T) {
	data := insights.Insights{
		GeneratedAt: time.Date(2026, 12, 2, 10, 0, 0, 0, time.UTC),
		Courses: []insights.Course{
			{CourseID: "ranking", CourseName: "Curso ranking", Reports: 1, Ratings: 1, AverageSatisfaction: avg(4), FewRatings: true},
			{CourseID: "ranking-title", CourseName: "Curso título", Reports: 1},
		},
	}
	var out bytes.Buffer
	if err := Render(&out, data); err != nil {
		t.Fatal(err)
	}
	page := out.String()

	ids := regexp.MustCompile(`\sid="([^"]+)"`).FindAllStringSubmatch(page, -1)
	seen := map[string]bool{}
	for _, m := range ids {
		if seen[m[1]] {
			t.Errorf("id %q appears twice: links and aria-labelledby would point at the wrong element", m[1])
		}
		seen[m[1]] = true
	}
	for _, want := range []string{`id="curso-ranking"`, `href="#curso-ranking"`, `aria-labelledby="curso-ranking_titulo"`, `id="curso-ranking_titulo"`} {
		if !strings.Contains(page, want) {
			t.Errorf("course ids must be prefixed: page lacks %s", want)
		}
	}
	if !strings.Contains(page, `id="ranking"`) || !strings.Contains(page, `id="ranking-title"`) {
		t.Error("the page's own ranking ids must stay as they are")
	}
}

func TestRenderHasAThemeSwitchThatNeedsNoServer(t *testing.T) {
	page := render(t)
	button := regexp.MustCompile(`<button[^>]*data-theme-toggle[^>]*>`).FindString(page)
	if button == "" {
		t.Fatal("the dashboard needs a button to switch between the dark and the light theme")
	}
	if !strings.Contains(button, " hidden") {
		t.Errorf("without JavaScript the button would do nothing, so it starts hidden: %s", button)
	}
	if !strings.Contains(page, "Cambiar a tema") {
		t.Error("the button must say what it does")
	}
	scripts := regexp.MustCompile(`(?s)<script[^>]*>`).FindAllString(page, -1)
	for _, tag := range scripts {
		if strings.Contains(tag, "src=") {
			t.Errorf("only inline scripts are allowed, found %s", tag)
		}
	}
	if len(scripts) == 0 {
		t.Error("the switch needs a small inline script")
	}
}

func TestRenderPrintsInTheLightPaletteEvenIfTheDarkThemeWasChosen(t *testing.T) {
	page := render(t)
	_, afterPrint, found := strings.Cut(page, "@media print {")
	if !found {
		t.Fatal("no print block")
	}
	tokens, _, _ := strings.Cut(afterPrint, "* {")
	if !strings.Contains(tokens, ":root[data-theme='dark']") {
		t.Fatal("a reader who chose the dark theme must still get the light palette on paper")
	}
}

func TestRenderIsSelfContained(t *testing.T) {
	page := render(t)
	if regexp.MustCompile(`(src|href)="(https?:)?//`).MatchString(page) || strings.Contains(page, `rel="stylesheet"`) {
		t.Fatal("the dashboard must open offline: no external scripts, styles or fonts")
	}
}

// The token block is shared, byte for byte, with the docs pages (brand-ui-system).
func TestRenderUsesTheSharedBrandTokens(t *testing.T) {
	docs, err := os.ReadFile("../../../docs/index.html")
	if err != nil {
		t.Fatal(err)
	}
	block := func(page string) string {
		// html/template drops CSS comments, so compare from the first rule.
		start, end := strings.Index(page, "      :root {"), strings.Index(page, "      * {")
		if start < 0 || end < start {
			t.Fatal("token block not found")
		}
		return page[start:end]
	}
	if block(render(t)) != block(string(docs)) {
		t.Fatal("dashboard token block differs from docs/index.html")
	}
}

func TestWriteFilesSavesTheJSONAndThePagePrivately(t *testing.T) {
	dir := t.TempDir() + "/exports"
	paths, err := WriteFiles(dir, sample())
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{paths.JSON, paths.HTML} {
		info, err := os.Stat(path)
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != 0o640 {
			t.Fatalf("%s mode = %v, want 0640 (student feedback)", path, info.Mode().Perm())
		}
	}
	data, _ := os.ReadFile(paths.JSON)
	if !strings.Contains(string(data), `"courseName": "Agentes en Java"`) || !strings.Contains(string(data), `"averageSatisfaction": 4.5`) {
		t.Fatalf("insights.json = %s", data)
	}
	page, _ := os.ReadFile(paths.HTML)
	if !strings.Contains(string(page), "Bajar el ritmo del lab 3") {
		t.Fatal("dashboard.html does not hold the synthesis")
	}
}

func TestRenderUsesTheSingularForOneItem(t *testing.T) {
	one := insights.Insights{
		GeneratedAt: time.Date(2026, 12, 2, 10, 30, 0, 0, time.UTC),
		Courses: []insights.Course{{CourseID: "go", CourseName: "Testing en Go", Reports: 1, Ratings: 1,
			AverageSatisfaction: avg(4), FewRatings: true}},
	}
	var out bytes.Buffer
	if err := Render(&out, one); err != nil {
		t.Fatal(err)
	}
	page := out.String()
	for _, want := range []string{"</strong> curso</li>", "</strong> conversación con feedback</li>",
		"</strong> valoración</li>", "1 valoración ·", "1 conversación"} {
		if !strings.Contains(page, want) {
			t.Errorf("dashboard does not say %q", want)
		}
	}
	for _, bad := range []string{"1 valoraciones", "1 conversaciones", "</strong> cursos"} {
		if strings.Contains(page, bad) {
			t.Errorf("dashboard says %q for a single item", bad)
		}
	}
	// The plural still applies to every other count.
	if page := render(t); !strings.Contains(page, "</strong> cursos</li>") || !strings.Contains(page, "9 valoraciones") {
		t.Error("plural lost for several items")
	}
}

// The dashboard is a report people read and print, so it opens light whatever the system prefers;
// a theme chosen with the button is kept (the inline script in <head> applies it).
func TestRenderOpensInTheLightThemeUnlessAThemeWasChosen(t *testing.T) {
	page := render(t)
	if !regexp.MustCompile(`<html[^>]*data-theme="light"`).MatchString(page) {
		t.Error(`the page must start with <html data-theme="light"> so it is light even without JavaScript`)
	}
	if !strings.Contains(page, "localStorage.getItem('sirvi-theme')") {
		t.Error("a theme chosen earlier must still override the default")
	}
}

func TestPublisherWritesTheFilesAndSaysWhere(t *testing.T) {
	dir := t.TempDir()
	lines, err := NewPublisher(dir).Publish(context.Background(), sample())
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"insights.json", "dashboard.html"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err != nil {
			t.Errorf("%s must be written: %v", name, err)
		}
	}
	joined := strings.Join(lines, "\n")
	if !strings.Contains(joined, filepath.Join(dir, "dashboard.html")) || !strings.Contains(joined, "courses") {
		t.Errorf("the lines must say where the dashboard is and how much it holds:\n%s", joined)
	}
}

var _ insights.Publisher = (*Publisher)(nil)
