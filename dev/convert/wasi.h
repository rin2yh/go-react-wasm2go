// Things missing from wasi-libc. React uses none of them.
#pragma once
#include <errno.h>
#include <sys/mman.h>
#include <time.h>
#undef MAP_NORESERVE
#define MAP_NORESERVE 0
#define madvise(a, n, c) 0
// mmap in wasi-libc is built on malloc, uses twice the space, and fills all of it with 0. Growing the wasm memory directly avoids both
static inline void* host_mmap(size_t n, int flags) { if (flags & MAP_FIXED) return MAP_FAILED; const size_t p = __builtin_wasm_memory_grow(0, (n + 65535) >> 16); return p == (size_t)-1 ? MAP_FAILED : (void*)(p << 16); }
#define mmap(a, n, p, f, d, o) host_mmap(n, f)
extern int host_gc_due, host_gc_open;
static inline void tzset(void) {}
#define ESOCKTNOSUPPORT 1001
#define ESHUTDOWN 1002
#define EHOSTDOWN 1003
#define ENODATA 1004
// The check for recursion that is too deep (entry.c). patch.go inserts it at the start of functions generated from JS.
// An array makes each function use at least STACK_FRAME bytes of the stack in wasm memory. STACK_MAX in entry.c divided by this is the maximum recursion depth. Small functions use hardly any stack, so their depth could not be counted otherwise.
// The first STACK_FREE of the stack passes with only a comparison against a constant. Almost all ordinary calls stay within it
#include <stdint.h>
extern char __stack_high; // Start of the stack, set by the linker
extern uintptr_t host_stack_base;
void host_stack_check(uintptr_t at);
#define STACK_FREE (512u << 10)
#define STACK_STEP (128u << 10)
#define STACK_FRAME 2048
#define HOST_CALL char host_call[STACK_FRAME]; \
  if (__builtin_expect((uintptr_t)host_call < (uintptr_t)&__stack_high - STACK_FREE, 0) && host_stack_base - (uintptr_t)host_call > STACK_STEP) host_stack_check((uintptr_t)host_call);
