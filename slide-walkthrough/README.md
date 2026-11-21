# slide-walkthrough

A skill for explaining a code change, a design or a concept as a short series of slides, for a reader who loses the thread in a long explanation.

## What it asks of the agent

- An overview slide first, with the stops of the walk in order.
- A second slide that shows something the reader already knows, as the anchor.
- One actor per slide: one type, one function, one package or one input.
- At most three small blocks per slide.
- A last line on each slide that leads into the next one.

Before writing any slide, the agent lists what the reader knows and chooses the order from the path of the data, not from the order of the diff.

## Files

- `SKILL.md`: the rules, the procedure, a slide's anatomy, a checklist and common mistakes.
- `examples/components-step1.md`: a worked case with the reader's situation, the list of known things, and the reason for each slide.
- `examples/components-step1.html`: the deck of that case, written for an inline HTML widget.

## Install

```bash
ln -s ~/dev/bilus/skills/slide-walkthrough ~/.claude/skills/slide-walkthrough
```

## Status

Version 0.1.0. Written from one walkthrough, whose reader then asked for the method as a skill. Not yet tested with a sub-agent on a second subject.
