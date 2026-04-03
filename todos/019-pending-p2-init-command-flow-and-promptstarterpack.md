---
status: pending
priority: p2
issue_id: "019"
tags: [code-review, cli, spec-compliance, ux]
---

# init command has four flow and UX gaps vs. spec

## A: Flow order wrong — cursor check before existing-setup check

Master prompt spec order: detect → cursor check → existing setup check → render → write.
Current code (`cli/cmd/init.go:65–94`): existing setup check runs FIRST, then cursor check. The cursor check also fires even when the function is about to return due to an existing manifest — printing an irrelevant warning before the early exit.

**Fix:** Move the cursor `.cursorrules` check (lines 89–94) to before the `flagDryRun` / existing setup check block.

---

## B: `promptStarterPack` does not prompt — always prints commands

The master prompt requires: "Print: 'Install the Pryon agentic coding starter pack? (requires claude-shared marketplace) [y/N]'. If yes, print the two commands to run." The current implementation always prints the commands with no prompting (`cli/cmd/init.go:317–323`).

**Fix (Option A — full implementation):** Read stdin with `bufio.NewScanner(os.Stdin)`. If user enters `y`/`Y`, print the two commands. If `n`/`N` or empty, skip. On non-interactive stdin (pipe), skip the prompt.

**Fix (Option B — simpler):** Change the text to "To install the Pryon agentic coding starter pack, run:" with no `[y/N]` prompt. This is what the current implementation does de-facto but without the misleading implication of interactivity. Given the CLI is typically used interactively, Option A is preferred.

---

## C: `printNextSteps` called before `promptStarterPack` (reversed from spec)

Spec: manifest → starter pack offer → print next steps.
Current: `printNextSteps()` then `promptStarterPack()` (`cli/cmd/init.go:152–155`).

**Fix:** Swap the call order.

---

## D: `buildOperations` accepts `targetDir` but ignores it entirely

`cli/cmd/init.go:183–193` has `_ = targetDir` — a dead parameter. If the function never needs it, remove the parameter from the signature. If it's reserved for future use, a comment should say so. As-is, it's a confusing placeholder.

**Fix:** Either remove the `targetDir` parameter or add a comment explaining the intent.

## Acceptance Criteria

- [ ] Cursor check runs before existing-setup check in the init flow
- [ ] `promptStarterPack` either reads `y/N` from stdin or is reworked to not imply interactivity
- [ ] `printNextSteps` is called after `promptStarterPack`
- [ ] `targetDir` parameter is either removed or documented
