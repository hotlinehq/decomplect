package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"
	"time"
)

func allCases(t *testing.T) map[string]Case {
	t.Helper()
	core, err := loadCases("evals.json")
	if err != nil {
		t.Fatal(err)
	}
	bases, err := loadPlanted("planted")
	if err != nil {
		t.Fatal(err)
	}
	planted, err := expandPlanted(bases)
	if err != nil {
		t.Fatal(err)
	}
	cases := append(core, planted...)
	if err := validateCases(cases); err != nil {
		t.Fatal(err)
	}
	byID := map[string]Case{}
	for _, c := range cases {
		if _, dup := byID[c.ID]; dup {
			t.Fatalf("duplicate case id %s", c.ID)
		}
		byID[c.ID] = c
	}
	return byID
}

// Every case loads, every pattern compiles, and every plant's edits apply.
func TestCasesLoad(t *testing.T) {
	cases := allCases(t)
	for id, c := range cases {
		if c.Prompt == "" || c.ExpectedMode == "" || len(c.Assertions) == 0 {
			t.Errorf("%s: needs a prompt, an expected mode and assertions", id)
		}
		if c.Planted != nil && c.Planted.Plant != "" && c.Prompt == cases["planted-"+c.Planted.Base+"-clean"].Prompt {
			t.Errorf("%s: the plant did not change the prompt", id)
		}
	}
}

