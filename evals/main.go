// Command evals runs decomplect's evals with and without the skill, grades
// them, and counts tokens.
//
// Each case runs in a fresh temporary folder (a copy of its fixture repo, or an
// empty git repo). The "skill" condition copies the plugin's skill, commands and
// agent (plugins/decomplect/) into its .claude/ folder; the "baseline" condition
// does not. Claude Code runs headless (`claude -p`), then headless grader
// sessions grade the answer against the case's assertions, and plain code runs
// the file checks.
//
// Standard library only. From the repository root:
//
//	go run ./evals                         # every case, both conditions
//	go run ./evals --cases review-001-hidden-clock,advise-001-pick-one
//	go run ./evals --conditions skill --runs 3
//	go run ./evals --dry-run               # show what would run
//	go run ./evals --suite planted --dry-run
//	go run ./evals --suite planted --show planted-loyalty-discount+io-in-rule
//	go run ./evals --suite prs --prefer --jobs 8   # real PRs, judged blind side by side
//
// Results go to evals/results/<timestamp>-<commit>/: meta.json (commit, model,
// conditions, runs), results.jsonl with one record per run, and summary.md.
// Commit them, so later runs have something to compare against.
package main

import (
	"bufio"
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"
)

// Env is what a run needs besides the cases.
type Env struct {
	Evals, Repo, Plugin string
	Claude, Model       string
	JudgeModel          string
	Judges              int
	Timeout             time.Duration
}

// findEvals locates the evals folder: next to this source file when run with
// `go run`, else ./evals or the current folder.
func findEvals() (string, error) {
	var tries []string
	if _, file, _, ok := runtime.Caller(0); ok {
		tries = append(tries, filepath.Dir(file))
	}
	if wd, err := os.Getwd(); err == nil {
		tries = append(tries, filepath.Join(wd, "evals"), wd)
	}
	for _, d := range tries {
		if _, err := os.Stat(filepath.Join(d, "evals.json")); err == nil {
			return d, nil
		}
	}
	return "", fmt.Errorf("can't find evals/evals.json; run from the repository root")
}

func sortedKeys[V any](m map[string]V) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// writeJSON writes v as indented JSON without escaping <, > and &.
func writeJSON(path string, v any) error {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return err
	}
	return os.WriteFile(path, buf.Bytes(), 0o644)
}

// jsonLine is v as one line of JSON.
func jsonLine(v any) []byte {
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
	return buf.Bytes()
}

func gitOut(dir string, args ...string) string {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	out, _ := cmd.Output()
	return strings.TrimSpace(string(out))
}

func usageError(format string, args ...any) int {
	fmt.Fprintf(os.Stderr, "evals: error: "+format+"\n", args...)
	return 2
}

func main() { os.Exit(run()) }

