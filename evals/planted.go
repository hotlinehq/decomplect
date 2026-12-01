package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Ship matches a closing "Verdict: Ship." line.
const Ship = `^\W*Verdict:\W*Ship\b`

// PlantedMeta ties an expanded case back to its base and plant.
type PlantedMeta struct {
	Base         string
	Plant        string         // "" for the clean twin
	Negatives    map[string]int // clean twin: plant id -> index of its "must not raise" assertion
	Principle    string
	LocatorCheck string // variant: the name of its locator check, or ""
}

type plantedBase struct {
	ID, ExpectedMode, ModeSignal, Prompt, CleanExpected string
	// CleanShips is false when a fair review of the clean sample still asks
	// for decisions before building (a design doc usually does), so the Ship
	// verdict checks prove nothing and are left out.
	CleanShips bool
	Plants     []plant
}

type plant struct {
	ID, Principle, Locator, Flags, Consequence, CleanNegative string
	Edits                                                     []edit
}

type edit struct{ Find, Replace string }

var fenceStart = regexp.MustCompile("^(`{4,})")

// mdSections splits Markdown on `## ` headings that sit outside ```` fences.
// The text before the first heading is under the key "".
func mdSections(text string) map[string]string {
	sections := map[string]string{}
	name, fence := "", ""
	var buf []string
	for _, line := range strings.Split(text, "\n") {
		m := fenceStart.FindStringSubmatch(line)
		switch {
		case m != nil && fence == "":
			fence = m[1]
		case m != nil && strings.TrimSpace(line) == fence:
			fence = ""
		case fence == "" && strings.HasPrefix(line, "## "):
			sections[name] = strings.TrimSpace(strings.Join(buf, "\n"))
			name, buf = strings.TrimSpace(line[3:]), nil
			continue
		}
		buf = append(buf, line)
	}
	sections[name] = strings.TrimSpace(strings.Join(buf, "\n"))
	return sections
}

// mdBlocks returns the contents of the ```` fenced blocks in text, in order,
// exactly as written. A block closes at a line of the same backticks.
func mdBlocks(text string) []string {
	var blocks []string
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		m := fenceStart.FindStringSubmatch(lines[i])
		if m == nil {
			continue
		}
		for j := i + 1; j < len(lines); j++ {
			if strings.TrimRight(lines[j], " \t") == m[1] {
				blocks = append(blocks, strings.Join(lines[i+1:j], "\n"))
				i = j
				break
			}
		}
	}
	return blocks
}

var metaLine = regexp.MustCompile(`(?m)^- \*\*(.+?):\*\* (.+)$`)

// mdMeta reads `- **Key:** value` lines; a value wrapped in backticks is unwrapped.
func mdMeta(text string) map[string]string {
	meta := map[string]string{}
	for _, m := range metaLine.FindAllStringSubmatch(text, -1) {
		v := strings.TrimSpace(m[2])
		if len(v) >= 2 && strings.HasPrefix(v, "`") && strings.HasSuffix(v, "`") {
			v = v[1 : len(v)-1]
		}
		meta[strings.ToLower(strings.TrimSpace(m[1]))] = v
	}
	return meta
}

var replaceLine = regexp.MustCompile(`(?m)^Replace:\s*$`)

// loadPlanted reads planted/<base>/: clean.md is the base, every other .md file
// is one plant. See the "Planted flaws" section of evals/README.md.
func loadPlanted(root string) ([]plantedBase, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, err
	}
	var bases []plantedBase
	for _, e := range entries { // ReadDir sorts by name
		if !e.IsDir() {
			continue
		}
		folder := filepath.Join(root, e.Name())
		data, err := os.ReadFile(filepath.Join(folder, "clean.md"))
		if err != nil {
			return nil, err
		}
		clean := mdSections(string(data))
		meta := mdMeta(clean[""])
		prompt := mdBlocks(clean["Prompt"])
		if len(prompt) != 1 {
			return nil, fmt.Errorf("%s/clean.md: the Prompt section needs one ```` block", e.Name())
		}
		base := plantedBase{ID: e.Name(), ExpectedMode: meta["mode"], ModeSignal: meta["mode signal"],
			CleanShips: !strings.EqualFold(meta["clean must ship"], "no"),
			Prompt:     prompt[0], CleanExpected: clean["Why it should ship"]}
		files, _ := filepath.Glob(filepath.Join(folder, "*.md"))
		sort.Strings(files)
		for _, f := range files {
			if filepath.Base(f) == "clean.md" {
				continue
			}
			data, err := os.ReadFile(f)
			if err != nil {
				return nil, err
			}
			name := e.Name() + "/" + filepath.Base(f)
			sec := mdSections(string(data))
			pmeta := mdMeta(sec[""])
			var edits []edit
			for _, chunk := range replaceLine.Split(sec["The edit"], -1)[1:] {
				blocks := mdBlocks(chunk)
				if len(blocks) == 0 || len(blocks) > 2 {
					return nil, fmt.Errorf("%s: each Replace: needs one block, then With: and one block (or 'With nothing')", name)
				}
				ed := edit{Find: blocks[0]}
				if len(blocks) == 2 {
					ed.Replace = blocks[1]
				}
				edits = append(edits, ed)
			}
			if len(edits) == 0 {
				return nil, fmt.Errorf("%s: no Replace: block under The edit", name)
			}
			p := plant{
				ID: strings.TrimSuffix(filepath.Base(f), ".md"), Principle: pmeta["principle"],
				Locator: pmeta["locator"], Edits: edits,
				Flags:         sec["The review must flag"],
				Consequence:   sec["And name the consequence"],
				CleanNegative: sec["On the clean version, the review must not raise"],
			}
			for what, v := range map[string]string{"The review must flag": p.Flags,
				"And name the consequence":                        p.Consequence,
				"On the clean version, the review must not raise": p.CleanNegative} {
				if v == "" {
					return nil, fmt.Errorf("%s: the %q section is missing or empty", name, what)
				}
			}
			base.Plants = append(base.Plants, p)
		}
		bases = append(bases, base)
	}
	return bases, nil
}

