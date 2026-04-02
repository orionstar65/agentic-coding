---
status: pending
priority: p1
issue_id: "003"
tags: [code-review, ci, bug]
---

# CI validate-schema job references non-existent schemas/.agentic-coding-manifest.json

## Problem Statement

The `validate-schema` job in `.github/workflows/ci.yml` runs:
```
python -c "import json; json.load(open('schemas/.agentic-coding-manifest.json'))"
```
That file does not exist. The correct file is `schemas/content-schema.json`. This job fails on every PR.

## Fix

Option A: Update ci.yml to reference the correct file:
```yaml
python -c "import json; json.load(open('schemas/content-schema.json'))"
```

Option B: Create `schemas/.agentic-coding-manifest.json` with the manifest JSON Schema (it's referenced in the spec as a separate schema — see `schemas/` directory in master prompt).

Actually Option B is better — the manifest schema file should exist per the spec. Create it and update ci.yml to validate both schema files.

## Acceptance Criteria

- [ ] `schemas/.agentic-coding-manifest.json` exists with valid JSON Schema for `.agentic-coding.json` manifest format
- [ ] ci.yml validates both `schemas/content-schema.json` and `schemas/.agentic-coding-manifest.json`
- [ ] CI `validate-schema` job passes
