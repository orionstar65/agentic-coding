# Graduation Criteria

Community content in this repo has a lifecycle. Content starts as `draft`, earns its way to `proven`, and can graduate to `pryoninc/claude-shared` when it's been validated across multiple teams.

---

## Maturity labels

| Label | Meaning |
|-------|---------|
| `draft` | New contribution. Not yet reviewed. May have gaps or errors. |
| `reviewed` | Reviewed by a trusted committer. Factually accurate and useful as written. |
| `proven` | Used by 3+ people on 3+ distinct repos, all confirmed it worked. |
| `graduated` | Promoted to `claude-shared`. This entry is archived; see the new home. |
| `archived` | No longer accurate or maintained. Kept for historical context. |

All new contributions start as `draft`. CI validates that the `maturity` field is present and set to one of these values.

---

## Moving from draft → reviewed

A trusted committer reviews the content and confirms:

- Factually accurate (they tested it or have direct knowledge)
- Complete enough to act on
- Follows the correct format for its content type
- Frontmatter is valid

The reviewer updates the `maturity` field to `reviewed` in the same PR or a follow-up.

---

## Moving from reviewed → proven

The contributor (or anyone who's used it) opens a PR updating:

- `maturity: proven`
- `last_verified` to the current date
- A note in the file's "Evidence" section (or a comment in the PR) listing the 3+ repos/people where it was validated

No formal proposal needed for this step — a PR with the evidence is sufficient.

---

## Moving from proven → graduated (to claude-shared)

This requires a promotion proposal. Open one at `.github/ISSUE_TEMPLATE/promotion-proposal.yml`.

The proposal requires:

- Evidence of value (3+ repos, 2+ people)
- A champion willing to maintain the content in `claude-shared` with a 30-day warranty
- A test plan for validating it works as a plugin

Trusted committers review the proposal and vote. Two approvals proceed to graduation. A trusted committer is a core contributor with merge rights; the current list is maintained by the repo maintainers.

Graduated content:

- Gets a `claude-shared` entry authored by the champion
- Has its `maturity` updated to `graduated` in this repo
- Includes a forwarding notice pointing to the new location

---

## The sandbox → graduated model

Inspired by the CNCF project maturity model, which demonstrated that making progression criteria explicit increases both the quality of contributions and the rate at which good contributions advance.

The key design choice: `draft` is a first-class maturity level, not a failure state. All contributions start there. The goal is to lower the barrier to entry (just write it, CI validates the format) while maintaining quality signals (maturity label tells readers what level of validation exists).

---

## For trusted committers

The review queue is any PR that doesn't auto-merge (i.e., anything that isn't a tip or gotcha with passing CI). Target turnaround: 4 hours during business hours.

For template contributions: 2 trusted committer approvals required. Test on a real repo before approving.

For guide contributions: 1 approval. Read end-to-end. If you couldn't follow it, the guide needs work.
