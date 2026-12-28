#ifndef FERRO_DESKTOP_DISPLAY_H
#define FERRO_DESKTOP_DISPLAY_H
#include <stdbool.h>
#include <stdint.h>
#ifdef __cplusplus
extern "C" {
#endif

typedef enum AdResult {
    AD_RESULT_OK = 0,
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
