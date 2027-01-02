---
name: adr
description: Read and write the ADRs (design decision records) of this repository. Use before changing how something is designed, such as the public API, the conversion, the bridge, the linters or how tests are organized, and when a change makes or replaces a decision. Also use when the user mentions ADR, 設計判断, or asks why something is the way it is.
---

# Read and write ADRs

## Before changing a design

Find the related rows in `docs/adr/README.md` and read those ADRs. Skip the ones marked as replaced, unless you need the history. If the change goes against a decision that still holds, tell the user before making it.

## Writing one

Write an ADR when the change makes a decision that someone could later question or undo by mistake. A bug fix or a change that follows an existing decision needs none.

1. Create `docs/adr/<time>-<name>.md`. Get the time with `TZ=Asia/Tokyo date +%Y%m%d%H%M%S`, and keep the name short, in lowercase with hyphens
2. Start with the decision as the title, then the line `YYYY-MM-DD / Accepted`, then these sections:
   - `## Background`: the problem, with numbers if you measured any
   - `## Decision`: what we do, and why
   - `## Alternatives considered`: only if there were any, with the reason each was not chosen
   - `## Results`: what follows from it, including what gets worse
3. Add a row at the end of the table in `docs/adr/README.md`

## Replacing one

Write a new ADR and leave the body of the old one as it is: `dev/adr.sh` fails in CI when anything but line 3 of an existing ADR changes, or when one is removed or renamed. In the old one, change `Accepted` to `Replaced by [name](file)`. In `docs/adr/README.md`, add `(replaced by [name](file))` to its row.
