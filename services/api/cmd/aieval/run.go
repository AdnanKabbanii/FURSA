package main

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/fursa/fursa/services/api/internal/ai"
)

// Effort per task mirrors the intended production setting: cheap structured
// stages at low effort, synthesis at medium. Same setting for every model.
var taskConfig = map[string]struct {
	effort    string
	maxTokens int64
}{
	"extract":   {"low", 4000},
	"translate": {"low", 4000},
	"synth":     {"medium", 16000},
	"judge":     {"medium", 8000},
}

type Result struct {
	Task      string                `json:"task"`
	CaseID    string                `json:"case_id"`
	Model     string                `json:"model"`
	Rep       int                   `json:"rep"`
	Error     string                `json:"error,omitempty"`
	Output    string                `json:"output"`
	Checks    []Check               `json:"checks"`
	Score     float64               `json:"score"`
	Usage     ai.Usage              `json:"usage"`
	CostUSD   float64               `json:"cost_usd"`
	LatencyMS int64                 `json:"latency_ms"`
	Judges    map[string]JudgeScore `json:"judges,omitempty"`
	JudgeCost float64               `json:"judge_cost_usd"`
	// Salvaged results were recovered from a run log: score, cost and latency
	// only, no output or judge scores.
	Salvaged bool `json:"salvaged,omitempty"`
}

func (r *Result) key() string { return fmt.Sprintf("%s|%s|%s|%d", r.Task, r.CaseID, r.Model, r.Rep) }

