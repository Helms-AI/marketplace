# Main website · helms.ai

Use this for a personal or organization homepage, its project discovery pages and editorial sections. For a plugin landing page or developer portal use [the plugin guide](plugin-site.md). Start with the [shared foundations](DESIGN.md).

[Live home](https://helms.ai/) · [Desktop](screens/home-desktop-dark.png) · [Tablet](screens/home-tablet-dark.png) · [Phone](screens/home-mobile-light.png) · [Palette](screens/home-search.png)

## Match a project identity

Use the [artwork guide](design-assets.md) and the product's `portfolio` mapping in `Helms-AI/design-assets` on GitHub with access or at `~/GitHub/helms-ai/design-assets`. Check the compact symbol under `design/open-source/` and the poster, badge and social preview under `design/identity/`. Keep the small symbol readable in a list. Use the larger scene where it can explain the project. For inspiration without library access, inspect the public [project directory](https://helms.ai/) and the current checkout.

## Compose the page

1. **Navigation.** Put a focusable skip link first. Inside a sticky, translucent header place the small square brand mark and name, real navigation links, search and theme controls. Use the blue underline for the active page and a 1px divider. The reference has a 56px minimum bar plus its rule. Let it grow. The progress rail and section stops are useful on long pages.
2. **Opening band.** Use `.band.grid-bg > .wrap > .hero`. On the left, give an 11px mono context label, one balanced Space Grotesk heading at weight 500, an introduction up to 46ch, a primary destination and an outlined secondary link. Put any verified counts below a thin rule, with 24px tabular values over mono labels.
3. **Visual and console.** On helms.ai the agent stage, keyboard-operable legend and short event log share the second column. A separate full-width console follows the hero within the same band. It has a real command input, history, help, feed state and keyboard alternatives. For another homepage choose a relevant demonstration, or use the single-column variant. Omit inactive controls, simulated activity and unrelated personal content.
4. **Browse and read.** Follow with distinct bands for discovery and writing. Use a numbered mono section label above a 28–44px display title. Put the optional supporting action at the other edge. The reference uses marketplace panels with copyable install commands and tables, recent commits, project cards grouped by owner, then writing links. Retain the project's actual information architecture.
5. **Footer.** Close with identity, relevant links and an accurate build stamp. The home page has a separate fixed 28px session strip. Reserve bottom space plus the safe-area inset if used. Match each indicator to real state, with a text equivalent.

## Geometry

| Part | Recipe |
| --- | --- |
| Frame | `.wrap` is centered, border-box, max 1240px **including** horizontal padding `max(4vw, 16px)`. At 1440px the hero starts near x=158 and spans about 1125px. |
| Bands | `clamp(40px, 6vw, 72px)` vertical padding and a 1px divider. The 32px hero grid uses a plus mark every fourth cell. Keep the subtle pointer highlight optional. |
| Hero | Columns `1fr 1.05fr`, gap `clamp(24px, 4vw, 56px)`. Stack at 960px and below. A hidden stage should release its column. |
| Panels | A 1px `--line-200` edge, `--bg-200` fill, restrained `--glow-panel`, 10px × 16px panel header and 16px body padding. The label can lead with a small square. |
| Small screens | Project cards go from three columns to two at 960px, then one at 600px. At 600px the nav takes a new row. At 420px the search label can collapse while its accessible name remains. |

## Source and component map

In the main site checkout, follow its repository instructions. Keep website edits isolated from application repositories. Edit `design/pages/`, `design/css/`, `src/` and the build inputs. Regenerate the tracked `public/` output with `npm run build`. Hand edits there will be overwritten.

| Layer | Use |
| --- | --- |
| Tokens and atoms | Load `@helms-ai/ui/css/fonts.css`, `@helms-ai/tokens/helms/index.css`, then `@helms-ai/ui/css/index.css` before local CSS. Examples include `.label`, `.btn.primary`, `.tag` and `.led`. |
| Molecules | `.actions`, `.facts`, `.panel-h` and `.panel-b`, `.install` and data tables. A copy action needs feedback and a selectable command if clipboard access fails. |
| Organisms | Use the UI kit's `html/organisms/site-header.html`, `agent-cast.html` and `site-footer.html` when appropriate. Set `brand`, `brand-href`, `nav-links` and `footer-links` for the intended site. Inspect defaults before reuse. |
| Templates and pages | The UI kit provides `.wrap`, `.band`, `.head`, `.grid-bg`, `.hero` and `.cards`. The home page orders these in `design/pages/index.html`. The site's `scripts/build.mjs` uses `inlineCss`, `renderHtml` and `uiDir` from `@helms-ai/ui/render.mjs`. |
| Behavior | Theme boot uses `helms-theme`. The kit's `js/site.js` wires global palette, theme and session behavior. Add `agents.js` or `repos.js` only with the corresponding markup and data. Repo displays also use `css/repos.css`. Avoid a second controller. |

Keep content readable while data loads or fails. Check the site build, `npm test` and the existing `npm run test:visual` suite when changing the main site. See [validation](visual-checks.md) for the stable fixture strategy. For another host, reuse its own renderer and assets where possible.