var blankRun = regexp.MustCompile(`\n{3,}`)

// expandPlanted turns each base into a clean twin and one variant per plant.
//
// The variant must flag its plant; the clean twin must ship and must not raise
// the same flaw, so a review that flags everything scores no better than one
// that flags nothing (see plantedTable).
func expandPlanted(bases []plantedBase) ([]Case, error) {
	var cases []Case
	for _, b := range bases {
		negatives := map[string]int{}
		var cleanAssertions []string
		for _, p := range b.Plants {
			negatives[p.ID] = len(cleanAssertions)
			cleanAssertions = append(cleanAssertions, p.CleanNegative)
		}
		cases = append(cases, Case{
			ID: "planted-" + b.ID + "-clean", ExpectedMode: b.ExpectedMode, ModeSignal: b.ModeSignal,
			Prompt: b.Prompt, ExpectedOutput: b.CleanExpected, Assertions: cleanAssertions,
			Checks:  cleanChecks(b),
			Planted: &PlantedMeta{Base: b.ID, Negatives: negatives},
		})
		for _, p := range b.Plants {
			prompt := b.Prompt
			for _, e := range p.Edits {
				if n := strings.Count(prompt, e.Find); n != 1 {
					return nil, fmt.Errorf("planted %s+%s: edit text found %d times, needs exactly 1: %q",
						b.ID, p.ID, n, truncate(e.Find, 60))
				}
				prompt = strings.Replace(prompt, e.Find, e.Replace, 1)
			}
			prompt = blankRun.ReplaceAllString(prompt, "\n\n") // a deletion leaves no gap
			checks := Checks{}
			if b.CleanShips {
				checks.AnswerNotMatches = []string{Ship}
			}
			locator := ""
			if p.Locator != "" {
				checks.AnswerMatches = []string{p.Locator}
				locator = "answer matches " + p.Locator
			}
			cases = append(cases, Case{
				ID: "planted-" + b.ID + "+" + p.ID, ExpectedMode: b.ExpectedMode, ModeSignal: b.ModeSignal,
				Prompt:         prompt,
				ExpectedOutput: p.Flags + ". " + p.Consequence + ". The verdict is not Ship.",
				Assertions:     []string{p.Flags, p.Consequence},
				Checks:         checks,
				Planted:        &PlantedMeta{Base: b.ID, Plant: p.ID, Principle: p.Principle, LocatorCheck: locator},
			})
		}
	}
	return cases, nil
}

