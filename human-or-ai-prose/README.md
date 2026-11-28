# human-or-ai-prose

A skill for judging whether a human or an AI language model produced a text. It is the final detection prompt from Desai et al., "Frontier models need only one text to unmask its human or AI author" ([arXiv 2611.26216](https://arxiv.org/abs/2611.26216), [repository](https://github.com/denizbt/unmasking_authors)), with a few added rules.

## What it asks of the agent

- Give two verdicts for one text: who originated the ideas, and who wrote the prose. A model can write out a person's ideas, and a person can rewrite a model's.
- Keep the two verdicts apart. The wording is not evidence about the ideas, and the ideas are not evidence about the wording.
- List the evidence before the verdict: each item with the way it leans, its strength, an exact quote and a reason.
- End each part with an AI share from 0 to 1 and one of five labels: human, human-leaning, mixed, ai-leaning, ai.
- Judge from the text alone, without the web or metadata.
- Do not treat a date in the text as evidence about the prose.

## Files

- `SKILL.md`: the procedure, the answer format, the added rules, what was measured and the limits.
- `LICENSE-unmasking-authors`: the MIT notice of the repository the prompt comes from.

## Install

```bash
ln -s ~/dev/bilus/skills/human-or-ai-prose ~/.claude/skills/human-or-ai-prose
```

## Relation to the other prose skills

`avoiding-ai-tells` and `prose-contract` remove signs of machine generation from text an agent writes. This skill goes the other way: it reads a finished text and estimates who wrote it. It has no list of tells. The judge finds the cues in each text.

## Status

Version 0.1.0. Sections 2 to 5 of `SKILL.md` are copied from the paper's prompt at commit `75f4f48`. The paper's figures in section 7 were read from the arXiv HTML through a page summarizer, not checked against the PDF. Rules 2 to 4 in section 6 are untested additions. Checked once on 15 texts with one sub-agent per text: 15 of 15 by criteria fixed before the run. See [`evals/human-or-ai-prose/`](../evals/human-or-ai-prose) for the corpus, the run and what it does not show.
