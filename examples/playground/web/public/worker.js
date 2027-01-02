const flags = { O_WRONLY: 1, O_RDWR: 2, O_CREAT: 64, O_EXCL: 128, O_TRUNC: 512, O_APPEND: 1024, O_DIRECTORY: 65536 };
let cwd = "/";
const files = new Map();
const archives = new Map();
const open = new Map();
const text = new TextDecoder();
let lastHandle = 2;
let log = "";

const fail = (code) => Object.assign(new Error(code), { code });

const resolve = (path) => {
  const parts = [];
  for (const part of (path.startsWith("/") ? path : `${cwd}/${path}`).split("/")) {
    if (part === "..") parts.pop();
    else if (part !== "" && part !== ".") parts.push(part);
  }
  return `/${parts.join("/")}`;
};

const isDirectory = (path) => {
  if (path === "/") return true;
  for (const name of files.keys()) if (name.startsWith(`${path}/`)) return true;
  return false;
};

const describe = (path) => {
  const file = files.get(path), directory = !file && isDirectory(path);
  if (!file && !directory) throw fail("ENOENT");
  return {
    dev: 0, ino: 0, mode: directory ? 0o40755 : 0o100644, nlink: 1, uid: 0, gid: 0, rdev: 0,
    size: file?.size ?? 0, blksize: 4096, blocks: 0, atimeMs: 0, mtimeMs: 0, ctimeMs: 0,
    isDirectory: () => directory,
  };
};

const list = (path) => {
  const prefix = path === "/" ? "/" : `${path}/`, names = new Set();
  for (const name of files.keys()) if (name.startsWith(prefix)) names.add(name.slice(prefix.length).split("/")[0]);
  if (names.size === 0 && !isDirectory(path)) throw fail("ENOENT");
  return [...names];
};

const put = (path, data) => files.set(path, { data, size: data.length });

const setSize = (file, size) => {
  if (size > file.data.length) {
    const grown = new Uint8Array(Math.max(size, file.data.length * 2, 1 << 16));
    grown.set(file.data.subarray(0, file.size));
    file.data = grown;
  }
  if (size < file.size) file.data.fill(0, size, file.size);
  file.size = size;
};

const openFile = (name, mode) => {
  const path = resolve(name);
  let file = files.get(path);
  if (!file && isDirectory(path)) {
    if (mode & (flags.O_WRONLY | flags.O_RDWR)) throw fail("EISDIR");
  } else if (mode & flags.O_DIRECTORY) {
    throw fail(file ? "ENOTDIR" : "ENOENT");
  } else if (!file) {
    if (!(mode & flags.O_CREAT)) throw fail("ENOENT");
    file = { data: new Uint8Array(0), size: 0 };
    files.set(path, file);
  } else if (mode & flags.O_CREAT && mode & flags.O_EXCL) {
    throw fail("EEXIST");
  } else if (mode & flags.O_TRUNC) {
    setSize(file, 0);
  }
  open.set(++lastHandle, { path, file, position: 0, append: Boolean(mode & flags.O_APPEND) });
  return lastHandle;
};

const handleOf = (fd) => {
  const handle = open.get(fd);
  if (!handle?.file) throw fail(handle ? "EISDIR" : "EBADF");
  return handle;
};

const read = (fd, buffer, offset, length, position) => {
  const handle = handleOf(fd), start = position ?? handle.position;
  const n = Math.max(0, Math.min(length, handle.file.size - start));
  buffer.set(handle.file.data.subarray(start, start + n), offset);
  if (position === null) handle.position += n;
  return n;
};

const write = (fd, buffer, offset, length, position) => {
  if (fd === 1 || fd === 2) {
    log += text.decode(buffer.subarray(offset, offset + length), { stream: true });
    return length;
  }
  const handle = handleOf(fd), start = handle.append ? handle.file.size : position ?? handle.position;
  if (start + length > handle.file.size) setSize(handle.file, start + length);
  handle.file.data.set(buffer.subarray(offset, offset + length), start);
  if (position === null) handle.position = start + length;
  return length;
};

const replace = (from, to) => {
  const source = resolve(from), file = files.get(source);
  if (!file) throw fail("ENOENT");
  files.delete(source);
  files.set(resolve(to), file);
};

const remove = (path) => {
  if (!files.delete(resolve(path))) throw fail("ENOENT");
};

const answer = (callback, act) => {
  let result;
  try {
    result = act();
  } catch (e) {
    callback(e.code ? e : fail("EIO"));
    return;
  }
  callback(null, result);
};

const stat = (path, callback) => answer(callback, () => describe(resolve(path)));

const unsupported = (...args) => args.at(-1)(fail("ENOSYS"));

