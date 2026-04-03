---
status: pending
priority: p2
issue_id: "020"
tags: [code-review, cli, templates, correctness]
---

# Template variables declared in spec are unused; missingkey=zero silently hides errors

## A: `{{.Stacks}}` and `{{.MonoRepo}}` are in the spec but used nowhere in templates

The master prompt lists these template variables: `{{.ProjectName}}`, `{{.Stacks}}`, `{{.Date}}`, `{{.MonoRepo}}`. The `RenderContext` struct exposes `Stacks []string` and `MonoRepo bool`. However, not a single template in `cli/templates/` uses `{{.Stacks}}` or `{{.MonoRepo}}`.

Consequences:
- Running `init --monorepo` produces identical output to a non-monorepo run — the flag has no visible effect in rendered files
- CLAUDE.md doesn't adapt to mention which stacks were detected; it's generic regardless of detected stacks

**Fix:** At minimum, add a `{{.MonoRepo}}` conditional in `base/CLAUDE.md.tmpl` to include monorepo-specific notes. The `{{.Stacks}}` variable could be used in a CLAUDE.md comment listing the detected stacks.

---

## B: `{{.Version}}` (spec name) vs `CLIVersion` (struct field name) — silent empty string

`cli/renderer/renderer.go:17–22` — the `RenderContext` struct has `CLIVersion string`, not `Version string`. The spec lists `{{.Version}}` as the template variable name. Any template that references `{{.Version}}` silently renders as empty string (`missingkey=zero` is the default) instead of showing the CLI version.

Check: `install-hooks.sh.tmpl` and TypeScript's `install-hooks.js.tmpl` use `{{.CLIVersion}}` which is correct for the current struct. But the spec-specified variable name is `{{.Version}}` — meaning if someone authors a new template following the spec, they'll get silent empties.

**Fix:** Either rename the struct field to `Version` (and update all template usages from `.CLIVersion` to `.Version`), or add a `Version` alias. Also set `missingkey=error` on the template engine so future mismatches fail loudly.

---

## C: `text/template` `missingkey=zero` hides field reference errors

`cli/renderer/renderer.go:58–70` — `template.New("").Parse(content)` uses default `missingkey=zero`. Any template referencing a non-existent struct field silently renders as `<no value>`. This makes template authoring errors invisible at render time.

**Fix:** Parse templates with `.Option("missingkey=error")` so field mismatches cause render errors rather than silent empty values.

## Acceptance Criteria

- [ ] `{{.MonoRepo}}` is used in at least one template (e.g., `base/CLAUDE.md.tmpl`) to produce different output for monorepo vs single-repo
- [ ] `{{.Version}}` is available as a template variable (either by renaming struct field or adding alias)
- [ ] Template renderer uses `missingkey=error` and returns an error for unknown fields
- [ ] All existing templates pass rendering with `missingkey=error`
