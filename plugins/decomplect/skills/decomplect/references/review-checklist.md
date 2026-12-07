# Review checklist

Walk these in order. Each line is a question; raise a finding only when you can point
to evidence. Principle numbers refer to `principles.md`.

## A. Problem fit (6.1–6.4)
- [ ] Is there a written problem statement (unmet objective + cause), not just a feature name?
- [ ] Does the change address that problem, or a symptom of it?
- [ ] Were alternatives considered? Is the status quo one of them?
- [ ] Are known tradeoffs and open questions stated?
- [ ] For a design doc, RFC, ADR, or code that adds a module, package or service:
      for each new job, which part, built or only planned, already does that kind of
      work? If the change puts the job elsewhere, does it say why? (1.9, 6.4; Review
      step 2, "Who owns each new job")
- [ ] For design docs and ADRs: does the tradeoff table have a status quo column, rows
      that actually differ, must rows marked (must), and no all-green or scored
      column? Does an ADR have a Confirmation line? (Smells in `tradeoff-table.md`.)
- [ ] For an RFC: are all its sections there in order, with a problem (not a feature),
      a metric per goal, Out of scope, the status quo among Abandoned Solutions, a
      rollback and signals per rollout phase, a mitigation per risk, and labelled
      cost numbers? ("Reviewing an RFC" in `rfc.md`.)
- [ ] For bug fixes: is the cause diagnosed, or is this whack-a-mole on a symptom?
- [ ] For bug fixes: can the author say *why* the fix works? A fix that relies on
      behaviour nobody promised (a sleep or retry that makes it pass, the order two
      async jobs happen to finish in, map iteration order, an undocumented library
      default) works by coincidence: the cause is not diagnosed yet.
- [ ] If the repo keeps ADRs: does the change contradict an accepted one, fail its
      Confirmation line, trip a "Revisit if" trigger, or edit an accepted ADR's body instead of superseding it?
      (See "Reviewing against ADRs" in `adr.md`.)

## B. Complecting (1.2–1.9)
- [ ] Does any unit mix *what* with *how* (business rule with iteration, I/O, or framework calls)?
- [ ] Is policy (*why*) buried in conditionals across multiple places?
- [ ] Is *when/where* (scheduling, threading, location) hardwired into logic that could be handed a queue?
- [ ] Does any type bundle information with behavior and identity when plain data would do?
- [ ] Is inheritance used for reuse where an interface or composition would decouple?
- [ ] Are there switch/match statements on type repeated in several places?
- [ ] Do positional parameters, tuples, or column order carry meaning that names should carry?
- [ ] Are modules "separated" in folders but mutually dependent on internals?
- [ ] Does one module hold another module's working part (a type with state or I/O:
      a client, a store, a recorder) as its concrete type, where a small interface,
      declared by the module that uses it, would do? Does an interface's method take
      or return a type of the module that provides it, so the user still imports the
      provider? Plain values and pure rules can be imported directly. (1.2, 1.8)
- [ ] Is a value passed through layers that never read it (`about []any`, `opts`,
      `extra`), only to reach one at the bottom, such as a logger? Use the channel the
      language gives for it (in Go, `context.Context` read by an `slog` handler), or
      pass it only where it is read. (1.2, 7.3)
- [ ] Is one piece of knowledge (a rule, limit, format, mapping or schema) written in
      more than one place (code, SQL, config, client, docs), so changing it means finding
      every copy? Name the copies. Where a copy can't be removed (client and server), is
      it generated from one source or checked against it? (1.9)
- [ ] Does the code work something out that a library it already uses also works out
      (how to read a format, follow a protocol, apply a set of rules)? A second,
      hand-written version will disagree with the library on some input. Does the code
      use the library's result instead? If it can't, is it tested to agree with the
      library on the same inputs, covering every feature of the format or rules, not
      only the common ones? (1.9)

## C. Information and data (2.x)
- [ ] Is information represented as plain, inspectable data at boundaries?
- [ ] Are there getter-only wrapper classes or mapping layers that only copy fields?
- [ ] Does a type only bundle values that one call needs, with no meaning of its own
      (a result struct handed straight to the next function), or copy another type
      field for field? Pass the values as arguments, or use the one type. Ask it of
      types the change keeps too: every type earns its place. (2.1, 1.9)
- [ ] Are attribute names precise, consistent across modules and services, and namespaced where shared?
- [ ] Is optionality modeled per operation, or are shapes full of nullable/Maybe fields?
- [ ] Do consumers tolerate and pass through unknown fields?
- [ ] Does any write overwrite facts the business may need later (status, price, address)?
- [ ] Is time recorded (when it happened, when we learned it), and the source (who or
      what recorded it, from what input)? (2.6)

