# Records of the QuickJS version

Until 2026-12-30, a JS engine (QuickJS-NG) was converted to Go, and React ran on it as JS. This was replaced by converting React itself ([ADR: Porffor](../adr/20261230104405-porffor.md)), so the code was removed and only the records remain.

- [Performance](performance.md): measurements, and how it was made faster
- [Compatibility](conformance.md): results of React's own tests, and why some of them fail
- Design decisions: the [ADRs](../adr/README.md) before the switch to "Porffor" on 2026-12-30

The code is in the last commit before the removal, [bcce76e](https://github.com/rin2yh/go-react-wasm2go/tree/bcce76ecf8910015f65cd0751b920be67c02e53d/wasm2go-spa). Commands and file names in the records are from that time.
