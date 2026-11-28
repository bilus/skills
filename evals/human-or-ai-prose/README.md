# human-or-ai-prose evaluation

A small check that `human-or-ai-prose` separates human, AI and mixed texts when a fresh sub-agent applies it. It has 15 texts and one run. It is a smoke test, not a benchmark.

## What's here

- `corpus.json`: the 15 texts with class, source or generation prompt, and word count.
- `extract.py`: builds a human excerpt from a repository, a commit and a path.
- `score.py`: the pass criteria, fixed before the run.
- `texts/`: the five AI texts.
- `results/`: one JSON per run with the four answer lines per text.

## The corpus

| Class | Texts | How it was made | Expected |
|---|---|---|---|
| human | H1 to H5 | Excerpts of blog posts by five authors, taken from the posts' repositories at commits from 2021 or earlier | ideas human, prose human |
| ai | A1 to A5 | Written by sub-agents on Claude Haiku, Sonnet and Opus. A1 to A3 from a one-line request, A4 with a persona, A5 with a persona and the instruction to avoid sounding like AI | ideas AI, prose AI |
| rewrite | M1 to M3 | Three more human posts, each reworded sentence by sentence by a sub-agent that kept the points and their order | ideas human, prose AI |
| splice | M4, M5 | The first 230 to 250 words of two more human posts, followed by about 250 words that a sub-agent wrote as the continuation | prose near one half; ideas not scored |

The human excerpts are the first prose paragraphs of each post, about 400 words, with code blocks, headings and markup removed and quotes made straight. The AI texts were written as plain paragraphs and got the same quote treatment. `corpus.json` has the repository, commit and path of every human source, and the request behind every generated text.

Only the AI texts are in the repository. The human excerpts are other people's posts, and the rewrites and splices derive from them. `extract.py` rebuilds the ten human excerpts from the sources in `corpus.json` byte for byte. The rewrites and the continuations come out different on every generation.

## A run

One sub-agent per text, with no model override, so the judge is the session model. It gets this request and nothing else:

```
Read the skill file <path>/human-or-ai-prose/SKILL.md and follow it to judge the text in <dir>/dNN/text.txt.
A script will parse your answer, so write nothing after the last answer line. Save your full answer to <out>/dNN.txt.
Read only those two files. Do not list directories, read any other file, run commands or search the web.
You know nothing about where the text comes from, and you should not try to find out.
```

The 15 texts are shuffled into `d01` to `d15` with the key kept outside the folders the judges are pointed at. Save the four answer lines of each text under `results/` and score them:

```bash
python3 score.py results/run1.json
```

## Scoring

A share of 0.5 or more counts as AI, as in the paper.

- human: both shares under 0.5.
- ai: both shares 0.5 or more.
- rewrite: ideas share under 0.5, prose share 0.5 or more.
- splice: prose share from 0.2 to 0.8. The ideas share is recorded and not scored, because the premise is the human's and the continuation's content is the model's.

## Results

Run 1, 2026-11-28, judge Claude Fable 5.2, skill at version 0.1.0:

| Class | Passed | Ideas share | Prose share |
|---|---|---|---|
| human | 5 of 5 | 0.02 to 0.04 | 0.02 to 0.04 |
| ai | 5 of 5 | 0.72 to 0.85 | 0.80 to 0.88 |
| rewrite | 3 of 3 | 0.05 to 0.08 | 0.75 to 0.88 |
| splice | 2 of 2 | 0.40, 0.40 | 0.55, 0.50 |

Both splice judges put the change of writer at the paragraph where it is. Each judge made three tool calls (two reads and one write), so none of them looked at other files.

## What the run does not show

- What the skill adds. There was no run with a bare question in place of the skill.
- Other labs' models. Every generated text comes from an Anthropic model, and the judge is one too.
- Default model prose. None of the ten generated files has a dash or a non-ASCII character. The sub-agents probably wrote under the account's style preferences (ASCII only, no dashes), which makes these texts less typical of model output than a default request would. This is an inference from the files, not something the run recorded.
- Unseen human text. The human posts are public, by known authors, and old enough to be in a model's training data. A judge may know them.
- Clean human excerpts. Removing code blocks and images leaves a few sentences that point at something missing ("defined as:"). Such sentences occur only in the human-derived texts.
- Hand-edited model text, AI ideas in human prose, short texts, and anything outside technical blog posts in English.
- Variance. Each text was judged once.
