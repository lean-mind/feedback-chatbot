// Command synthesize reads the collected feedback, asks the language model to summarise every
// course and writes insights.json plus a self-contained dashboard.html:
//
//	LLM_API_KEY=sk-... go run ./cmd/synthesize      # .data/exports/insights.json and dashboard.html
//	LLM_API_KEY=sk-... go run ./cmd/synthesize -data /ruta/a/data -out /ruta/salida
//
// It needs no running server; it uses the same LLM_* variables as the server.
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

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "synthesize:", err)
		os.Exit(1)
	}
}

func run() error {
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
		return err
	}
	reportStore, err := storage.NewJSONLStore(filepath.Join(*dataDir, "reports.jsonl"))
	if err != nil {
		return err
	}
	eventLog, err := storage.NewJSONLEventLog(filepath.Join(*dataDir, "events.jsonl"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	reports, err := reportStore.List(ctx, "")
	if err != nil {
		return err
	}
	events, err := eventLog.ListEvents(ctx, "")
	if err != nil {
		return err
	}

	model := llm.New(settings.Provider, settings.APIKey, settings.Name)
	result := insights.Build(ctx, reports, events, insights.NewSynthesizer(model), time.Now())
	for _, course := range result.Courses {
		if course.SynthesisError != "" {
			fmt.Fprintf(os.Stderr, "warning: %s could not be synthesised: %s\n", course.CourseID, course.SynthesisError)
		}
	}
	paths, err := dashboard.WriteFiles(*outDir, result)
	if err != nil {
		return err
	}
	fmt.Printf("%s\n%s  (%d courses, %d reports)\n", paths.JSON, paths.HTML, len(result.Courses), len(reports))
	return nil
}
