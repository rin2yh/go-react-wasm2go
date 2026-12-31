package p37

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p36"
	"math"
	"unsafe"
)

func Fn18(m *base.Module) {
	a := m.M
	var b, c int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c == b {
		*(*int32)(unsafe.Add(a, _consts[0])) = 1
		Fn1109(m)
		a = m.M
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn20(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	if l1 == 0 {
		goto a
	}
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = l2
		return
	}
a:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn21(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, d, b int32
	a = *(*int32)(unsafe.Add(c, uint32(l0)+4))
	if a == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(c, uint32(l0)))
	if d == l1 {
		goto b
	}
	b = 0
c:
	return b
a:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = a
	goto c
}
func Fn22(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var a, b int32
	a = 1
	if uint32(a) < uint32(l1) {
		b = l1
	} else {
		b = a
	}
	*(*int32)(unsafe.Add(c, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(c, uint32(l0)+8)) = l0
	{
		m.ExcTag = uint32(int32(0))
		m.ExcVals[0] = uint64(uint32(l0 + 8))
		m.ExcPending = 1
	}
	return
}
func Fn361(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var b, a, e, d, c int32
	b = 0
	if l1 == b {
		c = b
		goto a
	}
	a = b
b:
	e = int32(*(*uint8)(unsafe.Add(f, uint32(l0+a))))
	if e == 0 {
		c = a
		goto a
	}
	d = a + 1
	if l1 != d {
		a = d
		goto b
	}
	c = l1
a:
	return c
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	return a
}
func Fn388(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_close(m, l0)
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, _consts[1])) = a
		return -1
	}
	return 0
}
func Fn465(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[2]))
	return a
}
func Fn467(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn490(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c int32
	var b float64
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(c+-40) < 9 {
		b = float64(1)
	} else {
		b = float64(0)
	}
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn520(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c+d+l0*24)+22)))
	return e
}
func Fn521(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	_ = b
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	e = *(*int32)(unsafe.Add(a, uint32(c+d+l0*24)+8))
	return e
}
func Fn556(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Environ_get(m, l0, l1)
	return a & 65535
}
func Fn557(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Environ_sizes_get(m, l0, l1)
	return a & 65535
}
func Fn558(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Clock_time_get(m, l0, l1, l2)
	return a & 65535
}
func Fn559(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_fdstat_get(m, l0, l1)
	return a & 65535
}
func Fn560(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_fdstat_set_flags(m, l0, l1)
	return a & 65535
}
func Fn561(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_get(m, l0, l1)
	return a & 65535
}
func Fn562(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_prestat_dir_name(m, l0, l1, l2)
	return a & 65535
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_read(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn564(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_seek(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Fd_write(m, l0, l1, l2, l3)
	return a & 65535
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64, l5 int64, l6 int32, l7 int32) int32 {
	b := m.M
	var a, c, d int32
	a = 0
	for {
		c = int32(*(*uint8)(unsafe.Add(b, uint32(l2+a))))
		if c != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	d = m.Wasi_snapshot_preview1.Path_open(m, l0, l1, l2, a+0, l3, l4, l5, l6, l7)
	b = m.M
	return d & 65535
}
func Fn567(m *base.Module, l0 int32) {
	m.Wasi_snapshot_preview1.Proc_exit(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn568(m *base.Module, l0 int32, l1 int32) int32 {
	var a int32
	a = m.Wasi_snapshot_preview1.Random_get(m, l0, l1)
	return a & 65535
}
func Fn603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	var e, f float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 10 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		d = *(*int32)(unsafe.Add(a, _consts[3]))
		e = *(*float64)(unsafe.Add(a, uint32(l1)))
		f = *(*float64)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(e))))
		*(*float64)(unsafe.Add(a, uint32(l0))) = f
		return
	}
	Fn1758(m, 42, 30520)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn817(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(5 < b) & base.B2i32(b&-129 != 67))
	return
}
func Fn886(m *base.Module, l0 float64) float64 {
	t := m.M
	var a, u, j, k, l, n, o, b, c, p, q, v, e, f, r float64
	var s, d int64
	var g, h, i int32
	a = base.F64_add(l0, float64(-1416.0996898839683))
	if base.F64_ne(a, a) != 0 {
		e = a
		goto a
	}
	s = base.I64_reinterpret_f64(a)
	g = base.I32_wrap_i64(int64(uint64(s) >> 63))
	d = int64(uint64(s)>>32) & 2147483647
	if 1082532650 < uint64(d) {
		goto c
	}
	if uint64(d) <= 1071001154 {
		goto d
	}
	if uint64(d) <= 1072734898 {
		goto e
	}
f:
	u = *(*float64)(unsafe.Add(t, uint32(g<<3)+uint32(_consts[5])))
	h = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), u))
