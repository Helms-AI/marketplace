---
name: sculta-3d-modeling
description: Create or edit 3D solids, props, character meshes and parametric assemblies using Sculta. Use for Sculta-Pipe source, mesh inspection, dimensional changes, rendered previews and GLB, Blender, OBJ, STL, STEP or 3MF delivery.
---

# Sculta 3D Modeling

Use the Sculta MCP tools for interactive modeling or the [Node launcher](scripts/sculta.mts) for reproducible builds. The launcher needs Node 24 and tar. Keep a complete editable `.sculta` file in the project. MCP session state ends with the process.

## Build a model

- Set units explicitly, e.g. `units("mm")` for measured parts. Use real dimensions where supplied. For visual references with no scale, disclose the assumed size. Sculta uses Z up and degrees. A front-facing XY outline extruded along Z needs `rot(90,0,0)` for a face toward −Y. GLB converts to Y up automatically.
- Block out the silhouette first. Use `extrude2d` for traced profiles, `revolve` for turned parts, and `sweep` for rails. Give visible pieces descriptive names. Prefix construction meshes with `_` to keep cutters out of exports. Apply bevels before final rotations so rim selectors operate on the intended faces.
- Assign materials with normalized sRGB colors. Group related pieces, set pivots at moving joints and instance repeated objects. The [radio](examples/radio.sculta) shows how to link a slider and knob to one dimension. The [mount](examples/mount.sculta) shows a single printable solid.
- For mechanical parts, extend through-cutters beyond both faces. Check wall thickness, clearances and the actual dimensions required by the user. Watertight parts can still intersect or float.

## Iterate and inspect

1. Send Sculta-Pipe text to `eval` with `strict: true`. For an assembly set `scene: true` and include `out: ["preview.png"]`. Otherwise only the last modified part may appear. Use new paths for previews when existing files matter.
2. Use `inspect` with `part` for measurements, `lint: true` for contacts, or `topic` for the installed syntax of `curves`, `deform`, `remesh`, `uv` or `scene`. Inspect a front view and an oblique view. Recheck occlusion, normals and silhouette after changes.
3. For experimental edits, use `tx` with `{"action":"checkpoint","tag":"base"}`, then `rollback` with the same tag to restore. Use `undo` for one successful edit. A failed strict evaluation rolls back automatically. Avoid resetting a session that holds other work.
4. Use `export` with `paths` and `scene: true` for an assembly. Keep MCP input and output files under its launch directory. Use the CLI from the intended project if the client launches MCP elsewhere.

## Rebuild and deliver

Run from the project directory, replacing `<skill>` with the directory containing this file.

```sh
node "<skill>/scripts/sculta.mts" spec
node "<skill>/scripts/sculta.mts" build design.sculta review
node "<skill>/scripts/sculta.mts" render --scene --view front --out front.png design.sculta
```

`build` requires a new directory and a self-contained source. It creates GLB, PNG, SVG and JSON alongside the source. For external mesh references, use `eval` in the directory where the inputs resolve. Use `eval --strict --scene --out model.blend design.sculta` for a locally installed Blender. Specify `BLENDER_BIN` if needed. Use GLB for materials and hierarchy, 3MF for print units, or STL for a triangulated solid with separately stated units. STEP export is faceted.

Check the final JSON for errors, warnings, unexpected components or clamped bevels. Verify the exported object count, size and orientation. Return links to the requested deliverables, the editable source and a visual proof. Distinguish checks performed from any physical fit or print tests still needed.
