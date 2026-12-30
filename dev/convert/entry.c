// Appended to the C of bridge.cjs. Instead of main, it allows repeated entry from outside.
int porf_guest_main(int argc, char** argv);
PORF_CC jsval p_builtins___Porffor_promise_runJobs(void);

// --- Recursion that is too deep ---
//
// Functions generated from JS start with HOST_CALL (wasi.h), which checks how much of the stack in wasm memory is used.
// If it is shallower than the remembered point, or deeper by more than STACK_STEP, host_stack_check is called. It does two things.
//  1. Beyond STACK_MAX, throw a RangeError as V8 does. React's server rendering catches it and starts again from a shallower point
//  2. Otherwise, unwind the browser's stack (host_unwind). In Go, each C function becomes one Go function,
//     so the browser's own stack overflows after several thousand levels. Go cannot catch that, and the whole program stops
// The wasm before conversion to Go cannot unwind (host_unwind returns 0). guest_init checks this and lowers the limit to STACK_FIXED, to throw before the overflow
uintptr_t host_stack_base = 0; // The last point checked
static uintptr_t host_stack_limit, host_stack_end; // The normal limit and the current limit
#define STACK_MAX (16u << 20) // The whole stack is 32 MB (stack-size in c.sh)
#define STACK_SPARE (8u << 20)
#define STACK_FIXED (4u << 20)
extern int host_unwind(void) __attribute__((import_module("host"), import_name("unwind")));
void host_stack_check(uintptr_t at) {
  const int shallower = at > host_stack_base;
  host_stack_base = at;
  if (shallower) {
    if (at >= host_stack_limit) host_stack_end = host_stack_limit;
    return;
  }
  if (at >= host_stack_end) { host_unwind(); return; }
  // After throwing, lend extra room until the stack is shallower than the limit again, so that the catching side (catch) can finish cleaning up.
  // If caught just below the limit, the cleanup would go too deep again, and React could not fully restore its state
  host_stack_end = host_stack_limit - STACK_SPARE;
  const u32 p = porf_alloc(8, 45); // RangeError
  *(jsbits*)(MEM + p) = porf_pack(host_too_deep_text);
  porf_throw(porf_box((f64)p, 45));
}

// --- Releasing things no longer in use. Called from within Porffor's GC (c.sh) ---
//
// The JS GC and the browser's GC cannot see into each other. Neither can collect a cycle that spans both (element → listener → element).
// So normally everything passed to the browser, such as functions, is kept, and the following happens only when the numbers have grown.
//  1. Mark what JS uses, what is on the screen, and what is off the screen but in a tree that JS uses somewhere
//  2. Trace from each remaining function and element, and group what is reached for the first time. On reaching something in an earlier group, remember a reference between the groups
//  3. Create the groups and the references between them in the browser (weak.js). The browser's GC can then see the whole cycle,
//     and groups whose functions and elements are all unused go away. guest_drop reports the numbers that are gone
extern struct porf_gc_list porf_gc_weakmaps, porf_gc_weakrefs;
enum { OP_RELEASE = 12, OP_COPIES, OP_TREES, OP_WEAKEN, OP_GONE = 17 };
#define GROUP_MAX 65000
typedef struct { u32 *at, n, cap; } list;
static void add(list* l, u32 v) { if (l->n == l->cap) { l->cap = l->cap * 2 + 64; l->at = realloc(l->at, l->cap * 4); } l->at[l->n++] = v; }
static u32 host_args, host_next = 512, host_weak;
static void host_list(u32 op, const list* l, int n) {
  for (int i = 0; i < n; i++) { host_buf[i * 2] = (host_slot){ H_NUM, 0, (f64)(uintptr_t)l[i].at }; host_buf[i * 2 + 1] = (host_slot){ H_NUM, 0, l[i].n }; }
  host_op(op, n * 2);
}
static int alive(jsbits v) { return porf_gc_weak_alive(porf_unpack(v)); }
static int mark(jsbits v) { if (!v || alive(v)) return 0; porf_gc_mark_jsbits(v); return 1; }

