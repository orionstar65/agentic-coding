# GitHub → Bitbucket Migration Plan

**Date:** 2026-04-15  
**Decision:** Company policy requires this tool to move from `pryonai/agentic-coding` (GitHub) to `pryoninc/agentic-coding` (Bitbucket).  
**New repo:** `git@bitbucket.org:pryoninc/agentic-coding.git`  
**Status:** In progress — git remote updated, no further commits to GitHub.

## Tracking

| Bead | Phase | Status |
|------|-------|--------|
| agentic-coding-509 | Phase 1 — Go module + URL renames | open |
| agentic-coding-qui | Phase 2 — Bitbucket Pipelines CI | open |
| agentic-coding-5lp | Phase 3 — Documentation hosting | blocked by Phase 2 |
| agentic-coding-qos | Phase 4 — Binary distribution | blocked by Phase 2 |
| agentic-coding-ciy | Phase 5 — Disable and document | blocked by Phase 2 |

## Assessment Summary

Full feature-by-feature analysis was done before this plan was written. See the session notes for the complete table. Summary verdicts:

| Component | Verdict |
|-----------|---------|
| CI pipeline | Port → Bitbucket Pipelines |
| Documentation hosting | Port → Cloudflare Pages |
| Go module path | Port → bitbucket.org/pryoninc |
| PR template | Port → single PULL_REQUEST_TEMPLATE.md |
| install.sh | Port → update paths + Bitbucket Downloads fallback |
| Stale content check | Port → Bitbucket Pipelines schedule + BB API |
| Binary builds + distribution | Partial → GoReleaser build + Bitbucket Downloads upload |
| mkdocs.yml URLs/branding | Port → URL substitution |
| Content markdown references | Port → text substitution |
| CODEOWNERS | Disable → Bitbucket UI + documented in CONTRIBUTING |
| GitHub Issue Templates | Disable → plain markdown in docs/contributing/templates/ |
| Homebrew tap | Disable → already disabled; remains disabled |
| Multiple PR templates | Disable → merged into single template |

## What We Lose

- GoReleaser's polished GitHub Releases UI (semver display, changelog, direct download links)
- CODEOWNERS as a version-controlled, enforced policy (moves to Bitbucket UI default reviewers)
- Structured YAML issue templates with required-field validation
- Multiple PR templates (Bitbucket only supports one)

## What We Keep

- Full CI validation pipeline (all scripts are platform-agnostic Python/bash)
- Documentation site (hosting provider changes, MkDocs stack stays)
- Binary distribution (Bitbucket Downloads adequate for internal use)
- `go install` as primary install method (the cleanest path, unaffected)
- GoReleaser for cross-platform builds (build step is platform-agnostic)
- The entire Go CLI, templates, and community content

---

## Phase 1: Go Module + URL Renames (no-brainer, low risk)

**Scope:** Pure renaming — no logic changes.

### 1a. Go module path

Rename `github.com/pryonai/agentic-coding/cli` → `bitbucket.org/pryoninc/agentic-coding/cli` in:
- `cli/go.mod` (module declaration)
- `cli/cmd/init.go` (imports for detector, renderer)
- `cli/cmd/upgrade.go` (import for renderer)
- `cli/cmd/agentic-coding/main.go` (import for cmd)
- `install.sh` (GOPRIVATE, GONOSUMCHECK, GONOSUMDB, GO_MODULE)
- `README.md` (go install snippet)

### 1b. mkdocs.yml

- `site_url`: update to Cloudflare/Netlify URL (placeholder until Phase 3 sets the real URL)
- `repo_url`: `https://bitbucket.org/pryoninc/agentic-coding`
- `repo_name`: `pryoninc/agentic-coding`
- Social icon: replace GitHub icon with Bitbucket icon

### 1c. .goreleaser.yml

- `release.github.owner`: `pryoninc`
- `release.github.name`: `agentic-coding`
- (Full release block will be replaced in Phase 4; for now just update org name)

### 1d. PR template consolidation

- Merge `.github/PULL_REQUEST_TEMPLATE/tip.md` and `guide.md` into `PULL_REQUEST_TEMPLATE.md` at repo root
- Delete `.github/PULL_REQUEST_TEMPLATE/` directory

### 1e. Remove CODEOWNERS

- Delete `.github/CODEOWNERS`
- Update `CONTRIBUTING.md` to describe the two-speed review model in prose and note that Bitbucket default reviewers are configured in repo settings

### 1f. Prose reference updates

Files with github.com/pryonai prose references: README.md, CONTRIBUTING.md, docs/cli-reference.md, docs/getting-started.md, docs/index.md, and a handful of community files. Update all to bitbucket.org/pryoninc.

### Verification

```bash
go build ./...          # from cli/
go test ./...           # from cli/
grep -r "github.com/pryonai" . --include="*.go" --include="*.mod"  # should return nothing
```

---

## Phase 2: Bitbucket Pipelines CI

**Scope:** Replace `.github/workflows/ci.yml` and `freshness.yml` with `bitbucket-pipelines.yml`.

### Key differences from GitHub Actions

| GitHub Actions | Bitbucket Pipelines |
|----------------|---------------------|
| `.github/workflows/*.yml` | `bitbucket-pipelines.yml` (repo root, single file) |
| `actions/checkout@v4` | Not needed — repo auto-cloned |
| `actions/setup-python@v5` | `image: python:3.11` |
| `actions/setup-go@v5` | `image: golang:1.21` |
| `DavidAnson/markdownlint-cli2-action` | `npm install -g markdownlint-cli2 && markdownlint-cli2` |
| `actions/github-script` | `curl` to Bitbucket REST API |
| `GITHUB_TOKEN` (auto) | `BITBUCKET_TOKEN` (repo variable) |
| `GITHUB_OUTPUT` | Write to stdout / use `BITBUCKET_*` env vars |
| Separate workflow files | Sections within single `bitbucket-pipelines.yml` |

