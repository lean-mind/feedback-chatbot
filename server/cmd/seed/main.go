// Command seed fills a data folder with made-up feedback of three courses, so the dashboard can
// be seen without real students. It refuses to write where data already exists.
package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/lean-mind/feedback-chatbot/server/internal/seed"
)

func main() {
	dataDefault := os.Getenv("DATA_DIR")
	if dataDefault == "" {
		dataDefault = ".data"
	}
	dataDir := flag.String("data", dataDefault, "directory to write reports.jsonl and events.jsonl (default $DATA_DIR or .data)")
	number := flag.Uint64("seed", 1, "number that decides the made-up data: the same number gives the same data")
	flag.Parse()

	summary, err := seed.Populate(context.Background(), *dataDir, time.Now(), *number)
	if err != nil {
		fmt.Fprintln(os.Stderr, "seed:", err)
		os.Exit(1)
	}
	if summary.Replaced {
		fmt.Println("Replaced the sample data of an earlier run (nobody had touched it).")
	}
	fmt.Printf("Wrote %d reports and %d events of %d sample courses to %s\n", summary.Reports, summary.Events, summary.Courses, *dataDir)
	more := ""
	if *dataDir != dataDefault {
		more = " -- -data " + *dataDir
	}
	fmt.Printf("Next: `npm run synthesize%s` (needs a real model, see `npm run setup`) writes the dashboard; `npm run export%s` writes the CSV files.\n", more, more)
}
