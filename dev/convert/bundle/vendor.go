package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// vendor は、jestのパッケージと、React本体のテストが使うnpmパッケージをまとめる。
// Reactとnodeの機能は、conformance/shims.js と harness.js のものにつなぐ。
func vendor(args []string) error {
	var entry strings.Builder
	for _, v := range []string{"expect", "jest-mock", "@jest/fake-timers", "jest-diff", "jest-matcher-utils", "pretty-format", "@jest/expect-utils", "prop-types",
		"create-react-class/factory", "immutable", "random-seed", "react-lifecycles-compat", "web-streams-polyfill/ponyfill/es6",
		"abortcontroller-polyfill/dist/cjs-ponyfill"} {
		fmt.Fprintf(&entry, "__vendor[%q] = () => require(%[1]q);\n", v)
	}
	replace := api.Plugin{Name: "node", Setup: func(b api.PluginBuild) {
		to := func(filter, namespace, load string) {
			b.OnResolve(api.OnResolveOptions{Filter: filter}, func(a api.OnResolveArgs) (api.OnResolveResult, error) {
				return api.OnResolveResult{Path: strings.TrimPrefix(a.Path, "node:"), Namespace: namespace}, nil
			})
			b.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: namespace}, func(a api.OnLoadArgs) (api.OnLoadResult, error) {
				code := fmt.Sprintf("module.exports = %s(%q)", load, a.Path)
				return api.OnLoadResult{Contents: &code}, nil
			})
		}
		to(`^(node:)?(fs|graceful-fs|os|url|module|path|util|assert|crypto|stream|events|worker_threads|child_process|constants|tty|v8|vm|process)(/.*)?$`, "shim", "__shims")
		to(`^(react|react-dom|scheduler|react-is)(/.*)?$`, "react", "__requireReact")
	}}
	code, err := build(api.BuildOptions{
		AbsWorkingDir: args[0], // まとめたJSに残る名前を、置き場所で変えない
		Stdin:         &api.StdinOptions{Contents: entry.String(), ResolveDir: args[0]},
		Define:        production, MainFields: []string{"main"}, Conditions: []string{"require"}, Plugins: []api.Plugin{replace},
	})
	if err != nil {
		return err
	}
	_, err = os.Stdout.Write(code)
	return err
}
