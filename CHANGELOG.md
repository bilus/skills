# Changelog

Notable changes to skills in this repo. Each skill is versioned independently via git tags of the form `<skill-name>/vX.Y.Z`.

The format is loosely based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/).

---

## human-or-ai-prose

### [0.1.0] - 2026-11-28

Initial release. A procedure for judging whether a human or an AI language model produced a text, taken from the final detection prompt (`prompts/RQ1/joint.txt`, MIT) of Desai et al., "Frontier models need only one text to unmask its human or AI author" (arXiv 2611.26216). The agent gives two independent verdicts, one for the ideas and one for the prose, lists evidence items with an exact quote and a reason before each verdict, and ends each part with an AI share from 0 to 1 and one of five labels. The definitions, the independence rules, the categories and the answer format are copied from the prompt. Four rules are added and marked with their source: a date in the text is not evidence about the prose (from the paper's failure analysis), recognizing the piece is evidence about the ideas only, a short text gets a note that the evidence is thin, and the judge finds cues in the text instead of matching a list of tells; the last three are untested. The paper's figures in the skill were read from the arXiv HTML through a page summarizer and not checked against the PDF. Tested once with one sub-agent per text on 15 texts (5 human, 5 AI, 3 AI rewrites of human posts, 2 half human and half AI): 15 of 15 by criteria fixed before the run, with Claude Fable 5.2 as the judge and no baseline without the skill. Corpus, scorer and limits are in `evals/human-or-ai-prose/`. Ships with a human-facing `README.md` and the upstream license notice.

## style-clarity-and-grace

### [0.1.0] - 2026-11-21

Initial release. A guide to revising prose for clarity after Williams and Bizup's *Style: Lessons in Clarity and Grace*, 12th edition, in one `SKILL.md` that a person can read and an agent can apply as a revision pass: the ten principles from the book's inside cover, then sections on why writing is unclear, correctness (real, social and invented rules), actions, characters, cohesion and coherence, emphasis, concision, shape, elegance and ethics, each with before and after examples and a check list, and one revision checklist at the end. Built from reading notes on the book. Only the inside cover, the preface and Lessons 1-2 were at hand, so statements with a page reference and the examples marked `[book]` are checked against the text; sections 4-11 follow the notes and general knowledge of the book, and their examples were written for the skill. Ships with a human-facing `README.md`. Not yet tested with a sub-agent on a real draft.

## slide-walkthrough

### [0.1.0] - 2026-11-21

Initial release. A method for walking a reader through a code change, a design or a concept as slides: an overview with the stops in order, then an anchor slide that shows something the reader already knows, then one slide per actor with at most three small blocks, each ending in a line that leads into the next. The agent lists what the reader knows before it writes a slide, and orders the slides by the path of the data instead of the order of the diff. Delivery is one HTML deck with Back and Next where the host renders HTML inline, and one message per slide otherwise. Ships with a checklist, a table of common mistakes, a worked example (`examples/components-step1.md`, with the reader's situation, the list of known things and the reason for each of ten slides), that example's deck as HTML, and a human-facing `README.md`. Written from one walkthrough; not yet tested with a sub-agent on a second subject.

## staged-delivery

### [0.2.0] - 2026-11-14

Milestones, stacked stages the size of a pull request, step kinds and feature flags. The plan gains a Risks section and a Milestones table. Each milestone is a win, a new capability or a settled risk; the first is the simplest version of the core with every risky part needed for a minimal product, and later ones follow business value, architectural drivers or risk, re-checked at the end of each milestone. A stage is now one pull request under 400 changed lines, a hard limit checked by `scripts/step-size.sh <base>..HEAD`, and has one kind: refactor, infrastructure (migrations, configuration, dependency updates), feature or fix. Within a milestone the stages come from a list: preparatory refactoring, infrastructure, mock-returning interfaces, supporting code, the data model then the logic then the API or UI, glue, and a refactor for cohesion. Until its last stage, a feature's new behavior stays behind a feature flag, off by default, and mock data stays behind it too; the review brief turns the flag on and checks that nothing shows with it off. Each step has one kind (refactor, cleanup, test, feature, fix or infrastructure) in a Kind column after the summary, and its summary may run to 15 words. The agent still only commits; pull requests open on the user's instruction. The skill's README no longer repeats SKILL.md.

### [0.1.0] - 2026-11-04

Initial release. A delivery workflow after Fowler's preparatory refactoring: an EARS requirement from `REQUIREMENTS.yaml`, the message or a marked draft; one acceptance test per requirement sentence, run to fail and then skipped; a current and a target data flow diagram per flow, whose difference minus the change is the list of refactor stages; a plan in `docs/plans/` with stages under 20 words and steps under 15, approved once. Then stages that each leave the application running and the suite green, steps of at most 100 changed lines as measured by `scripts/step-size.sh`, one commit per step with the summary as its whole message. A sub-agent does exploratory testing at review points the plan marks, with a brief in `references/review-brief.md`; its blockers and defects become a review fixes stage of new commits. All prose goes through the Codex MCP server with the prompt in `references/codex.md`. Docstrings under 15 words, external behavior only. Ships with a human-facing `README.md`. The script is tested against a sample repository; the Codex call and the review brief have not yet been exercised in a run.

## requirements-editor

### [0.1.0] - 2026-10-07

Initial release. A reference skill for the `requirements-editor` binary: a command table, opening the page for the user in the background and `--mode review` after the agent has edited requirement files, applying a pasted `requirements-patch` with a dry run first, the patch format for writing one by hand (identity by `issue` or `title`, `null` removes a field, `add` for a draft, `remove` behind `--allow-remove`), what lands in `REVIEW.md`, and how to rebuild the binary from its Nix flake with `devbox global install`. Tested with sub-agents: without the skill an agent only reached for the tool when handed its path; with it, an agent wrote a patch instead of editing the YAML and launched review mode with `--open=false`. Lives under `personal/` because it is tied to one binary on one machine. Ships with a human-facing `README.md`.

## todo-org

### [0.1.1] - 2026-10-07

The pinned Next steps box renders the body of a sub-heading under `* Next steps` as a list, the way it renders the heading's own body, so a `** Documentation UI` block with three `- #id` lines shows three items instead of one run-on paragraph.

### [0.1.0] - 2026-09-29

Initial release. `todo.org` at a project's root holds its current work as org headings, and the bundled `plan.py`, taken from live-templ, serves it as a live page with a stable id per entry: the first five hex digits of the SHA-1 of the entry's outline path. The page pins a `* Next steps` heading and links every `#id` it finds. The agent copies the script into `tools/`, keeps `todo.org` out of git, takes every id from `plan.py --ids` and refreshes the references after a retitle. The port falls back to `$PORT`, so a `.claude/launch.json` entry with `autoPort` keeps two projects' pages apart. Ships with a human-facing `README.md`.

## otterwiki-search

### [0.1.0] - 2026-09-06

Initial release. Query procedure for the OtterWiki MCP tools under fusion-only retrieval with no reranker: two to four terms in the answer page's own vocabulary, stop at a rank-1 answer, one targeted follow-up (a snippet link, `wiki_list` by prefix or tag, or one rephrasing), never a vote-count merge. Measured at 18 of 18 on `evals/otterwiki-search/`. Lives under `personal/` because it is tied to one wiki and one server. Ships with a human-facing `README.md`.

## prose-contract

### [0.1.0] - 2026-08-31

Initial release. A style contract for agent-written prose: actor-and-action discipline, an outline-review-expand-review-draft-verify process with reviewer sub-agents at each gate, section A machine-checkable rules (banlist, at-most-once list, transition caps, typography), section B judgment rules with bad/good pairs, and a section C leak check against the skill's own examples. Ships with a human-facing `README.md`.

## tracer-bullet-delivery

### [0.1.0] - 2026-07-25

Initial release. Staged delivery: plan approval gate, walking skeleton as stage 1, one vertical slice per stage, 400 LOC hard cap, append-only ledger, halt for review at every boundary. Ships with a human-facing `README.md`.

## hole-driven-delivery

### [0.4.0] - 2026-09-26

A hole now returns mock data under a `HOLE(id): contract` comment instead of failing at run time, so the suite stays green at every commit, as in tracer-bullet development. The skeleton comes with a smoke test of the top function, and a stage that splits a process writes a smoke test of that process. A smoke test asserts only what a correct program produces for its input, and the mock data on its path are the values that correct bodies return for that input, so the test passes from its first run and keeps passing as the fills replace the mock data. Every acceptance test that needs a real body is written in full and skipped with the tag of the stage that fills the last hole on its path, and that stage deletes the skip. The census lists the skipped tests with the holes.

### [0.3.0] - 2026-09-26

The skeleton's approval now freezes the design and the vocabulary: a later change to either needs approval with a reason, and the agent prefers a change inside a function's body to a change of an interface, and a change deep in the design to one near the top. A later feature runs the loop again on the existing design, with its first layer of holes allowed inside existing functions. The review page is now built by the bundled `tools/dfdreview`, and it shows each diagram and each changed file before the stage, as a diff and after it. The diagram diff is dfd's `--patch` drawing. The score history file gave way to a cached score card of the last approved review, shown beside the new card. Processes carry explicit numbers, which dfdmetrics now reads, so an inserted box leaves the child diagrams' file names valid. Both tools still follow dfd's own numbering in a design without them. A system metaphor is now one familiar thing with three or four of its parts matched to the design, in at most 60 words, and the design review, not the metaphor, lists and checks the rules it implies. The design grows one level at a time: the plan draws the top diagram, the skeleton declares its functions, and a fill that splits a function into steps first draws that process's child diagram, so every box stands for an existing function. A box typically names its process's own function, and an arrow names the next function's parameters as declared. Every review shows a diagram together with its code: the plan gate reviews the top diagram with its skeleton of holes, and a fill's child diagram or a plan diff comes with its declarations in the same review. A fill that splits a process ends its stage: the new level goes to review as a child diagram with signatures and holes, and a later stage fills it. Every piece of I/O is drawn: the program's own state is a store, and anything outside the program, the user's own files included, is an external system beside the process, written `<Event bus>` in dfd, which dfdmetrics leaves out of its items and findings. The design checklist counts direct calls only: every function called directly by the top function or by a decomposed process's function has a box, and a call inside a leaf box's function needs none.

### [0.2.0] - 2026-09-25

The design now leads the code. Before the skeleton, the agent writes a vocabulary of the change's terms, reviewed by a sub-agent for redundancy, and a leveled data flow design in the dfd format: each box names its functions and says why the later steps need it, each arrow has a type, each change of state in place is a store write, and state stays inside the smallest process that uses it. The plan names a system metaphor and checks the rules it implies. Every review now records a score row from the bundled `tools/dfdmetrics` (shared state by level, live range, read distance, pressure, package spread, findings) and rebuilds a review page with the design, links into the code, term definitions and the score history. New reference files: `design.md` (the design rules), `review-page.md` (the page's content) and `prompts.md` (sub-agent prompts for the vocabulary review and the design review). A hole's ID is now its stage number with the function that holds it, and a fill that needs a new function adds it to the diagram first. The endgame keeps pushed history intact on repositories that keep all work on one shared branch, and reshapes other branches with `git read-tree`.

### [0.1.0] - 2026-07-25

Initial release. Staged delivery: plan approval gate, typechecked skeleton of named `HOLE(id)` stubs as the reviewable design, outside-in fill under a build-never-red invariant, grep census as progress bar, halt for review at every boundary. Ships with a human-facing `README.md`.

## test-ratchet-development

### [0.1.0] - 2026-07-25

Initial release. Staged delivery: plan approval gate, one failing acceptance test opens each stage, red-green-refactor with commit-per-green, append-only test diffs (test changes need human sign-off), halt for review at every boundary. Ships with a human-facing `README.md`.

All three share an identical outer loop and differ only in inner strategy, for A/B comparison — see `evals/staged-delivery/` for the standard task and rerun instructions. All three require `avoiding-ai-tells` as background.

## avoiding-ai-tells

### [0.1.0] - 2026-07-25

Initial release. Style rules for AI-generated code under human review: comment gradient instead of uniform narration, ASCII typography, no gold-plating or premature abstraction, behavior-named tests, human-shaped READMEs and commit history, no faked struggle, one-sentence disclosure of substantial AI assistance. Ships with a human-facing `README.md`.

## three-layer-cake-haskell

### [0.1.0] - 2026-05-16

Initial release.

- `SKILL.md` — default track: pure typeclasses, `MonadError`, `tryIO`, `withDb`.
- `testing.md` — testing business logic without `IO` via `TestM`.
- `alternative-exceptions.md` — exception-based variant for concurrent code.
- `handles-upgrade.md` — adding handles for decoration and runtime swapping.
- `compensations.md` — DB transactions, `bracket`, sagas, and the outbox pattern.
- `starter-template.hs` — copy-pasteable skeleton.
