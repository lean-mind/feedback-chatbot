// Command export takes the collected feedback out of the server's data, straight from the stores
// it is configured with. It needs no running server and no admin token. On a terminal it asks
// where to export to and what to export; with flags, or without a terminal (a script), it asks
// nothing:
//
//	go run ./cmd/export                          # asks where and what
//	go run ./cmd/export -to csv                  # .data/exports/reports.csv and events.csv
//	go run ./cmd/export -to jsonl -what reports  # a JSON Lines copy of the reports
//	go run ./cmd/export -to notion               # uploads the reports to the Notion database
//	go run ./cmd/export -course agentes-java
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"path/filepath"
	"strings"

	"github.com/lean-mind/feedback-chatbot/server/internal/cli"
	"github.com/lean-mind/feedback-chatbot/server/internal/composition"
	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/export"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if err := execute(ctx, os.Args[1:], os.Stdin, os.Stdout, cli.IsTerminal(os.Stdin), os.Getenv); err != nil {
		fmt.Fprintln(os.Stderr, "export:", err)
		os.Exit(1)
	}
}

var (
	destinations = []string{"csv", "jsonl", "notion"}
	kinds        = []string{"both", "reports", "events"}
)

func execute(ctx context.Context, args []string, in io.Reader, out io.Writer, interactive bool, getenv func(string) string) error {
	dataDefault := getenv("DATA_DIR")
	if dataDefault == "" {
		dataDefault = ".data"
	}
	flags := flag.NewFlagSet("export", flag.ContinueOnError)
	flags.SetOutput(out)
	dataDir := flags.String("data", dataDefault, "data folder, for the adapters that keep files there (default $DATA_DIR or .data)")
	outDir := flags.String("out", "", "where to write files (default <data>/exports, which git ignores)")
	course := flags.String("course", "", "export only this course id")
	to := flags.String("to", "", "where to: csv (files for a spreadsheet), jsonl (a copy) or notion (reports only); asked when omitted on a terminal")
	what := flags.String("what", "", "what: both, reports or events; asked when omitted on a terminal")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if *outDir == "" {
		*outDir = filepath.Join(*dataDir, "exports")
	}
	if *to != "" && !contains(destinations, *to) {
		return fmt.Errorf("-to %q is not available (use %s)", *to, strings.Join(destinations, ", "))
	}
	if *what != "" && !contains(kinds, *what) {
		return fmt.Errorf("-what %q is not available (use %s)", *what, strings.Join(kinds, ", "))
	}

	where, err := config.LoadStorage(getenv)
	if err != nil {
		return err
	}
	where.DataDir = *dataDir
	source, err := composition.Open(where)
	if err != nil {
		return err
	}

	reader := bufio.NewReader(in)
	destination, kind := *to, *what
	if destination == "" {
		destination = "csv"
		if interactive {
			index, err := cli.Choose(reader, out, "Where do you want to export to?", []string{
				"CSV files for a spreadsheet (in " + *outDir + ")",
				"A JSON Lines copy (in " + filepath.Join(*outDir, "jsonl") + ")",
				"The Notion database (reports only)",
			})
			if err != nil {
				return err
			}
			destination = destinations[index]
		}
	}
	notionOnly := destination == "notion"
	switch {
	case notionOnly && kind == "events":
		return fmt.Errorf("events cannot be exported to Notion: they are many and small, and Notion allows about 3 requests per second (use csv or jsonl)")
	case notionOnly:
		kind = "reports"
	case kind == "":
		kind = "both"
		if interactive {
			index, err := cli.Choose(reader, out, "What do you want to export?", []string{"Reports and events", "Reports only", "Events only"})
			if err != nil {
				return err
			}
			kind = kinds[index]
		}
	}
	withReports, withEvents := kind != "events", kind != "reports"

	switch destination {
	case "csv":
		result, err := export.WriteSelected(ctx, source.Reports, source.Events, *outDir, *course, withReports, withEvents)
		if err != nil {
			return err
		}
		if withReports {
			fmt.Fprintf(out, "%s  (%d reports)\n", result.ReportsPath, result.Reports)
		}
		if withEvents {
			fmt.Fprintf(out, "%s  (%d events)\n", result.EventsPath, result.Events)
		}
		return nil
	case "jsonl":
		folder := filepath.Join(*outDir, "jsonl")
		target, err := composition.OpenDestination("jsonl", folder, config.Notion{})
		if err != nil {
			return err
		}
		counts, err := copyTo(ctx, out, source, target, *course, withReports, withEvents)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s  (%d reports, %d events)\n", folder, counts.Reports, counts.Events)
		return nil
	default: // notion
		settings, err := config.LoadNotion(getenv, config.NotionNeeds{Reports: true})
		if err != nil {
			return err
		}
		target, err := composition.OpenDestination("notion", "", settings)
		if err != nil {
			return err
		}
		counts, err := copyTo(ctx, out, source, target, *course, true, false)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Uploaded %d reports to the Notion database (events are not sent to Notion).\n", counts.Reports)
		return nil
	}
}

// copyTo copies what was asked for into the destination, printing progress for long copies.
func copyTo(ctx context.Context, out io.Writer, source, target composition.Stores, course string, withReports, withEvents bool) (export.Counts, error) {
	to := export.Destination{}
	if withReports {
		to.Reports = target.Reports
	}
	if withEvents {
		to.Events = target.Events
	}
	return export.Copy(ctx, export.Source{Reports: source.Reports, Events: source.Events}, to, course,
		func(kind string, done, total int) {
			if total >= 20 && (done%10 == 0 || done == total) {
				fmt.Fprintf(out, "  %s %d/%d\n", kind, done, total)
			}
		})
}

func contains(values []string, value string) bool {
	for _, candidate := range values {
		if candidate == value {
			return true
		}
	}
	return false
}
