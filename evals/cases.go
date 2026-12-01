package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"unicode"
)

// Case is one eval case: from evals.json, or expanded from a planted base.
type Case struct {
	ID             string   `json:"id"`
	ExpectedMode   string   `json:"expected_mode"`
	ModeSignal     string   `json:"mode_signal,omitempty"`
	Fixture        string   `json:"fixture,omitempty"`
	Prompt         string   `json:"prompt"`
	BaselinePrompt *string  `json:"baseline_prompt,omitempty"`
	ExpectedOutput string   `json:"expected_output"`
	Assertions     []string `json:"assertions"`
	Checks         Checks   `json:"checks"`

	Planted *PlantedMeta `json:"-"`
	SWEPR   *SWEPRTask   `json:"-"`
}

// Checks are graded by plain code, on the folder before and after the session
// and on the answer text. See evals/README.md.
type Checks struct {
	NoNewFiles       bool     `json:"no_new_files,omitempty"`
	NewFiles         []string `json:"new_files,omitempty"`
	Unchanged        []string `json:"unchanged,omitempty"`
	AnswerMatches    []string `json:"answer_matches,omitempty"`
	AnswerNotMatches []string `json:"answer_not_matches,omitempty"`
	// Headings whose section, when present, must say only "None" or "No questions".
	EmptySections   []string `json:"empty_sections,omitempty"`
	PlainWordsAvoid []string `json:"plain_words_avoid,omitempty"`
}

// CheckResult is one code check's outcome, as stored in results.jsonl.
type CheckResult struct {
	Check  string `json:"check"`
	Pass   bool   `json:"pass"`
	Detail string `json:"detail"`
}

func loadCases(path string) ([]Case, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc struct {
		Evals []Case `json:"evals"`
	}
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return doc.Evals, nil
}

// answerRegexp compiles a pattern from a case the way it is matched against
// an answer: multi-line, so ^ and $ match at each line.
func answerRegexp(pattern string) (*regexp.Regexp, error) {
	return regexp.Compile("(?m)" + pattern)
}

// validateCases compiles every pattern up front, so a bad regex stops the run
// before any session starts.
func validateCases(cases []Case) error {
	for _, c := range cases {
		pats := append(append([]string{}, c.Checks.AnswerMatches...), c.Checks.AnswerNotMatches...)
		if c.ModeSignal != "" {
			pats = append(pats, c.ModeSignal)
		}
		for _, p := range pats {
			if _, err := answerRegexp(p); err != nil {
				return fmt.Errorf("case %s: %w", c.ID, err)
			}
		}
		for _, p := range c.Checks.NewFiles {
			if _, err := globRegexp(p); err != nil {
				return fmt.Errorf("case %s: new_files %q: %w", c.ID, p, err)
			}
		}
	}
	return nil
}

// snapshot hashes every file under root except .git/ and .claude/.
func snapshot(root string) map[string]string {
	files := map[string]string{}
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return nil
		}
		rel, _ := filepath.Rel(root, p)
		rel = filepath.ToSlash(rel)
		if strings.HasPrefix(rel, ".git/") || strings.HasPrefix(rel, ".claude/") {
			return nil
		}
		data, err := os.ReadFile(p)
		if err != nil {
			return nil
		}
		sum := sha256.Sum256(data)
		files[rel] = hex.EncodeToString(sum[:])
		return nil
	})
	return files
}

