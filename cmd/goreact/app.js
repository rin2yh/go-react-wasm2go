
// ここから下はgoreactが足したもの。アプリのwasmを読み込んで動かす
(async () => {
  const res = await fetch("app.wasm");
  if (!res.ok) throw new Error(await res.text());
  const go = new Go();
  const { instance } = await WebAssembly.instantiate(await res.arrayBuffer(), go.importObject);
  await go.run(instance);
})().catch((e) => {
  const pre = document.createElement("pre");
  pre.textContent = e.message;
  document.body.replaceChildren(pre);
});
