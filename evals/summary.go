package main

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
)

func pct(n, d int) string {
	if d == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%.1f%% (%d/%d)", 100*float64(n)/float64(d), n, d)
}

// commas formats 1234567 as 1,234,567.
func commas(n int) string {
	s := strconv.Itoa(n)
	neg := strings.HasPrefix(s, "-")
	s = strings.TrimPrefix(s, "-")
	var b strings.Builder
	for i, ch := range s {
		if i > 0 && (len(s)-i)%3 == 0 {
			b.WriteByte(',')
		}
		b.WriteRune(ch)
	}
	if neg {
		return "-" + b.String()
	}
	return b.String()
}

func countPass[T any](xs []T, pass func(T) bool) int {
	n := 0
	for _, x := range xs {
		if pass(x) {
			n++
		}
	}
	return n
}

func aPass(a AssertionResult) bool { return a.Pass }
func cPass(c CheckResult) bool     { return c.Pass }

// summarize writes summary.md: the top table per condition, one row per case
// and run, the items that did not pass every time, the planted-flaw tables,
// and what failed with the skill.
func summarize(records []Record, cases map[string]Case) string {
	conds := []string{"baseline", "skill"}
	lines := []string{"| Measure | baseline | skill |", "|---|---:|---:|"}
	names := []string{"Assertions passed", "File checks passed", "Cases fully passed", "Skill loaded",
		"Right mode", "Tokens, total", "Errors"}
	rows := map[string]map[string]string{}
	for _, n := range names {
		rows[n] = map[string]string{}
	}
	for _, cond := range conds {
		var rs []Record
		for _, r := range records {
			if r.Condition == cond {
				rs = append(rs, r)
			}
		}
		var a, aN, f, fN, whole, loaded, mode, tok, errs int
		for _, r := range rs {
			a += countPass(r.Assertions, aPass)
			aN += len(r.Assertions)
			f += countPass(r.FileChecks, cPass)
			fN += len(r.FileChecks)
			if countPass(r.Assertions, aPass) == len(r.Assertions) && countPass(r.FileChecks, cPass) == len(r.FileChecks) {
				whole++
			}
			if r.SkillLoaded {
				loaded++
			}
			if r.Mode == r.ExpectedMode {
				mode++
			}
			tok += r.Tokens.Total
			if r.failed() {
				errs++
			}
		}
		rows["Assertions passed"][cond] = pct(a, aN)
		rows["File checks passed"][cond] = pct(f, fN)
		rows["Cases fully passed"][cond] = pct(whole, len(rs))
		rows["Skill loaded"][cond] = pct(loaded, len(rs))
		rows["Right mode"][cond] = "n/a"
		if cond == "skill" {
			rows["Right mode"][cond] = pct(mode, len(rs))
		}
		rows["Tokens, total"][cond] = "n/a"
		if len(rs) > 0 {
			rows["Tokens, total"][cond] = commas(tok)
		}
		rows["Errors"][cond] = strconv.Itoa(errs)
	}
	for _, n := range names {
		lines = append(lines, fmt.Sprintf("| %s | %s | %s |", n, rows[n]["baseline"], rows[n]["skill"]))
	}

	lines = append(lines, "", "| Case | Condition | Run | Assertions | File checks | Skill loaded | Mode | Tokens |",
		"|---|---|---:|---:|---:|---|---|---:|")
	sorted := append([]Record{}, records...)
	sort.SliceStable(sorted, func(i, j int) bool {
		a, b := sorted[i], sorted[j]
		if a.Case != b.Case {
			return a.Case < b.Case
		}
		if a.Condition != b.Condition {
			return a.Condition < b.Condition
		}
		return a.Run < b.Run
	})
	for _, r := range sorted {
		loaded := "no"
		if r.SkillLoaded {
			loaded = "yes"
		}
		lines = append(lines, fmt.Sprintf("| %s | %s | %d | %d/%d | %d/%d | %s | %s | %s |",
			r.Case, r.Condition, r.Run, countPass(r.Assertions, aPass), len(r.Assertions),
			countPass(r.FileChecks, cPass), len(r.FileChecks), loaded, r.Mode, commas(r.Tokens.Total)))
	}

	lines = append(lines, flakyTable(records)...)
	lines = append(lines, plantedTable(records, cases)...)
	lines = append(lines, sweprTable(records)...)

	var failed []string
	for _, r := range records {
		if r.Condition != "skill" {
			continue
		}
		add := func(what, why string) {
			line := fmt.Sprintf("- `%s` run %d: %s", r.Case, r.Run, what)
			if why != "" {
				line += " (" + why + ")"
			}
			failed = append(failed, line)
		}
		for _, x := range r.Assertions {
			if !x.Pass {
				add(x.Assertion, x.Why)
			}
		}
		for _, x := range r.FileChecks {
			if !x.Pass {
				add(x.Check, x.Detail)
			}
		}
	}
	if len(failed) > 0 {
		lines = append(lines, "", "## Failed with the skill", "")
		lines = append(lines, failed...)
	}
	return strings.Join(lines, "\n") + "\n"
}

// flakyTable lists skill-condition items that did not pass every time, or where graders split.
//
// With several runs this is the flake rate per assertion, file check and mode;
// with several graders per answer, `split` counts answers the graders disagreed
// on, which points at a vague assertion rather than at the skill.
func flakyTable(records []Record) []string {
	type key struct{ c, what string }
	type obs struct{ pass, split bool }
	var order []key
	rows := map[key][]obs{}
	add := func(k key, o obs) {
		if _, ok := rows[k]; !ok {
			order = append(order, k)
		}
		rows[k] = append(rows[k], o)
	}
	for _, r := range records {
		if r.Condition != "skill" {
			continue
		}
		for _, x := range r.Assertions {
			yes, total, _ := strings.Cut(x.Votes, "/")
			split := x.Votes != "" && yes != "0" && yes != total
			add(key{r.Case, x.Assertion}, obs{x.Pass, split})
		}
		for _, x := range r.FileChecks {
			add(key{r.Case, "check: " + x.Check}, obs{x.Pass, false})
		}
		add(key{r.Case, "right mode"}, obs{r.Mode == r.ExpectedMode, false})
	}
	var bad []key
	for _, k := range order {
		allPass, anySplit := true, false
		for _, o := range rows[k] {
			allPass = allPass && o.pass
			anySplit = anySplit || o.split
		}
		if !allPass || anySplit {
			bad = append(bad, k)
		}
	}
	if len(bad) == 0 {
		return nil
	}
	rate := func(k key) float64 {
		n := 0
		for _, o := range rows[k] {
			if o.pass {
				n++
			}
		}
		return float64(n) / float64(len(rows[k]))
	}
	sort.SliceStable(bad, func(i, j int) bool { return rate(bad[i]) < rate(bad[j]) })
	out := []string{"", "## Not passing every time, with the skill", "",
		"| Case | Item | Passed | Grader split |", "|---|---|---:|---:|"}
	for _, k := range bad {
		passed, split := 0, 0
		for _, o := range rows[k] {
			if o.pass {
				passed++
			}
			if o.split {
				split++
			}
		}
		n := len(rows[k])
		out = append(out, fmt.Sprintf("| %s | %s | %d/%d | %d/%d |", k.c, truncate(k.what, 90), passed, n, split, n))
	}
	return out
}
