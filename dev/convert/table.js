import * as R from "react";
import { jsx, jsxs } from "react/jsx-runtime";

class ErrorBoundary extends R.Component {
  state = { error: null };
  static getDerivedStateFromError(e) { return { error: { e } }; }
  render() {
    const { error } = this.state, { fallback, children } = this.props;
    return error ? fallback(error.e?.go ?? String(error.e)) : children;
  }
}

const stateful = ([state, set], make) => {
  const r = R.useRef(null);
  return [state, (r.current ??= make(new WeakRef(set)))];
};

globalThis.__element = (type, props, key, fixed) => (fixed ? jsxs : jsx)(type, props, key);
/* oxlint-disable rinlint/nocomment -- numbers to keep in sync with fn… in react/runtime.go */
export const table = [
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
  /* 11 render          */ undefined,
  /* 12 get             */ (o, path) => path.reduce((o, k) => o?.[k], o),
  /* 13 call            */ (o, name, args) => o?.[name](...args),
  /* 14 invoke          */ (set, x) => { set.deref()?.(x); },
  /* 15 fragment        */ () => R.Fragment,
  /* 16 errorBoundary   */ () => ErrorBoundary,
  /* 17 version         */ () => R.version,
  /* 18 hydrate         */ undefined,
  /* 19 start           */ undefined,
  /* 20 pump            */ undefined,
  /* 21 portal          */ undefined,
  /* 22 suspense        */ () => R.Suspense,
  /* 23 use             */ R.use,
  /* 24 promise         */ (run) => new Promise(run),
  /* 25 apply           */ (f, x) => { f(x); },
  /* 26 useTransition   */ (make) => stateful(R.useTransition(), make),
  /* 27 startTransition */ (start, f) => { (start.deref() ?? R.startTransition)(f); },
  /* 28 useDeferred     */ R.useDeferredValue,
  /* 29 useStore        */ (key, subscribe, get, getServer) => R.useSyncExternalStore(R.useCallback(subscribe, [key]), get, getServer),
  /* 30 settled         */ (x, failed) => Object.assign(Promise.resolve(), failed ? { status: "rejected", reason: x } : { status: "fulfilled", value: x }),
];
/* oxlint-enable rinlint/nocomment */
globalThis.__table = table;
