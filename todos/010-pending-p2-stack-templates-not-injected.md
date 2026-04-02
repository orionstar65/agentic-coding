---
status: pending
priority: p2
issue_id: "010"
tags: [code-review, cli, templates, architecture]
---

# Stack-specific template content is never injected — all stacks get identical output

## Problem Statement

`cli/cmd/init.go` has `stackOperations()` returning nil (permanent stub). Stack-specific rules and gotchas in `templates/typescript/rules.md.tmpl`, `templates/go/rules.md.tmpl`, etc. are never merged into the output `CLAUDE.md` or `AI_GUIDELINES.md`. A TypeScript repo and a Go repo get identical, stack-agnostic files.

## Findings

```go
// cli/cmd/init.go lines 213-215:
func stackOperations(s detector.Stack) []renderer.FileOperation {
    return nil // stack partials are injected into base templates via template rendering
}
```

The comment says "injected via template rendering" but the template `{{/* STACK_SPECIFIC_RULES */}}` is a Go template *comment* — it produces no output. The `RenderContext.Stacks []string` field exists and could be ranged over, but no template actually uses it.

## Proposed Solution

**Option A: Range over stacks in templates (preferred)**
Update `CLAUDE.md.tmpl` to render stack-specific content:
```
{{range .Stacks}}
{{/* load and include templates/{stack}/rules.md.tmpl */}}
{{end}}
```
This requires reading from embed.FS (todo 001 must be resolved first).

**Option B: Use stackOperations to append partial files**
Implement `stackOperations` to return `OpInject` operations that append the content of stack-specific templates to the relevant files. This is simpler to implement independently of embed.FS.

## Acceptance Criteria

- [ ] Running `agentic-coding init` in a TypeScript repo produces a `CLAUDE.md` with TypeScript-specific rules
- [ ] Running `agentic-coding init` in a Go repo produces a `CLAUDE.md` with Go-specific rules
- [ ] Running `agentic-coding init` in a polyglot (TS + Python) repo includes rules for both stacks
- [ ] Test verifies stack-specific content is present in rendered output
