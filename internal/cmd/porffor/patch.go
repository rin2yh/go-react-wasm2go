package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// 生成されたCの中で、書き換えるところ。見つからなければ、変換を止める。
var rules = []struct{ files, old, new string }{
	{"porf_runtime*.c", "void porf_gc_collect(int minor) {\n", "int host_gc_due, host_gc_open;\nvoid host_gc_mark(void);\nvoid host_gc_sweep(void);\nvoid porf_gc_collect(int minor) {\n  if (!host_gc_open) { host_gc_due = 1; return; }\n"},
	{"porf_runtime*.c", "  porf_gc_mark_global_raw_roots();\n  porf_gc_drain_mark_queue();\n  porf_gc_process_weakmaps();\n  porf_gc_drain_mark_queue();\n", "  porf_gc_mark_global_raw_roots();\n  host_gc_mark();\n  porf_gc_process_weakmaps();\n  porf_gc_drain_mark_queue();\n  host_gc_sweep();\n"},
	{"porf_runtime*.c", "      if ((mw[PORF_GC_B_MARK] & bit) != 0ull) {\n", "      if ((mw[PORF_GC_B_MARK] & bit) != 0ull) {\n        host_reach(body, type, 1);\n"},
	{"porf_runtime*.c", "      mw[PORF_GC_B_MARK] |= bit;\n", "      mw[PORF_GC_B_MARK] |= bit;\n      host_reach(body, type, 0);\n"},
	{"porf_runtime*.c", "  if (!porf_gc_mark_static(body, type)) return;\n", "  const int fresh = porf_gc_mark_static(body, type);\n  host_reach(body, type, !fresh);\n  if (!fresh) return;\n"},
	{"porf_runtime*.c", "      porf_gc_mark_js_now(val.val, val.type);\n", "      host_reach_through(porf_unpack(key_bits), body, val);\n"},
	{"porf_runtime*.c", "      porf_gc_mark_js_now((f64)(u32)underlying, 7);\n", "      host_reach_through(original, 0, porf_box((f64)(u32)underlying, 7));\n"},
	{"porf_runtime*.c", "\nvoid porf_gc_mark_js_now(f64 value, i32 type) {\n", "\nvoid host_reach(u32 body, i32 type, int again);\nvoid host_reach_through(jsval key, u32 map, jsval v);\nvoid porf_gc_mark_js_now(f64 value, i32 type) {\n"},
	// 何も動いていないときにだけ集めるので、Cのスタックに生きた値はない。古い値を参照と見誤らないように、見ない
	{"porf_runtime*.c", "  if (_setjmp(regs) == 0) {\n    porf_gc_cons_scan_range(", "  if (0) {\n    porf_gc_cons_scan_range("},
	{"porf_runtime*.c", "  if (lo < hi) porf_gc_cons_scan_range(lo, hi);\n", ""},
	{"porf_main*.c", "int main(int argc, char** argv) {", "int porf_guest_main(int argc, char** argv) {"},
}

// 深すぎる再帰は、V8と同じくRangeErrorにする。Reactはこれを捕まえて続ける。これらの関数の初めで調べる。
var guarded = []string{
	"jsval porf_call_dynamic(jsval fn, jsval thisv, jsval newtv, i32 argc, jsbits* argv) {",
	"PORF_NOINLINE u32 porf_alloc_cls(u32 ci, u32 typeId) {",
}

const (
	declare = "extern uintptr_t host_stack_end;\nvoid host_too_deep(void);\n"
	check   = "  if ((uintptr_t)__builtin_frame_address(0) < host_stack_end) host_too_deep();\n"
)

// patch は、環境変数H（porffor/）、ARENA（JSのメモリの上限を2の何乗バイトにするか）、OPT（最適化の指定）も使う。
func patch(args []string) error {
	fresh, old, home := args[0], args[1], os.Getenv("H")
	for _, r := range rules {
		if err := replace(fresh, r.files, r.old, r.new); err != nil {
			return err
		}
	}
	if err := replace(fresh, "porf*", "#define PORF_ARENA_RESERVE (1ull << 26)", "#define PORF_ARENA_RESERVE (1ull << "+os.Getenv("ARENA")+")"); err != nil {
		return err
	}
	for _, f := range guarded {
		if err := replace(fresh, "porf_*.c", "\n"+f, "\n"+declare+f+"\n"+check); err != nil {
			return err
		}
	}
	if err := appendEntry(fresh, filepath.Join(home, "entry.c")); err != nil {
		return err
	}
	// すべてのファイルに効くものが変わったら、全部コンパイルし直す
	wasi, err := os.ReadFile(filepath.Join(home, "wasi.h"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(fresh, "flags.h"), append([]byte("// "+os.Getenv("OPT")+"\n"), wasi...), 0o644); err != nil {
		return err
	}
	return update(fresh, old)
}

func replace(dir, files, old, new string) error {
	paths, err := filepath.Glob(filepath.Join(dir, files))
	if err != nil {
		return err
	}
	found := false
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		if !bytes.Contains(data, []byte(old)) {
			continue
		}
		found = true
		if err := os.WriteFile(p, bytes.ReplaceAll(data, []byte(old), []byte(new)), 0o644); err != nil {
			return err
		}
	}
	if !found {
		return fmt.Errorf("%s に、書き換えるところがありません: %s", files, old)
	}
	return nil
}

// appendEntry は、橋渡し（bridge.cjs）から作られたCの後ろに、entry.cを足す。
func appendEntry(dir, entry string) error {
	paths, err := filepath.Glob(filepath.Join(dir, "*bridge.cjs*.c"))
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("bridge.cjsから作られたCが、%s にありません", dir)
	}
	code, err := os.ReadFile(entry)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(paths[0], os.O_APPEND|os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	if _, err := f.Write(code); err != nil {
		f.Close()
		return err
	}
	return f.Close()
}

// update は、変わったファイルだけをoldに移し、作り直しが要るオブジェクトファイル（.c.o）を消す。
func update(fresh, old string) error {
	all := !same(fresh, old, "porf.h") || !same(fresh, old, "flags.h")
	files, err := os.ReadDir(old)
	if err != nil {
		return err
	}
	for _, f := range files {
		name := f.Name()
		source, object := strings.CutSuffix(name, ".o")
		stale := (object || strings.HasSuffix(name, ".c")) && !exists(filepath.Join(fresh, source))
		if stale || object && all {
			if err := os.Remove(filepath.Join(old, name)); err != nil {
				return err
			}
		}
	}
	if files, err = os.ReadDir(fresh); err != nil {
		return err
	}
	for _, f := range files {
		if same(fresh, old, f.Name()) {
			continue
		}
		to := filepath.Join(old, f.Name())
		if err := os.Rename(filepath.Join(fresh, f.Name()), to); err != nil {
			return err
		}
		if err := os.Remove(to + ".o"); err != nil && !os.IsNotExist(err) {
			return err
		}
	}
	return nil
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}

func same(a, b, name string) bool {
	x, err := os.ReadFile(filepath.Join(a, name))
	if err != nil {
		return false
	}
	y, err := os.ReadFile(filepath.Join(b, name))
	return err == nil && bytes.Equal(x, y)
}
