# Helms Design

Use the [Helms Design skill](skills/helms-design/SKILL.md) to build a site or review an existing page. It includes two guides that share a design system and cover different layouts.

| Site | Example request |
| --- | --- |
| [helms.ai](https://helms.ai) | “Use Helms Design to review this homepage against the main site guide. Check the navigation, typography and spacing on desktop and mobile.” |
| Plugin site | “Use Helms Design to build this plugin homepage using [Harness SPI](https://harness-spi.helms.ai) as the reference. Check how visitors find the installation instructions.” |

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
