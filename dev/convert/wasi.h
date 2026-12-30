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
// 深すぎる再帰の検査（entry.c）。JSから作られた関数の初めに、patch.goが入れる。
// 配列を置いて、wasmのメモリ上のスタックをSTACK_FRAMEバイトは使わせる。entry.cのSTACK_MAXをこれで割ったものが、再帰できる段数の上限になる。小さな関数はスタックをほとんど使わず、深さを数えられない。
// スタックの初めのSTACK_FREEは、定数と比べるだけで通す。ふだんの呼び出しは、ほぼここに収まる
#include <stdint.h>
extern char __stack_high; // スタックの初め。リンカーが決める
extern uintptr_t host_stack_base;
void host_stack_check(uintptr_t at);
#define STACK_FREE (512u << 10)
#define STACK_STEP (128u << 10)
#define STACK_FRAME 2048
#define HOST_CALL char host_call[STACK_FRAME]; \
  if (__builtin_expect((uintptr_t)host_call < (uintptr_t)&__stack_high - STACK_FREE, 0) && host_stack_base - (uintptr_t)host_call > STACK_STEP) host_stack_check((uintptr_t)host_call);
