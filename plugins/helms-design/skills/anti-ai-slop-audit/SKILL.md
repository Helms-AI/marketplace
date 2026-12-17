---
name: anti-ai-slop-audit
description: Full-surface visual UX and Anti-AI-Slop audit workflow for any project (web, macOS/SwiftUI, Electron, mobile, or TUI). Enumerates every reachable page, modal, drawer, and plugin surface, captures deterministic screenshots across default and compact/split states, audits every screenshot against Anti-AI-Slop invariants, and outputs an illustrated carousel report plus numbered alignment questions with proposed answers to evolve rules and generate a fix backlog.
---

# Visual Anti-AI-Slop Audit

Run a systematic, full-surface visual audit of any application to uncover AI-generated UI/UX anti-patterns, produce an illustrated evidence report, and align with the user on rule updates and fixes before editing code or rules.

## When to Use

- The user asks to audit a project's UI, forms, layouts, or visual polish for "AI slop".
- After shipping a major feature set, plugin, or settings overhaul to catch layout collisions, clipping, token drift, or redundant chrome across every reachable screen.
- When iterating on a global or project-level Anti-AI-Slop rule (`~/.config/rulebook/rules/anti-ai-slop.md` or `.rules/`).

## Step-by-Step Procedure

### 1. Ground on Current Rules & Design System
- Read the active Anti-AI-Slop rule (if present in global or project Rulebook rules) and any project-local design system or layout rules (`.rules/`, `DESIGN.md`, token definitions).
- Identify the project's UI stack (Web/Playwright/Vite, macOS SwiftUI/AppKit, Electron, iOS/Android, TUI) and its official product name and branding boundaries.

### 2. Catalog Every Reachable Surface
Build a complete manifest of every user-visible surface in the project—do not sample only 2–3 happy-path screens:
- **Entry & Auth:** Boot/splash screens, sign-in/registration, onboarding/setup wizards.
- **Primary Views & Sub-Tabs:** Every route, top-level page, sub-tab, and nested section (including all Settings tabs and plugin/extension pages).
- **Modals, Sheets & Composers:** Dialogs, creation forms, popovers, and inspector drawers.
- **Stress & Edge States:**
  - Empty, disconnected, or unconfigured states.
  - Multi-pane, split-view, and docked-drawer combinations (e.g., left rail + inspector + right drawer open simultaneously).
  - Compact/narrow window widths alongside standard desktop widths.

### 3. Capture Deterministic Screenshots
Write a lightweight, isolated capture harness in a temporary scratch directory—never polluting the repository—and save sequentially numbered PNGs (`01-<surface>.png`, `02-<surface>.png`, …):
- **Web apps:** Use headless Playwright/Chromium (or a live browser session when authentication is required) to visit every route, tab, and modal at desktop (e.g. `1440×900`) and compact/split viewports.
- **macOS SwiftUI/AppKit apps:** Compile a thin offscreen `NSHostingView` + `NSWindow` snapshot runner linking the project's build modules and capturing `bitmapImageRepForCachingDisplay` PNGs for every view, sheet, and tab, resetting persistent dock/overlay state between independent captures while also testing docked + drawer stress states.
- **Mobile / TUI:** Use simulator screenshots or deterministic terminal-to-PNG renders.

### 4. Inspect Every Screenshot Visually
Inspect every captured PNG directly (in parallel batches) and evaluate each screen against these core Anti-AI-Slop invariants, noting **both** violations of existing rules and **new rule gaps**:
1. **Visual Hierarchy, Badge Budget & Token Fidelity:** Badge soup (>1 status + 1 category per row), passive tags styled like buttons, uppercased/end-truncated technical IDs, rogue per-sheet radii/colors, or repeating table rows flooded with solid primary CTAs.
2. **Chrome Budget, Single Affordances & Smart Pagination:** >2 stacked local toolbars, duplicate dismiss/back or refresh buttons, active search/filter bars when disconnected, leaked template placeholders (`#ROOM`, `#none`), active `Previous Step` on `Step 1`, unexplained disabled CTAs, strikethrough checklists, wrong menu icons (`⇅` instead of `▾`), or `Page 1 / 1` bars over dead space.
3. **Multi-Pane Space Negotiation & Responsive Collapse:** Docked panels overlaying sibling stages instead of shrinking bounds, multi-rail crush leaving <480px primary width, collapsed edge strips still visible beside open rails, echo inspectors repeating page titles, edge-clipped grid columns/toggles, or mid-card/mid-baseline slicing.
4. **Forms, Structured Inputs & Control Grammar:** Unlabeled placeholder-only fields, comma/semicolon-delimited text inputs instead of chips/rows, >40-char cluttered placeholders, raw enum slugs in pickers, mixed switch/checkbox/badge boolean styles, ambiguous single toggles where the `Off` state isn't obvious, or dishonest lock states.
5. **Media/3D Fallbacks & Anchored Overlays:** Empty black 3D/canvas frames, raw filename strings (`foo.webp`), blank color squares, disembodied speech/coaching bubbles overlapping controls, or bubbles echoing active toasts verbatim.
6. **Human-First Strings & Z-Layer Cleanliness:** Leaked transport IDs, 40-char SHAs, internal renderer/ABI debug labels, deprecated product names, or floating composers/toasts colliding with headers/footers.

### 5. Produce the Audit Report & Alignment Questions (Do Not Mutate Rules Yet)
1. **Create an illustrated Markdown report** containing:
   - A visual carousel or gallery embedding the highest-signal offender screenshots.
   - Grouped findings split into **New Rule Gaps** vs. **Existing Rule Violations**.
   - A complete numbered table indexing every captured screenshot with clickable links and concise per-screen findings.
2. **Present numbered Alignment Questions with Proposed Answers** in the response (one per new rule dimension or major UX decision) so the user can quickly approve all or adjust specific items.
3. **Wait for user confirmation** before:
   - Updating canonical global or project rules (e.g., via Rulebook sync), and/or
   - Generating or executing the prioritized UI fix backlog.
