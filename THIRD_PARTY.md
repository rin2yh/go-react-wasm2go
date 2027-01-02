# Third-party software

`internal/engine/`, `internal/enginedev/`, `internal/engineserver/`, `cmd/goreact/react.json`, `cmd/goreact/fields.json` and `tag/types.go` are generated from the following software. All of it is under the MIT License.

| Source | Copyright notice |
|---|---|
| [React](https://github.com/react/react) 19.3.1 (react, react-dom, scheduler) | Copyright (c) Meta Platforms, Inc. and affiliates. |
| [@types/react](https://github.com/DefinitelyTyped/DefinitelyTyped) 19.3.4 (names and types of the props in `tag/types.go` and `cmd/goreact/fields.json`) | Copyright (c) Microsoft Corporation. |
| [Porffor](https://github.com/CanadaHonk/porffor) (JS built-ins and memory management) | Copyright (c) 2023-2025 Oliver Medhurst |
| [goccy/wasm2go](https://github.com/goccy/wasm2go) (code added by the converter) | Copyright (c) 2026 Masaaki Goshima |
| [wasi-libc](https://github.com/WebAssembly/wasi-libc) | Copyright (c) wasi-libc contributors |
| [musl](https://musl.libc.org/) (included in wasi-libc) | Copyright (c) 2005-2020 Rich Felker, et al. |

`compiler/internal/engine/` is generated from the software above except React and @types/react, and from the following. It is under the MIT License unless noted.

| Source | Copyright notice |
|---|---|
| [babel-plugin-react-compiler](https://github.com/facebook/react/tree/main/compiler) 1.0.0 | Copyright (c) Meta Platforms, Inc. and affiliates. |
| [Babel](https://github.com/babel/babel) 7.29 (core, parser, traverse, generator, types, template, helpers, code-frame and the helper packages they load) | Copyright (c) 2014-present Sebastian McKenzie and other contributors |
| [zod](https://github.com/colinhacks/zod) and [zod-validation-error](https://github.com/causaly/zod-validation-error) (included in the plugin) | Copyright (c) 2022 Colin McDonnell. Copyright 2022 Causaly, Inc. |
| [pretty-format](https://github.com/jestjs/jest) and [react-is](https://github.com/facebook/react) (included in the plugin) | Copyright (c) Meta Platforms, Inc. and affiliates. |
| [invariant](https://github.com/zertosh/invariant) (included in the plugin) | Copyright (c) 2013-present, Facebook, Inc. |
| [ansi-styles](https://github.com/chalk/ansi-styles), [ansi-regex](https://github.com/chalk/ansi-regex), [color-convert](https://github.com/Qix-/color-convert) and [color-name](https://github.com/colorjs/color-name) (included in the plugin) | Copyright (c) Sindre Sorhus. Copyright (c) 2011-2016 Heather Arthur. Copyright (c) 2015 Dmitry Ivanov |
| [@jridgewell/gen-mapping, trace-mapping, remapping, sourcemap-codec and resolve-uri](https://github.com/jridgewell/sourcemaps) | Copyright 2024 Justin Ridgewell |
| [gensync](https://github.com/loganfsmyth/gensync) | Copyright 2018 Logan Smyth |
| [jsesc](https://github.com/mathiasbynens/jsesc) | Copyright Mathias Bynens |
| [convert-source-map](https://github.com/thlorenz/convert-source-map) | Copyright 2013 Thorsten Lorenz |
| [js-tokens](https://github.com/lydell/js-tokens) | Copyright (c) 2014-2018 Simon Lydell |
| [semver](https://github.com/npm/node-semver), [lru-cache](https://github.com/isaacs/node-lru-cache) and [yallist](https://github.com/isaacs/yallist), under the ISC License | Copyright (c) Isaac Z. Schlueter and Contributors |
| [picocolors](https://github.com/alexeyraspopov/picocolors), under the ISC License | Copyright (c) 2021-2024 Oleksii Raspopov, Kostiantyn Denysov, Anton Verinov |

## MIT License

Permission is hereby granted, free of charge, to any person obtaining a copy
of this software and associated documentation files (the "Software"), to deal
in the Software without restriction, including without limitation the rights
to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
copies of the Software, and to permit persons to whom the Software is
furnished to do so, subject to the following conditions:

The above copyright notice and this permission notice shall be included in all
copies or substantial portions of the Software.

THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR
IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY,
FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE
AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER
LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM,
OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE
SOFTWARE.

## ISC License

Permission to use, copy, modify, and/or distribute this software for any
purpose with or without fee is hereby granted, provided that the above
copyright notice and this permission notice appear in all copies.

THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF OR
IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
