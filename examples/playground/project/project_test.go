package project

import (
	"maps"
	"slices"
	"strings"
	"testing"
)

const module = "example.com/shop"

var toolchain = Toolchain{Lang: "go1.27", Packages: map[string][]string{"runtime": {"internal/abi"}, "internal/abi": {}, "fmt": {"runtime", "strconv"}, "strconv": {}, "unused": {}}}

func TestProject_Plan(t *testing.T) {
	tests := []struct {
		name     string
		files    map[string]string
		steps    []string
		packages []string
		public   []string
		problem  string
	}{
		{"packages below the top are compiled before what imports them", map[string]string{"main.go": "package main\nimport \"example.com/shop/cart\"\nfunc main() { cart.Show() }", "cart/cart.go": "package cart\nimport (\n\"fmt\"\n\"example.com/shop/cart/price\"\n)\nfunc Show() { fmt.Println(price.Of()) }", "cart/price/of.go": "package price\nfunc Of() int { return 1 }", "cart/cart_test.go": "package cart\nimport \"testing\"", "unused/unused.go": "package unused\nimport \"nowhere\""}, []string{"compile -o /work/cart/price.a -p example.com/shop/cart/price cart/price/of.go", "compile -o /work/cart.a -p example.com/shop/cart cart/cart.go", "compile -o /out/main.a -p main main.go", "link /out/main.a"}, []string{"fmt", "internal/abi", "runtime", "strconv"}, nil, ""},
		{"files for other systems are left out", map[string]string{"main.go": "//go:build js && wasm\n\npackage main\nfunc main() {}", "server.go": "//go:build !js\n\npackage main\nimport \"nowhere\"", "main_js.go": "package main\nimport _ \"unsafe\""}, []string{"compile -o /out/main.a -p main main.go main_js.go", "link /out/main.a"}, []string{"internal/abi", "runtime"}, nil, ""},
		{"a file that does not parse is left for the compiler to report", map[string]string{"main.go": "package main\nfunc main() {"}, []string{"compile -o /out/main.a -p main main.go", "link /out/main.a"}, []string{"internal/abi", "runtime"}, nil, ""},
		{"files in public are served and not compiled", map[string]string{"main.go": "package main\nfunc main() {}", "public/index.html": "<p>", "public/img/a.svg": "<svg/>"}, []string{"compile -o /out/main.a -p main main.go", "link /out/main.a"}, []string{"internal/abi", "runtime"}, []string{"img/a.svg", "index.html"}, ""},
		{"a package in a directory named main", map[string]string{"main.go": "package main\nimport _ \"example.com/shop/main\"\nfunc main() {}", "main/main.go": "package main2"}, []string{"compile -o /work/main.a -p example.com/shop/main main/main.go", "compile -o /out/main.a -p main main.go", "link /out/main.a"}, []string{"internal/abi", "runtime"}, nil, ""},
		{"no program", map[string]string{"cart/cart.go": "package cart", "public/index.html": ""}, nil, nil, nil, "no Go file at the top to build as package main"},
		{"imports that cannot be built", map[string]string{"main.go": "package main\nimport (\n_ \"example.com/shop/gone\"\n_ \"example.com/other\"\n)\nfunc main() {}"}, nil, nil, nil, "example.com/shop imports example.com/other, which cannot be used here\nexample.com/shop imports example.com/shop/gone, which has no Go file"},
		{"import cycle", map[string]string{"main.go": "package main\nimport _ \"example.com/shop/a\"\nfunc main() {}", "a/a.go": "package a\nimport _ \"example.com/shop/b\"", "b/b.go": "package b\nimport _ \"example.com/shop/a\""}, nil, nil, nil, "import cycle: example.com/shop imports example.com/shop/a imports example.com/shop/b imports example.com/shop/a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			b, err := Project{Module: module, Files: tt.files}.Plan(toolchain)
			if problem := ""; err != nil {
				problem = err.Error()
				if problem != tt.problem {
					t.Fatalf("problem = %q, want %q", problem, tt.problem)
				}
				return
			}
			var steps []string
			for _, s := range b.Steps {
				steps = append(steps, s.Tool+" "+strings.Join(slices.DeleteFunc(slices.Clone(s.Args), func(a string) bool {
					return slices.Contains([]string{"-lang=go1.27", "-complete", "-pack", "-nolocalimports", "-importcfg", "/work/importcfg", "-s", "-w", "-buildmode=exe", b.Output}, a) || a == "-o" && s.Tool == "link"
				}), " "))
			}
			if !slices.Equal(steps, tt.steps) || tt.problem != "" || b.Dir != "/src" || b.Output != "/out/app.wasm" || b.Steps[0].Label != "Compiling "+b.Steps[0].Args[3] || b.Steps[len(b.Steps)-1].Label != "Linking" {
				t.Errorf("steps = %q, want %q, problem %q", steps, tt.steps, tt.problem)
			}
			var packages []string
			for line := range strings.Lines(b.Files["/work/importcfg"]) {
				name, file, _ := strings.Cut(strings.TrimSpace(strings.TrimPrefix(line, "packagefile ")), "=")
				if at, ok := b.Packages[name]; ok && at == file && at == "/pkg/"+name+".a" {
					packages = append(packages, name)
				} else if !strings.HasPrefix(name, module+"/") || !strings.HasPrefix(file, "/work/") {
					t.Errorf("unexpected line in importcfg: %q", line)
				}
			}
			if !slices.Equal(packages, tt.packages) || len(b.Packages) != len(tt.packages) {
				t.Errorf("packages = %q, want %q", packages, tt.packages)
			}
			if public := slices.Sorted(maps.Keys(b.Public)); !slices.Equal(public, tt.public) || b.Files["/src/main.go"] != tt.files["main.go"] || b.Files["/src/public/index.html"] != "" {
				t.Errorf("public = %q, want %q, files = %q", public, tt.public, b.Files)
			}
		})
	}
}

func TestProject_HasServer(t *testing.T) {
	tests := []struct {
		name  string
		files map[string]string
		want  bool
	}{
		{"only for the browser", map[string]string{"main.go": "//go:build js && wasm\n\npackage main", "app/app.go": "package app"}, false},
		{"a program for any system", map[string]string{"main.go": "package main", "web/main.go": "//go:build js && wasm\n\npackage main"}, true},
		{"no program", map[string]string{"public/index.html": ""}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := (Project{Module: module, Files: tt.files}).HasServer(); got != tt.want {
				t.Errorf("HasServer() = %t, want %t", got, tt.want)
			}
		})
	}
}
