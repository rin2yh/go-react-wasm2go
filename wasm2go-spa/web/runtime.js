// Goで書いたコンポーネントを、本物のReactに載せるための窓口。番号は go/react/runtime.go と揃える。ここの関数は、porffor/bridge.cjs が呼ぶ。
// Goの値はJSからは中身の見えない箱で、等しい値は同じ箱になる。そのためdepsやmemoの比較はReactのまま動く。
import * as R from "react";
import { jsx } from "react/jsx-runtime";
import { createRoot } from "react-dom/client";

class ErrorBoundary extends R.Component {
  state = { error: null };
  static getDerivedStateFromError(e) { return { error: { e } }; }
  render() {
    const { error } = this.state, { fallback, children } = this.props;
    return error ? fallback(error.e?.go ?? String(error.e)) : children;
  }
}

// Go側のsetterは最初の描画で1つだけ作り、以後は同じものを返す。
// setterからfiberへは弱参照にする。強く持つと fiber → 箱 → Go → fiber と輪になり、外したあとも残る。
const stateful = ([state, set], make) => {
  const r = R.useRef(null);
  return [state, (r.current ??= make(new WeakRef(set)))];
};

const roots = {};
globalThis.__element = jsx;
globalThis.__table = [
  /*  0 report          */ (message) => { reportError(new Error(message)); },
  /*  1 component       */ (name, memo, render) => {
    const f = (props) => render(props.f, props.p);
    Object.defineProperty(f, "name", { value: name });
    return memo ? R.memo(f) : f;
  },
  /*  2 useState        */ (init, make) => stateful(R.useState(init), make),
  /*  3 useReducer      */ (init, make, reducer) => stateful(R.useReducer(reducer, init), make),
  /*  4 useMemo         */ R.useMemo,
  /*  5 useEffect       */ R.useEffect,
  /*  6 useLayoutEffect */ R.useLayoutEffect,
  /*  7 useContext      */ R.useContext,
  /*  8 createContext   */ R.createContext,
  /*  9 useId           */ R.useId,
  /* 10 useRef          */ (make) => { const r = R.useRef(null); return (r.current ??= make()); },
  /* 11 render          */ (id, el) => { (roots[id] ??= createRoot(document.getElementById(id))).render(el); },
  /* 12 get             */ (o, path) => path.reduce((o, k) => o?.[k], o),
  /* 13 call            */ (o, name, args) => o?.[name](...args),
  /* 14 invoke          */ (set, x) => { set.deref()?.(x); },
  /* 15 fragment        */ () => R.Fragment,
  /* 16 errorBoundary   */ () => ErrorBoundary,
  /* 17 version         */ () => R.version,
];
