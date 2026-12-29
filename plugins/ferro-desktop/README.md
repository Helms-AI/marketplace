# Ferro Desktop

Use native accessibility to inspect Mac applications, search accessible web pages and act on selected controls. The launcher supports Apple Silicon Macs and experimental Linux ARM64 desktops. The universal plugin includes manifests for Claude Code, Codex, Cursor, Antigravity and Agent Plugins clients. No runtime download or compiler is required.

Install with `/plugin install ferro-desktop --marketplace Helms-AI/marketplace` in Claude Code, or use `codex plugin add ferro-desktop@helms-ai` after registering that marketplace in Codex.

On Windows x64, use the bundled native executable from the plugin directory.

~~~powershell
.\runtime\ferro-desktop-windows-x86_64.exe help --json
.\runtime\ferro-desktop-windows-x86_64.exe list-apps
.\runtime\ferro-desktop-windows-x86_64.exe list-windows --app notepad.exe
~~~

For a native Windows MCP client, use `mcp.windows.json` with the plugin
directory as the working directory. If your client uses a different working
directory, set the command to the absolute path of the executable with
`mcp` as its single argument. The default shell launchers target macOS and
Linux. On Windows, start with `desktop_list_apps` and `desktop_list_windows`.
Confirm the executable name, PID, process instance, title and window ID.
Pass `app` and `window_id` to `desktop_snapshot` or `desktop_find`.

~~~powershell
$driver = ".\runtime\ferro-desktop-windows-x86_64.exe"
& $driver snapshot --app msedge.exe --window-id $windowId --include-bounds --max-depth 40
& $driver find --app msedge.exe --window-id $windowId --role link --name "Open receipt" --exact --first
~~~

Set `$windowId` to the verified ID before running these examples. UI Automation
reads accessible controls in one window. Inspect `data.complete` and increase
the depth if the tree stops before the page. Prefer role and name together
when a link and its text have the same name. Use `--count` to disambiguate
matches. Searching can read non-password field contents.

Use the same session for CLI and MCP reads. For example, after checking
the window ID, read the live rectangle of the review link.

~~~powershell
$reply = & $driver --session review find --app msedge.exe --window-id $windowId --role link --name "Open receipt" --exact --first | ConvertFrom-Json
if ($reply.ok -and $reply.data.match.ref_id) {
    $target = $reply.data.match.ref_id
    & $driver --session review get $target --property bounds
    & $driver --session review is $target --property enabled
}
~~~

Pass `--session review mcp` to the server for interoperability, or set
`FERRO_DESKTOP_SESSION`. Use `desktop_get` and `desktop_is` with `ref_id` and
`property`. Check `data.live` for bounds and `data.applicable` for states.
An unnamed server keeps its own references in memory. The CLI default
and named sessions save identity digests and window, process and snapshot
metadata under the volatile current-user registry key
`HKCU\Software\FerroDesktopSessions`. No field contents are saved.
References expire after 15 minutes. A complete snapshot or non-count
search replaces the previous record for that session. Refresh on
`STALE_REF` or `SNAPSHOT_NOT_FOUND`. For a confirmed, writable text field in
that session, use `set-value REF VALUE` or `clear REF`. The MCP equivalents
are `desktop_set_value` with `ref_id` and `value`, and `desktop_clear` with
`ref_id` alone. Use test data and keep secrets out of arguments. The
provider can focus the field. No typing or clipboard fallback is used.

Check `data.disposition.delivery` and verify the application outcome
separately. A matching field value cannot confirm that the app saved
the change. If delivery is uncertain, inspect the field before deciding
whether another action is appropriate. For a visible, enabled checkbox, inspect
`is REF --property checked` and confirm `data.applicable`. Choose
`check REF` or `uncheck REF` for an explicit target. Use `toggle REF`
only when inversion is intended. MCP accepts `ref_id` on `desktop_check`,
`desktop_uncheck` and `desktop_toggle`. Use the same session throughout.

Read `data.post_state`, `data.steps` and `data.disposition`. An already
satisfied request skips delivery. Three-state controls can produce two
application events. Refresh state after a failure and never replay an
uncertain toggle.

