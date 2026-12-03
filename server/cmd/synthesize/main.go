// Command synthesize reads the collected feedback, asks the language model to summarise every
// course and publishes the result: a self-contained dashboard.html with insights.json, or a
// Feedback page inside each course page in Notion. On a terminal it asks which; -to decides:
//
//	LLM_API_KEY=sk-... go run ./cmd/synthesize      # .data/exports/insights.json and dashboard.html
//	LLM_API_KEY=sk-... go run ./cmd/synthesize -data /ruta/a/data -out /ruta/salida
//	LLM_API_KEY=sk-... go run ./cmd/synthesize -to notion
//
// It needs no running server; it uses the same LLM_* variables as the server.
//
// Exit codes: 0 all good; 1 failed, and nothing was written (the previous dashboard stays);
// 2 some courses have no synthesis: the files are written, with a banner on the page.
package main

import (
	"bufio"
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/cli"
	"github.com/lean-mind/feedback-chatbot/server/internal/composition"
	"github.com/lean-mind/feedback-chatbot/server/internal/config"
	"github.com/lean-mind/feedback-chatbot/server/internal/insights"
	"github.com/lean-mind/feedback-chatbot/server/internal/llm"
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

// terminal is what the command talks to: its input and output, whether a person is typing (so it
// may ask questions), and how to open a page for them. Tests give it their own.
type terminal struct {
	in          io.Reader
	out, errOut io.Writer
	interactive bool
	open        func(path string) // nil does nothing
	getenv      func(string) string
}

var destinations = []string{"dashboard", "notion"}

func run() (int, error) {
	return execute(context.Background(), os.Args[1:], terminal{
		in: os.Stdin, out: os.Stdout, errOut: os.Stderr, interactive: cli.IsTerminal(os.Stdin), getenv: os.Getenv,
		open: func(path string) {
			if cli.IsTerminal(os.Stdout) {
				if err := cli.Open(path); err != nil {
					fmt.Fprintln(os.Stdout, "Could not open it automatically; open the file above in your browser.")
				}
			}
		},
	})
}

func execute(ctx context.Context, args []string, t terminal) (int, error) {
	dataDefault := t.getenv("DATA_DIR")
	if dataDefault == "" {
		dataDefault = ".data"
	}
	flags := flag.NewFlagSet("synthesize", flag.ContinueOnError)
	flags.SetOutput(t.errOut)
	dataDir := flags.String("data", dataDefault, "data folder, for the adapters that keep files there (default $DATA_DIR or .data)")
	outDir := flags.String("out", "", "where to write insights.json and dashboard.html (default <data>/exports, which git ignores)")
	to := flags.String("to", "", "where to publish: dashboard (a page) or notion (a Feedback page in each course page); asked when omitted on a terminal")
	if err := flags.Parse(args); err != nil {
		return exitFailed, err
	}
	if *outDir == "" {
		*outDir = filepath.Join(*dataDir, "exports")
	}
	if *to != "" && !slices.Contains(destinations, *to) {
		return exitFailed, fmt.Errorf("-to %q is not available (use %s)", *to, strings.Join(destinations, ", "))
	}

	settings, err := config.LoadModel(t.getenv)
	if err != nil {
		return exitFailed, err
	}
	if err := requireDataDir(*dataDir); err != nil {
		return exitFailed, err
	}

	destination := *to
	if destination == "" {
		destination = "dashboard"
		if t.interactive {
			index, err := cli.Choose(bufio.NewReader(t.in), t.out, "Where do you want to publish the synthesis?", []string{
				"A dashboard.html page (in " + *outDir + ")",
				"Notion: a Feedback page inside each course page",
			})
			if err != nil {
				return exitFailed, err
			}
			destination = destinations[index]
		}
	}
	// The destination is opened before the model is asked: a wrong setup must not cost money.
	var notionSettings config.Notion
	if destination == "notion" {
		if notionSettings, err = config.LoadNotion(t.getenv, config.NotionNeeds{Courses: true}); err != nil {
			return exitFailed, err
		}
	}
	publisher, err := composition.OpenPublisher(destination, *outDir, notionSettings)
	if err != nil {
		return exitFailed, err
	}

	where, err := config.LoadStorage(t.getenv)
	if err != nil {
		return exitFailed, err
	}
	where.DataDir = *dataDir
	stores, err := composition.Open(where)
	if err != nil {
		return exitFailed, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	reports, err := stores.Reports.List(ctx, "")
	if err != nil {
		return exitFailed, err
	}
	events, err := stores.Events.ListEvents(ctx, "")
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
			fmt.Fprintf(t.errOut, "warning: %s could not be synthesised: %v\n", course.CourseID, course.SynthesisCause)
		}
	}
	attempted, failed := result.Outcome()
	code := exitCode(attempted, failed)
	if code == exitFailed {
		return code, fmt.Errorf("no course could be synthesised (%d of %d failed): nothing was published, what was there stays", failed, attempted)
	}
	lines, err := publisher.Publish(ctx, result)
	for _, line := range lines {
		fmt.Fprintln(t.out, line)
	}
	if err != nil {
		return exitFailed, err
	}
	if destination == "dashboard" {
		if page, err := filepath.Abs(filepath.Join(*outDir, "dashboard.html")); err == nil {
			fmt.Fprintf(t.out, "\nDashboard ready: %s\n", page)
			if t.open != nil {
				t.open(page)
			}
		}
	}
	if code == exitPartial {
		fmt.Fprintf(t.errOut, "synthesize: %d of %d courses have no synthesis; see the warnings above\n", failed, attempted)
	}
	return code, nil
}
