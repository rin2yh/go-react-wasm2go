// wasi-libcにないもの。どれもReactは使わない。
#pragma once
#include <errno.h>
#include <sys/mman.h>
#include <time.h>
#undef MAP_NORESERVE
#define MAP_NORESERVE 0
#define madvise(a, n, c) 0
extern int host_gc_due, host_gc_open;
static inline void tzset(void) {}
#define ESOCKTNOSUPPORT 1001
#define ESHUTDOWN 1002
#define EHOSTDOWN 1003
#define ENODATA 1004
