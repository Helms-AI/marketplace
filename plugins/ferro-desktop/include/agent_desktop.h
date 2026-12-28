#ifndef FERRO_DESKTOP_DISPLAY_H
#define FERRO_DESKTOP_DISPLAY_H
#include <stdbool.h>
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif

typedef enum AdResult {
    AD_RESULT_OK = 0,
    AD_RESULT_ERR_PERM_DENIED = -1,
    AD_RESULT_ERR_APP_NOT_FOUND = -3,
    AD_RESULT_ERR_WINDOW_NOT_FOUND = -7,
    AD_RESULT_ERR_INVALID_ARGS = -10,
    AD_RESULT_ERR_INTERNAL = -12,
    AD_RESULT_ERR_APP_UNRESPONSIVE = -16
} AdResult;
struct AdAdapter;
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

#ifdef __cplusplus
}
#endif
#endif
