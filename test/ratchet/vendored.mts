// Vendored plugins are built and tested in their own repositories. vendor.yml
// refuses a source whose tests fail, so no Marketplace test loads this code.
const marker = /^(plugins\/[^/]+\/)\.vendored-from$/;

export interface VendoredPlugins {
  readonly roots: ReadonlySet<string>;
  owns(path: string): boolean;
}
export function vendoredPlugins(inventory: Iterable<string>): VendoredPlugins {
  const roots = new Set<string>();
  for (const path of inventory) {
    const root = marker.exec(path)?.[1];
    if (root) roots.add(root);
  }
  return { roots, owns: (path) => roots.has(/^plugins\/[^/]+\//.exec(path)?.[0] ?? '') };
}
/** Changes inside a vendored plugin that did not arrive with a new source marker. */
export function handEdits(vendored: VendoredPlugins, changed: readonly string[]): string[] {
  const updated = vendoredPlugins(changed);
  return changed.filter((path) => vendored.owns(path) && !updated.owns(path));
}
