package compiler

import (
	"bufio"
	"encoding/json"
	"errors"
	"os"
	"strings"
	"testing"
)

func TestCompiler_Compile(t *testing.T) {
	c := New()
	t.Cleanup(c.Close)
	tests := []struct {
		name, filename, source string
		options                Options
		want, wantErr          string
	}{
		{name: "memoizes a component", filename: "a.jsx", source: "export function App({ items }) { const sorted = items.toSorted(); return <List items={sorted} />; }", want: "const $ = _c(4);"},
		{name: "reads TypeScript by the file name", filename: "a.tsx", source: "export function App({ n }: { n: number }) { return <b>{n as number}</b>; }", want: "const $ = _c(2);"},
		{name: "reads a type assertion in angle brackets in .ts", filename: "a.ts", source: "export const n = <number>x;", want: "<number> x"},
		{name: "leaves other functions alone", filename: "a.js", source: "export const add = (a, b) => a + b;", want: "export const add = (a, b) => a + b;"},
		{name: "passes options to the plugin", filename: "a.jsx", source: "export function App() { return <b />; }", options: Options{"target": "18"}, want: `from "react-compiler-runtime"`},
		{name: "keeps text outside Latin-1", filename: "a.jsx", source: "export function App() { return <b>こんにちは🎉</b>; }", want: "<b>こんにちは🎉</b>"},
		{name: "reports a syntax error", filename: "a.jsx", source: "function (", wantErr: "SyntaxError: /a.jsx: Unexpected token (1:9)"},
		{name: "reports what the compiler rejects", filename: "a.jsx", source: "export function App(props) { props.n = 1; return <b />; }", options: Options{"panicThreshold": "all_errors"}, wantErr: "This value cannot be modified"},
		{name: "prints an error that a later error quotes", filename: "a.jsx", source: "import {fire} from 'react';\nfunction Component({prop1}) {\n  const foo = () => {\n    try {\n      console.log(prop1);\n    } finally {\n      console.log('done');\n    }\n  };\n  useEffect(() => {\n    fire(foo());\n  });\n}\n", options: Options{"panicThreshold": "none", "environment": map[string]any{"enableFire": true}}, wantErr: "Todo: (BuildHIR::lowerStatement) Handle TryStatement without a catch clause"},
		{name: "hashes the source as Node does", filename: "a.jsx", source: "export function App() { return <b>こんにちは🎉</b>; }", options: Options{"environment": map[string]any{"enableResetCacheOnSourceFileChanges": true}}, want: "d09399b6f9f792da4c44a34740451575d6a7a49b7dfd83fe653d1cabbdf2003c"},
		{name: "compiles again after an error", filename: "a.jsx", source: "export function App({ n }) { return <b>{n}</b>; }", want: "const $ = _c(2);"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := c.Compile(tt.filename, tt.source, tt.options)
			if tt.wantErr != "" {
				var thrown *Error
				if !errors.As(err, &thrown) || !strings.Contains(thrown.Message, tt.wantErr) {
					t.Fatalf("Compile() error = %v, want one containing %q", err, tt.wantErr)
				}
				return
			}
			if err != nil || !strings.Contains(got, tt.want) {
				t.Fatalf("Compile() = %q, %v, want code containing %q", got, err, tt.want)
			}
		})
	}
	t.Run("fixtures", func(t *testing.T) { compareWithNode(t, c) })
}

func compareWithNode(t *testing.T, c *Compiler) {
	path := os.Getenv("GOREACT_COMPILER_CASES")
	if path == "" {
		t.Skip("set GOREACT_COMPILER_CASES to the file that dev/convert/compiler/test.sh writes")
	}
	file, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { file.Close() })
	lines := bufio.NewScanner(file)
	lines.Buffer(nil, 16<<20)
	for lines.Scan() {
		var fixture struct {
			File, Filename, Code string
			Options              Options
			Output, Error        *string
		}
		if err := json.Unmarshal(lines.Bytes(), &fixture); err != nil {
			t.Fatal(err)
		}
		t.Run(fixture.File, func(t *testing.T) {
			got, err := c.Compile(fixture.Filename, fixture.Code, fixture.Options)
			var thrown *Error
			switch {
			case errors.As(err, &thrown) && fixture.Error != nil:
				if thrown.Message != *fixture.Error {
					t.Errorf("error = %q, want %q", thrown.Message, *fixture.Error)
				}
			case err != nil:
				t.Errorf("error = %v, want none", err)
			case fixture.Output == nil:
				t.Errorf("no error, want %q", *fixture.Error)
			case got != *fixture.Output:
				t.Errorf("code = %q, want %q", got, *fixture.Output)
			}
		})
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
}
