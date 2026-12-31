---
name: pr
description: Create or update a pull request in this repository, including the reviews before opening it and how to write its body. Use every time you create a pull request, and every time you push to one or edit its body. Also use when the user asks to fix or shorten a PR body, PR本文, or PRの説明.
---

# Create or update a pull request

## Before opening

1. Run the check skill
2. Run the code-review skill once and fix what it finds
3. Run the simplify skill once

Do these once, before opening. For later pushes, run only the check skill.

## Body

Write in English and fill in the headings of `.github/pull_request_template.md`. Remove its comments.

### Summary

Say what changed and why in one or two sentences. Leave out lists of files and details that the diff shows. If there is an issue or an ADR, link to it instead of repeating it.

### Verification

Leave out what CI already checks, such as `dev/lint.sh`, builds and tests. `.github/workflows/ci.yml` shows what it runs.

Write only:

- What you checked by other means, such as operating the page by hand, and the result
- What remains unchecked, starting with "Not checked:"

If neither applies, write "Covered by CI."

### Screenshots

Keep this section only if the pull request changes what a page shows. Otherwise remove it, including Before and After.

## When updating

After each push, read the current body and compare it with the whole diff from the base branch.

- Rewrite the parts that are no longer true, so that the body describes the pull request as it is now. Do not add a history of the pushes
- Keep what the user wrote or added, such as screenshots and links
- If the body is still correct, leave it as it is
- Update the title too if it no longer matches
