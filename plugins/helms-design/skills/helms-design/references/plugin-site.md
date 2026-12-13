# Plugin website · Harness SPI

Use [Harness SPI](https://harness-spi.helms.ai/) for a developer-facing product, including requests for the “new Helms design” on a plugin. Apply the [shared foundations](DESIGN.md) with the plugin's own name, mark, release, calls to action and product demonstration.

[Desktop](screens/plugin-desktop-dark.png) · [Tablet](screens/plugin-tablet-light.png) · [Phone](screens/plugin-mobile-light.png) · [Worked example](screens/plugin-example.png) · [Search](screens/plugin-search.png) · [Docs](screens/plugin-docs.png)

## Find the plugin artwork

Look up the plugin slug with the [artwork guide](design-assets.md) in `Helms-AI/design-assets` on GitHub with access or at `~/GitHub/helms-ai/design-assets`. Compare the `destination` mapping with `site/public/identity/`. Check which variant belongs in the header, favicon and hero. For inspiration, follow the passenger interaction on [Agent Bus](https://agent-bus.helms.ai/) or the terminal interaction on [Harness SPI](https://harness-spi.helms.ai/). Both are public references when library access is unavailable.

## Choose the implementation

- **Stock landing.** For a standard install-first site, keep `GuideSite` without an extension. It renders `PluginSiteTemplate` and uses the shared docs integration. Add a link or an action through `extraNavLinks`, `extraFooterLinks` or `heroExtraAction` when sufficient. Preserve the existing site for a styling-only request.
- **Harness SPI layout.** For a product-specific hero, guides and interactive pages, pass a `GuideExtension` to `GuideSite`. The [adapter](https://github.com/Helms-AI/harness-spi/blob/main/site/src/App.tsx) builds the extension when `config.guide` is present. Its navigation comes from [plugin.site.json](https://github.com/Helms-AI/harness-spi/blob/main/site/plugin.site.json). Adding configuration alone does not implement the pages. A template sync alone does not create this layout.

For new plugins start with [Plugin Forge's scaffold](https://github.com/Helms-AI/plugin-forge/tree/main/templates/site). For existing plugins compare the target `site/` to the [canonical template](https://github.com/Helms-AI/plugin-site-template). The scaffold and Forge's own website are separate targets.

## Shared landing page

In `@helms-ai/ui` 0.19.3, `PluginSiteTemplate` keeps the install switcher and shows up to three configured capabilities in the [shared explorer](DESIGN.md#orange-and-motion). With no capabilities, the hero shows build details. Verify each numbered button, the orange path and the live explanation. Check the links to Capabilities, Quickstart and Releases. Preserve metadata, custom actions, the docs router and any product-specific guide or diagram.

## Compose a product guide

1. Use the shared `Shell` with a skip link, product mark and version, documentation, real product routes, search, theme and source link. Keep `SiteHeader` and `SiteFooter` in the shell. Use release metadata from the build. Provide real links to docs, source and version information.
2. Give the hero a full-bleed 32px grid on `--bg-000`. Soften the grid behind the copy. Inside a centered frame, put a release link, a tight weight-600 heading with a second phrase in `--accent-text`, a 17px explanation up to 48ch, and two 44px `LinkButton` actions. Take readers to a working quickstart and a real secondary task. Keep headings readable when only one clause is supplied.
3. Use the right column to show one product behavior. The reference [FlowDiagram](https://github.com/Helms-AI/harness-spi/blob/main/site/src/organisms/FlowDiagram.tsx) is an SVG with a labeled button group, `aria-pressed` modes and a concise live caption. Each choice changes the active path and explanation. Adapt the pattern to the plugin's own inputs and outputs. A static diagram with a caption is preferable when there is no meaningful choice.
4. Below the grid, place a 32px section heading and a docs link above three purposeful routes, such as learn, build and reference. Each [GuideLink](https://github.com/Helms-AI/harness-spi/blob/main/site/src/molecules/GuideLink.tsx) is one link with an icon, directional cue, 20px title and short explanation. Use real destinations and omit irrelevant cards.
5. Give the reader an example. Pair a short explanation and selectable cases with input, sample output, language choice and a copyable `CodeBlock`. [Example.tsx](https://github.com/Helms-AI/harness-spi/blob/main/site/src/organisms/Example.tsx) uses bundled fixtures. Label sample output accurately, update the code and output together, and announce the changed result. Keep registries, playgrounds and provider models specific to their product.

## Layout and route contracts

| Surface | Reference behavior |
| --- | --- |
| Frame | `.guide-shell.portal > main` permits full-width sections. Inside, `.frame` takes the smaller of 1240px or viewport width minus twice `clamp(16px, 4.5vw, 64px)`. At 1440px it starts at x=100. |
| Hero | [Home.tsx](https://github.com/Helms-AI/harness-spi/blob/main/site/src/pages/Home.tsx) and [guide.css](https://github.com/Helms-AI/harness-spi/blob/main/site/src/styles/guide.css) use 46fr/54fr with 12px gap, centered vertically, 32–64px vertical padding. At 950px switch to 1fr/1.1fr. At 780px stack copy above the illustration, cap the inner hero at 575px and let actions wrap. |
| Guides and example | Three equal guide columns with 16px gaps and 24px padding, reducing to 16px padding at 950px. The example uses 4fr/6fr with an 8% gap. Both grids stack at 780px. Keep long code and tables inside their scroll areas. |
| Header and docs | Measure the wrapped sticky header via `--site-header-height`. Keep the additional docs bar offset and anchor behavior. Use one prepaint theme key, `helms-plugin-theme`. Test direct links, back/forward, unknown routes and search on both landing and docs pages. |

## Implement with the existing pieces

- **Imports.** In [src/main.tsx](https://github.com/Helms-AI/harness-spi/blob/main/site/src/main.tsx) keep the ordered sheets `@helms-ai/ui/css/fonts.css` → `@helms-ai/tokens/index.css` → `@helms-ai/ui/css/index.css` → `@helms-ai/docs/styles.css` → `./styles/site.css`. Preserve the three font license imports. Load scoped product styles after the shared sheets. UI 0.19.2 still references compatibility variables such as `--app-fs-sm`. Recheck before removing the full token entry.
- **Shared components.** React 19 consumers use `LinkButton`, `CodeBlock`, `Dialog`, `TextField`, `SiteHeader` and `SiteFooter` from `@helms-ai/ui`. Use `@helms-ai/docs` for the browser, routing, graph, search index and document build. A plugin owns one navigation and theme system. Avoid loading the main website's global scripts.
- **Adapter.** Use the [GuideExtension contract](https://github.com/Helms-AI/plugin-site-template/blob/main/src/templates/GuideSite.tsx) for typed navigation, search entries, a path renderer and optional footer links. Supply a home route and independently addressable pages. Let `GuideSite` handle docs. An empty `fleet` hides the directory and is appropriate only when intended. Keep important fallback content and page titles.
- **Ownership.** The six synchronized files under `src/` are `templates/GuideSite.tsx`, `templates/Shell.tsx`, `organisms/GuideSearch.tsx`, `styles/site.css`, `styles/guide-site.css` and `DesignSystem.spec.ts`. Preserve local adapters, illustrations, manifests, routing, Worker bindings and data. Place reusable controls in the UI kit and reusable guide layout in the template and Forge scaffold when that work is requested.
- **Verification.** Follow the [maintenance guide](https://github.com/Helms-AI/harness-spi/blob/main/docs/reference/site-maintenance.md) and [visual checks](visual-checks.md). Build and check public docs, search and generated text for stale product references or private data.
