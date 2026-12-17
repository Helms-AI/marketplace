# Helms Design

![One design system for Helms AI sites. A design board shows type, color swatches and layout guides.](assets/helms-design.png)

Use the [Helms Design skill](skills/helms-design/SKILL.md) to build a site or review an existing page, or the [Anti-AI-Slop Visual Audit skill](skills/anti-ai-slop-audit/SKILL.md) to screenshot and critique every reachable screen of any app. It covers the main website, plugins, standalone project sites, and full-surface UI audits.

| Site / Workflow | Example request |
| --- | --- |
| [helms.ai](https://helms.ai) | “Use Helms Design to review this homepage against the main site guide. Check the navigation, typography and spacing on desktop and mobile.” |
| Plugin site | “Use Helms Design to build this plugin homepage using [Harness SPI](https://harness-spi.helms.ai) as the reference. Check how visitors find the installation instructions.” |
| [Standalone project](skills/helms-design/references/project-site.md) | “Use Helms Design to show how this project works with a feature explorer or command walkthrough. Check keyboard access and reduced motion.” |
| [Full-surface UX audit](skills/anti-ai-slop-audit/SKILL.md) | “Run the anti-ai-slop-audit skill across every page, modal, and plugin tab in this project and return an illustrated report with alignment questions.” |

## Install

Choose your client and follow the instructions for [Claude Code](https://github.com/Helms-AI/marketplace#claude-code), [Codex](https://github.com/Helms-AI/marketplace#codex) or [Antigravity](https://github.com/Helms-AI/marketplace#antigravity). Use the [Cursor catalog](https://github.com/Helms-AI/marketplace/blob/main/.cursor-plugin/marketplace.json) to locate the [Cursor manifest](.cursor-plugin/plugin.json). All clients use the same skill files. The plugin adds no MCP server or background process.

## Standalone skill

If your client loads Agent Skills directly, copy the entire [helms-design directory](skills/helms-design/) into its skills directory. Keep the references beside `SKILL.md` so relative links resolve. Use either this copy or the plugin in a given client to avoid duplicate skills.

For example, from the root of this repository, install into a project that uses `.agents/skills/`. Replace the example project path first.

```bash
project=/path/to/your/project
target="$project/.agents/skills"
if [ -d "$project" ] && [ ! -e "$target/helms-design" ] && [ ! -L "$target/helms-design" ]; then
  mkdir -p "$target" && cp -R plugins/helms-design/skills/helms-design "$target/"
else
  echo "Check the project path and whether helms-design is already installed."
fi
```

Open a new session in the project and ask for one of the reviews above. A standalone copy needs to be refreshed manually when the skill changes.
