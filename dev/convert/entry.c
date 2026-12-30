// bridge.cjsのCの最後に付ける。mainの代わりに、外から何度も入れるようにする。
int porf_guest_main(int argc, char** argv);
PORF_CC jsval p_builtins___Porffor_promise_runJobs(void);

// --- 深すぎる再帰 ---
//
// JSから作られた関数は、初めにHOST_CALL（wasi.h）で、wasmのメモリ上のスタックをどこまで使ったかを調べる。
// 前に覚えた所より浅いか、STACK_STEPより深ければ、host_stack_checkに来る。ここで2つのことをする。
//  1. STACK_MAXより深ければ、V8と同じくRangeErrorにする。Reactのサーバー側の描画は、これを捕まえて、浅い所からやり直す
//  2. そうでなければ、ブラウザのスタックを巻き戻す（host_unwind）。Goにすると、Cの関数1つがGoの関数1つになり、
//     数千段でブラウザ自身のスタックがあふれる。Goはそれを受け止められず、プログラムごと止まる
// Goにする前のwasmは、巻き戻せない（host_unwindが0を返す）。上限をSTACK_FIXEDに下げて、あふれる前に投げる
uintptr_t host_stack_base = 0; // 最後に巻き戻してから、いちばん浅かった所
static uintptr_t host_stack_limit, host_stack_end; // 本来の上限と、いまの上限
static int host_stack_fixed;
#define STACK_MAX (16u << 20) // 全体は32MB（c.shのstack-size）
#define STACK_SPARE (8u << 20)
#ifndef STACK_FIXED
#define STACK_FIXED (4u << 20)
#endif
extern int host_unwind(void) __attribute__((import_module("host"), import_name("unwind")));
void host_stack_check(uintptr_t at) {
  if (at > host_stack_base) { // 浅い所に戻った
    host_stack_base = at;
    if (at >= host_stack_limit) host_stack_end = host_stack_limit;
    return;
  }
  host_stack_base = at;
  if (at >= host_stack_end) {
    if (host_stack_fixed || host_unwind()) return;
    host_stack_fixed = 1;
    host_stack_end = host_stack_limit += STACK_MAX - STACK_FIXED;
    if (at >= host_stack_end) return;
  }
  // 投げたあとは、受け止める側（catch）が後始末を終えられるように、上限より浅い所に戻るまで、余裕を貸す。
  // 上限のすぐ下で受け止めると、後始末の途中でまた深すぎることになり、Reactが状態を戻し切れない
  host_stack_end = host_stack_limit - STACK_SPARE;
  const u32 p = porf_alloc(8, 45); // RangeError
  *(jsbits*)(MEM + p) = porf_pack(host_too_deep_text);
  porf_throw(porf_box((f64)p, 45));
}

// --- 使い終えたものの解放。PorfforのGCの途中から呼ばれる（c.sh） ---
//
// JSのGCとブラウザのGCは、互いの中を見られない。両方にまたがる輪（要素 → リスナー → 要素）は、どちらからも回収できない。
// そこで、ふだんはブラウザに渡した関数などをすべて残し、番号が増えたときにだけ次のことをする。
//  1. JSから使われているもの、画面にあるもの、画面になくてもその木のどこかがJSから使われているものに印を付ける
//  2. 残りの関数と要素から1つずつたどり、初めて届いたものを組にする。前の組のものに届いたら、組から組への参照として覚える
//  3. 組とその間の参照を、ブラウザの中に作る（weak.js）。ブラウザのGCが輪全体を見られるようになり、
//     関数も要素も使われなくなった組が消える。消えた番号はguest_dropで知らされる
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

static u32 host_group; // いま作っている組。0なら作っていない
static u16* host_group_of; // メモリの場所 -> 組
static u32* host_edge_seen;
static list host_edges, host_statics;
static u32 group_of(jsval v) {
  const u32 p = (u32)porf_gc_value_body(v.val, v.type);
  return p >= porf_heap_base && p < porf_heap_top ? host_group_of[porf_gc_gran(p)] : 0;
}
static void edge(u32 to) { if (to && to != host_group && host_edge_seen[to] != host_group) { host_edge_seen[to] = host_group; add(&host_edges, host_group); add(&host_edges, to); } }
// 印を付けるたびに呼ばれる。参照を持たない文字列などは除く
void host_reach(u32 body, i32 type, int again) {
  if (!host_group || type == 195 || type == 67 || type == 4) return;
  if (body >= porf_heap_base) { u16* const g = host_group_of + porf_gc_gran(body); if (again) edge(*g); else *g = host_group; return; }
  if (type == 6) return;
  if (!again) { add(&host_statics, body); add(&host_statics, host_group); return; }
  for (u32 i = 0; i < host_statics.n; i += 2) if (host_statics.at[i] == body) edge(host_statics.at[i + 1]);
}
// WeakMapの値や、関数に付けたプロパティは、キーの組に入れる。キーがどこからでも使われているなら、WeakMapの組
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

