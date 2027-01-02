// Package project turns Go files edited in the browser into the commands that build them there.
package project

import (
	"errors"
	"fmt"
	"go/build"
	"go/parser"
	"go/token"
	"io"
	"path"
	"slices"
	"sort"
	"strconv"
	"strings"
)

const (
	sources   = "/src"
	output    = "/out/app.wasm"
	packages  = "/pkg"
	program   = "/out/main.a"
	work      = "/work"
	importcfg = work + "/importcfg"
)

// Project is a program to build: a main package at the top, with the packages it imports below.
type Project struct {
	// Name is what the list of examples shows.
	Name string `json:"name"`
	// Module is the import path of the top directory.
	Module string `json:"module"`
	// Files are the contents of the files by their path from the top, separated by slashes.
	// Those in public/ are served next to the program.
	Files map[string]string `json:"files"`
	// Server is set when the program at the top is a server, which the browser cannot run.
	Server bool `json:"server,omitempty"`
}

// Toolchain is what the browser can build with.
type Toolchain struct {
	// Lang is the language version, such as go1.27.
	Lang string `json:"lang"`
	// Packages are the imports of each package compiled in advance, by its import path.
	Packages map[string][]string `json:"packages"`
}

// Step runs one tool.
type Step struct {
	// Label says what the step does, to show while it runs.
	Label string   `json:"label"`
	Tool  string   `json:"tool"`
	Args  []string `json:"args"`
}

// Build is what the browser does to build a project.
type Build struct {
	// Dir is the directory where the steps run.
	Dir string `json:"dir"`
	// Files are written before the steps, by absolute path.
	Files map[string]string `json:"files"`
	// Packages are where the steps read each package compiled in advance, by its import path.
	Packages map[string]string `json:"packages"`
	// Steps run in order, and stop at the first that fails.
	Steps []Step `json:"steps"`
	// Output is the program that the steps leave.
	Output string `json:"output"`
	// Public are the files served next to the program, by path from public/.
	Public map[string]string `json:"public"`
}

// Plan returns how to build p with t. It reports imports that the browser cannot build.
func (p Project) Plan(t Toolchain) (Build, error) {
	local := p.findPackages("js", "wasm")
	if len(local[""]) == 0 {
		return Build{}, errors.New("no Go file at the top to build as package main")
	}
	order, needs, err := p.sortPackages(local, t)
	if err != nil {
		return Build{}, err
	}
	b := Build{Dir: sources, Files: map[string]string{}, Packages: map[string]string{}, Output: output, Public: map[string]string{}}
	var cfg strings.Builder
	for _, name := range t.collectPackages(needs) {
		b.Packages[name] = path.Join(packages, name+".a")
		fmt.Fprintf(&cfg, "packagefile %s=%s\n", name, b.Packages[name])
	}
	for _, dir := range order {
		out, name := program, "main"
		if dir != "" {
			name = path.Join(p.Module, dir)
			out = path.Join(work, dir+".a")
			fmt.Fprintf(&cfg, "packagefile %s=%s\n", name, out)
		}
		args := []string{"-o", out, "-p", name, "-lang=" + t.Lang, "-complete", "-pack", "-nolocalimports", "-importcfg", importcfg}
		b.Steps = append(b.Steps, Step{"Compiling " + name, "compile", append(args, local[dir]...)})
	}
	b.Steps = append(b.Steps, Step{"Linking", "link", []string{"-o", output, "-importcfg", importcfg, "-s", "-w", "-buildmode=exe", program}})
	b.Files[importcfg] = cfg.String()
	for name, text := range p.Files {
		if public, ok := strings.CutPrefix(name, "public/"); ok {
			b.Public[public] = text
		} else {
			b.Files[path.Join(sources, name)] = text
		}
	}
	return b, nil
}

// HasServer reports whether the package at the top also builds outside the browser.
func (p Project) HasServer() bool { return len(p.findPackages("linux", "amd64")[""]) > 0 }

func (p Project) findPackages(goos, goarch string) map[string][]string {
	ctx := build.Default
	ctx.GOOS, ctx.GOARCH, ctx.CgoEnabled = goos, goarch, false
	ctx.OpenFile = func(name string) (io.ReadCloser, error) {
		return io.NopCloser(strings.NewReader(p.Files[name])), nil
	}
	found := map[string][]string{}
	for name := range p.Files {
		if !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		if ok, err := ctx.MatchFile(path.Dir(name), path.Base(name)); err != nil || !ok {
			continue
		}
		dir := strings.TrimPrefix(path.Dir(name), ".")
		found[dir] = append(found[dir], name)
	}
	for _, files := range found {
		sort.Strings(files)
	}
	return found
}

func (p Project) readImports(files []string) []string {
	var found []string
	for _, name := range files {
		f, err := parser.ParseFile(token.NewFileSet(), name, p.Files[name], parser.ImportsOnly)
		if err != nil {
			continue
		}
		for _, spec := range f.Imports {
			if name, err := strconv.Unquote(spec.Path.Value); err == nil && !slices.Contains(found, name) {
				found = append(found, name)
			}
		}
	}
	sort.Strings(found)
	return found
}

func (p Project) sortPackages(local map[string][]string, t Toolchain) (order, needs []string, err error) {
	const visiting, done = 1, 2
	state := map[string]int{}
	var problems []string
	var visit func(dir string, from []string)
	visit = func(dir string, from []string) {
		switch state[dir] {
		case done:
			return
		case visiting:
			problems = append(problems, "import cycle: "+strings.Join(append(from, path.Join(p.Module, dir)), " imports "))
			return
		}
		state[dir] = visiting
		from = append(from, path.Join(p.Module, dir))
		for _, name := range p.readImports(local[dir]) {
			below, inside := strings.CutPrefix(name, p.Module+"/")
			switch {
			case inside && len(local[below]) > 0:
				visit(below, from)
			case inside:
				problems = append(problems, fmt.Sprintf("%s imports %s, which has no Go file", from[len(from)-1], name))
			case name == "unsafe":
			case !t.has(name):
				problems = append(problems, fmt.Sprintf("%s imports %s, which cannot be used here", from[len(from)-1], name))
			case !slices.Contains(needs, name):
				needs = append(needs, name)
			}
		}
		state[dir] = done
		order = append(order, dir)
	}
	visit("", nil)
	if len(problems) > 0 {
		sort.Strings(problems)
		return nil, nil, errors.New(strings.Join(slices.Compact(problems), "\n"))
	}
	return order, needs, nil
}

func (t Toolchain) has(name string) bool {
	_, ok := t.Packages[name]
	return ok
}

func (t Toolchain) collectPackages(roots []string) []string {
	seen := map[string]bool{}
	var visit func(name string)
	visit = func(name string) {
		if seen[name] || !t.has(name) {
			return
		}
		seen[name] = true
		for _, next := range t.Packages[name] {
			visit(next)
		}
	}
	visit("runtime")
	for _, name := range roots {
		visit(name)
	}
	all := make([]string, 0, len(seen))
	for name := range seen {
		all = append(all, name)
	}
	sort.Strings(all)
	return all
}
