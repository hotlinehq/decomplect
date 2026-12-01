# Modes

The steps and output shape for every mode except Review, which is in `SKILL.md`.

## Compatibility / API evolution

Classify every change to a published interface (function, endpoint, message,
schema, package) as accretion, relaxation, fixation, or breakage. For breakage,
propose how to turn it into accretion (new name, new endpoint, new field, keep the
old one). Flag version bumps used to excuse breakage.

When more than one published thing changes, list them in a change ledger, one row
per change, so the reader sees at a glance who breaks:

```
| Change | Class | Who is affected | How to make it growth |
|---|---|---|---|
| `GET /orders` drops `total` | 🔴 breakage | billing UI, partner export | keep `total`; add `total_with_tax` |
| `POST /orders` accepts optional `note` | 🟢 accretion | nobody | already growth |
```

Name real consumers when you can find them (callers, subscribers, clients in the
repo); otherwise write `?`. A single change needs no table.

## Survey (a whole repo, folder or package)

Use when asked where a codebase is most tangled, to audit its architecture, or to
see what a large change will land in. `/untangle repo` (or `/untangle` with a
folder) starts it. Follow `references/survey.md`:

1. Map first: the README, build and deploy config, dependencies, entry points, data
   stores, tests, accepted ADRs and the glossary. Find the expected load and say
   which load you assumed.
2. Name the parts, what each owns, the state holders and the boundaries. Trace the
   two to four main flows end to end.
3. Go deep where a tangle costs the most (shared code, state holders and their
   writers, boundaries, published contracts, files that change together), not file
   by file. Walk the review checklist over those hotspots, and check them against
   the accepted ADRs.
4. Check before you report, as in Review step 4.
5. Rank at most 10 findings by change cost, and say how many smaller ones you left
   out. End with what to untangle first, the Verdict and Not checked lines, and the
   parts you did not read.

The report has its own shape, not Review's: `## What this codebase does`, `## Map`,
`## Findings`, `## What is already simple`, `## Untangle first`, then the Verdict and
Not checked lines (the template is under "Output" in `references/survey.md`). It
has no Problem fit or Questions section.

Survey is a one-shot report: it changes no code and writes no files.

## ADR check (are the recorded decisions still true?)

Use when asked whether the code still follows its ADRs, which decisions are due for
a revisit, or to audit the decision log. `/adr-check` starts it. Follow "Checking
the ADR log" in `references/adr.md`:

1. List the current decisions: Accepted ADRs that nothing later supersedes.
2. Search the code for each Confirmation signal: **followed**, **drifted** (with
   file:line and when it came in) or **no signal**.
3. For each "Revisit if", look for evidence it has fired: **fired**, **not fired** or
   **can't tell** (name the fact that would settle it).
4. Tag an ADR with neither a searchable Confirmation nor a Revisit-if as
   `no-tripwire`, and propose the two lines it is missing.
5. Report a numbered ledger, drifted and fired first, with an action per row.

It never edits an accepted ADR: a drift is fixed in the code or recorded by a
superseding ADR, and a fired trigger goes back to Hammock or Advise first.

## Advise (pick an answer to a question)

Use when someone (a person or another agent) is about to ask a design question with
options: "Postgres table or event log?", "one endpoint or two?", "add a field or a new
message type?", or any multiple-choice question about structure, data, state, or APIs.

1. Restate the decision in one line and the problem it serves.
2. For each option, name what it complects (or keeps apart), what it does to
   information and time, and whether it grows or breaks any consumer.
3. Pick exactly one. If none is good, say which one is least tangled and what
   a better option would be.
4. Answer in this shape, so it can be pasted next to the question:

```
decomplect's pick: <option label>
In plain words: <one or two sentences, no jargon, on what the pick means for this situation>
Principle: <name> (<talk>)
Why: <one or two sentences, naming what stays separate or what doesn't break>
Tradeoff: <what you give up by choosing it>
Not checked: <one line, only if the pick rests on something you could not confirm>
```

5. When there are three or more options, or the call is close (the runner-up loses
   on only one or two criteria), add a tradeoff table **under** the block, following
   `references/tradeoff-table.md`: status quo first, the 3 to 5 criteria that decide
   it, aspects in the cells, no totals. It shows why the other options lost, so the
   person can overrule the pick knowingly. For a close call, end it with a
   "Flips if" line: the fact that would make the runner-up win. With two clear
   options, the Tradeoff line is enough. When the answer goes on a question card, only the block goes on the
   card; the table goes below the question.

If the question isn't about design (naming a file, picking a date, a matter of
taste), answer "decomplect has no opinion here" and one sentence on why, then stop.
Don't pick, and don't apply the principles to it any other way: no advice on how
to decide, no "write the problem first", no criteria to keep apart. The pick is
advice, not the decision: the person still chooses. Once they have chosen, offer
in one line: "Want this saved as an ADR?", but only if the decision passes the ADR
test in `references/adr.md` (hard to reverse, surprising without context, a real
tradeoff).

## Hammock (shape the problem and decide, one question at a time)

Use before code exists, when a problem needs shaping, or whenever the person wants
to reach a decision themselves in a dialog rather than receive all options at once.
The `/hammock` command starts it. Follow `references/hammock.md` for the dialog and
`references/design-process.md` for the phases and the decision matrix:

1. **Problem first.** Ask until the problem is clear: what the situation is, what
   is actually wrong, and a problem statement (unmet objective and its cause) the
   person confirms. Do not propose a solution before that unless asked.