func run() int {
	fs := flag.NewFlagSet("evals", flag.ContinueOnError)
	casesFlag := fs.String("cases", "", "comma-separated case ids (default: all)")
	condFlag := fs.String("conditions", "baseline,skill", "baseline, skill or both")
	runs := fs.Int("runs", 1, "runs per case and condition")
	model := fs.String("model", "", "model for the sessions under test")
	judgeModel := fs.String("judge-model", "", "model for the grader (default: same as --model)")
	judges := fs.Int("judges", 3, "grader sessions per answer; each assertion takes the majority")
	claudeBin := os.Getenv("CLAUDE_BIN")
	if claudeBin == "" {
		claudeBin = "claude"
	}
	claude := fs.String("claude", claudeBin, "the claude binary")
	timeout := fs.Int("timeout", 900, "seconds per session")
	jobs := fs.Int("jobs", 1, "sessions to run at once; results are the same, only faster")
	outFlag := fs.String("out", "", "results folder (default: evals/results/<timestamp>-<commit>)")
	dryRun := fs.Bool("dry-run", false, "list what would run, and exit")
	regradeDir := fs.String("regrade", "", "grade the answers stored in this results folder again, "+
		"without running new sessions, to measure how much the grader varies")
	suite := fs.String("suite", "core", "core: evals.json (the default, and what a PR's eval run means); "+
		"planted: the planted-flaw pairs in planted/; prs: real pull requests in prs/, judged only by "+
		"preference (use with --prefer); all: every suite")
	prefer := fs.Bool("prefer", false, "after the run, judge each case's baseline and skill answers blind, "+
		"side by side, and report which one graders would rather receive")
	preferDir := fs.String("prefer-from", "", "judge the answers stored in this results folder blind, side by side, "+
		"without running new sessions")
	show := fs.String("show", "", "print one case as the session and the grader would see it, and exit")
	if err := fs.Parse(os.Args[1:]); err != nil {
		return 2
	}
	if fs.NArg() > 0 {
		return usageError("unexpected arguments: %s", strings.Join(fs.Args(), " "))
	}

	evalsDir, err := findEvals()
	if err != nil {
		return usageError("%v", err)
	}
	repo := filepath.Dir(evalsDir)
	env := &Env{Evals: evalsDir, Repo: repo, Plugin: filepath.Join(repo, "plugins", "decomplect"),
		Claude: *claude, Model: *model, JudgeModel: *judgeModel, Judges: *judges,
		Timeout: time.Duration(*timeout) * time.Second}
	if env.JudgeModel == "" {
		env.JudgeModel = env.Model
	}

	var cases []Case
	switch *suite {
	case "core", "planted", "prs", "all":
	default:
		return usageError("--suite takes core, planted, prs or all")
	}
	if *suite == "core" || *suite == "all" {
		core, err := loadCases(filepath.Join(evalsDir, "evals.json"))
		if err != nil {
			return usageError("%v", err)
		}
		cases = append(cases, core...)
	}
	if *suite == "prs" || *suite == "all" {
		prs, err := loadPRs(filepath.Join(evalsDir, "prs", "swe-prbench.json"))
		if err != nil {
			return usageError("%v", err)
		}
		cases = append(cases, prs...)
	}
	if *suite == "planted" || *suite == "all" {
		bases, err := loadPlanted(filepath.Join(evalsDir, "planted"))
		if err == nil {
			var planted []Case
			planted, err = expandPlanted(bases)
			cases = append(cases, planted...)
		}
		if err != nil {
			return usageError("%v", err)
		}
	}
	if err := validateCases(cases); err != nil {
		return usageError("%v", err)
	}
	if *casesFlag != "" {
		wanted := map[string]bool{}
		for _, id := range strings.Split(*casesFlag, ",") {
			wanted[id] = true
		}
		var kept []Case
		for _, c := range cases {
			if wanted[c.ID] {
				kept = append(kept, c)
				delete(wanted, c.ID)
			}
		}
		if len(wanted) > 0 {
			return usageError("unknown case ids: %s", strings.Join(sortedKeys(wanted), ", "))
		}
		cases = kept
	}
	var conditions []string
	for _, c := range strings.Split(*condFlag, ",") {
		c = strings.TrimSpace(c)
		if c != "baseline" && c != "skill" {
			return usageError("--conditions takes baseline, skill or both")
		}
		conditions = append(conditions, c)
	}
	byID := map[string]Case{}
	for _, c := range cases {
		byID[c.ID] = c
	}

	if *show != "" {
		c, ok := byID[*show]
		if !ok {
			return usageError("unknown case id: %s (add --suite planted or --suite all?)", *show)
		}
		fmt.Print(c.Prompt, "\n\n--- Assertions\n")
		for i, a := range c.Assertions {
			fmt.Printf("%d. %s\n", i+1, a)
		}
		checks, _ := json.MarshalIndent(c.Checks, "", " ")
		fmt.Printf("--- Checks\n%s\n", checks)
		return 0
	}
	if *preferDir != "" {
		return preferFrom(env, *preferDir, *outFlag, *jobs, byID)
	}
	if *regradeDir != "" {
		return regrade(env, *regradeDir, *outFlag, *jobs, byID, conditions)
	}

	type job struct {
		c    Case
		cond string
		run  int
	}
	var todo []job
	for _, c := range cases {
		for _, cond := range conditions {
			for r := 1; r <= *runs; r++ {
				todo = append(todo, job{c, cond, r})
			}
		}
	}
	if *dryRun {
		for _, j := range todo {
			fixture := j.c.Fixture
			if fixture == "" {
				fixture = "-"
			}
			fmt.Printf("%-42s %-8s run %d  fixture=%s\n", j.c.ID, j.cond, j.run, fixture)
		}
		return 0
	}

	if home, err := os.UserHomeDir(); err == nil {
		if _, err := os.Stat(filepath.Join(home, ".claude", "skills", "decomplect")); err == nil {
			fmt.Fprintln(os.Stderr, "warning: ~/.claude/skills/decomplect is installed, so the baseline may load the skill too")
		}
	}
	sha := gitOut(repo, "rev-parse", "--short", "HEAD")
	if sha == "" {
		sha = "nogit"
	}
	dirty := gitOut(repo, "status", "--porcelain", "--", "plugins", "evals") != ""
	stamp := time.Now().Format("20060102-150405")
	outDir := *outFlag
	if outDir == "" {
		outDir = filepath.Join(evalsDir, "results", stamp+"-"+sha)
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return usageError("%v", err)
	}
	ids := []string{}
	for _, c := range cases {
		ids = append(ids, c.ID)
	}
	meta := struct {
		Started     string   `json:"started"`
		Commit      string   `json:"commit"`
		Uncommitted bool     `json:"uncommitted_changes"`
		Model       string   `json:"model"`
		JudgeModel  string   `json:"judge_model"`
		Judges      int      `json:"judges"`
		Conditions  []string `json:"conditions"`
		Runs        int      `json:"runs"`
		Suite       string   `json:"suite"`
		Cases       []string `json:"cases"`
	}{stamp, sha, dirty, orDefault(env.Model), orDefault(env.JudgeModel), env.Judges,
		conditions, *runs, *suite, ids}
	if err := writeJSON(filepath.Join(outDir, "meta.json"), meta); err != nil {
		return usageError("%v", err)
	}

	fh, err := os.Create(filepath.Join(outDir, "results.jsonl"))
	if err != nil {
		return usageError("%v", err)
	}
	w := bufio.NewWriter(fh)
	var (
		mu      sync.Mutex
		records []Record
		wg      sync.WaitGroup
		sem     = make(chan struct{}, max(1, *jobs))
	)
	for _, j := range todo {
		wg.Add(1)
		go func(j job) {
			defer wg.Done()
			sem <- struct{}{}
			rec := runOne(env, j.c, j.cond, j.run)
			<-sem
			mu.Lock()
			defer mu.Unlock()
			records = append(records, rec)
			w.Write(jsonLine(rec))
			w.Flush()
			fmt.Fprintf(os.Stderr, "[%d/%d] done %s %s run %d\n", len(records), len(todo), j.c.ID, j.cond, j.run)
		}(j)
	}
	wg.Wait()
	fh.Close()
	summary := summarize(records, byID)
	if err := os.WriteFile(filepath.Join(outDir, "summary.md"), []byte(summary), 0o644); err != nil {
		return usageError("%v", err)
	}
	fmt.Print(summary)
	if *prefer {
		report, err := writePreferences(outDir, preferAll(env, records, *jobs))
		if err != nil {
			return usageError("%v", err)
		}
		fmt.Print("\n", report)
	}
	fmt.Fprintf(os.Stderr, "Results in %s\n", outDir)
	if len(records) > 0 && countPass(records, Record.failed) == len(records) {
		fmt.Fprintln(os.Stderr, "error: every session failed; see the error field in results.jsonl")
		return 1
	}
	return 0
}

