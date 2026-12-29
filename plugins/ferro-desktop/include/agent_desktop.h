#ifndef FERRO_DESKTOP_DISPLAY_H
#define FERRO_DESKTOP_DISPLAY_H
#include <stdbool.h>
#include <stdint.h>
#include <stddef.h>
#ifdef __cplusplus
extern "C" {
#endif

typedef enum AdResult {
    AD_RESULT_OK = 0,
    AD_RESULT_ERR_PERM_DENIED = -1,
    AD_RESULT_ERR_ACTION_FAILED = -4,
    AD_RESULT_ERR_ACTION_NOT_SUPPORTED = -5,
    AD_RESULT_ERR_SNAPSHOT_NOT_FOUND = -13,
    AD_RESULT_ERR_ELEMENT_NOT_FOUND = -2,
    AD_RESULT_ERR_PLATFORM_NOT_SUPPORTED = -8,
    AD_RESULT_ERR_APP_NOT_FOUND = -3,
    AD_RESULT_ERR_STALE_REF = -6,
    AD_RESULT_ERR_TIMEOUT = -9,
    AD_RESULT_ERR_AMBIGUOUS_TARGET = -15,
    AD_RESULT_ERR_WINDOW_NOT_FOUND = -7,
    AD_RESULT_ERR_INVALID_ARGS = -10,
    AD_RESULT_ERR_INTERNAL = -12,
    AD_RESULT_ERR_APP_UNRESPONSIVE = -16
} AdResult;
/* The implemented subset uses agent-desktop ABI major 7 layouts.
 * Check for each optional symbol before use. */
#define AD_ABI_VERSION_MAJOR 7
uint32_t ad_abi_version(void);
AdResult ad_init(uint32_t expected_major);
struct AdAdapter;
struct AdAppList;
struct AdExactWindowList;
typedef struct AdAppInfo {
    const char *name;
    uint32_t pid;
    const char *bundle_id;
} AdAppInfo;
/* List entries and their strings are borrowed until the corresponding free. */
AdResult ad_list_apps(const struct AdAdapter *adapter, struct AdAppList **out);
uint32_t ad_app_list_count(const struct AdAppList *list);
const struct AdAppInfo *ad_app_list_get(const struct AdAppList *list, uint32_t index);
void ad_app_list_free(struct AdAppList *list);
#define AD_EXACT_SURFACE_INFO_VERSION 2
#define AD_EXACT_SURFACE_INFO_SIZE 48
struct AdExactSurfaceList;
typedef struct AdSurfaceInfo {
    const char *kind, *title;
    int64_t item_count;
} AdSurfaceInfo;
typedef struct AdExactSurfaceInfo {
    uint32_t version, size;
    const char *id;
    AdSurfaceInfo surface;
    const char *unclassified;
} AdExactSurfaceInfo;
size_t ad_exact_surface_info_size(void);
AdResult ad_list_surfaces_exact(const struct AdAdapter *adapter, uint32_t pid, struct AdExactSurfaceList **out);
uint32_t ad_exact_surface_list_count(const struct AdExactSurfaceList *list);
/* Borrowed until list release. item_count is -1 when unspecified. */
const struct AdExactSurfaceInfo *ad_exact_surface_list_get(const struct AdExactSurfaceList *list, uint32_t index);
void ad_exact_surface_list_free(struct AdExactSurfaceList *list);
struct AdDisplayList;
typedef struct AdRect { double x, y, width, height; } AdRect;
#define AD_DISPLAY_INFO_VERSION 1
#define AD_DISPLAY_INFO_SIZE 64
typedef struct AdDisplayInfo {
    uint32_t version, size;
    const char *id;
    AdRect bounds;
    bool is_primary;
    double scale;
} AdDisplayInfo;

#define AD_EXACT_WINDOW_INFO_VERSION 2
#define AD_EXACT_WINDOW_INFO_SIZE 96
#define AD_MAX_STRING_BYTES (1024 * 1024)
typedef struct AdWindowInfo {
    const char *id, *title, *app_name;
    uint32_t pid;
    AdRect bounds;
    bool has_bounds, is_focused;
} AdWindowInfo;
typedef struct AdExactWindowInfo {
    uint32_t version, size;
    AdWindowInfo window;
    const char *process_instance;
    bool accessible;
} AdExactWindowInfo;
AdResult ad_list_windows_exact(const struct AdAdapter *adapter, const char *app_filter,
                               bool focused_only, struct AdExactWindowList **out);
uint32_t ad_exact_window_list_count(const struct AdExactWindowList *list);
const struct AdExactWindowInfo *ad_exact_window_list_get(const struct AdExactWindowList *list, uint32_t index);
void ad_exact_window_list_free(struct AdExactWindowList *list);
typedef enum AdScreenshotKind { AD_SCREENSHOT_KIND_SCREEN = 0, AD_SCREENSHOT_KIND_FULL_SCREEN = 2 } AdScreenshotKind;
typedef struct AdScreenshotTarget { int32_t kind; uint64_t screen_index; } AdScreenshotTarget;
typedef enum AdImageFormat { AD_IMAGE_FORMAT_PNG = 0, AD_IMAGE_FORMAT_JPG = 1 } AdImageFormat;
struct AdImageBuffer;
AdResult ad_screenshot(const struct AdAdapter *adapter, const AdScreenshotTarget *target, struct AdImageBuffer **out);
AdResult ad_screenshot_window_exact(const struct AdAdapter *adapter, const AdExactWindowInfo *window, struct AdImageBuffer **out);
/* Bytes are borrowed until the caller frees the image. */
const uint8_t *ad_image_buffer_data(const struct AdImageBuffer *image);
uint64_t ad_image_buffer_size(const struct AdImageBuffer *image);
uint32_t ad_image_buffer_width(const struct AdImageBuffer *image);
uint32_t ad_image_buffer_height(const struct AdImageBuffer *image);
AdImageFormat ad_image_buffer_format(const struct AdImageBuffer *image);
double ad_image_buffer_scale_factor(const struct AdImageBuffer *image);
void ad_image_buffer_free(struct AdImageBuffer *image);

struct AdAdapter *ad_adapter_create(void);
struct AdAdapter *ad_adapter_create_with_session(const char *session);
void ad_adapter_destroy(struct AdAdapter *adapter);
/* Nonprompting preflight. Free the returned status string with ad_free_string. */
AdResult ad_check_permissions(const struct AdAdapter *adapter);
AdResult ad_status(const struct AdAdapter *adapter, char **out);
typedef enum AdSnapshotSurface {
    AD_SNAPSHOT_SURFACE_WINDOW = 0,
    AD_SNAPSHOT_SURFACE_FOCUSED = 1,
    AD_SNAPSHOT_SURFACE_MENU = 2,
    AD_SNAPSHOT_SURFACE_MENUBAR = 3,
    AD_SNAPSHOT_SURFACE_SHEET = 4,
    AD_SNAPSHOT_SURFACE_POPOVER = 5,
    AD_SNAPSHOT_SURFACE_ALERT = 6,
    AD_SNAPSHOT_SURFACE_DESKTOP = 7,
    AD_SNAPSHOT_SURFACE_TASKBAR = 8,
    AD_SNAPSHOT_SURFACE_SYSTEM_TRAY = 9,
    AD_SNAPSHOT_SURFACE_QUICK_SETTINGS = 10,
    AD_SNAPSHOT_SURFACE_NOTIFICATION_CENTER = 11,
    AD_SNAPSHOT_SURFACE_TOOLBAR = 12,
    AD_SNAPSHOT_SURFACE_DOCK = 13,
    AD_SNAPSHOT_SURFACE_SPOTLIGHT = 14,
    AD_SNAPSHOT_SURFACE_MENU_BAR_EXTRAS = 15,
    AD_SNAPSHOT_SURFACE_SYSTEM_TRAY_OVERFLOW = 16,
    AD_SNAPSHOT_SURFACE_START_MENU = 17,
    AD_SNAPSHOT_SURFACE_ACTION_CENTER = 18
} AdSnapshotSurface;
/* Free every non-null result with ad_free_string, including command errors.
 * Invalid ABI arguments return no string. NULL app selects the frontmost app. */
AdResult ad_snapshot(const struct AdAdapter *adapter, const char *app, int32_t surface,
                     uint8_t max_depth, bool interactive_only, bool compact, char **out);
size_t ad_exact_window_info_size(void);
size_t ad_display_info_size(void);

#define AD_WAIT_ARGS_SIZE 104
#define AD_WAIT_MODE_SIZE 48
#define AD_WAIT_PREDICATE_SIZE 40
#define AD_WAIT_SCOPE_SIZE 16
#define AD_WAIT_SURFACE_MODES_SIZE 3
typedef struct AdOptionalU64 { uint64_t value; bool present; } AdOptionalU64;
typedef struct AdOptionalUsize { size_t value; bool present; } AdOptionalUsize;
typedef struct AdWaitSurfaceModes { bool menu, menu_closed, notification; } AdWaitSurfaceModes;
typedef struct AdWaitMode {
    AdOptionalU64 pause;
    const char *element, *window, *text;
    AdWaitSurfaceModes surfaces;
} AdWaitMode;
typedef struct AdWaitPredicate {
    const char *predicate, *value, *action;
    AdOptionalUsize count;
} AdWaitPredicate;
typedef struct AdWaitScope { uint64_t timeout_ms; const char *app; } AdWaitScope;
typedef struct AdWaitArgs {
    AdWaitMode mode;
    AdWaitPredicate predicate;
    AdWaitScope scope;
} AdWaitArgs;
size_t ad_wait_args_size(void);
/* Zero-initialize args. Set timeout_ms explicitly for condition waits.
 * Release any non-null output, even on command failure, with ad_free_string.
 * Notification waits are not available on this provider. */
AdResult ad_wait(const struct AdAdapter *adapter, const struct AdWaitArgs *args, char **out);
AdResult ad_version(char **out);
void ad_free_string(char *value);
AdResult ad_list_displays(const struct AdAdapter *adapter, struct AdDisplayList **out);
uint32_t ad_display_list_count(const struct AdDisplayList *list);
/* Borrowed records and IDs remain valid until ad_display_list_free. */
const AdDisplayInfo *ad_display_list_get(const struct AdDisplayList *list, uint32_t index);
void ad_display_list_free(struct AdDisplayList *list);
AdResult ad_last_error_code(void);
/* The message is borrowed until the next failure on the calling thread. */
const char *ad_last_error_message(void);
/* Optional error fields follow the same per-thread lifetime. */
const char *ad_last_error_suggestion(void);
const char *ad_last_error_details(void);
const char *ad_last_error_platform_detail(void);
#define AD_DELIVERY_SEMANTICS_SIZE 8
typedef enum AdDeliveryDisposition {
    AD_DELIVERY_DISPOSITION_UNKNOWN = 0, AD_DELIVERY_DISPOSITION_NOT_DELIVERED = 1,
    AD_DELIVERY_DISPOSITION_DELIVERY_UNCERTAIN = 2, AD_DELIVERY_DISPOSITION_DELIVERED_UNVERIFIED = 3,
    AD_DELIVERY_DISPOSITION_DELIVERED_VERIFIED = 4
} AdDeliveryDisposition;
typedef enum AdRetryDisposition {
    AD_RETRY_DISPOSITION_UNKNOWN = 0, AD_RETRY_DISPOSITION_SAFE = 1, AD_RETRY_DISPOSITION_UNSAFE = 2
} AdRetryDisposition;
typedef struct AdDeliverySemantics { int32_t delivery, retry; } AdDeliverySemantics;
typedef enum AdActionKind {
    AD_ACTION_KIND_CLICK = 0,
    AD_ACTION_KIND_DOUBLE_CLICK = 1,
    AD_ACTION_KIND_RIGHT_CLICK = 2,
    AD_ACTION_KIND_TRIPLE_CLICK = 3,
    AD_ACTION_KIND_SET_VALUE = 4,
    AD_ACTION_KIND_SET_FOCUS = 5,
    AD_ACTION_KIND_EXPAND = 6,
    AD_ACTION_KIND_COLLAPSE = 7,
    AD_ACTION_KIND_SELECT = 8,
    AD_ACTION_KIND_TOGGLE = 9,
    AD_ACTION_KIND_CHECK = 10,
    AD_ACTION_KIND_UNCHECK = 11,
    AD_ACTION_KIND_SCROLL = 12,
    AD_ACTION_KIND_SCROLL_TO = 13,
    AD_ACTION_KIND_PRESS_KEY = 14,
    AD_ACTION_KIND_KEY_DOWN = 15,
    AD_ACTION_KIND_KEY_UP = 16,
    AD_ACTION_KIND_TYPE_TEXT = 17,
    AD_ACTION_KIND_CLEAR = 18,
    AD_ACTION_KIND_HOVER = 19,
    AD_ACTION_KIND_DRAG = 20
} AdActionKind;
typedef enum AdDirection {
    AD_DIRECTION_UP = 0,
    AD_DIRECTION_DOWN = 1,
    AD_DIRECTION_LEFT = 2,
    AD_DIRECTION_RIGHT = 3
} AdDirection;
typedef enum AdModifier {
    AD_MODIFIER_META = 0,
    AD_MODIFIER_CTRL = 1,
    AD_MODIFIER_ALT = 2,
    AD_MODIFIER_SHIFT = 3
} AdModifier;
typedef enum AdPolicyKind {
    AD_POLICY_KIND_HEADLESS = 0,
    AD_POLICY_KIND_FOCUS_FALLBACK = 1,
    AD_POLICY_KIND_HEADED = 2
} AdPolicyKind;
#define AD_MODIFIER_CMD 0
#define AD_ACTION_SIZE 96
#define AD_DRAG_PARAMS_SIZE 48
#define AD_ELEMENT_STATE_SIZE 32
#define AD_ACTION_STEP_SIZE 32
#define AD_ACTION_RESULT_SIZE 56
typedef struct AdScrollParams { int32_t direction; uint32_t amount; } AdScrollParams;
typedef struct AdPoint { double x, y; } AdPoint;
typedef struct AdDragParams { AdPoint from, to; uint64_t duration_ms, drop_delay_ms; } AdDragParams;
typedef struct AdKeyCombo {
    const char *key;
    const int32_t *modifiers;
    uint32_t modifier_count;
} AdKeyCombo;
typedef struct AdAction {
    int32_t kind;
    const char *text;
    AdScrollParams scroll;
    AdKeyCombo key;
    AdDragParams drag;
} AdAction;
typedef struct AdElementState {
    const char *role;
    char **states;
    uint32_t state_count;
    const char *value;
} AdElementState;
typedef struct AdActionStep {
    const char *label, *outcome;
    int32_t mechanism;
    bool has_mechanism, verified, has_verified;
    uint64_t _reserved;
} AdActionStep;
typedef struct AdActionResult {
    const char *action, *ref_id;
    AdElementState *post_state;
    AdActionStep *steps;
    uint32_t step_count;
    const char *details_json;
    AdDeliverySemantics disposition;
} AdActionResult;
size_t ad_action_size(void);
size_t ad_drag_params_size(void);
size_t ad_element_state_size(void);
size_t ad_action_step_size(void);
size_t ad_action_result_size(void);
/* Zero-initialize action. Free each non-null JSON result with ad_free_string,
 * including command failures. -1 uses 5000 ms and 0 makes a single attempt. */
AdResult ad_execute_by_ref(const struct AdAdapter *adapter, const char *ref_id,
                           const struct AdAction *action, int32_t policy, char **out);
AdResult ad_execute_by_ref_timeout(const struct AdAdapter *adapter, const char *ref_id,
                                   const struct AdAction *action, int32_t policy,
                                   int64_t timeout_ms, char **out);
AdResult ad_last_error_delivery_semantics(struct AdDeliverySemantics *out);

#ifdef __cplusplus
}
#endif
#endif
