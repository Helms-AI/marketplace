# Standalone project websites

Keep the public website separate from the product console. Inspect any existing `website/` or `site/` first. Preserve its framework, routes, content, deployment settings and custom interactions. Add shared components where they fit.

## Find the project artwork

Follow the [artwork guide](design-assets.md) to search `Helms-AI/design-assets` on GitHub with access or the clone at `~/GitHub/helms-ai/design-assets`. Check the project's `destination` mapping against its website checkout. Pair each lockup with its intended theme. For inspiration without private access, compare the change moving through [agentflow](https://agentflow.helms.ai/) with the isolated app on [sbx](https://sbx.helms.ai/). Give the new project its own product action and preserve its walkthrough.

## Start a new site

Use [Helms-AI/project-site-template](https://github.com/Helms-AI/project-site-template) and its [adoption guide](https://github.com/Helms-AI/project-site-template/blob/main/docs/index.md). Adapt the [sample](https://github.com/Helms-AI/project-site-template/blob/main/project.site.json) to the project's real features, requirements, commands and links. Match `repository` to `Helms-AI/<slug>` and use a lowercase `slug`.

Review the initial `project.site.json` in the project root before creating `website/`. Verify the copy in `website/project.site.json` and maintain the content there. Check that `website/package.json` names the build `<slug>-website` and `website/src/App.tsx` loads the configuration.

## Show the product in use

Start with the product name, a concrete outcome, a primary action and a source link. Use the shared `SiteHeader`, fonts, `LinkButton`, `CodeBlock` and `SiteFooter`. Apply the [orange and motion patterns](DESIGN.md#orange-and-motion) in both themes.

- **Feature explorer.** Give visitors a choice of real features. With up to three, the starter uses the shared blue stack, orange paths and numbered buttons. For longer lists it keeps every feature selectable in a list. Each selection explains one behavior.
- **Command walkthrough.** Pair a short scenario with a documented command, clearly labeled sample output and a link to the source fixture. Keep commands copyable. Never run them on behalf of a visitor.

Follow with setup requirements, a working quickstart and links to the guide, examples and reference.

## Verify

For a starter-based site, run `npm ci`, `npm run check` and `npm run preview` in `website/`. For a custom app, use its own checks. Inspect desktop and narrow layouts, title and description, source and resource links, command wrapping and copying, theme persistence, keyboard access, visible focus, accessible names, live feedback and reduced motion.

The `project` topic describes the repository's role. Only propose `helms-site-project` once the standard site files are present on the default branch. Verify public listing and hosting separately.