On Windows and Linux, check `is REF --property expanded` first.
When `data.applicable` is true, use `expand REF` or `collapse REF`.
The MCP tools `desktop_expand` and `desktop_collapse` take `ref_id` and
optional `timeout_ms`. The CLI accepts `--timeout-ms 500`. The default
enablement wait is 5000 ms. Zero checks immediately. A popup can take
focus. Read `data.post_state` and `data.disposition`. An already satisfied
request skips delivery. Never replay a request with uncertain delivery.

Use `click REF` or `desktop_click` with `ref_id` on an enabled, visible
button or link. This requests a semantic action without moving the pointer.
It can navigate or open a window. A successful call reports
`delivered_unverified`. Check the resulting title or take a new snapshot
before continuing. Never automatically replay the action.

Keyboard focus can bring another window forward. With the user's permission,
run `--session review --headed focus REF` or start the server with
`--session review --headed mcp` and call `desktop_focus` with `ref_id`.
The default server denies focus changes. A tool call cannot override the
process policy. Inspect `data.steps` for verified focus. Windows physical
pointer input, typing, screen capture and embedded libraries remain open.

On Linux ARM64, use AT-SPI 2, GLib, GObject, libX11, libXrandr, libXtst and libXext in the logged-in desktop. Check desktop_version and tools/list or run `./runtime/ferro-desktop help --json`. Use desktop_list_apps then desktop_list_windows. Check the PID and title, and pass the selected id as window_id to desktop_snapshot or desktop_find. If a window closes, discover its replacement before retrying. Use desktop_find to search by role, name or text. Confirm the ancestor path before acting. Count-only queries preserve existing references. Other complete searches replace them and can include editable values. In Firefox ESR check the window title and locate the intended webarea before acting. Choose links or buttons that advertise Click. Use desktop_check or desktop_uncheck for a specific checkbox state. Only use desktop_toggle to invert it once. Never replay an uncertain action. Inspect checked, enabled and editable states with desktop_is. Pass a current reference to desktop_click, desktop_set_value or desktop_clear. Verify the outcome before continuing. Use desktop_get for authorized reads. Never automatically repeat an uncertain action. Focus changes require explicit authorization and --headed. CLI and MCP share the latest complete snapshot for 15 minutes with --session NAME. Anonymous MCP references stay on one connection.

On Windows x64, run `list-displays` or call `desktop_list_displays`
without arguments. Inspect `data[]` for monitor IDs, primary status,
physical pixel bounds and scale (effective DPI divided by 96). Origins
can be negative. Refresh the list after a monitor or scale change.
The command reads geometry without capturing the screen.

To scroll by an amount on macOS, choose a `scrollarea` reference that
advertises `Scroll`. Run `scroll REF --direction down --amount 3` or call
`desktop_scroll` with `ref_id` and optional `direction`, `amount` and
`timeout_ms`. Directions are up, down, left and right. Defaults are down,
three units and 5000 ms of preflight. Use 1 to 1000 units. The embedded
action is `AD_ACTION_KIND_SCROLL` with `scroll.direction` and `scroll.amount`.
At a viewport edge the action may be accepted without observed movement.
If delivery is unverified, inspect fresh bounds before deciding to retry.

On macOS, use `scroll-to REF --timeout-ms 3000` or call
`desktop_scroll_to` with `ref_id` and optional `timeout_ms` in the same
session as the snapshot. The preflight budget defaults to 5000 ms.
Zero checks immediately. The embedded action is `AD_ACTION_KIND_SCROLL_TO`.
Accessibility must already be available. Ferro uses AXScrollToVisible
or the enclosing scroll area's accessible scrollbars and page actions.
It checks live clipping bounds without moving the pointer or clicking.
Look for `scroll_to_visible_verified` in `data.steps`. If verification
fails after delivery, refresh the snapshot before deciding whether to retry.

