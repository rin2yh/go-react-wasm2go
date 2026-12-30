package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var rules = []struct{ files, old, new string }{
	{"porf_runtime*.c", "void porf_gc_collect(int minor) {\n", "int host_gc_due, host_gc_open;\nvoid host_gc_mark(void);\nvoid host_gc_sweep(void);\nvoid porf_gc_collect(int minor) {\n  if (!host_gc_open) { host_gc_due = 1; return; }\n"},
	{"porf_runtime*.c", "  porf_gc_mark_global_raw_roots();\n  porf_gc_drain_mark_queue();\n  porf_gc_process_weakmaps();\n  porf_gc_drain_mark_queue();\n", "  porf_gc_mark_global_raw_roots();\n  host_gc_mark();\n  porf_gc_process_weakmaps();\n  porf_gc_drain_mark_queue();\n  host_gc_sweep();\n"},
	{"porf_runtime*.c", "      if ((mw[PORF_GC_B_MARK] & bit) != 0ull) {\n", "      if ((mw[PORF_GC_B_MARK] & bit) != 0ull) {\n        host_reach(body, type, 1);\n"},
	{"porf_runtime*.c", "      mw[PORF_GC_B_MARK] |= bit;\n", "      mw[PORF_GC_B_MARK] |= bit;\n      host_reach(body, type, 0);\n"},
	{"porf_runtime*.c", "  if (!porf_gc_mark_static(body, type)) return;\n", "  const int fresh = porf_gc_mark_static(body, type);\n  host_reach(body, type, !fresh);\n  if (!fresh) return;\n"},
	{"porf_runtime*.c", "      porf_gc_mark_js_now(val.val, val.type);\n", "      host_reach_through(porf_unpack(key_bits), body, val);\n"},
	{"porf_runtime*.c", "      porf_gc_mark_js_now((f64)(u32)underlying, 7);\n", "      host_reach_through(original, 0, porf_box((f64)(u32)underlying, 7));\n"},
	{"porf_runtime*.c", "\nvoid porf_gc_mark_js_now(f64 value, i32 type) {\n", "\nvoid host_reach(u32 body, i32 type, int again);\nvoid host_reach_through(jsval key, u32 map, jsval v);\nvoid porf_gc_mark_js_now(f64 value, i32 type) {\n"},
	{"porf_runtime*.c", "  if (_setjmp(regs) == 0) {\n    porf_gc_cons_scan_range(", "  if (0) {\n    porf_gc_cons_scan_range("},
	{"porf_runtime*.c", "  if (lo < hi) porf_gc_cons_scan_range(lo, hi);\n", ""},
	{"porf_main*.c", "int main(int argc, char** argv) {", "int porf_guest_main(int argc, char** argv) {"},
}

var compiled = regexp.MustCompile(`(?m)^PORF_CC \w+ p_\w+\([^\n]*\) \{$`)

const check = "\n  HOST_CALL"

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
	if err := addChecks(fresh); err != nil {
		return err
	}
	if err := appendEntry(fresh, filepath.Join(home, "entry.c")); err != nil {
		return err
	}
	wasi, err := os.ReadFile(filepath.Join(home, "wasi.h"))
	if err != nil {
		return err
	}
	if err := os.WriteFile(filepath.Join(fresh, "flags.h"), append([]byte("// "+os.Getenv("OPT")+"\n"), wasi...), 0o644); err != nil {
		return err
	}
	return update(fresh, old)
}

func addChecks(dir string) error {
	found, err := rewrite(dir, "*.c", func(data []byte) []byte {
		if !compiled.Match(data) {
			return nil
		}
		return compiled.ReplaceAllFunc(data, func(head []byte) []byte {
			if bytes.Contains(head, []byte(" p_builtins_")) {
				return head
			}
			return []byte(string(head) + check)
		})
	})
	if err == nil && !found {
		return fmt.Errorf("no functions generated from JS in %s", dir)
	}
	return err
}

func replace(dir, files, old, new string) error {
	found, err := rewrite(dir, files, func(data []byte) []byte {
		if !bytes.Contains(data, []byte(old)) {
			return nil
		}
		return bytes.ReplaceAll(data, []byte(old), []byte(new))
	})
	if err == nil && !found {
		return fmt.Errorf("nothing to rewrite in %s: %s", files, old)
	}
	return err
}

func rewrite(dir, files string, edit func([]byte) []byte) (found bool, err error) {
	paths, err := filepath.Glob(filepath.Join(dir, files))
	if err != nil {
		return false, err
	}
	for _, p := range paths {
		data, err := os.ReadFile(p)
		if err != nil {
			return false, err
		}
		out := edit(data)
		if out == nil || bytes.Equal(out, data) {
			continue
		}
		found = true
		if err := os.WriteFile(p, out, 0o644); err != nil {
			return false, err
		}
	}
	return found, nil
}

func appendEntry(dir, entry string) error {
	paths, err := filepath.Glob(filepath.Join(dir, "*bridge.cjs*.c"))
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		return fmt.Errorf("no C generated from bridge.cjs in %s", dir)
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
