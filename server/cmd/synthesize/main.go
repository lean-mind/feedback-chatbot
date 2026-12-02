// Command synthesize reads the collected feedback, asks the language model to summarise every
// course and writes insights.json plus a self-contained dashboard.html:
//
//	LLM_API_KEY=sk-... go run ./cmd/synthesize      # .data/exports/insights.json and dashboard.html
//	LLM_API_KEY=sk-... go run ./cmd/synthesize -data /ruta/a/data -out /ruta/salida
//
// It needs no running server; it uses the same LLM_* variables as the server.
//
// Exit codes: 0 all good; 1 failed, and nothing was written (the previous dashboard stays);
// 2 some courses have no synthesis: the files are written, with a banner on the page.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/dashboard"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
	"github.com/lean-mind/feedback-chatbot/server/internal/llm"
	"github.com/lean-mind/feedback-chatbot/server/internal/storage"
)

const (
	exitFailed  = 1
	exitPartial = 2
)

func main() {
	code, err := run()
	if err != nil {
		fmt.Fprintln(os.Stderr, "synthesize:", err)
	}
	os.Exit(code)
}

// exitCode follows the contract in the package comment: a run where every course that needed a
// synthesis failed writes nothing, so a broken key never overwrites a good dashboard.
func exitCode(attempted, failed int) int {
	switch {
	case failed == 0:
		return 0
	case failed == attempted:
		return exitFailed
	default:
		return exitPartial
	}
}

func requireDataDir(dir string) error {
	info, err := os.Stat(dir)
	if err != nil || !info.IsDir() {
		return fmt.Errorf("the data folder %q does not exist: check -data (or $DATA_DIR)", dir)
	}
	return nil
}

func requireFeedback(dir string, reports, events int) error {
	if reports == 0 && events == 0 {
		return fmt.Errorf("no feedback found in %q: is it the right folder? Point to it with -data", dir)
	}
	return nil
}

func run() (int, error) {
	dataDefault := os.Getenv("DATA_DIR")
	if dataDefault == "" {
		dataDefault = ".data"
	}
	dataDir := flag.String("data", dataDefault, "directory with reports.jsonl and events.jsonl (default $DATA_DIR or .data)")
	outDir := flag.String("out", "", "where to write insights.json and dashboard.html (default <data>/exports, which git ignores)")
	flag.Parse()
	if *outDir == "" {
		*outDir = filepath.Join(*dataDir, "exports")
	}

	settings, err := config.LoadModel(os.Getenv)
	if err != nil {
		return exitFailed, err
	}
	if err := requireDataDir(*dataDir); err != nil {
		return exitFailed, err
	}
	reportStore, err := storage.NewJSONLStore(filepath.Join(*dataDir, "reports.jsonl"))
	if err != nil {
		return exitFailed, err
	}
	eventLog, err := storage.NewJSONLEventLog(filepath.Join(*dataDir, "events.jsonl"))
	if err != nil {
		return exitFailed, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	reports, err := reportStore.List(ctx, "")
	if err != nil {
		return exitFailed, err
	}
	events, err := eventLog.ListEvents(ctx, "")
	if err != nil {
		return exitFailed, err
	}
	if err := requireFeedback(*dataDir, len(reports), len(events)); err != nil {
		return exitFailed, err
	}

	model := llm.New(settings.Provider, settings.APIKey, settings.Name)
	result := insights.Build(ctx, reports, events, insights.NewSynthesizer(model), time.Now())
	for _, course := range result.Courses {
		if course.SynthesisCause != nil {
			fmt.Fprintf(os.Stderr, "warning: %s could not be synthesised: %v\n", course.CourseID, course.SynthesisCause)
		}
	}
	attempted, failed := result.Outcome()
	code := exitCode(attempted, failed)
	if code == exitFailed {
		return code, fmt.Errorf("no course could be synthesised (%d of %d failed): nothing was written, the previous files stay", failed, attempted)
	}
	paths, err := dashboard.WriteFiles(*outDir, result)
	if err != nil {
		return exitFailed, err
	}
	fmt.Printf("%s\n%s  (%d courses, %d reports)\n", paths.JSON, paths.HTML, len(result.Courses), len(reports))
	if code == exitPartial {
		fmt.Fprintf(os.Stderr, "synthesize: %d of %d courses have no synthesis; see the warnings above\n", failed, attempted)
	}
	return code, nil
}