On Windows, choose the viewport whose snapshot advertises `Scroll`. Run
`scroll REF --direction down --amount 3` or call `desktop_scroll` with
`ref_id` in the same session. Directions are up, down, left and right.
Each unit is a small UI Automation step. The defaults are down, three steps
and a 5000 ms timeout. Use 1 to 1000 steps and set `--timeout-ms` or
`timeout_ms` to bound new attempts. A native call in progress can finish later.

A background WPF viewport can take focus. Use `--headed` before the command
or `mcp` only when activation is allowed. Check `data.steps[0].verified` for
a changed scroll percentage or bounds. At an edge, delivery may have no
visible effect. On partial delivery check `error.details.completed_steps`
and refresh the viewport before deciding whether to continue.

On Windows, use `scroll-to REF --timeout-ms 3000` or call
`desktop_scroll_to` with `ref_id` and optional `timeout_ms`. Use the same
named session as the original snapshot or search. Check `data.steps` and
`data.disposition`. The driver prefers UI Automation ScrollIntoView.
If the control lacks that pattern, it looks for a scrolling ancestor
in the same process and adjusts its scroll percentage. A fully visible
target can skip that adjustment. WPF can activate the window during
a scroll. If the window is in the background, use `--headed scroll-to`
or start `--headed mcp` only with permission to activate it. Refresh
bounds after scrolling and inspect the page before retrying an uncertain
delivery.

On Linux X11, start `--headed mcp` with permission to show the blue
screen rim throughout the session, including idle time. For authorized
physical movement, call `desktop_mouse_move` with `xy` as a string or run
`--headed mouse-move --xy 420,300`. Use X11 root pixels. The pointer and
halo glide together. Check the verified whole-pixel position at `data.x`
and `data.y`. A button press, unexpected motion or a modifier can interrupt
the glide. Do not automatically retry interrupted input. The CLI holds
the glow for at least five seconds. Requires XTEST and Shape 1.1 with
24-bit color. Wayland physical input is unsupported.

On Linux X11, prefer `scroll-to` to reveal a specific control through AT-SPI.
For physical wheel input, confirm that the intended viewport is active,
uncovered and advertises `Scroll`. Use the same session to find a
`scrollarea` and run `--headed scroll REF --direction down --amount 3`.
For MCP, start `--headed mcp` and call `desktop_scroll` with `ref_id`.
The optional arguments are `direction` (up, down, left or right), `amount`
(1 to 1000 notches) and `timeout_ms` (default 5000).

This moves the system pointer to the center and can change focus. Only
enable headed input with permission. XTEST and Shape 1.1 with 24-bit color
are required. The blue pointer halo and screen border remain for at least
five seconds. Allow time for that feedback in addition to the input budget.
A successful delivery is unverified. Inspect the viewport before continuing.
If interrupted, check `error.details.physical_delivery_started` and
`delivered_clicks`. Do not replay a partially delivered request.
Wayland sessions do not offer this physical route.

On Linux, reveal a control with `scroll-to REF --timeout-ms 2500` or call
`desktop_scroll_to` with `ref_id` and optional `timeout_ms`. Obtain a
qualified reference from `snapshot` or `find`. Use the same named session
to switch between CLI and MCP. Already visible targets return `skipped`.
The driver uses AT-SPI without clicking, moving the pointer or requesting
keyboard focus. If a viewport crosses the edge of a display, bring it
fully on-screen before retrying. Check fresh bounds after scrolling.
If delivery is uncertain, inspect the page before sending another action.

On Linux X11 with RandR 1.5, use `list-displays` or call
`desktop_list_displays` without arguments. Read `data[]` for monitor IDs,
primary status and pixel bounds. The scale field defaults to 1. Verify
scaling separately before converting coordinates. Native Wayland display
inventory is unavailable. Listing monitors does not capture pixels.

On Windows and Linux, run `list-surfaces [--app NAME]` or call
`desktop_list_surfaces` with an optional `app`. Omit it for the focused app.
Check the PID before acting. A sheet can share its window ID. Windows also
reports focus, and Linux associates open menus with the owning window.
Treat `unclassified` as unknown. Listing preserves existing references.
Refresh the snapshot after navigation before choosing a new target.