func orDefault(s string) string {
	if s == "" {
		return "default"
	}
	return s
}

// readRecords reads a results.jsonl.
func readRecords(path string) ([]Record, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var recs []Record
	for i, line := range strings.Split(string(data), "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		var r Record
		if err := json.Unmarshal([]byte(line), &r); err != nil {
			return nil, fmt.Errorf("%s line %d: %w", path, i+1, err)
		}
		recs = append(recs, r)
	}
	return recs, nil
}

// regrade grades the answers stored in a results folder again, without new
// sessions, so grader noise (the same answer passes and fails) can be told
// from skill noise (the answers differ).
func regrade(env *Env, src, outFlag string, jobs int, cases map[string]Case, conditions []string) int {
	old, err := readRecords(filepath.Join(src, "results.jsonl"))
	if err != nil {
		return usageError("%v", err)
	}
	wantCond := map[string]bool{}
	for _, c := range conditions {
		wantCond[c] = true
	}
	var todo []Record
	for _, r := range old {
		if _, ok := cases[r.Case]; !ok || !wantCond[r.Condition] {
			continue
		}
		if len(r.ChangedFiles) > 0 && r.ChangedText == nil {
			fmt.Fprintf(os.Stderr, "skip %s %s run %d: the files it wrote were not stored, so the grader can't see them\n",
				r.Case, r.Condition, r.Run)
			continue
		}
		todo = append(todo, r)
	}
	sha := gitOut(env.Repo, "rev-parse", "--short", "HEAD")
	if sha == "" {
		sha = "nogit"
	}
	stamp := time.Now().Format("20060102-150405")
	outDir := outFlag
	if outDir == "" {
		outDir = filepath.Join(env.Evals, "results", stamp+"-"+sha+"-regrade")
	}
	if err := os.MkdirAll(outDir, 0o755); err != nil {
		return usageError("%v", err)
	}
	meta := struct {
		Started      string   `json:"started"`
		Commit       string   `json:"commit"`
		RegradedFrom string   `json:"regraded_from"`
		JudgeModel   string   `json:"judge_model"`
		Judges       int      `json:"judges"`
		Conditions   []string `json:"conditions"`
		Records      int      `json:"records"`
	}{stamp, sha, filepath.Base(filepath.Clean(src)), orDefault(env.JudgeModel), env.Judges, conditions, len(todo)}
	if err := writeJSON(filepath.Join(outDir, "meta.json"), meta); err != nil {
		return usageError("%v", err)
	}

	results := make([]Record, len(todo))
	done := make([]chan struct{}, len(todo))
	sem := make(chan struct{}, max(1, jobs))
	for i, r := range todo {
		done[i] = make(chan struct{})
		go func(i int, r Record) {
			defer close(done[i])
			sem <- struct{}{}
			defer func() { <-sem }()
			c := cases[r.Case]
			rec := r
			rec.Assertions, rec.Mode, rec.JudgeTokens, rec.JudgeMode = nil, "", Tokens{}, nil
			rec.JudgeModes, rec.Judges, rec.JudgeErrors, rec.ModeBy = nil, 0, nil, ""
			judge(env, &rec, c, r.Prompt, r.Answer, r.ChangedText)
			applyModeSignal(&rec, c)
			results[i] = rec
		}(i, r)
	}
	fh, err := os.Create(filepath.Join(outDir, "results.jsonl"))
	if err != nil {
		return usageError("%v", err)
	}
	for i := range todo { // write in order, as each finishes
		<-done[i]
		fh.Write(jsonLine(results[i]))
		fmt.Fprintf(os.Stderr, "[%d/%d] regraded %s %s run %d\n", i+1, len(todo),
			results[i].Case, results[i].Condition, results[i].Run)
	}
	fh.Close()
	summary := summarize(results, cases)
	if err := os.WriteFile(filepath.Join(outDir, "summary.md"), []byte(summary), 0o644); err != nil {
		return usageError("%v", err)
	}
	fmt.Print(summary)
	fmt.Fprintf(os.Stderr, "Results in %s\n", outDir)
	return 0
}
