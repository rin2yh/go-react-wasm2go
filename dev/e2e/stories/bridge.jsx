document.addEventListener("bridge", () => {
  const { page } = window, f = () => 7, error = new RangeError("x"), cyclic = { a: 1 }, list = [cyclic];
  cyclic.self = cyclic; cyclic.list = list;
  Object.assign(cyclic, { text: "日本語😀é", none: null, yes: true, half: 1.5 });
  page.f = f; page.f2 = f; page.error = error; page.cyclic = cyclic;
  // oxlint-disable-next-line unicorn/no-thenable -- checks that values with then can be passed
  page.thenable = Object.create({ then: (ok) => { ok("awaited"); } });
  page.kept = page.f === f && page.error === error && page.document === document && page.text === "日本語😀é";
  page.node._reactRetry = f;
  page.fromScript = page.node._p === 1 && document.__reactViewTransition === page.running;
  document.__reactViewTransition = null;
  page.node.__reactFiber$x = { secret: 1 };
  page.marked = page.node.__reactFiber$x.secret === 1;
  page.frame = page.win.__x;
});

export default () => <section>bridge</section>;
