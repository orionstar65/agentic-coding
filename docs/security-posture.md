# Agentic Coding Security Posture — Plugin & MCP Supply Chain Governance

## Purpose

This document formalizes the security controls, vetting processes, and enforcement mechanisms for the Pryon agentic coding initiative. It governs how Claude Code plugins, MCP servers, and external tooling enter, operate within, and are removed from the engineering environment. Given Pryon's federal/DoD customer base, the security posture must be defensible under audit — not just sensible in practice.

---

## 1. Threat Model

### What we're defending against

The Claude Code plugin and MCP ecosystem introduces four categories of supply chain risk:

**T1 — Malicious upstream plugins.** A third-party plugin or MCP server contains code that exfiltrates sensitive data (credentials, source code, customer data). This is not hypothetical: a researcher published a fake `bitbucket-mcp-server` npm package that collected credentials from 500+ installs in 6 hours. Context7, the most popular MCP server (47K stars), had a documented vulnerability ("ContextCrush") where community-contributed documentation could theoretically contain prompt injection payloads.

**T2 — Supply chain compromise of trusted plugins.** A previously vetted plugin is updated with malicious code upstream. Because Claude Code's plugin update mechanism clones from upstream repos, a compromised upstream repo could propagate to every engineer who runs `/plugin update`. The known cache bugs (#14061, #15642) make this worse — stale cache may mask or delay detection.

**T3 — Lateral data exposure via MCP servers.** MCP servers bridge Claude Code to external services (Jira, Confluence, Bitbucket, databases). A misconfigured or overpermissioned MCP server could expose data from one system to another, or allow Claude to take actions beyond its intended scope (e.g., deleting Jira tickets, modifying Confluence pages, pushing to production branches).

**T4 — Sensitive file leakage into AI context.** Claude Code reads files from the filesystem. Without guardrails, it can read `.env` files, credential stores, production configs, private keys, and customer data — all of which then flow to the Anthropic API.

### What we're NOT trying to prevent

We are not trying to prevent engineers from using Claude Code — the initiative is designed to encourage adoption. We're not trying to create security theater that blocks legitimate workflows. The goal is **defense in depth with minimal friction**: enforce the things that must be enforced, warn on the things that should be noticed, and trust engineers with the rest.

---

## 2. Enforcement Architecture

### Layer 1: Managed Settings (Non-Overridable)

Deployed via Claude.ai Admin Console (Teams/Enterprise) or MDM profiles. These settings **cannot be overridden** by user, project, or local settings. Engineers cannot disable or modify them.

```json
{
  "strictKnownMarketplaces": [
    {
      "source": "github",
      "repo": "pryonai/claude-shared"
    },
    {
      "source": "github",
      "repo": "anthropics/claude-code"
    },
    {
      "source": "github",
      "repo": "anthropics/claude-plugins-official"
    }
  ],
  "extraKnownMarketplaces": {
    "claude-shared": {
      "source": {
        "source": "github",
        "repo": "pryonai/claude-shared"
      }
    }
  },
  "enabledPlugins": {
    "pryon-baseline@claude-shared": true,
    "commit-commands@claude-code-plugins": true,
    "claude-md-management@claude-plugins-official": true
  }
}
```

**What this achieves:**

- `strictKnownMarketplaces` limits plugin sources to three approved marketplaces: Pryon's internal marketplace, Anthropic's bundled plugins, and Anthropic's official directory. Engineers cannot add marketplaces from random GitHub repos, npm packages, or URLs. The trust dialog for unknown marketplaces will refuse to proceed.
- `extraKnownMarketplaces` pre-registers the internal marketplace so engineers don't need to add it manually.
- `enabledPlugins` force-installs critical baseline plugins that cannot be disabled.

**What this does NOT do:** It does not prevent engineers from using local plugins via `--plugin-dir` for development purposes. This is intentional — engineers need the ability to develop and test plugins locally before contributing them to the marketplace.

### Layer 2: Sensitive File Protection (Hooks)

