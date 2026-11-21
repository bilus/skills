---
name: slide-walkthrough
description: Use when the user asks to be walked through a code change, a design or a concept slide by slide, step by step or with visual guides, asks for an explanation with little information at a time, or says that long explanations are hard to follow.
---

# Slide walkthrough

## Overview

Explain a change, a design or a concept as a short series of slides. Each slide holds one small piece. The series starts at something the reader already knows and moves, one connected step at a time, to what the reader does not know yet.

The reader is someone who loses the thread in a long explanation. A wall of text fails for this reader even when every sentence in it is correct. So the work is mostly in the order and the cuts, not in the wording.

## The five rules

1. **Overview first.** The first slide states the whole change in one or two sentences and names the stops of the walk, in order. Details come after it, never before.
2. **Start from an anchor.** The second slide shows something the reader already knows, in the reader's own terms, and says that it did not change. Every later slide either continues from the slide before it or starts from another known fact.
3. **One focus per slide.** A slide covers one actor: one type, one function, one package, one file, one input. If a slide needs the word "also", split it.
4. **Minimal content.** One headline, one sentence under it, at most three small blocks (code, a before and after pair, a short list). Cut everything that the next slide does not need.
5. **Hand over.** A slide ends with one line that connects its conclusion to the start of the next slide. The reader should be able to predict the next slide's subject from that line.

## Procedure

Do these in order. The first two steps happen before any slide is written.

1. **List what the reader knows.** Write the list down for yourself: how the thing worked before the change, which names and types the reader has used in this conversation, which parts the change left alone. Take it from the conversation and the code, not from a guess. If the list is empty, ask the reader one question about their starting point.
2. **Choose the anchor and the path.** The anchor is the item of that list closest to the change. The path is the order in which data or control actually moves through the changed parts, so each stop produces what the next stop consumes. Prefer that order over the order in which the files were edited.
3. **Write the overview slide** from the path: the change in one sentence as "before, now", then the stops.
4. **Write one slide per stop.** Give each the anatomy below. Where a stop is new, tie it to a known counterpart: "you know X, this is the same question for Y".
5. **Write the result slide.** It shows the end product (the output, the generated code, the new behavior) and names what the change leaves open.
6. **Check the series** against the checklist below, then deliver it.

## Anatomy of a slide

| Part | Content | Limit |
|---|---|---|
| Location | the file, type or package of this slide | one short line |
| Headline | the slide's one claim | under 8 words |
| Lead | what happens, in plain words | one or two sentences |
| Blocks | code, before and after, or a short list, each with a label | at most three, each under 10 lines |
| Handover | the connection to the next slide | one line |

Mark what is new and what is known so the reader can tell them apart at a glance: a label such as "Unchanged", "Before", "Now", and one visual mark for new blocks.

Show the reader's position on every slide: the list of stops with the current one marked.

## Delivery

- With a tool that renders HTML inline (a widget, an artifact, a preview), build one deck with Back and Next buttons, a counter and the row of stops. The reader then sets the pace. See the example for a working layout.
- Without such a tool, write the slides as text, one message per slide, and wait for the reader's word before the next one. Do not print all slides in one message: that is the wall of text again.
- Keep the chat text around the deck to a few lines. The slides carry the explanation.

## Checklist

- [ ] The first slide is an overview with the stops in order.
- [ ] The second slide shows something from the list of known things and says that it is unchanged.
- [ ] Each slide has one actor, and its location line names that actor.
- [ ] Each slide's first sentence follows from the previous slide's handover line, or from a known fact.
- [ ] No slide has more than three blocks.
- [ ] Every new name is introduced on the slide that first uses it, beside a known counterpart where one exists.
- [ ] The last slide shows the end product and what stays open.
- [ ] Every code sample is copied from the real code or marked as shortened.

## Common mistakes

| Mistake | Fix |
|---|---|
| Starting with the new type or function | Start with the old path the reader knows |
| Following the order of the diff | Follow the order of the data |
| Two actors on one slide because they changed together | Two slides, joined by a handover line |
| A slide that needs scrolling | Cut blocks, or split the slide |
| An overview that lists files without saying what changed | One "before, now" sentence first |
| Ten to fifteen slides for a small change | One slide per stop of the path; most changes have four to seven stops |
| Explaining background the reader already has | Name it in one line as the anchor and move on |

## Example

`examples/components-step1.md` is a complete worked case: the reader's situation, the list of known things, the path chosen from it, and the reason for each slide. `examples/components-step1.html` is the deck it describes.

Read the notes file before you write your first deck. Take the structure from it: the anchor, the order, the handover lines, the size of a slide. Do not take its subject, its slide count or its wording, which belong to that one change.
