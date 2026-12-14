---
id: swift-testing
description: "Swift tests: Swift Testing, snapshot tests per theme and coverage"
mode: glob
paths:
  - "**/Tests/**/*.swift"
  - "**/*Tests.swift"
owner: swift-developer
rationale: "Loaded only when a test file is in play."
---

# Swift tests

- Write new tests with Swift Testing (`@Test`, `#expect`, `#require`). Use parameterised tests for cases that differ only by input, such as one case per theme.
- Cover normal behaviour, edge cases and failures. Assert on values, not only on "did not throw".
- Test interface code with snapshot tests in every supported theme, and structure tests where a snapshot is too coarse.
- Inject dependencies through protocols or a dependency container. A test never reaches the network, a real account or the user's files.
- Keep line, function and branch coverage at 80% or higher: `swift test --enable-code-coverage`. Report each figure; do not exclude production files to pass.