### Pipeline structure

```
bitbucket-pipelines.yml
  pipelines:
    pull-requests:        # runs on every PR (replaces ci.yml on pull_request)
      '**':
        - parallel:
            - validate-frontmatter
            - validate-content
            - lint-markdown
            - check-links
            - build-cli
    branches:
      main:               # runs on push to main (triggers docs deploy)
        - step: (mkdocs build — artifact for Cloudflare Pages)
    custom:
      freshness-check:    # weekly stale content scan (replaces freshness.yml)
        - step: ...
    tags:
      'v*':               # binary release build (replaces release.yml)
        - step: ...
  definitions:
    caches:
      pip: ...
      go: ...
```

### Freshness issue creation

Replace `actions/github-script` with:
```bash
curl -X POST \
  -u "${BITBUCKET_USER}:${BITBUCKET_TOKEN}" \
  "https://api.bitbucket.org/2.0/repositories/pryoninc/agentic-coding/issues" \
  -H "Content-Type: application/json" \
  -d "{\"title\": \"Stale content review\", \"content\": {\"raw\": \"${STALE_LIST}\"}}"
```

Requires: Bitbucket Issues enabled on repo, `BITBUCKET_USER` + `BITBUCKET_TOKEN` repository variables.

---

## Phase 3: Documentation Hosting (deferred)

**Current decision:** Use Bitbucket directly for reading docs. The repo is already
access-controlled by Bitbucket permissions and markdown renders natively in the
Bitbucket web UI. No additional hosting infrastructure needed right now.

**Why Cloudflare Pages is deferred (not abandoned):**
Cloudflare Pages on its own is public. Restricting a deployed site to internal
users requires **Cloudflare Access** (Zero Trust) in front of it — this integrates
with SSO providers (Okta, Azure AD, Google Workspace) and is free up to 50 users,
but adds auth configuration overhead not currently justified.

Netlify was also considered but its per-user access control requires the Enterprise
tier; single-password protection (Pro plan) is not appropriate for internal docs.

**When to revisit:** When MkDocs navigation, tag browsing, and full-text search
become valuable enough to warrant the setup — likely once community content grows
and engineers want to browse by stack/tag rather than navigating the repo tree.

### Cloudflare Pages setup (when ready)

1. Create a Cloudflare Pages project, connect to Bitbucket repo
2. Build command: `pip install -r requirements.txt && mkdocs build`
3. Output directory: `site` / Branch: `main`
4. **Before going live:** add a Cloudflare Access policy restricting to company
   email domain or SSO provider
5. Update `mkdocs.yml` `site_url` to the assigned Pages domain
6. Re-enable the commented-out step in `bitbucket-pipelines.yml`

---

## Phase 4: Binary Distribution (Bitbucket Downloads)

**Scope:** Replace GoReleaser GitHub Releases with GoReleaser build + Bitbucket Downloads upload.

### .goreleaser.yml changes

Remove:
```yaml
release:
  github:
    owner: pryoninc
    name: agentic-coding
brews: ...
```

Keep: `builds:`, `archives:`, `checksum:`, `changelog:` — these are platform-agnostic.

Add `release: skip: true` or use `goreleaser build --clean` (build-only mode, no publish).

### Bitbucket Downloads upload step

```bash
for f in dist/*.tar.gz dist/checksums.txt; do
  curl -X POST \
    -u "${BITBUCKET_USER}:${BITBUCKET_TOKEN}" \
    "https://api.bitbucket.org/2.0/repositories/pryoninc/agentic-coding/downloads" \
    -F "files=@${f}"
done
```

### install.sh fallback update

Replace the `install_via_gh` function with `install_via_bb_downloads`:
```bash
# Fetch latest tag from Bitbucket API, construct download URL, curl download
BB_API="https://api.bitbucket.org/2.0/repositories/pryoninc/agentic-coding"
# Downloads are public for internal users with Bitbucket access
```

### Required repository variables

- `BITBUCKET_USER` — service account username
- `BITBUCKET_TOKEN` — app password with `repository:write` scope

---

## Phase 5: Disable and Document

**Scope:** Clean up GitHub artifacts, convert issue templates.

### Issue templates → markdown files

Convert to copy-paste templates:
- `docs/contributing/templates/bug-report.md`
- `docs/contributing/templates/promotion-proposal.md`
- `docs/contributing/templates/new-stack-request.md`

Update CONTRIBUTING.md: where to file each type (Jira project or Bitbucket issues + which template to copy).

Delete: `.github/ISSUE_TEMPLATE/`

### Clean up .github/

After Phases 1-4 complete:
- `workflows/` → empty (all workflows deleted)
- `ISSUE_TEMPLATE/` → deleted (Phase 5)
- `PULL_REQUEST_TEMPLATE/` → deleted (Phase 1)
- `CODEOWNERS` → deleted (Phase 1)
- Consider removing `.github/` entirely

---

## Risks and Mitigations

| Risk | Likelihood | Mitigation |
|------|-----------|------------|
| `go install bitbucket.org/...` requires SSH auth setup | Medium | Document in README; same requirement exists for GitHub private repos |
| Bitbucket Issues API not enabled on repo | Low | Enable in repo settings before Phase 2 |
| Cloudflare Pages Bitbucket OAuth requires admin | Low | Coordinate with IT/DevOps for one-time setup |
| GoReleaser `dist/` path differences | Low | Test with `goreleaser build --clean --snapshot` before tag push |
| git-revision-date-localized plugin requires full git history | Low | Bitbucket Pipelines fetch-depth configurable — set to 0 |
