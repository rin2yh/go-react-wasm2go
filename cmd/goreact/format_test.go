package main

import (
	"bytes"
	"flag"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite the golden files")

func Test_formatSource(t *testing.T) {
	inputs, err := filepath.Glob("testdata/fmt/*.input")
	if err != nil || len(inputs) == 0 {
		t.Fatal("no inputs", err)
	}
	for _, input := range inputs {
		name := strings.TrimSuffix(input, ".input")
		t.Run(filepath.Base(name), func(t *testing.T) {
			src, err := os.ReadFile(input)
			if err != nil {
				t.Fatal(err)
			}
			got, err := formatSource(input, src)
			if err != nil {
				t.Fatal(err)
			}
			if *update {
				if err := os.WriteFile(name+".golden", got, 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(name + ".golden")
			if err != nil || !bytes.Equal(got, want) {
				t.Fatalf("got\n%s\nwant\n%s\n%v\nTo accept the new output, run with -update", got, want, err)
			}
			if again, err := formatSource(input, got); err != nil || !bytes.Equal(again, got) {
				t.Errorf("formatting again changes it to\n%s\n%v", again, err)
			}
			if bytes.Equal(got, src) {
				return
			}
			if again, err := format.Source(got); err != nil || !bytes.Equal(again, got) {
				t.Errorf("gofmt changes it to\n%s\n%v", again, err)
			}
		})
	}
	t.Run("syntax error", func(t *testing.T) {
		if _, err := formatSource("a.go", []byte("package p\nvar x = (")); err == nil {
			t.Fatal("no error")
		}
	})
}

func readFile(t *testing.T, name string) string {
	t.Helper()
	data, err := os.ReadFile(name)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

func Test_formatAll(t *testing.T) {
	dir := t.TempDir()
	src, want := readFile(t, "testdata/fmt/alias.input"), readFile(t, "testdata/fmt/alias.golden")
	files := map[string]string{"a.go": want, "sub/b.go": want, "e/e.go": want, "a.txt": src, "sub/node_modules/c.go": src, "sub/.git/d.go": src, "other/f.go": src}
	for name := range files {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := formatAll(nil)([]string{filepath.Join(dir, "a.go"), filepath.Join(dir, "sub"), filepath.Join(dir, "e")}); err != nil {
		t.Fatal(err)
	}
	for name, want := range files {
		if got, err := os.ReadFile(filepath.Join(dir, name)); err != nil || string(got) != want {
			t.Errorf("%s: got %s, %v", name, got, err)
		}
	}
}
