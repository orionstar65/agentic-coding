---
status: pending
priority: p2
issue_id: "021"
tags: [code-review, templates, correctness]
---

# install-hooks.sh.tmpl silently skips if settings.json exists; has naming mismatch

## A: Not idempotent when `.claude/settings.json` already exists

`cli/templates/base/install-hooks.sh.tmpl` — the `allowedTools` and `SessionStart` hook installation are wrapped in a block that only runs if `settings.json` does not already exist. For engineers who already use Claude Code and have an existing `settings.json`, running `install-hooks.sh` silently does nothing for the hook/allowedTools setup.

This is a real failure mode for an org-wide rollout: the engineers who most need `allowedTools` configured (because they already use Claude Code) are the ones whose settings are silently skipped.

**Fix:** Instead of skipping, merge the new settings into the existing file. Use `jq` if available, or write a small Python snippet that reads, merges, and writes JSON:

```bash
if [ -f ".claude/settings.json" ]; then
    # Merge allowedTools and hooks into existing settings
    python3 -c "
import json, sys
with open('.claude/settings.json') as f:
    s = json.load(f)
s.setdefault('allowedTools', [])
# merge without duplicates
for tool in $ALLOWED_TOOLS_LIST:
    if tool not in s['allowedTools']:
        s['allowedTools'].append(tool)
s['hooks'] = {'SessionStart': [{'type': 'command', 'command': './first-run.sh'}]}
with open('.claude/settings.json', 'w') as f:
    json.dump(s, f, indent=2)
"
fi
```

Provide a fallback for repos without Python 3.

---

## B: Template uses `{{.CLIVersion}}` — verify it matches RenderContext field name

Templates use `{{.CLIVersion}}` in header comments (e.g., `# Installed by agentic-coding v{{.CLIVersion}}`). The `RenderContext` struct field is `CLIVersion`. This is currently consistent — but see todo 020 for the spec vs. struct field naming issue. When that is resolved, ensure install-hooks.sh.tmpl is updated accordingly.

## Acceptance Criteria

- [ ] `install-hooks.sh` merges `allowedTools` and `hooks` into existing `settings.json` rather than skipping
- [ ] Idempotent: running `install-hooks.sh` twice on a repo produces the same settings.json
- [ ] Template variable naming is consistent with the resolved field name from todo 020