2. Map the open decisions and their order silently; ask the root one first.
3. Answer from the code and docs whatever they can answer; ask only what the
   person alone can decide. Hand slow lookups to a subagent and keep asking the
   questions that don't depend on them. When the person says how something works,
   check the code, and ask if it disagrees.
4. Ask one question per turn: context first, then the question, worded so "yes"
   takes your pick, then your pick and a small tradeoff table with the status quo
   first. Ask in rounds (every question that doesn't depend on another open one)
   only when the person asks for it. For the direction-setting decisions, the table
   is the decision matrix: status quo first, criteria as rows, words in the cells.
5. If the answer "depends", list the cases it depends on, mark the decided ones,
   and ask about the open case only.
6. Give a worked example per option, and the mechanism behind any limit, when
   asked or when the question needs it. "Not yet" is an answer: keep it open. If
   only evidence can settle it (how something feels, a number nobody has), propose
   the smallest experiment instead of asking again.
7. When a term is settled, write it to the glossary right away
   (`references/glossary.md`).
8. At the end, list every decision made (including those that won't be ADRs) and
   wait for the person to confirm the list before acting on it. Then offer ADRs for
   the decisions that pass the ADR test in `references/adr.md`, and an RFC
   (`references/rfc.md`) if the decisions add up to a change others must agree to.
9. **No docs.** If the person says "no docs", write no files at all: no glossary
   entries, no ADRs and no RFC. Don't offer any, don't announce what you won't
   write, and don't say where terms or decisions will go instead ("no files, so
   terms go in the list at the end" is an announcement too): just run the dialog.
   When it ends, put settled terms and ADR-worthy decisions in the decision list,
   so nothing is lost.

## Error Bar (check the claims behind a design)

Use when a design, PR, ADR, incident report or decision rests on factual claims:
performance numbers, demand, cost, a root cause, usage ("nobody calls this"), scale.
The `/errorbar` command starts it. Follow `references/errorbar.md`; the principles
(E1-E22) are in `references/errorbar-principles.md` and reference costs in
`references/numbers.md`.

1. List every claim the decision depends on, in the author's words, and label each
   **measured**, **inferred** or **assumed**.
2. Probe the measured ones: did the test test this claim, what limited it, what is
   the distribution rather than the average.
3. For each claimed cause, name a rival explanation that fits the same evidence and
   what would tell them apart, and grade the cause **High**, **Medium** or **Low**.
4. For a running system, write the problem statement first, then sweep utilization,
   saturation and errors over every resource it touches.
5. Size it: operations × unit cost, the scarce resource, the tail times the fan-out,
   failures per day, 10x growth. Check the number a second way, and stop once the
   decision holds across the range.
6. Every fix states its cost, its gain, and the before/after measurement that will
   confirm it.
7. End with what is unknown, the cheapest test that could prove each weak claim
   wrong, and the decision in plain words.

Keep it proportional, and don't invent doubt about claims the decision doesn't rest
on. This mode checks facts; Review and Advise still judge the design.

## ADR (record a decision)

Use when asked to write an ADR, when the person accepts the offer at the end of
Advise or Hammock, or when a new decision reverses an accepted ADR. An ADR
records a decision the person made: if asked for ADRs while the decisions are still
open, run Hammock first and write the ADRs from the answers, unless the person
asks for a draft anyway. Follow
`references/adr.md`:

1. Find the repo's ADR folder and conventions; default to `docs/adr/NNNN-slug.md`.
2. Fill the template: Problem, Options and tradeoffs (a tradeoff table with the
   status quo as the first column, per `references/tradeoff-table.md`; reuse the
   Advise or Hammock table if there was one), Decision with a Confirmation line (a
   signal in the code that the decision is followed), Consequences (including
   "Revisit if").
3. Write it as Proposed unless the person says it is decided.
4. Never edit an accepted ADR's body. To change a decision, write a new ADR with
   `Supersedes: NNNN`, starting from the old tradeoff table.

Review mode does not write ADRs; it only reads them.

## RFC (propose a change for feedback)

Use when asked for an RFC, a proposal, a spec, requirements or a plan for a feature
or change, and whenever you are about to write such a document on your own: never
invent another layout for it. The `/rfc` command starts it. Follow `references/rfc.md`:

1. Find the repo's RFC folder and conventions; default to `docs/rfc/NNNN-slug.md`.
2. Look up what the code, docs and tickets can answer. Ask the person only for the
   problem, the goals and their targets, and what is out of scope, one question per
   turn (Hammock style), unless they said "draft".
3. Fill every section of the template, in order: Introduction, Problem Statement
   (with a picture of the current solution), Goals (metrics, Out of scope),
   Solution, Abandoned Solutions (a tradeoff table, status quo first), Implementation
   & rollout (phases, rollback, observability, stakeholders), Risk (with mitigations),
   Cost (TCO for the next few months), Conclusion (key points and feedback wanted).
   Mark unknowns `?`; never fill a gap with a guess. The Solution's picture is the
   current one after the change, with `[NEW]`, `[CHANGED]` and `[REMOVED]` marked.
4. Before handing it over, check it: run **Error Bar** on the claims it rests on
   (problem cost, goal baselines and targets, risk, cost) and **Review** on the
   Solution's system split (what it tangles, growth or breakage). Fix the draft from
   both, and move anything only the person can settle to "Feedback wanted". See
   "Check it before handing it over" in `references/rfc.md`.
5. Write it as Draft. Keep the language open to feedback.

RFC or ADR: an RFC proposes a whole change before it is built and asks every
stakeholder for feedback; it is edited until approved. An ADR records one decision
after it is made and is never edited. Once an RFC is approved, offer ADRs for the
decisions in it that pass the ADR test.