globalThis.fs = {
  constants: flags,
  writeSync: (fd, buffer) => write(fd, buffer, 0, buffer.length, null),
  write: (fd, buffer, offset, length, position, callback) => answer(callback, () => write(fd, buffer, offset, length, position)),
  read: (fd, buffer, offset, length, position, callback) => answer(callback, () => read(fd, buffer, offset, length, position)),
  open: (path, mode, perm, callback) => answer(callback, () => openFile(path, mode)),
  close: (fd, callback) => answer(callback, () => { open.delete(fd); }),
  stat,
  lstat: stat,
  fstat: (fd, callback) => answer(callback, () => describe(open.get(fd)?.path ?? "")),
  readdir: (path, callback) => answer(callback, () => list(resolve(path))),
  rename: (from, to, callback) => answer(callback, () => replace(from, to)),
  unlink: (path, callback) => answer(callback, () => remove(path)),
  ftruncate: (fd, length, callback) => answer(callback, () => setSize(handleOf(fd).file, length)),
  mkdir: (path, perm, callback) => callback(null),
  fsync: (fd, callback) => callback(null),
  chmod: (path, mode, callback) => callback(null),
  fchmod: (fd, mode, callback) => callback(null),
  utimes: (path, atime, mtime, callback) => callback(null),
  chown: unsupported, fchown: unsupported, lchown: unsupported, link: unsupported, readlink: unsupported,
  rmdir: unsupported, symlink: unsupported, truncate: unsupported,
};

globalThis.process = {
  getuid: () => 0, getgid: () => 0, geteuid: () => 0, getegid: () => 0, getgroups: () => [],
  pid: 1, ppid: 0, umask: () => 0o22, cwd: () => cwd,
  chdir: () => { throw fail("ENOSYS"); },
};

importScripts("toolchain/wasm_exec.js");

const download = async (name) => {
  const res = await fetch(`toolchain/${name}.gz`);
  if (!res.ok) throw new Error(`${name}: ${res.status} ${res.statusText}`);
  const reader = res.body.getReader(), first = await reader.read();
  const body = new ReadableStream({
    start: (stream) => {
      if (!first.done) stream.enqueue(first.value);
    },
    pull: async (stream) => {
      const { done, value } = await reader.read();
      if (done) stream.close();
      else stream.enqueue(value);
    },
    cancel: (reason) => reader.cancel(reason),
  });
  const packed = first.value?.[0] === 0x1f && first.value[1] === 0x8b;
  return new Response(packed ? body.pipeThrough(new DecompressionStream("gzip")) : body, { headers: { "Content-Type": "application/wasm" } });
};

const loadTool = async (name) => WebAssembly.compileStreaming(await download(`${name}.wasm`));

const tools = {};
const toolOf = (name) => (tools[name] ??= loadTool(name).catch((e) => {
  delete tools[name];
  throw e;
}));
const loadTools = () => Promise.all(["compile", "link"].map(toolOf));
loadTools().catch(() => {});

const report = (status) => postMessage({ type: "status", status });

const mount = async (packages) => {
  const missing = Object.keys(packages).filter((name) => !archives.has(name)), total = missing.length;
  const fetchNext = async () => {
    for (let name; (name = missing.pop());) {
      archives.set(name, new Uint8Array(await (await download(`pkg/${name}.a`)).arrayBuffer()));
      report(`Downloading packages: ${total - missing.length} of ${total}`);
    }
  };
  await Promise.all(Array.from({ length: 6 }, fetchNext));
  for (const [name, path] of Object.entries(packages)) put(path, archives.get(name));
};

const run = async (tool, args) => {
  const go = new Go();
  let status = 0;
  go.argv = [tool, ...args];
  go.env = { GOOS: "js", GOARCH: "wasm" };
  go.exit = (code) => { status = code; };
  await go.run(await WebAssembly.instantiate(await toolOf(tool), go.importObject));
  for (const timer of go._scheduledTimeouts.values()) clearTimeout(timer);
  return status;
};

const typeOf = (name) => ({
  html: "text/html; charset=utf-8", css: "text/css; charset=utf-8", js: "text/javascript; charset=utf-8",
  json: "application/json", svg: "image/svg+xml", wasm: "application/wasm",
})[name.split(".").pop()] ?? "text/plain; charset=utf-8";

const publish = async (served) => {
  const cache = await caches.open("goreact-preview");
  for (const key of await cache.keys()) await cache.delete(key);
  for (const [name, body] of Object.entries(served)) {
    await cache.put(new URL(`preview/${name}`, location.href), new Response(body, { headers: { "Content-Type": typeOf(name) } }));
  }
};

const build = async (job) => {
  files.clear();
  open.clear();
  log = "";
  cwd = job.dir;
  report("Downloading the Go compiler");
  await Promise.all([loadTools(), mount(job.packages)]);
  for (const [name, body] of Object.entries(job.files)) put(name, new TextEncoder().encode(body));
  for (const step of job.steps) {
    report(step.label);
    if (await run(step.tool, step.args) !== 0) return null;
  }
  const program = files.get(job.output);
  return program.data.subarray(0, program.size);
};

onmessage = async ({ data }) => {
  const started = performance.now();
  let ok = false, program = null;
  try {
    const built = await build(data);
    ok = built !== null;
    if (ok && data.serve) await publish({ ...data.public, "app.wasm": built });
    else if (ok) program = new Blob([built], { type: "application/wasm" });
  } catch (e) {
    log += `${e}\n`;
    ok = false;
  }
  postMessage({ type: "built", ok, log, seconds: (performance.now() - started) / 1000, program });
};
