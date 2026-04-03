---
status: pending
priority: p1
issue_id: "015"
tags: [code-review, templates, correctness]
---

# first-run.sh outputs plain text instead of required JSON for additionalContext

## Problem Statement

`cli/templates/base/first-run.sh.tmpl` outputs its briefing as a HEREDOC string starting with `additionalContext:`. Claude Code's SessionStart hook protocol expects a **JSON object**: `{"additionalContext": "..."}`. The current plain-text output will not be parsed as structured session context — the briefing will either be ignored entirely or treated as unstructured stdout.

This means the zero-cost first-run briefing feature does not work at all.

## Findings

The current output format in the template:
```bash
cat << 'EOF'
additionalContext: |
  You are starting your first session...
EOF
```

The correct format required by Claude Code hook protocol:
```bash
echo '{"additionalContext": "You are starting your first session..."}'
```

For multi-line content, use JSON encoding:
```bash
python3 -c "import json; print(json.dumps({'additionalContext': open('.claude/first-run-briefing.md').read()}))"
```
or a jq-based approach if jq is available.

## Fix

1. Change the output format to emit valid JSON
2. Consider reading briefing content from the rendered `.claude/first-run-briefing.md` file rather than duplicating it inline in the script (see todo 022 — first-run-briefing.md is currently orphaned)

## Acceptance Criteria

- [ ] `first-run.sh` outputs a valid JSON object `{"additionalContext": "..."}` to stdout
- [ ] Running the script via `claude --session-start first-run.sh` injects the briefing into the Claude Code session
- [ ] Subsequent runs (`.claude/.initialized` exists) exit 0 with no output
