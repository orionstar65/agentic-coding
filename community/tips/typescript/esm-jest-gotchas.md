---
title: "ESM Module Resolution Issues in Jest and Vitest"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - TypeScript
content_type: tip
maturity: reviewed
description: "How Claude defaults to CommonJS patterns in ESM TypeScript projects and how to document the rule to prevent it"
---

# ESM Module Resolution Issues in Jest and Vitest

In fully ESM TypeScript projects, Claude frequently generates test code that uses CommonJS import patterns — and then neither the tests nor the test runner work correctly. This tip documents the pattern and the CLAUDE.md rule that prevents it.

## The failure pattern

You have an ESM TypeScript project. You ask Claude to write tests. Claude generates:

```typescript
// ❌ CommonJS style in an ESM project
const { myFunction } = require('./myModule');
```

Or Claude generates valid ESM syntax but the test runner fails because it's not configured for ESM:

```
SyntaxError: Cannot use import statement outside a module
```

Or Claude generates ESM imports but with incorrect resolution:

```typescript
// ❌ Missing .js extension (required in ESM)
import { myFunction } from './myModule';
```

```typescript
// ✅ ESM-correct
import { myFunction } from './myModule.js';
```

## Why it happens

Claude's training data includes far more CommonJS test examples than ESM. Without explicit instruction, Claude defaults to CommonJS patterns or omits the `.js` extension that ESM requires.

## The CLAUDE.md rule

Add this to your CLAUDE.md if your project is fully ESM:

```markdown
## TypeScript / Testing

This project uses ES modules throughout. Jest/Vitest is configured for ESM.

- Always use `import`/`export`; never use `require()`/`module.exports`
- Always include `.js` extensions in relative imports (TypeScript compiles to .js): `import { x } from './module.js'`
- Test files use the same ESM conventions as source files
- jest.config.ts uses `extensionsToTreatAsEsm: ['.ts']` and `transform: {}` (no Babel)
```

## Jest configuration for ESM TypeScript

If you need to configure Jest for ESM, this is the standard pattern:

```typescript
// jest.config.ts
import type { Config } from 'jest';

const config: Config = {
  preset: 'ts-jest/presets/default-esm',
  extensionsToTreatAsEsm: ['.ts'],
  moduleNameMapper: {
    '^(\\.{1,2}/.*)\\.js$': '$1',
  },
  transform: {
    '^.+\\.tsx?$': ['ts-jest', { useESM: true }],
  },
};

export default config;
```

## The gotcha entry version

If you prefer this in AI_GUIDELINES.md format:

```markdown
### ESM imports: always use .js extensions, never use require()

**Context:** Writing any test file or importing between TypeScript modules.

**What went wrong:** Claude generated CommonJS require() syntax in an ESM project, or omitted .js extensions on relative imports.

**Root cause:** Claude defaulted to CommonJS patterns without explicit ESM instruction.

**Rule:** Always use import/export syntax. Always include .js extensions on relative imports (`./module.js` not `./module`). Never use require() or module.exports.
```