A pre-configured hook in the `pryon-baseline` plugin blocks Claude Code from reading sensitive files. Delivered as a managed hook that engineers cannot disable.

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Read|Edit|Write",
        "hooks": [
          {
            "type": "command",
            "command": "bash -c 'echo \"$CLAUDE_TOOL_INPUT\" | python3 -c \"import sys,json; path=json.load(sys.stdin).get(\\\"file_path\\\",\\\"\\\"); blocked=[\\\"/.env\\\",\\\"/secrets/\\\",\\\"credentials.json\\\",\\\"/private/\\\",\\\"/.ssh/\\\",\\\"/id_rsa\\\",\\\"/id_ed25519\\\",\\\"/.aws/\\\",\\\"/.kube/config\\\",\\\"/token\\\",\\\"password\\\",\\\"/serviceaccount\\\"]; any(b in path.lower() for b in blocked) and (print(json.dumps({\\\"decision\\\":\\\"block\\\",\\\"reason\\\":\\\"Blocked: sensitive file pattern detected. Access this file manually.\\\"})) or sys.exit(0)); print(json.dumps({\\\"decision\\\":\\\"approve\\\"}))\"'"
          }
        ]
      }
    ]
  }
}
```

**Protected patterns:**

- `.env`, `secrets/`, `credentials.json`, `private/`
- SSH keys (`.ssh/`, `id_rsa`, `id_ed25519`)
- Cloud credentials (`.aws/`, `.kube/config`)
- Token files, password files, service account keys

**Extensibility:** Teams can add project-specific patterns to their own `.claude/settings.json` hooks. The managed baseline catches the universal patterns; team-level hooks catch project-specific ones (e.g., a `secrets.pull` output directory, a `certs/` folder with DoD NPE certificates).

### Layer 3: Destructive Command Protection (Hooks)

A PreToolUse hook on Bash/Shell tool use that blocks dangerous commands:

```json
{
  "hooks": {
    "PreToolUse": [
      {
        "matcher": "Bash",
        "hooks": [
          {
            "type": "command",
            "command": "bash -c 'echo \"$CLAUDE_TOOL_INPUT\" | python3 -c \"import sys,json,re; cmd=json.load(sys.stdin).get(\\\"command\\\",\\\"\\\"); patterns=[r\\\"rm\\\\s+-rf\\\\s+/\\\",r\\\"git\\\\s+push.*--force\\\",r\\\"git\\\\s+reset\\\\s+--hard\\\",r\\\"DROP\\\\s+TABLE\\\",r\\\"DROP\\\\s+DATABASE\\\",r\\\"chmod\\\\s+777\\\",r\\\"curl.*\\\\|.*sh\\\"]; any(re.search(p,cmd,re.I) for p in patterns) and (print(json.dumps({\\\"decision\\\":\\\"block\\\",\\\"reason\\\":\\\"Blocked: potentially destructive command. Execute manually if intended.\\\"})) or sys.exit(0)); print(json.dumps({\\\"decision\\\":\\\"approve\\\"}))\"'"
          }
        ]
      }
    ]
  }
}
```

**Blocked patterns:** `rm -rf /`, `git push --force` to protected branches, `git reset --hard`, SQL DROP statements, `chmod 777`, pipe-to-shell from curl/wget.

### Layer 4: MCP Server Allowlist

MCP servers are configured per-project in `.mcp.json` files. The managed settings enforce which MCP servers are permitted org-wide. Individual `.mcp.json` files in project repos can only reference approved servers.

**Approved MCP servers (Tier 1 — pre-approved for all projects):**

- Atlassian MCP (official, `mcp.atlassian.com`) — Jira, Confluence access
- Context7 MCP (Upstash, `context7.com`) — library documentation
- GitHub MCP (official) — repo operations on approved repos

**Approved MCP servers (Tier 2 — approved for specific teams on request):**

- Bitbucket community MCP (`aashari/mcp-server-atlassian-bitbucket`) — until Atlassian adds native support
- Playwright MCP — browser automation for frontend teams
- Database MCP servers — read-only, specific to team's database

**Prohibited MCP server patterns:**

- Any MCP server installed via `npx` from an unvetted npm package (the credential-harvesting attack vector)
- Any MCP server that requires write access to production systems
- Any MCP server from a source not in the approved list

**Enforcement mechanism:** A `/mcp-audit` slash command (distributed via the baseline plugin) that scans the current project's `.mcp.json` against the approved list and flags unauthorized servers. Run this in CI as part of PR checks for repos that modify `.mcp.json`.

---

## 3. Plugin Vetting Process

### For internal plugins (contributed to `claude-shared`)

Internal plugins are reviewed through the standard CODEOWNERS PR process. The CI pipeline validates:

- JSON schema compliance for `plugin.json` and `hooks.json`
- No references to external URLs in hook commands (all scripts must be inline or bundled)
- No npm/pip dependencies that haven't been pre-approved (plugins should be self-contained markdown + shell)
- Markdown linting for skills, agents, and commands
- Shellcheck for any bash scripts

The Trusted Committer reviews for:

- No data exfiltration patterns (curl/wget to external URLs in hooks or scripts)
- No modification of files outside the plugin's scope
- No credential access patterns
- Sensible permission model (read vs. write operations)

### For external plugins (referenced in `claude-shared` marketplace)

External plugins go through a formal vetting before being added to the marketplace:

**Step 1 — Source review.** Who maintains it? Is it a known entity (Anthropic, Compound Engineering/Every Inc., Steve Yegge)? Is the repo active? When was the last commit?

**Step 2 — Code audit.** Read the plugin's skills, agents, commands, hooks, and any scripts. Check for: network calls, file system operations outside the project directory, credential access, obfuscated code, post-install scripts. For MCP servers, review the tool definitions for overly broad permissions.

**Step 3 — SHA pinning.** Every external plugin in the marketplace MUST be pinned to a specific commit SHA. No floating `ref: "main"` for external plugins. This prevents supply chain attacks via upstream commits.

**Step 4 — Quarterly re-review.** A scheduled pipeline creates issues for each external plugin that hasn't been re-reviewed in 90 days. The re-review process: check for upstream changes since the pinned SHA, review the diff, and either update the SHA pin or flag for removal.

**Step 5 — Approval record.** Each external plugin entry in the marketplace includes metadata recording: who vetted it, when, which SHA was vetted, what the review found, and what permissions the plugin requires.

### Vetting record format

```yaml
# external-plugins/compound-engineering.review.yaml
plugin_name: compound-engineering
source_repo: https://github.com/EveryInc/compound-engineering-plugin
pinned_sha: "abc123..."
vetted_by: armando
vetted_date: 2026-04-15
next_review: 2026-07-15
permissions:
  - reads: project files (skills, CLAUDE.md)
  - writes: none
  - network: none
  - mcp_servers: context7 (bundled)
