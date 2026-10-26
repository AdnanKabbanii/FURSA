package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// regrade re-runs the deterministic graders on saved outputs and rebuilds the
// report. It makes no API calls, so grader fixes never cost a rerun.
func regrade(args []string) error {
	fs := flag.NewFlagSet("regrade", flag.ExitOnError)
	dir := fs.String("dir", "", "result directory containing results.jsonl")
	fixturesPath := fs.String("fixtures", "eval/fixtures/cases.json", "fixtures file")
	modelsFlag := fs.String("models", "claude-haiku-5-5,claude-sonnet-5-5,claude-opus-5-5,gpt-6-luna,gpt-6.1-sol", "report column order")
	fs.Parse(args)
	if *dir == "" {
		return fmt.Errorf("-dir is required")
	}
	raw, err := os.ReadFile(*fixturesPath)
	if err != nil {
		return err
	}
	var fx Fixtures
	if err := json.Unmarshal(raw, &fx); err != nil {
		return err
	}
	ext := map[string]ExtractCase{}
	for _, c := range fx.Extract {
		ext[c.ID] = c
	}
	syn := map[string]SynthCase{}
	for _, c := range fx.Synthesize {
		syn[c.ID] = c
	}
	tr := map[string]TranslateCase{}
	for _, c := range fx.Translate {
		tr[c.ID] = c
	}

	results, err := loadResults(filepath.Join(*dir, "results.jsonl"))
	if err != nil {
		return err
	}
	for _, r := range results {
		if r.Salvaged || r.Error != "" {
			continue // no saved output to grade
		}
		switch r.Task {
		case "extract":
			r.Checks = gradeExtract(ext[r.CaseID], r.Output)
		case "synth":
			r.Checks = gradeSynth(syn[r.CaseID], r.Output)
		case "translate":
			r.Checks = gradeTranslate(tr[r.CaseID], r.Output)
		}
		r.Score = score(r.Checks)
	}
	sort.Slice(results, func(a, b int) bool { return results[a].key() < results[b].key() })

	b, _ := json.MarshalIndent(map[string]any{
		"is_demo": true, "regraded_at": time.Now().UTC(), "judges": judges, "task_config": taskConfig, "results": results,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(*dir, "results.json"), b, 0o644); err != nil {
		return err
	}
	report := buildReport(strings.Split(*modelsFlag, ","), results)
	if err := os.WriteFile(filepath.Join(*dir, "report.md"), []byte(report), 0o644); err != nil {
		return err
	}
	fmt.Println(report)
	return nil
}
