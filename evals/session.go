package main

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// Modes the grader can name; the first nine are decomplect's.
var Modes = []string{"Review", "Compatibility", "Survey", "ADR check", "Advise",
	"Hammock", "Error Bar", "ADR", "RFC", "none"}

// WorkTools are the tools the session under test may use.
const WorkTools = "Read,Grep,Glob,Write,Edit,Bash(git:*),Bash(ls:*),Skill"

// Tokens counts one session's tokens, or the sum over a record's graders.
type Tokens struct {
	Total    int      `json:"total"`
	Uncached int      `json:"uncached"`
	CostUSD  *float64 `json:"cost_usd"`
}

// AssertionResult is one assertion's majority verdict, as stored in results.jsonl.
type AssertionResult struct {
	Assertion string `json:"assertion"`
	Pass      bool   `json:"pass"`
	Votes     string `json:"votes"`
	Why       string `json:"why"`
}

// Record is one line of results.jsonl: one case, condition and run.
type Record struct {
	Case         string            `json:"case"`
	Condition    string            `json:"condition"`
	Run          int               `json:"run"`
	ExpectedMode string            `json:"expected_mode"`
	Prompt       string            `json:"prompt"`
	Answer       string            `json:"answer"`
	Error        *string           `json:"error"`
	NumTurns     *int              `json:"num_turns"`
	Tokens       Tokens            `json:"tokens"`
	SkillLoaded  bool              `json:"skill_loaded"`
	ToolsUsed    []string          `json:"tools_used"`
	ToolCalls    []string          `json:"tool_calls,omitempty"`
	ChangedFiles []string          `json:"changed_files"`
	FileChecks   []CheckResult     `json:"file_checks"`
	ChangedText  map[string]string `json:"changed_text,omitempty"`
	Assertions   []AssertionResult `json:"assertions"`
	Mode         string            `json:"mode"`
	JudgeModes   []string          `json:"judge_modes,omitempty"`
	Judges       int               `json:"judges,omitempty"`
	JudgeTokens  Tokens            `json:"judge_tokens"`
	JudgeErrors  []string          `json:"judge_errors,omitempty"`
	JudgeMode    *string           `json:"judge_mode,omitempty"`
	ModeBy       string            `json:"mode_by,omitempty"`
	Regraded     bool              `json:"regraded,omitempty"`
}

func (r Record) failed() bool { return r.Error != nil && *r.Error != "" }

func strp(s string) *string { return &s }

type toolUse struct {
	Name  string
	Input json.RawMessage
}

// sessionOut is what one `claude -p` session returned.
type sessionOut struct {
	Result    string
	Error     *string
	NumTurns  *int
	Usage     map[string]any
	CostUSD   *float64
	ToolsUsed []toolUse
}

func (o sessionOut) tokens() Tokens {
	get := func(k string) int {
		if v, ok := o.Usage[k].(float64); ok {
			return int(v)
		}
		return 0
	}
	in, cacheNew, cacheRead, out := get("input_tokens"), get("cache_creation_input_tokens"),
		get("cache_read_input_tokens"), get("output_tokens")
	return Tokens{Total: in + cacheNew + cacheRead + out, Uncached: in + cacheNew + out, CostUSD: o.CostUSD}
}

// runClaude runs one headless session in cwd and parses its stream-json output.
// With tools == "" the session gets no tools at all (the grader).
func runClaude(claude, prompt, cwd, model, tools string, timeout time.Duration) sessionOut {
	args := []string{"-p", prompt, "--output-format", "stream-json", "--verbose",
		"--setting-sources", "project,local", "--no-session-persistence"}
	if tools != "" {
		args = append(args, "--permission-mode", "acceptEdits", "--allowedTools", tools)
	} else {
		args = append(args, "--tools", "")
	}
	if model != "" {
		args = append(args, "--model", model)
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, claude, args...)
	cmd.Dir = cwd
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if ctx.Err() == context.DeadlineExceeded {
		return sessionOut{Error: strp(fmt.Sprintf("timed out after %ds", int(timeout.Seconds())))}
	}
	var exitErr *exec.ExitError
	if err != nil && !errors.As(err, &exitErr) {
		return sessionOut{Error: strp(err.Error())}
	}

	var result map[string]any
	var used []toolUse
	sc := bufio.NewScanner(bytes.NewReader(stdout.Bytes()))
	sc.Buffer(make([]byte, 1024*1024), 256*1024*1024)
	for sc.Scan() {
		var event map[string]any
		if json.Unmarshal(sc.Bytes(), &event) != nil {
			continue
		}
		if event["type"] == "result" {
			result = event
		}
		msg, _ := event["message"].(map[string]any)
		content, _ := msg["content"].([]any)
		for _, b := range content {
			block, _ := b.(map[string]any)
			if block["type"] == "tool_use" {
				name, _ := block["name"].(string)
				input, _ := json.Marshal(block["input"])
				used = append(used, toolUse{name, input})
			}
		}
	}
	if result == nil {
		text := stderr.String()
		if text == "" {
			text = stdout.String()
		}
		return sessionOut{Error: strp(tail(text, 2000))}
	}
	out := sessionOut{ToolsUsed: used}
	out.Result, _ = result["result"].(string)
	if e, ok := result["error"].(string); ok {
		out.Error = &e
	}
	if n, ok := result["num_turns"].(float64); ok {
		i := int(n)
		out.NumTurns = &i
	}
	out.Usage, _ = result["usage"].(map[string]any)
	if c, ok := result["total_cost_usd"].(float64); ok {
		out.CostUSD = &c
	}
	return out
}

