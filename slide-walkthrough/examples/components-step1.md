# Worked example: a code generator learns one new node kind

This file explains the deck in `components-step1.html`: who the reader was, what they knew, and why each slide stands where it does. Use it to see how the rules of `SKILL.md` turn into choices. The subject is specific to one project and does not matter for your own deck.

## The situation

The project is a code generator. It reads a template file and writes Go code that builds a tree: a list of static pieces of markup with a slot between each two pieces. Before the change, a slot could hold one kind of thing, a value such as `{ c.Count }`. The change lets a slot hold a call of another template, such as `@cellPanel(lv, &b.Left)`, so that one template can show another inside itself.

The change touched three packages:

- `info` loads the template files and answers questions about their nodes.
- `emit/statics.go` cuts the markup into the static pieces.
- `emit/slots.go` decides what fills each slot, and the tree function emitter writes the Go code for it.

The reader had designed the generator together with the assistant and had read every earlier change. They asked for a walk through this one change, with little information per slide.

## What the reader knew

Written down before any slide existed, taken from the conversation:

- How a value becomes a slot: the template text, the static pieces around it, and the line `tree.Set(0, livegen.Text(c.Count))` in the generated function.
- The package `info` and its method `p.Handler(attribute)`, which answers a question about one attribute node. The reader had asked for this lookup by node themselves.
- The function `collectHandlers`, which gathers those answers once at load time.
- The function `emitTreeFunc`, which writes the generated function from the static pieces and the slots, and its `tree#` notation.
- The error "not supported yet" for a node that the generator cannot handle.

What the reader did not know: the new type `info.Call`, the function `collectCalls`, the new struct `slot`, the function `callSlot`, and the call branch in `emitTreeFunc`.

## The path

The anchor is the value slot, since the new call slot is a second case of the same thing.

The order follows the data, not the diff. A call node first meets the code that cuts the markup, then needs a fact from `info`, then becomes a slot, then becomes generated code. Each stop produces what the next one consumes:

```
statics (a slot exists) -> info (what the call names) -> slots (the slot's content) -> tree function (the Go code)
```

The diff order would have been `info` first, because that file was written first. That order starts with a new type and no reason for it.

## The slides, and the reason for each

| # | Actor | Starts from | Adds | Handover line |
|---|---|---|---|---|
| 1 | the whole change | nothing | "a slot can now be a call", and the four stops | "Next: the value slot, as it worked before." |
| 2 | the value slot | known | nothing; marked unchanged | "Next: an input that had no path." |
| 3 | the new input | the known error message | the call, and what is wanted | "Next: the first place that met this node, the static parts." |
| 4 | `emit/statics.go` | the known cut at a value | a call cuts the same way; one case added | "The markup now has a slot. Something must say what fills it." |
| 5 | `info`, the question | the known `p.Handler` | `p.Call`, the same question for a call node | "Next: where info gets that fact from." |
| 6 | `info`, the collection | the known `collectHandlers` | `collectCalls` beside it, and its rule | "info can now say which template the call names. emit uses that." |
| 7 | the `slot` type | the known list of expressions | a struct with two fields | "Next: how a call node becomes one of these." |
| 8 | `callSlot` | slide 7's struct | one input, one output | "The slots are ready. The tree function emitter reads them." |
| 9 | `emitTreeFunc` | the known value line | the call branch beside it | "Next: what that writes for the page." |
| 10 | the generated code | slide 9's branch | the end product, and what stays open | names the next step of the project |

Points to notice:

- Slide 2 teaches nothing. It exists so that every later slide can say "the same as this, except".
- `info` takes two slides (5 and 6) because it has two actors: the question that callers ask, and the collection that prepares the answers. One slide would have needed "also".
- Slides 5 and 6 each open with a known counterpart (`p.Handler`, `collectHandlers`). The new name appears second, next to the old one.
- Slide 4's handover creates the need that slide 5 answers. Without that line, the jump from `emit` to `info` looks arbitrary.
- Slide 10 shows the generated function with its line directives removed, and the chat text beside the deck said so. A shortened sample is fine when it is named as shortened.
- Ten slides is the upper end. This change has four stops, two of which split into two actors, plus overview, anchor, input and result.

## The deck's layout

`components-step1.html` is the deck as it was shown, written for an inline HTML widget whose host supplies the CSS variables (`--text-secondary`, `--bg-neutral`, and so on). In another host, replace those variables with the host's own or with plain colors.

Its parts, top to bottom:

1. A row of pills, one per stop, with the current stop highlighted. This is the reader's position.
2. The location line in a monospace font.
3. The headline and the one-sentence lead.
4. Up to three labeled blocks. A block with an accent border is new; a block without one is known or unchanged.
5. The handover line, in the accent color.
6. Back and Next buttons with a counter. The arrow keys work too.

The slide area has a fixed minimum height, so the buttons do not move when the reader changes slides.
