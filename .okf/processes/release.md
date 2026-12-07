---
type: Playbook
title: "Releasing"
description: "Steps to publish a bote version from main."
tags: [process, release]
generated: { by: claude-code/claude-opus-5-5, at: 2026-12-01T01:30:00Z }
stale_after: 2027-03-01
sources:
  - id: release-yml
    resource: https://github.com/ownlabs-dev/bote/blob/main/.github/workflows/release.yml
    title: "release workflow"
---

# Steps

1. `main` holds what should ship and its checks are green.
2. `gh workflow run release.yml --ref main`.
3. Apps update with `go get github.com/ownlabs-dev/bote@vX.Y.Z`.

If the release job fails after the tag was pushed, use "Re-run failed
jobs".[^release-yml] Background: [release from main](/decisions/release-from-main.md).

[^release-yml]: release workflow
