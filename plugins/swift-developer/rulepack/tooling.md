---
id: swift-tooling
description: "Swift tooling: formatter, linter, API-break check, documentation and profiling. Use when setting up or changing a Swift package's build, lint or release checks."
mode: on-demand
owner: swift-developer
rationale: "Needed only when changing build or release tooling."
---

# Swift tooling

- Format with swift-format and lint with SwiftLint in CI. Add custom lint rules that reject styling literals outside the atom layer.
- Before releasing a library, run `swift package diagnose-api-breaking-changes <last tag>` and bump the version to match.
- Generate design-token code from the token source file. Never copy a token value by hand.
- Use generated asset symbols for bundled images, colours and fonts instead of string names.
- Document public contracts with DocC comments.
- Before optimising, measure with the SwiftUI template in Instruments.
