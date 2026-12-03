// Command export writes the collected feedback as CSV files, straight from the data directory.
// It needs no running server and no admin token:
//
//	go run ./cmd/export                     # .data/exports/reports.csv and events.csv
//	go run ./cmd/export -course agentes-java
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"path/filepath"

	"github.com/lean-mind/feedback-chatbot/server/internal/composition"
	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/export"
)

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, "export:", err)
		os.Exit(1)
	}
}

func run() error {
	dataDefault := os.Getenv("DATA_DIR")
	if dataDefault == "" {
		dataDefault = ".data"
	}
	dataDir := flag.String("data", dataDefault, "data folder, for the adapters that keep files there (default $DATA_DIR or .data)")
	outDir := flag.String("out", "", "where to write the CSV files (default <data>/exports, which git ignores)")
	course := flag.String("course", "", "export only this course id")
	flag.Parse()
	if *outDir == "" {
		*outDir = filepath.Join(*dataDir, "exports")
	}

	where, err := config.LoadStorage(os.Getenv)
	if err != nil {
		return err
	}
	where.DataDir = *dataDir
	stores, err := composition.Open(where)
	if err != nil {
		return err
	}
	result, err := export.WriteFiles(context.Background(), stores.Reports, stores.Events, *outDir, *course)
	if err != nil {
		return err
	}
	fmt.Printf("%s  (%d reports)\n%s  (%d events)\n", result.ReportsPath, result.Reports, result.EventsPath, result.Events)
	return nil
}
