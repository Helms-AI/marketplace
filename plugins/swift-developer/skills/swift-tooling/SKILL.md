---
name: swift-tooling
description: Set up or fix Swift project tooling. Use for swift-format, SwiftLint and custom lint rules, API-break checks, DocC documentation, generated asset symbols, Xcode previews per theme, Instruments profiling, and CI steps for a Swift package or app.
---

# Swift tooling

| Need | Tool | Note |
|---|---|---|
| Consistent layout | `swift format` (ships with the toolchain) | Run `swift format lint --strict -r .` in CI. |
| Catch risky patterns | SwiftLint | Add `custom_rules` that reject styling literals outside atoms and `try!`, `as!` in production code. |
| Protect a public API | `swift package diagnose-api-breaking-changes` | Compare with the last release tag. |
| Typed assets | Xcode asset symbols or SwiftGen | Replace string names for images, colours and fonts. |
| Token code | Style Dictionary or a project script | Generate; never hand-copy. |
| Documentation | DocC | Document every public contract. |
| See a view in every theme | `#Preview` with a trait or wrapper per theme | Keep previews free of real services. |
| Find slow or repeated redraws | Instruments, SwiftUI template | Measure before changing code. |

## Adopt a formatter without noise

1. Add the configuration file and agree on it with the user.
2. Format the whole repository in one commit that changes nothing else.
3. Add that commit to `.git-blame-ignore-revs`.
4. Turn on the CI check in the same pull request.

## CI order

Format check, lint, build with warnings as errors, tests with coverage, then the API-break check for libraries. Fail fast on the cheap steps.