static u32 host_group; // The group being built, or 0 if none
static u16* host_group_of; // memory location -> group
static u32* host_edge_seen;
static list host_edges, host_statics;
static u32 group_of(jsval v) {
  const u32 p = (u32)porf_gc_value_body(v.val, v.type);
  return p >= porf_heap_base && p < porf_heap_top ? host_group_of[porf_gc_gran(p)] : 0;
}
static void edge(u32 to) { if (to && to != host_group && host_edge_seen[to] != host_group) { host_edge_seen[to] = host_group; add(&host_edges, host_group); add(&host_edges, to); } }
// Called on every mark. Skips things without references, such as strings
void host_reach(u32 body, i32 type, int again) {
  if (!host_group || type == 195 || type == 67 || type == 4) return;
  if (body >= porf_heap_base) { u16* const g = host_group_of + porf_gc_gran(body); if (again) edge(*g); else *g = host_group; return; }
  if (type == 6) return;
  if (!again) { add(&host_statics, body); add(&host_statics, host_group); return; }
  for (u32 i = 0; i < host_statics.n; i += 2) if (host_statics.at[i] == body) edge(host_statics.at[i + 1]);
}
// Values of a WeakMap and properties set on functions go into the group of the key. If the key is used from anywhere, they go into the group of the WeakMap
void host_reach_through(jsval key, u32 map, jsval v) {
  const u32 outer = host_group;
  if (host_group_of) { host_group = group_of(key); if (!host_group && map >= porf_heap_base) host_group = host_group_of[porf_gc_gran(map)]; }
  porf_gc_mark_js_now(v.val, v.type);
  if (host_group_of) porf_gc_drain_mark_queue();
  host_group = outer;
}
static void settle(void) {
  porf_gc_drain_mark_queue();
  while (porf_gc_mark_weakmap_values_once() | porf_gc_mark_underlying_stores()) porf_gc_drain_mark_queue();
}

// Elements that are WeakMap keys or WeakRef targets. As long as they remain in the browser, they must not look gone to JS
static u32 *host_find, host_find_size;
static u32 find_hash(jsbits v) { return (u32)((v * 0x9e3779b97f4a7c15ull) >> 40) & (host_find_size - 1); }
static u32 find(jsbits v) {
  if (v == 0xffffffffffffffffull || porf_unpack(v).type != host_proxy_type || alive(v)) return 0;
  if (!host_find) {
    for (host_find_size = 64; host_find_size < host_ids * 2; host_find_size *= 2);
    host_find = calloc(host_find_size, 4);
    for (u32 i = 1; i < host_ids; i++) if (host_made[i]) { u32 h = find_hash(host_made[i]); while (host_find[h]) h = (h + 1) & (host_find_size - 1); host_find[h] = i; }
  }
  for (u32 h = find_hash(v); host_find[h]; h = (h + 1) & (host_find_size - 1)) if (host_made[host_find[h]] == v) return host_find[h];
  return 0;
}
static int weak_keys(u8* key) { // Marks key when a new one is found. While building a group, puts it in the same group as the WeakMap
  int more = 0;
  for (i32 w = 0; w < porf_gc_weakmaps.len + porf_gc_weakrefs.len; w++) {
    const int map = w < porf_gc_weakmaps.len;
    const u32 body = map ? porf_gc_weakmaps.items[w] : porf_gc_weakrefs.items[w - porf_gc_weakmaps.len];
    if (body == host_own[0] || body == host_own[1]) continue;
    u32 n = 1;
    const jsbits* k = (const jsbits*)(MEM + (map ? porf_gc_array_entries_shallow(*(i32*)(MEM + body), &n) : (i32)body));
    for (u32 i = 0; i < n; i++) {
      const u32 id = find(k[i]);
      if (!id || key[id]) continue;
      key[id] = more = 1;
      if (host_group_of && body >= porf_heap_base && (host_group = host_group_of[porf_gc_gran(body)])) { mark(host_made[id]); porf_gc_drain_mark_queue(); }
    }
  }
  return more;
}

static void next_group(u32* n) { porf_gc_drain_mark_queue(); if (*n < GROUP_MAX) ++*n; host_group = *n; }
static void force(jsbits v) { if (alive(v)) edge(group_of(porf_unpack(v))); else porf_gc_mark_jsbits(v); }

