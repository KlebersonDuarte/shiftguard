package main

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestSummarizeCountsAndDefaultLevel(t *testing.T) {
	raw := json.RawMessage(`{"tool":{"driver":{"name":"Semgrep"}},
		"results":[{"level":"error"},{"level":"warning"},{}]}`)
	s := summarize(raw)
	if s.Tool != "Semgrep" {
		t.Fatalf("tool = %q, want Semgrep", s.Tool)
	}
	if s.Total != 3 {
		t.Fatalf("total = %d, want 3", s.Total)
	}
	if s.Counts["error"] != 1 {
		t.Fatalf("error = %d, want 1", s.Counts["error"])
	}
	if s.Counts["warning"] != 2 {
		t.Fatalf("warning = %d, want 2 (empty level defaults to warning)", s.Counts["warning"])
	}
}

func TestSummarizeUnknownTool(t *testing.T) {
	s := summarize(json.RawMessage(`{"results":[]}`))
	if s.Tool != "unknown" {
		t.Fatalf("tool = %q, want unknown", s.Tool)
	}
	if s.Total != 0 {
		t.Fatalf("total = %d, want 0", s.Total)
	}
}

func TestWorstExceeds(t *testing.T) {
	sums := []runSummary{{Tool: "x", Counts: map[string]int{"warning": 2}, Total: 2}}
	if worstExceeds(sums, "error") {
		t.Fatal("warning-only must not exceed error threshold")
	}
	if !worstExceeds(sums, "warning") {
		t.Fatal("warning must meet warning threshold")
	}
}

func TestRenderMarkdownEmpty(t *testing.T) {
	out := renderMarkdown(nil)
	if !strings.Contains(out, "No findings") {
		t.Fatalf("empty summary should note no findings, got:\n%s", out)
	}
}

func TestRenderMarkdownTotals(t *testing.T) {
	sums := []runSummary{
		{Tool: "Gitleaks", Counts: map[string]int{"error": 1}, Total: 1},
		{Tool: "Trivy", Counts: map[string]int{"error": 2, "warning": 1}, Total: 3},
	}
	out := renderMarkdown(sums)
	if !strings.Contains(out, "| **Total** | **4** | **3** | **1** | **0** |") {
		t.Fatalf("totals row wrong, got:\n%s", out)
	}
}
