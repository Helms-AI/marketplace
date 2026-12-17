---
name: helms-design
description: Apply or audit the Helms AI design system. Find approved logos, mascot artwork for Pilot, illustrations and interactive heroes, or use them as inspiration for new designs. Use for helms.ai, plugin and project sites, apps and consoles.
---

# Helms AI design system

Choose the site type from the user's goal and the actual repository. Start with [DESIGN.md](references/DESIGN.md) for visual work, then read the matching guide. Compare desktop and narrow layouts against the linked screenshots or a local preview of the project starter. Use the product's real content and interactions. Keep a review request read-only.

| User goal or repository evidence | Guide and implementation |
| --- | --- |
| Main website, portfolio, project discovery, writing, or an explicitly requested helms.ai-style homepage. The main repo has `design/pages/`, `scripts/build.mjs` and tracked `public/`. | [Main website](references/main-site.md) · [helms.ai](https://helms.ai/) · static HTML partials, CSS and behavior from the UI kit |
| Plugin homepage, quickstart, docs, examples, release or developer guide. Look for `site/plugin.site.json`, `site/deploy.config.json` and `site/src/App.tsx`. | [Plugin website](references/plugin-site.md) · [Harness SPI](https://harness-spi.helms.ai/) · React, Vite and the shared guide shell |
| Standalone project homepage or walkthrough. Look for `website/project.site.json` or an independent build under `website/` or `site/`. | [Project websites](references/project-site.md) · use the starter for new sites and preserve existing apps. |

**Harness SPI is the plugin reference.** For a request like “give this plugin the new helms.ai design,” use the plugin guide. Retain a working stock landing page for a styling-only task. Use the guide extension when recreating the Harness SPI page composition. Keep the main site's personal content, agent stage, news terminal and session bar on the main site. If the requested surface is an existing console or app, preserve its framework, routing and theme controller and apply the shared foundations only.

For product sites, give the hero a visible orange signal at rest and connect motion to the visitor’s action. Use [the shared interaction patterns](references/DESIGN.md#orange-and-motion). Preserve any existing product diagram or interactive workbench.

## Find approved artwork

For logos, characters, backgrounds, social cards or motion, use the [asset discovery guide](references/design-assets.md). With access, search `Helms-AI/design-assets` on GitHub or the local clone at `~/GitHub/helms-ai/design-assets`. Start with the visual index and `manifest.json`. Look up an existing product by slug or find inspiration by subject and interaction. Without private access, use the target checkout and the public examples in the guide.

Pilot is the permanent Helms AI mascot and represents Ryan Helms personally. Always include him in the [full cast](references/design-assets.md#helms-ai-cast) alongside Pi, Claude, Codex, Gemini and Grok, the five harnesses. Never give Pilot a harness or agent role. In `manifest.json`, use `shared.cast` for the full roster and `shared.homepage` for the five harnesses. Find Pilot’s artwork under `shared/pilot/`.

## Before implementation

- Read the target's repository instructions. Resolve the physical checkout, Git origin, current branch, intended revision, local changes, dependencies, lockfile and styles actually imported. Inspect the default branch if the local branch lacks the site. Preserve work in progress.
- Follow the [adoption guide](https://github.com/Helms-AI/plugin-site-template/blob/main/docs/getting-started/design-system.md) for installation, exports and enrollment. Keep private package credentials out of source, output and screenshots. Preserve licenses.
- For an independent app, reuse package imports where possible. For browser-only hosts use `npm run design:export -- --check site /absolute/path/to/public` from the template. Select `site` for pages, `tokens` for incremental styling, `console` for the console kit or `react` for compatibility CSS. For an authorized implementation use `--write`, link the generated sheet, preserve the entire versioned directory and verify the URLs. Include a theme controller only if the host has none.

## Verify the result

Use the [visual checks and screenshots](references/visual-checks.md) for the selected site. Distinguish package adoption, matching shared components and rendered page design. An import or a passing sync check proves only part of the result. Report the site type, tested revision, package versions, interaction checks and remaining differences.

For a full-surface UI/UX critique across every reachable page, modal, drawer, and plugin tab (web, macOS, Electron, mobile, or TUI), run the companion [anti-ai-slop-audit skill](../anti-ai-slop-audit/SKILL.md) to capture deterministic screenshots, audit them against Anti-AI-Slop invariants, and produce an illustrated carousel report with alignment questions.

Check the project’s maintenance instructions before changing dependencies. A design review or skill update grants no deployment or access permissions.
