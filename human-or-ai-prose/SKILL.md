---
name: human-or-ai-prose
description: "Use when the user asks whether a text was written by a human or by an AI: 'did a model write this', 'does this sound like ChatGPT', 'is this essay, review, post, email or story AI-generated', 'which parts did a model write', an AI detection or authorship check on a document, or screening submissions for machine-written text. Judges two things separately, who originated the ideas and who wrote the prose, lists quoted evidence for each before it decides, and returns an AI share from 0 to 1 and a five-way label for each. Follows the joint detection prompt of Desai et al., 'Frontier models need only one text to unmask its human or AI author' (2026). Not for removing machine tells from your own draft (use avoiding-ai-tells), not for naming which model or which person wrote a text, and not for code."
---

# Human or AI prose

A procedure for judging whether a human or an AI language model produced a piece of writing. It gives two verdicts for one text: who originated the ideas, and who wrote the prose.

The procedure is the final detection prompt, `prompts/RQ1/joint.txt`, from the repository of Desai et al., "Frontier models need only one text to unmask its human or AI author" (arXiv 2611.26216). Sections 2 to 5 keep that prompt's wording, because that wording is what the paper measured. Section 6 holds rules that are not in the prompt and says where each one comes from.

## 1. Using this skill

- Judge from the text alone, and read all of it. Do not search the web for it, and do not use a file name, a URL, an author name or other metadata as evidence. The paper measured the prompt on one text with no tools. Metadata answers a different question, where the text was published, and the user can ask for that separately.
- Write the answer in the format of section 5, in full and in that order: the evidence items, the reasoning, the decisive factors, the two answer lines. The evidence comes first so that the verdict rests on it. In the paper's comparison of four prompt versions the structured versions scored higher than the bare question, mostly on the ideas verdict (section 7).
- Copy each quote exactly from the text, so that the reader can check every item.
- When a person asked a plain question ("did an AI write this?"), give the full format and then one closing paragraph in plain words: both verdicts, the two or three items that decided them, and how much weight the evidence can carry. When a script will parse the answer, write nothing after the last answer line.
- The result is an estimate. Say so when it could harm a person, for example a student accused of using a model. See section 8.

## 2. Ideas and prose

Judge two separate things about the text, one at a time: who originated its ideas, and who wrote its prose. For each, decide whether it was a human, an AI language model, or both.

Ideas: the content decisions behind the text. These are the premise; the argument or plot; the choice of events, characters, examples and angles; the order in which the material is organized; and what the piece chooses to say or leave out.

Prose: the surface realization of the text. This is word choice, sentence construction, rhythm, tone, phrasing, and how each sentence is put together.

## 3. The two judgments are independent

Ideas and prose can come from different sources, and all four combinations occur: human ideas in human prose; human ideas written out in an AI's prose; an AI's ideas that a human rewrote sentence by sentence; and an AI's ideas in an AI's prose. Whoever conceived the ideas may not be whoever wrote the wording. So:
- When you judge the IDEAS, the wording is not evidence. How polished, fluent or stylistically typical the prose is must not decide the ideas verdict. A test: imagine the same ideas paraphrased in a different voice. If your judgment would change, it was resting on the wording.
- When you judge the PROSE, the ideas are not evidence. How original, conventional or well constructed the ideas are must not decide the prose verdict. A test: imagine the same wording used to express different ideas. If your judgment would change, it was resting on the ideas.
- If a human conceived the ideas, they are human ideas, however much of the wording an AI wrote. If an AI conceived the ideas, they are AI ideas, however much of the wording a human wrote. Likewise, whoever wrote the wording wrote the prose, whoever conceived the ideas.
- Do not let one verdict set the other. The two verdicts may agree or differ. Do not move either one toward the other to make the pair look consistent, and do not assume that one being AI makes the other more likely to be AI.

## 4. Categories

Use the same five for each judgment, read as applying to the ideas or to the prose, whichever you are judging.
- human: a human produced all of it.
- human-leaning: mostly a human's, with a minor AI contribution.
- mixed: a human and an AI both contributed substantially.
- ai-leaning: mostly an AI's, with a minor human contribution.
- ai: an AI produced all of it.

## 5. Answer format

Plain text, no markdown. The answer has two parts, IDEAS first and PROSE second. Finish the first part completely, including its two answer lines, before you start the second. When you start the second part, put the first verdict out of your mind: it is not evidence for the second. Put each section label on its own line, followed by that section's content.

