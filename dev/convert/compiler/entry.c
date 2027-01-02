// Appended to the C of compiler/bridge.cjs. Instead of main, it allows repeated entry from outside.
int porf_guest_main(int argc, char** argv);
PORF_CC jsval p_builtins___Porffor_promise_runJobs(void);

// Functions generated from JS start with HOST_CALL (wasi.h). Beyond STACK_MAX, throw a RangeError as V8 does. The compiler runs in Go outside the browser, where the stack grows as needed, so nothing is unwound
uintptr_t host_stack_base = 0;
static uintptr_t host_stack_limit, host_stack_end;
#define STACK_MAX (24u << 20) // The whole stack is 32 MB (stack-size in c.sh)
#define STACK_SPARE (4u << 20)
void host_stack_check(uintptr_t at) {
  const int shallower = at > host_stack_base;
  host_stack_base = at;
  if (shallower) {
    if (at >= host_stack_limit) host_stack_end = host_stack_limit;
    return;
  }
  if (at >= host_stack_end) return;
  host_stack_end = host_stack_limit - STACK_SPARE;
  const u32 p = porf_alloc(8, 45); // RangeError
  *(jsbits*)(MEM + p) = porf_pack(host_too_deep_text);
  porf_throw(porf_box((f64)p, 45));
}

// Called from within Porffor's GC (patch.go). Nothing is shared with the outside, so only the values held in C are added
void host_gc_mark(void) {
  porf_gc_mark_jsbits(porf_pack(host_entry)); porf_gc_mark_jsbits(porf_pack(host_too_deep_text)); porf_gc_mark_jsbits(porf_pack(host_kept));
  porf_gc_drain_mark_queue();
  while (porf_gc_mark_weakmap_values_once() | porf_gc_mark_underlying_stores()) porf_gc_drain_mark_queue();
}
void host_gc_sweep(void) {}
void host_reach(u32 body, i32 type, int again) {}
void host_reach_through(jsval key, u32 map, jsval v) { porf_gc_mark_js_now(v.val, v.type); }

__attribute__((export_name("init"))) void guest_init(void) {
  host_stack_end = host_stack_limit = (uintptr_t)__builtin_frame_address(0) - STACK_MAX;
  porf_guest_main(0, 0); p_builtins___Porffor_promise_runJobs();
}
// Room for the file name, the code and the options, one after another in UTF-16
__attribute__((export_name("input"))) void* guest_input(u32 units) {
  if (units > host_in_cap) {
    free(host_in); host_in = malloc((size_t)units * 4); host_in_cap = host_in ? units * 2 : 0;
    if (!host_in) __builtin_trap(); // Go turns the trap into an error and starts a new instance
  }
  return host_in;
}
// Intermediate values are in wasm local variables, where the GC cannot see them. Collect only between compilations
__attribute__((export_name("compile"))) void* guest_compile(u32 name, u32 code, u32 options) {
  porf_weak_job_end();
  host_kept = JV_UNDEFINED;
  if (host_gc_due) { host_gc_due = 0; host_gc_open = 1; porf_gc_collect(0); host_gc_open = 0; }
  jsbits a[3] = { porf_pack(porf_box_num(name)), porf_pack(porf_box_num(code)), porf_pack(porf_box_num(options)) };
  porf_call_dynamic(host_entry, JV_UNDEFINED, JV_UNDEFINED, 3, a);
  p_builtins___Porffor_promise_runJobs();
  return &host_out;
}
