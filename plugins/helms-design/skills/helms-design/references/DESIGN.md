# Helms AI visual foundations

The [main website](main-site.md) helps people discover work. A [plugin website](plugin-site.md) helps developers understand, try and install a product. A [project website](project-site.md) shows a product in use. Choose that purpose before arranging the page. Compare the [main reference](screens/home-desktop-dark.png) with the [plugin reference](screens/plugin-desktop-dark.png).

## Product identity

Use the [artwork guide](design-assets.md) to search the approved collection in `Helms-AI/design-assets` on GitHub with access or at `~/GitHub/helms-ai/design-assets`. Inspect the matching symbol, wordmark and still before designing a scene. For inspiration, compare how [Agent Bus](https://agent-bus.helms.ai/) shows a message in transit and [Harness SPI](https://harness-spi.helms.ai/) shows characters inside a terminal. These public examples also work without the library.

## Visual hierarchy

- Start with the identity, a concise heading, a plain-language explanation and one filled action. A second, outlined action offers an alternative. Use direct verbs and real destinations. Keep labels, dates, versions and status readouts brief.
- Use a dark navy canvas by default and a fully composed light theme. A fine 32px square grid sits behind the hero. Plain bands, aligned edges and thin dividing rules separate content below. Keep reading and code surfaces quiet.
- Reserve the strongest blue fill for the primary action or a meaningful selected state. Use lighter blue text on dark surfaces. Use orange for the selected path, active step, copy feedback and keyboard focus. Express state in text too.
- Use square controls, panels and cards. A software window, signal dot or brand icon can have its own geometry. Keep glow subtle and use the kit's hover and overlay effects. Avoid a stack of rounded, floating cards.
- Give the hero visual a job. On the main site it introduces a body of work. On a plugin it explains the product's behavior. Use an existing interactive component or a product-specific illustration with a useful static state.

## Orange and motion

- Keep the 32px grid, blue primary action and legible two-tone heading. Give the selected path a visible orange endpoint on first paint. Use `--signal` for text and `--signal-node` with `--node-ring` for graphic markers. The light theme uses a darker text orange.
- In `@helms-ai/ui` 0.19.3, `CapabilityExplorer` pairs an isometric blue stack with up to three capabilities. Pressing a numbered row sends a single signal down its path and updates the live explanation. Keep the full list available elsewhere. Preserve a product's existing illustration when it explains more, as Harness SPI does.
- In the shared header, the rail follows actual scroll progress. Keep one rail, one theme switch and one product mark. Let the active installer and terminal prompt carry orange. Copy feedback follows a successful clipboard write. Offer manual selection on failure.
- Use the token scale for hover, selection, signal and reveal. A guide edge can light on hover and keyboard focus. Run motion once on a meaningful change. Avoid perpetual traffic, decorative cursor trails and invented live states. Respect `prefers-reduced-motion` with a stationary route, selected text and all content visible.
- Check what the installed UI package exports before using an enhancement. Preview changes against both the stock landing page and a customized consumer. Verify the actual package revision and screenshots before declaring a visual rollout complete.

## Source of truth

Use the project’s installed Helms tokens and UI kit when available. If you lack package access, map these values to theme variables in a local prototype. Keep private dependencies and credentials out of public artifacts.

| Role | CSS token | Dark | Light |
| --- | --- | --- | --- |
| Hero or deepest canvas | `--bg-000` | `#050A17` | `#FBFDFF` |
| Page | `--bg-100` | `#080F20` | `#F3F8FF` |
| Panel | `--bg-200` | `#0C1630` | `#FFFFFF` |
| Grid | `--line-100` | `#102042` | `#DDE7F6` |
| Divider | `--line-200` | `#1D3360` | `#C9D8EF` |
| Primary text | `--text-100` | `#F3F8FF` | `#080F20` |
| Supporting text | `--text-200` | `#91A6C6` | `#33435F` |
| Primary fill | `--accent` | `#347CFF` | `#1647AC` |
| Text on fill | `--on-accent` | `#080F20` | `#FFFFFF` |
| Links and emphasis | `--accent-text` | `#7FAEFF` | `#1647AC` |
| Focus | `--focus-ring` via `--signal` | `#FF6B16` | `#B03E08` |

Use `--success`, `--warning`, `--danger` and `--info` for actual states. Keep `--signal-node` and `--node-ring` for diagrams. They differ from the light-theme focus color.

## Type and spacing

| Role | Typeface and specification |
| --- | --- |
| Hero | Space Grotesk, `--font-size-hero` = `clamp(36px, 5.6vw, 64px)`, line height 1, tracking −0.035em. Weight 500 on the main site, 600 on the plugin reference. |
| Section title | Space Grotesk. Main bands use 28–44px at 500. Plugin guide sections use 32px at 600. |
| Body and introduction | Geist, 15px body and 17px lead at 1.6 line height. Aim for 46–48ch in the hero and 68ch for reading. |
| Labels and code | Geist Mono. Use 11px/14px, medium, uppercase with 0.08em tracking for labels. Preserve case and spacing in commands, paths and code. |

Use the published `--space-*` scale. Common steps are 4, 8, 12, 16, 24, 32, 48 and 64px. In particular, `--space-5` is 24px. The frame limit is `--max` (1240px). Each site guide explains where its gutters fit. Use `--line-width` (1px) and `--size-touch` (44px) for prominent actions and touch targets. Keep compact keyboard controls accessible.

## Behavior and implementation

- Load the kit's local Geist, Geist Mono and Space Grotesk WOFF2 files once, with their OFL licenses. Check the rendered font face and network responses. Older exports that use Google Fonts are historical.
- Set the root `data-theme` before paint using the site's existing key. Provide one theme switch, support storage failure and preserve the selected theme on reload.
- Use semantic links for destinations and buttons for state. Keep a visible skip link on focus, a 2px focus outline with 1px offset where space allows, and readable disabled, hover, pressed, selected and error states.
- Favor 120ms hover changes, 200ms state transitions and a maximum 1px lift on buttons. Keep signals tied to real actions. Reduced motion must expose all content immediately with still diagrams and legible selected states.
- Compose shared atoms and molecules into domain sections, templates and route pages. Keep new product behavior local until a reusable contract is clear. Use the UI kit for shared controls and the plugin template for shared plugin page structure.

The December 12, 2026 screenshots show `@helms-ai/tokens` 0.15.2 and `@helms-ai/ui` 0.19.2. The plugin reference also uses `@helms-ai/docs` 0.3.3. Check the target's lockfile and preview the 0.19.3 interactions separately. Use the [verification guide](visual-checks.md) for observed sizes and interaction states.