func run(ctx context.Context, client *ai.Client, args []string) error {
	fs := flag.NewFlagSet("run", flag.ExitOnError)
	modelsFlag := fs.String("models", "claude-haiku-5-5,claude-sonnet-5-5,claude-opus-5-5,gpt-6-luna,gpt-6.1-sol", "comma-separated model keys")
	casesFlag := fs.String("cases", "", "comma-separated case ids (default all)")
	reps := fs.Int("reps", 1, "repetitions per case and model")
	noJudge := fs.Bool("no-judge", false, "skip LLM judging")
	outDir := fs.String("out", "eval/results", "output directory")
	resume := fs.String("resume", "", "existing result directory: skip completed calls and append to its results.jsonl")
	tasksFlag := fs.String("tasks", "extract,synth,translate", "comma-separated tasks to run")
	fixturesPath := fs.String("fixtures", "eval/fixtures/cases.json", "fixtures file")
	fs.Parse(args)

	raw, err := os.ReadFile(*fixturesPath)
	if err != nil {
		return err
	}
	var fx Fixtures
	if err := json.Unmarshal(raw, &fx); err != nil {
		return err
	}
	if !fx.IsDemo {
		return errors.New("fixtures must be marked is_demo")
	}
	models := strings.Split(*modelsFlag, ",")
	only := map[string]bool{}
	for _, id := range strings.Split(*casesFlag, ",") {
		if id != "" {
			only[id] = true
		}
	}
	tasks := map[string]bool{}
	for _, t := range strings.Split(*tasksFlag, ",") {
		tasks[t] = true
	}
	want := func(task, id string) bool { return tasks[task] && (len(only) == 0 || only[id]) }

	// Results are appended to results.jsonl as each call finishes, so an
	// interrupted run keeps everything it paid for and -resume skips it.
	dir := *resume
	if dir == "" {
		dir = filepath.Join(*outDir, time.Now().UTC().Format("20060102T150405Z"))
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	prior, err := loadResults(filepath.Join(dir, "results.jsonl"))
	if err != nil {
		return err
	}
	done := map[string]bool{}
	for _, r := range prior {
		if r.Error == "" {
			done[r.key()] = true
		}
	}
	sink, err := os.OpenFile(filepath.Join(dir, "results.jsonl"), os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	defer sink.Close()

	type job struct {
		res   *Result
		req   ai.Request
		grade func(string) []Check
		judge func(string) (system, user string, schema map[string]any)
	}
	var jobs []job
	for rep := 1; rep <= *reps; rep++ {
		for _, m := range models {
			for _, c := range fx.Extract {
				if !want("extract", c.ID) {
					continue
				}
				jobs = append(jobs, job{
					res:   &Result{Task: "extract", CaseID: c.ID, Model: m, Rep: rep},
					req:   ai.Request{System: extractSystem, User: extractUser(c), SchemaName: "extraction", Schema: extractSchema},
					grade: func(t string) []Check { return gradeExtract(c, t) },
				})
			}
			for _, c := range fx.Synthesize {
				if !want("synth", c.ID) {
					continue
				}
				jobs = append(jobs, job{
					res:   &Result{Task: "synth", CaseID: c.ID, Model: m, Rep: rep},
					req:   ai.Request{System: synthSystem, User: synthUser(c), SchemaName: "assessment", Schema: synthSchema},
					grade: func(t string) []Check { return gradeSynth(c, t) },
					judge: func(t string) (string, string, map[string]any) {
						return judgeSynthSystem, judgeSynthUser(c, t), judgeSynthSchema
					},
				})
			}
			for _, c := range fx.Translate {
				if !want("translate", c.ID) {
					continue
				}
				jobs = append(jobs, job{
					res:   &Result{Task: "translate", CaseID: c.ID, Model: m, Rep: rep},
					req:   ai.Request{System: translateSystem, User: translateUser(c), SchemaName: "translation", Schema: translateSchema},
					grade: func(t string) []Check { return gradeTranslate(c, t) },
					judge: func(t string) (string, string, map[string]any) {
						return judgeTranslateSystem, judgeTranslateUser(c, t), judgeTranslateSchema
					},
				})
			}
		}
	}

	pending := jobs[:0]
	for _, j := range jobs {
		if !done[j.res.key()] {
			pending = append(pending, j)
		}
	}
	jobs = pending
	fmt.Fprintf(os.Stderr, "%d calls to run (%d already saved in %s)\n", len(jobs), len(done), dir)

	// Bounded concurrency per provider keeps us inside rate limits.
	sems := map[ai.Provider]chan struct{}{ai.Anthropic: make(chan struct{}, 4), ai.OpenAI: make(chan struct{}, 4)}
	call := func(model string, req ai.Request) (ai.Response, error) {
		sem := sems[ai.Models[model].Provider]
		sem <- struct{}{}
		defer func() { <-sem }()
		cctx, cancel := context.WithTimeout(ctx, 5*time.Minute)
		defer cancel()
		return client.Complete(cctx, model, req)
	}

	var wg sync.WaitGroup
	var mu sync.Mutex
	finished := 0
	for _, j := range jobs {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			cfg := taskConfig[j.res.Task]
			j.req.Effort, j.req.MaxTokens = cfg.effort, cfg.maxTokens
			resp, err := call(j.res.Model, j.req)
			r := j.res
			r.Output, r.Usage, r.CostUSD, r.LatencyMS = resp.Text, resp.Usage, resp.CostUSD, resp.Latency.Milliseconds()
			if err != nil {
				r.Error = err.Error()
			} else {
				r.Checks = j.grade(resp.Text)
				r.Score = score(r.Checks)
				if j.judge != nil && !*noJudge {
					r.Judges = map[string]JudgeScore{}
					sys, user, schema := j.judge(resp.Text)
					jc := taskConfig["judge"]
					for _, jm := range judges {
						jr, jerr := call(jm, ai.Request{System: sys, User: user, SchemaName: "review", Schema: schema, Effort: jc.effort, MaxTokens: jc.maxTokens})
						mu.Lock()
						r.JudgeCost += jr.CostUSD
						mu.Unlock()
						if jerr != nil {
							r.Judges[jm] = JudgeScore{"error": jerr.Error()}
							continue
						}
						s, perr := parseJudge(jr.Text)
						if perr != nil {
							s = JudgeScore{"error": perr.Error()}
						}
						r.Judges[jm] = s
					}
				}
			}
			mu.Lock()
			finished++
			if line, err := json.Marshal(r); err == nil {
				sink.Write(append(line, '\n'))
			}
			fmt.Fprintf(os.Stderr, "[%d/%d] %-9s %-28s %-18s score=%.2f $%.4f %dms %s\n", finished, len(jobs), r.Task, r.CaseID, r.Model, r.Score, r.CostUSD, r.LatencyMS, r.Error)
			mu.Unlock()
		}(j)
	}
	wg.Wait()

	results, err := loadResults(filepath.Join(dir, "results.jsonl"))
	if err != nil {
		return err
	}
	sort.Slice(results, func(a, b int) bool { return results[a].key() < results[b].key() })

	b, _ := json.MarshalIndent(map[string]any{
		"is_demo": true, "generated_at": time.Now().UTC(), "models": models, "judges": judges,
		"task_config": taskConfig, "results": results,
	}, "", "  ")
	if err := os.WriteFile(filepath.Join(dir, "results.json"), b, 0o644); err != nil {
		return err
	}
	report := buildReport(models, results)
	if err := os.WriteFile(filepath.Join(dir, "report.md"), []byte(report), 0o644); err != nil {
		return err
	}
	fmt.Println(report)
	fmt.Fprintln(os.Stderr, "wrote", dir)
	return nil
}

func loadResults(path string) ([]*Result, error) {
	f, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var out []*Result
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 16<<20)
	for sc.Scan() {
		var r Result
		if err := json.Unmarshal(sc.Bytes(), &r); err != nil {
			return nil, fmt.Errorf("%s: %w", path, err)
		}
		out = append(out, &r)
	}
	return out, sc.Err()
}
