---
name: swift-design-tokens
description: Theme a SwiftUI or AppKit interface from design tokens. Use when building a theme model, styled controls (ButtonStyle, ToggleStyle, TextFieldStyle), generating Swift token code from a token file, bundling fonts, or removing colour, radius, font and padding literals from views.
---

# Swift design tokens and theming

## The shape to build

1. **Token source.** One file owns every value, for example a design system's `tokens.json`. Never copy a value by hand.
2. **Generated Swift.** A script turns the source into typed Swift: a role enum per group (colour, spacing, radius, type, motion) and a `Theme` value. Style Dictionary can do this, or a small project script.
3. **Resolved theme in the environment.** Declare it with `@Entry`. Views read roles, never raw values.
4. **Atoms as styles.** Each control is a `ButtonStyle`, `ToggleStyle`, `TextFieldStyle`, `LabelStyle` or `ViewModifier` that reads the theme.
5. **Views pick a style.** For example `.buttonStyle(.themed(.primary))`.

## Layered themes

- A base theme fills every token. A variant extends a base and overrides some tokens. A user overlay sits on top.
- Resolve base, then variant, then overlay into one flat theme before any view reads it.
- A token nothing sets falls back to the base. Keep a built-in recovery theme for a missing base.

## Rules for atoms

- Give every interactive atom hover, pressed, focused and disabled states.
- Draw a visible focus ring. Do not call `focusEffectDisabled()` without drawing a replacement.
- Wrap motion in a Reduce Motion check: `@Environment(\.accessibilityReduceMotion)`.
- Scale type with `@ScaledMetric` or relative text styles so user sizing still works.
- Keep text contrast at 4.5:1 or better on every surface it can sit on.

## Fonts

- Bundle fonts as OTF or TTF. Register them at launch with `CTFontManagerRegisterFontsForURL`.
- Check each font's licence and ship its licence file.
- Fall back to the system font when a named font is missing.

## Removing literals

1. Find them: search for `cornerRadius:`, `.font(.system(size:`, `.padding(` with a number, and `Color(` or `.foregroundStyle(.` with a fixed colour.
2. Replace atoms first, then molecules, then larger views.
3. Add a lint rule that rejects these literals outside the atom folder, so they do not return.
4. Compare snapshots before and after in every theme.

Changing how a surface looks is a redesign. Get the user's approval before you restyle existing screens.