## D. State and time (3.x)
- [ ] How many places hold mutable state? Can any become values?
- [ ] Is each state transition atomic and expressed as old value → pure function → new value?
- [ ] Can readers see a consistent snapshot without locking writers?
- [ ] Is effectful code at the edges, with the core pure and testable with plain data?
- [ ] Are hidden inputs (clock, env, global clients, singletons) pulled into arguments?
- [ ] Are reads made against an explicit basis (version, timestamp, snapshot)?

## E. Boundaries and systems (4.x)
- [ ] Could this subsystem move out of process or to another language without much change?
- [ ] Do boundaries pass data, or live objects, connections, callbacks, ORM entities?
- [ ] Are there synchronous call chains across services that a queue would decouple?
- [ ] Is a graph of services triggering effects on each other forming (distributed objects)?
- [ ] Are formats and protocols standard, not bespoke?
- [ ] Is failure handled as the system's model: timeouts, retries, idempotency, partial failure?
- [ ] For code that acts on a language model's output (an agent loop, a tool call, a
      generated query or command): is the output parsed into plain data and checked,
      first its shape, then its meaning against what the system already knows, before
      anything acts on it? Is the model's proposal (a tool call as data) separate from
      the code that carries it out, so a call can be logged, tested and refused? (2.7, 3.x)
- [ ] For code that keeps an agent's memory, notes or rules between sessions: does the
      agent read a current view (what holds now) built from the record, or the whole
      record? Can a note replace or retire an earlier one, so it drops out of that view
      while the record keeps it and what replaced it? Is each note's source and time
      kept, so a ruling and a guess don't read alike? (2.5, 2.6, 1.9)
- [ ] Is a transformation duplicated per conveyance (batch, stream, API) instead of shared?

## F. Compatibility (5.x)
For every change to something with consumers outside this change (public function,
endpoint, event, message, table, config, CLI flag):
- [ ] Classify: accretion / relaxation / fixation / **breakage**.
- [ ] Breakage: can it become accretion (new name alongside old)?
- [ ] Is a version bump being used to justify removal or meaning change?
- [ ] Is a required input added, an output removed, or a name reused for new semantics?
- [ ] Are schemas closed where they should be open?

## G. Words (6.7)
- [ ] Do names say what things are? Any codenames or puns hiding meaning?
- [ ] Is a type or field named for the moment it was made or the step that made it
      (`Finished`, `Streamed`, `Read`, `Done`, `Result`, `Output`), not for what it
      holds? Name the thing (`CallRecord`, `Certificate`). Check first that the type
      is needed at all (section C).
- [ ] Is a new name so general it would fit many things in this codebase (`items`,
      `ending`, `data`, `state`, `manager`, `handle`)? A reader should know what it
      holds without opening its definition: name what it is here (`ItemSchema`,
      `streamsEnded`, `streamItem`).
- [ ] Is the same concept named differently, or one name used for two concepts?
- [ ] Would a glossary entry help reviewers and newcomers?
- [ ] If the repo keeps a glossary: does the change use a word it lists under
      `_Avoid_`, or a defined term for a different concept? (See `glossary.md`.)

## H. Size and generality (4.6)
- [ ] Is new code specific where a generic function over data exists already?
- [ ] Is a new abstraction justified by more than one use?
- [ ] Does the change invent a shape where the language's standard library or its
      style guides already have one (a home-made logger field, an options bag, an
      error wrapper)? Use the idiom: a reader who knows the language then knows the
      code. (4.6, 1.9)
- [ ] Does a new module have only one user? Merge it into that user unless a second
      is planned. Does one module mix state (a store, a connection, a clock) with
      pure rules other modules import? Split the rules out, so importing a rule does
      not pull in the state. (4.6, 1.5)
- [ ] Is the change merging code that only *looks* alike but encodes different rules
      that change for different reasons? Similar text is not shared knowledge (1.9).
- [ ] Could the change be smaller and more general?

## I. Evidence (`errorbar-principles.md`)
- [ ] Does the design claim scale, speed or cost without an estimate? (E14)
- [ ] Does a latency claim name the percentile and the fan-out? (E19)
- [ ] Does each mitigation (retry, cache, replica, hedge) state its cost? (E22)
- [ ] Are the reference numbers behind an estimate dated and sourced? (minor, E16)
- [ ] Is a root cause stated with no rival explanation considered, or with more
      certainty than the evidence supports? (E7)
- [ ] Is a number that decides the design estimated only one way? (minor, E15)
- [ ] Is a fix reported as working without a before/after measurement on the same
      metric? (E22)

For a full check of the claims, use Error Bar mode (`errorbar.md`).

## Calibration
- Proportionality: small changes get a short review.
- Don't flag essential complexity of the domain.
- Prefer one high-leverage finding over ten nitpicks.
- No concrete case, no finding: name the caller, input or next change that goes wrong (Review step 4).
- Always offer a concrete next step in the language and frameworks the repo already uses.
