# QuickJS版の記録

2026-12-30まで、JSエンジン（QuickJS-NG）をGoに変換し、その上でReactをJSのまま動かしていた。Reactそのものを変換する形に置き換えたので（[ADR: Porffor](../adr/20261230104405-porffor.md)）、コードは消し、記録だけを残す。

- [性能](performance.md): 計測と、速くしていった経過
- [互換性](conformance.md): React本体のテストの結果と、通らないものの理由
- 設計の判断: [ADR](../adr/README.md)のうち、2026-12-30に「Porffor」へ切り替える前のもの

コードは、消す直前のコミット[bcce76e](https://github.com/rin2yh/go-react-wasm2go/tree/bcce76ecf8910015f65cd0751b920be67c02e53d/wasm2go-spa)にある。記録の中のコマンドとファイル名は、このときのもの。
