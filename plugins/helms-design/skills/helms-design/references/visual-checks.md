# Rendered references and checks

These screenshots show the public sites on December 12, 2026 in Chromium at 1× with reduced motion. The main site reported build `da5f9de`. Harness SPI reported version 0.9.1, build `25e5bde`. Treat time, counts, dynamic content, selected modes and OS-specific terminal details as examples. Keep screenshots as design references, never page backgrounds.

| Viewport | Main website | Plugin website |
| --- | --- | --- |
| 1440 × 900 | [Dark](screens/home-desktop-dark.png) · [Light](screens/home-desktop-light.png) | [Dark](screens/plugin-desktop-dark.png) · [Light](screens/plugin-desktop-light.png) |
| 834 × 1112 | [Dark](screens/home-tablet-dark.png) · [Light](screens/home-tablet-light.png) | [Dark](screens/plugin-tablet-dark.png) · [Light](screens/plugin-tablet-light.png) |
| 390 × 844 | [Dark](screens/home-mobile-dark.png) · [Light](screens/home-mobile-light.png) | [Dark](screens/plugin-mobile-dark.png) · [Light](screens/plugin-mobile-light.png) |
| Desktop interactions | [Command palette](screens/home-search.png) | [Guide search](screens/plugin-search.png) · [Worked example](screens/plugin-example.png) · [Documentation](screens/plugin-docs.png) |

## Check current artwork

Use the [artwork guide](design-assets.md) to compare the rendered identity with the approved master. With access, search `Helms-AI/design-assets` on GitHub or `~/GitHub/helms-ai/design-assets` by slug. Check the manifest variant and SHA-256 for exact copies. For design inspiration or when the library is unavailable, compare current public pages and the target checkout. The screenshots above record an earlier revision.

Inspect the favicon at its actual size, both header themes, the mobile crop and the shared-link preview. Exercise each hero action with the keyboard. Check the selected result with reduced motion, then the still poster with rendering unavailable. Confirm requests stay on public asset paths.

## What to compare

1. Check the content hierarchy before measuring pixels. A main page opens with identity, discovery actions and a supporting visual. A plugin opens with versioned product identity, a task, a product demonstration and the shortest path to trying it.
2. At 1440px the main hero spans about 1125px with outer margins near 158px. The plugin hero content spans 1240px with 100px margins. Both headings reach 64px. Check actual computed type, foreground, button contrast and focus, including the dark text on the blue primary button in dark mode.
3. At 834px the main page stacks the hero. The plugin keeps two columns, its header can wrap and three guides still fit. At 390px both heroes stack, the titles reduce to 36px, plugin cards become one column and meaningful actions remain visible. Test around the transition widths with real labels. Check clipping as well as horizontal overflow.
4. Switch themes using the visible control and reload. Check storage-disabled fallback, local font and asset requests, light-mode focus, sticky header offsets, direct links, safe areas and long translated or technical labels.
5. Tab from the top through the skip link, navigation and main actions. Inspect accessible names and headings. Open search with Cmd/Ctrl K, move with arrows, select with Enter, dismiss with Escape and check focus return. Check reduced motion and a regular-motion pass. Inspect the accessibility tree and screenshots.
6. For main pages verify copy, feed fallback and unavailable states without showing fabricated activity. For plugins exercise the illustration modes, sample choice, displayed output, code language and copy. Reload a deep docs URL with an anchor, check narrow tables and code, and try a missing route.

## How to keep the evidence useful

Use the target's fixtures for repeatable comparisons. The main repository's `test/visual/setup.mjs` fixes clock, random seed, agent rendering and feed data. Compare its checked-in baselines before updating them. For a plugin, test the stock and extended paths separately. Compare the real page with the matching screenshots, keeping product content local. Run available type checks, tests, builds and applicable configuration validators.

When refreshing these references, wait for the heading, relevant illustrations, data and `document.fonts.ready`. Capture both themes from each site's real toggle. Record the page build from the footer or `/version.json` and verify against the intended source. If deployments change during capture, check the affected screens again. Inspect images for private or transient content before distribution.
