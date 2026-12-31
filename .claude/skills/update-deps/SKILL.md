---
name: update-deps
description: Update or add a dependency, tool or GitHub Action in this repository. Use when changing a version in package.json, go.mod, a workflow or a script in dev/, when verify-lockfile fails in CI, and when reviewing a pull request from Dependabot.
---

# Update dependencies

Use only versions that were released at least 7 days ago. Dependabot waits on its own, and so does npm 11.10 or later (`dev/.npmrc`). An older npm ignores the setting, so check `npm --version` first. For everything else, check the release date yourself.

## Tools pinned in files

Dependabot does not see the versions written in these files:

- `dev/convert/setup.sh` and `dev/convert/porffor/zig.go`: the conversion
- `dev/lint.sh` and `dev/.custom-gcl.yml`: golangci-lint, whose version must be the same in both, and go-rinlint
- `dev/e2e/gomu.sh`: gomu

After updating anything that the conversion uses, rebuild the generated code.

## GitHub Actions

Write tags in `uses:`. `.github/workflows/actions.lock` pins them to commits. After adding or changing one, update the lock with [gh actions-lock](https://github.com/github/gh-actions-lock), and commit both. Dependabot updates the lock in its own pull requests.

    gh extension install github/gh-actions-lock
    gh actions-lock