On Windows and Linux, use `wait 200` for a fixed delay or
`wait --app NAME --text Ready --timeout 5000` to poll accessible content.
Add `--count 0` to wait for absence. Use `--window TITLE` instead of
`--text` for a title substring. In MCP use `desktop_wait` with `ms` or
with `app`, one of `text` and `window`, optional `timeout` and an optional
exact `count` for text. A successful text wait replaces session references,
even for zero matches. Use a non-null `data.ref` from the new snapshot.
Timeout leaves the previous snapshot in place.

To check current state, use `wait --app NAME --menu --timeout 3000`
or `--menu-closed`. In MCP pass `menu: true` or `menu_closed: true` to
`desktop_wait`. Prefer an explicit app to avoid ambiguity about focus.
To observe a change, start `wait --app NAME --event surface-appeared`
or `--event surface-dismissed` before the action. Inspect
`data.event.surface` for `menu` or `sheet`. An existing dialog does
not count as a new appearance. A closed menu does not imply a closed dialog.

Start an event wait before the change. For example, run
`wait --event window-opened --app NAME --window "Export" --timeout 5000`.
Other shared events are `app-launched`, `app-terminated`, `window-opened`,
`window-closed` and `focus-changed`. In MCP pass `event`, optional `app`
and `timeout` to `desktop_wait`. Window and focus events also accept
`window_id` and an exact `window` title. Check `data.target_unresolved`
before claiming a close or exit. It means the app was already absent.
A rename alone does not open or close a window. For `window-closed`,
the title filter and reported title use the first observation of that
window during the wait, including windows that appear after the wait starts.
Event waits retry temporary read failures within the original deadline.
A failed read cannot establish a baseline or prove a dismissal. Check
`error.details.last_error` on timeout for the last transient failure.
Permission denials and explicit retry refusals stop the wait. No action is replayed.
Polling may miss brief transitions. A timeout cannot prove nothing happened.

Use `wait --element "$REF" --predicate enabled --timeout 3000` in the
same session to observe a control without sending input. MCP accepts
`element`, `predicate` and `timeout`. The default predicate is `exists`.
Use `visible` for visibility, `value` with `--value TEXT` for exact field
contents, or `actionable` with `--action click|set-value|clear` for a
read-only capability check. A successful probe does not guarantee later
delivery. Windows and Linux cannot deliver `type`. Value replies omit
contents, but the caller's command line and logs can expose the argument.
Keep secrets out of wait requests. Refresh stale references before retrying.

Refresh Linux references created before 0.35.0. A page title change
alone no longer invalidates a reference. The process instance, window
and target accessibility paths, position in the reference list, role
and name must still match. Take a new snapshot after navigation.

To inspect a Linux reference after layout changes, run `get REF --property bounds`.
Use the screen rectangle only when `data.live` is true. Read current flags with
`get REF --property states`. For a specific condition, use `is REF --property expanded`
or `is REF --property selected`. Check `data.applicable` before using `data.result`.
In MCP, pass the same property and `ref_id` to `desktop_get` or `desktop_is`.

For a shorter Linux tree, try `snapshot --app NAME --max-depth 2 --include-bounds`.
The window is level 0. Unnamed layout groups can share a level with their children.
A node with `children_count` has more content. Increase the depth to inspect it.
Use `--skeleton` to cap depth at 3, `--interactive-only` or `-i` to omit passive
leaves and `--compact` to collapse redundant layout groups. Screen bounds may
be absent. Check `available_actions` before acting. A collapsed group can have
a read-only reference. For `desktop_snapshot`, pass an integer `max_depth`
(0–50) and booleans `include_bounds`, `interactive_only`, `compact` and `skeleton`.

The remaining examples apply to macOS. Run the bundled CLI from the plugin directory.

