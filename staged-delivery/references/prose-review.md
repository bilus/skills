# Prose review by a sub-agent

At the end of the plan, after the last stage and its review fixes, all the
prose the work produced goes to one sub-agent. The sub-agent reviews; this
skill applies the result. The sub-agent never edits files.

## The call

Start a sub-agent with the prompt below, with the text and context inlined.
If no sub-agent tool is available, tell the user once, mark the plan
"Prose review: not run" and continue.

Rules that do not change:

- The sub-agent works in the repository, never in the plan folder or a temp
  directory, so it can read the code the prose talks about.
- The sub-agent only reads. Say so in the prompt, and use a read-only agent
  type or sandbox where the tool offers one.
- The sub-agent must not stop to ask for approval, because nobody sees the
  question.
- The prompt is self-contained. Inline the text under review and the
  context. The sub-agent has none of this conversation, and a path is not
  context.

## The prompt

```
Review the text below as an editor, not as an author. Do not rewrite it
and do not edit any file; list what to change, with the exact sentence and
the replacement.

Context: <what the text is: the plan for <change> in this repository, the
docstrings added in stages <n>-<m>, the follow-ups and the final report.
Name the files and functions the text refers to so you can check it
against the code.>

Check two things.

1. Does it read as if a human developer on this project wrote it? If the
   style-clarity-and-grace skill is available, load it and use its revision
   checklist. Flag anything that does not read that way: filler and
   preambles, hedging, words no
   developer would use for the thing, marketing or blog register,
   metaphors and personification in technical sentences, lists where a
   sentence would do, sentences that restate the previous one, praise of
   the work, and any non-ASCII punctuation (dashes, curly quotes,
   ellipsis). Flag commit messages over 15 words, stage descriptions over
   20 words, and docstrings over 15 words that do not tell the caller
   something they need.

2. Is it factually right against the code in this repository? Check every
   claim that names a file, function, type, behavior, command or number.
   Quote the claim and say what the code actually does.

Report format: one item per line, "<where> | <problem> | <replacement>".
Group factual errors first. End with "FACTUAL ERRORS: <count>".

Text under review:

<the text>
```

## Applying the result

- Apply every factual correction. Apply the readability items unless one
  would break a rule in SKILL.md (word limits, vocabulary from the
  diagrams, ASCII only); then keep the rule and note the item as not
  applied.
- If `FACTUAL ERRORS` is above zero, send the corrected text once more with
  the same context. The correction is new prose. Stop after the second pass
  whatever it says; list anything still open in the plan under
  "Changes to the plan".
- One batch: the plan with its stage descriptions and step summaries, the
  docstrings of every stage, the follow-ups and the draft of the final
  report.
- Put docstring corrections into one new commit. Do not amend earlier
  commits, and do not rewrite commit messages that are already committed.
- Set "Prose review: done <date>" in the plan header.
