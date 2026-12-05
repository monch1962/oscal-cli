#!/usr/bin/env python3
"""Write the Previous/Next block at the end of every document in a persona pack.

Each pack under docs/*-pack is a reading order: 00-framing, 01-…, and an
appendix. The pack's README.md is its index, not a page in the order, so it is
skipped.

The block is idempotent: running this again replaces the existing block rather
than appending a second one. That matters because the files are also edited by
hand — a generator that duplicates its own output is a generator nobody dares
run twice.

Order is the filesystem sort of the filenames, which is why the packs are
numbered. Link text is each document's own H1, so a retitled document gets a
correct link without touching this script.

The result is checked by TestPackNavigationIsOrdered, which fails if a document
is missing its block, has two, or points at the wrong neighbour. Regenerate after
adding, renaming or retitling a document; the test tells you when.
"""

import glob
import pathlib
import re

START = "<!-- pack-nav -->"
END = "<!-- /pack-nav -->"


def title_of(path: pathlib.Path) -> str:
    for line in path.read_text().split("\n"):
        m = re.match(r"^#\s+(.+?)\s*$", line)
        if m:
            return m.group(1).strip()
    return path.stem


def main() -> int:
    packs = sorted(d for d in glob.glob("docs/*-pack") if pathlib.Path(d).is_dir())
    if not packs:
        print("no packs found under docs/*-pack (run from the repo root)")
        return 1
    for pack in packs:
        files = sorted(f for f in pathlib.Path(pack).glob("*.md") if f.name != "README.md")
        if len(files) < 2:
            print(f"{pack}: skipped, fewer than two documents")
            continue
        titles = [title_of(f) for f in files]
        for i, f in enumerate(files):
            body = re.sub(
                re.escape(START) + r".*?" + re.escape(END) + r"\n?",
                "",
                f.read_text(),
                flags=re.S,
            ).rstrip()
            parts = []
            if i > 0:
                parts.append(f"**Previous:** [← {titles[i-1]}]({files[i-1].name})")
            if i < len(files) - 1:
                parts.append(f"**Next:** [{titles[i+1]} →]({files[i+1].name})")
            nav = "\n".join([START, "---", " · ".join(parts), END])
            f.write_text(body + "\n\n" + nav + "\n")
        print(f"{pack}: {len(files)} documents linked")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
