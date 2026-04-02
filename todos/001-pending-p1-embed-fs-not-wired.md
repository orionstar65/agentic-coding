---
status: pending
priority: p1
issue_id: "001"
tags: [code-review, cli, architecture]
---

# CLI ships hardcoded template strings instead of embedded templates/

## Problem Statement

The spec requires the CLI to embed templates at compile time using `embed.FS`. The `templates/` directory has the authoritative `.tmpl` source files, but the CLI never uses them. All templates are inline Go string constants in `cli/cmd/init.go`. Changes to `templates/` have zero effect on the built binary.

## Findings

- `cli/cmd/init.go` line 259 has an explicit comment: *"in production these would be loaded from embed.FS. Keeping them inline here for compilation simplicity"*
- `Renderer.TemplateFS` field is typed `fs.FS` and is wired up, but `init.go` line 93 passes `fs.FS(nil)` (a nil FS)
- No `//go:embed` directive exists anywhere in the codebase
- The `templates/` directory (with 15 `.tmpl` files) is completely decoupled from the binary

## Impact

- The `templates/` directory is documentation, not code — no user benefit
- Stack-specific templates (`templates/typescript/rules.md.tmpl`, etc.) are completely ignored at runtime
- The architecture design (embed.FS + authoritative templates/) is not implemented

## Proposed Solutions

**Option A (Recommended): Wire embed.FS in `cli/cmd/init.go`**
1. Add `//go:embed` directives pointing at `../templates/`
2. Replace inline template string constants with reads from the embedded FS
3. Update `baseOperations()` and `stackOperations()` to load content from FS paths
4. Delete the inline string constants

Pros: Matches spec, makes templates/ authoritative, enables future template updates without code changes
Cons: Requires path restructuring (CLI needs to be at repo root or templates/ needs to be inside cli/)

**Option B: Move templates/ inside cli/**
Since `//go:embed` can only embed files within the module directory, move `templates/` to `cli/templates/` and embed from there.

Pros: Clean Go module boundary
Cons: Templates are co-located with Go source instead of at repo root

**Option C: Document the intentional deviation**
Keep inline strings, delete templates/ as a source of truth, update docs/cli-reference.md to reflect the inline approach.

Pros: No code change needed
Cons: Templates/ directory becomes confusing and misleading

**Recommended:** Option B — move `templates/` inside `cli/templates/`, add `//go:embed templates/**` to `init.go`.

## Acceptance Criteria

- [ ] `//go:embed` directive exists in cli/cmd or cli/
- [ ] `Renderer.TemplateFS` receives a non-nil embedded FS
- [ ] Changing a template in `templates/` and rebuilding the CLI produces changed output
- [ ] `go test ./...` continues to pass
- [ ] `go build ./...` produces a binary that renders templates correctly for TypeScript and Go stacks

## Technical Details

- Affected files: `cli/cmd/init.go`, `cli/renderer/renderer.go`, `templates/**`
- Go embed requires the source file to be in the same module as the embed directive
- Potential issue: `cli/go.mod` module root is `cli/`, templates/ is one level up — needs relocation
