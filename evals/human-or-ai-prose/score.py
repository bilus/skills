#!/usr/bin/env python3
"""Score one run of the human-or-ai-prose check.

usage: score.py results/run1.json

A run file is a list of objects, one per text:
  {"id": "H1", "ideas_ai_share": 0.05, "ideas_prediction": "human",
   "prose_ai_share": 0.1, "prose_prediction": "human"}
The expected class of each id comes from corpus.json next to this script.
A share of 0.5 or more counts as AI, as in the paper.
"""
import json, os, sys

HERE = os.path.dirname(os.path.abspath(__file__))


def passes(kind, ideas, prose):
    if kind == "human":
        return ideas < 0.5 and prose < 0.5
    if kind == "ai":
        return ideas >= 0.5 and prose >= 0.5
    if kind == "rewrite":  # human ideas, AI prose
        return ideas < 0.5 and prose >= 0.5
    if kind == "splice":   # first half human, second half AI; ideas not scored
        return 0.2 <= prose <= 0.8
    raise ValueError(kind)


def main():
    corpus = {t["id"]: t for t in json.load(open(os.path.join(HERE, "corpus.json")))["texts"]}
    run = json.load(open(sys.argv[1]))
    totals = {}
    print(f"{'id':4} {'class':8} {'ideas':>5} {'prose':>5}  {'ideas label':14} {'prose label':14} result")
    for r in sorted(run, key=lambda r: r["id"]):
        kind = corpus[r["id"]]["class"]
        ok = passes(kind, r["ideas_ai_share"], r["prose_ai_share"])
        n, k = totals.get(kind, (0, 0))
        totals[kind] = (n + 1, k + ok)
        print(f"{r['id']:4} {kind:8} {r['ideas_ai_share']:5.2f} {r['prose_ai_share']:5.2f}  "
              f"{r['ideas_prediction']:14} {r['prose_prediction']:14} {'pass' if ok else 'FAIL'}")
    print()
    for kind, (n, k) in totals.items():
        print(f"{kind}: {k} of {n}")
    print(f"all: {sum(k for _, k in totals.values())} of {sum(n for n, _ in totals.values())}")


main()
