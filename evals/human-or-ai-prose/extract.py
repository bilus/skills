"""Build a plain-text excerpt of a blog post at a fixed commit.

usage: extract.py <git-dir> <commit> <path> <out> [target_words]

Drops front matter, code blocks, images, headings, lists and markup, turns
typographic quotes into straight ones, and keeps whole prose paragraphs from
the top until the target word count (default 400) is reached.

The sources in corpus.json were fetched with
  git clone --bare --filter=blob:none --single-branch <repo> <git-dir>
"""
import re, subprocess, sys

def plain(md):
    md = md.replace("\r\n", "\n")
    if md.startswith("---") or md.startswith("+++"):
        fence = md[:3]
        end = md.find("\n" + fence, 3)
        if end != -1:
            md = md[md.find("\n", end + 1) + 1:]
    md = re.sub(r"```.*?```", "", md, flags=re.S)
    md = re.sub(r"~~~.*?~~~", "", md, flags=re.S)
    md = re.sub(r"<!--.*?-->", "", md, flags=re.S)
    paras = []
    for p in re.split(r"\n\s*\n", md):
        p = p.strip()
        if not p or p.startswith(("#", "<", "!", "|", "    ", "import ", "export ", "[", ">", "=", "{", "- ", "* ", "1.", ":")):
            continue
        p = re.sub(r"!\[[^\]]*\]\([^)]*\)", "", p)
        p = re.sub(r"\[([^\]]+)\]\([^)]*\)", r"\1", p)
        p = re.sub(r"\[([^\]]+)\]\[[^\]]*\]", r"\1", p)
        p = re.sub(r"<[^>]+>", "", p)
        p = re.sub(r"[*_`]{1,3}", "", p)
        p = re.sub(r"\s+", " ", p).strip()
        if len(p.split()) < 12:
            continue
        paras.append(p)
    return paras

def main():
    repo, sha, path, out = sys.argv[1:5]
    target = int(sys.argv[5]) if len(sys.argv) > 5 else 400
    raw = subprocess.run(["git", "-C", repo, "show", f"{sha}:{path}"], capture_output=True, check=True).stdout.decode("utf-8", "replace")
    kept, n = [], 0
    for p in plain(raw):
        kept.append(p)
        n += len(p.split())
        if n >= target:
            break
    text = "\n\n".join(kept)
    text = re.sub(r"https?://\S+?\[([^\]]*)\]", r"\1", text)
    text = re.sub(r"\[([^\]]+)\]", r"\1", text).replace("+...+", "...")
    for a, b in (("\u2018", "'"), ("\u2019", "'"), ("\u201c", '"'), ("\u201d", '"'), ("\u00a0", " "), ("\u2026", "...")):
        text = text.replace(a, b)
    open(out, "w").write(text.strip() + "\n")
    print(out, n, "words", len(kept), "paragraphs")

main()
