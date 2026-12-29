// bridge.cjsのCの最後に付ける。mainの代わりに、外から何度も入れるようにする。
int porf_guest_main(int argc, char** argv);
PORF_CC jsval p_builtins___Porffor_promise_runJobs(void);
uintptr_t host_stack_end = 0;
#define STACK_MAX (4u << 20)
void host_too_deep(void) {
  const uintptr_t end = host_stack_end;
  host_stack_end = 0; // 例外を作る間は調べない
  const u32 p = porf_alloc(8, 45); // RangeError
  *(jsbits*)(MEM + p) = porf_pack(host_too_deep_text);
  host_stack_end = end;
  porf_throw(porf_box((f64)p, 45));
}
__attribute__((export_name("init"))) void guest_init(void) { host_depth = 1; porf_guest_main(0, 0); p_builtins___Porffor_promise_runJobs(); host_depth = 0; host_stack_end = (uintptr_t)__builtin_frame_address(0) - STACK_MAX; }
__attribute__((export_name("call"))) void guest_call(u32 id, u32 n) {
  // 途中の値はwasmの局所変数にあり、GCから見えない。何も動いていないときにだけ集める。
  if (host_depth == 0 && host_gc_due) { host_gc_due = 0; host_gc_open = 1; host_slot saved[HOST_MAX]; memcpy(saved, host_buf, sizeof saved); porf_gc_collect(0); memcpy(host_buf, saved, sizeof saved); host_gc_open = 0; }
  jsbits a[2] = { porf_pack(porf_box_num((i32)id)), porf_pack(porf_box_num(n)) };
  host_depth++;
  porf_call_dynamic(host_dispatch, JV_UNDEFINED, JV_UNDEFINED, 2, a);
  if (--host_depth == 0) { host_depth = 1; const host_slot r = host_buf[0]; p_builtins___Porffor_promise_runJobs(); host_buf[0] = r; host_depth = 0; }
}