// WeakMapのキーやWeakRefの先になっている要素。ブラウザに残っている限り、JSからも消えたように見えてはいけない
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
static int weak_keys(u8* key) { // 新しく見つかったらkeyに印を付ける。組を作っている間は、WeakMapと同じ組に入れる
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
  list copies = { 0 }; // 写しは、渡した先のブラウザが使っている間だけ残す
  for (u32 i = 1; i < host_ids; i++) if ((host_flag[i] & (HOST_COPY | HOST_SENT)) == HOST_COPY) { host_flag[i] |= HOST_SENT; add(&copies, i); }
  if (copies.n) host_list(OP_COPIES, &copies, 1);
  free(copies.at);
  for (u32 i = 0; i < host_args; i++) { // これから渡す引数
    const u32 t = args[i].tag, v = (u32)args[i].v;
    if ((t == H_OBJ || t == H_FN || t == H_ARRAY) && v < host_ids) mark(host_made[v]);
    if (t == H_GUEST) mark(host_guest[v]);
  }
  for (u32 i = 0; i < go_helds; i++) mark(go_held[i]);
  if (!deep) for (u32 g = 0; g < host_guests; g++) mark(host_guest[g]);
  for (u32 i = 1; i < host_ids; i++) if (!deep && (host_flag[i] || host_owned[i])) mark(host_made[i]);
  settle();
  u8* const key = calloc(host_ids, 1); // WeakMapのキー
  if (!deep) {
    while (weak_keys(key)) { for (u32 i = 1; i < host_ids; i++) if (key[i]) mark(host_made[i]); settle(); }
    free(key); free(host_find); host_find = 0;
    return;
  }

  // 1. どこかで使われているもの
  i32* const tree = malloc(host_ids * 4); // weak.jsのtree。-2はJSにないもの、-3はもう消えたもの、-4は対象外
  for (u32 i = 0; i < host_ids; i++) tree[i] = !i || host_flag[i] & HOST_COPY ? -4 : host_made[i] ? 0 : -2;
  for (u32 i = 0; i < host_args; i++) if ((args[i].tag == H_OBJ || args[i].tag == H_FN || args[i].tag == H_ARRAY) && args[i].v < host_ids && tree[(u32)args[i].v] == -2) tree[(u32)args[i].v] = -4;
  host_list(OP_TREES, &(list){ (u32*)tree, host_ids }, 1);
  for (u32 i = 1; i < host_ids; i++) if (tree[i] == -3) host_forget(i);
  u32* const used = calloc(host_ids + 1, 4); // 木 -> 使われているなら1。あとで、組の番号にも使う
  u8* const active = calloc(host_ids, 1);
#define ENTRY(i) (host_flag[i] & HOST_PIN || host_owned[i] || key[i]) // ブラウザに残っている限り、JSの中の情報やリスナーも残すもの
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

  // 2. 残りは、ブラウザを経由しないと届かない
  list ids = { 0 }, id_groups = { 0 }, entries = { 0 }, entry_groups = { 0 }, fns = { 0 }, fn_groups = { 0 };
  u32 groups = 0;
  host_group_of = calloc((porf_heap_top >> 4) + 1, 2); host_edge_seen = calloc(GROUP_MAX + 1, 4);
  u32* const group = calloc(host_ids, 4); // 要素の組。同じ木なら同じ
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
  if (host_deep) { host_deep = 0; count -= host_weak; host_next = count * 2 > 512 ? count * 2 : 512; } // 弱くしたものは、じきに消える
  if (gone.n) host_list(OP_RELEASE, &gone, 1);
  gone.n = 0;
  for (u32 i = 0; i < go_boxes; i++) if (go_box[i] && !alive(go_box[i])) { go_box[i] = 0; add(&gone, i); }
  if (gone.n) host_list(OP_GONE, &gone, 1);
  host_swept = 1;
  free(gone.at);
}
// ブラウザのGCが、番号の値を消した
__attribute__((export_name("drop"))) void guest_drop(u32 function, u32 n) {
  if (!function) { host_forget(n); return; }
  if (n >= host_guests) return; // -1は、始めるときに呼ぶ入口
  if (host_owner[n] > 0) host_owned[host_owner[n]]--;
  host_guest[n] = 0; host_owner[n] = -1; host_free[host_frees++] = n;
}

__attribute__((export_name("init"))) void guest_init(void) { host_stack_end = host_stack_limit = (uintptr_t)__builtin_frame_address(0) - STACK_MAX; host_depth = 1; porf_guest_main(0, 0); p_builtins___Porffor_promise_runJobs(); host_depth = 0; }
static void dispatch(u32 id, u32 n) {
  jsbits a[2] = { porf_pack(porf_box_num((i32)id)), porf_pack(porf_box_num(n)) };
  host_depth++;
  porf_call_dynamic(host_dispatch, JV_UNDEFINED, JV_UNDEFINED, 2, a);
  host_depth--;
}
static void before(u32 n) {
  // 途中の値はwasmの局所変数にあり、GCから見えない。何も動いていないときにだけ集める。
  if (host_depth) return;
  porf_weak_job_end();
  if (host_gc_due) { host_gc_due = 0; host_gc_open = 1; host_args = n; host_slot saved[HOST_MAX]; memcpy(saved, host_buf, sizeof saved); porf_gc_collect(0); memcpy(host_buf, saved, sizeof saved); host_gc_open = 0; }
}
static void after(void) { if (host_depth == 0) { host_depth = 1; const host_slot r = host_buf[0]; p_builtins___Porffor_promise_runJobs(); host_buf[0] = r; host_depth = 0; } }
__attribute__((export_name("call"))) void guest_call(u32 id, u32 n) { before(n); dispatch(id, n); after(); }

// Goのコンポーネントとの受け渡し。enterとleaveの間に、sendで値を置いてaskを呼ぶ。Promiseの続きは、leaveで動く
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
