package main

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"
)

func writeReport(w io.Writer, results []result, asJSON, showMissing bool, minScore int) int {
	if asJSON {
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(results); err != nil {
			fmt.Fprintln(w, "encode:", err)
		}
		return countFailures(results, minScore)
	}
	fmt.Fprintf(w, "%-5s %-6s %s\n", "SCORE", "STATUS", "URL")
	failures := 0
	for _, r := range results {
		status := "ok"
		if r.Error != "" {
			status = "error"
			failures++
		} else if r.Score < minScore {
			status = "low"
			failures++
		}
		fmt.Fprintf(w, "%d/%-3d %-6s %s\n", r.Score, r.MaxScore, status, r.URL)
		if r.Error != "" {
			fmt.Fprintf(w, "      error: %s\n", r.Error)
		}
		if showMissing && len(r.Missing) > 0 {
			fmt.Fprintf(w, "      missing: %s\n", strings.Join(r.Missing, ", "))
		}
	}
	return failures
}

func countFailures(results []result, minScore int) int {
	failures := 0
	for _, r := range results {
		if r.Error != "" || r.Score < minScore {
			failures++
		}
	}
	return failures
}
