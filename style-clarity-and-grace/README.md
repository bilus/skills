# style-clarity-and-grace

A skill for revising prose for clarity, after Joseph M. Williams and Joseph Bizup, *Style: Lessons in Clarity and Grace* (12th edition). It is one file, written so that a person can read it as a guide and an agent can apply it as a revision pass.

## What it asks of the agent

- Draft first, then revise in passes: actions and characters, cohesion and coherence, emphasis, concision, shape.
- Look at the first 7-8 words of each sentence for an abstract subject or a missing verb, find the characters and their actions, and rewrite with characters as subjects and actions as verbs.
- Open sentences with information the reader already has and end them on the new information.
- Cut filler, doubled words and metadiscourse that delays the point.
- Leave folklore grammar rules alone (sentence-initial "and", "but", "because"; restrictive "which").
- Keep what the text claims, and ask instead of inventing a missing agent or cause.

## Files

- `SKILL.md`: the ten principles, eleven sections that follow the book's lessons with before and after examples, a check list per section and one revision checklist at the end.

## Install

```bash
ln -s ~/dev/bilus/skills/style-clarity-and-grace ~/.claude/skills/style-clarity-and-grace
```

## Relation to the other prose skills

`prose-contract` is a process with a banlist and reviewer sub-agents, for pieces where the writing is the deliverable. `avoiding-ai-tells` removes signs of machine generation. This skill has neither a process nor a banlist: it explains why a sentence is hard to read and how to rewrite it.

## Status

Version 0.1.0. Built from reading notes on the book. Only the inside cover, the preface and Lessons 1-2 of the 12th edition were at hand, so statements with a page reference and the examples marked `[book]` are checked against the text, and the rest is not: sections 4-11 follow the notes and general knowledge of the book, and their examples were written for the skill. Not yet tested with a sub-agent on a real draft.
