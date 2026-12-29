// 生成されたCの最後に付ける。mainの代わりに、外から何度も入れるようにする。
__attribute__((export_name("init"))) void guest_init(void) { host_depth = 1; porf_guest_main(0, 0); p_builtins___Porffor_promise_runJobs(); host_depth = 0; }
__attribute__((export_name("call"))) void guest_call(u32 id, u32 n) {
  // 途中の値はwasmの局所変数にあり、GCから見えない。何も動いていないときにだけ集める。
  if (host_depth == 0 && host_gc_due) { host_gc_due = 0; host_gc_open = 1; host_slot saved[HOST_MAX]; memcpy(saved, host_buf, sizeof saved); porf_gc_collect(0); memcpy(host_buf, saved, sizeof saved); host_gc_open = 0; }
  jsbits a[2] = { porf_pack(porf_box_num(id)), porf_pack(porf_box_num(n)) };
  host_depth++;
  porf_call_dynamic(host_dispatch, JV_UNDEFINED, JV_UNDEFINED, 2, a);
  if (--host_depth == 0) { host_depth = 1; const host_slot r = host_buf[0]; p_builtins___Porffor_promise_runJobs(); host_buf[0] = r; host_depth = 0; }
}