// skillLoaded is true when the session invoked the decomplect skill or read its SKILL.md.
func skillLoaded(used []toolUse) bool {
	for _, t := range used {
		text := string(t.Input)
		if t.Name == "Skill" && strings.Contains(text, "decomplect") {
			return true
		}
		if t.Name == "Read" && strings.Contains(text, "skills/decomplect/SKILL.md") {
			return true
		}
	}
	return false
}

func git(dir string, args ...string) error {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("git %s: %v: %s", strings.Join(args, " "), err, out)
	}
	return nil
}

// makeWorkdir makes a fresh git repo holding the case's fixture, plus the
// plugin's skill, commands and agent under .claude/ for the skill condition.
func makeWorkdir(env *Env, c Case, condition string) (string, error) {
	work, err := os.MkdirTemp("", "decomplect-eval-"+c.ID+"-")
	if err != nil {
		return "", err
	}
	if c.Fixture != "" {
		if err := os.CopyFS(work, os.DirFS(filepath.Join(env.Evals, "fixtures", c.Fixture))); err != nil {
			return work, err
		}
	}
	commit := []string{"-c", "user.name=eval", "-c", "user.email=eval@example.invalid", "commit", "-q"}
	steps := [][]string{{"init", "-q", "-b", "main"}, append(commit, "--allow-empty", "-m", "fixture")}
	if c.Fixture != "" {
		steps = append(steps, []string{"add", "-A"}, append(commit, "-m", "fixture files"))
	}
	for _, s := range steps {
		if err := git(work, s...); err != nil {
			return work, err
		}
	}
	if condition == "skill" {
		for _, part := range []string{"skills", "commands", "agents"} {
			dst := filepath.Join(work, ".claude", part)
			if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
				return work, err
			}
			if err := os.CopyFS(dst, os.DirFS(filepath.Join(env.Plugin, part))); err != nil {
				return work, err
			}
		}
	}
	return work, nil
}

func runOne(env *Env, c Case, condition string, run int) Record {
	prompt := c.Prompt
	if condition == "baseline" && c.BaselinePrompt != nil {
		prompt = *c.BaselinePrompt
	}
	rec := Record{Case: c.ID, Condition: condition, Run: run, ExpectedMode: c.ExpectedMode,
		Prompt: prompt, Mode: "none"}
	work, err := makeWorkdir(env, c, condition)
	if work != "" {
		defer os.RemoveAll(work)
	}
	if err != nil {
		rec.Error = strp("setting up the work folder: " + err.Error())
		return rec
	}
	before := snapshot(work)
	out := runClaude(env.Claude, prompt, work, env.Model, WorkTools, env.Timeout)
	after := snapshot(work)
	changed := map[string]string{}
	for f, h := range after {
		if before[f] != h {
			data, _ := os.ReadFile(filepath.Join(work, f))
			changed[f] = strings.ToValidUTF8(string(data), "�")
		}
	}
	rec.Answer, rec.Error, rec.NumTurns, rec.Tokens = out.Result, out.Error, out.NumTurns, out.tokens()
	rec.SkillLoaded = skillLoaded(out.ToolsUsed)
	rec.ToolsUsed, rec.ToolCalls = []string{}, []string{}
	for _, t := range out.ToolsUsed {
		rec.ToolsUsed = append(rec.ToolsUsed, t.Name)
		input := string(t.Input)
		if input == "null" {
			input = "{}"
		}
		rec.ToolCalls = append(rec.ToolCalls, t.Name+" "+truncate(input, 160))
	}
	rec.ChangedFiles = sortedKeys(changed)
	rec.FileChecks = fileChecks(c, before, after, rec.Answer)
	rec.ChangedText = map[string]string{}
	for f, t := range changed {
		rec.ChangedText[f] = truncate(t, 40000)
	}
	judge(env, &rec, c, prompt, rec.Answer, changed)
	applyModeSignal(&rec, c)
	return rec
}