// The newest committed results folder rebuilds to its own summary.md, so the
// summary format stays comparable from run to run.
func TestLatestSummaryRebuilds(t *testing.T) {
	dirs, _ := filepath.Glob("results/*")
	var full []string
	for _, d := range dirs {
		if !strings.HasSuffix(d, "-regrade") {
			full = append(full, d)
		}
	}
	if len(full) == 0 {
		t.Skip("no results")
	}
	sort.Strings(full)
	latest := full[len(full)-1]
	recs, err := readRecords(filepath.Join(latest, "results.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	want, err := os.ReadFile(filepath.Join(latest, "summary.md"))
	if err != nil {
		t.Fatal(err)
	}
	if got := summarize(recs, allCases(t)); got != string(want) {
		t.Errorf("%s/summary.md does not rebuild from its results.jsonl", latest)
	}
}

func TestSectionNotNone(t *testing.T) {
	for _, tc := range []struct {
		answer string
		ok     bool
	}{
		{"## Findings\nnone\n\nVerdict: Ship.", true},
		{"## Questions\n\nNone.\n\nVerdict: Ship.", true},
		{"## Questions\n- No questions\n", true},
		{"## Questions\n\n1. Who calls this?\n", false},
		{"## Questions\n\nNone, but check the cache.\n", false},
		{"## Questions\n\n## Verdict\nShip.", false},
		{"### Questions\nNonesuch\n", false},
	} {
		got := sectionNotNone(tc.answer, "Questions") == ""
		if got != tc.ok {
			t.Errorf("%q: got %v, want %v", tc.answer, got, tc.ok)
		}
	}
}

func TestMarkdownBlocks(t *testing.T) {
	text := "Replace:\n\n````go\n\tx := 1\n```inner```\n````\n\nWith:\n\n````go\n````\n"
	blocks := mdBlocks(text)
	if len(blocks) != 2 || blocks[0] != "\tx := 1\n```inner```" || blocks[1] != "" {
		t.Fatalf("got %q", blocks)
	}
	sec := mdSections("# T\n- **Locator:** `a|b`\n\n## A\n\n````md\n## not a heading\n````\n\n## B\nb\n")
	if sec["B"] != "b" || !strings.Contains(sec["A"], "## not a heading") || mdMeta(sec[""])["locator"] != "a|b" {
		t.Fatalf("got %q", sec)
	}
}

func TestGlob(t *testing.T) {
	re, _ := globRegexp("docs/adr/0002-*.md")
	if !re.MatchString("docs/adr/0002-events.md") || re.MatchString("docs/adr/0003-x.md") {
		t.Fatal("glob")
	}
}

// A whole run against a stand-in `claude` that answers and grades, with no
// real sessions: fixture copy, skill copy, file checks, grading, summary.
func TestRunWithFakeClaude(t *testing.T) {
	dir := t.TempDir()
	fake := filepath.Join(dir, "claude")
	script := `#!/bin/sh
case "$*" in
  *"--tools"*) printf '%s\n' '{"type":"result","result":"{\"assertions\":[{\"n\":1,\"pass\":true,\"why\":\"ok\"},{\"n\":2,\"pass\":false,\"why\":\"no\"}],\"mode\":\"Review\"}","usage":{"input_tokens":5,"output_tokens":5}}' ;;
  *) test -f .claude/skills/decomplect/SKILL.md && printf '%s\n' '{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Skill","input":{"skill":"decomplect"}}]}}'
     printf '%s\n' '{"type":"result","result":"## Problem fit\nfine\n\nVerdict: Ship.","num_turns":2,"usage":{"input_tokens":10,"output_tokens":20,"cache_read_input_tokens":100},"total_cost_usd":0.5}' ;;
esac
`
	if err := os.WriteFile(fake, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	evals, _ := filepath.Abs(".")
	env := &Env{Evals: evals, Repo: filepath.Dir(evals), Plugin: filepath.Join(filepath.Dir(evals), "plugins", "decomplect"),
		Claude: fake, Judges: 3, Timeout: 30 * time.Second}
	c := allCases(t)["planted-loyalty-discount-clean"]
	c.Fixture = "orders-service"
	c.Assertions = []string{"first", "second"}
	skill := runOne(env, c, "skill", 1)
	base := runOne(env, c, "baseline", 1)
	if skill.failed() || !skill.SkillLoaded || base.SkillLoaded {
		t.Fatalf("skill loaded: %v / %v, error %v", skill.SkillLoaded, base.SkillLoaded, skill.Error)
	}
	if skill.Mode != "Review" || skill.ModeBy != "signal" || skill.Tokens.Total != 130 || *skill.NumTurns != 2 {
		t.Fatalf("got %+v", skill)
	}
	if !skill.Assertions[0].Pass || skill.Assertions[1].Pass || skill.Assertions[0].Votes != "3/3" {
		t.Fatalf("assertions %+v", skill.Assertions)
	}
	if len(skill.FileChecks) != 1 || !skill.FileChecks[0].Pass {
		t.Fatalf("checks %+v", skill.FileChecks)
	}
	line := jsonLine(skill)
	var back Record
	if err := json.Unmarshal(line, &back); err != nil || back.Case != c.ID {
		t.Fatalf("round trip: %v", err)
	}
	s := summarize([]Record{skill, base}, map[string]Case{c.ID: c})
	if !strings.Contains(s, "| Assertions passed | 50.0% (1/2) | 50.0% (1/2) |") {
		t.Fatalf("summary:\n%s", s)
	}
}

// Every SWE-PRBench task loads, and a judge reply scores the way the benchmark
// counts: a human comment is caught once, and a match to no real comment is
// not a match.
func TestSWEPR(t *testing.T) {
	cases, err := loadSWEPR("swepr")
	if err != nil || len(cases) == 0 {
		t.Fatalf("%d cases, %v", len(cases), err)
	}
	for _, c := range cases {
		if !strings.Contains(c.Prompt, "diff --git") || c.SWEPR == nil {
			t.Errorf("%s: no diff in the prompt", c.ID)
		}
		for _, h := range c.SWEPR.HumanComments {
			if h.Level != "design" {
				t.Errorf("%s: graded against a %s-level comment", c.ID, h.Level)
			}
		}
	}
	task := &SWEPRTask{HumanComments: []SWEPRComment{{CommentID: "c_1", Level: "design"}, {CommentID: "c_2", Level: "design"}}}
	raw := `{"findings": [
	 {"id": "F1", "classification": "CONFIRMED", "matched_human_comment_id": "c_1"},
	 {"id": "F2", "classification": "confirmed", "matched_human_comment_id": "c_1"},
	 {"id": "F3", "classification": "CONFIRMED", "matched_human_comment_id": "c_9"},
	 {"id": "F4", "classification": "FABRICATED"},
	 {"id": "F5", "classification": "PLAUSIBLE"}]}`
	s, ok := parseSWEPR(raw, task)
	if !ok || s.Confirmed != 2 || s.Plausible != 2 || s.Fabricated != 1 || len(s.Caught) != 1 || s.Human != 2 {
		t.Fatalf("got %+v", s)
	}
	if _, ok := parseSWEPR(`{"verdict": "fine"}`, task); ok {
		t.Fatal("a reply without findings parsed")
	}
	if got := fenceFor("a ``` b ```` c"); got != "`````" {
		t.Fatalf("fence %q", got)
	}
}