// globRegexp turns a shell glob into a regexp like a shell's fnmatch:
// `*` also matches `/`.
func globRegexp(glob string) (*regexp.Regexp, error) {
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(glob); i++ {
		switch c := glob[i]; c {
		case '*':
			b.WriteString("(?s:.*)")
		case '?':
			b.WriteString("(?s:.)")
		case '[':
			j := strings.IndexByte(glob[i+1:], ']')
			if j < 0 {
				b.WriteString(`\[`)
				continue
			}
			class := glob[i+1 : i+1+j]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + class + "]")
			i += j + 1
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	return regexp.Compile(b.String())
}

func fileChecks(c Case, before, after map[string]string, answer string) []CheckResult {
	ch := c.Checks
	var added []string
	for f := range after {
		if _, ok := before[f]; !ok {
			added = append(added, f)
		}
	}
	sort.Strings(added)
	out := []CheckResult{} // [] rather than null in results.jsonl, as before
	if ch.NoNewFiles {
		out = append(out, CheckResult{"no new files", len(added) == 0, strings.Join(added, ", ")})
	}
	for _, pattern := range ch.NewFiles {
		re, _ := globRegexp(pattern)
		var hit []string
		for _, f := range added {
			if re.MatchString(f) {
				hit = append(hit, f)
			}
		}
		out = append(out, CheckResult{"new file " + pattern, len(hit) > 0, strings.Join(hit, ", ")})
	}
	for _, p := range ch.Unchanged {
		b, ok := before[p]
		out = append(out, CheckResult{"unchanged " + p, ok && b == after[p], ""})
	}
	for _, pattern := range ch.AnswerMatches {
		re, _ := answerRegexp(pattern)
		out = append(out, CheckResult{"answer matches " + pattern, re.MatchString(answer), ""})
	}
	for _, pattern := range ch.AnswerNotMatches {
		re, _ := answerRegexp(pattern)
		hit := re.FindString(answer)
		found := re.MatchString(answer)
		out = append(out, CheckResult{"answer does not match " + pattern, !found, truncate(hit, 120)})
	}
	for _, heading := range ch.EmptySections {
		bad := sectionNotNone(answer, heading)
		out = append(out, CheckResult{"section " + heading + " says only None", bad == "", truncate(bad, 120)})
	}
	if len(ch.PlainWordsAvoid) > 0 {
		out = append(out, plainWordsCheck(answer, ch.PlainWordsAvoid))
	}
	return out
}

// sectionNotNone returns what follows a `#… heading` line when that is not
// "None" or "No questions", or "" when every such section says only that.
// Like the regex it replaces, it skips any punctuation, blank lines and `#`
// first, so a heading with nothing under it before the next heading fails.
func sectionNotNone(answer, heading string) string {
	head := regexp.MustCompile(`(?m)^#+[ \t]*` + regexp.QuoteMeta(heading) + `[ \t\r]*\n`)
	for _, loc := range head.FindAllStringIndex(answer, -1) {
		rest := strings.TrimLeftFunc(answer[loc[1]:], isNonWord)
		if rest == "" {
			return "(nothing under the heading)"
		}
		line := rest
		if i := strings.IndexByte(rest, '\n'); i >= 0 {
			line = rest[:i]
		}
		ok := false
		for _, none := range []string{"None", "No questions"} {
			if strings.HasPrefix(line, none) && strings.TrimLeftFunc(line[len(none):], isNonWord) == "" {
				ok = true
			}
		}
		if !ok {
			return line
		}
	}
	return ""
}

// isNonWord is regex [\W_]: anything but a letter or a digit.
func isNonWord(r rune) bool {
	return !unicode.IsLetter(r) && !unicode.IsDigit(r)
}

func plainWordsCheck(answer string, words []string) CheckResult {
	var lines []string
	for _, l := range strings.Split(answer, "\n") {
		if strings.Contains(strings.ToLower(l), "in plain words") {
			lines = append(lines, l)
		}
	}
	badSet := map[string]bool{}
	for _, w := range words {
		re := regexp.MustCompile(`(?i)\b` + regexp.QuoteMeta(w) + `\w*\b`)
		for _, l := range lines {
			text := l
			if i := strings.Index(l, ":"); i >= 0 {
				text = l[i+1:]
			}
			if re.MatchString(text) {
				badSet[w] = true
			}
		}
	}
	var bad []string
	for w := range badSet {
		bad = append(bad, w)
	}
	sort.Strings(bad)
	detail := strings.Join(bad, ", ")
	if len(lines) == 0 {
		detail = "no 'In plain words' line"
	}
	return CheckResult{"'In plain words' lines avoid " + strings.Join(words, ", "),
		len(lines) > 0 && len(bad) == 0, detail}
}

// truncate keeps the first n characters (not bytes) of s.
func truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

// tail keeps the last n characters of s.
func tail(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[len(r)-n:])
}
