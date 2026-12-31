---
name: release
description: How releases, versions and the release notes of this repository work. Use when the user asks to release, tag or raise the version, asks about the release pull request or CHANGELOG.md, or when a change is missing from the release notes or should be left out.
---

# Release

[tagpr](https://github.com/Songmu/tagpr) keeps a release pull request open that collects the changes to `main`. Merging it creates the tag and the GitHub release. Merge it only when the user asks for it.

- **Version**: the last number goes up by default. To raise the middle number, add the `tagpr:minor` label to the release pull request
- **Release notes**: they are made from the pull requests, and tagpr writes `CHANGELOG.md`. Do not edit it by hand
- **Left out of the notes**: pull requests with a label listed in `.github/release.yml`. `.github/workflows/label.yml` adds these labels to the ones that change only documents or CI
- **If the release pull request does not appear**: check the `tagpr` workflow, and that "Allow GitHub Actions to create and approve pull requests" is on under Settings > Actions > General

The settings are in `.tagpr`.
