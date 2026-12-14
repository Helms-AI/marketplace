---
name: swift-testing
description: Test Swift code. Use when writing or fixing unit tests, SwiftUI snapshot or structure tests, parameterised tests per theme, test doubles, or when measuring and raising Swift code coverage.
---

# Swift testing

## Pick the test type

| What to check | Use |
|---|---|
| Logic, models, adapters | Swift Testing: `@Test`, `#expect`, `#require` |
| The same check for many inputs | A parameterised test: `@Test(arguments:)` |
| How a view looks in each theme | `swift-snapshot-testing`, one image per theme and size |
| A view's structure or a control's action | ViewInspector, or test the model the view reads |
| A package's public API did not break | `swift package diagnose-api-breaking-changes <last tag>` |

Adding a test library is adding a dependency. Ask the user first.

## Write good tests

1. Name the behaviour, not the function: "refuses a stale approval".
2. Cover the normal case, the edges and the failures.
3. Inject every dependency. A test never uses the network, a real account or the user's files. Write only to a temporary folder and remove it.
4. Keep snapshot tests deterministic: fixed size, fixed locale, fixed data, animations off.
5. Record new snapshots on purpose and review the images before committing them.

## Coverage

```bash
swift test --enable-code-coverage
```

Read the report with `xcrun llvm-cov report` against the test binary and the `default.profdata` file under `.build`. Report line, function and branch (region) figures separately. Swift has no separate statement metric: say so; do not count it as passing. Do not exclude production files to reach a threshold.
