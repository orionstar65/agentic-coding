---
status: pending
priority: p2
issue_id: "024"
tags: [code-review, ci, mkdocs, documentation]
---

# Two MkDocs gaps: docs.yml ignores requirements.txt and community not in nav

## A: `docs.yml` installs mkdocs packages directly, bypassing `requirements.txt`

`.github/workflows/docs.yml` hard-codes package names in the pip install step instead of using the `requirements.txt` at repo root. The `requirements.txt` (with `mkdocs-material>=9.5` and `mkdocs-git-revision-date-localized>=1.2`) exists but is not referenced.

This means:
- Local development uses `requirements.txt` versions; CI uses different (potentially newer/older) versions
- If versions diverge, the deployed site may render differently than local preview
- Updating `requirements.txt` does not update the deployed site until `docs.yml` is also updated

**Fix:**
```yaml
- name: Install MkDocs
  run: pip install -r requirements.txt
```

---

## B: Community content is not wired into MkDocs navigation

`mkdocs.yml` has a full `nav:` section covering all docs/ files, but there is no entry for `community/tips/`, `community/gotchas/`, `community/guides/`, `community/setups/`, or `community/resources/`. Engineers browsing the docs site cannot navigate to any community content — they would need to know the direct URL or use search.

For an org-visible repo where community content is one of the two primary deliverables, this is a significant discoverability gap.

**Fix:** Add a Community section to `mkdocs.yml nav:`:
```yaml
- Community:
  - Tips: community/tips/
  - Gotchas: community/gotchas/
  - Guides: community/guides/
  - Setups: community/setups/
  - Resources: community/resources/
```
Or use MkDocs Material's [`literate-nav`](https://oprypin.github.io/mkdocs-literate-nav/) plugin to auto-generate nav from directory structure.

Note: MkDocs requires markdown files to be under the `docs_dir` (default `docs/`). Either set `docs_dir: .` (include community in root scope) or symlink/include community under `docs/`. Check current `mkdocs.yml` `docs_dir` setting.

## Acceptance Criteria

- [ ] `docs.yml` uses `pip install -r requirements.txt` for consistent versioning
- [ ] Community content is accessible via navigation in the deployed MkDocs site
- [ ] `mkdocs build` completes without warnings about unreferenced files