~~~sh
./runtime/ferro-desktop --help
./runtime/ferro-desktop help find --json
./runtime/ferro-desktop help call get_window_state --json
./runtime/ferro-desktop version
./runtime/ferro-desktop permissions
./runtime/ferro-desktop list-windows --app "$app"
./runtime/ferro-desktop list-surfaces --app "$app"
./runtime/ferro-desktop find --app "$app" --window-id "$window" --role checkbox
~~~

Use `help --all` for the expanded manual or `help --json` for the complete catalog. Each JSON entry maps CLI usage and example arguments to its MCP input schema when applicable. Replace all example targets with verified live values. Inspect possible UI changes and capture scope before running anything.

For repeated labels, find a named group and pass its reference to `find --root "$section" --role link` or `snapshot --root "$section" --include-bounds`. MCP uses `root` in place of `app` and `window_id`. Named groups are read-only.

For a standalone MCP client, launch the absolute path to runtime/ferro-desktop with the argument mcp and use stdio. The MCP server runs with its host’s permissions. Only connect trusted clients. Accessibility access is needed for control operations. Screen Recording access can affect window title availability. No command requests grants.

Use the same --session NAME on both processes for a deliberate CLI and MCP handoff. Named sessions and CLI snapshots use a per-user reference cache with 15-minute expiry. A session name is not an authorization credential. Check the outcome before retrying an action.

