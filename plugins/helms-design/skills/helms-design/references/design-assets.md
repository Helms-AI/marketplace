# Find and use Helms AI artwork

Start with the product slug. If the request describes an idea, search by subject, character or action. For example, “a passenger replying to a message” points to Agent Bus. A question about routing through a terminal points to Harness Router.

## Choose a source

- **Local checkout.** If `~/GitHub/helms-ai/design-assets` exists, read its instructions and README. Inspect the visual index, then search `manifest.json`. Check the revision against the current site checkout before replacing anything.
- **GitHub.** With access to the private `Helms-AI/design-assets` repository, open the README on the default branch. Read `manifest.json` at that same revision through GitHub or an authenticated connector. Follow the relative artwork and source paths in the matching entry.
- **Public references.** If the library is unavailable, continue with the product's existing files. Compare [helms.ai](https://helms.ai/), [Agent Bus](https://agent-bus.helms.ai/), [Harness SPI](https://harness-spi.helms.ai/) or [sbx](https://sbx.helms.ai/). Use the visible behavior and composition for inspiration. Distinguish a public reference from a verified master.

## Search the catalog

Run these read-only queries in a local clone or apply the same filters to the GitHub file.

```sh
cd ~/GitHub/helms-ai/design-assets
jq '.identities[] | select(.slug == "agent-bus")' manifest.json
jq -r '.identities[] | select([.description,.logoDescription,.demo.keywords[]] | join(" ") | test("terminal|compass|Claude"; "i")) | [.slug, .assets.poster.path, .demo.file, .demo.function] | @tsv' manifest.json
```

Read the description, inspect the matching artwork and follow `demo.file` to the named function for the scene. The `actions` list identifies what the visitor can try. The `destination` entry maps the product's shipped files to asset roles. The `portfolio` entry maps the corresponding helms.ai files. Join the destination repository path and filename, then look up that filename's role in `assets` to find the original and its SHA-256 digest. Use the owning checkout to understand any newer or intentionally adapted version.

## Reuse or develop a concept

For an existing product, preserve the approved identity and choose the correct variant. Use a small icon for a favicon, a mark beside live text, an illustrated badge where details remain legible and a light or dark lockup for the corresponding background. Use the poster as a motion fallback, the wide background behind live copy and the social image for shared links.

For a new product, compare the closest examples for composition, proportions and the action shown in orange. Create an original concept around the product's own task. Products named for agents use the Helms AI homepage characters. Harness products put those characters inside a terminal. Keep proposals separate from approved artwork until the owner approves the design.

For implementation, copy only the needed assets into the owning source tree. Keep the local hero loader, stylesheet, matching motion chunk, license notices and poster together. Preserve useful existing diagrams and controls. Keep private repository links, paths, credentials and review files out of public pages. Use the [visual checks](visual-checks.md) before reporting the result.
