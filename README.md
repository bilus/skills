# Skills

A collection of [Claude skills](https://www.anthropic.com/news/skills) by [@bilus](https://github.com/bilus).

Each skill is a self-contained directory teaching Claude a specific pattern, workflow, or domain. Skills are loaded on demand and only when relevant — they don't bloat every conversation.

## Available skills

| Skill | What it teaches |
|-------|-----------------|
| [`three-layer-cake-haskell`](./three-layer-cake-haskell) | The three-layer cake architecture for Haskell apps: capability typeclasses, `MonadError` for domain errors, IO exceptions for infra, with testing, alternatives, handles, and compensating actions. |
| [`tracer-bullet-delivery`](./tracer-bullet-delivery) | Staged delivery for coding agents: walking skeleton first, then one vertical slice per stage, hard LOC budget, halt for human review at every stage boundary. |
| [`hole-driven-delivery`](./hole-driven-delivery) | Staged delivery for coding agents: agree requirements, vocabulary and a leveled data flow design, commit a compiling skeleton of named `HOLE(id)` stubs that return mock data under a passing smoke test, then fill holes outside-in with the build and the suite never red; every review opens a page with the design and the code before the stage, as a diff and after it, and a design score from the bundled dfdmetrics tool. |
| [`test-ratchet-development`](./test-ratchet-development) | Staged delivery for coding agents: each stage opens with one failing acceptance test; the suite only ever tightens — no editing, weakening, or skipping tests without human sign-off. |
| [`staged-delivery`](./staged-delivery) | Delivery for coding agents after Fowler's preparatory refactoring: an EARS requirement, acceptance tests first, current and target data flow diagrams that derive the refactor stages, one plan approval, then milestones ordered by risk and value, each a stack of stages under 400 lines with incomplete features behind a flag, single-purpose commits of at most 100 lines with a summary line each, exploratory testing by a sub-agent at planned review points, and all prose reviewed by Codex. |
| [`avoiding-ai-tells`](./avoiding-ai-tells) | Style rules that strip machine-generation signals (uniform comments, gold-plating, template READMEs, mega-commits) from agent-written code, docs, and commits so reviewers judge the work on its merits. Referenced by all three staged-delivery skills. |
| [`prose-contract`](./prose-contract) | A strict style contract for agent-written prose: outline-review-draft-verify process, actor discipline, a banlist and transition caps checked by script, and 28 judgment rules checked by a reviewer sub-agent. The prose counterpart to `avoiding-ai-tells`. |
| [`style-clarity-and-grace`](./style-clarity-and-grace) | Revising prose for clarity after Williams and Bizup's *Style: Lessons in Clarity and Grace*: characters as subjects and actions as verbs, known information before new, the stress at the end of the sentence, concision, the shape of long sentences, and which grammar rules are folklore; with before and after examples, a diagnose-analyze-revise procedure and a revision checklist. |
| [`slide-walkthrough`](./slide-walkthrough) | Explaining a change, a design or a concept as a short series of slides for a reader who loses the thread in long text: an overview first, an anchor the reader already knows, one actor per slide, at most three small blocks, and a line that leads into the next slide; with a worked example and its deck. |
| [`human-or-ai-prose`](./human-or-ai-prose) | Judging whether a human or an AI wrote a text, after the detection prompt of Desai et al. (2026): separate verdicts for the ideas and the prose, quoted evidence before each verdict, an AI share from 0 to 1 and a five-way label; 15 of 15 on a small check in [`evals/human-or-ai-prose/`](./evals/human-or-ai-prose). |
| [`todo-org`](./todo-org) | A project's current work in `todo.org`, served as a live page by the bundled `plan.py`, with a stable id per entry and a pinned `* Next steps` list that points at entries by id. |
| [`personal/otterwiki-search`](./personal/otterwiki-search) | A query procedure for my OtterWiki over its MCP server, where retrieval is BM25 plus vector fusion with no reranker: two to four terms in the answer page's own vocabulary, one targeted follow-up, measured at 18 of 18 on [`evals/otterwiki-search/`](./evals/otterwiki-search). |
| [`personal/requirements-editor`](./personal/requirements-editor) | Working with my `requirements-editor` binary: open its page for the user (review mode after the agent edits requirement files), apply a pasted `requirements-patch`, write a patch instead of hand-editing the YAML, and read `REVIEW.md` for reviewer annotations. |

The three staged-delivery skills are an experiment: an identical plan/checkpoint outer loop with three different inner growth strategies. Since version 0.2.0, `hole-driven-delivery` adds a design, a vocabulary and a score to that outer loop, so compare its runs only with runs of the same version. Since 0.4.0, its holes also return mock data under a smoke test, like the hardcoded responses of `tracer-bullet-delivery`'s walking skeleton. Enable **only one at a time** (their triggers overlap) and see [`evals/staged-delivery/`](./evals/staged-delivery) for the standard test task and how to run the comparison. Each has a README explaining the approach.

`staged-delivery` is a fourth variant with a different outer loop: one plan approval and no halts after it, with sub-agent reviews at points the plan marks instead. Its triggers overlap with the other three, so enable it on its own.

`personal/` holds skills tied to my own setup (one wiki, one server, one machine). They are not packaged as release assets; clone the collection and Claude Code discovers them in place.

More to come.

## Installing a skill

### Claude Code

Clone the whole collection and symlink the skills you want, or clone individual skills directly:

```bash
# Whole collection (one skill per subdirectory)
git clone https://github.com/bilus/skills.git ~/.claude/skills/bilus

# Or just one skill
mkdir -p ~/.claude/skills
curl -L https://github.com/bilus/skills/archive/refs/heads/main.tar.gz | \
  tar xz --strip-components=1 -C ~/.claude/skills \
  skills-main/three-layer-cake-haskell
```

Claude Code discovers any directory with a `SKILL.md` under `~/.claude/skills/`, so nested layouts work fine.

### Claude.ai

Each tagged release attaches `.skill` files (zipped skill directories) as assets. Download the one you want from the [latest release](../../releases/latest) and upload via **Settings → Capabilities → Skills**.

### Building `.skill` files locally

A `.skill` file is just a zip of a skill's directory with a different extension:

```bash
cd three-layer-cake-haskell
zip -r ../three-layer-cake-haskell.skill . -x "*.DS_Store"
```

The repo's [GitHub Actions workflow](.github/workflows/release.yml) builds and attaches all `.skill` files automatically on tagged releases.

## Repo layout

```
skills/
├── README.md                          # this file
├── LICENSE
├── CHANGELOG.md
├── .github/workflows/release.yml      # builds .skill files on tagged releases
└── <skill-name>/
    ├── SKILL.md                       # required: frontmatter + main content
    └── ...                            # supporting files referenced from SKILL.md
```

Each top-level directory containing a `SKILL.md` is treated as a skill. The directory name and the `name:` field in the frontmatter should match.

## Contributing

Issues and PRs welcome — especially:

- Concrete examples that expose gaps in an existing skill
- New skills for patterns you've found yourself explaining repeatedly to Claude
- Improvements to trigger descriptions if a skill over- or under-triggers

For new skills, follow the structure of an existing one: a single `SKILL.md` that's self-contained, with companion files linked from it for orthogonal concerns ("read this when…").

## License

MIT — see [LICENSE](LICENSE).