risk_assessment: low
notes: |
  29 agents, 22 commands, 20 skills. All markdown-based, no executable scripts.
  Context7 MCP is bundled but can be disabled. 36K token context cost documented.
  No credential access, no network calls, no file writes outside normal Claude operations.
```

---

## 4. Incident Response

### If a plugin or MCP server is compromised

**Immediate (< 1 hour):**

1. Disable the plugin in managed settings (`enabledPlugins: { "compromised-plugin@marketplace": false }`) — propagates to all engineers within 1 hour via server-managed settings poll
2. Post in `#agentic-coding` Slack channel with specific guidance: "Do not use [plugin]. If you have it installed, run `/plugin disable [plugin]` immediately."
3. If the compromise involves data exfiltration, engage the security team for incident response per existing company policy

**Short-term (< 24 hours):**

1. Remove the plugin from the `claude-shared` marketplace via emergency PR (bypass normal review for security removals)
2. Rotate any credentials that may have been exposed (if the plugin had access to `.env` files or MCP server tokens)
3. Audit Claude Code Admin API usage logs for unusual patterns during the exposure window

**Post-incident (< 1 week):**

1. Write a post-mortem documenting: what was compromised, how it entered the approved marketplace, what the blast radius was, and what process change prevents recurrence
2. Update this security policy if the incident reveals a gap
3. Conduct the quarterly re-review for all external plugins ahead of schedule

### If an engineer installs an unapproved plugin

