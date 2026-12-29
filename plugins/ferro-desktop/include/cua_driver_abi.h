#ifndef FERRO_CUA_DRIVER_ABI_H
#define FERRO_CUA_DRIVER_ABI_H
#include <stdbool.h>
#include <stdint.h>
#include <stddef.h>
#ifdef __cplusplus
extern "C" {
#endif

/* The declared subset follows the Cua Driver 1.1 wire layouts. */
#define CUA_DRIVER_ABI_MAJOR 1
#define CUA_DRIVER_ABI_MINOR 1
#define CUA_DRIVER_ABI_PATCH 0

typedef int32_t CuaDriverStatus;
enum {
    CUA_DRIVER_STATUS_OK = 0, CUA_DRIVER_STATUS_INVALID_ARGUMENT = 1,
    CUA_DRIVER_STATUS_NULL_POINTER = 2, CUA_DRIVER_STATUS_RUNTIME_UNAVAILABLE = 3,
    CUA_DRIVER_STATUS_SHUTDOWN = 4, CUA_DRIVER_STATUS_CANCELLED = 5,
    CUA_DRIVER_STATUS_INTERNAL = 6, CUA_DRIVER_STATUS_PANIC = 7,
    CUA_DRIVER_STATUS_RUNTIME_CONFLICT = 8
};

typedef struct CuaDriverHandle CuaDriverHandle;
typedef struct {
    uint32_t struct_size;
    uint16_t major, minor, patch, reserved;
} CuaDriverAbiVersion;
typedef struct {
    uint8_t *data;
    size_t len, capacity;
} CuaDriverBuffer;

CuaDriverStatus cua_driver_abi_version_v1(CuaDriverAbiVersion *out_version);
bool cua_driver_abi_is_compatible_v1(uint16_t major, uint16_t minor);
/* Returned bytes are length-delimited. Free each owned buffer once. */
void cua_driver_buffer_free_v1(CuaDriverBuffer *buffer);
CuaDriverStatus cua_driver_create_v1(const uint8_t *options_json, size_t options_len,
                                      CuaDriverHandle **out_handle, CuaDriverBuffer *out_error);
void cua_driver_destroy_v1(CuaDriverHandle **handle);
CuaDriverStatus cua_driver_is_available_v1(CuaDriverHandle *handle, bool *out_available, CuaDriverBuffer *out_error);
CuaDriverStatus cua_driver_metadata_json_v1(CuaDriverHandle *handle, CuaDriverBuffer *out_json, CuaDriverBuffer *out_error);
CuaDriverStatus cua_driver_list_tools_json_v1(CuaDriverHandle *handle, CuaDriverBuffer *out_json, CuaDriverBuffer *out_error);
typedef struct CuaDriverOperation CuaDriverOperation;
typedef void (*CuaDriverCompletionV1)(void *, CuaDriverStatus, CuaDriverBuffer, CuaDriverBuffer);
/* On acceptance, keep context valid through the single background callback.
 * Release the operation separately. The callback owns both buffers. */
CuaDriverStatus cua_driver_invoke_v1(CuaDriverHandle *, const uint8_t *, size_t,
    const uint8_t *, size_t, CuaDriverCompletionV1, void *, CuaDriverOperation **, CuaDriverBuffer *);
CuaDriverStatus cua_driver_shutdown_v1(CuaDriverHandle *, CuaDriverCompletionV1,
    void *, CuaDriverOperation **, CuaDriverBuffer *);
void cua_driver_operation_cancel_v1(CuaDriverOperation *);
void cua_driver_operation_release_v1(CuaDriverOperation **);
/* Host-only standard sessions require explicit limits at driver creation.
 * Destroying a session revokes its binding. Public labels confer no authority. */
typedef struct CuaDriverSessionHandle CuaDriverSessionHandle;
CuaDriverStatus cua_driver_session_create_v1(CuaDriverHandle *, const uint8_t *, size_t,
    CuaDriverSessionHandle **, CuaDriverBuffer *);
void cua_driver_session_destroy_v1(CuaDriverSessionHandle **);
CuaDriverStatus cua_driver_session_invoke_v1(CuaDriverSessionHandle *, const uint8_t *, size_t,
    const uint8_t *, size_t, CuaDriverCompletionV1, void *, CuaDriverOperation **, CuaDriverBuffer *);
#ifdef __cplusplus
}
#endif
#endif
