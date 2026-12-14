---
name: swift-architecture
description: Structure Swift and SwiftUI code. Use when designing or refactoring state ownership, Observation, environment values, dependency injection, module boundaries, concurrency or command dispatch in a Swift app or package.
---

# Swift architecture

## Choose by the problem

| Problem | Use |
|---|---|
| A view redraws when unrelated state changes | Observation: `@Observable` class, `@Bindable` for bindings. Needs macOS 14 or iOS 17. |
| A view takes a long list of closures and flags | A typed command enum and one dispatch function, passed through the environment with `@Entry`. |
| Code reaches a service, clock, file system or network directly | A protocol for the port, an adapter per provider, and injection through an initializer or a dependency container such as `swift-dependencies`. |
| Many features need reducers, effects and exhaustive tests | The Composable Architecture. It is a large commitment: use it for new features and get the user's agreement first. |
| Behaviour varies by provider or setting | A protocol with one type per case (Strategy), chosen where the dependency is built. |

## State ownership

1. Give each piece of state one owner. Pages own project, provider and persistence state.
2. Leaf views own only short-lived interaction state: hover, focus, a draft string.
3. Pass values down and typed actions up. Do not derive identity from a label or a title.

## Concurrency

- Use Swift 6 language mode. Mark interface state `@MainActor`. Put shared mutable state in an `actor`.
- Make every type that crosses an isolation boundary `Sendable`. Prefer value types.
- Support cancellation: check `Task.isCancelled` in loops and cancel child work in `deinit` or `.task`.

## Module boundaries

- Put contracts in a package with no interface code. Other modules depend on the contract, never on each other's internals.
- Return named types across a boundary. Run `swift package diagnose-api-breaking-changes` before a release.

## Migrate from ObservableObject

1. Replace `ObservableObject` and `@Published` with `@Observable` on one type.
2. Replace `@StateObject` with `@State`, and `@ObservedObject` with a plain property or `@Bindable`.
3. Replace `@EnvironmentObject` with `@Environment(Type.self)`.
4. Build and run the tests before moving to the next type.