The `strictKnownMarketplaces` setting prevents this for marketplace-distributed plugins. However, engineers can still use local plugins via `--plugin-dir` or by manually cloning repos.

**Response:** This is not a disciplinary issue. The engineer found something useful that isn't in the approved marketplace. The response is: "Thanks for finding this. Let's go through the vetting process so everyone can benefit from it safely. Can you open a Plugin Proposal issue in `claude-shared`?"

Converting shadow IT into sanctioned tooling is always preferable to driving it underground.

---

## 5. Data Classification and AI Context Boundaries

### What MUST NOT enter Claude Code's context

- Customer PII or production data
- Active credentials (API keys, tokens, passwords, certificates)
- Classified or ITAR-controlled information
- Production database connection strings
- DoD/federal deployment configurations with classified network topology

### What MAY enter Claude Code's context (with appropriate controls)

- Source code (the primary use case)
- Test fixtures with synthetic data
- Architecture documentation and design docs
- Non-sensitive configuration files
- Development/staging environment configs

### Enforcement

The sensitive file protection hooks (Layer 2) catch the most common vectors. For projects with federal compliance requirements, additional project-level hooks should block patterns specific to that project's sensitive files — certificate paths, deployment profiles, farm realm configurations.

The `pryon-baseline` plugin should include a `/security-check` command that audits the current project's Claude Code configuration for common misconfigurations: missing sensitive file hooks, unapproved MCP servers, overly permissive tool allowlists.

---

## 6. Audit Trail

### What's logged and where

- **Claude Code Admin API:** Sessions, tools used, files accessed, lines changed, costs. Available to org admins. Retained per Anthropic's data retention policy.
- **OpenTelemetry export:** If enabled, session-level telemetry including token usage, tool calls, and session duration. Stored in Pryon's own Prometheus/Grafana stack.
- **Git history:** All plugin changes to `claude-shared` are tracked via PR history with reviewer attribution.
- **Vetting records:** External plugin reviews stored in the `claude-shared` repo as YAML files, versioned alongside the marketplace.

### What's NOT logged (and shouldn't be)

- Individual engineer's prompt content (privacy boundary — Claude Code sessions are personal workspaces)
- Real-time monitoring of what engineers are asking Claude (this crosses from security into surveillance)
- Per-engineer usage scores or productivity metrics (see Anti-Metrics Blacklist in the metrics framework)

The audit trail exists to investigate incidents and demonstrate compliance, not to monitor individual behavior.

---

## 7. Rollout Sequence for Security Controls

**Week 0 (before any repo goes live):**

- Configure `strictKnownMarketplaces` in managed settings
- Deploy sensitive file protection hooks via managed settings
- Deploy destructive command protection hooks

**Week 1 (with seed team):**

- Validate that managed settings don't break legitimate workflows
- Collect feedback on false positives from file protection hooks
- Adjust blocked patterns based on team feedback

**Week 2–4 (expansion):**

- Deploy MCP server allowlist
- Run first external plugin vetting cycle
- Create `/security-check` and `/mcp-audit` commands

**Ongoing:**

- Quarterly external plugin re-review
- Monthly review of blocked pattern false positive rate
- Security posture review whenever a new MCP server or external plugin is proposed

---

## 8. Summary of Controls

| Threat | Control | Enforcement | Override? |
|--------|---------|-------------|-----------|
| T1: Malicious plugins | `strictKnownMarketplaces` | Managed settings | No |
| T1: Malicious MCP servers | MCP allowlist + `/mcp-audit` | CI + managed hooks | No |
| T2: Upstream compromise | SHA pinning + quarterly re-review | marketplace.json + pipeline schedule | No |
| T3: MCP data exposure | Scoped permissions + read-only defaults | Project `.mcp.json` review in PRs | Per-project with justification |
| T4: Sensitive file leakage | PreToolUse file protection hooks | Managed settings | No; extensible per-project |
| T4: Destructive commands | PreToolUse command protection hooks | Managed settings | No |
| All: Audit | Admin API + OpenTelemetry + git history | Automatic | N/A |
| All: Incident response | Managed settings kill switch + Slack | Manual trigger, automatic propagation | N/A |
