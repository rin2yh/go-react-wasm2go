// wasi-libcにないもの。どれもReactは使わない。
#pragma once
#include <errno.h>
#include <sys/mman.h>
#include <time.h>
#undef MAP_NORESERVE
#define MAP_NORESERVE 0
#define madvise(a, n, c) 0
// wasi-libcのmmapはmallocで代用していて、2倍の場所を使い、全体を0で埋める。wasmのメモリを直接増やせば、どちらも要らない
static inline void* host_mmap(size_t n, int flags) { if (flags & MAP_FIXED) return MAP_FAILED; const size_t p = __builtin_wasm_memory_grow(0, (n + 65535) >> 16); return p == (size_t)-1 ? MAP_FAILED : (void*)(p << 16); }
#define mmap(a, n, p, f, d, o) host_mmap(n, f)
extern int host_gc_due, host_gc_open;
static inline void tzset(void) {}
#define ESOCKTNOSUPPORT 1001
#define ESHUTDOWN 1002
#define EHOSTDOWN 1003
#define ENODATA 1004