void host_gc_mark(void) {
  u32 count = 0;
  for (u32 i = 1; i < host_ids; i++) count += host_made[i] != 0;
  for (u32 g = 0; g < host_guests; g++) count += host_guest[g] != 0;
  const int deep = count >= host_next;
  host_slot args[HOST_MAX]; memcpy(args, host_buf, sizeof args);
  list copies = { 0 }; // Copies are kept only while the browser that received them uses them
  for (u32 i = 1; i < host_ids; i++) if ((host_flag[i] & (HOST_COPY | HOST_SENT)) == HOST_COPY) { host_flag[i] |= HOST_SENT; add(&copies, i); }
  if (copies.n) host_list(OP_COPIES, &copies, 1);
  free(copies.at);
  for (u32 i = 0; i < host_args; i++) { // Arguments about to be passed
    const u32 t = args[i].tag, v = (u32)args[i].v;
    if ((t == H_OBJ || t == H_FN || t == H_ARRAY) && v < host_ids) mark(host_made[v]);
    if (t == H_GUEST) mark(host_guest[v]);
  }
  for (u32 i = 0; i < go_helds; i++) mark(go_held[i]);
  if (!deep) for (u32 g = 0; g < host_guests; g++) mark(host_guest[g]);
  for (u32 i = 1; i < host_ids; i++) if (!deep && (host_flag[i] || host_owned[i])) mark(host_made[i]);
  settle();
  u8* const key = calloc(host_ids, 1); // WeakMap keys
  if (!deep) {
    while (weak_keys(key)) { for (u32 i = 1; i < host_ids; i++) if (key[i]) mark(host_made[i]); settle(); }
    free(key); free(host_find); host_find = 0;
    return;
  }

  // 1. Things used somewhere
  i32* const tree = malloc(host_ids * 4); // tree in weak.js. -2 is not in JS, -3 is already gone, -4 is not covered
  for (u32 i = 0; i < host_ids; i++) tree[i] = !i || host_flag[i] & HOST_COPY ? -4 : host_made[i] ? 0 : -2;
  for (u32 i = 0; i < host_args; i++) if ((args[i].tag == H_OBJ || args[i].tag == H_FN || args[i].tag == H_ARRAY) && args[i].v < host_ids && tree[(u32)args[i].v] == -2) tree[(u32)args[i].v] = -4;
  host_list(OP_TREES, &(list){ (u32*)tree, host_ids }, 1);
  for (u32 i = 1; i < host_ids; i++) if (tree[i] == -3) host_forget(i);
  u32* const used = calloc(host_ids + 1, 4); // tree -> 1 if used. Later also used for the group number
  u8* const active = calloc(host_ids, 1);
#define ENTRY(i) (host_flag[i] & HOST_PIN || host_owned[i] || key[i]) // Things whose listeners and information in JS are kept as long as they remain in the browser
  for (int more = 1; more;) {
    more = weak_keys(key);
    for (u32 i = 1; i < host_ids; i++) if (tree[i] > 0 && !used[tree[i]] && alive(host_made[i])) used[tree[i]] = more = 1;
    for (u32 i = 1; i < host_ids; i++) {
      if (tree[i] < -1 || active[i]) continue;
      if (alive(host_made[i]) || (ENTRY(i) && (tree[i] == 0 || (tree[i] > 0 && used[tree[i]])))) { active[i] = more = 1; mark(host_made[i]); }
    }
    for (u32 g = 0; g < host_guests; g++) if (host_guest[g] && host_owner[g] > 0 && active[host_owner[g]]) more |= mark(host_guest[g]);
    settle();
  }

  // 2. The rest can be reached only through the browser
  list ids = { 0 }, id_groups = { 0 }, entries = { 0 }, entry_groups = { 0 }, fns = { 0 }, fn_groups = { 0 };
  u32 groups = 0;
  host_group_of = calloc((porf_heap_top >> 4) + 1, 2); host_edge_seen = calloc(GROUP_MAX + 1, 4);
  u32* const group = calloc(host_ids, 4); // Group of the element. The same within one tree
  memset(used, 0, (host_ids + 1) * 4);
  for (u32 i = 1; i < host_ids; i++) if (tree[i] >= -1 && !active[i] && ENTRY(i)) {
    if (tree[i] > 0 && used[tree[i]]) { porf_gc_drain_mark_queue(); host_group = used[tree[i]]; }
    else { next_group(&groups); if (tree[i] > 0) used[tree[i]] = host_group; }
    group[i] = host_group; add(&entries, i); add(&entry_groups, host_group);
    force(host_made[i]);
  }
  for (u32 i = 1; i < host_ids; i++) if (host_flag[i] & HOST_COPY && host_made[i]) { next_group(&groups); add(&entries, i); add(&entry_groups, host_group); force(host_made[i]); }
  for (u32 g = 0; g < host_guests; g++) if (host_guest[g] && (host_owner[g] < 0 ? !alive(host_guest[g]) || group_of(porf_unpack(host_guest[g])) : !active[host_owner[g]])) {
    if (host_owner[g] < 0) next_group(&groups); else { porf_gc_drain_mark_queue(); host_group = group[host_owner[g]]; }
    add(&fns, g); add(&fn_groups, host_group);
    force(host_guest[g]);
  }
  porf_gc_drain_mark_queue(); host_group = 0;
  do settle(); while (weak_keys(key));
  for (u32 i = 1; i < host_ids; i++) if (tree[i] >= -1 && !active[i] && host_made[i] && alive(host_made[i])) { add(&ids, i); add(&id_groups, group_of(porf_unpack(host_made[i]))); }
  host_weak = ids.n + fns.n;
  if (ids.n) host_list(OP_WEAKEN, (list[]){ ids, id_groups, entries, entry_groups, fns, fn_groups, host_edges }, 7);
  free(host_group_of); host_group_of = 0; free(host_edge_seen); host_edges.n = host_statics.n = 0; host_group = 0;
  free(ids.at); free(id_groups.at); free(entries.at); free(entry_groups.at); free(fns.at); free(fn_groups.at);
  free(key); free(host_find); host_find = 0; free(tree); free(used); free(active); free(group);
  memcpy(host_buf, args, sizeof args);
  host_deep = 1;
}
void host_gc_sweep(void) {
  list gone = { 0 };
  u32 count = 0;
  for (u32 i = 1; i < host_ids; i++) {
    if (!host_made[i]) continue;
    if (!alive(host_made[i])) { host_forget(i); add(&gone, i); continue; }
    count++;
  }
  for (u32 g = 0; g < host_guests; g++) count += host_guest[g] != 0;
  if (host_deep) { host_deep = 0; count -= host_weak; host_next = count * 2 > 512 ? count * 2 : 512; } // Things made weak will soon be gone
  if (gone.n) host_list(OP_RELEASE, &gone, 1);
  gone.n = 0;
  for (u32 i = 0; i < go_boxes; i++) if (go_box[i] && !alive(go_box[i])) { go_box[i] = 0; add(&gone, i); }
  if (gone.n) host_list(OP_GONE, &gone, 1);
  host_swept = 1;
  free(gone.at);
}
// The browser's GC removed the value of the number
__attribute__((export_name("drop"))) void guest_drop(u32 function, u32 n) {
  if (!function) { host_forget(n); return; }
  if (n >= host_guests) return; // -1 is the entry point called at startup
  if (host_owner[n] > 0) host_owned[host_owner[n]]--;
  host_guest[n] = 0; host_owner[n] = -1; host_free[host_frees++] = n;
}