// plantedTable scores planted pairs: did the variant catch its plant, and did
// the clean twin stay quiet about it?
//
// Borrowed from the intervention metric in OpenAI's monitorability-evals
// (Apache-2.0): a detection only counts when the review of the clean twin did
// not raise that flaw too. Caught = the "flags" assertion passed and the locator
// check (if any) matched. Quiet = the clean twin's negative assertion for that
// plant passed, in the same condition and run.
func plantedTable(records []Record, cases map[string]Case) []string {
	check := func(r Record, name string) bool {
		for _, x := range r.FileChecks {
			if x.Check == name && x.Pass {
				return true
			}
		}
		return false
	}
	meta := func(r Record) *PlantedMeta { return cases[r.Case].Planted }

	var recs []Record
	for _, r := range records {
		if c, ok := cases[r.Case]; ok && c.Planted != nil && !r.failed() {
			recs = append(recs, r)
		}
	}
	if len(recs) == 0 {
		return nil
	}
	type key struct {
		base, cond string
		run        int
	}
	clean := map[key]Record{}
	for _, r := range recs {
		if meta(r).Plant == "" {
			clean[key{meta(r).Base, r.Condition, r.Run}] = r
		}
	}
	type item struct{ caught, explained, quiet tri }
	type rowKey struct{ base, plant, cond string }
	rows := map[rowKey][]item{}
	for _, r := range recs {
		m := meta(r)
		if m.Plant == "" {
			continue
		}
		caught := len(r.Assertions) > 0 && r.Assertions[0].Pass &&
			(m.LocatorCheck == "" || check(r, m.LocatorCheck))
		explained := len(r.Assertions) > 1 && r.Assertions[1].Pass
		quiet := none
		if twin, ok := clean[key{m.Base, r.Condition, r.Run}]; ok {
			quiet = triOf(twin.Assertions[meta(twin).Negatives[m.Plant]].Pass)
		}
		k := rowKey{m.Base, m.Plant, r.Condition}
		rows[k] = append(rows[k], item{triOf(caught), triOf(explained), quiet})
	}

	lines := []string{"", "## Planted flaws", "",
		"Caught: the review flags the planted flaw. Quiet on clean: the review of the " +
			"clean twin does not raise that flaw. Attributable: both, in the same run. " +
			"G-mean is sqrt(caught rate x quiet rate).", "",
		"| Base | Condition | Caught | Explained | Quiet on clean | Attributable | Clean shipped | G-mean |",
		"|---|---|---:|---:|---:|---:|---:|---:|"}
	baseSet := map[string]bool{}
	for k := range rows {
		baseSet[k.base] = true
	}
	var bases []string
	for b := range baseSet {
		bases = append(bases, b)
	}
	sort.Strings(bases)
	for _, base := range bases {
		for _, cond := range []string{"baseline", "skill"} {
			var caught, explained, quiet, attrib, shipped []tri
			for k, items := range rows {
				if k.base != base || k.cond != cond {
					continue
				}
				for _, it := range items {
					caught = append(caught, it.caught)
					explained = append(explained, it.explained)
					quiet = append(quiet, it.quiet)
					if it.quiet == none {
						attrib = append(attrib, none)
					} else {
						attrib = append(attrib, triOf(it.caught == yes && it.quiet == yes))
					}
				}
			}
			if len(caught) == 0 {
				continue
			}
			for k, r := range clean {
				if k.base == base && k.cond == cond {
					shipped = append(shipped, triOf(check(r, "answer matches "+Ship)))
				}
			}
			c, q := frac(caught), frac(quiet)
			g := "n/a"
			if c.d > 0 && q.d > 0 {
				g = fmt.Sprintf("%.2f", math.Sqrt((float64(c.n)/float64(c.d))*(float64(q.n)/float64(q.d))))
			}
			lines = append(lines, fmt.Sprintf("| %s | %s | %s | %s | %s | %s | %s | %s |",
				base, cond, c, frac(explained), q, frac(attrib), frac(shipped), g))
		}
	}
	lines = append(lines, "", "| Plant | Condition | Caught | Explained | Quiet on clean |",
		"|---|---|---:|---:|---:|")
	var keys []rowKey
	for k := range rows {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		a, b := keys[i], keys[j]
		if a.base != b.base {
			return a.base < b.base
		}
		if a.plant != b.plant {
			return a.plant < b.plant
		}
		return a.cond < b.cond
	})
	for _, k := range keys {
		var c, e, q []tri
		for _, it := range rows[k] {
			c, e, q = append(c, it.caught), append(e, it.explained), append(q, it.quiet)
		}
		lines = append(lines, fmt.Sprintf("| %s+%s | %s | %s | %s | %s |", k.base, k.plant, k.cond,
			frac(c), frac(e), frac(q)))
	}
	return lines
}

func cleanChecks(b plantedBase) Checks {
	if b.CleanShips {
		return Checks{AnswerMatches: []string{Ship}}
	}
	return Checks{}
}

// tri is a pass, a fail, or no data (the clean twin is missing).
type tri int

const (
	none tri = iota
	no
	yes
)

func triOf(b bool) tri {
	if b {
		return yes
	}
	return no
}

type ratio struct{ n, d int }

func (r ratio) String() string {
	if r.d == 0 {
		return "n/a"
	}
	return fmt.Sprintf("%d/%d", r.n, r.d)
}

func frac(xs []tri) ratio {
	var r ratio
	for _, x := range xs {
		if x != none {
			r.d++
			if x == yes {
				r.n++
			}
		}
	}
	return r
}
