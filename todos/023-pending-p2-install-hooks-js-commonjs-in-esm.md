---
status: pending
priority: p2
issue_id: "023"
tags: [code-review, templates, typescript, correctness]
---

# typescript/install-hooks.js.tmpl uses CommonJS require() in ESM-targeted script

## Problem Statement

`cli/templates/typescript/install-hooks.js.tmpl` is a Node.js script scaffolded for TypeScript (ESM) projects. The script itself uses `require('fs')` and `require('child_process')` — CommonJS module syntax. If the target project has `"type": "module"` in `package.json` (standard for modern TypeScript projects), running this script with Node will fail:

```
Error [ERR_REQUIRE_ESM]: require() of ES Module
```

This is especially ironic for a TypeScript-focused template: the TypeScript `CLAUDE.md.partial.tmpl` rules explicitly say "Use ESM import/export only, never require()." The hook installer itself violates the rule it enforces.

## Fix

**Option A (recommended):** Convert the script to use ESM syntax and save with `.mjs` extension, or keep `.js` but add a shebang that forces CJS:
```bash
#!/usr/bin/env node
```
The shebang-based approach works regardless of package.json `"type"` because `#!/usr/bin/env node` runs the file as a standalone script, and Node determines the module type from the extension (`.js` in CJS context or `"type"` in package.json). The safest fix is to rename the output file to `install-hooks.cjs` which always uses CommonJS regardless of `package.json`.

**Option B:** Rewrite using ESM imports and save as `.mjs`:
```js
import { execSync } from 'child_process';
import { readFileSync, writeFileSync, existsSync } from 'fs';
```

**Option C:** Convert the TypeScript hook installer to a shell script (like the base and other stacks). The shell script approach is more portable and doesn't depend on Node's module system.

## Acceptance Criteria

- [ ] `install-hooks.js` (or `.cjs`/`.mjs`) runs correctly on TypeScript projects with `"type": "module"` in package.json
- [ ] The template's own code does not violate the ESM rules it is meant to enforce