__attribute__((export_name("init"))) void guest_init(void) { host_stack_end = host_stack_limit = (uintptr_t)__builtin_frame_address(0) - (host_unwind() ? STACK_MAX : STACK_FIXED); host_depth = 1; porf_guest_main(0, 0); p_builtins___Porffor_promise_runJobs(); host_depth = 0; }
static void dispatch(u32 id, u32 n) {
  jsbits a[2] = { porf_pack(porf_box_num((i32)id)), porf_pack(porf_box_num(n)) };
  host_depth++;
  porf_call_dynamic(host_dispatch, JV_UNDEFINED, JV_UNDEFINED, 2, a);
  host_depth--;
}
static void before(u32 n) {
  // Intermediate values are in wasm local variables, where the GC cannot see them. Collect only when nothing is running.
  if (host_depth) return;
  porf_weak_job_end();
  if (host_gc_due) { host_gc_due = 0; host_gc_open = 1; host_args = n; host_slot saved[HOST_MAX]; memcpy(saved, host_buf, sizeof saved); porf_gc_collect(0); memcpy(host_buf, saved, sizeof saved); host_gc_open = 0; }
}
static void after(void) { if (host_depth == 0) { host_depth = 1; const host_slot r = host_buf[0]; p_builtins___Porffor_promise_runJobs(); host_buf[0] = r; host_depth = 0; } }
__attribute__((export_name("call"))) void guest_call(u32 id, u32 n) { before(n); dispatch(id, n); after(); }

// Passing values to and from Go components. Between enter and leave, place values with send and call ask. Promise continuations run in leave
__attribute__((export_name("enter"))) void guest_enter(void) { before(0); host_depth++; }
__attribute__((export_name("leave"))) void guest_leave(void) { host_depth--; after(); }
__attribute__((export_name("send"))) void* guest_send(u32 slots, u32 text) {
  if (slots + text > go_in_cap) { go_in_cap = (slots + text) * 2; free(go_in); go_in = malloc(go_in_cap); }
  go_text = (char*)go_in + slots;
  return go_in;
}
__attribute__((export_name("ask"))) void guest_ask(void) { dispatch(-2, 0); }
__attribute__((export_name("out"))) void* guest_out(void) { return go_out; }
__attribute__((export_name("letgo"))) void guest_let_go(u32 i) { go_held[i] = 0; go_held_free[go_held_frees++] = i; }
