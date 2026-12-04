# Sources

Principles were synthesized from transcripts in
[matthiasn/talk-transcripts](https://github.com/matthiasn/talk-transcripts/tree/master/Hickey_Rich)
and the talk index in [tallesl/Rich-Hickey-fanclub](https://github.com/tallesl/Rich-Hickey-fanclub).
Watch the talks; this skill only summarizes them.

Some workflow ideas (a glossary kept during the dialog, the three-part test before
offering an ADR, the closing decision list, asking in rounds) were inspired by Matt
Pocock's `grilling`, `grill-with-docs` and `domain-modeling` skills in
[mattpocock/skills](https://github.com/mattpocock/skills) (MIT License). No text
from them is reproduced here.

Some review and audit ideas (no concrete case, no finding; reading the callers of
everything a change touches and stating the load assumed; numbered findings ending
in a Verdict and a Not checked line; a ranked whole-repo survey that says what it
did not read; a ledger of deferred decisions that flags the ones with no trigger)
were inspired by Dietrich Gebert's `ponytail-review`, `ponytail-audit` and
`ponytail-debt` skills in [DietrichGebert/ponytail](https://github.com/DietrichGebert/ponytail)
(MIT License). No text from them is reproduced here.

Principle 1.9 (one home for each piece of knowledge) and the review line on fixes
that work by coincidence draw on *The Pragmatic Programmer* by Andrew Hunt and David
Thomas ([pragprog.com](https://pragprog.com/titles/tpp20/the-pragmatic-programmer-20th-anniversary-edition/)),
its DRY and "don't program by coincidence" tips. No text from it is reproduced here.

The review line on code that acts on a language model's output (check the output
between the steps of an agent loop, before anything acts on it) and the glossary's
borderline case and borrowed words draw on a conference talk on agentic AI and
ontologies ([video](https://www.youtube.com/watch?v=438fSpJ-FjE)). No text from it is
reproduced here.

The review line on an agent's memory or rules (read a current view built from the
record, not the whole record) draws on Steve Yegge's talk on software factories and
the "garbage dump" of append-only agent notes
([video](https://www.youtube.com/watch?v=SRhXgeNluIk)). No text from it is reproduced
here.

| Talk | Year | Main themes used | Video |
|---|---|---|---|
| Design in Practice | 2023 | phases, problem statement, decision matrix, words, glossary | https://www.youtube.com/watch?v=c5QF2HjHLSE |
| Maybe Not | 2018 | optionality, schema vs selection, attribute-level semantics | https://www.youtube.com/watch?v=YR5WdGrpoug |
| Problem Solving and Clojure 1.9 (CaSE podcast) | 2018 | time spent on the problem, dependencies | https://www.case-podcast.org/20-problem-solving-and-clojure-19-with-rich-hickey |
| Datomic Ions | 2018 | functions of data to data, focus on domain | https://www.youtube.com/watch?v=thpzXjmYyGk |
| Effective Programs | 2017 | situated programs, information, coupling via types, names | https://www.youtube.com/watch?v=2V1FtfBDsLU |
| Spec-ulation | 2016 | growth vs breakage, accretion, semver critique, open specs | https://www.youtube.com/watch?v=oyLBGkS5ICk |
| clojure.spec | 2016 | predicative/generative specs, context independence | https://vimeo.com/195711510 |
| Clojure, Made Simple | 2015 | data orientation, death by specificity, outside/in | https://www.youtube.com/watch?v=VSdnJDO-xdg |
| Transducers / Inside Transducers | 2014 | transformation independent of conveyance | https://www.youtube.com/watch?v=6mTbuzafcII |
| Design, Composition and Performance | 2013 | design is taking apart, decisions, constraint | https://www.infoq.com/presentations/design-composition-performance-keynote |
| Clojure core.async | 2013 | queues vs callbacks, call chains as machines | https://www.infoq.com/presentations/clojure-core-async |
| The Functional Database | 2013 | db as value, functions over values | https://www.infoq.com/presentations/datomic-functional-database |
| The Language of the System | 2012 | systems of simple services, formats, flow vs places, failure | https://www.youtube.com/watch?v=ROor6_NGIWU |
| Deconstructing the Database | 2012 | facts, accretion, perception vs process, stable bases | https://www.youtube.com/watch?v=Cym4TZwTCNU |
| The Value of Values | 2012 | PLOP, value propositions, facts and time | https://www.youtube.com/watch?v=-6BsiVyC1kM |
| Simplicity Matters | 2012 | order complects, maps, can you move it? | https://www.youtube.com/watch?v=rI8tNMsozo0 |
| Simple Made Easy | 2011 | simple vs easy, complect, toolkits, who/what/when/where/why/how | https://www.infoq.com/presentations/Simple-Made-Easy |
| Hammock Driven Development | 2010 | problem solving, background mind, tradeoffs | https://www.youtube.com/watch?v=f84n5oFoZBc |
| Are We There Yet? | 2009 | identity/state/value/time, perception, epochal time | https://www.infoq.com/presentations/Are-We-There-Yet-Rich-Hickey |
| Persistent Data Structures and Managed References | 2009 | state as value of identity at a time | https://www.infoq.com/presentations/Value-Identity-State-Rich-Hickey |
