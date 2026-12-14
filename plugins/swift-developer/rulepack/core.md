---
id: swift-core
description: "Swift language rules: strict concurrency, typed contracts and readable layout"
mode: glob
paths:
  - "**/*.swift"
owner: swift-developer
rationale: "Loaded only when a Swift file is in play, so other work pays no context cost."
---

# Swift core

- Build in Swift 6 language mode with complete concurrency checking. Fix data-race diagnostics; do not silence them with `@unchecked Sendable` or `nonisolated(unsafe)` unless a comment names the invariant that makes it safe.
- Give every public function, initializer and protocol requirement explicit parameter and return types. Return a named `struct` or `enum`, never a tuple or dictionary, across a module boundary.
- Do not use `Any`, `AnyObject`, `[String: Any]` or force casts in a contract. Decode external data into `Codable` types at the boundary and validate it there.
- Do not use `!`, `try!` or `as!` in production code. Model absence with optionals and failure with typed `throws`.
- Prefer `struct` and `enum` with exhaustive `switch`. Use a protocol plus generics where behaviour varies; keep implementations swappable.
- Write one statement per line. Let swift-format decide layout.
- Keep state with a single owner. Pass values and callbacks down; do not read identity from labels.
