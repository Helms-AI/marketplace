---
id: swift-swiftui
description: "SwiftUI views: Observation, themed styles, tokens instead of literals, previews. Use when writing or reviewing SwiftUI or AppKit interface code."
mode: on-demand
owner: swift-developer
rationale: "A glob cannot tell a view file from other Swift, so the agent loads this when it works on interface code."
---

# SwiftUI interface

- Use the Observation framework (`@Observable`, `@Bindable`) for new state on macOS 14 or iOS 17 and later. Do not add new `ObservableObject` types.
- Build controls as styles: `ButtonStyle`, `ToggleStyle`, `TextFieldStyle`, `LabelStyle` or a `ViewModifier`. A view picks a style; it does not restyle a control inline.
- Read colour, spacing, radius, type and motion from the theme in the environment. Do not write a colour, `cornerRadius:`, `.font(.system(size:))` or padding literal outside an atom.
- Declare environment values with `@Entry` and a typed default.
- Layer views as atoms, molecules, organisms, templates and pages. Dependencies point toward atoms. Only pages own project, provider or persistence state.
- Give each atom a `#Preview` for every supported theme.
- Respect Reduce Motion, keyboard focus and Dynamic Type. Every control has an accessibility label.