g:
	j = base.F64_convert_i32_s(h)
	k = base.F64_add(a, base.F64_mul(j, float64(-0.6931471803691238)))
	l = base.F64_mul(j, float64(1.9082149292705877e-10))
	n = k
	i = h
	o = l
	b = base.F64_sub(k, l)
h:
	c = base.F64_mul(b, b)
	p = base.F64_sub(b, base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	q = base.F64_add(base.F64_add(n, base.F64_sub(base.F64_div(base.F64_mul(b, p), base.F64_sub(float64(2), p)), o)), float64(1))
	if i == 0 {
		e = q
		goto a
	}
	v = Fn1894(m, q, i)
	t = m.M
	f = v
b:
	r = float64(2.247116418577895e+307)
	return base.F64_mul(base.F64_mul(f, r), r)
a:
	f = e
	goto b
i:
	e = base.F64_add(a, float64(1))
	goto a
e:
	h = g ^ 1 - g
	goto g
d:
	if uint64(d) <= 1043333120 {
		goto i
	}
	n = a
	i = 0
	o = float64(0)
	b = a
	goto h
c:
	if 2146435072 < uint64(d) {
		e = a
		goto a
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		f = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(a, float64(-745.1332191019411)) == 0 {
		goto f
	}
	f = float64(0)
	goto b
}
func Fn889(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b int32
	var d int64
	var e float64
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	b = c + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	e = *(*float64)(unsafe.Add(a, uint32(b)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	return
}
func Fn895(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var a int32
	Fn1758(m, 44, 42416)
	a = m.ExcPending
	if a != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn897(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn904(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn906(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn907(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4675823830210445312
	return
}
func Fn934(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn940(m *base.Module) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, _consts[6]))
	return a
}
func Fn959(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 11 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4675670998094184448
		return
	}
	Fn1758(m, 42, 39512)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	var d, e int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 5 {
		d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		e = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
		return
	}
	Fn1758(m, 42, 39992)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn968(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	var d, e int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 5 {
		d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		e = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = e
		return
	}
	Fn1758(m, 42, 40192)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn969(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 28 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4675681993210462208
		return
	}
	Fn1758(m, 42, 39584)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn975(m *base.Module, l0 float64) float64 {
	var a float64
	a = base.F64_sub(l0, l0)
	return base.F64_div(a, a)
}
func Fn976(m *base.Module, l0 int32, l1 float64) float64 {
	var a float64
	if l0 != 0 {
		a = base.F64_neg(l1)
	} else {
		a = l1
	}
	return base.F64_mul(l1, a)
}
func Fn977(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(3.105036184601418e+231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn978(m *base.Module, l0 int32) float64 {
	var a, b float64
	a = float64(1.2882297539194267e-231)
	if l0 != 0 {
		b = base.F64_neg(a)
	} else {
		b = a
	}
	return base.F64_mul(a, b)
}
func Fn982(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a, b int32
	if 256 < uint32(l1) {
		b = 29
		goto a
	}
	a = Fn568(m, l0, l1)
	c = m.M
	if a != 0 {
		b = a
		goto a
	}
	return 0
a:
	*(*int32)(unsafe.Add(c, _consts[1])) = b
	return -1
}
func Fn1003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn1007(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678100918791569408
	return
}
func Fn1014(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn1015(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 12 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4674763901001269248
		return
	}
	Fn1758(m, 42, 32912)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1072(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn1074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4674778194652430336
	return
}
func Fn1089(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn1100(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 31 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4674774896117547008
		return
	}
	Fn1758(m, 42, 32984)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1108(m *base.Module, l0 int32) {
	Fn567(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1119(m *base.Module, l0 int32, l1 int64, l2 int32) int64 {
	b := m.M
	var f, g, a, c, d int32
	var h, e int64
	f = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	g = m.G0
	a = g - 16
	m.G0 = a
	c = Fn564(m, f, l1, l2&255, a+8)
	b = m.M
	if c == 0 {
		h = *(*int64)(unsafe.Add(b, uint32(a)+8))
		e = h
	} else {
		if c == 76 {
			d = 70
		} else {
			d = c
		}
		*(*int32)(unsafe.Add(b, _consts[1])) = d
		e = -1
	}
	m.G0 = a + 16
	return e
}
func Fn1125(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	c = Fn388(m, b)
	a = m.M
	return c
}
func Fn1126(m *base.Module) int32 {
	return 33729980
}
func Fn1128(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b int32
	_ = c
	c = 33729980
	b = *(*int32)(unsafe.Add(a, _consts[7]))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l0
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = l0
	return l0
}
func Fn1146(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var e, c, f, d, a, g int32
	e = m.G0
	c = e - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l2
	f = m.G0
	d = 112
	a = f - d
	m.G0 = a
	base.MemoryFill(m, a, int32(0), d)
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 7
	g = Fn1143(m, a, l1, l2)
	b = m.M
	m.G0 = a + d
	m.G0 = c + 16
	return g
}
func Fn1152(m *base.Module) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	c = Fn1810(m, b)
	a = m.M
	return c
}
func Fn1153(m *base.Module) {
	a := m.M
	var e, F, f, l, G, w, H, I, J, d, x, n, o, g, h, p int32
	var y, i, z, K, q, L, A, r, N, O, s, B, j, P, t, C int32
	var Q, b, R, D int64
	var E, S, c, k, u, v float64
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	F = m.G0
	f = F - 16
	m.G0 = f
	l = 1
	if e < l {
		t = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	w = int32(uint32(e) >> 5)
	Q = *(*int64)(unsafe.Add(a, uint32(G+w&67108608+w&224)))
	if int64(uint64(Q)>>(uint(base.I64_extend_i32_u(int32(uint32(e)>>4)))%64))&1 == 0 {
		t = l
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	if J != 0 {
		goto d
	}
	d = H
e:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	n = x + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(o) <= uint32(d) {
		j = d
		goto f
	}
	g = e + d<<4 + x + 16
	h = d
	p = d
g:
	b = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	if 18444492273895866367 < uint64(b) {
		goto h
	}
	E = base.F64_reinterpret_i64(b)
	i = 1
	k = E
	u = E
b:
	z = base.I32_trunc_sat_f64_s(u)
	if z < 1 {
		q = i
		v = k
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	if uint32(z) < uint32(K) {
		goto i
	}
	q = i
	v = k
c:
	L = Fn1796(m, v, q)
	a = m.M
	if L == 0 {
		s = h
		goto j
	}
i:
	if p == h {
		goto k
	}
	A = 4
	r = n + 8 + h<<(uint(A)%32)
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = N
	*(*int64)(unsafe.Add(a, uint32(r))) = b
	O = *(*int32)(unsafe.Add(a, uint32(g+A)))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = O
k:
	s = h + 1
j:
	B = p + 1
	if o != B {
		g = g + 16
		h = s
		p = B
		goto g
	}
	j = s
f:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	if P != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = j
l:
	t = base.B2i32(j != o)
a:
	m.G0 = f + 16
	if t == 0 {
		goto m
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[13])) = C
	*(*int32)(unsafe.Add(a, _consts[14])) = C
m:
	return
d:
	d = I
	goto e
h:
	if b&4398046511104 == 0 {
		goto n
	}
	Fn1739(m, f, b)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	S = *(*float64)(unsafe.Add(a, uint32(f)))
	c = S
	D = R
o:
	y = base.I32_wrap_i64(D)
	if y == 4 {
		goto p
	}
	i = y
	k = c
	u = c
	goto b
n:
	c = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	D = int64(uint64(b)>>43) & 255
	goto o
p:
	if base.F64_lt(c, float64(2.251799813685248e+15)) != 0 {
		q = 4
		v = c
		goto c
	}
	i = 4
	k = c
	u = base.F64_add(c, float64(-2.251799813685248e+15))
	goto b
}
func Fn1198(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var c, b, d, e int32
	_ = e
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 33561521
	*(*int32)(unsafe.Add(a, uint32(b))) = 33561770
	d = *(*int32)(unsafe.Add(a, _consts[15]))
	e = Fn1732(m, d, 33561788, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1203(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, d, c int32
	var e int64
	var f float64
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	d = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	c = b + d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	return
}
func Fn1205(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	Fn890(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn1260(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, c, a, e, f, g int32
	var h int64
	_ = e
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = Fn569(m, 33554496, a)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	h = *(*int64)(unsafe.Add(b, uint32(a)))
	f = *(*int32)(unsafe.Add(b, uint32(a)+8))
	g = base.I32_div_s(f, int32(1000000))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(base.F64_mul(base.F64_convert_i64_s(h), float64(1000)), base.F64_convert_i32_s(g))
	m.G0 = a + c
	return
}
func Fn1316(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var g, h, i, j, k int32
	var e, f, l, n, c, b, d int64
	_, _, _ = g, j, k
	g = 0
	e = *(*int64)(unsafe.Add(a, _consts[16]))
	f = *(*int64)(unsafe.Add(a, _consts[17]))
	if e|f != 0 {
		c = e
		b = f
		goto b
	}
	h = Fn982(m, 33732104, 8)
	a = m.M
	if h != 0 {
		goto a
	}
	i = Fn982(m, 33732112, 8)
	a = m.M
	if i != 0 {
		goto a
	}
	j = 0
	l = *(*int64)(unsafe.Add(a, _consts[16]))
	n = *(*int64)(unsafe.Add(a, _consts[17]))
	c = l | 1
	b = n
b:
	k = 0
	d = c ^ b
	*(*int64)(unsafe.Add(a, _consts[16])) = base.I64_rotl(d, int64(37))
	*(*int64)(unsafe.Add(a, _consts[17])) = base.I64_rotl(b, int64(24)) ^ d<<16 ^ d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_mul(base.F64_convert_i64_u(int64(uint64(c+b)>>11)), float64(1.1102230246251565e-16))
	return
a:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1384(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1078(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1385(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1079(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1386(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1080(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1387(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1081(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1388(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1082(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1389(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1083(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1390(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1084(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1391(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1085(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1393(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b int32
	var c, e, f int64
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 16
	return
}
func Fn1394(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1086(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1396(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1090(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1397(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1091(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1398(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1092(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1402(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn548(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1404(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn549(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1405(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn858(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1406(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn956(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1407(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1093(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1408(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1094(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1409(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn957(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1410(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn550(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1411(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1095(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1413(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn786(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1414(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1096(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1415(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn958(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1416(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1097(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1417(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b int32
	var c, e, f int64
	d = m.G0
	b = d - 16
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 16
	return
}
func Fn1418(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn960(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1420(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn961(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1424(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn963(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1425(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn964(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1426(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn965(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1427(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn625(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1439(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn635(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1440(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn966(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1441(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn636(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1442(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1099(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1443(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn552(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1444(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn967(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1445(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn747(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1446(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn787(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1447(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn968(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1452(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1100(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1453(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1101(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1454(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn969(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1455(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn971(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1456(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn1105(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1457(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn972(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1458(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn403(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1469(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn418(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1472(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn421(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1473(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn424(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1475(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn426(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1482(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn443(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1483(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a int32
	Fn444(m, l0)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn1485(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn446(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1486(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	var a int32
	Fn111(m, l0)
	a = m.ExcPending
	if a != 0 {
		return
	}
	return
}
func Fn1489(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	Fn68(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn1676(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn179(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1679(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var c, a, d int32
	var e, f int64
	c = m.G0
	a = c - 16
	m.G0 = a
	e = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	f = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = f
	Fn63(m, l0, a)
	b = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	m.G0 = a + 16
	return
}
func Fn1689(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	Fn65(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn1690(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	Fn323(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn1691(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(l1))+4))
	Fn142(m, l0, c)
	a = m.M
	d = m.ExcPending
	if d != 0 {
		return
	}
	return
}
func Fn1701(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e int32
	var f float64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 4294967293 < uint32(b+-40) {
		d = *(*int32)(unsafe.Add(a, _consts[3]))
		f = *(*float64)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(f))+148))
		return e
	}
	Fn1758(m, 42, 0)
	a = m.M
	c = m.ExcPending
	if c != 0 {
		return 0
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1706(m *base.Module) {
	a := m.M
	var h, i, b, j, e, f, k, c, d, l, g int32
	h = *(*int32)(unsafe.Add(a, _consts[18]))
	if h != -1 {
		goto c
	}
	i = m.G0
	b = i - 16
	m.G0 = b
	j = Fn557(m, b+12, b+8)
	a = m.M
	if j != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != 0 {
		goto d
	}
	g = 33732120
e:
	*(*int32)(unsafe.Add(a, _consts[18])) = g
	m.G0 = b + 16
c:
	return
a:
	Fn1108(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = e + 1
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = Fn383(m, k)
	a = m.M
	if c == 0 {
		goto b
	}
	d = Fn387(m, f, 4)
	a = m.M
	if d != 0 {
		goto f
	}
	Fn385(m, c)
	a = m.M
b:
	Fn1108(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = Fn556(m, d, c)
	a = m.M
	if l == 0 {
		g = d
		goto e
	}
	Fn385(m, c)
	a = m.M
	Fn385(m, d)
	a = m.M
	goto a
}
func Fn1712(m *base.Module, l0 int32, l1 int32) int32 {
	return l0
}
func Fn1716(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, f, g, h, l, n, o, i, j, p, q, r, d, e, s, t int32
	var u, v, k, c int32
	a = l1
	if l0 == 0 {
		return 0
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	if 127 < uint32(a) {
		goto c
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
a:
	return c
b:
	c = k
	goto a
c:
	f = *(*int32)(unsafe.Add(b, _consts[19]))
	if f != 0 {
		h = f
		goto d
	}
	g = 33729988
	*(*int32)(unsafe.Add(b, _consts[19])) = g
	h = g
d:
	l = *(*int32)(unsafe.Add(b, uint32(h)))
	if l != 0 {
		goto e
	}
	if a&-128 == 57216 {
		goto f
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = 25
g:
	k = -1
	goto b
e:
	if 2047 < uint32(a) {
		goto h
	}
	n = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(n)
	o = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(o)
	c = 2
	goto a
f:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	c = 1
	goto a
h:
	if uint32(a) < 55296 {
		goto i
	}
	if a&-8192 != 57344 {
		goto j
	}
i:
	i = 63
	j = 128
	p = a&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(p)
	q = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(q)
	r = int32(uint32(a)>>6)&i | j
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(r)
	c = 3
	goto a
j:
	if !(1048575 < uint32(a+-65536)) {
		d = 63
		e = 128
		s = a&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(s)
		t = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(t)
		u = int32(uint32(a)>>6)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(u)
		v = int32(uint32(a)>>12)&d | e
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(v)
		c = 4
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[1])) = 25
	goto g
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var f, c, g, a, d, e, h int32
	f = m.G0
	c = f - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l3
	g = m.G0
	a = g - 128
	m.G0 = a
	if l1 != 0 {
		d = l0
	} else {
		d = a + 126
	}
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = d
	e = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = l1 - base.B2i32(l1 != e)
	base.MemoryFill(m, a, e, int32(112))
	*(*uint8)(unsafe.Add(b, uint32(d))) = uint8(e)
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 746
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	h = Fn1717(m, a, l2, l3)
	b = m.M
	m.G0 = a + 128
	m.G0 = c + 16
	return h
}
func Fn1731(m *base.Module, l0 int32) {
	Fn1131(m)
	Fn567(m, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.M
	var d, b, a, e int32
	d = m.G0
	b = 16
	a = d - b
	m.G0 = a
	*(*int32)(unsafe.Add(c, uint32(a)+12)) = l2
	e = Fn1717(m, l0, l1, l2)
	c = m.M
	m.G0 = a + b
	return e
}
func Fn1734(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, a, c, e int32
	d = m.G0
	a = d - 128
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+116)) = l0
	c = 0
	*(*int32)(unsafe.Add(b, uint32(a)+120)) = 2147483646
	base.MemoryFill(m, a, c, int32(112))
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(c)
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = -1
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 746
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 116
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = a + 127
	e = Fn1717(m, a, l1, l2)
	b = m.M
	m.G0 = a + 128
	return e
}
func Fn1735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l2
	d = Fn1721(m, l0, 2147483647, l1, l2)
	b = m.M
	m.G0 = a + 16
	return d
}
func Fn1739(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l1)), float64(2.251799813685248e+15))
	return
}
func Fn1743(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, _consts[20]))
	if a != 0 {
		m.T0[a].(func(*base.Module, int32))(m, l0)
		b = m.M
		c = m.ExcPending
		if c != 0 {
			return
		}
		return
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1747(m *base.Module, l0 float64) int32 {
	var a, b int32
	if base.F64_lt(l0, float64(0)) != 0 {
		a = -2147483648
	} else {
		a = 2147483647
	}
	if base.F64_ne(l0, l0) != 0 {
		b = 0
	} else {
		b = a
	}
	return b
}
func Fn1748(m *base.Module, l0 float64) int32 {
	var a int32
	if base.F64_gt(l0, float64(0)) != 0 {
		a = -1
	} else {
		a = 0
	}
	return a
}
func Fn1820(m *base.Module) {
	a := m.M
	var b, c int32
	b = 0
	c = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = c + 1
	*(*int32)(unsafe.Add(a, _consts[22])) = b
	return
}
func Fn1835(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, d, e, b, h, i, j, c, k, f int32
	_ = g
	g = 0
	d = 6
	e = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	b = *(*int32)(unsafe.Add(a, _consts[24]))
	h = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(h) <= uint32(b) {
		j = Fn1760(m, e, d)
		a = m.M
		c = j
	} else {
		*(*int32)(unsafe.Add(a, _consts[24])) = b + e
		i = *(*int32)(unsafe.Add(a, _consts[26]))
		*(*uint8)(unsafe.Add(a, uint32(i+int32(uint32(b)>>4)))) = uint8(d)
		c = b
	}
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	f = c + k
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = l0
	return c
}
func Fn1840(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	b = c + l0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d) <= uint32(l1) {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if uint32(e) <= uint32(l1) {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int64)(unsafe.Add(a, uint32(c+f+l1<<3))) = 0
		}
	}
	return
}
func Fn1868(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, l, c, e, n, o, d, f, g, p, h, b, i, q, r, s int32
	var t, j, u, v int32
	_, _, _, _, _, _ = k, n, p, r, t, v
	k = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = l1
	*(*int32)(unsafe.Add(a, _consts[28])) = l0
	l = m.G0
	c = l - 16
	m.G0 = c
	e = base.MemoryGrow(m, int32(2048))
	a = m.M
	if e == -1 {
		i = 1
		q = *(*int32)(unsafe.Add(a, _consts[15]))
		r = Fn1711(m, 33561874, 33, i, q)
		a = m.M
		Fn1731(m, i)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = 0
		*(*int64)(unsafe.Add(a, _consts[29])) = 134217728
		*(*int32)(unsafe.Add(a, _consts[3])) = e << 16
		o = *(*int32)(unsafe.Add(a, _consts[30]))
		d = (o + 8191) & -8192
		*(*int32)(unsafe.Add(a, _consts[12])) = d
		*(*int32)(unsafe.Add(a, _consts[31])) = d
		f = d + 65536
		if 134217729 <= uint32(f) {
			*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(f&-1048576) + 1048576
			s = *(*int32)(unsafe.Add(a, _consts[15]))
			t = Fn1732(m, s, 33561908, c)
			a = m.M
			Fn1731(m, 1)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = base.MemoryGrow(m, int32(300))
			a = m.M
			if g == -1 {
				j = 1
				u = *(*int32)(unsafe.Add(a, _consts[15]))
				v = Fn1711(m, 33561834, 39, j, u)
				a = m.M
				Fn1731(m, j)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				p = 0
				h = 16
				b = g << (uint(h) % 32)
				*(*int32)(unsafe.Add(a, _consts[26])) = b
				*(*int32)(unsafe.Add(a, _consts[9])) = b + 8388608
				*(*int32)(unsafe.Add(a, _consts[32])) = b + 12582912
				*(*int32)(unsafe.Add(a, _consts[33])) = b + 12845056
				*(*int32)(unsafe.Add(a, _consts[34])) = b + 13369344
				m.G0 = c + h
				return
			}
		}
	}
}
func Fn1875(m *base.Module, l0 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
func Fn1881(m *base.Module) int32 {
	return 33800064
}
func Fn1882(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, d, c int32
	a = Fn384(m, l0+16, 4)
	b = m.M
	if a == 0 {
		d = 0
		*(*int32)(unsafe.Add(b, _consts[1])) = 48
		c = d
	} else {
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(l0)<<5 | 4
		c = a + 16
	}
	return c
}
func Fn1891(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, b int32
	a = 0
	for {
		b = int32(*(*uint8)(unsafe.Add(c, uint32(l0+a))))
		if b != 0 {
			a = a + 1
			continue
		}
		break
		break
	}
	return a + 0
}