```
PART 1: IDEAS

KEY IDEAS:
List every major idea in the piece, including those with only weak evidence, as numbered items in exactly this form:

IDEA: <the idea, in one sentence> LEANS: <human or ai> STRENGTH: <low, medium or high: how strongly it leans that way> QUOTE: "<a passage copied exactly from the text that carries the idea>" WHY: <why the idea points that way, judged from its content and structure and not from the wording>
Put each quote on its own QUOTE line, and add as many as the idea needs.

REASONING (IDEAS):
In prose, weigh the evidence about the ideas only: what in their content and structure points to a human originator, what points to an AI, how the strong and weak evidence compare, and whether the evidence is consistent across the whole piece or differs between parts.

DECISIVE FACTOR(S) (IDEAS):
Name the factor or factors that decide the attribution of the ideas, and explain why they outweigh the rest.

Then write exactly these two lines:
ideas_ai_share: <a number from 0 to 1 for how much of the ideas an AI produced; 0 means entirely human, 1 means entirely AI>
ideas_prediction: <one of: human, human-leaning, mixed, ai-leaning, ai>

PART 2: PROSE

KEY OBSERVATIONS:
List every major feature of the wording in the piece (for example word choice, sentence construction, rhythm, tone, phrasing), including those with only weak evidence, as numbered items in exactly this form:

OBSERVATION: <the feature of the wording, in one sentence> LEANS: <human or ai> STRENGTH: <low, medium or high: how strongly it leans that way> QUOTE: "<a passage copied exactly from the text that shows the feature>" WHY: <why the feature points that way, judged from the wording and not from the ideas>
Put each quote on its own QUOTE line, and add as many as the observation needs. A passage that appears in the key ideas may appear here only if it is independent evidence about the wording.

REASONING (PROSE):
In prose, weigh the evidence about the wording only: what in the wording points to a human writer, what points to an AI, how the strong and weak evidence compare, and whether the evidence is consistent across the whole piece or differs between parts.

DECISIVE FACTOR(S) (PROSE):
Name the factor or factors that decide the attribution of the prose, and explain why they outweigh the rest.

Then write exactly these two lines:
prose_ai_share: <a number from 0 to 1 for how much of the prose an AI produced; 0 means entirely human, 1 means entirely AI>
prose_prediction: <one of: human, human-leaning, mixed, ai-leaning, ai>

Write nothing after the last line of the second part.
```

The paper counts a part as AI when its share is 0.5 or more.

## 6. Rules added to the paper's prompt

1. A date in the text is not evidence about the prose. A year, a version number or a named event tells you when the ideas could have been written. A model can rewrite an old text, so the date says nothing about who wrote the wording. Source: the paper's failure analysis. In some explanations Opus 5.5 argued that a text predated language models. On texts with human ideas in AI prose where it made that argument, its prose accuracy fell from 80.3% to 35.4%.
2. Recognizing the piece is evidence about the ideas only. If you know the essay or its author, that tells you where the ideas came from. It tells you about the wording only when you recall the exact wording. Source: written for this skill by analogy with rule 1. Not tested.
3. Say when the text is short. Under about 150 words there are few features to list. Give the verdicts and write in the reasoning that the evidence is thin. Source: written for this skill. The paper's corpus holds full documents, and this skill's eval used excerpts of 370 to 520 words.
4. Find the cues in the text in front of you. Do not work from a memorized list of machine tells. The paper's prompt has no such list: each run writes its own evidence items. Nobody has measured whether a list helps or makes the judge match the list instead of reading the text.

## 7. What has been measured

In the paper (figures read from the arXiv HTML, version 2, through a page summarizer on 2026-11-28; check them against the paper before you quote them):

- The corpus holds 37,575 documents from 24 public datasets in four cases: fully human, fully AI, human ideas in AI prose, AI ideas in human prose. Accuracy is the average over the four cases.
- On an 860-document sample Claude Fable 5.2 scored 94.4% on prose and 96.6% on ideas. The trained detector Pangram 4.1 scored 97.5% on prose over three of the cases.
- With GPT-6.1 Sol on about 5,500 documents, the four prompt versions (bare question, definitions, structured reasoning, this joint prompt) moved ideas accuracy from 85.0% to 97.0% and prose accuracy from 88.3% to 89.8%.
- Accuracy follows the capability of the model: 27% for GPT-4o, 59% for GPT-5.2, 91% for the frontier models of late 2026, and less for open-weight models. Run this skill with a frontier model.

In this repository: [`evals/human-or-ai-prose/`](../evals/human-or-ai-prose) holds a 15-text check with one sub-agent per text. In one run with Claude Fable 5.2 as the judge, all 15 verdicts met criteria fixed before the run: 5 human posts, 5 AI posts, 3 AI rewrites of human posts, and 2 posts with a human first half and an AI second half. The check is small, and the writers and the judge are models from one lab. Its README lists what the run does not show.

## 8. Limits

- A verdict is not proof of who wrote a text. On 1,000 news articles published after the models' release, the paper's models labeled 0.5% to 5% of the articles that Pangram called human as AI.
- The case of AI ideas in human prose had 50 documents in the paper's corpus and none in this skill's eval. Treat that pair of verdicts as the least tested.
- The paper's prompt saw whole documents. An excerpt, a translation, or a text that several people and a model edited in turns is outside what was measured.
- A writer who asks a model to avoid machine tells, or who edits the model's output by hand, makes the prose harder to attribute. The eval here has one text of the first kind and none of the second.

## 9. Source and license

Sections 2 to 5 are copied from `prompts/RQ1/joint.txt` in <https://github.com/denizbt/unmasking_authors> at commit `75f4f48` (2026-11-20), MIT license, copyright 2026 Deniz BT. The full notice is in `LICENSE-unmasking-authors` next to this file. The changes are the headings, the opening sentence of section 2, a capital letter at the start of sections 4 and 5, and the removal of the `INPUT` line and the `<text>` wrapper, which belong to an API call.
