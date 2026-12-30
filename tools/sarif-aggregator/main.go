// Command sarif-aggregator merges the SARIF outputs of the ShiftGuard gate
// (Gitleaks, Semgrep, Trivy) into one SARIF document and a Markdown summary.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"
)

type rawDoc struct {
	Runs []json.RawMessage `json:"runs"`
}

type run struct {
	Tool struct {
		Driver struct {
			Name string `json:"name"`
		} `json:"driver"`
	} `json:"tool"`
	Results []struct {
		Level string `json:"level"`
	} `json:"results"`
}

type runSummary struct {
	Tool   string
	Counts map[string]int
	Total  int
}

func summarize(raw json.RawMessage) runSummary {
	var r run
	_ = json.Unmarshal(raw, &r)
	s := runSummary{Tool: r.Tool.Driver.Name, Counts: map[string]int{}}
	if s.Tool == "" {
		s.Tool = "unknown"
	}
	for _, res := range r.Results {
		level := res.Level
		if level == "" {
			level = "warning"
		}
		s.Counts[level]++
		s.Total++
	}
	return s
}

func levelRank(l string) int {
	switch l {
	case "error":
		return 3
	case "warning":
		return 2
	case "note":
		return 1
	default:
		return 0
	}
}

func worstExceeds(sums []runSummary, threshold string) bool {
	t := levelRank(threshold)
	for _, s := range sums {
		for level, n := range s.Counts {
			if n > 0 && levelRank(level) >= t {
				return true
			}
		}
	}
	return false
}

func renderMarkdown(sums []runSummary) string {
	ordered := append([]runSummary(nil), sums...)
	sort.Slice(ordered, func(i, j int) bool { return ordered[i].Tool < ordered[j].Tool })

	var b strings.Builder
	b.WriteString("## ShiftGuard — aggregated security findings\n\n")
	b.WriteString("| Tool | Total | Error | Warning | Note |\n")
	b.WriteString("|------|------:|------:|--------:|-----:|\n")

	total, ge, gw, gn := 0, 0, 0, 0
	for _, s := range ordered {
		b.WriteString(fmt.Sprintf("| %s | %d | %d | %d | %d |\n",
			s.Tool, s.Total, s.Counts["error"], s.Counts["warning"], s.Counts["note"]))
		total += s.Total
		ge += s.Counts["error"]
		gw += s.Counts["warning"]
		gn += s.Counts["note"]
	}
	b.WriteString(fmt.Sprintf("| **Total** | **%d** | **%d** | **%d** | **%d** |\n", total, ge, gw, gn))
	b.WriteString("\n")
	if total == 0 {
		b.WriteString("_No findings reported by the aggregated tools._\n")
	}
	return b.String()
}

func run_(inputs []string, outPath, failOn string) int {
	var allRuns []json.RawMessage
	var sums []runSummary
	valid := 0

	for _, path := range inputs {
		data, err := os.ReadFile(path)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: %v\n", path, err)
			continue
		}
		var doc rawDoc
		if err := json.Unmarshal(data, &doc); err != nil {
			fmt.Fprintf(os.Stderr, "warning: skipping %s: invalid SARIF: %v\n", path, err)
			continue
		}
		valid++
		for _, rr := range doc.Runs {
			allRuns = append(allRuns, rr)
			sums = append(sums, summarize(rr))
		}
	}

	if valid == 0 {
		fmt.Fprintln(os.Stderr, "error: no valid SARIF inputs")
		return 1
	}

	if outPath != "" {
		merged := map[string]any{
			"$schema": "https://json.schemastore.org/sarif-2.1.0.json",
			"version": "2.1.0",
			"runs":    allRuns,
		}
		b, err := json.MarshalIndent(merged, "", "  ")
		if err != nil {
			fmt.Fprintf(os.Stderr, "error: encoding merged SARIF: %v\n", err)
			return 1
		}
		if err := os.WriteFile(outPath, b, 0o644); err != nil {
			fmt.Fprintf(os.Stderr, "error: writing %s: %v\n", outPath, err)
			return 1
		}
	}

	fmt.Print(renderMarkdown(sums))

	if failOn != "" && worstExceeds(sums, failOn) {
		return 1
	}
	return 0
}

func main() {
	out := flag.String("out", "", "path to write the merged SARIF document")
	failOn := flag.String("fail-on", "", "exit non-zero if any result is at or above this level (error|warning|note)")
	flag.Parse()

	if flag.NArg() == 0 {
		fmt.Fprintln(os.Stderr, "usage: sarif-aggregator [-out merged.sarif] [-fail-on error] file.sarif ...")
		os.Exit(2)
	}
	os.Exit(run_(flag.Args(), *out, *failOn))
}
