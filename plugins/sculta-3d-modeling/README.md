# Sculta 3D Modeling

Build 3D models from dimensions, sketches or a written brief. The plugin gives agents an editable modeling language, interactive tools for inspecting and revising parts, and a command that exports a full assembly with previews and a geometry report.

## Install

In Claude Code, run `/plugin install sculta-3d-modeling --marketplace Helms-AI/marketplace`.

In Codex, add the marketplace once, then install the plugin.

```sh
codex plugin marketplace add Helms-AI/marketplace
codex plugin add sculta-3d-modeling@helms-ai
```

Other clients can load the Agent Plugins package, the Cursor or Antigravity manifest, or the [standalone skill](skills/sculta-3d-modeling/SKILL.md). For a generic stdio MCP client, run `node /absolute/path/to/skills/sculta-3d-modeling/scripts/sculta.mts mcp` in your project.

You need Node.js 24 or later and `tar`. The launcher downloads [Sculta](https://github.com/wrong-nebula/sculta) 0.4.7 from the npm registry once, verifies the archive against a pinned SHA-256 digest before every extraction and runs the WebAssembly engine locally. Blender is optional for `.blend` output. MCP restricts model inputs and outputs to its launch directory. Use a trusted project directory.

## Try a working model

> Build a tabletop radio with an adjustable dial. Tune it to 94 MHz, show me the front and side, and give me the GLB and source.

![Sundial radio with a slotted grille and brass tuning dial](https://raw.githubusercontent.com/Helms-AI/sculta-3d-modeling/main/docs/assets/radio.png)

From a source or marketplace checkout, try the [radio](skills/sculta-3d-modeling/examples/radio.sculta) with no package installation.

```sh
node skills/sculta-3d-modeling/scripts/sculta.mts build skills/sculta-3d-modeling/examples/radio.sculta radio-review
```

Open `radio-review/radio.png` and rotate `radio.glb` in a 3D viewer. Edit `frequency` in the source to move both the needle and tuning knob. Choose a new output directory for the next revision.

See the [modeling guide](https://github.com/Helms-AI/sculta-3d-modeling/blob/main/docs/modeling.md) for exports, diagnostics and offline setup.

## License

The plugin and its examples use the MIT license. The separately downloaded Sculta engine uses [GPL-3.0-or-later](https://github.com/wrong-nebula/sculta/blob/v0.4.7/LICENSE).
