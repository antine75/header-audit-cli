package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"os"
	"time"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout, stderr io.Writer) int {
	fs := flag.NewFlagSet("hadit", flag.ContinueOnError)
	fs.SetOutput(stderr)
	minScore := fs.Int("min-score", 0, "minimum acceptable score (0-6)")
	timeout := fs.Duration("timeout", 10*time.Second, "per-request timeout")
	asJSON := fs.Bool("json", false, "emit JSON results")
	showMissing := fs.Bool("show-missing", false, "list missing headers")
	fs.Usage = func() {
		fmt.Fprintln(stderr, "usage: hadit urls.txt [flags]")
	}
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 1 {
		fs.Usage()
		return 2
	}
	if *minScore < 0 || *minScore > 6 {
		fmt.Fprintln(stderr, "min-score must be between 0 and 6")
		return 2
	}
	urls, err := readURLs(fs.Arg(0))
	if err != nil {
		fmt.Fprintln(stderr, "read urls:", err)
		return 2
	}
	if len(urls) == 0 {
		fmt.Fprintln(stderr, "no urls found")
		return 2
	}
	cfg := config{timeout: *timeout}
	results := auditURLs(context.Background(), urls, cfg)
	if failures := writeReport(stdout, results, *asJSON, *showMissing, *minScore); failures > 0 {
		return 1
	}
	return 0
}