This is an early macOS build. WebKit fixture tests exercise form submission and navigation. Other browsers and providers still require verification. See the [source and full command table](https://github.com/Helms-AI/ferro-desktop) and [parity inventory](https://github.com/Helms-AI/ferro-desktop/blob/main/docs/parity.md).

For Cua-style window discovery use `list_windows` with a positive `pid` or an `app` filter and optional `on_screen_only`. Without filters it can disclose titles across applications. For Cua-style installed and running app discovery, use `list_apps` or `./runtime/ferro-desktop call list_apps '{}'`. This lists application paths across the desktop. Use `desktop_list_apps` with an app filter for narrower running-app queries. Use `desktop_list_windows` for the qualified window IDs used by other Ferro tools.

Use `./runtime/ferro-desktop list-displays` for active displays in points. For the main display or pointer position, pass `{"metadata_only":"display"}` or `{"metadata_only":"pointer"}` to `get_desktop_state`. These calls take no screenshot.

Native macOS arm64 clients can include `include/agent_desktop.h` and link `runtime/libferro_desktop.dylib` with the runtime directory in their runpath. The embedded subset covers ABI major 7 version checks, adapter lifetime, thread-local errors, running applications, exact window lists, display lists and PNG captures. Only the subset declared in the bundled header is available. Keep the window list alive while passing its borrowed records to `ad_screenshot_window_exact`. Release image buffers with `ad_image_buffer_free`. Free the list after reading its borrowed records.

For accessibility-only browsing call `get_window_state` with numeric `pid` and `window_id`, `include_screenshot: false`, no file destination and `tree_format: "both"`. The default also captures a PNG. Filter by `query` and check `truncated`. Use `ref_id` on supported controls with desktop actions. URLs, labels and field contents may be sensitive.

The Cua-style `click` and `set_value` tools accept an `element_token` from the latest `get_window_state` accessibility read for the window. Pass its `ui_tree_revision` and keep the same JSON `session` label if supplied. Use `call click` or `call set_value` for these forms on the CLI. Only single background accessibility presses and editable string fields are supported. Verify each effect before continuing.

## Visible control

On macOS, keep `ferro-desktop --headed mcp` running for a continuous
blue rim on each display, including while waiting for the next request.
The cursor glides between targets and rests at the last target during
idle time. Close stdin to end the session. The glow lasts at least five
seconds. Separate CLI processes have independent indicators.

For one macOS action, use `--headed` before `click`, `focus`, `set-value` or `scroll-to`
for a visible demonstration. A blue outline and cursor halo mark the
target for at least five seconds. The command waits for that interval.
Web content uses the page bounds clipped to its window. A covered window
stays behind other apps. Feedback requires visible bounds and a main-thread
AppKit host. Background actions keep their short indicator.

To point out controls without opening them, take one snapshot of the
intended window and pass 1 to 32 visible references in order. For example,
run `ferro-desktop --session tour --headed highlight "$FIRST" "$SECOND"`.
With `--headed mcp`, call `desktop_highlight` with `ref_ids` as a string
array. The halo visits one target per second inside one continuous border.
Short CLI sequences hold the last target until five seconds have elapsed.
Allow extra time for accessibility resolution. Highlighting sends no
clicks, key events or scrolls and leaves the physical pointer alone.

Physical movement requires explicit consent and a host started with
`--headed mouse-move --xy X,Y` or `--headed mcp`. The default plugin denies
physical movement. Use `list-displays` to check global point coordinates.
Moving the mouse or pressing a button interrupts the glide. Check the returned disposition
before continuing. Never repeat an uncertain delivery automatically.

## Disclosure controls

Find a reference advertising Expand or Collapse. For WebKit details elements
use the parent group of the summary. Call `desktop_expand` or
`desktop_collapse` with `ref_id` and an optional `timeout_ms` for enablement
(default 5000, zero checks once). Repeated requests skip delivery when the
state already matches. Refresh the snapshot before targeting newly visible
children. Inspect the disposition before considering another action.

For Cua inventory queries, include `include/cua_driver_abi.h` and link the same library. Create a driver with empty options. Use `cua_driver_list_tools_json_v1` to discover the three supported read-only tools. Desktop state requires `metadata_only` set to `display` or `pointer`. Keep callback context alive until completion. Release each operation and free both callback buffers independently. The host can bind standard-mode inventory sessions with explicit lifetime and idle limits. The three session APIs are host-only. No desktop control is exposed through this library interface.

Use `ferro-desktop --session demo status` or `desktop_status` on the same named session to check permissions and the latest snapshot ID and reference count. Anonymous MCP reports only the current connection's snapshot. Status does not refresh stale references. Embedded clients can call `ad_status` and release the JSON with `ad_free_string`.

Call `desktop_list_surfaces` with an exact app name to inspect open menus, sheets, popovers and alerts. The IDs are observation paths. Reinspect after a UI change and use an actionable snapshot reference for controls.

### Large accessibility trees

Use `desktop_snapshot` with `skeleton: true` and `interactive_only: true` to find controls and truncated branches. Expand a branch by passing its `ref_id` as `root` on the same connection. Check `available_actions` before acting. For CLI use `snapshot --app "$APP" --skeleton -i` followed by `snapshot --root "$REF"` in the same session. Add `--compact` or MCP `compact: true` to flatten empty wrappers without geometry.

### Choose a snapshot surface

Use `snapshot --app "$APP" --surface sheet` or pass `surface` to `desktop_snapshot`. Choose `window`, `focused`, `sheet`, `popover` or `alert` for window content. Use `menu` or `menubar` for application menus. Menu snapshots omit the window field and allow inspection only. Omit the surface when drilling into a `--root` reference. A closed menu invalidates its references.

Check `complete` before concluding that a control is missing. If false, inspect `nodes_observed` and `subtree_truncated` and narrow the next request. A requested depth boundary uses `children_count` and can still be complete.

### Wait without sending input

Use `desktop_wait` with `element` set to a qualified reference in the same session. Choose `exists`, `enabled`, `visible`, `actionable` or `value` as the predicate. For actionable checks specify the intended action. Value checks report character counts. Inspect `observed` before acting. For menu state set `menu` or `menu_closed` and supply the app name.

Start lifecycle waits before the change. For example, use `wait --app "$APP" --event window-opened --window "Export" --timeout 5000`. Check `target_unresolved` on disappearance. A timeout cannot prove that a transient event never happened.

### Embedded reference actions

On macOS arm64, use the bundled agent_desktop.h with libferro_desktop.dylib. Create the adapter in the snapshot session, zero-initialize AdAction and use ad_execute_by_ref_timeout with a qualified reference. Supported semantic routes include check, uncheck, toggle, expand, collapse, click, focus, set-value and clear. Headed actions and automatic focus fallback are unavailable. Inspect the delivery disposition before deciding whether to retry and release all returned JSON with ad_free_string.
