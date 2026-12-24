# Notes

Where decomplect's ideas come from, what it borrows, and what the license covers.

- Principles are synthesized, not copied. Run `transcripts/fetch.sh` to download the
  source transcripts from matthiasn/talk-transcripts. They carry no license grant, so
  they are not committed here.
- The skill avoids Lisp/Clojure framing and translates every idea into the idioms of
  the code under review.
- Some workflow ideas in Hammock mode and the glossary (rounds, the closing decision
  list, the ADR test) were inspired by Matt Pocock's
  [mattpocock/skills](https://github.com/mattpocock/skills) (MIT). Credited in
  [references/sources.md](../plugins/decomplect/skills/decomplect/references/sources.md); no text is copied.
- The review's "no concrete case, no finding" check, reading past the diff, the
  stated load, the numbered findings with a Verdict and Not checked footer, the
  whole-repo survey and the tripwire ledger in `/adr-check` were inspired by
  Dietrich Gebert's [ponytail](https://github.com/DietrichGebert/ponytail) (MIT).
  Credited in [references/sources.md](../plugins/decomplect/skills/decomplect/references/sources.md); no text is copied.
- The review's "What the PR says vs what the code does" section was inspired by Rey
  Rodrigues's [MeatFirewall](https://github.com/reyrodrigues/MeatFirewall) (AGPL-3.0).
  Credited in [references/sources.md](../plugins/decomplect/skills/decomplect/references/sources.md); no text or code is copied.
- Error Bar mode's principles are our summaries with short quotes for citation; the
  linked essays, talks and papers are in [references/errorbar-sources.md](../plugins/decomplect/skills/decomplect/references/errorbar-sources.md). Three of its
  steps were inspired by skills in four public repositories, credited there; no text is
  copied.
- The eval format in `evals/` (prompt, expected output, assertions, expected mode)
  and running each case with and without the skill follow NVIDIA's
  [auto-ontology](https://github.com/NVIDIA/auto-ontology) skill evals (Apache-2.0).
  No text is copied.
- The Apache-2.0 license covers this repository's own text only. Quoted passages stay
  the copyright of their authors; see [NOTICE](../NOTICE).
