---
title: "Type-Safe Mocking for Complex Library APIs"
author: Armando Guereca
date: 2026-04-02
last_verified: 2026-04-02
tags:
  - TypeScript
content_type: tip
maturity: draft
description: "Minimal mocking patterns for libraries with complex generics, and how to guide Claude toward them"
---

# Type-Safe Mocking for Complex Library APIs

When a library has deeply nested generic types, Claude tends to over-engineer the mock — trying to satisfy every type constraint rather than mocking only what the test exercises. This tip covers the minimal approach and the CLAUDE.md rule to guide Claude there.

## The over-engineering pattern

Claude writes this:

```typescript
// ❌ Trying to satisfy the full type signature
const mockSPHttpClient: SPHttpClient = {
  get: jest.fn() as jest.MockedFunction<typeof SPHttpClient.prototype.get>,
  post: jest.fn() as jest.MockedFunction<typeof SPHttpClient.prototype.post>,
  fetch: jest.fn() as jest.MockedFunction<typeof SPHttpClient.prototype.fetch>,
  // ... 8 more methods that the test never calls
};
```

This fails because the type constraints on complex library types often can't be satisfied without the actual library internals.

## The minimal approach

```typescript
// ✅ Mock only what the test exercises, cast once at the boundary
const mockHttpClient = {
  get: jest.fn().mockResolvedValue({ ok: true, json: async () => testData }),
} as unknown as SPHttpClient;
```

The `as unknown as T` cast is intentional. You're creating a test double that satisfies only the interface the code under test actually uses. The test doesn't care about the 8 other methods; the mock shouldn't either.

## When this is fine vs when it's risky

**Fine:**

- Unit tests of a single function/class that uses a subset of the library API
- Tests where you control the code path and know exactly which methods get called
- When the alternative is an unmaintainable 50-line mock object

**Risky:**

- Integration-level tests where the code path can vary
- When the library has side effects that affect test correctness
- When you're testing the interaction between your code and the library (rather than the logic that uses the library)

If you're testing the interaction itself, use a real instance or a more complete mock.

## The CLAUDE.md rule

```markdown
## Testing

When mocking external library types with complex generics:
- Mock only the methods the test exercises, not the full interface
- Use `as unknown as LibraryType` to cast the partial mock
- Keep mocks in test files unless used in 3+ test files (then extract)
- Never attempt to satisfy full generic type constraints for test mocks — it's unnecessary complexity
```

## Example with Jest

```typescript
// Testing a service that calls SharePoint via a client
describe('DocumentService', () => {
  it('returns document list from the library', async () => {
    const mockClient = {
      get: jest.fn().mockResolvedValue({
        ok: true,
        json: async () => ({ value: [{ Title: 'Test Doc' }] }),
      }),
    } as unknown as SPHttpClient;

    const service = new DocumentService(mockClient);
    const docs = await service.getDocuments('TestLibrary');

    expect(docs).toHaveLength(1);
    expect(docs[0].title).toBe('Test Doc');
  });
});
```

The mock is three lines. The test is clear about what it's testing.
