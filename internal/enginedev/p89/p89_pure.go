package p89

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p88"
	"math"
	"unsafe"
)

func Fn25(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, d, e, q int32
	var f, r, s, t, u, v, w, g, h, x, y, z, A int64
	var i, j, c float64
	k = m.G0
	b = k - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+96)) < 131073 {
		goto d
	}
	Fn1438(m, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn459(m, b+80, l1, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l3))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn459(m, b+64, l1, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(b)+64))
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if h != 1 {
		goto e
	}
	if g != 1 {
		goto a
	}
	if base.F64_ne(j, i) != 0 {
		goto a
	}
	c = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2144
	return
b:
	return
a:
	c = float64(0)
	goto c
e:
	d = base.I32_wrap_i64(g)
	e = base.I32_wrap_i64(h)
	if e&-129 != 67 {
		goto f
	}
	if d&-129 == 67 {
		goto g
	}
f:
	if e != d {
		goto a
	}
	if base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(i) {
		goto a
	}
	c = float64(1)
	goto c
g:
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	q = Fn3809(m, b+16, b)
	a = m.M
	if q == 0 {
		goto a
	}
	c = float64(1)
	goto c
}
func Fn26(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o int32
	var e, p float64
	var d, q, r, s, t, u, v, w, f, x, y, z, A, B, g int64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	e = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = e
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn3828(m, b+128, b+96, 91560, 1568384)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn380(m, b+112, l1, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn380(m, b+112, l1, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 2224
		return
	}
a:
	return
}
func Fn28(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, q, r, s, t, u, e, f, g, v, w int32
	var h, i, j, x, y, z, A, B, k, C, D, E, l int64
	var c, n, d, o float64
	p = m.G0
	a = p - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	q = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(q-(a+160)) < 131073 {
		goto b
	}
	Fn1438(m, a+160)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if s == 0 {
		goto c
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	j = 4676900252094038016
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	x = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	Fn1788(m, a+144, a+64, a+48, -1554927784)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if z == 1 {
		e = a + 144
		goto d
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	Fn1534(m, a+80, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = a + 80
d:
	c = *(*float64)(unsafe.Add(b, uint32(e)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_s(g | 4)
	C = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	Fn1570(m, a+112, a+16, 48512, a, 1543616, 1)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		l = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
		*(*int64)(unsafe.Add(b, uint32(l0))) = l
		m.G0 = a + 2208
		return
	}
a:
	return
c:
	Fn3716(m, 42, 85048)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		f = 0
		goto g
	}
	n = float64(4.294967296e+09)
	d = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(d, float64(0)) != 0 {
		goto h
	}
	o = d
i:
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
g:
	g = f
	goto f
h:
	o = base.F64_add(d, n)
	goto i
}
func Fn35(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var i, b, j, k, l, n, o, d, p, e, q int32
	var r, s, f, c, g, t, u, v, w, x, y, z, A, B, C, D int64
	var h int64
	i = m.G0
	b = i - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+256)) < 131073 {
		goto a
	}
	Fn1438(m, b+256)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	Fn3828(m, b+240, b+144, 145080, 1301912)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	d = Fn3696(m, n, 6)
	a = m.M
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(e))) = o + 198
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	f = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn508(m, b+160, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2304
		return
	}
b:
	return
}
func Fn36(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, e, h, y, i, j, k, z, l, n, A int32
	var B, C, D, E, F, G, H int64
	var o, d, p, f, q, I, c, r, g, s, J float64
	t = m.G0
	b = t - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+112)) < 131073 {
		goto b
	}
	Fn1438(m, b+112)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn3828(m, b+96, b+32, 122232, 1167344)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	e = x + l1
	o = *(*float64)(unsafe.Add(a, uint32(e)+3368))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3376)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(h) & 255
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if D == 1 {
		i = b + 96
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn1534(m, b+64, b+16)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	i = b + 64
c:
	d = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	if h&255 == 1 {
		c = o
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn1534(m, b+48, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+48))
	c = I
f:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3424)))
	J = *(*float64)(unsafe.Add(a, uint32(e)+3416))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(A != 1) | base.F64_ne(J, base.F64_convert_i32_s(n&k)))
	m.G0 = b + 2160
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		j = 0
		goto i
	}
	p = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto j
	}
	q = f
k:
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
i:
	k = j
	goto e
j:
	q = base.F64_add(f, p)
	goto k
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto l
	}
	r = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), r)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto m
	}
	s = g
n:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
l:
	n = l
	goto h
m:
	s = base.F64_add(g, r)
	goto n
}
func Fn65(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, d, r, s, t int32
	var e, u, v, c, w, x, y, z, A, B, C, D, E, F, f int64
	var G, g float64
	h = m.G0
	b = h - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn1438(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	Fn3828(m, b+144, b+96, 86328, 1257632)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if l != 1 {
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = Fn3696(m, n, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + q
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn66(m, l0, b+48, l1, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2208
	return
a:
	return
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn3828(m, b+144, b+80, 368, 1257704)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if C&4294967167 == 67 {
		goto e
	}
	f = 7
	g = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto d
e:
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn3828(m, b+144, b+64, 368, 1257776)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	f = F
	g = G
	goto f
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, f, i, j, g, d, v, w, x, y, c, z, k int32
	var A, l, B, h, C, D, e, E, n, F, G, H, I, J, K, L int32
	var o, N, p int32
	var O, P, Q float64
	var R, q, S, T, U, r, V, W, X, Y int64
	s = m.G0
	b = s - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[8]))))
	g = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	v = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + j
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z+c))) = l1
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	l = A + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B+c)+4)) = 1
	h = f + c
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn1345(m, b+112, C)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn1522(m, b+96, 2)
	a = m.M
	P = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = f + base.I32_trunc_sat_f64_u(P)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(R)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = O
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(E)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12])))
	if n != 0 {
		goto e
	}
	F = Fn3796(m, 190312)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(F)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn2031(m, b+64, b+48, 1073672, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+96))
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = Q
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto g
	}
	Fn3745(m, c)
	a = m.M
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if H != 0 {
		goto h
	}
	Fn3716(m, 42, 85048)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	y = Fn3718(m, j, 37)
	a = m.M
	c = y
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(n)
	goto f
h:
	V = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1570(m, b+64, b+16, 148144, b, 1404080, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	o = Fn3696(m, K, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + N
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = L + 626
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	m.G0 = b + 2176
	return
}
func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, e, l, n, o int32
	var c, d, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D int64
	var f float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	Fn898(m, b+160, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + l1
	f = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[14]))))
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn871(m, l0, l1, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	Fn3828(m, b+128, b+112, 148144, 1415888)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	Fn873(m, l0, l1, b+96, b+80, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, f, i, j, k, g, l, n, o, p, q, r, s, c, d int32
	var e int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H float64
	h = m.G0
	b = h - 4208
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+96) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+96)) < 131073 {
		goto b
	}
	Fn1438(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	g = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681160309895856128
	Fn3745(m, l1)
	a = m.M
	Fn897(m, b+2160, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if uint32(f) <= uint32(b+2160) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+2160)) < 131073 {
		goto c
	}
	Fn1438(m, b+2160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	Fn1345(m, b+2144, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn871(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
g:
	m.G0 = b + 4208
	return
a:
	return
e:
	F = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto g
}
func Fn148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, g, j, k, l, c, n, o, p, q, r, s, t, u, d int32
	var e, f int32
	var v, w float64
	var h, x, y, z, A, B, C, D, E, F, G, H, I, J int64
	i = m.G0
	b = i - 4224
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+96) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+96)) < 131073 {
		goto b
	}
	Fn1438(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = 4681539641407438848
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	Fn3745(m, l1)
	a = m.M
	Fn897(m, b+2176, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	Fn95(m, b+2176, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if uint32(g) <= uint32(b+2176) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+2176)) < 131073 {
		goto c
	}
	Fn1438(m, b+2176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	Fn898(m, b+2160, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = v
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	z = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn100(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
g:
	m.G0 = b + 4224
	return
a:
	return
e:
	I = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto g
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, g, j, k, l, c, n, o, p, q, r, s, t, d, e int32
	var f int32
	var u, v float64
	var h, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	i = m.G0
	b = i - 4224
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+96) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+96)) < 131073 {
		goto b
	}
	Fn1438(m, b+96)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	n = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = 4681146016244695040
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(l1)
	Fn3745(m, l1)
	a = m.M
	Fn897(m, b+2176, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	if uint32(g) <= uint32(b+2176) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+2176)) < 131073 {
		goto c
	}
	Fn1438(m, b+2176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	Fn898(m, b+2160, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = u
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	y = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn100(m, b+80, l1, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	v = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		f = d
		goto f
	}
d:
	f = b
f:
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
g:
	m.G0 = b + 4224
	return
a:
	return
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto g
}
func Fn150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, f, i, j, k, g, l, n, o, p, q, r, s, c, d int32
	var e int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J float64
	h = m.G0
	b = h - 4240
	m.G0 = b
	f = 33030144
	if uint32(f) <= uint32(b+112) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+112)) < 131073 {
		goto b
	}
	Fn1438(m, b+112)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(l1)
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	g = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[15]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[16]))) = 4681194394756317184
	Fn3745(m, l1)
	a = m.M
	Fn897(m, b+2192, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if uint32(f) <= uint32(b+2192) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+2192)) < 131073 {
		goto c
	}
	Fn1438(m, b+2192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	Fn898(m, b+2176, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn98(m, b+96, l1, b+80, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(J) != 0) != 0 {
		e = c
		goto f
	}
d:
	e = b
f:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
g:
	m.G0 = b + 4240
	return
a:
	return
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto g
}
func Fn171(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, c, i, j, k, d, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f, y, z, A, B, C, D, g int64
	h = m.G0
	b = h - 4240
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+80) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+80)) < 131073 {
		goto b
	}
	Fn1438(m, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = 4681158660628414464
	Fn3745(m, l1)
	a = m.M
	if uint32(c) <= uint32(b+2192) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+2192)) < 131073 {
		goto c
	}
	Fn1438(m, b+2192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn3828(m, b+2176, b+64, 84560, 1416824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn3828(m, b+2160, b+48, 84576, 1416896)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	f = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn2475(m, b+2128, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn93(m, b+2192, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
e:
	m.G0 = b + 4240
	return
a:
	return
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto e
}
func Fn193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, c, i, j, k, d, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f, y, z, A, B, C, D, g int64
	h = m.G0
	b = h - 4240
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+80) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+80)) < 131073 {
		goto b
	}
	Fn1438(m, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = 4681158660628414464
	Fn3745(m, l1)
	a = m.M
	if uint32(c) <= uint32(b+2192) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+2192)) < 131073 {
		goto c
	}
	Fn1438(m, b+2192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn3828(m, b+2176, b+64, 84560, 1416824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn3828(m, b+2160, b+48, 84576, 1416896)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	f = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn2475(m, b+2128, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn897(m, b+2192, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
e:
	m.G0 = b + 4240
	return
a:
	return
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto e
}
func Fn214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, c, i, j, k, d, l, n, o, p, q, r, s, t int32
	var u, v, w, x, e, f, y, z, A, B, C, D, g int64
	h = m.G0
	b = h - 4240
	m.G0 = b
	c = 33030144
	if uint32(c) <= uint32(b+80) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+80)) < 131073 {
		goto b
	}
	Fn1438(m, b+80)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	l = 195
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[16]))) = 4681158660628414464
	Fn3745(m, l1)
	a = m.M
	if uint32(c) <= uint32(b+2192) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+2192)) < 131073 {
		goto c
	}
	Fn1438(m, b+2192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn3828(m, b+2176, b+64, 84560, 1416824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	Fn3828(m, b+2160, b+48, 84576, 1416896)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	f = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	y = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn2475(m, b+2128, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Fn897(m, b+2192, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
e:
	m.G0 = b + 4240
	return
a:
	return
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto e
}
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, c, d, g, q, r, s int32
	var f, h, t, u float64
	var i, v, w, x, y, e, j, z, A, B, k int64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+112)) < 131073 {
		goto c
	}
	Fn1438(m, b+112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i != 1 {
		goto e
	}
	if d != 1 {
		goto a
	}
	if base.F64_ne(h, f) != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2176
	return
d:
	return
a:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 7 {
		goto f
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto b
	}
f:
	u = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = u
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn2475(m, b+80, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	goto b
e:
	g = base.I32_wrap_i64(i)
	if g&-129 != 67 {
		goto g
	}
	if d&127 == 67 {
		goto h
	}
g:
	if g != d {
		goto a
	}
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(f) {
		goto a
	}
	goto b
h:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	q = Fn3809(m, b+64, b+48)
	a = m.M
	if q != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p int32
	var e, q, r, s, t, u, v, w, x, y, z, A int64
	var d, f, g, h, B, C, D, c float64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+80)) < 131073 {
		goto d
	}
	Fn1438(m, b+80)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
d:
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	d = float64(0)
	f = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(f, d)|base.F64_lt(f, d) == 1 {
		goto c
	}
	c = d
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2128
	return
b:
	return
c:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn3828(m, b+64, b+32, 94944, 1447568)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	h = float64(1)
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if u != 1 {
		goto f
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(B, float64(1)) != 0 {
		c = h
		goto a
	}
f:
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn3828(m, b+64, b+16, 94944, 1447640)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if x != 1 {
		goto g
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(C, float64(9)) != 0 {
		c = h
		goto a
	}
g:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn3828(m, b+64, b, 94944, 1447712)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	D = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = base.F64_convert_i32_u(base.B2i32(A == 1) & base.F64_eq(D, float64(11)))
	goto a
e:
	g = float64(0)
	if e == 0 {
		c = g
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	l = Fn3702(m, b+48)
	a = m.M
	if l == 0 {
		c = g
		goto a
	}
	goto c
	goto c
}
func Fn292(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, b, E, F, G, c, l, H, s, t, u, v, w, x, I, y int32
	var J, h int32
	var n, o, i, K, d, z, p, A, e, B, q, C, f, L, j float64
	var r, k, N, O, g int64
	D = m.G0
	b = D - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+48)) < 131073 {
		goto c
	}
	Fn1438(m, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto d
	}
c:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	c = G + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	if l != 1 {
		j = n
		h = l
		goto a
	}
	if base.F64_ne(n, float64(0)) != 0 {
		j = n
		h = l
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))))
	if r != 1 {
		f = o
		g = r
		goto b
	}
	if base.F64_ne(o, float64(0)) != 0 {
		f = o
		g = r
		goto b
	}
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = i
	if k == 1 {
		d = i
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn1534(m, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto d
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = K
e:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(u)
	v = t << (uint(u) % 32)
	e = base.F64_convert_i32_s(v)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		x = v
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto i
	}
	B = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), B)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto j
	}
	C = q
k:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(C))
i:
	x = w
h:
	if x&261888 != 0 {
		f = i
		g = k
		goto b
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = 4643211215818981376
	f = i
	g = k
b:
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = f
	y = base.I32_wrap_i64(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(y)
	if uint64(g) < 3 {
		j = f
		h = y
		goto a
	}
	Fn3745(m, l1)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	L = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[23])))
	j = L
	h = J
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(h) & 255
	m.G0 = b + 2096
	return
d:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto l
	}
	z = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), z)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto m
	}
	A = p
n:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
l:
	t = s
	goto g
m:
	A = base.F64_add(p, z)
	goto n
j:
	C = base.F64_add(q, B)
	goto k
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r int32
	var s float64
	var d, t, u, v, w, x, y, z, e, f, g, h, A, B, C, D int64
	var i int64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+192)) < 131073 {
		goto b
	}
	Fn1438(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn3828(m, b+160, b+96, 94400, 1440512)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn2475(m, b+144, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 4686023449825509376
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn341(m, b+144, l1, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto d
}
func Fn349(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p int32
	var q float64
	var d, r, s, t, u, v, w, x, y, z, e, f, A, B, C, D int64
	var E, F, g int64
	h = m.G0
	b = h - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+192)) < 131073 {
		goto b
	}
	Fn1438(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn3828(m, b+160, b+112, 94408, 1440872)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn2480(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 4681285654221422592
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn341(m, b+144, l1, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn367(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, d int32
	var g, u, v, e, w, x, y, z, h, A, B int64
	var C, f, i, j, k, l, c float64
	n = m.G0
	b = n - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+96)) < 131073 {
		goto c
	}
	Fn1438(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn3828(m, b+64, b+48, 376, 1355552)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+64))
	e = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l1))) = C
	if 1 < uint64(e+-1) {
		goto f
	}
	f = float64(0)
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(i, f)|base.F64_lt(i, f) == 1 {
		goto d
	}
	c = f
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2144
	return
a:
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn3828(m, b+80, b+16, 85128, 1355624)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(h+-1) {
		goto g
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+80))
	l = float64(0)
	d = base.F64_gt(k, l) | base.F64_lt(k, l) ^ 1
e:
	c = base.F64_convert_i32_u(d ^ 1)
	goto b
f:
	j = float64(0)
	if e == 0 {
		c = j
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	r = Fn3702(m, b+32)
	a = m.M
	if r == 0 {
		c = j
		goto b
	}
	goto d
g:
	if base.B2i32(h == 0) != 0 {
		d = 1
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	t = Fn3702(m, b)
	a = m.M
	d = base.B2i32(t == 0)
	goto e
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q int32
	var r, s, d, e, t, u, f, c, g, v, w, h int64
	var x float64
	i = m.G0
	a = i - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(j-(a+160)) < 131073 {
		goto b
	}
	Fn1438(m, a+160)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	Fn386(m, a+144, l1)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	Fn3828(m, a+144, a+80, 5712, 1579040)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if o != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.I32_trunc_sat_f64_u(x) == 0 {
		goto d
	}
c:
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	e = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	Fn385(m, a+144, l1, a+64, a+48)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn387(m, a+144, l1, a+32, a+16, a)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 2208
	return
a:
	return
}
func Fn389(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, e, c, o, p, q, f, d, g, r, s int32
	var h, i, t, u, v, w, x int64
	var y, z, A, B float64
	j = m.G0
	b = j - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+80)) < 131073 {
		goto b
	}
	Fn1438(m, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	Fn386(m, b+48, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3584)))
	if o != 7 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+3576))
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto d
	}
c:
	z = *(*float64)(unsafe.Add(a, uint32(c)+3544))
	A = *(*float64)(unsafe.Add(a, uint32(c)+3560))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3568)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3552)))
	f = 2
	Fn1522(m, b+64, f)
	a = m.M
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	d = e + base.I32_trunc_sat_f64_u(B)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = A
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = z
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if g != 0 {
		goto e
	}
	r = Fn3796(m, 217368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(r)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn2031(m, b+48, b+16, 1083968, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
g:
	m.G0 = b + 2128
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto f
}
func Fn397(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, d, e, r, f, c, g, s, t int32
	var h, i, j, u, v, k, w, x, y, z, A int64
	var l, B, C, D float64
	n = m.G0
	b = n - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+112)) < 131073 {
		goto b
	}
	Fn1438(m, b+112)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	Fn395(m, b+96, l1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	if i != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2160
	return
a:
	return
c:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	B = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = B
	j = int64(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn3828(m, b+64, b+32, 90768, 1590848)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+64))
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	f = 2
	Fn1522(m, b+80, f)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = d + base.I32_trunc_sat_f64_u(D)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	if g != 0 {
		goto e
	}
	s = Fn3796(m, 217496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(s)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn2031(m, b+64, b+16, 1084184, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto f
}
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p int32
	var q, r, e float64
	var f, g, s, t, u, v, d, w, x, y, z, A, B, C, h int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn380(m, b+128, l1, b+96, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = e
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn3828(m, b+128, b+48, 91560, 1606040)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn380(m, b+112, l1, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2224
		return
	}
a:
	return
}
func Fn407(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q int32
	var d, e, r, f, g, s, t, u, h, v, w, x, i int64
	var y, z, A, B float64
	j = m.G0
	b = j - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	y = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = y
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn3828(m, b+80, b+64, 91560, 1533392)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = z
	if uint32(base.I32_wrap_i64(f)) < 3 {
		goto c
	}
	Fn3745(m, l1)
	a = m.M
c:
	A = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = A
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn379(m, b+80, l1, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = B
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn379(m, b+80, l1, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2176
		return
	}
a:
	return
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q int32
	var e, r, s, t float64
	var d, u, v, w, x, y, z, A, f, B, C, D, E, F, g, h int64
	i = m.G0
	b = i - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+176)) < 131073 {
		goto c
	}
	Fn1438(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	e = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = e
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn3828(m, b+128, b+96, 91560, 1587536)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn380(m, b+112, l1, b+80, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[2])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn380(m, b+112, l1, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))))
	if q != 7 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	if base.I32_trunc_sat_f64_u(s) != 0 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = t
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto b
	}
	Fn3745(m, l1)
	a = m.M
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2224
	return
a:
	return
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, c, l, n, o int32
	var d, p, q, r, s, t, u, e, f, v, w, x, y int64
	var z, g, h float64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto d
	}
	Fn1438(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	d = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d == 0 {
		goto b
	}
	if d != 7 {
		goto e
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto b
	}
e:
	c = base.I32_wrap_i64(d)
	switch c + -2 {
	case 0, 3:
		goto b
	case 1, 2:
		goto f
	default:
	}
	if c == 33 {
		goto g
	}
f:
	if c == 6 {
		goto h
	}
	g = float64(0)
i:
	h = g
j:
	if base.F64_eq(h, float64(0)) != 0 {
		goto k
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
c:
	m.G0 = b + 2176
	return
a:
	return
g:
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	Fn1907(m, b+112, b+64)
	a = m.M
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	l = Fn3808(m, b+48, 26696, 8)
	a = m.M
	h = base.F64_convert_i32_s(l)
	goto j
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
h:
	g = float64(1)
	goto i
k:
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 4681630351116730368
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn428(m, b+80, b, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn450(m, l0, l1, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn475(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, s, e int32
	var t, u, f, v float64
	var g, d, w, h, i, j, x, y, z, A, k int64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+96)) < 131073 {
		goto d
	}
	Fn1438(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = t
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	Fn2486(m, b+2160, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = u
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto e
	}
	Fn3745(m, l1)
	a = m.M
e:
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = f
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = j
	if i != j {
		goto f
	}
	if base.F64_lt(f, float64(0)) != 0 {
		goto b
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2176
	return
a:
	return
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = uint8(e)
	v = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = v
	if uint32(e) < 3 {
		goto c
	}
	Fn3745(m, l1)
	a = m.M
	goto c
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	r = Fn3822(m, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if r != 1 {
		goto c
	}
	goto b
	goto b
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, f, g int64
	var D, E, F, G int64
	var H float64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn1438(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn512(m, b+192, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn3828(m, b+176, b+112, 134296, 1424240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn3655(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, c, d, e int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, f, g int64
	var D, E, F, G int64
	var H float64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto b
	}
	Fn1438(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	Fn512(m, b+192, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn3828(m, b+176, b+112, 134328, 1424888)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn3655(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, q, c, d, e, r, s, t, f, g, h int32
	var u, v, w, i, j, x, y, z, A, B, C, D, k, E, F, G int64
	var H, I, J, K, L, N, O, P int64
	var Q, R, S float64
	l = m.G0
	b = l - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+176)) < 131073 {
		goto c
	}
	Fn1438(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn3828(m, b+160, b+112, 86328, 1427048)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if w != 1 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(Q, float64(6)) != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto g
	}
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	c = b + 96
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(R) != 0) != 0 {
		e = c
		goto h
	}
e:
	e = b + 80
h:
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
b:
	m.G0 = b + 2224
	return
a:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn512(m, b+128, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = D
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l4))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn530(m, b+160, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto i
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	S = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(S) != 0) != 0 {
		h = f
		goto j
	}
f:
	h = b
j:
	L = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	goto b
}
func Fn545(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q int32
	var d, e, f, r, s, g, t, u, h, v, w, i, j, x, y int64
	var z float64
	k = m.G0
	a = k - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+176)) < 131073 {
		goto c
	}
	Fn1438(m, a+176)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	e = 4684365111412916224
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn2117(m, a+144, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if c < 6 {
		goto b
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(z) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	h = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	Fn1776(m, a+128, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	j = 4684365111412916224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn1721(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
b:
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	goto d
}
func Fn546(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q int32
	var d, e, f, r, s, g, t, u, h, v, w, i, j, x, y int64
	var z float64
	k = m.G0
	a = k - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+176)) < 131073 {
		goto c
	}
	Fn1438(m, a+176)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	e = 4684365111412916224
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn2117(m, a+144, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if c < 6 {
		goto b
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(z) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	h = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	Fn1776(m, a+128, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	j = 4684366485802450944
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn1721(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
b:
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	goto d
}
func Fn547(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q int32
	var d, e, f, r, s, g, t, u, h, v, w, i, j, x, y int64
	var z float64
	k = m.G0
	a = k - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+176)) < 131073 {
		goto c
	}
	Fn1438(m, a+176)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	e = 4684365111412916224
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	Fn2117(m, a+144, a+80, a+64)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if c < 6 {
		goto b
	}
	z = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(z) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	t = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	h = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	Fn1776(m, a+128, a+48, a+32)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	j = 4684368409947799552
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = y
	Fn1721(m, l0, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		m.G0 = a + 2224
		return
	}
a:
	return
b:
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	goto d
}
func Fn563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, d, e int32
	var f, t, u, v, w, x, y, c, z, A, B, C, g, D, E, h int64
	var i int64
	var j, F, k, l, n float64
	o = m.G0
	b = o - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+80)) < 131073 {
		goto b
	}
	Fn1438(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	Fn562(m, b+64, l1, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn562(m, b+64, l1, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l3))) = z
	if c == 0 {
		goto d
	}
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	if c != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto c
	}
d:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	d = Fn3808(m, b, 161216, 4)
	a = m.M
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 0 {
		goto e
	}
	k = F
f:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if d != 0 {
		goto g
	}
	g = C
h:
	i = g
	n = k
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2128
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	e = Fn3808(m, b+16, 161216, 4)
	a = m.M
	if e != 0 {
		goto j
	}
	l = j
k:
	if e != 0 {
		goto l
	}
	h = c
m:
	i = h
	n = l
	goto i
e:
	k = float64(0)
	goto f
g:
	g = 7
	goto h
j:
	l = float64(0)
	goto k
l:
	h = 7
	goto m
}
func Fn601(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s, e, f, g int32
	var t, u, v, w float64
	var h, x, d, i, j, y, z, A, B, C, D, E, F, G, H int64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = t
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn602(m, b+160, p, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = u
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = v
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn2475(m, b+112, b+64, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	E = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	G = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto f
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c, o, p int32
	var q, r, s, t, d, e, f, u, v, w, x, y, z, A, g int64
	var B float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn3828(m, b+160, b+80, 84560, 1311200)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn3828(m, b+144, b+64, 84576, 1311272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	d = 4685235649744207872
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn2480(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, c, p, q, r, s int32
	var t, u, v float64
	var d, e, w, f, x, g, h, i, y, z, A, B, C, D, E, j int64
	k = m.G0
	b = k - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+208)) < 131073 {
		goto b
	}
	Fn1438(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn2486(m, b+176, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = u
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn3828(m, b+176, b+64, 134328, 1308176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = v
	g = 4685234825110487040
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn2480(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto d
}
func Fn637(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s int32
	var c, d, t, u, v, w, e, x, y, z, A, f, g, B, C int64
	var h, i, j, k float64
	l = m.G0
	b = l - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+96)) < 131073 {
		goto c
	}
	Fn1438(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
f:
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(d+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto d
	}
a:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2144
	return
b:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn3828(m, b+80, b+32, 149808, 1291040)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(e+-1) {
		goto h
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+80))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto a
	}
e:
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn3828(m, b+64, b, 149808, 1291112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	goto f
g:
	if d == 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	p = Fn3702(m, b+48)
	a = m.M
	if p == 0 {
		goto a
	}
	goto d
h:
	if e == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	r = Fn3702(m, b+16)
	a = m.M
	if r == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, o, p, q int32
	var d, r, s, t, u, v, w, x, y, z, A, B, C, D, E, e int64
	var F float64
	_ = i
	f = m.G0
	b = f - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = F
	r = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Fn3828(m, b+144, b+80, 92344, 1376216)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	Fn3828(m, b+128, b+64, 92360, 1376288)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn2486(m, b+112, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if d == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1570(m, b+96, b+16, 92336, b, 1376360, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 2224
	return
a:
	return
c:
	Fn3716(m, 42, 85048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn656(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, c int64
	var D float64
	d = m.G0
	b = d - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn3828(m, b+112, b+64, 89080, 1509272)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h != 1 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
d:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_add(D, float64(-1))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn1570(m, b+80, b+32, 89080, b+16, 1509344, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn655(m, b+80, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
g:
	m.G0 = b + 2176
	return
a:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn1525(m, b+80, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	Fn3716(m, 42, 85048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto g
}
func Fn657(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, c int64
	var D float64
	d = m.G0
	b = d - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn3828(m, b+112, b+64, 209632, 1514384)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if h != 1 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
d:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	D = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_add(D, float64(-1))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j == 0 {
		goto e
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn1570(m, b+80, b+32, 209632, b+16, 1514456, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn655(m, b+80, l1, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
g:
	m.G0 = b + 2176
	return
a:
	return
c:
	t = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn1525(m, b+80, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	Fn3716(m, 42, 85048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto g
}
func Fn673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r int32
	var d, e, f, s, t, u, g, v, w, x, y, z, A, B, h int64
	var C, D, E float64
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+160)) < 131073 {
		goto b
	}
	Fn1438(m, b+160)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	C = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
	if d == 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	Fn1570(m, b+128, b+64, 155152, b+48, 1259072, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = D
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	E = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn1550(m, b+96, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1549(m, b+128, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
e:
	m.G0 = b + 2208
	return
a:
	return
c:
	Fn3716(m, 42, 85048)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto e
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c, o, p int32
	var q, r, s, t, d, e, f, u, v, w, x, y, z, A, g int64
	var B float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn3828(m, b+160, b+80, 84560, 1379816)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn3828(m, b+144, b+64, 84576, 1379888)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	d = 4685598763459280896
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 67
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn2480(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, c, p, q int32
	var r, s, t, u, d, e, f, g, v, w, x, y, z, A, B, C int64
	var h int64
	var D, E float64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn1438(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn3828(m, b+192, b+96, 84560, 1354976)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn3828(m, b+176, b+80, 84576, 1355048)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 4685386557715120128
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	E = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn3655(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, c, p, q int32
	var r, s, t, u, d, e, f, g, v, w, x, y, z, A, B, C int64
	var h int64
	var D, E float64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn1438(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn3828(m, b+192, b+96, 84560, 1549808)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn3828(m, b+176, b+80, 84576, 1549880)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 4686587499290558464
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = D
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	E = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = E
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn3655(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i, j, k, l, n int32
	var o, p, q, r, s, t, u, c, e, f, v, w int64
	var d float64
	g = m.G0
	a = g - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(h-(a+208)) < 131073 {
		goto b
	}
	Fn1438(m, a+208)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	o = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	Fn3828(m, l0, a+96, 86328, 1196360)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if q != 1 {
		goto c
	}
	d = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.F64_ne(d, float64(5))&base.F64_ne(d, float64(26))&base.F64_ne(d, float64(27))&base.F64_ne(d, float64(6)) != 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	Fn3828(m, a+192, a+80, 146200, 1196432)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		t = *(*int64)(unsafe.Add(b, uint32(a)+200))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
		u = *(*int64)(unsafe.Add(b, uint32(a)+192))
		*(*int64)(unsafe.Add(b, uint32(l0))) = u
		m.G0 = a + 2256
		return
	}
a:
	return
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	e = 4684597933000097792
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn1520(m, a+176, a+64, a+48, a+32, a+16)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = w
	Fn3714(m, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn750(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q int32
	var r, s, c, t, u, v, w, d, x, y, z, A, e int64
	var f, g, h, i float64
	j = m.G0
	b = j - 2144
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+80)) < 131073 {
		goto d
	}
	Fn1438(m, b+80)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
d:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn741(m, b+2128, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	if 1 < uint64(c+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
g:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn441(m, b+64, l1, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
h:
	d = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(d+-1) {
		goto i
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
j:
	m.G0 = b + 2144
	return
a:
	return
b:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 0
	goto h
f:
	if c == 0 {
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	o = Fn3702(m, b+32)
	a = m.M
	if o != 0 {
		goto g
	}
	goto b
c:
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto j
i:
	if d == 0 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	q = Fn3702(m, b)
	a = m.M
	if q == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, f, q, r, c, d, e, s int32
	var t, u, v, w, x, y, g, z, A, B, C, D, E, F, G, H int64
	var I, J, h int64
	var K, L float64
	i = m.G0
	b = i - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	l = Fn3808(m, b+80, 154288, 15)
	a = m.M
	if l != 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	n = Fn3808(m, b+64, 136960, 5)
	a = m.M
	if n != 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	o = Fn3808(m, b+48, 136944, 7)
	a = m.M
	if o == 0 {
		goto f
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	f = p + l1
	K = *(*float64)(unsafe.Add(a, uint32(f)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = K
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2560)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn750(m, b+96, l1, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto g
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(L) != 0) != 0 {
		e = c
		goto h
	}
e:
	e = b
h:
	E = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
a:
	m.G0 = b + 2176
	return
c:
	return
f:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto i
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto a
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto a
i:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto a
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l int32
	var n, o float64
	var p, e, q, r, s, t, u, v, w, d, x, y, z, A, B, C int64
	f = m.G0
	a = f - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+208)) < 131073 {
		goto b
	}
	Fn1438(m, a+208)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	c = i + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = n
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = o
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	q = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	Fn3828(m, a+160, a+112, 94032, 1471472)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	Fn2475(m, a+144, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	x = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	C = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = C
	Fn2480(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2256
		return
	}
a:
	return
}
func Fn803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, n, o, p, q int32
	var r, s float64
	var e, t, u, v, w, x, y, z, A, B, C, D, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+336)))
	e = base.I64_extend_i32_u(d) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	Fn3828(m, b+96, b+48, 85784, 1103264)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l != 1 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	s = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_add(s, float64(-1))
	if d&255 == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1570(m, b+64, b+16, 85784, b, 1103336, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
g:
	m.G0 = b + 2176
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn1525(m, b+64, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn3716(m, 42, 85048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto g
}
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, g, o, h, p, q, d, e, f int32
	var r, s, c, i, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F int64
	var G, H float64
	j = m.G0
	b = j - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn3828(m, b+160, b+96, 99232, 1496024)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(g+l1)))
	h = g + o
	i = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[47]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	G = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = G
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn2480(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	C = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto f
}
func Fn851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, d, o, p, q, h, r, s, t, e, f int32
	var g int32
	var u, v, w, c, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N int64
	var O, P, Q, R float64
	i = m.G0
	b = i - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+240)) < 131073 {
		goto a
	}
	Fn1438(m, b+240)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = u
	O = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = O
	v = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	P = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = P
	w = int64(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	Q = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	o = *(*int32)(unsafe.Add(a, _consts[6]))
	p = Fn3696(m, l, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	h = p + q
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 53
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn849(m, b+160, b+112, r, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	R = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(R) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2288
	return
b:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var t, b, u, v, h, i, j, f, d, w, x, y, z, c, A, k int32
	var B, l, C, g, D, n, E, F, o, G, p, H, I int32
	var J, K float64
	var q, L, r, e, N, O, P, Q, R, S, T, U, V, s int64
	t = m.G0
	b = t - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+144)) < 131073 {
		goto a
	}
	Fn1438(m, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[8]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if uint32(w) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = d + j
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
d:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(A+c))) = l1
	k = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	l = B + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(C+c)+4)) = 1
	g = h + c
	J = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = J
	q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto e
	}
	Fn3745(m, c)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	n = h + D
	L = int64(*(*uint8)(unsafe.Add(a, uint32(n)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	K = *(*float64)(unsafe.Add(a, uint32(n)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = K
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	o = Fn3696(m, E, 6)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + G
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = F + 69
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(o)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn3655(m, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
g:
	m.G0 = b + 2192
	return
b:
	return
c:
	z = Fn3718(m, j, 37)
	a = m.M
	c = z
	goto d
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto g
}
func Fn936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, e, f, g int32
	var s, t, u float64
	var d, h, i, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I int64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+208)) < 131073 {
		goto b
	}
	Fn1438(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn2475(m, b+160, b+96, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn3828(m, b+144, b+48, 175328, 1420352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn3828(m, b+128, b+32, 140384, 1420424)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	F = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto f
}
func Fn949(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var w, b, x, y, i, j, k, g, d, z, A, B, C, c, D, l int32
	var E, n, F, h, o, e, G, H, p, I, q, J int32
	var K, L, N float64
	var r, O, s, t, f, P, Q, R, S, u, v int64
	w = m.G0
	b = w - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+144)) < 131073 {
		goto a
	}
	Fn1438(m, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[8]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + k
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
d:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = l1
	l = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	n = E + c + l
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(l)
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	h = i + c
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = K
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto e
	}
	Fn3745(m, c)
	a = m.M
e:
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	e = i + o
	O = int64(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	L = *(*float64)(unsafe.Add(a, uint32(e)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = L
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	p = Fn3696(m, G, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p + I
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = H + 155
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	Fn2480(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+80))
	u = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(e)+112)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(e)+104)) = N
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto f
	}
	Fn3745(m, o)
	a = m.M
f:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2192
	return
b:
	return
c:
	C = Fn3718(m, k, 37)
	a = m.M
	c = C
	goto d
}
func Fn962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c, o, p int32
	var q, r, s, t, d, e, f, u, v, w, x, y, z, A, g int64
	var B float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn3828(m, b+160, b+80, 84560, 1311344)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn3828(m, b+144, b+64, 84576, 1311416)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	d = 4685244995593043968
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn2480(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, g, d, c, s, e, f, t, h, i, j, k int32
	var u, v, w int32
	var x, y float64
	var z, l, A, B, C, D, E, F, n int64
	o = m.G0
	b = o - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+32)) < 131073 {
		goto b
	}
	Fn1438(m, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z == 7 {
		goto f
	}
	c = g
g:
	if c == 0 {
		e = g
		goto h
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = s
h:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[51])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + t
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = y
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(j) {
		goto d
	}
	Fn3745(m, c)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
j:
	m.G0 = b + 2096
	return
a:
	return
e:
	Fn3716(m, 42, 85048)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = base.I32_trunc_sat_f64_u(x)
	goto g
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1570(m, b+2080, b+16, 198856, b, 1447064, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
i:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto j
}
func Fn970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, c, t, d, f, u, g, v, h, w, x, y int32
	var z int32
	var e, i, j, A, B, k, l, C, D, E, F, G, n int64
	var H, o float64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	c = s + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	H = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = H
	if i == e {
		goto d
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	k = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	Fn1570(m, b+96, b+48, 140400, b+32, 1143800, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = o
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(d)
	if d == 0 {
		goto c
	}
	if d != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto c
	}
e:
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	g = Fn3696(m, f, 6)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 1124
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(g)
	l = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn2502(m, b+64, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
g:
	m.G0 = b + 2176
	return
a:
	return
c:
	Fn3716(m, 42, 87936)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3716(m, 42, 85048)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto g
}
func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, l int32
	var n, o, p, q, c, d, r, s, t, u, v, w, x, y, z, A int64
	var e int64
	f = m.G0
	b = f - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	n = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn3828(m, b+160, b+96, 84560, 1249928)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn3828(m, b+144, b+80, 84576, 1250000)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = 4684839275802394624
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn3655(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn1001(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o int32
	var p, q, e, c, f, g, r, s, d, t, u, v, w, h int64
	i = m.G0
	a = i - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(j-(a+240)) < 131073 {
		goto b
	}
	Fn1438(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	q = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	Fn3828(m, a+224, a+112, 86648, 1471184)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn1520(m, a+208, a+96, a+80, a+64, a+48)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn2475(m, a+128, a+32, a+16, a)
	b = m.M
	o = m.ExcPending
	if o == 0 {
		h = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(b, uint32(l0))) = h
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, k, l, n, g, e, x, y, z, A, c, B, o int32
	var C, p, D, d, E, F, q, G, H, r, I, s, J, K, h, i int32
	var j int32
	var L, t, f, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa int64
	var ab, ac, ad float64
	u = m.G0
	b = u - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+160)) < 131073 {
		goto a
	}
	Fn1438(m, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(x) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = e + n
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = 37
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(e)>>4)))) = uint8(z)
	c = e
e:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B+c))) = l1
	o = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	p = C + c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D+c)+4)) = 1
	d = k + c
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	q = k + F
	L = int64(*(*uint8)(unsafe.Add(a, uint32(q)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	ab = *(*float64)(unsafe.Add(a, uint32(q)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ab
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Fn3696(m, G, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 71
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn2480(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	S = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ac
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto f
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto c
	}
	if i&2147483519 == 67 {
		goto c
	}
	ad = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		j = h
		goto g
	}
c:
	j = b
g:
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
h:
	m.G0 = b + 2208
	return
b:
	return
d:
	A = Fn3718(m, n, 37)
	a = m.M
	c = A
	goto e
f:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto h
}
func Fn1033(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s int32
	var d, e, t, f, u, v, w, g, h, i, j, x, y, z, A int64
	var B, C float64
	k = m.G0
	a = k - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+176)) < 131073 {
		goto b
	}
	Fn1438(m, a+176)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	c = o + l1
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+48)))
	B = *(*float64)(unsafe.Add(b, uint32(c)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn3828(m, a+144, a+80, 85736, 1128464)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	if base.I32_wrap_i64(f) != 7 {
		goto c
	}
	C = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	Fn3828(m, a+160, a+64, 84560, 1128536)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	Fn3828(m, a+128, a+48, 84576, 1128608)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	j = 4680733699384279040
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	Fn2475(m, a+96, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = a + 2224
	return
a:
	return
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, d, e, l, n, f, o, p, q, r int32
	var s, t float64
	var u, g, v, w, x, y, z, c, A, B, C, D, E, F, h int64
	i = m.G0
	b = i - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+192)) < 131073 {
		goto b
	}
	Fn1438(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(d+l)))
	f = d + n
	s = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	t = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn3828(m, b+144, b+80, 99216, 1131776)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Fn2486(m, b+128, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	A = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn2475(m, b+96, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
d:
	m.G0 = b + 2240
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn1058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, n, o, p, q int32
	var r, s float64
	var e, t, u, v, w, x, y, z, A, B, C, D, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	c = j + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+904))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+912)))
	e = base.I64_extend_i32_u(d) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	Fn3828(m, b+96, b+48, 85784, 1398968)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if l != 1 {
		goto c
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	s = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_add(s, float64(-1))
	if d&255 == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1570(m, b+64, b+16, 85784, b, 1399040, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
g:
	m.G0 = b + 2176
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn1525(m, b+64, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto d
e:
	Fn3716(m, 42, 85048)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto g
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, c, h, d, s, t, u, v, w, x, y, z int32
	var A, B, C, D, E, F, G, H, i, e, I, J int32
	var j, k, l, K, L, N, O, P, Q, R, S, T, U, n int64
	var f, V, g, W, X float64
	o = m.G0
	b = o - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+96)) < 131073 {
		goto b
	}
	Fn1438(m, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	j = base.I64_extend_i32_u(h)
	k = j & 255
	f = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	if j&127 != 67 {
		e = h
		l = k
		g = f
		goto e
	}
	d = base.I32_trunc_sat_f64_u(f)
	s = *(*int32)(unsafe.Add(a, _consts[54]))
	if s != d {
		goto f
	}
	t = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = t
f:
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	if u != d {
		goto g
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = v
g:
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	if w != d {
		goto h
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[59])) = x
h:
	y = *(*int32)(unsafe.Add(a, _consts[60]))
	if y != d {
		goto i
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[61])) = z
i:
	A = *(*int32)(unsafe.Add(a, _consts[62]))
	if A != d {
		goto j
	}
	B = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = B
j:
	C = *(*int32)(unsafe.Add(a, _consts[64]))
	if C != d {
		goto k
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[65])) = D
k:
	E = *(*int32)(unsafe.Add(a, _consts[66]))
	if E != d {
		goto l
	}
	F = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = F
l:
	G = *(*int32)(unsafe.Add(a, _consts[68]))
	if G != d {
		goto m
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[69])) = H
m:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))))
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	e = i
	l = base.I64_extend_i32_u(i) & 255
	g = V
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = g
	if e&127 != 67 {
		goto n
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K&4294967167 != 67 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn3802(m, b+64, b+16, b)
	a = m.M
o:
	X = *(*float64)(unsafe.Add(a, uint32(b)+64))
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = X
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto d
	}
	Fn3745(m, l1)
	a = m.M
d:
	m.G0 = b + 2144
	return
c:
	return
a:
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	Fn1604(m, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto c
	}
	goto o
n:
	if e&255 != 1 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q != 1 {
		goto a
	}
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = uint8(I)
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = base.F64_add(g, W)
	goto d
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var A, b, B, C, D, l, n, h, d, E, F, G, H, c, I, e int32
	var o, p, J, q, K, r, s, L, f, N, O, t, P, u, Q, R int32
	var i, j, k int32
	var v, w, x, y, g, z, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac int64
	var ad, ae, af float64
	A = m.G0
	b = A - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+128)) < 131073 {
		goto a
	}
	Fn1438(m, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	h = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(E) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = d + n
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	G = 37
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(d)>>4)))) = uint8(G)
	c = d
e:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I+c))) = l1
	e = c + 32
	o = 0
f:
	p = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	q = J + e
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	w = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = w
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	r = K + e
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = w
	s = o + 2
	if 2 != s {
		e = e + 32
		o = s
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L+c)+4)) = 2
	f = D + c
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = ad
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn3745(m, c)
	a = m.M
g:
	ae = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = ae
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(y)
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto h
	}
	Fn3745(m, c)
	a = m.M
h:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	t = Fn3696(m, N, 6)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + P
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u))) = O + 595
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	z = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(t)
	S = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	U = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn2475(m, b+96, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if R == 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto c
	}
	if j&2147483519 == 67 {
		goto c
	}
	af = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		k = i
		goto j
	}
c:
	k = b
j:
	Z = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
k:
	m.G0 = b + 2176
	return
b:
	return
d:
	H = Fn3718(m, n, 37)
	a = m.M
	c = H
	goto e
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto k
}
func Fn1107(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o int32
	var c, p, q, r, s, t, u, v, w, e, x, d, y, z, A, B int64
	var f int64
	var C float64
	g = m.G0
	b = g - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 28 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2021(m, b+160, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto f
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(C) == 0 {
		goto d
	}
f:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn2475(m, b+128, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2224
	return
a:
	return
e:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn3828(m, b+144, b+96, 229624, 1694168)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn2486(m, b+160, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1110(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s int32
	var d, e, t, f, u, v, w, g, h, i, j, x, y, z, A int64
	var B, C float64
	k = m.G0
	a = k - 2224
	m.G0 = a
	if 33030144 <= uint32(a+176) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+176)) < 131073 {
		goto b
	}
	Fn1438(m, a+176)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	c = o + l1
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+336)))
	B = *(*float64)(unsafe.Add(b, uint32(c)+328))
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	t = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn3828(m, a+144, a+80, 85736, 1092896)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	if base.I32_wrap_i64(f) != 7 {
		goto c
	}
	C = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(C) != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(b, _consts[18]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, _consts[17]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = w
	Fn3828(m, a+160, a+64, 84560, 1092968)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = g
	h = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	Fn3828(m, a+128, a+48, 84576, 1093040)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	j = 4680733699384279040
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	Fn2475(m, a+96, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	m.G0 = a + 2224
	return
a:
	return
}
func Fn1143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, g, o, p, q, d, e, f int32
	var h, r, s, t, u, c, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	var i, j, J float64
	k = m.G0
	b = k - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+160)) < 131073 {
		goto a
	}
	Fn1438(m, b+160)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
a:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if g != 33 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn1907(m, b+128, b+96)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	o = Fn3808(m, b+80, 26696, 8)
	a = m.M
	j = base.F64_convert_i32_s(o)
e:
	if base.F64_eq(j, float64(0)) != 0 {
		goto f
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn2475(m, b+144, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
g:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		goto h
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(J) != 0) != 0 {
		f = d
		goto i
	}
c:
	f = b
i:
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
j:
	m.G0 = b + 2208
	return
b:
	return
d:
	if g == 6 {
		goto k
	}
	i = float64(0)
l:
	j = i
	goto e
k:
	i = float64(1)
	goto l
f:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	goto g
h:
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto j
}
func Fn1157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c, o, p int32
	var q, r, s, t, d, e, f, u, v, w, x, y, z, A, g int64
	var B float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn1438(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	Fn3828(m, b+160, b+80, 84560, 1153808)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn3828(m, b+144, b+64, 84576, 1153880)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	B = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = B
	d = 4684211729540841472
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn2480(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 2224
	return
a:
	return
c:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto d
}
func Fn1208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, q, f, r, c, d, e int32
	var g, h, s, t, u, v, w, x, i, y, z, A, B, C, D, E int64
	var F int64
	var G, H, I, j, J float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+112)) < 131073 {
		goto b
	}
	Fn1438(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	g = 4683878577517625344
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn1889(m, b+96, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(G, float64(0)) != 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn3828(m, b+96, b+32, 135000, 1139120)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	H = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = w
	j = H
e:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = j
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto f
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(J) != 0) != 0 {
		e = c
		goto g
	}
c:
	e = b
g:
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
h:
	m.G0 = b + 2160
	return
a:
	return
d:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	f = q + l1
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[71]))))
	I = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[72])))
	i = x
	j = I
	goto e
f:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto h
}
func Fn1214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, s, c, t, u, d, e, f, v, w, g, h int32
	var i int32
	var x, y, z, j, k, A, B, C, D, l, n, E, F, G, H int64
	var I, J, K float64
	o = m.G0
	b = o - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
b:
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn3828(m, b+112, b+64, 86328, 1428992)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	c = s + l1
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if z != 1 {
		goto d
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(I, float64(6)) != 0 {
		goto d
	}
	t = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto g
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	d = b + 48
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(J) != 0) != 0 {
		f = d
		goto h
	}
e:
	f = b + 32
h:
	C = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
a:
	m.G0 = b + 2176
	return
c:
	return
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
d:
	v = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4607182418800017408
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto f
	}
	if h&2147483519 == 67 {
		goto f
	}
	K = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(K) != 0) != 0 {
		i = g
		goto j
	}
f:
	i = b
j:
	G = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto a
}
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, h, i, g, e, C, D, E, F, c, G, f int32
	var j, k, H, l, I, n, o, J, d, K, L, N, O, P, p, Q int32
	var q, R int32
	var r, s, t, S, T, u, v, w, U, V, W, x int64
	var X, Y, Z float64
	y = m.G0
	b = y - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+80)) < 131073 {
		goto b
	}
	Fn1438(m, b+80)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(C) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = e + i
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = 37
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(e)>>4)))) = uint8(E)
	c = e
e:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G+c))) = l1
	f = c + 32
	j = 0
f:
	k = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	l = H + f
	*(*uint8)(unsafe.Add(a, uint32(l+-16))) = uint8(k)
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l+-24))) = s
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	n = I + f
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(n+-8))) = s
	o = j + 2
	if 2 != o {
		f = f + 32
		j = o
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J+c)+4)) = 2
	d = B + c
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = X
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto g
	}
	Fn3745(m, c)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn1238(m, b+48, K, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+48))
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(u)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = Y
	if uint32(base.I32_wrap_i64(u)) < 3 {
		goto h
	}
	Fn3745(m, c)
	a = m.M
h:
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if v == 0 {
		goto i
	}
	if v != 7 {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(Z) != 0 {
		goto c
	}
i:
	Fn3716(m, 42, 87936)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	F = Fn3718(m, i, 37)
	a = m.M
	c = F
	goto e
c:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	p = Fn3696(m, O, 6)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p + Q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = P + 791
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(p)
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn2502(m, b+48, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2128
	return
}
func Fn1243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, g, d, c, s, e, f, t, h, i, j, k int32
	var u, v, w int32
	var x, y float64
	var z, l, A, B, C, D, E, F, n int64
	o = m.G0
	b = o - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+32)) < 131073 {
		goto b
	}
	Fn1438(m, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*float64)(unsafe.Add(a, uint32(l2)))
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if z == 7 {
		goto f
	}
	c = g
g:
	if c == 0 {
		e = g
		goto h
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = s
h:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[73])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + t
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = y
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(j) {
		goto d
	}
	Fn3745(m, c)
	a = m.M
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
j:
	m.G0 = b + 2096
	return
a:
	return
e:
	Fn3716(m, 42, 85048)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	c = base.I32_trunc_sat_f64_u(x)
	goto g
c:
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1570(m, b+2080, b+16, 198856, b, 1447208, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
i:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto j
}
func Fn1245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var f, a, g, h, i, c, j, k, l int32
	var n, o float64
	var p, e, q, r, s, t, u, v, w, x, y, d, z, A, B, C int64
	var D, E int64
	f = m.G0
	a = f - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(g-(a+224)) < 131073 {
		goto b
	}
	Fn1438(m, a+224)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(b, _consts[1]))
	c = i + l1
	n = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = n
	p = int64(*(*uint8)(unsafe.Add(b, uint32(c)+288)))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = p
	o = *(*float64)(unsafe.Add(b, uint32(c)+280))
	*(*float64)(unsafe.Add(b, uint32(a)+208)) = o
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	q = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = q
	Fn3828(m, a+176, a+128, 94000, 1471544)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	Fn2480(m, a+160, a+112, a+96, a+80, a+64)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	z = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = D
	E = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = E
	Fn2480(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn1251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, g, h, f, d, z, A, B, C, c, D int32
	var i, E, j, F, k, G, H, I, l, J, n, K, L int32
	var o, p, q, r, s, e, N, O, P, Q, R, t int64
	var S float64
	u = m.G0
	b = u - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+144)) < 131073 {
		goto b
	}
	Fn1438(m, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[8]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = d + h
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
d:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = x
	i = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	j = E + c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	k = y + c
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = S
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto e
	}
	Fn3745(m, c)
	a = m.M
e:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = 4680706761349398528
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	Fn1989(m, b+128, b+48, 492411378)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	l = Fn3696(m, H, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + J
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(n))) = I + 66
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(l)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn2475(m, b+64, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 2192
	return
a:
	return
c:
	C = Fn3718(m, h, 37)
	a = m.M
	c = C
	goto d
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto g
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, o, d, p, q int32
	var r, s, t, u, e, c, f, g, v, w, x, y, z, A, B, h int64
	var C float64
	i = m.G0
	b = i - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+208)) < 131073 {
		goto b
	}
	Fn1438(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(a, _consts[17]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[18]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	Fn3828(m, b+192, b+96, 84560, 1543472)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn3828(m, b+176, b+80, 84576, 1543544)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 4686535547366146048
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	f = 4686557537598701568
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	d = o + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	C = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = C
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn3655(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
d:
	m.G0 = b + 2256
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn1282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, c, d, p, f, q, r, e, s, g, t, u int32
	var h, v, i, w, x, y, z, j, A, B, C int64
	var D, k, E float64
	l = m.G0
	b = l - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+128)) < 131073 {
		goto b
	}
	Fn1438(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Fn1522(m, b+112, 2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*float64)(unsafe.Add(a, uint32(b)+112))
	d = c + base.I32_trunc_sat_f64_u(k)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = D
	p = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	if f != 0 {
		goto c
	}
	q = Fn3796(m, 205576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(q)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn2031(m, b+80, b+48, 1079936, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	Fn1522(m, l0, 2)
	a = m.M
	E = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = c + base.I32_trunc_sat_f64_u(E)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = k
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(s)
	g = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	if g != 0 {
		goto e
	}
	t = Fn3796(m, 205600)
	a = m.M
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(t)
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn2031(m, b+80, b+16, 1080008, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	m.G0 = b + 2176
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(g)
	goto f
}
func Fn1385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, e, c, n, o, p, q int32
	var d, f, r, g float64
	var s, t, u, v, w, x, y, z, h int64
	i = m.G0
	b = i - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+64)) < 131073 {
		goto e
	}
	Fn1438(m, b+64)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	e = l + l1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(c) & 255
	if 1 < uint32((c+-1)&255) {
		goto f
	}
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) == 1 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 2128
	return
b:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if o != 7 {
		goto d
	}
	r = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto a
	}
d:
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn398(m, b+2112, l1, b+32, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn3828(m, b+2112, b, 148128, 1366136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = g
	if base.I32_wrap_i64(h) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		goto d
	}
	goto a
f:
	if c&255 == 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	n = Fn3702(m, b+48)
	a = m.M
	if n == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v, w, c, d, x, y, e, f, z, A, B, C int64
	g = m.G0
	b = g - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+144)) < 131073 {
		goto b
	}
	Fn1438(m, b+144)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(j+l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	Fn1299(m, b+128, k, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = w
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 0 {
		goto c
	}
	Fn3716(m, 42, 85048)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1570(m, b+128, b+48, 46744, b+32, 1366280, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	Fn1570(m, b+128, b+16, 148128, b, 1366352, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2192
	return
}
func Fn1423(m *base.Module, l0 float64, l1 float64) float64 {
	var n, i, j, q, a, b, o, g, k, y, c, r, z, s, A, B float64
	var p, h, l, C, d, t, D, u, E, F, G, e, v, H, w, I float64
	var J, f float64
	var x int32
	n = math.Float64frombits(uint64(0x7ff0000000000000))
	i = base.F64_abs(l0)
	if base.F64_eq(i, n) != 0 {
		f = n
		goto a
	}
	j = base.F64_abs(l1)
	if base.F64_eq(j, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		f = n
		goto a
	}
	q = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(l0, l0) != 0 {
		f = q
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		f = q
		goto a
	}
	x = base.F64_gt(j, i)
	if x != 0 {
		goto b
	}
	a = i
c:
	if x != 0 {
		goto d
	}
	b = j
e:
	if base.F64_eq(b, float64(0)) != 0 {
		f = a
		goto a
	}
	if base.F64_eq(base.F64_sub(a, b), a) != 0 {
		f = a
		goto a
	}
	if base.F64_gt(a, float64(9.480751908109176e+153)) == 0 {
		goto f
	}
	o = float64(4.6841138145405905e-170)
	g = base.F64_mul(a, o)
	k = base.F64_mul(b, o)
	y = Fn1406(m, g, g, base.F64_mul(k, k))
	c = base.F64_sqrt(y)
	r = base.F64_mul(c, c)
	z = Fn1406(m, c, c, base.F64_neg(r))
	s = base.F64_mul(g, g)
	A = Fn1406(m, base.F64_neg(k), k, base.F64_sub(r, s))
	B = Fn1406(m, g, g, base.F64_neg(s))
	return base.F64_div(base.F64_sub(c, base.F64_div(base.F64_sub(base.F64_add(z, A), B), base.F64_add(c, c))), o)
a:
	return f
b:
	a = j
	goto c
d:
	b = i
	goto e
f:
	if base.F64_lt(b, float64(1.4916681462400413e-154)) != 0 {
		p = float64(4.6841138145405905e-170)
		h = base.F64_div(a, p)
		l = base.F64_div(b, p)
		C = Fn1406(m, h, h, base.F64_mul(l, l))
		d = base.F64_sqrt(C)
		t = base.F64_mul(d, d)
		D = Fn1406(m, d, d, base.F64_neg(t))
		u = base.F64_mul(h, h)
		E = Fn1406(m, base.F64_neg(l), l, base.F64_sub(t, u))
		F = Fn1406(m, h, h, base.F64_neg(u))
		return base.F64_mul(base.F64_sub(d, base.F64_div(base.F64_sub(base.F64_add(D, E), F), base.F64_add(d, d))), p)
	}
	G = Fn1406(m, a, a, base.F64_mul(b, b))
	e = base.F64_sqrt(G)
	v = base.F64_mul(e, e)
	H = Fn1406(m, e, e, base.F64_neg(v))
	w = base.F64_mul(a, a)
	I = Fn1406(m, base.F64_neg(b), b, base.F64_sub(v, w))
	J = Fn1406(m, a, a, base.F64_neg(w))
	f = base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(H, I), J), base.F64_add(e, e)))
	goto a
}
func Fn1458(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, i, c, j, k, g, e, w, x, y, z, d int32
	var A, l, f, n, B, C, D int32
	var E, F, o, p, G, H, q, I, J, K, r, L, N, O, P, Q int64
	var R, S, h, T float64
	s = m.G0
	b = s - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+224)) < 131073 {
		goto b
	}
	Fn1438(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	R = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = R
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	S = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = S
	j = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[8]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(w) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = e + k
	x = *(*int32)(unsafe.Add(a, _consts[11]))
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(e)>>4)))) = uint8(y)
	d = e
d:
	A = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	base.MemoryFill(m, l+n, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+d))) = 0
	h = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = h
	T = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = T
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn1689(m, b+176, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	Fn1689(m, b+112, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn2079(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	z = Fn3718(m, k, 72)
	a = m.M
	d = z
	goto d
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int64
	var A, B, C int64
	_, _ = g, h
	d = m.G0
	b = d - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(e-(b+192)) < 131073 {
		goto a
	}
	Fn1438(m, b+192)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	k = *(*int64)(unsafe.Add(a, _consts[77]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	h = 8
	l = *(*int64)(unsafe.Add(a, _consts[78]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = *(*int64)(unsafe.Add(a, _consts[80]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	r = *(*int64)(unsafe.Add(a, _consts[81]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	Fn1770(m, b+144, b+112, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn2518(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 2240
		return
	}
b:
	return
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var d, a, e, f, g, h, i, j int32
	var k, l, n, o, p, q, r, s, c, t, u, v, w, x, y, z int64
	var A int64
	_, _ = g, h
	d = m.G0
	a = d - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(e-(a+208)) < 131073 {
		goto a
	}
	Fn1438(m, a+208)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	k = *(*int64)(unsafe.Add(b, _consts[77]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	h = 8
	l = *(*int64)(unsafe.Add(b, _consts[78]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = *(*int64)(unsafe.Add(b, _consts[83]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = *(*int64)(unsafe.Add(b, _consts[84]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	r = *(*int64)(unsafe.Add(b, _consts[81]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, _consts[82]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	Fn1770(m, a+160, a+112, a+96)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	t = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	z = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = A
	Fn2518(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2256
		return
	}
b:
	return
}
func Fn1473(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, p, f, c, g, q, r int32
	var s, t, u, v float64
	var h, w, x, y, z, A, B, C, i, D, E, F int64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+144)) < 131073 {
		goto b
	}
	Fn1438(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	s = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	h = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn2496(m, b+128, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn3828(m, b+96, b+48, 3152, 1050984)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	t = *(*float64)(unsafe.Add(a, uint32(b)+96))
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Fn3828(m, b+96, b+32, 5512, 1051056)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+96))
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	f = 2
	Fn1522(m, l0, f)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(v)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = u
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = t
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[85])))
	if g != 0 {
		goto c
	}
	q = Fn3796(m, 81832)
	a = m.M
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(q)
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn2031(m, b+96, b+16, 1050264, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto d
}
func Fn1504(m *base.Module, l0 int64) {
	a := m.M
	var Z, b, t, u, v, aa, ab, w, x, y, z, A, ac, ad, B, C int32
	var D, E, F, G, ae, af, H, ag, c, I, J, e, K, ah, ai, aj int32
	var ak, d, f, al, L, am, an, N, o, ao, ap, O, P, aq, g, p int32
	var ar, h, as, at, Q, R, au, S, q int32
	var r, i, T, j, U, k, V, av, aw, l, s float64
	var n, ax, W, ay, az, aA, X, aB, Y int64
	_, _, _, _ = an, ap, ar, at
	Z = m.G0
	b = Z - 80
	m.G0 = b
	if uint64(l0) < 18444492273895866368 {
		goto i
	}
	if l0&4398046511104 != 0 {
		goto j
	}
	r = base.F64_convert_i32_u(base.I32_wrap_i64(l0))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	n = int64(uint64(l0)>>43) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ax = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = ax
	i = *(*float64)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 4 {
		T = i
		goto k
	}
	if base.F64_lt(i, float64(2.251799813685248e+15)) != 0 {
		goto c
	}
	T = base.F64_add(i, float64(-2.251799813685248e+15))
k:
	u = 1
	v = base.I32_trunc_sat_f64_s(T)
	if v < u {
		goto c
	}
	aa = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(v) < uint32(aa) {
		w = u
		goto l
	}
c:
	ab = Fn3755(m, i, t)
	a = m.M
	w = ab
l:
	if w == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = r
	l = r
	Y = n
m:
	if Y != 4 {
		s = l
		goto d
	}
	if base.F64_lt(l, float64(2.251799813685248e+15)) != 0 {
		e = 0
		goto n
	}
	s = base.F64_add(l, float64(-2.251799813685248e+15))
d:
	e = base.I32_trunc_sat_f64_s(s)
n:
	K = 0
	ah = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(e) < uint32(ah) {
		d = K
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(ai) <= uint32(e) {
		d = K
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[88]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>3)&536870910))))
	d = ak
e:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[89]))
	if d == f {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[90]))
	L = al + d<<2
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[91]))
	o = *(*int32)(unsafe.Add(a, _consts[92]))
	ao = *(*int32)(unsafe.Add(a, _consts[93]))
	if o != ao {
		g = N
		p = o
		goto o
	}
	ap = 0
	O = o<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[93])) = O
	P = Fn1434(m, N, O<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = P
	aq = *(*int32)(unsafe.Add(a, _consts[92]))
	g = P
	p = aq
o:
	ar = 0
	h = p + 1
	*(*int32)(unsafe.Add(a, _consts[92])) = h
	*(*int32)(unsafe.Add(a, uint32(g+p<<2))) = f
	as = *(*int32)(unsafe.Add(a, _consts[93]))
	if h != as {
		S = g
		q = h
		goto p
	}
	at = 0
	Q = h<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[93])) = Q
	R = Fn1434(m, g, Q<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[91])) = R
	au = *(*int32)(unsafe.Add(a, _consts[92]))
	S = R
	q = au
p:
	*(*int32)(unsafe.Add(a, _consts[92])) = q + 1
	*(*int32)(unsafe.Add(a, uint32(S+q<<2))) = d
a:
	m.G0 = b + 80
	return
q:
	J = b + 48
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(J))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l0)), float64(2.251799813685248e+15))
	aB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+48))
	l = aw
	Y = aB
	goto m
b:
	ag = m.G0
	c = ag - 16
	m.G0 = c
	if uint64(l0) < 18444492273895866368 {
		goto f
	}
	if l0&4398046511104 == 0 {
		goto r
	}
	Fn3697(m, c, l0)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	X = aA
s:
	I = base.I32_wrap_i64(X)
	if uint32(I) < 3 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn3728(m, av, I)
	a = m.M
f:
	m.G0 = c + 16
	goto a
j:
	C = b + 64
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(l0)), float64(2.251799813685248e+15))
	ay = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	D = b + 16
	k = *(*float64)(unsafe.Add(a, uint32(D)))
	E = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if E != 4 {
		V = k
		goto t
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		goto g
	}
	V = base.F64_add(k, float64(-2.251799813685248e+15))
t:
	F = 1
	G = base.I32_trunc_sat_f64_s(V)
	if G < F {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(G) < uint32(ae) {
		H = F
		goto u
	}
g:
	af = Fn3755(m, k, E)
	a = m.M
	H = af
u:
	if H != 0 {
		goto q
	}
	goto b
i:
	W = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	x = b + 32
	j = *(*float64)(unsafe.Add(a, uint32(x)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if y != 4 {
		U = j
		goto v
	}
	if base.F64_lt(j, float64(2.251799813685248e+15)) != 0 {
		goto h
	}
	U = base.F64_add(j, float64(-2.251799813685248e+15))
v:
	z = 1
	A = base.I32_trunc_sat_f64_s(U)
	if A < z {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(A) < uint32(ac) {
		B = z
		goto w
	}
h:
	ad = Fn3755(m, j, y)
	a = m.M
	B = ad
w:
	if B == 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l0
	s = base.F64_reinterpret_i64(l0)
	goto d
r:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(l0))
	X = int64(uint64(l0)>>43) & 255
	goto s
}
func Fn1508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, e, f, g, h, s, t, u, v, w int32
	var i, x, y, z int32
	var c, j, k, d, A, B, C, D, E, F int64
	_, _, _ = s, v, x
	l = m.G0
	b = l - 608
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = p + 1
	*(*int32)(unsafe.Add(a, _consts[96])) = o
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[97]))
	if r == q {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = 1
	*(*int32)(unsafe.Add(a, _consts[99])) = l1
	*(*int32)(unsafe.Add(a, _consts[97])) = e
	f = b + 48
	g = 34237680
	h = 512
	base.MemoryCopy(m, f, g, h)
	Fn3726(m, e)
	a = m.M
	base.MemoryCopy(m, g, f, h)
	*(*int32)(unsafe.Add(a, _consts[98])) = e
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, _consts[94])) = t + 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+592)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+600)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+56)) = base.F64_convert_i32_u(l1)
	j = base.I64_reinterpret_f64(base.F64_convert_i32_s(l0))
	if 18444492273895866367 < uint64(j) {
		goto c
	}
	k = j
d:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	A = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, _consts[101]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn2524(m, b+560, b+32, b+16, b, 2, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[94]))
	i = w + -1
	*(*int32)(unsafe.Add(a, _consts[94])) = i
	if i != 0 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = 1
	C = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn1607(m, b+592)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[103])) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[102])) = F
	*(*int32)(unsafe.Add(a, _consts[94])) = z
e:
	m.G0 = b + 608
	return
c:
	k = 9221120237041090560
	goto d
b:
	return
}
func Fn1541(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, h, i, p, c, f, j, d float64
	var q, b, g, k, r, s, t, u, v, w int32
	var x, l, y, z, n, A, B, C, D int64
	e = float64(0)
	q = m.G0
	b = q - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		d = e
		goto b
	}
	if g < 6 {
		d = e
		goto b
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(o) == 0) != 0 {
		d = e
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	k = base.I32_wrap_i64(l)
	if k == 7 {
		goto c
	}
	if k != 33 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn1828(m, b+64, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(n+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = float64(0)
	c = base.F64_convert_i32_u(base.F64_gt(h, i) | base.F64_lt(h, i) ^ 1)
a:
	f = float64(0)
	if base.F64_gt(c, f)|base.F64_lt(c, f) != 0 {
		goto g
	}
	j = float64(1)
h:
	d = j
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 80
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+48))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(p))+4)))
	c = base.F64_convert_i32_u(w & 1)
	goto a
e:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn1778(m, b+48, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if u != 7 {
		c = float64(0)
		goto a
	}
	goto c
d:
	return
f:
	if base.B2i32(n == 0) != 0 {
		c = base.F64_convert_i32_u(int32(1))
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	s = Fn3702(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(s == 0))
	goto a
g:
	j = f
	goto h
}
func Fn1573(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, i, j, v, e, w, c, k, x, l, f, y, z, A int32
	var B, C, D, E, F int32
	var n, o, G, H, g, I, J, K, L, h, N, O, P, p, d, q int64
	var r, s, Q, R int64
	var S, T, U, V, W float64
	t = m.G0
	b = t - 128
	m.G0 = b
	n = 4635329916471083008
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1788(m, b+112, b+64, b+48, -1793307432)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+112))
	i = base.I32_trunc_sat_f64_u(S)
	g = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	if g != 0 {
		goto d
	}
	if i != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679805711570436096
e:
	m.G0 = b + 128
	return
a:
	return
h:
	Fn3716(m, 42, 47464)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3716(m, 42, 47424)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = base.I32_wrap_i64(g)
	if j&-129 == 67 {
		goto c
	}
	if j < 6 {
		goto c
	}
	if base.B2i32(g == 7)&base.B2i32(i == 0) != 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, _consts[104]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn1770(m, b+80, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	if h == 0 {
		goto i
	}
	if h != 7 {
		goto f
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto f
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4679805711570436096
	goto e
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	e = b + 80
	w = m.G0
	c = w - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 6 {
		goto j
	}
	if k != 33 {
		goto k
	}
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	f = l + base.I32_trunc_sat_f64_u(U)
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y == x {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if z != 0 {
		goto m
	}
l:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
b:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	Fn1902(m, e, c)
	a = m.M
g:
	m.G0 = c + 48
	W = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(W, float64(0)) != 0 {
		goto h
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(V))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[106]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(D)>>4) & 1)
	goto g
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto g
m:
	A = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+A)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn3697(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1603(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, u, v, c, k, h, w, x, y, z, A int64
	var B, b, l, n, i, f, C, D, E, F, d, G, o, g, p, q int32
	var j, H, I, J, K, r, L int32
	var N, s, t float64
	e = 0
	B = m.G0
	b = B - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[8]))))
	i = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if uint32(C) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = f + n
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(f)>>4)))) = uint8(E)
	d = f
f:
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	g = o + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	p = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, o+p, int32(0), int32(32))
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = q + base.I32_trunc_sat_f64_u(N)
g:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	Fn1692(m, b+64, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(I) < 3 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(J) <= 2 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(q+K)+16))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
b:
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	if 1 < uint64(h+-1) {
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+48))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn3801(m, b+80, d, b)
	a = m.M
	goto g
e:
	F = Fn3718(m, n, 72)
	a = m.M
	d = F
	goto f
h:
	return
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	goto b
i:
	if c&4398046511104 != 0 {
		r = b + 80
		*(*int64)(unsafe.Add(a, uint32(r)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 96
	return
j:
	if h == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	L = Fn3702(m, b+16)
	a = m.M
	if L == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn1609(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, ak, G, r, H, I, J, b, al, d, i, am, an, ao, s, ap int32
	var l, t, e, aq, ar, as, at, au, u, av, aw, ax, ay, K, n, v int32
	var f, az, aA, aB, aC, aD, aE, aF, g, j, aG, aH, aI, w, aJ, o int32
	var x, h, aK, aL, aM, aN, aO, y, aP, aQ, aR, aS, k, L, z, aT int32
	var N, O, aU int32
	var c, P float64
	var aV, aW, Q, A, aX, aY, R, S, B, T, C, U, V, p, W, X int64
	var Y, aZ, a0, a1, Z, D, a2, a3, aa, ab, E, ac, F, ad, ae, q int64
	var af, ag, ah, a4, ai int64
	_, _, _, _, _, _, _, _ = aj, an, av, ay, aH, aP, aS, aU
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[107]))
	G = ak + l1
	r = *(*int32)(unsafe.Add(a, _consts[108]))
	if G <= r {
		goto d
	}
	if r != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	J = base.I32_trunc_sat_f64_s(c)
k:
	b = J
l:
	if b < G {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	al = m.G0
	d = al - 32
	m.G0 = d
	i = b
f:
	am = *(*int32)(unsafe.Add(a, _consts[86]))
	if am != 0 {
		goto n
	}
	Fn3720(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	H = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	I = H
r:
	J = I
	goto k
i:
	c = base.F64_convert_i32_s(r)
	goto j
o:
	H = -2147483648
	goto p
q:
	I = 0
	goto r
a:
	L = 2147483647
	if uint32(k) < uint32(L) {
		goto s
	}
	z = L
t:
	P = *(*float64)(unsafe.Add(a, _consts[109]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	N = *(*int32)(unsafe.Add(a, _consts[107]))
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[110])) = 195
	aU = 0
	*(*float64)(unsafe.Add(a, _consts[109])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[108])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[111]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[8]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(aC)
	if n == aA {
		k = f
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aE+f, aD, n)
	k = f
	goto a
v:
	k = u
	goto a
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aZ = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[113]))
	ay = Fn3690(m, ax, 33562026, d)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	if l == 0 {
		u = e
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, au+e, at, l)
	u = e
	goto b
n:
	an = 0
	aV = *(*int64)(unsafe.Add(a, _consts[114]))
	aW = *(*int64)(unsafe.Add(a, _consts[115]))
	Q = aV + aW
	A = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	aX = *(*int64)(unsafe.Add(a, _consts[117]))
	if aX < 51 {
		C = A
		goto y
	}
	aY = *(*int64)(unsafe.Add(a, _consts[118]))
	R = aY << 1
	S = 134217728
	if R < S {
		goto z
	}
	B = S
A:
	if A < B {
		goto B
	}
	T = A
C:
	C = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(C) {
		goto H
	}
	Y = C
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn3740(m, i, 0)
	a = m.M
	u = ao
	goto b
z:
	B = R
	goto A
B:
	T = B
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[111]))))
	ap = Fn3738(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[8]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	if uint32(aq) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aF = m.G0
	g = aF - 32
	m.G0 = g
	j = n
h:
	aG = *(*int32)(unsafe.Add(a, _consts[86]))
	if aG != 0 {
		goto L
	}
	Fn3720(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a4 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a4) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[113]))
	aS = Fn3690(m, aR, 33562026, g)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = -2
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(h)>>4)))) = uint8(aM)
	if o == 0 {
		y = h
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aO+h, aN, o)
	y = h
	goto c
L:
	aH = 0
	a0 = *(*int64)(unsafe.Add(a, _consts[114]))
	a1 = *(*int64)(unsafe.Add(a, _consts[115]))
	Z = a0 + a1
	D = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	a2 = *(*int64)(unsafe.Add(a, _consts[117]))
	if a2 < 51 {
		F = D
		goto P
	}
	a3 = *(*int64)(unsafe.Add(a, _consts[118]))
	aa = a3 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	E = ab
R:
	if D < E {
		goto S
	}
	ac = D
T:
	F = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(F) {
		goto Y
	}
	ah = F
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn3740(m, j, 0)
	a = m.M
	y = aI
	goto c
Q:
	E = aa
	goto R
S:
	ac = E
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[111]))))
	aJ = Fn3738(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn1610(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, r, I, s, J, K, L, b, ak, d, i, al, am, an, t, ao int32
	var l, u, e, ap, aq, ar, as, at, v, au, av, aw, ax, N, n, w int32
	var f, ay, az, aA, aB, aC, aD, aE, g, j, aF, aG, aH, x, aI, o int32
	var y, h, aJ, aK, aL, aM, aN, z, aO, aP, aQ, aR, k, O, A, P int32
	var aS, aT int32
	var c, Q float64
	var aU, aV, R, B, aW, aX, S, T, C, U, D, V, W, p, X, Y int64
	var Z, aY, aZ, a0, aa, E, a1, a2, ab, ac, F, ad, G, ae, af, q int64
	var ag, ah, ai, a3, aj int64
	_, _, _, _, _, _, _ = am, au, ax, aG, aO, aR, aS
	H = 20
	r = l1 * H
	I = r + H
	s = *(*int32)(unsafe.Add(a, _consts[119]))
	if I <= s {
		goto d
	}
	if s != 0 {
		goto i
	}
	c = float64(8192)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	L = base.I32_trunc_sat_f64_s(c)
k:
	b = L
l:
	if b < I {
		b = b << 1
		goto l
	}
	if 67108865 <= b {
		goto m
	}
	if uint32(b) < 8193 {
		goto n
	}
	ak = m.G0
	d = ak - 32
	m.G0 = d
	i = b
f:
	al = *(*int32)(unsafe.Add(a, _consts[86]))
	if al != 0 {
		goto o
	}
	Fn3720(m)
	a = m.M
	goto f
m:
	Fn3716(m, 45, 46704)
	a = m.M
	aT = m.ExcPending
	if aT != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto q
	}
	J = 2147483647
r:
	if base.F64_ne(c, c) != 0 {
		goto s
	}
	K = J
t:
	L = K
	goto k
i:
	c = base.F64_convert_i32_s(s)
	goto j
q:
	J = -2147483648
	goto r
s:
	K = 0
	goto t
a:
	O = 2147483647
	if uint32(k) < uint32(O) {
		goto u
	}
	A = O
v:
	Q = *(*float64)(unsafe.Add(a, _consts[120]))
	if base.F64_eq(Q, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+A, P+base.I32_trunc_sat_f64_u(Q), r)
g:
	*(*int64)(unsafe.Add(a, _consts[121])) = 195
	aS = 0
	*(*float64)(unsafe.Add(a, _consts[120])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[119])) = b
	goto d
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[111]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[8]))))
	w = N * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if uint32(ay) <= uint32(f) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))) = f + n
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	aB = 254
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(f)>>4)))) = uint8(aB)
	if n == az {
		k = f
		goto a
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aD+f, aC, n)
	k = f
	goto a
x:
	k = v
	goto a
y:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aY = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aw = *(*int32)(unsafe.Add(a, _consts[113]))
	ax = Fn3690(m, aw, 33562026, d)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = e + l
	aq = *(*int32)(unsafe.Add(a, _consts[11]))
	ar = -2
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(e)>>4)))) = uint8(ar)
	if l == 0 {
		v = e
		goto b
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, at+e, as, l)
	v = e
	goto b
o:
	am = 0
	aU = *(*int64)(unsafe.Add(a, _consts[114]))
	aV = *(*int64)(unsafe.Add(a, _consts[115]))
	R = aU + aV
	B = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	aW = *(*int64)(unsafe.Add(a, _consts[117]))
	if aW < 51 {
		D = B
		goto A
	}
	aX = *(*int64)(unsafe.Add(a, _consts[118]))
	S = aX << 1
	T = 134217728
	if S < T {
		goto B
	}
	C = T
C:
	if B < C {
		goto D
	}
	U = B
E:
	D = U
A:
	V = 134217728
	W = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(W) < uint64(V) {
		goto F
	}
	p = 0
G:
	X = 1048576
	if uint64(X) < uint64(p) {
		goto H
	}
	Y = X
I:
	if uint64(p) < uint64(D) {
		goto J
	}
	Z = D
K:
	if R < Z {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, R)
	a = m.M
L:
	if uint32(i) < 8193 {
		goto M
	}
	an = Fn3740(m, i, 0)
	a = m.M
	v = an
	goto b
B:
	C = S
	goto C
D:
	U = C
	goto E
F:
	p = int64(uint64(V-W) >> 2)
	goto G
H:
	Y = p
	goto I
J:
	Z = Y
	goto K
M:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[111]))))
	ao = Fn3738(m, t)
	a = m.M
	if ao == 0 {
		goto y
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if uint32(ap) <= uint32(e) {
		i = l
		goto f
	}
	goto z
w:
	aE = m.G0
	g = aE - 32
	m.G0 = g
	j = n
h:
	aF = *(*int32)(unsafe.Add(a, _consts[86]))
	if aF != 0 {
		goto N
	}
	Fn3720(m)
	a = m.M
	goto h
O:
	k = z
	goto a
P:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a3 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a3) >> 20)
	aQ = *(*int32)(unsafe.Add(a, _consts[113]))
	aR = Fn3690(m, aQ, 33562026, g)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = h + o
	aK = *(*int32)(unsafe.Add(a, _consts[11]))
	aL = -2
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(h)>>4)))) = uint8(aL)
	if o == 0 {
		z = h
		goto c
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aN+h, aM, o)
	z = h
	goto c
N:
	aG = 0
	aZ = *(*int64)(unsafe.Add(a, _consts[114]))
	a0 = *(*int64)(unsafe.Add(a, _consts[115]))
	aa = aZ + a0
	E = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	a1 = *(*int64)(unsafe.Add(a, _consts[117]))
	if a1 < 51 {
		G = E
		goto R
	}
	a2 = *(*int64)(unsafe.Add(a, _consts[118]))
	ab = a2 << 1
	ac = 134217728
	if ab < ac {
		goto S
	}
	F = ac
T:
	if E < F {
		goto U
	}
	ad = E
V:
	G = ad
R:
	ae = 134217728
	af = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(af) < uint64(ae) {
		goto W
	}
	q = 0
X:
	ag = 1048576
	if uint64(ag) < uint64(q) {
		goto Y
	}
	ah = ag
Z:
	if uint64(q) < uint64(G) {
		goto aa
	}
	ai = G
ab:
	if aa < ai {
		goto ac
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, aa)
	a = m.M
ac:
	if uint32(j) < 8193 {
		goto ad
	}
	aH = Fn3740(m, j, 0)
	a = m.M
	z = aH
	goto c
S:
	F = ab
	goto T
U:
	ad = F
	goto V
W:
	q = int64(uint64(ae-af) >> 2)
	goto X
Y:
	ah = q
	goto Z
aa:
	ai = ah
	goto ab
ad:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[111]))))
	aI = Fn3738(m, x)
	a = m.M
	if aI == 0 {
		goto P
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aJ) <= uint32(h) {
		j = o
		goto h
	}
	goto Q
u:
	A = k
	goto v
p:
	return
}
func Fn1620(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aj, ak, G, r, H, I, J, b, al, d, i, am, an, ao, s, ap int32
	var l, t, e, aq, ar, as, at, au, u, av, aw, ax, ay, K, n, v int32
	var f, az, aA, aB, aC, aD, aE, aF, g, j, aG, aH, aI, w, aJ, o int32
	var x, h, aK, aL, aM, aN, aO, y, aP, aQ, aR, aS, k, L, z, aT int32
	var aU, N, O, aV int32
	var c, P float64
	var aW, aX, Q, A, aY, aZ, R, S, B, T, C, U, V, p, W, X int64
	var Y, a0, a1, a2, Z, D, a3, a4, aa, ab, E, ac, F, ad, ae, q int64
	var af, ag, ah, a5, ai int64
	_, _, _, _, _, _, _, _ = aj, an, av, ay, aH, aP, aS, aV
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[122]))
	G = (ak + l1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[123]))
	if G <= r {
		goto d
	}
	if r != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	J = base.I32_trunc_sat_f64_s(c)
k:
	b = J
l:
	if b < G {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	al = m.G0
	d = al - 32
	m.G0 = d
	i = b
f:
	am = *(*int32)(unsafe.Add(a, _consts[86]))
	if am != 0 {
		goto n
	}
	Fn3720(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	H = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	I = H
r:
	J = I
	goto k
i:
	c = base.F64_convert_i32_s(r)
	goto j
o:
	H = -2147483648
	goto p
q:
	I = 0
	goto r
a:
	L = 2147483647
	if uint32(k) < uint32(L) {
		goto s
	}
	z = L
t:
	P = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[122]))
	N = aU << 3
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[125])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[123])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[111]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[8]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[11]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(aC)
	if n == aA {
		k = f
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aE+f, aD, n)
	k = f
	goto a
v:
	k = u
	goto a
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a0 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[113]))
	ay = Fn3690(m, ax, 33562026, d)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	if l == 0 {
		u = e
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, au+e, at, l)
	u = e
	goto b
n:
	an = 0
	aW = *(*int64)(unsafe.Add(a, _consts[114]))
	aX = *(*int64)(unsafe.Add(a, _consts[115]))
	Q = aW + aX
	A = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	aY = *(*int64)(unsafe.Add(a, _consts[117]))
	if aY < 51 {
		C = A
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[118]))
	R = aZ << 1
	S = 134217728
	if R < S {
		goto z
	}
	B = S
A:
	if A < B {
		goto B
	}
	T = A
C:
	C = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(C) {
		goto H
	}
	Y = C
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn3740(m, i, 0)
	a = m.M
	u = ao
	goto b
z:
	B = R
	goto A
B:
	T = B
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[111]))))
	ap = Fn3738(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[8]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	if uint32(aq) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aF = m.G0
	g = aF - 32
	m.G0 = g
	j = n
h:
	aG = *(*int32)(unsafe.Add(a, _consts[86]))
	if aG != 0 {
		goto L
	}
	Fn3720(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a5 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a5) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[113]))
	aS = Fn3690(m, aR, 33562026, g)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[11]))
	aM = -2
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(h)>>4)))) = uint8(aM)
	if o == 0 {
		y = h
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aO+h, aN, o)
	y = h
	goto c
L:
	aH = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[114]))
	a2 = *(*int64)(unsafe.Add(a, _consts[115]))
	Z = a1 + a2
	D = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	a3 = *(*int64)(unsafe.Add(a, _consts[117]))
	if a3 < 51 {
		F = D
		goto P
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[118]))
	aa = a4 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	E = ab
R:
	if D < E {
		goto S
	}
	ac = D
T:
	F = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(F) {
		goto Y
	}
	ah = F
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn3740(m, j, 0)
	a = m.M
	y = aI
	goto c
Q:
	E = aa
	goto R
S:
	ac = E
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[111]))))
	aJ = Fn3738(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn1628(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, H, s, I, J, K, b, aj, d, i, ak, al, am, t, an, l int32
	var u, e, ao, ap, aq, ar, as, v, at, au, av, aw, L, n, w, f int32
	var ax, ay, az, aA, aB, aC, aD, g, j, aE, aF, aG, x, aH, o, y int32
	var h, aI, aJ, aK, aL, aM, z, aN, aO, aP, aQ, k, N, A, O, aR int32
	var c, P float64
	var aS, aT, Q, B, aU, aV, R, S, C, T, D, U, V, p, W, X int64
	var Y, aW, aX, aY, Z, E, aZ, a0, aa, ab, F, ac, G, ad, ae, q int64
	var af, ag, ah, a1, ai int64
	_, _, _, _, _, _, _ = al, at, aw, aF, aN, aQ, aR
	r = l1 << 3
	H = r + 8
	s = *(*int32)(unsafe.Add(a, _consts[126]))
	if H <= s {
		goto d
	}
	if s != 0 {
		goto i
	}
	c = float64(4096)
j:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	K = base.I32_trunc_sat_f64_s(c)
k:
	b = K
l:
	if b < H {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	aj = m.G0
	d = aj - 32
	m.G0 = d
	i = b
f:
	ak = *(*int32)(unsafe.Add(a, _consts[86]))
	if ak != 0 {
		goto n
	}
	Fn3720(m)
	a = m.M
	goto f
d:
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	return
e:
	if base.F64_lt(c, float64(0)) != 0 {
		goto o
	}
	I = 2147483647
p:
	if base.F64_ne(c, c) != 0 {
		goto q
	}
	J = I
r:
	K = J
	goto k
i:
	c = base.F64_convert_i32_s(s)
	goto j
o:
	I = -2147483648
	goto p
q:
	J = 0
	goto r
a:
	N = 2147483647
	if uint32(k) < uint32(N) {
		goto s
	}
	A = N
t:
	P = *(*float64)(unsafe.Add(a, _consts[127]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+A, O+base.I32_trunc_sat_f64_u(P), r)
g:
	*(*int64)(unsafe.Add(a, _consts[128])) = 195
	aR = 0
	*(*float64)(unsafe.Add(a, _consts[127])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[126])) = b
	goto d
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[111]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[8]))))
	w = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if uint32(ax) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))) = f + n
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = 254
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(f)>>4)))) = uint8(aA)
	if n == ay {
		k = f
		goto a
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aC+f, aB, n)
	k = f
	goto a
v:
	k = v
	goto a
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aW = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aW) >> 20)
	av = *(*int32)(unsafe.Add(a, _consts[113]))
	aw = Fn3690(m, av, 33562026, d)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = e + l
	ap = *(*int32)(unsafe.Add(a, _consts[11]))
	aq = -2
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>4)))) = uint8(aq)
	if l == 0 {
		v = e
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, as+e, ar, l)
	v = e
	goto b
n:
	al = 0
	aS = *(*int64)(unsafe.Add(a, _consts[114]))
	aT = *(*int64)(unsafe.Add(a, _consts[115]))
	Q = aS + aT
	B = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	aU = *(*int64)(unsafe.Add(a, _consts[117]))
	if aU < 51 {
		D = B
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, _consts[118]))
	R = aV << 1
	S = 134217728
	if R < S {
		goto z
	}
	C = S
A:
	if B < C {
		goto B
	}
	T = B
C:
	D = T
y:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(V) < uint64(U) {
		goto D
	}
	p = 0
E:
	W = 1048576
	if uint64(W) < uint64(p) {
		goto F
	}
	X = W
G:
	if uint64(p) < uint64(D) {
		goto H
	}
	Y = D
I:
	if Q < Y {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	am = Fn3740(m, i, 0)
	a = m.M
	v = am
	goto b
z:
	C = R
	goto A
B:
	T = C
	goto C
D:
	p = int64(uint64(U-V) >> 2)
	goto E
F:
	X = p
	goto G
H:
	Y = X
	goto I
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[111]))))
	an = Fn3738(m, t)
	a = m.M
	if an == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if uint32(ao) <= uint32(e) {
		i = l
		goto f
	}
	goto x
u:
	aD = m.G0
	g = aD - 32
	m.G0 = g
	j = n
h:
	aE = *(*int32)(unsafe.Add(a, _consts[86]))
	if aE != 0 {
		goto L
	}
	Fn3720(m)
	a = m.M
	goto h
M:
	k = z
	goto a
N:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a1 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[113]))
	aQ = Fn3690(m, aP, 33562026, g)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = h + o
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = -2
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	if o == 0 {
		z = h
		goto c
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aM+h, aL, o)
	z = h
	goto c
L:
	aF = 0
	aX = *(*int64)(unsafe.Add(a, _consts[114]))
	aY = *(*int64)(unsafe.Add(a, _consts[115]))
	Z = aX + aY
	E = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	aZ = *(*int64)(unsafe.Add(a, _consts[117]))
	if aZ < 51 {
		G = E
		goto P
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[118]))
	aa = a0 << 1
	ab = 134217728
	if aa < ab {
		goto Q
	}
	F = ab
R:
	if E < F {
		goto S
	}
	ac = E
T:
	G = ac
P:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ae) < uint64(ad) {
		goto U
	}
	q = 0
V:
	af = 1048576
	if uint64(af) < uint64(q) {
		goto W
	}
	ag = af
X:
	if uint64(q) < uint64(G) {
		goto Y
	}
	ah = G
Z:
	if Z < ah {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aG = Fn3740(m, j, 0)
	a = m.M
	z = aG
	goto c
Q:
	F = aa
	goto R
S:
	ac = F
	goto T
U:
	q = int64(uint64(ad-ae) >> 2)
	goto V
W:
	ag = q
	goto X
Y:
	ah = ag
	goto Z
ab:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[111]))))
	aH = Fn3738(m, x)
	a = m.M
	if aH == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aI) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	A = k
	goto t
}
func Fn1630(m *base.Module, l0 int32) int32 {
	a := m.M
	var ag, c, A, B, C, D, ah, ai, aj, E, d, ak, al, F, i, p int32
	var e, am, an, ao, ap, aq, ar, G, q, H, r, b, j, I, J, as int32
	var s, at, K, au, L, N, O, P, Q, R, S, T, av, U, t, u int32
	var V, v, w, aw, k, x, ax, ay, W, X, l, Y, y, az, z, aA int32
	var aB, f, Z, aa int32
	var n, ab, ac, aC int64
	var g, aD, ad, ae, aE, af, o, h float64
	_, _, _ = at, au, aw
	ag = m.G0
	c = ag - 64
	m.G0 = c
	if l0 != 0 {
		goto e
	}
	A = 34167120
f:
	n = *(*int64)(unsafe.Add(a, uint32(A)))
	if l0 != 0 {
		goto g
	}
	B = 34167112
h:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = g
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	ac = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ab
	aC = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aC
	C = Fn3823(m, c+16, c)
	a = m.M
	if C != 2 {
		E = C
		goto i
	}
	if base.I32_wrap_i64(n) == 2 {
		h = g
		goto a
	}
	if n&4294967167 != 67 {
		h = g
		goto a
	}
	D = base.I32_trunc_sat_f64_u(g)
	if D == 0 {
		goto j
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+D)))
	E = base.B2i32(aj == ah)
i:
	if E == 0 {
		h = g
		goto a
	}
j:
	if l0 != 0 {
		goto k
	}
	d = 3
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[8]))))
	p = F * 12
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(am) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = e + i
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	ao = -2
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(e)>>4)))) = uint8(ao)
	if i == 0 {
		G = e
		goto c
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aq+e, ap, i)
	q = e
n:
	H = 2147483647
	if uint32(q) < uint32(H) {
		goto o
	}
	r = H
p:
	b = 0
	j = al + r
q:
	if 127 < uint32(b) {
		goto r
	}
	if l0 != 0 {
		goto s
	}
	if uint32(b+-65) < 26 {
		goto t
	}
	I = b
u:
	aa = I
v:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(aa)
w:
	b = b + 1
	j = j + 2
	goto q
e:
	A = 34167104
	goto f
g:
	B = 34167096
	goto h
a:
	m.G0 = c + 64
	return base.I32_trunc_sat_f64_u(h)
k:
	d = 2
	goto l
c:
	q = G
	goto n
m:
	ar = Fn3718(m, i, ak)
	a = m.M
	G = ar
	goto c
o:
	r = q
	goto p
r:
	as = m.G0
	s = as - 16
	m.G0 = s
	Fn1627(m, s, d)
	a = m.M
	at = base.B2i32(d == 2)
	if d == 2 {
		goto x
	}
	K = 34167176
y:
	au = base.B2i32(d == 1)
	if d == 1 {
		goto z
	}
	L = K
A:
	if d != 0 {
		goto B
	}
	N = 34167128
C:
	aD = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aD)
	if d == 2 {
		goto D
	}
	P = 34169592
E:
	if d == 1 {
		goto F
	}
	Q = P
G:
	if d != 0 {
		goto H
	}
	R = 34169580
I:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S + -1
	if T < 1 {
		goto J
	}
	av = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	t = av
	u = T
K:
	V = 1
	v = int32(uint32(u+t+V) >> (uint(V) % 32))
	w = *(*int32)(unsafe.Add(a, uint32(U+O+v<<4)))
	aw = base.B2i32(b < w)
	if b < w {
		goto L
	}
	k = v
M:
	if b < w {
		goto N
	}
	x = u
O:
	if k < x {
		t = k
		u = x
		goto K
	}
	W = k << 4
	X = U
P:
	l = X + O + W
	Y = *(*int32)(unsafe.Add(a, uint32(l)))
	if b < Y {
		f = b
		goto b
	}
	y = b - Y
	ad = base.F64_convert_i32_s(y)
	az = *(*int32)(unsafe.Add(a, uint32(l)+4))
	z = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ae = base.F64_convert_i32_s(z)
	if y < 1 {
		goto d
	}
	if z < 1 {
		goto d
	}
	aA = base.I32_rem_u_s(y, z)
	af = base.F64_convert_i32_u(aA)
Q:
	if base.F64_ne(af, float64(0)) != 0 {
		f = b
		goto b
	}
	if base.F64_ge(base.F64_div(ad, ae), base.F64_convert_i32_s(az)) != 0 {
		f = b
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l)+12))
	f = aB + b
b:
	m.G0 = s + 16
	if 1114111 < f {
		goto R
	}
	Z = f
S:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(Z)
	if b != 1535 {
		goto w
	}
	o = base.F64_convert_i32_u(r)
	if l0 == 0 {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[130])) = 195
	*(*float64)(unsafe.Add(a, _consts[131])) = o
	h = o
	goto a
s:
	if uint32(b+-97) < 26 {
		goto U
	}
	J = b
V:
	aa = J
	goto v
t:
	I = b + 32
	goto u
U:
	J = b + -32
	goto V
x:
	K = 34167160
	goto y
z:
	L = 34167144
	goto A
B:
	N = L
	goto C
J:
	if S == 0 {
		f = b
		goto b
	}
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	W = ax
	X = ay
	goto P
D:
	P = 34169588
	goto E
F:
	Q = 34169584
	goto G
H:
	R = Q
	goto I
L:
	k = t
	goto M
N:
	x = v + -1
	goto O
d:
	aE = Fn3865(m, ad, ae)
	a = m.M
	af = aE
	goto Q
R:
	Z = 0
	goto S
T:
	*(*int64)(unsafe.Add(a, _consts[132])) = 195
	*(*float64)(unsafe.Add(a, _consts[133])) = o
	h = o
	goto a
}
func Fn1631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, aA, D, i, q, E, F, G, j, H, I, J, K, r, k, l int32
	var L, N, s, O, P, n, Q, R, S, t, aB, T, U, V, W, X int32
	var Y, Z, aa, e, ab, aC, aD, ac, ad, aE, aF, ae, af, ag int32
	var b, o, ah, ai, f, aj, ak, c, aG float64
	var g, u, d, al, am, an, ao, ap, aq, ar, as, at, au, av, v, w int64
	var x, y, aw, ax, z, A, p, B, ay, C, az int64
	if 18 < uint32(l0+-4352) {
		goto k
	}
	if !(20 < uint32(l1+-4449)) {
		return (l0*21+l1)*28 + -2639516
	}
k:
	h = l0 + -44032
	if 11171 < uint32(h) {
		goto b
	}
	if 26 < uint32(l1+-4520) {
		goto b
	}
	b = base.F64_convert_i32_u(h)
	if h == 0 {
		goto c
	}
	if base.F64_ne(b, b) != 0 {
		goto c
	}
	aA = base.I32_rem_u_s(h&65535, int32(28))
	aj = base.F64_convert_i32_u(aA)
l:
	ak = float64(0)
	if base.F64_eq(aj, ak) != 0 {
		goto m
	}
	c = ak
n:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	return base.I32_trunc_sat_f64_s(c)
b:
	S = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	aB = *(*int32)(unsafe.Add(a, _consts[134]))
	T = t + aB
	U = (l1*3 + l0*67) & 2047
	V = *(*int32)(unsafe.Add(a, uint32(T+U<<2)))
	if V == S {
		ag = S
		goto e
	}
	aG = *(*float64)(unsafe.Add(a, _consts[135]))
	W = base.I32_trunc_sat_f64_u(aG)
	X = 2147483647
	if uint32(W) < uint32(X) {
		goto o
	}
	Y = X
p:
	Z = t + Y
	aa = *(*int32)(unsafe.Add(a, _consts[136]))
	e = V
	ab = U
q:
	if 196607 < e {
		ac = aa
		goto r
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Z+e>>8))))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(Z+768+aC<<9+e<<1&510))))
	ac = aD<<2 + aa
r:
	ad = t + ac
	aE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if aE != l0 {
		goto s
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if aF == l1 {
		ag = e
		goto e
	}
s:
	ae = (ab + 1) & 2047
	af = *(*int32)(unsafe.Add(a, uint32(T+ae<<2)))
	if af != 0 {
		e = af
		ab = ae
		goto q
	}
	return 0
c:
	o = float64(28)
	g = base.I64_reinterpret_f64(o)
	u = g << 1
	if u == 0 {
		goto f
	}
	if base.F64_ne(o, o) != 0 {
		goto f
	}
	d = base.I64_reinterpret_f64(b)
	D = 2047
	i = base.I32_wrap_i64(int64(uint64(d)>>52)) & D
	if i != D {
		goto t
	}
f:
	ah = base.F64_mul(b, o)
	f = base.F64_div(ah, ah)
a:
	aj = f
	goto l
t:
	al = d << 1
	if uint64(u) < uint64(al) {
		goto u
	}
	if al == u {
		goto v
	}
	ai = b
w:
	f = ai
	goto a
u:
	q = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if i != 0 {
		goto x
	}
	E = 0
	am = d << 12
	if am < 0 {
		j = E
		goto y
	}
	an = am
	F = E
z:
	G = F + -1
	ao = an << 1
	if -1 < ao {
		an = ao
		F = G
		goto z
	}
	j = G
y:
	ap = d << (uint(base.I64_extend_i32_u(1-j)) % 64)
	if q != 0 {
		ar = ap
		H = j
		goto g
	}
	as = ap
	I = j
A:
	at = g << 12
	if 0 <= at {
		goto B
	}
	r = 0
C:
	v = g << (uint(base.I64_extend_i32_u(1-r)) % 64)
	w = as
	k = I
	l = r
D:
	if k <= l {
		z = w
		s = k
		goto h
	}
	x = w
	L = k
E:
	y = x - v
	if y <= -1 {
		aw = x
		goto i
	}
	if y != 0 {
		aw = y
		goto i
	}
	f = base.F64_mul(b, float64(0))
	goto a
v:
	ai = base.F64_mul(b, float64(0))
	goto w
g:
	v = g&4503599627370495 | 4503599627370496
	w = ar
	k = H
	l = q
	goto D
x:
	aq = d&4503599627370495 | 4503599627370496
	if q == 0 {
		as = aq
		I = i
		goto A
	}
	ar = aq
	H = i
	goto g
B:
	au = at
	J = 0
F:
	K = J + -1
	av = au << 1
	if -1 < av {
		au = av
		J = K
		goto F
	}
	r = K
	goto C
h:
	A = z - v
	if A <= -1 {
		p = z
		goto j
	}
	if A != 0 {
		p = A
		goto j
	}
	f = base.F64_mul(b, float64(0))
	goto a
G:
	z = ax
	s = l
	goto h
i:
	ax = aw << 1
	N = L + -1
	if l < N {
		x = ax
		L = N
		goto E
	}
	goto G
j:
	if 4503599627370495 < uint64(p) {
		C = p
		n = s
		goto H
	}
	B = p
	O = s
I:
	P = O + -1
	ay = B << 1
	if uint64(B) < 2251799813685248 {
		B = ay
		O = P
		goto I
	}
	C = ay
	n = P
H:
	if n <= 0 {
		goto J
	}
	az = C + -4503599627370496 | base.I64_extend_i32_u(n)<<52
K:
	f = base.F64_reinterpret_i64(az | d&int64(-9223372036854775807-1))
	goto a
J:
	az = int64(uint64(C) >> (uint(base.I64_extend_i32_u(1-n)) % 64))
	goto K
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto L
	}
	Q = 2147483647
M:
	if base.F64_ne(c, c) != 0 {
		goto N
	}
	R = Q
O:
	return R
m:
	c = base.F64_convert_i32_u(l0 + l1 + -4519)
	goto n
L:
	Q = -2147483648
	goto M
N:
	R = 0
	goto O
e:
	return ag
o:
	Y = W
	goto p
}
func Fn1634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aq, b, ar, k, as, at, r, s, c, n, d, au, t, u, av, v int32
	var w, aw, ax, ay, az, aA, x, y, aB, z, A, aC, aD, aE, B, C int32
	var D, e, o, f, aF, E, F, aG, G, H, aH, aI, aJ, aK, aL, I int32
	var J, aM, K, L, aN, aO, aP, N, O, P, Q, aQ, aR, aS, R, S int32
	var aT, T, U, aU, aV, aW, aX, V, W, aY, aZ, a0, X, Y, a1, Z int32
	var aa, a2, a3, a4, a5 int32
	var a6, a7, a8, i, j float64
	var a9, ba, bb, bc, bd, be, ab, bf, bg, bh, bi, bj, bk, ac, g, ad int64
	var ae, af, ag, ah, ai, bl, p, bm, bn, aj, h, l, ak, al, am, an int64
	var bo, q, bp, bq, ao, ap int64
	aq = m.G0
	b = aq - 96
	m.G0 = b
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = ar + base.I32_trunc_sat_f64_u(a6)
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+34)) = uint8(as)
	at = int32(*(*uint8)(unsafe.Add(a, uint32(k)+32)))
	switch at {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
	h = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(h) {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
i:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	ak = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	W = b + 64
	j = *(*float64)(unsafe.Add(a, uint32(b)))
	al = l + -1
	if 3 < uint64(al) {
		goto c
	}
	switch base.I32_wrap_i64(al) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	am = base.I64_reinterpret_f64(j)
	if 18444492273895866367 < uint64(am) {
		goto r
	}
	an = am
s:
	q = an
j:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aZ+l3)+16)) = q
	if l3 == aY {
		goto d
	}
	a0 = 0
	X = *(*int32)(unsafe.Add(a, _consts[86]))
	if X == a0 {
		goto d
	}
	Y = int32(uint32(l3) >> 4)
	if uint32(l3) < uint32(X) {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[138]))
	Z = int32(uint32(l3) >> 5)
	aa = a1 + Z&134217472 + Z&224
	bp = *(*int64)(unsafe.Add(a, uint32(aa)))
	bq = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bp&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bq^-1) == 0 {
		goto u
	}
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[137]))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(l3)>>9)))) = uint8(a3)
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[11]))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+Y))))
	switch a5 + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn3741(m, l3, 248)
	a = m.M
d:
	Fn3699(m, l3)
	a = m.M
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(W)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(W))) = ao
k:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = b + 96
	return
o:
	g = *(*int64)(unsafe.Add(a, uint32(k)))
	if 18444492273895866367 < uint64(g) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
l:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	P = b + 64
	Q = b + 48
	i = *(*float64)(unsafe.Add(a, uint32(Q)))
	af = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	ag = af + -1
	if 3 < uint64(ag) {
		goto e
	}
	switch base.I32_wrap_i64(ag) {
	default:
	case 1, 2:
		goto e
	case 3:
		goto w
	}
	ah = base.I64_reinterpret_f64(i)
	if 18444492273895866367 < uint64(ah) {
		goto x
	}
	ai = ah
y:
	p = ai
m:
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(aR+l2)+16)) = p
	if l2 == aQ {
		goto f
	}
	aS = 0
	R = *(*int32)(unsafe.Add(a, _consts[86]))
	if R == aS {
		goto f
	}
	S = int32(uint32(l2) >> 4)
	if uint32(l2) < uint32(R) {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, _consts[138]))
	T = int32(uint32(l2) >> 5)
	U = aT + T&134217472 + T&224
	bm = *(*int64)(unsafe.Add(a, uint32(U)))
	bn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if bm&(int64(1)<<(uint(base.I64_extend_i32_u(S))%64))&(bn^-1) == 0 {
		goto A
	}
z:
	aU = *(*int32)(unsafe.Add(a, _consts[137]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l2)>>9)))) = uint8(aV)
A:
	aW = *(*int32)(unsafe.Add(a, _consts[11]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+S))))
	switch aX + -246 {
	case 0, 2:
		goto f
	default:
	}
	Fn3741(m, l2, 248)
	a = m.M
f:
	Fn3699(m, l2)
	a = m.M
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(P)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(P))) = aj
	goto k
n:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	r = b + 80
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	a7 = *(*float64)(unsafe.Add(a, uint32(b+32)))
	c = base.I32_trunc_sat_f64_u(a7)
	n = s + c
	d = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = l2
g:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l2
	if c == 0 {
		goto a
	}
	aA = 0
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	if x == aA {
		goto a
	}
	y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(x) {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, _consts[138]))
	z = int32(uint32(c) >> 5)
	A = aB + z&134217472 + z&224
	bd = *(*int64)(unsafe.Add(a, uint32(A)))
	be = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(be^-1) == 0 {
		goto D
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[137]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
D:
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aE+y))))
	if B == 32 {
		goto a
	}
	if B == 246 {
		goto a
	}
	Fn3741(m, c, 32)
	a = m.M
a:
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = ab
	*(*int64)(unsafe.Add(a, uint32(r))) = ab
	bf = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bf
	bg = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bg
	C = b + 80
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	a8 = *(*float64)(unsafe.Add(a, uint32(b+16)))
	e = base.I32_trunc_sat_f64_u(a8)
	o = D + e
	f = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if f != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l3
h:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = l3
	if e == 0 {
		goto b
	}
	aL = 0
	I = *(*int32)(unsafe.Add(a, _consts[86]))
	if I == aL {
		goto b
	}
	J = int32(uint32(e) >> 4)
	if uint32(e) < uint32(I) {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, _consts[138]))
	K = int32(uint32(e) >> 5)
	L = aM + K&134217472 + K&224
	bj = *(*int64)(unsafe.Add(a, uint32(L)))
	bk = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bj&(int64(1)<<(uint(base.I64_extend_i32_u(J))%64))&(bk^-1) == 0 {
		goto G
	}
F:
	aN = *(*int32)(unsafe.Add(a, _consts[137]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>9)))) = uint8(aO)
G:
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aP+J))))
	if N == 32 {
		goto b
	}
	if N == 246 {
		goto b
	}
	Fn3741(m, e, 32)
	a = m.M
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(C))) = ac
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(s+d)+24)) = l2
	au = 0
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if t == au {
		goto g
	}
	u = int32(uint32(d) >> 4)
	if uint32(d) < uint32(t) {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[138]))
	v = int32(uint32(d) >> 5)
	w = av + v&134217472 + v&224
	bb = *(*int64)(unsafe.Add(a, uint32(w)))
	bc = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if bb&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(bc^-1) == 0 {
		goto I
	}
H:
	aw = *(*int32)(unsafe.Add(a, _consts[137]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>9)))) = uint8(ax)
I:
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+u))))
	switch az + -246 {
	case 0, 2:
		goto g
	default:
	}
	Fn3741(m, d, 248)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(D+f)+24)) = l3
	aF = 0
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	if E == aF {
		goto h
	}
	F = int32(uint32(f) >> 4)
	if uint32(f) < uint32(E) {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, _consts[138]))
	G = int32(uint32(f) >> 5)
	H = aG + G&134217472 + G&224
	bh = *(*int64)(unsafe.Add(a, uint32(H)))
	bi = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bh&(int64(1)<<(uint(base.I64_extend_i32_u(F))%64))&(bi^-1) == 0 {
		goto K
	}
J:
	aH = *(*int32)(unsafe.Add(a, _consts[137]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(f)>>9)))) = uint8(aI)
K:
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	switch aK + -246 {
	case 0, 2:
		goto h
	default:
	}
	Fn3741(m, f, 248)
	a = m.M
	goto h
v:
	if g&4398046511104 != 0 {
		O = b + 64
		*(*int64)(unsafe.Add(a, uint32(O)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(O))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(g)), float64(2.251799813685248e+15))
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(g)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(g))
	goto l
e:
	p = af<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(i)) | -2251799813685248
	goto m
w:
	if base.F64_ge(i, float64(0)) == 0 {
		goto L
	}
	if base.F64_lt(i, float64(4.294967296e+09)) != 0 {
		goto e
	}
L:
	bl = Fn3819(m, i)
	a = m.M
	p = bl
	goto m
x:
	ai = 9221120237041090560
	goto y
p:
	if h&4398046511104 != 0 {
		V = b + 64
		*(*int64)(unsafe.Add(a, uint32(V)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(V))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(h)), float64(2.251799813685248e+15))
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = int64(uint64(h)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(base.I32_wrap_i64(h))
	goto i
c:
	q = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(j)) | -2251799813685248
	goto j
q:
	if base.F64_ge(j, float64(0)) == 0 {
		goto M
	}
	if base.F64_lt(j, float64(4.294967296e+09)) != 0 {
		goto c
	}
M:
	bo = Fn3819(m, j)
	a = m.M
	q = bo
	goto j
r:
	an = 9221120237041090560
	goto s
}
func Fn1670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, I, J, K, as, d, g, at, au, av, r, aw, L, s, i int32
	var ax, ay, N, az, aA, aB, aC, O, P, t, j, aD, aE, aF, Q, aG int32
	var e, h, aH, aI, aJ, u, aK, R, v, k, aL, aM, S, aN, aO, aP int32
	var aQ, f, T, U, w, x, l, n, o, aR, V, aS, W, aT, aU, y int32
	var z, X, A, B, Y, aV, Z int32
	var aW, aX, aa, C, aY, aZ, ab, ac, D, ad, E, ae, af, p, ag, ah int64
	var ai, a0, a1, a2, aj, F, a3, a4, ak, al, G, am, H, an, ao, q int64
	var ap, aq, ar, a5 int64
	_, _, _, _, _, _ = au, az, aC, aI, aN, aQ
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(b+l1)))
	I = c << 1
	J = I + 6
	if uint32(J) < 8193 {
		goto h
	}
	K = 67
	as = m.G0
	d = as - 32
	m.G0 = d
	g = J
b:
	at = *(*int32)(unsafe.Add(a, _consts[86]))
	if at != 0 {
		goto i
	}
	Fn3720(m)
	a = m.M
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b+f))) = c
	if c == 0 {
		goto c
	}
	T = c & 3
	if uint32(c) < 4 {
		z = 0
		goto j
	}
	U = 0
	w = f
	x = l1
k:
	l = b + w
	n = 4
	o = b + x
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(o+n))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(aR)
	V = 6
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(o+5))))
	*(*uint16)(unsafe.Add(a, uint32(l+V))) = uint16(aS)
	W = 8
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(o+V))))
	*(*uint16)(unsafe.Add(a, uint32(l+W))) = uint16(aT)
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(o+7))))
	*(*uint16)(unsafe.Add(a, uint32(l+10))) = uint16(aU)
	y = U + n
	if c&-4 != y {
		U = y
		w = w + W
		x = x + n
		goto k
	}
	if T == 0 {
		goto c
	}
	z = y
j:
	X = 4
	A = z + l1 + b + X
	B = f + z<<1 + b + X
	Y = T
l:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(aV)
	Z = Y + -1
	if Z != 0 {
		A = A + 1
		B = B + 2
		Y = Z
		goto l
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	return
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+13)>>3))+uint32(_consts[111]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[8]))))
	t = O * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	if uint32(aD) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9]))) = j + P
	aE = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = 67
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(j)>>4)))) = uint8(aF)
	f = j
	goto a
n:
	f = N
	goto a
o:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	a0 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	aB = *(*int32)(unsafe.Add(a, _consts[113]))
	aC = Fn3690(m, aB, 33562026, d)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))) = i + L
	ay = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(i)>>4)))) = uint8(K)
	N = i
	goto d
i:
	au = 0
	aW = *(*int64)(unsafe.Add(a, _consts[114]))
	aX = *(*int64)(unsafe.Add(a, _consts[115]))
	aa = aW + aX
	C = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	aY = *(*int64)(unsafe.Add(a, _consts[117]))
	if aY < 51 {
		E = C
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[118]))
	ab = aZ << 1
	ac = 134217728
	if ab < ac {
		goto r
	}
	D = ac
s:
	if C < D {
		goto t
	}
	ad = C
u:
	E = ad
q:
	ae = 134217728
	af = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(af) < uint64(ae) {
		goto v
	}
	p = 0
w:
	ag = 1048576
	if uint64(ag) < uint64(p) {
		goto x
	}
	ah = ag
y:
	if uint64(p) < uint64(E) {
		goto z
	}
	ai = E
A:
	if aa < ai {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, aa)
	a = m.M
B:
	if uint32(g) < 8193 {
		goto C
	}
	av = Fn3740(m, g, K)
	a = m.M
	N = av
	goto d
r:
	D = ab
	goto s
t:
	ad = D
	goto u
v:
	p = int64(uint64(ae-af) >> 2)
	goto w
x:
	ah = p
	goto y
z:
	ai = ah
	goto A
C:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[111]))))
	aw = Fn3738(m, r)
	a = m.M
	if aw == 0 {
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[8]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if uint32(ax) <= uint32(i) {
		g = L
		goto b
	}
	goto p
m:
	Q = 67
	aG = m.G0
	e = aG - 32
	m.G0 = e
	h = P
e:
	aH = *(*int32)(unsafe.Add(a, _consts[86]))
	if aH != 0 {
		goto D
	}
	Fn3720(m)
	a = m.M
	goto e
E:
	f = S
	goto a
F:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a5 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a5) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[113]))
	aQ = Fn3690(m, aP, 33562026, e)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = k + R
	aM = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto f
D:
	aI = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[114]))
	a2 = *(*int64)(unsafe.Add(a, _consts[115]))
	aj = a1 + a2
	F = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	a3 = *(*int64)(unsafe.Add(a, _consts[117]))
	if a3 < 51 {
		H = F
		goto G
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[118]))
	ak = a4 << 1
	al = 134217728
	if ak < al {
		goto H
	}
	G = al
I:
	if F < G {
		goto J
	}
	am = F
K:
	H = am
G:
	an = 134217728
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ao) < uint64(an) {
		goto L
	}
	q = 0
M:
	ap = 1048576
	if uint64(ap) < uint64(q) {
		goto N
	}
	aq = ap
O:
	if uint64(q) < uint64(H) {
		goto P
	}
	ar = H
Q:
	if aj < ar {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, aj)
	a = m.M
R:
	if uint32(h) < 8193 {
		goto S
	}
	aJ = Fn3740(m, h, Q)
	a = m.M
	S = aJ
	goto f
H:
	G = ak
	goto I
J:
	am = G
	goto K
L:
	q = int64(uint64(an-ao) >> 2)
	goto M
N:
	aq = q
	goto O
P:
	ar = aq
	goto Q
S:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[111]))))
	aK = Fn3738(m, u)
	a = m.M
	if aK == 0 {
		goto F
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	v = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(aL) <= uint32(k) {
		h = R
		goto e
	}
	goto g
	goto g
}
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, g, o, u, v, J, w, h, K, i, j, x, e, y, z int32
	var f, p, L, q, r, N, A, B, O, P, Q, R, S, C, D, E int32
	var s, k, T, U, V, t, F, W int32
	var d, X, l, Y, n, c, Z, aa, G float64
	var ab, ac, ad, H, ae, af, ag, ah, ai, aj, ak, al int64
	I = m.G0
	b = I - 80
	m.G0 = b
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(X)
	u = *(*int32)(unsafe.Add(a, uint32(g+o)))
	if u != -1 {
		B = u
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	v = b + 48
	l = float64(0)
	J = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*float64)(unsafe.Add(a, uint32(v)))
	h = w + base.I32_trunc_sat_f64_u(Y)
	K = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(w+(K-i)+-4)))
	if j < J {
		c = l
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < x {
		r = x
		goto c
	}
	ad = *(*int64)(unsafe.Add(a, uint32(v)+8))
	e = base.I32_wrap_i64(ad)
	if 83 <= e {
		goto h
	}
	f = 1
b:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < p {
		goto i
	}
	if j < i {
		c = l
		goto a
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto d
	}
	q = base.I32_trunc_sat_f64_s(n)
j:
	if q < 0 {
		c = l
		goto a
	}
	r = q
c:
	c = base.F64_convert_i32_u(r)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto e
	}
	A = base.I32_trunc_sat_f64_s(c)
k:
	B = A
g:
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H != 1 {
		goto l
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = Z
m:
	if (base.F64_lt(d, float64(0))|base.F64_ge(d, base.F64_convert_i32_s(B))^-1)&base.F64_eq(base.F64_trunc(G), d) != 0 {
		goto n
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = al
	Fn1770(m, l0, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto o
	}
f:
	m.G0 = b + 80
	return
h:
	if !(85 <= uint32(e)) {
		f = 2
		goto b
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto b
	}
	if e == 90 {
		goto p
	}
	y = 8
q:
	if e == 89 {
		goto r
	}
	z = y
s:
	f = z
	goto b
p:
	y = 4
	goto q
r:
	z = 2
	goto s
d:
	L = Fn3705(m, n)
	a = m.M
	q = L
	goto j
i:
	if p*f+i <= j {
		r = p
		goto c
	}
	c = l
	goto a
e:
	N = Fn3705(m, c)
	a = m.M
	A = N
	goto k
l:
	if base.I32_wrap_i64(H) != 1 {
		goto t
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
u:
	aa = *(*float64)(unsafe.Add(a, uint32(b)+64))
	G = aa
	goto m
t:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn1525(m, b+64, b+32)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		goto u
	}
o:
	return
n:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 195 {
		R = int32(*(*uint8)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(d, base.F64_convert_i32_u(o))))+4)))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R<<3 + 704)
		goto f
	}
	S = 1
	C = int32(*(*uint8)(unsafe.Add(a, _consts[139])))
	D = 67
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(S)%32))+uint32(_consts[8]))))
	s = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	T = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	if uint32(T) <= uint32(k) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9]))) = k + E
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(k)>>4)))) = uint8(D)
	t = k
w:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	F = g + t
	*(*int32)(unsafe.Add(a, uint32(F))) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	W = int32(*(*uint16)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(o))))+4)))
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(W)
	goto f
v:
	V = Fn3718(m, E, D)
	a = m.M
	t = V
	goto w
}
func Fn1718(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, h, f, d, s, t, u, i, v, w, x, j, y, z int32
	var A, B, k, l float64
	var e, C, g, n, c, o, p, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 33 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = f + base.I32_trunc_sat_f64_u(A)
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(s) < 2 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(t) < 2 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+u)+8))
	if e == 0 {
		goto a
	}
	if uint64(e) <= 18444492273895866367 {
		goto c
	}
	if e&4398046511104 == 0 {
		goto f
	}
	i = b + 32
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = *(*float64)(unsafe.Add(a, uint32(b)+32))
	g = C
	k = B
g:
	if g == 0 {
		goto a
	}
	if g != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto a
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if v == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if w != 0 {
		goto i
	}
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn1718(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
j:
	m.G0 = b + 48
	return
a:
	Fn3716(m, 42, 26296)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if h == 72 {
		goto k
	}
	l = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto j
f:
	g = int64(uint64(e)>>43) & 255
	k = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto g
i:
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+x)))
	if c == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		j = b + 32
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
d:
	return
k:
	l = float64(1)
	goto l
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, ao, d, q, ap, C, k, r, s, D, E, F, aq, ar, G, t int32
	var as, H, b, at, I, l, u, e, au, av, aw, ax, ay, az, aA, g int32
	var J, v, aB, aC, K, L, aD, aE, aF, N, O, P, Q, R, aG, aH int32
	var S, n, T, U, w, o, x, aI, aJ, V, y, aK, W, c, aL, X int32
	var p, z, f, aM, aN, aO, aP, aQ, aR, aS, h, Y, A, aT, aU, Z int32
	var aa, aV, aW, aX, aY, ab, ac, ad, ae, aZ, a0, af, ag int32
	var a1, B, i, ah, ai, aj, j, ak, a2 float64
	var al, am int64
	_, _, _, _, _, _, _, _ = aq, aD, aE, aG, aI, aV, aW, aZ
	an = 0
	ao = m.G0
	d = ao - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[122]))
	if l1 < 1 {
		o = an
		x = q
		goto c
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	a1 = *(*float64)(unsafe.Add(a, _consts[124]))
	k = C + l0<<3
	r = l0 + 1
	s = ap
	D = q
	B = a1
h:
	E = base.I32_trunc_sat_f64_u(B)
	F = *(*int32)(unsafe.Add(a, uint32(k+E)))
	if F <= s {
		n = D
		aj = B
		T = E
		goto i
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[122]))
	G = (ar + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[123]))
	if G <= t {
		goto j
	}
	if t != 0 {
		goto k
	}
	i = float64(4096)
l:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto d
	}
	H = base.I32_trunc_sat_f64_s(i)
m:
	b = H
n:
	if b < G {
		b = b << 1
		goto n
	}
	if uint32(b) < 8193 {
		goto o
	}
	at = Fn3718(m, b, 0)
	a = m.M
	g = at
a:
	J = 2147483647
	if uint32(g) < uint32(J) {
		goto p
	}
	v = J
q:
	ah = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto e
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[122]))
	K = aC << 3
	if K == aB {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, L+v, L+base.I32_trunc_sat_f64_u(ah), K)
e:
	*(*int64)(unsafe.Add(a, _consts[125])) = 195
	aD = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[123])) = b
j:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[122]))
	ai = *(*float64)(unsafe.Add(a, _consts[124]))
	N = base.I32_trunc_sat_f64_u(ai)
	O = aF<<3 + N
	P = 2147483647
	if uint32(O) < uint32(P) {
		goto r
	}
	Q = P
s:
	R = C + Q
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = F + -1
	*(*int32)(unsafe.Add(a, uint32(R))) = s
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[122]))
	S = aH + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = S
	n = S
	aj = ai
	T = N
i:
	U = *(*int32)(unsafe.Add(a, uint32(k+T+4)))
	w = U + 1
	if l2 <= U {
		o = w
		x = n
		goto c
	}
	if r < l1+l0 {
		k = k + 8
		r = r + 1
		s = w
		D = n
		B = aj
		goto h
	}
	o = w
	x = n
c:
	if l2 < o {
		ag = x
		goto t
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[122]))
	V = (aJ + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	if V <= y {
		goto u
	}
	if y != 0 {
		goto v
	}
	j = float64(4096)
w:
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto f
	}
	W = base.I32_trunc_sat_f64_s(j)
x:
	c = W
y:
	if c < V {
		c = c << 1
		goto y
	}
	if uint32(c) < 8193 {
		goto z
	}
	aL = Fn3718(m, c, 0)
	a = m.M
	h = aL
b:
	Y = 2147483647
	if uint32(h) < uint32(Y) {
		goto A
	}
	A = Y
B:
	ak = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(ak, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[122]))
	Z = aU << 3
	if Z == aT {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aa+A, aa+base.I32_trunc_sat_f64_u(ak), Z)
g:
	*(*int64)(unsafe.Add(a, _consts[125])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[123])) = c
u:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[1]))
	aY = *(*int32)(unsafe.Add(a, _consts[122]))
	a2 = *(*float64)(unsafe.Add(a, _consts[124]))
	ab = aY<<3 + base.I32_trunc_sat_f64_u(a2)
	ac = 2147483647
	if uint32(ab) < uint32(ac) {
		goto C
	}
	ad = ac
D:
	ae = aX + ad
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(ae))) = o
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[122]))
	af = a0 + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = af
	ag = af
t:
	m.G0 = d + 16
	return ag - q
d:
	as = Fn3705(m, i)
	a = m.M
	H = as
	goto m
k:
	i = base.F64_convert_i32_s(t)
	goto l
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[111]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[8]))))
	u = I * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if uint32(au) <= uint32(e) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = e + l
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = 254
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(e)>>4)))) = uint8(ax)
	if l == av {
		g = e
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, az+e, ay, l)
	g = e
	goto a
E:
	aA = Fn3718(m, l, 0)
	a = m.M
	g = aA
	goto a
p:
	v = g
	goto q
r:
	Q = O
	goto s
f:
	aK = Fn3705(m, j)
	a = m.M
	W = aK
	goto x
v:
	j = base.F64_convert_i32_s(y)
	goto w
z:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[111]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[8]))))
	z = X * 12
	f = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aM) <= uint32(f) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = f + p
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[11]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if p == aN {
		h = f
		goto b
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aR+f, aQ, p)
	h = f
	goto b
F:
	aS = Fn3718(m, p, 0)
	a = m.M
	h = aS
	goto b
A:
	A = h
	goto B
C:
	ad = ab
	goto D
}
func Fn1768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, c, f, j, d, g, k, l, h, n, o int64
	var p, b, q, r, i, s int32
	var t, u float64
	e = 0
	p = m.G0
	b = p - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 5 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(t))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
a:
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	if base.I32_wrap_i64(f) != 0 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4662219572839972864
e:
	m.G0 = b + 144
	return
c:
	Fn3716(m, 42, 4864)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto f
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		i = b + 96
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	g = 4662237165026017280
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1720(m, b+112, b+48, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	h = 4662254757212061696
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1720(m, l0, b+16, b)
	a = m.M
	goto e
f:
	return
}
func Fn1821(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[140]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[140])) = 1
	d = 4679802413035552768
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1778(m, a+208, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4678051440768319488
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	h = 4679848042768105472
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn1542(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4645322278144311296
	p = Fn1823(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_u(p)
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	Fn1542(m, a+144, a+32, a+16, a, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return 73720
a:
	return 0
}
func Fn1833(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[141]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[141])) = 1
	d = 4679803512547180544
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1778(m, a+208, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4678398886442696704
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	h = 4679854090082058240
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = t
	Fn1542(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4645322278144311296
	p = Fn1834(m)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_u(p)
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	u = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = y
	Fn1542(m, a+144, a+32, a+16, a, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return 73736
a:
	return 0
}
func Fn1835(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[142]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[142])) = 1
	e = 4679804062302994432
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn1778(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4679860687151824896
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn1825(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	o = Fn1836(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn1542(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 73744
a:
	return 0
}
func Fn1849(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[143]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[143])) = 1
	e = 4679808460349505536
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn1778(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4680216928919224320
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	t = *(*int64)(unsafe.Add(b, _consts[104]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[105]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn1825(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4645322278144311296
	o = Fn1850(m)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(o)
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	Fn1542(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 73808
a:
	return 0
}
func Fn1882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, e, p, q, r, s, t, f, u, v, w, x, y, g, c int32
	var z, A, B, C, h, i, d, j, D, E, k int32
	var l, F, G, H, I, J, n, K, L, N, O, P, Q, R int64
	var S, T, U float64
	_ = A
	o = m.G0
	b = o - 96
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	e = base.I32_wrap_i64(l)
	if e == 7 {
		goto c
	}
	if e != 33 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn1880(m, b+80, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(S, float64(0)) != 0 {
		goto b
	}
	Fn3716(m, 42, 72984)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	if base.I32_wrap_i64(n) == 7 {
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn1778(m, b+64, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if x != 7 {
		goto d
	}
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn1544(m, b+80, b)
	a = m.M
	y = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = g + base.I32_trunc_sat_f64_u(U)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if z&16 == y {
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = B + 1
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	h = C * 20
	if h < 1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i
h:
	j = g + 16 + d
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	E = D & 29
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	k = d + 20
	if k < h+i {
		d = k
		goto h
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 96
	return
c:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = t + base.I32_trunc_sat_f64_u(T)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	v = u | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+4)) = uint8(v)
	goto b
e:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn1778(m, b+64, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if s != 7 {
		goto b
	}
	goto c
a:
	return
}
func Fn1995(m *base.Module, l0 int32) int32 {
	var b, c, d, e, a int32
	switch l0 + -36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		a = 1
		goto a
	default:
	}
	if 5 <= uint32(l0+-9) {
		goto c
	}
	return 2
a:
	return a
c:
	b = 3
	if l0&-18 == 44 {
		a = b
		goto a
	}
	if 8231 < l0 {
		goto d
	}
	switch l0 + -32 {
	case 0, 1, 2, 3, 5, 6, 7, 26, 27, 30, 32, 64, 94, 128:
		a = b
		goto a
	case 4, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 28, 29, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 95, 96, 97, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112, 113, 114, 115, 116, 117, 118, 119, 120, 121, 122, 123, 124, 125, 126, 127:
		goto b
	default:
	}
	if l0 == 5760 {
		a = b
		goto a
	}
b:
	if l0&-2048 != 55296 {
		goto e
	}
	d = 3
f:
	if uint32(l0+-8203) < 4294967285 {
		goto g
	}
	e = 3
h:
	a = e
	goto a
d:
	if 8286 < l0 {
		goto i
	}
	c = l0 + -8232
	if 7 < uint32(c) {
		goto b
	}
	if int32(1)<<(uint(c)%32)&131 == 0 {
		goto b
	}
	a = b
	goto a
i:
	if l0 == 8287 {
		a = b
		goto a
	}
	if l0 == 12288 {
		a = b
		goto a
	}
	if l0 == 65279 {
		a = b
		goto a
	}
	goto b
e:
	d = 0
	goto f
g:
	e = d
	goto h
}
func Fn2025(m *base.Module, l0 float64, l1 float64) float64 {
	j := m.M
	var C, t, u, v int64
	var w, D, U, x, f, k, E, F, r, l, s, V, y, g, n, G int32
	var H, I, h, a, z, b, J, K, W, X, L, N, o, Y, e, O float64
	var P, i, c, A, d, Q, R, Z, aa, S, T, p, q, ab, B float64
	if base.F64_eq(l1, l1)&base.F64_eq(l0, l0) == 0 {
		return base.F64_add(l0, l1)
	}
	C = base.I64_reinterpret_f64(l1)
	w = base.I32_wrap_i64(int64(uint64(C) >> 32))
	D = base.I32_wrap_i64(C)
	if w+-1072693248|D != 0 {
		goto f
	}
	U = m.G0
	x = U - 16
	m.G0 = x
	t = base.I64_reinterpret_f64(l0)
	f = base.I32_wrap_i64(int64(uint64(t)>>32)) & 2147483647
	if uint32(f) < 1141899264 {
		goto g
	}
	if -1 < t {
		goto h
	}
	H = float64(-1.5707963267948966)
i:
	if base.F64_ne(l0, l0) != 0 {
		goto j
	}
	I = H
k:
	o = I
a:
	m.G0 = x + 16
	return o
f:
	F = int32(uint32(w)>>30) & 2
	u = base.I64_reinterpret_f64(l0)
	r = F | base.I32_wrap_i64(int64(uint64(u)>>63))
	l = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if l|base.I32_wrap_i64(u) != 0 {
		goto l
	}
	switch r {
	default:
		B = l0
	case 2:
		goto m
	case 3:
		goto n
	}
e:
	return B
g:
	if 1071382527 < uint32(f) {
		goto o
	}
	if uint32(f) < 1044381696 {
		goto p
	}
	a = l0
	k = 0
b:
	z = base.F64_mul(a, a)
	b = base.F64_mul(z, z)
	J = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	K = base.F64_mul(z, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(f) <= 1071382527 {
		goto q
	}
	E = k << 3
	W = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[145])))
	X = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[146])))
	L = base.F64_sub(W, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(J, K)), X), a))
	if -1 < t {
		goto r
	}
	N = base.F64_neg(L)
s:
	o = N
	goto a
h:
	H = float64(1.5707963267948966)
	goto i
j:
	I = l0
	goto k
o:
	h = base.F64_abs(l0)
	if uint32(f) < 1072889856 {
		goto t
	}
	if 1073971200 <= uint32(f) {
		goto u
	}
	a = base.F64_div(base.F64_add(h, float64(-1.5)), base.F64_add(base.F64_mul(h, float64(1.5)), float64(1)))
	k = 2
	goto b
p:
	if 1048575 < uint32(f) {
		o = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(x)+12)) = base.F32_demote_f64(l0)
	o = l0
	goto a
v:
	a = base.F64_div(base.F64_add(base.F64_add(h, h), float64(-1)), base.F64_add(h, float64(2)))
	k = 0
	goto b
u:
	a = base.F64_div(float64(-1), h)
	k = 3
	goto b
t:
	if uint32(f) < 1072037888 {
		goto v
	}
	a = base.F64_div(base.F64_add(h, float64(-1)), base.F64_add(h, float64(1)))
	k = 1
	goto b
q:
	o = base.F64_sub(a, base.F64_mul(a, base.F64_add(J, K)))
	goto a
r:
	N = L
	goto s
l:
	s = w & 2147483647
	if s|D != 0 {
		goto w
	}
	return base.F64_copysign(float64(1.5707963267948966), l0)
n:
	return float64(-3.141592653589793)
m:
	return float64(3.141592653589793)
w:
	if s != 2146435072 {
		goto x
	}
	if l == 2146435072 {
		Y = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[147])))
		return Y
	}
	ab = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[148])))
	B = ab
	goto e
x:
	if l == 2146435072 {
		goto y
	}
	if uint32(l) <= uint32(s+67108864) {
		goto z
	}
y:
	return base.F64_copysign(float64(1.5707963267948966), l0)
z:
	if F == 0 {
		goto A
	}
	if uint32(l+67108864) < uint32(s) {
		q = float64(0)
		goto B
	}
A:
	e = base.F64_abs(base.F64_div(l0, l1))
	V = m.G0
	y = V - 16
	m.G0 = y
	v = base.I64_reinterpret_f64(e)
	g = base.I32_wrap_i64(int64(uint64(v)>>32)) & 2147483647
	if uint32(g) < 1141899264 {
		goto C
	}
	if -1 < v {
		goto D
	}
	O = float64(-1.5707963267948966)
E:
	if base.F64_ne(e, e) != 0 {
		goto F
	}
	P = O
G:
	p = P
c:
	m.G0 = y + 16
	q = p
B:
	switch r {
	default:
		B = q
		goto e
	case 1:
		goto H
	case 2:
		goto I
	case 3:
		goto J
	}
C:
	if 1071382527 < uint32(g) {
		goto K
	}
	if uint32(g) < 1044381696 {
		goto L
	}
	c = e
	n = 0
d:
	A = base.F64_mul(c, c)
	d = base.F64_mul(A, A)
	Q = base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	R = base.F64_mul(A, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(g) <= 1071382527 {
		goto M
	}
	G = n << 3
	Z = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[145])))
	aa = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[146])))
	S = base.F64_sub(Z, base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_add(Q, R)), aa), c))
	if -1 < v {
		goto N
	}
	T = base.F64_neg(S)
O:
	p = T
	goto c
D:
	O = float64(1.5707963267948966)
	goto E
F:
	P = e
	goto G
K:
	i = base.F64_abs(e)
	if uint32(g) < 1072889856 {
		goto P
	}
	if 1073971200 <= uint32(g) {
		goto Q
	}
	c = base.F64_div(base.F64_add(i, float64(-1.5)), base.F64_add(base.F64_mul(i, float64(1.5)), float64(1)))
	n = 2
	goto d
L:
	if 1048575 < uint32(g) {
		p = e
		goto c
	}
	*(*float32)(unsafe.Add(j, uint32(y)+12)) = base.F32_demote_f64(e)
	p = e
	goto c
R:
	c = base.F64_div(base.F64_add(base.F64_add(i, i), float64(-1)), base.F64_add(i, float64(2)))
	n = 0
	goto d
Q:
	c = base.F64_div(float64(-1), i)
	n = 3
	goto d
P:
	if uint32(g) < 1072037888 {
		goto R
	}
	c = base.F64_div(base.F64_add(i, float64(-1)), base.F64_add(i, float64(1)))
	n = 1
	goto d
M:
	p = base.F64_sub(c, base.F64_mul(c, base.F64_add(Q, R)))
	goto c
N:
	T = S
	goto O
J:
	return base.F64_add(base.F64_add(q, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
I:
	return base.F64_sub(float64(3.141592653589793), base.F64_add(q, float64(-1.2246467991473532e-16)))
H:
	return base.F64_neg(q)
}
func Fn2071(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bf, d, S, bg, w, x, T, e, y, U, bh, V, i, W, X, Y int32
	var Z, aa, ab, ac, bi, ad, ae, z, af, ag, ah, ai, aj, A, bj, o int32
	var p, ak, q, f, al, B, C, am, an, ao, bk, ap, aq, ar, as, at int32
	var au, av, aw, r, ax, D, ay, az, bl, s, aA, bm, t, E, F, aB int32
	var aC, aD, bn, bo, aE, G, bp, aF, b, bq, aG, u, H, g, br, bs int32
	var bt, bu, bv, bw, bx, j, aH, I, by, bz, aI, aJ, bA, bB, bC, aK int32
	var aL, aM, aN, aO, bD, bE, aP, J, aQ, K, aR, aS, bF, bG, aT, L int32
	var bH, aU, c, bI, aV, v, N, h, bJ, bK, bL, bM, bN, bO, bP, k int32
	var aW, O, bQ, bR, aX, aY, bS, bT, bU, aZ, a0, a1, a2, a3, bV, bW int32
	var a4, a5, a6, P, a7, a8, a9 int32
	var bX, bY, bZ, Q, l, ba, bb, R, n, bc, b0 float64
	var bd, be int64
	_, _, _, _, _, _, _, _, _, _ = bg, bj, bn, bA, bB, bD, bF, bS, bT, bV
	bf = m.G0
	d = bf - 16
	m.G0 = d
	S = l1 + l0
	if l1 < 2 {
		goto k
	}
	bg = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	bX = *(*float64)(unsafe.Add(a, _consts[124]))
	x = base.I32_trunc_sat_f64_u(bX)
	T = w + x
	e = l0 + 1
l:
	y = e << 3
	U = T + y
	bh = *(*int32)(unsafe.Add(a, uint32(U)+4))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if e <= l0 {
		z = y
		goto c
	}
	i = y
	W = e + -1
m:
	X = T + i
	Y = *(*int32)(unsafe.Add(a, uint32(X+-8)))
	if Y <= V {
		z = i
		goto c
	}
	Z = x + i
	aa = 2147483647
	if uint32(Z) < uint32(aa) {
		goto n
	}
	ab = aa
o:
	ac = w + ab
	bi = *(*int32)(unsafe.Add(a, uint32(X+-4)))
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = bi
	*(*int32)(unsafe.Add(a, uint32(ac))) = Y
	ad = i + -8
	ae = W + -1
	if l0 <= ae {
		i = ad
		W = ae
		goto m
	}
	z = ad
c:
	af = z + x
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto p
	}
	ah = ag
q:
	ai = w + ah
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(ai))) = V
	aj = e + 1
	if aj < e {
		goto r
	}
	A = aj
s:
	if A < S {
		e = A
		goto l
	}
k:
	if l1 < 1 {
		D = l0
		goto t
	}
	bj = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	bY = *(*float64)(unsafe.Add(a, _consts[124]))
	p = base.I32_trunc_sat_f64_u(bY)
	ak = o + p
	q = o + (p + l0<<3)
	f = l0
	al = l0
u:
	B = f << 3
	C = *(*int32)(unsafe.Add(a, uint32(q+4)))
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	if f <= l0 {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(ak+B+-4)))
	if an+1 < am {
		goto d
	}
	if C <= an {
		r = f
		goto e
	}
	ao = B + -8
	bk = *(*int32)(unsafe.Add(a, uint32(ak+ao)))
	ap = ao + p
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto v
	}
	ar = aq
w:
	as = o + ar
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	r = f
e:
	ax = al + 1
	if ax < S {
		q = q + 8
		f = r
		al = ax
		goto u
	}
	D = r
t:
	*(*int32)(unsafe.Add(a, _consts[122])) = D
	ay = D - l0
	az = ay + l0
	bl = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, _consts[122]))
	if ay < 1 {
		aS = bl
		goto f
	}
	bm = 0
	bZ = *(*float64)(unsafe.Add(a, _consts[124]))
	t = s + l0<<3
	E = bm
	F = l0 + 1
	Q = bZ
	aB = aA
x:
	aC = base.I32_trunc_sat_f64_u(Q)
	aD = *(*int32)(unsafe.Add(a, uint32(t+aC)))
	if aD <= E {
		R = Q
		J = aB
		aQ = aC
		goto y
	}
	bn = 0
	bo = *(*int32)(unsafe.Add(a, _consts[122]))
	aE = (bo + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[123]))
	if aE <= G {
		goto z
	}
	if G != 0 {
		goto A
	}
	l = float64(4096)
B:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	aF = base.I32_trunc_sat_f64_s(l)
C:
	b = aF
D:
	if b < aE {
		b = b << 1
		goto D
	}
	if uint32(b) < 8193 {
		goto E
	}
	bq = Fn3718(m, b, 0)
	a = m.M
	j = bq
a:
	aH = 2147483647
	if uint32(j) < uint32(aH) {
		goto F
	}
	I = aH
G:
	ba = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(ba, float64(0)) != 0 {
		goto h
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[122]))
	aI = bz << 3
	if aI == by {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aJ+I, aJ+base.I32_trunc_sat_f64_u(ba), aI)
h:
	*(*int64)(unsafe.Add(a, _consts[125])) = 195
	bA = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[123])) = b
z:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[122]))
	bb = *(*float64)(unsafe.Add(a, _consts[124]))
	aK = base.I32_trunc_sat_f64_u(bb)
	aL = bC<<3 + aK
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto H
	}
	aN = aM
I:
	aO = s + aN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = aD + -1
	*(*int32)(unsafe.Add(a, uint32(aO))) = E
	bD = 0
	bE = *(*int32)(unsafe.Add(a, _consts[122]))
	aP = bE + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = aP
	R = bb
	J = aP
	aQ = aK
y:
	K = *(*int32)(unsafe.Add(a, uint32(t+aQ+4)))
	aR = K + 1
	if 1114110 < K {
		goto J
	}
	if F < az {
		t = t + 8
		E = aR
		F = F + 1
		Q = R
		aB = J
		goto x
	}
J:
	if K < 1114111 {
		aS = aR
		goto f
	}
	a5 = base.I32_trunc_sat_f64_u(R)
	a6 = J
K:
	P = a6 - aA
	a7 = P << 3
	if a7 == 0 {
		goto L
	}
	a8 = s + a5
	a9 = 3
	base.MemoryCopy(m, a8+l0<<(uint(a9)%32), a8+az<<(uint(a9)%32), a7)
L:
	*(*int32)(unsafe.Add(a, _consts[122])) = P + l0
	m.G0 = d + 16
	return P
n:
	ab = Z
	goto o
p:
	ah = af
	goto q
r:
	A = 2147483647
	goto s
d:
	at = B + p
	au = 2147483647
	if uint32(at) < uint32(au) {
		goto M
	}
	av = au
N:
	aw = o + av
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aw))) = am
	r = f + 1
	goto e
v:
	ar = ap
	goto w
M:
	av = at
	goto N
f:
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[122]))
	aT = (bG + 1) << 3
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	if aT <= L {
		goto O
	}
	if L != 0 {
		goto P
	}
	n = float64(4096)
Q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto i
	}
	aU = base.I32_trunc_sat_f64_s(n)
R:
	c = aU
S:
	if c < aT {
		c = c << 1
		goto S
	}
	if uint32(c) < 8193 {
		goto T
	}
	bI = Fn3718(m, c, 0)
	a = m.M
	k = bI
b:
	aW = 2147483647
	if uint32(k) < uint32(aW) {
		goto U
	}
	O = aW
V:
	bc = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto j
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[122]))
	aX = bR << 3
	if aX == bQ {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aY+O, aY+base.I32_trunc_sat_f64_u(bc), aX)
j:
	*(*int64)(unsafe.Add(a, _consts[125])) = 195
	bS = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(O)
	*(*int32)(unsafe.Add(a, _consts[123])) = c
O:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[122]))
	b0 = *(*float64)(unsafe.Add(a, _consts[124]))
	aZ = base.I32_trunc_sat_f64_u(b0)
	a0 = bU<<3 + aZ
	a1 = 2147483647
	if uint32(a0) < uint32(a1) {
		goto W
	}
	a2 = a1
X:
	a3 = s + a2
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(a3))) = aS
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[122]))
	a4 = bW + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = a4
	a5 = aZ
	a6 = a4
	goto K
g:
	bp = Fn3705(m, l)
	a = m.M
	aF = bp
	goto C
A:
	l = base.F64_convert_i32_s(G)
	goto B
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[111]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[8]))))
	H = aG * 12
	g = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	br = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	if uint32(br) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9]))) = g + u
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[11]))
	bu = 254
	*(*uint8)(unsafe.Add(a, uint32(bt+int32(uint32(g)>>4)))) = uint8(bu)
	if u == bs {
		j = g
		goto a
	}
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bw+g, bv, u)
	j = g
	goto a
Y:
	bx = Fn3718(m, u, 0)
	a = m.M
	j = bx
	goto a
F:
	I = j
	goto G
H:
	aN = aL
	goto I
i:
	bH = Fn3705(m, n)
	a = m.M
	aU = bH
	goto R
P:
	n = base.F64_convert_i32_s(L)
	goto Q
T:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[111]))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[8]))))
	N = aV * 12
	h = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[10])))
	if uint32(bJ) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9]))) = h + v
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[11]))
	bM = 254
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(h)>>4)))) = uint8(bM)
	if v == bK {
		k = h
		goto b
	}
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bO+h, bN, v)
	k = h
	goto b
Z:
	bP = Fn3718(m, v, 0)
	a = m.M
	k = bP
	goto b
U:
	O = k
	goto V
W:
	a2 = a0
	goto X
}
func Fn2076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, f, g, l, n, o, p, q, r, c, h, i, s, t, u, v int64
	var w, b, x, y, z, A, d, j, k, B int32
	e = 0
	w = m.G0
	b = w - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	f = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	Fn1770(m, b+192, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if y == 6 {
		goto b
	}
	Fn3716(m, 42, 51720)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 2
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = j
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))) = 4506417125916672
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	k = 1049216
	Fn3790(m, k, A, b+80)
	a = m.M
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn3790(m, k, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[150]))) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	h = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn3661(m, l0, b+48, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = b + 208
	return
}
func Fn2080(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, e, f, i, q, r, s, t, u, v, w int32
	var x, g, y, j, k, z, c, h, l, d float64
	var A, n, B, C, o, D, E, F, G int64
	p = m.G0
	b = p - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto b
	}
	if e < 6 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(x) == 0) != 0 {
		goto b
	}
	g = float64(0)
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f&-129 == 67 {
		d = g
		goto c
	}
	if f < 6 {
		d = g
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(y) == 0) != 0 {
		d = g
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	i = base.I32_wrap_i64(n)
	if i == 7 {
		goto e
	}
	if i != 33 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn1828(m, b+64, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(o+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+64))
	k = float64(0)
	c = base.F64_convert_i32_u(base.F64_gt(j, k) | base.F64_lt(j, k) ^ 1)
a:
	h = float64(0)
	if base.F64_gt(c, h)|base.F64_lt(c, h) != 0 {
		goto h
	}
	l = float64(1)
i:
	d = l
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 80
	return
b:
	Fn3716(m, 42, 51352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*float64)(unsafe.Add(a, uint32(b)+48))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(z))+4)))
	c = base.F64_convert_i32_u(v & 1)
	goto a
f:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn1778(m, b+48, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if t != 7 {
		c = float64(0)
		goto a
	}
	goto e
d:
	return
g:
	if base.B2i32(o == 0) != 0 {
		c = base.F64_convert_i32_u(int32(1))
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	r = Fn3702(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(r == 0))
	goto a
h:
	l = h
	goto i
}
func Fn2121(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aw, u, k, J, b, K, L, N, c, v, O, l, w, P, d, e int32
	var x, n, f, Q, R, ax, g, i, ay, az, aA, y, aB, S, z, o int32
	var aC, aD, T, aE, aF, aG, aH, U, V, A, p, aI, aJ, aK, W, aL int32
	var h, j, aM, aN, aO, B, aP, X, C, q, aQ, aR, Y, aS, aT, aU int32
	var aV, r, Z, aa, ab, ac, ad int32
	var aW float64
	var aX, aY, ae, D, aZ, a0, af, ag, E, ah, F, ai, aj, s, ak, al int64
	var am, a1, a2, a3, an, G, a4, a5, ao, ap, H, aq, I, ar, as, t int64
	var at, au, av, a6 int64
	_, _, _, _, _, _ = az, aE, aH, aN, aS, aV
	aw = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = base.I32_trunc_sat_f64_u(aW)
	J = u + k
	b = *(*int32)(unsafe.Add(a, uint32(J)))
	if b < 1 {
		d = b
		e = aw
		goto a
	}
	K = 2147483647
	if uint32(k) < uint32(K) {
		goto k
	}
	L = K
l:
	N = L + u
	c = 0
m:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(N+4+c))))
	if uint32(v+-9) < 5 {
		goto b
	}
	if v == 32 {
		goto b
	}
	if v == 160 {
		goto b
	}
	if c < b {
		goto n
	}
	d = b
	e = c
a:
	if e != 0 {
		x = d
		n = e
		goto d
	}
	if d == b {
		ad = k
		goto e
	}
	x = d
	n = e
d:
	f = x - n
	Q = f + 6
	if uint32(Q) < 8193 {
		goto o
	}
	R = 195
	ax = m.G0
	g = ax - 32
	m.G0 = g
	i = Q
f:
	ay = *(*int32)(unsafe.Add(a, _consts[86]))
	if ay != 0 {
		goto p
	}
	Fn3720(m)
	a = m.M
	goto f
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(ad)
	return
k:
	L = k
	goto l
n:
	l = b
q:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(N+3+l))))
	if uint32(w+-9) < 5 {
		goto g
	}
	if w == 160 {
		goto g
	}
	if w != 32 {
		d = l
		e = c
		goto a
	}
g:
	P = l + -1
	if c < P {
		l = P
		goto q
	}
	d = c
	e = c
	goto a
r:
	x = b
	n = b
	goto d
b:
	O = c + 1
	if b != O {
		c = O
		goto m
	}
	goto r
c:
	Z = u + r
	if f == 0 {
		goto s
	}
	aa = 4
	base.MemoryCopy(m, Z+aa, J+n+aa, f)
s:
	ab = 0
	if ab < f {
		goto t
	}
	ac = ab
u:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ac
	ad = r
	goto e
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[111]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[8]))))
	A = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if uint32(aI) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = p + V
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
	r = p
	goto c
w:
	r = T
	goto c
x:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a1 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aG = *(*int32)(unsafe.Add(a, _consts[113]))
	aH = Fn3690(m, aG, 33562026, g)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = g + 32
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = o + S
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(o)>>4)))) = uint8(R)
	T = o
	goto h
p:
	az = 0
	aX = *(*int64)(unsafe.Add(a, _consts[114]))
	aY = *(*int64)(unsafe.Add(a, _consts[115]))
	ae = aX + aY
	D = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	aZ = *(*int64)(unsafe.Add(a, _consts[117]))
	if aZ < 51 {
		F = D
		goto z
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[118]))
	af = a0 << 1
	ag = 134217728
	if af < ag {
		goto A
	}
	E = ag
B:
	if D < E {
		goto C
	}
	ah = D
D:
	F = ah
z:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aj) < uint64(ai) {
		goto E
	}
	s = 0
F:
	ak = 1048576
	if uint64(ak) < uint64(s) {
		goto G
	}
	al = ak
H:
	if uint64(s) < uint64(F) {
		goto I
	}
	am = F
J:
	if ae < am {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, ae)
	a = m.M
K:
	if uint32(i) < 8193 {
		goto L
	}
	aA = Fn3740(m, i, R)
	a = m.M
	T = aA
	goto h
A:
	E = af
	goto B
C:
	ah = E
	goto D
E:
	s = int64(uint64(ai-aj) >> 2)
	goto F
G:
	al = s
	goto H
I:
	am = al
	goto J
L:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[111]))))
	aB = Fn3738(m, y)
	a = m.M
	if aB == 0 {
		goto x
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	z = y * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aC) <= uint32(o) {
		i = S
		goto f
	}
	goto y
v:
	W = 195
	aL = m.G0
	h = aL - 32
	m.G0 = h
	j = V
i:
	aM = *(*int32)(unsafe.Add(a, _consts[86]))
	if aM != 0 {
		goto M
	}
	Fn3720(m)
	a = m.M
	goto i
N:
	r = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	a6 = *(*int64)(unsafe.Add(a, _consts[112]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a6) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[113]))
	aV = Fn3690(m, aU, 33562026, h)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9]))) = q + X
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(q)>>4)))) = uint8(W)
	Y = q
	goto j
M:
	aN = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[114]))
	a3 = *(*int64)(unsafe.Add(a, _consts[115]))
	an = a2 + a3
	G = int64(*(*uint32)(unsafe.Add(a, _consts[116])))
	a4 = *(*int64)(unsafe.Add(a, _consts[117]))
	if a4 < 51 {
		I = G
		goto Q
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[118]))
	ao = a5 << 1
	ap = 134217728
	if ao < ap {
		goto R
	}
	H = ap
S:
	if G < H {
		goto T
	}
	aq = G
U:
	I = aq
Q:
	ar = 134217728
	as = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(as) < uint64(ar) {
		goto V
	}
	t = 0
W:
	at = 1048576
	if uint64(at) < uint64(t) {
		goto X
	}
	au = at
Y:
	if uint64(t) < uint64(I) {
		goto Z
	}
	av = I
aa:
	if an < av {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[114])) = 0
	Fn3739(m, an)
	a = m.M
ab:
	if uint32(j) < 8193 {
		goto ac
	}
	aO = Fn3740(m, j, W)
	a = m.M
	Y = aO
	goto j
R:
	H = ao
	goto S
T:
	aq = H
	goto U
V:
	t = int64(uint64(ar-as) >> 2)
	goto W
X:
	au = t
	goto Y
Z:
	av = au
	goto aa
ac:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[111]))))
	aP = Fn3738(m, B)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[8]))))
	C = B * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if uint32(aQ) <= uint32(q) {
		j = X
		goto i
	}
	goto P
t:
	ac = f
	goto u
}
func Fn2131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, g, q, r int32
	var s, c float64
	var t, u, h, v, w, x, y, z, i, A, B, C, D, E int64
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 12 {
		goto c
	}
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	n = Fn2112(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	f = Fn2113(m, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f != -1 {
		goto e
	}
d:
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 144
	return
c:
	Fn3716(m, 42, 52272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if g != 0 {
		goto f
	}
	c = float64(0)
	goto b
a:
	return
f:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(g + -1)
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn2132(m, b+128, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, c, d, k, l, e, n, o, p, q, r, s int32
	var t, u int32
	var v float64
	var w, x, f, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N int64
	g = m.G0
	b = g - 160
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 12 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i != 12 {
		goto d
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(v))+8))
	if d == j {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	k = Fn2112(m, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(k)
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	e = Fn2113(m, b+112, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if e == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c+d+e<<2)))
	if o != 0 {
		goto e
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 12 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn1602(m, b+144, b+64, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
e:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn2135(m, l0, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	m.G0 = b + 160
	return
f:
	Fn3716(m, 42, 26840)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn3716(m, 42, 25320)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3716(m, 42, 57912)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn2179(m *base.Module, l0 int32) int32 {
	a := m.M
	var al, b, am, s, t, an, C, D, E, F, G, o, H, u, p, h int32
	var ao, ap, I, aq, ar, as, J, v, at, K, c, au, L, q, w, e int32
	var av, aw, ax, ay, az, aA, aB, i, N, x, aC, aD, O, P, aE, aF int32
	var aG, Q, R, S, T, aH, aI, U, j, f, V, aJ, aK, W, y, aL int32
	var X, d, aM, Y, r, z, g, aN, aO, aP, aQ, aR, aS, aT, k, Z int32
	var A, aU, aV, aa, ab, aW, aX, aY, aZ, ac, ad, ae, af, a0, a1, ag int32
	var B int32
	var a2, a3, l, ah, a4, n, ai, a5 float64
	var aj, ak int64
	_, _, _, _, _, _, _, _, _, _ = am, an, ar, aE, aF, aH, aJ, aW, aX, a0
	al = m.G0
	b = al - 16
	m.G0 = b
	a2 = *(*float64)(unsafe.Add(a, _consts[151]))
	if base.F64_ne(a2, float64(0)) != 0 {
		goto i
	}
	Fn1626(m, b)
	a = m.M
i:
	am = 0
	s = *(*int32)(unsafe.Add(a, _consts[122]))
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	if t < 1 {
		B = s
		goto d
	}
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*float64)(unsafe.Add(a, _consts[151]))
	D = base.I32_trunc_sat_f64_u(a3)
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto j
	}
	F = E
k:
	G = C + F
	o = s
	H = t
	u = G + t<<2
	p = G
	h = -1
l:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if int32(uint32(l0)>>(uint(ao)%32))&1 == 0 {
		goto m
	}
	if h == -1 {
		goto n
	}
	j = o
	f = h
a:
	V = H + -1
	if V != 0 {
		o = j
		H = V
		u = u + 1
		p = p + 4
		h = f
		goto l
	}
	if f == -1 {
		B = j
		goto d
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[122]))
	W = (aK + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[123]))
	if W <= y {
		goto o
	}
	if y != 0 {
		goto p
	}
	n = float64(4096)
q:
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto e
	}
	X = base.I32_trunc_sat_f64_s(n)
r:
	d = X
s:
	if d < W {
		d = d << 1
		goto s
	}
	if uint32(d) < 8193 {
		goto t
	}
	aM = Fn3718(m, d, 0)
	a = m.M
	k = aM
b:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto u
	}
	A = Z
v:
	ai = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(ai, float64(0)) != 0 {
		goto f
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[122]))
	aa = aV << 3
	if aa == aU {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ab+A, ab+base.I32_trunc_sat_f64_u(ai), aa)
f:
	*(*int64)(unsafe.Add(a, _consts[125])) = 195
	aW = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[123])) = d
o:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, _consts[122]))
	a5 = *(*float64)(unsafe.Add(a, _consts[124]))
	ac = aZ<<3 + base.I32_trunc_sat_f64_u(a5)
	ad = 2147483647
	if uint32(ac) < uint32(ad) {
		goto w
	}
	ae = ad
x:
	af = aY + ae
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 1114111
	*(*int32)(unsafe.Add(a, uint32(af))) = f
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[122]))
	ag = a1 + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = ag
	B = ag
d:
	m.G0 = b + 16
	return B - s
j:
	F = D
	goto k
m:
	I = -1
	if h == I {
		j = o
		f = I
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(p)))
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[122]))
	J = (as + 1) << 3
	v = *(*int32)(unsafe.Add(a, _consts[123]))
	if J <= v {
		goto y
	}
	if v != 0 {
		goto z
	}
	l = float64(4096)
A:
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(l)
B:
	c = K
C:
	if c < J {
		c = c << 1
		goto C
	}
	if uint32(c) < 8193 {
		goto D
	}
	au = Fn3718(m, c, 0)
	a = m.M
	i = au
c:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto E
	}
	x = N
F:
	ah = *(*float64)(unsafe.Add(a, _consts[124]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto h
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[122]))
	O = aD << 3
	if O == aC {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+x, P+base.I32_trunc_sat_f64_u(ah), O)
h:
	*(*int64)(unsafe.Add(a, _consts[125])) = 195
	aE = 0
	*(*float64)(unsafe.Add(a, _consts[124])) = base.F64_convert_i32_u(x)
	*(*int32)(unsafe.Add(a, _consts[123])) = c
y:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[122]))
	a4 = *(*float64)(unsafe.Add(a, _consts[124]))
	Q = aG<<3 + base.I32_trunc_sat_f64_u(a4)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto G
	}
	S = R
H:
	T = C + S
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = aq + -1
	*(*int32)(unsafe.Add(a, uint32(T))) = h
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[122]))
	U = aI + 1
	*(*int32)(unsafe.Add(a, _consts[122])) = U
	j = U
	f = -1
	goto a
n:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	j = o
	f = ap
	goto a
g:
	at = Fn3705(m, l)
	a = m.M
	K = at
	goto B
z:
	l = base.F64_convert_i32_s(v)
	goto A
D:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[111]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[8]))))
	w = L * 12
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	if uint32(av) <= uint32(e) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9]))) = e + q
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[11]))
	ay = 254
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(e)>>4)))) = uint8(ay)
	if q == aw {
		i = e
		goto c
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aA+e, az, q)
	i = e
	goto c
I:
	aB = Fn3718(m, q, 0)
	a = m.M
	i = aB
	goto c
E:
	x = i
	goto F
G:
	S = Q
	goto H
e:
	aL = Fn3705(m, n)
	a = m.M
	X = aL
	goto r
p:
	n = base.F64_convert_i32_s(y)
	goto q
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[111]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[8]))))
	z = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aN) <= uint32(g) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = g + r
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	aQ = 254
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(g)>>4)))) = uint8(aQ)
	if r == aO {
		k = g
		goto b
	}
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aS+g, aR, r)
	k = g
	goto b
J:
	aT = Fn3718(m, r, 0)
	a = m.M
	k = aT
	goto b
u:
	A = k
	goto v
w:
	ae = ac
	goto x
}
func Fn2183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, f, g, v, w, x, h, i, j, y, z, k, A, B, C int32
	var l, n, o, D, E, p, F, q, G, r, H, s, I, J, K, L int32
	var c, U, N, O, P, Q, d, e, R, S int32
	var b float64
	var T int64
	if l3 < 1 {
		goto b
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	f = u + l1
	g = t
	v = t
c:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[153]))
	h = w
	i = x
	j = f + 2 + x
	y = w
d:
	z = 1
	k = i + z
	A = int32(*(*int8)(unsafe.Add(a, uint32(f+i))))
	B = int32(int64(A&127<<(uint(h)%32)) | int64(y))
	if A < 0 {
		h = h + 7
		i = k
		j = j + z
		y = B
		goto d
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = k
	l = k
	n = C
	o = j
	D = C
e:
	E = 1
	p = l + E
	F = int32(*(*int8)(unsafe.Add(a, uint32(f+l))))
	q = int32(int64(F&127<<(uint(n)%32)) | int64(D))
	if F < 0 {
		l = p
		n = n + 7
		o = o + E
		D = q
		goto e
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = p
	r = o
	H = p
	s = G
	I = G
f:
	J = 1
	K = H + J
	L = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	c = int32(int64(L&127<<(uint(s)%32)) | int64(I))
	if L < 0 {
		r = r + J
		H = K
		s = s + 7
		I = c
		goto f
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = K
	if c&1 == U {
		goto g
	}
	N = 1
	b = base.F64_neg(base.F64_convert_i32_s((c + N) >> (uint(N) % 32)))
h:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto a
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto a
	}
	Q = base.I32_trunc_sat_f64_s(b)
i:
	d = u + l2 + g<<4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = Q
	e = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q&e + e
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q >> (uint(e) % 32)
	R = B + v
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	S = g + e
	if S != l3 {
		g = S
		v = R
		goto c
	}
b:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	return
g:
	b = base.F64_convert_i32_s(c >> 1)
	goto h
a:
	if base.F64_lt(b, float64(0)) != 0 {
		goto j
	}
	O = 2147483647
k:
	if base.F64_ne(b, b) != 0 {
		goto l
	}
	P = O
m:
	Q = P
	goto i
j:
	O = -2147483648
	goto k
l:
	P = 0
	goto m
}
func Fn2239(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, d, n, e, f, o, p, g, q, h, r, s int32
	var t, c float64
	var u, v, i, w, x, y, z, A, j, B, C, D, E, F int64
	k = m.G0
	b = k - 160
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l != 30 {
		goto c
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 11
	d = base.I32_trunc_sat_f64_u(t)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	n = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+d)+8))
	if f == n {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	o = Fn2112(m, b+96)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(o)
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	g = Fn2113(m, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if g != -1 {
		goto e
	}
d:
	c = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 160
	return
c:
	Fn3716(m, 42, 59176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = *(*int32)(unsafe.Add(a, uint32(e+f+g<<2)))
	if h != 0 {
		goto f
	}
	c = float64(0)
	goto b
a:
	return
f:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(h + -1)
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn2132(m, b+128, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn2248(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var e float64
	var c, s, t, f, d, g, h, i, j, u, v int64
	k = m.G0
	a = k - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+240)) < 131073 {
		goto c
	}
	Fn1438(m, a+240)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	e = *(*float64)(unsafe.Add(b, uint32(l1)))
	o = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	switch o {
	case 0:
		goto e
	default:
	case 7:
		goto f
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	Fn1920(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
b:
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4690647308537167872
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = h
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	j = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	Fn1529(m, a+224, a+112, a+96, a+80, a+64)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	Fn3714(m, a+48)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto b
	}
	goto d
f:
	if base.I32_trunc_sat_f64_u(e) != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, c, p, q int32
	var f, r, s, t, u, v, w, x, y int64
	var e, z, g, h, d, i, j, k float64
	l = m.G0
	b = l - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+96)) < 131073 {
		goto a
	}
	Fn1438(m, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
a:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(f)
	if c != 33 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn1907(m, b+80, b+48)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	p = Fn3808(m, b+32, 26712, 6)
	a = m.M
	e = base.F64_convert_i32_s(p)
d:
	if base.F64_eq(e, float64(0)) != 0 {
		d = e
		goto e
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto f
	}
	g = float64(0)
g:
	if f&4294967295 == 7 {
		goto h
	}
	h = float64(1)
i:
	d = h
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	i = float64(0)
	if base.F64_gt(d, i)|base.F64_lt(d, i) != 0 {
		goto j
	}
	if c != 33 {
		goto k
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	Fn1907(m, b+64, b+16)
	a = m.M
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	q = Fn3808(m, b, 416280, 8)
	a = m.M
	k = base.F64_convert_i32_s(q)
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
j:
	m.G0 = b + 2144
	return
b:
	return
c:
	e = base.F64_convert_i32_u(base.B2i32(2 < uint32(c&-5)) & base.B2i32(c&-129 != 67))
	goto d
f:
	g = float64(1)
	goto g
h:
	h = g
	goto i
k:
	if c == 6 {
		goto m
	}
	j = float64(0)
n:
	k = j
	goto l
m:
	j = float64(1)
	goto n
}
func Fn2289(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o int32
	var d, c, e, p, q, r, s, f, g, t, u, v, w, x, y, z int64
	var A int64
	var B, C float64
	h = m.G0
	a = h - 2272
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+224)) < 131073 {
		goto b
	}
	Fn1438(m, a+224)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	e = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	Fn2478(m, a+208, a+112, a+96, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	Fn2382(m, a+192, a+64)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = g
	t = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn2481(m, a+176, a+48, a+32)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if v != 1 {
		goto c
	}
	w = *(*int64)(unsafe.Add(b, uint32(a)+184))
	if w != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 1
	B = *(*float64)(unsafe.Add(b, uint32(a)+192))
	C = *(*float64)(unsafe.Add(b, uint32(a)+176))
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_add(B, C)
d:
	m.G0 = a + 2272
	return
a:
	return
c:
	x = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn1985(m, l0, a+16, a)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2347(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q int32
	var r, s, d, c, e, f, g, h, t, u, v, w int64
	var x float64
	i = m.G0
	a = i - 2256
	m.G0 = a
	if 33030144 <= uint32(a+208) {
		goto b
	}
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(j-(a+208)) < 131073 {
		goto b
	}
	Fn1438(m, a+208)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	r = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	Fn2295(m, a+192, a+96)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(b, uint32(a)+200))
	if n != 7 {
		goto c
	}
	x = *(*float64)(unsafe.Add(b, uint32(a)+192))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto c
	}
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	f = 4690126552342462464
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = f
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	h = 4679806811082063872
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn1526(m, a+176, a+64, a+48, a+32, a+16)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = u
	Fn3714(m, a)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	v = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = w
	Fn2346(m, l0, a+80)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	m.G0 = a + 2256
	return
}
func Fn2376(m *base.Module) {
	a := m.M
	var u, b, g, h, f, c, v, w, x, y, d, z, i, A, j, B int32
	var C, D, k, E, F, G, l, n, H, o, I, p, q, J, r, K int32
	var L, N, O int32
	var e, s, P, Q, R, t, S, T, U int64
	_, _, _ = D, L, N
	u = m.G0
	b = u - 64
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[8]))))
	f = g * 12
	c = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if uint32(v) <= uint32(c) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = c + h
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(c)>>4)))) = uint8(x)
	d = c
c:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z+d))) = 0
	i = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = A + d + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(B+d)+4)) = 1
	C = Fn3796(m, 458600)
	a = m.M
	D = 8
	e = 72
	*(*int64)(unsafe.Add(a, _consts[154])) = e
	k = 0
	*(*float64)(unsafe.Add(a, _consts[155])) = base.F64_convert_i32_u(C)
	E = Fn3796(m, 458824)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[156])) = e
	*(*float64)(unsafe.Add(a, _consts[157])) = base.F64_convert_i32_u(E)
	F = Fn3796(m, 458952)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[158])) = e
	*(*float64)(unsafe.Add(a, _consts[159])) = base.F64_convert_i32_u(F)
	G = Fn3796(m, 459984)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[160])) = e
	*(*float64)(unsafe.Add(a, _consts[161])) = base.F64_convert_i32_u(G)
	l = *(*int32)(unsafe.Add(a, _consts[162]))
	n = Fn3696(m, k, 6)
	a = m.M
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + H
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(o))) = l + 129
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(n)
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Fn2341(m, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[163])) = Q
	p = 0
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[164])) = R
	q = Fn3696(m, p, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	r = q + J
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(r))) = l + 134
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(q)
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn2341(m, b+32, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 8
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, _consts[165])) = T
	N = 0
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, _consts[166])) = U
	O = Fn3796(m, 460624)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[167])) = 72
	*(*int64)(unsafe.Add(a, _consts[168])) = 1
	*(*int64)(unsafe.Add(a, _consts[169])) = -4548894558632542208
	*(*int64)(unsafe.Add(a, _consts[170])) = 195
	*(*int64)(unsafe.Add(a, _consts[171])) = 4691658034601000960
	*(*float64)(unsafe.Add(a, _consts[172])) = base.F64_convert_i32_u(O)
	m.G0 = b + 64
	return
b:
	y = Fn3718(m, h, 37)
	a = m.M
	d = y
	goto c
a:
	return
}
func Fn2421(m *base.Module) {
	a := m.M
	var s, b, h, i, g, e, t, u, v, w, f, x, j, y, k, z int32
	var l, A, B, n, C int32
	var c, D, E, o, p, q, d, r, F, G int64
	_, _ = A, B
	s = m.G0
	b = s - 128
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(t) <= uint32(e) {
		w = Fn3718(m, i, 37)
		a = m.M
		f = w
	} else {
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = e + i
		u = *(*int32)(unsafe.Add(a, _consts[11]))
		v = 37
		*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(e)>>4)))) = uint8(v)
		f = e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(x+f))) = 0
	j = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	k = y + f + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(j)
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(z+f)+4)) = 1
	l = 2
	Fn1522(m, b+112, l)
	a = m.M
	A = 8
	c = 6
	*(*int64)(unsafe.Add(a, _consts[173])) = c
	B = 0
	*(*int64)(unsafe.Add(a, _consts[174])) = 4679894222256472064
	*(*int64)(unsafe.Add(a, _consts[175])) = c
	*(*int64)(unsafe.Add(a, _consts[176])) = 4679895871523913728
	*(*int64)(unsafe.Add(a, _consts[177])) = c
	*(*int64)(unsafe.Add(a, _consts[178])) = 4679893122744844288
	*(*int64)(unsafe.Add(a, _consts[179])) = c
	*(*int64)(unsafe.Add(a, _consts[180])) = 4679896971035541504
	*(*int64)(unsafe.Add(a, _consts[181])) = c
	*(*int64)(unsafe.Add(a, _consts[182])) = 4680194388930854912
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, _consts[183])) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, _consts[184])) = E
	n = b + 96
	Fn1522(m, n, l)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, _consts[185])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, _consts[186])) = p
	q = 4679811758884388864
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn1531(m, n, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		return
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, _consts[187])) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, _consts[188])) = G
	m.G0 = b + 128
	return
}
func Fn2447(m *base.Module) {
	a := m.M
	var f, b, u, v, g, w, x, h, i, y, j, z, c, A, B, k int32
	var C, D, l, n, E, F, d, G, H, o, I, J, p, q, K, L int32
	var e, N, O, r, P, Q, s, t, R int32
	var S, T, U, V int64
	_, _, _, _, _, _, _, _ = x, D, J, Q, S, T, U, V
	f = *(*int32)(unsafe.Add(a, _consts[189]))
	if f == 0 {
	} else {
		b = f
		for {
			u = *(*int32)(unsafe.Add(a, uint32(b)+20))
			v = *(*int32)(unsafe.Add(a, uint32(b)+24))
			if u == v {
			} else {
				g = 0
				w = *(*int32)(unsafe.Add(a, uint32(b)+32))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, g, g)
				a = m.M
			}
			h = *(*int32)(unsafe.Add(a, uint32(b)+4))
			i = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if h == i {
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(b)+36))
				S = m.T0[y].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(h-i), 1)
				a = m.M
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)+52))
			if j != 0 {
				b = j
				continue
			}
			break
			break
		}
	}
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[190]))
	if c == z {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+20))
		B = *(*int32)(unsafe.Add(a, uint32(c)+24))
		if A == B {
		} else {
			k = 0
			C = *(*int32)(unsafe.Add(a, uint32(c)+32))
			D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, c, k, k)
			a = m.M
		}
		l = *(*int32)(unsafe.Add(a, uint32(c)+4))
		n = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if l == n {
		} else {
			E = *(*int32)(unsafe.Add(a, uint32(c)+36))
			T = m.T0[E].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(l-n), 1)
			a = m.M
		}
	}
	F = 0
	d = *(*int32)(unsafe.Add(a, _consts[190]))
	if d == F {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(d)+20))
		H = *(*int32)(unsafe.Add(a, uint32(d)+24))
		if G == H {
		} else {
			o = 0
			I = *(*int32)(unsafe.Add(a, uint32(d)+32))
			J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, d, o, o)
			a = m.M
		}
		p = *(*int32)(unsafe.Add(a, uint32(d)+4))
		q = *(*int32)(unsafe.Add(a, uint32(d)+8))
		if p == q {
		} else {
			K = *(*int32)(unsafe.Add(a, uint32(d)+36))
			U = m.T0[K].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(p-q), 1)
			a = m.M
		}
	}
	L = 0
	e = *(*int32)(unsafe.Add(a, _consts[191]))
	if e == L {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(e)+20))
		O = *(*int32)(unsafe.Add(a, uint32(e)+24))
		if N == O {
		} else {
			r = 0
			P = *(*int32)(unsafe.Add(a, uint32(e)+32))
			Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, e, r, r)
			a = m.M
		}
		s = *(*int32)(unsafe.Add(a, uint32(e)+4))
		t = *(*int32)(unsafe.Add(a, uint32(e)+8))
		if s == t {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(e)+36))
			V = m.T0[R].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(s-t), 1)
			a = m.M
		}
	}
	return
}
func Fn2479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, b, B, C, j, D, f, k, l, E, n, F, g, o, p, G int32
	var H int32
	var c, d float64
	var q, r, s, t, u, h, v, w, x, y, z, i, e, I, J, K int64
	var L int64
	A = m.G0
	b = A - 80
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 33 {
		goto h
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto a
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto i
	}
	s = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(s) {
		goto j
	}
	t = s
k:
	h = t
c:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	w = v + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto l
	}
	x = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(x) {
		goto m
	}
	y = x
n:
	i = y
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn2524(m, l0, b+32, b+16, b, 2, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	m.G0 = b + 80
	return
h:
	Fn3716(m, 42, 0)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto c
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
o:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	l = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
p:
	h = base.I64_extend_i32_u(l) | -2212217395085312
	goto c
j:
	t = 9221120237041090560
	goto k
f:
	C = 0
	j = Fn3696(m, C, 4)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	f = j + D
	u = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(c, float64(0))
	if uint64(u) < 4294967296 {
		goto q
	}
	k = 2
r:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	l = j
	goto p
q:
	k = 1
	goto r
b:
	i = v<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
l:
	if base.F64_ge(d, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
t:
	i = base.I64_extend_i32_u(p) | -2212217395085312
	goto d
m:
	y = 9221120237041090560
	goto n
g:
	E = 0
	n = Fn3696(m, E, 4)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + F
	z = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = z
	*(*int32)(unsafe.Add(a, uint32(g))) = base.F64_lt(d, float64(0))
	if uint64(z) < 4294967296 {
		goto u
	}
	o = 2
v:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	p = n
	goto t
u:
	o = 1
	goto v
e:
	return
}
func Fn2480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, u, v, w, x, c, y, z, A, B, C, D int64
	var E float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Fn2479(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	n = m.G0
	d = n - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	p = Fn3690(m, o, 33561868, d)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(E)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 2657 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[192])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, g, h, i, d, e, j, k, l, c, n, o int32
	var p, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	var L float64
	_ = o
	f = m.G0
	b = f - 176
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 6 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn2517(m, l0, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	l = m.G0
	c = l - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561850
	n = *(*int32)(unsafe.Add(a, _consts[113]))
	o = Fn3690(m, n, 33561868, c)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(L)
	e = *(*int32)(unsafe.Add(a, uint32(i+d)))
	if 2657 <= uint32(e) {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[192])))
	m.T0[j].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(d)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn3262(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 272
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn1068(m, l0, f, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 272
	return
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, c, o, p int32
	var q, r, s, t, u, v, w, x, y, z, d, A, B, C, D, E int64
	var F, G, H int64
	var I float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn3654(m, l0, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
c:
	m.G0 = b + 176
	return
d:
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561850
	o = *(*int32)(unsafe.Add(a, _consts[113]))
	p = Fn3690(m, o, 33561868, c)
	a = m.M
	Fn2100(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 2657 <= uint32(f) {
		goto d
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[192])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|12884901888, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn3663(m *base.Module) {
	a := m.M
	var aJ, b, g, p, ac, d, ad, aK, aL, aM, ae, aN, E, af, aO, F int32
	var c, q, h, r, i, ag, ah, G, H, e, aP, s, t, I, aQ, aR int32
	var ai, u, aj, ak, aS, al, J, K, L, am, j, aT, N, an, O, aU int32
	var P, aV, ao, aW, aX, v, k, w, l, ap, aq, Q, R, f, aY, x int32
	var y, S, aZ, a0, ar, z, as, at, a1, au, T, U, V, av, n, a2 int32
	var W, aw, a3, ax, A, a4, ay, X, B, az, a5, aA, C, aB, a6, D int32
	var a7, Y, a8, aC, aD, aE, a9, ba, bb, Z, bc, aF, aG, bd, be, aa int32
	var bf, bg, aH, aI int32
	var ab, o int64
	_, _, _, _ = aO, a3, ba, bf
	aJ = m.G0
	b = aJ - 4128
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, g+16, int32(33603600), int32(16368))
	base.MemoryCopy(m, g+540672, int32(34144256), int32(4160))
	p = int32(*(*int16)(unsafe.Add(a, _consts[193])))
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = 28
	d = -1
a:
	if d < 16385 {
		goto m
	}
	base.MemoryCopy(m, g+16384, int32(33619968), int32(524288))
e:
	Fn2522(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto n
	}
	m.G0 = b + 4128
	return
m:
	ad = 33561579
	aK = int32(*(*int8)(unsafe.Add(a, _consts[195])))
	aL = Fn1414(m, 33561786, aK, 4)
	a = m.M
	if aL != 0 {
		goto o
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = 28
	c = aM
p:
	if c == 0 {
		goto q
	}
	q = b + 32
	h = 4095
	r = q
r:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if i == ag {
		ai = h
		u = r
		goto i
	}
	ah = ag - i
	G = Fn1414(m, i, 10, ah)
	a = m.M
	if G != 0 {
		goto s
	}
	H = ah
t:
	if uint32(H) < uint32(h) {
		goto u
	}
	e = h
v:
	if e == 0 {
		goto w
	}
	base.MemoryCopy(m, r, i, e)
w:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = aP + e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s
	t = r + e
	if G != 0 {
		j = t
		goto b
	}
	I = h - e
	if I == 0 {
		j = t
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if s == aQ {
		ai = I
		u = t
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	al = I
	J = t
	K = aR
x:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(K)
	L = J + 1
	if K&255 == 10 {
		j = L
		goto b
	}
	am = al + -1
	if am != 0 {
		h = am
		r = L
		goto r
	}
	j = L
b:
	if q != 0 {
		goto y
	}
	an = 0
z:
	if an == 0 {
		goto A
	}
B:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 20
	O = 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + O
	aU = m.G0
	P = aU - O
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = b
	aV = Fn2460(m, b+32, 33561625, b)
	a = m.M
	m.G0 = P + O
	if aV < 3 {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ao == 0 {
		goto f
	}
	aW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if 33603584 < uint32(aW) {
		goto f
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if 33603584 < uint32(aX) {
		goto C
	}
f:
	v = b + 32
	k = 4095
	w = v
D:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l == ap {
		ar = k
		z = w
		goto j
	}
	aq = ap - l
	Q = Fn1414(m, l, 10, aq)
	a = m.M
	if Q != 0 {
		goto E
	}
	R = aq
F:
	if uint32(R) < uint32(k) {
		goto G
	}
	f = k
H:
	if f == 0 {
		goto I
	}
	base.MemoryCopy(m, w, l, f)
I:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	x = aY + f
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	y = w + f
	if Q != 0 {
		n = y
		goto c
	}
	S = k - f
	if S == 0 {
		n = y
		goto c
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x == aZ {
		ar = S
		z = y
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x + 1
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	au = S
	T = y
	U = a0
J:
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	V = T + 1
	if U&255 == 10 {
		n = V
		goto c
	}
	av = au + -1
	if av != 0 {
		k = av
		w = V
		goto D
	}
	n = V
c:
	if v != 0 {
		goto K
	}
	aw = 0
L:
	if aw != 0 {
		goto B
	}
A:
	a3 = Fn2465(m, c)
	a = m.M
q:
	base.MemoryCopy(m, g+16384, int32(33619968), int32(524288))
	goto e
l:
	if -2 < p {
		goto M
	}
	switch p&255 + -1 {
	case 0:
		ac = 200809
		goto N
	case 1:
		goto O
	default:
	case 3:
		goto P
	case 5, 6:
		goto Q
	case 9:
		goto R
	case 10:
		goto S
	}
M:
	ac = p
N:
	d = ac
	goto a
R:
	d = 0
	goto a
Q:
	d = 1
	goto a
S:
	d = 2147483647
	goto a
P:
	d = 65536
	goto a
O:
	d = 131072
	goto a
C:
	ax = b + 32 + ao
	A = 0
T:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(ax+A))))
	if a4 != 0 {
		A = A + 1
		goto T
	}
	ay = A + 1
	if ay == 0 {
		goto U
	}
	base.MemoryCopy(m, b+32, ax, ay)
U:
	X = b + 32
	B = 0
V:
	az = B + 1
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(X+B))))
	if a5 != 0 {
		B = az
		goto V
	}
	aH = 0
	aA = B + aH
	C = aH
W:
	aB = C + 1
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[196]))))
	if a6 != 0 {
		C = aB
		goto W
	}
	ab = 0
	if az == 1 {
		o = ab
		goto d
	}
	if aB == 1 {
		o = ab
		goto d
	}
	aI = 0
	D = aI
X:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(X+D))))
	Y = 0
Y:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[196]))))
	if a7&255 == a8 {
		goto Z
	}
	aC = Y + 1
	if C+aI == aC {
		goto aa
	}
	Y = aC
	goto Y
o:
	ae = 0
	aN = Fn2423(m, ad)
	a = m.M
	E = Fn2431(m, 33561541, aN)
	a = m.M
	if E < ae {
		F = ae
		goto k
	}
	af = Fn2445(m, E, ad)
	a = m.M
	if af != 0 {
		F = af
		goto k
	}
	aO = Fn1436(m, E)
	a = m.M
	F = 0
k:
	c = F
	goto p
g:
	an = N
	goto z
y:
	aT = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aT)
	N = q
	goto g
i:
	aj = Fn2449(m, c)
	a = m.M
	if -1 < aj {
		al = ai
		J = u
		K = aj
		goto x
	}
	ak = 0
	if u == q {
		N = ak
		goto g
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aS&16 == 0 {
		N = ak
		goto g
	}
	j = u
	goto b
s:
	H = G - i + 1
	goto t
u:
	e = H
	goto v
h:
	aw = W
	goto L
K:
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(a2)
	W = v
	goto h
j:
	as = Fn2449(m, c)
	a = m.M
	if -1 < as {
		au = ar
		T = z
		U = as
		goto J
	}
	at = 0
	if z == v {
		W = at
		goto h
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if a1&16 == 0 {
		W = at
		goto h
	}
	n = z
	goto c
E:
	R = Q - l + 1
	goto F
G:
	f = R
	goto H
ab:
	a9 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+aE))) = uint8(a9)
	ba = Fn2465(m, c)
	a = m.M
	bb = m.G0
	Z = bb - 16
	m.G0 = Z
	bc = *(*int32)(unsafe.Add(a, _consts[197]))
	aF = Fn2427(m, b+32, Z+12, 34165828, bc)
	a = m.M
	aG = -1
	if aF != aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[194])) = 44
	aa = aG
ad:
	m.G0 = Z + 16
	base.MemoryCopy(m, g+16384, int32(33619968), int32(524288))
	if aa < 0 {
		goto e
	}
	bf = Fn1436(m, aa)
	a = m.M
	goto e
d:
	if o&4294967296 == 0 {
		goto ae
	}
	aE = base.I32_wrap_i64(o)
af:
	goto ab
ag:
	o = ab
	goto d
aa:
	aD = D + 1
	if aA != aD {
		D = aD
		goto X
	}
	goto ag
Z:
	o = base.I64_extend_i32_u(D) | 4294967296
	goto d
ae:
	aE = aA
	goto af
ac:
	bd = *(*int32)(unsafe.Add(a, _consts[198]))
	be = Fn2429(m, aF, bd, 67108864)
	a = m.M
	aa = be
	goto ad
n:
	return
}
func Fn3699(m *base.Module, l0 int32) {
	a := m.M
	var N, b, s, O, P, Q, h, t, k, R, d, u, c, v, f, w int32
	var e, l, i, g, S, x, T, U, V, n, o, p, y, q, W, z int32
	var A, j, r, B, C, X, D, E, F, Y, G, Z, H, I, J, K int32
	var aa, ab int32
	var L int64
	_, _, _ = N, O, aa
	if l0 == 0 {
		goto c
	}
	N = 0
	b = *(*int32)(unsafe.Add(a, _consts[199]))
	s = *(*int32)(unsafe.Add(a, _consts[200]))
	if b == s {
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[202]))
	Q = *(*int32)(unsafe.Add(a, _consts[201]))
	H = b
	I = s
	J = P
	K = Q
e:
	*(*int32)(unsafe.Add(a, uint32(K+(I+-1)&(H+J)<<2))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[199]))
	*(*int32)(unsafe.Add(a, _consts[199])) = ab + 1
c:
	return
f:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if b != 0 {
		goto g
	}
	h = 64
h:
	t = h << 2
	k = Fn1432(m, t+16, 4)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(t)<<5 | 4
	d = k + 16
j:
	if d == 0 {
		goto f
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[201]))
	if b == u {
		goto a
	}
	v = b & 3
	f = b + -1
	w = *(*int32)(unsafe.Add(a, _consts[202]))
	if uint32(b) < 4 {
		o = u
		goto k
	}
	e = d
	l = 0
l:
	i = w + l
	g = 2
	S = *(*int32)(unsafe.Add(a, uint32(c+i&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = S
	x = 4
	T = *(*int32)(unsafe.Add(a, uint32(c+(i+1)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+x))) = T
	U = *(*int32)(unsafe.Add(a, uint32(c+(i+g)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = U
	V = *(*int32)(unsafe.Add(a, uint32(c+(i+3)&f<<(uint(g)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = V
	n = l + x
	if b&-4 != n {
		e = e + 16
		l = n
		goto l
	}
	if v == 0 {
		goto a
	}
	o = n
k:
	p = o + w
	y = v
	q = d + o<<2
m:
	W = *(*int32)(unsafe.Add(a, uint32(c+p&f<<2)))
	*(*int32)(unsafe.Add(a, uint32(q))) = W
	z = y + -1
	if z != 0 {
		p = p + 1
		y = z
		q = q + 4
		goto m
	}
a:
	if c == 0 {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	A = int32(1) << (uint(base.I32_wrap_i64(L)) % 32)
	j = c - A
	r = int32(int64(base.I32_wrap_i64(int64(uint64(L)>>5))) + int64(A))
	if 32768 < uint32(r+4) {
		goto n
	}
	B = 32 - base.I32_clz(r+3)
	C = B & 65535 << 2
	X = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[203]))) = j
o:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[200])) = h
	*(*int32)(unsafe.Add(a, _consts[201])) = d
	*(*int32)(unsafe.Add(a, _consts[202])) = G
	Z = *(*int32)(unsafe.Add(a, _consts[199]))
	H = Z
	I = h
	J = G
	K = d
	goto e
g:
	h = b << 1
	goto h
i:
	R = 0
	*(*int32)(unsafe.Add(a, _consts[194])) = 48
	d = R
	goto j
b:
	goto o
n:
	D = 16
	E = 32 - base.I32_clz(int32(uint32(r+65543)>>(uint(D)%32))+-1)
	F = E & 65535 << 2
	Y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[204]))) = j
	goto b
}
func Fn3702(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int64
	var d, e, c float64
	var f, g, h int32
	b = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if b != 1 {
		c = *(*float64)(unsafe.Add(a, uint32(l0)))
		if b&-129 != 67 {
			if b != 4 {
				return base.B2i32(base.I32_trunc_sat_f64_u(c) != 0)
			}
			return base.F64_ne(c, float64(0))
		}
		f = 0
		g = *(*int32)(unsafe.Add(a, _consts[1]))
		h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(c))))
		return base.B2i32(h != f)
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = float64(0)
	return base.F64_gt(d, e) | base.F64_lt(d, e)
}
func Fn3714(m *base.Module, l0 int32) {
	a := m.M
	var v, w, b, x, k, y, z, A, d, l, B, C, n, c, D, o int32
	var e, E, p, f, q, F, g, G, H, r, h, I, i, J, K, s int32
	var L, N, O, P, Q, R, t, S, T, U, u, j, V int32
	var W, X, Y, Z int64
	var aa float64
	_, _, _, _, _, _, _ = v, D, H, K, N, Q, V
	v = 0
	w = m.G0
	b = w - 48
	m.G0 = b
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[205])) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[206])) = X
	Fn3715(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[207]))
	if 1 <= k {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[209])))
	if y != 0 {
		goto b
	}
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[209])) = uint8(z)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn1517(m, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = base.I32_trunc_sat_f64_u(aa)
	l = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if l != 195 {
		goto f
	}
	if d != 0 {
		goto g
	}
f:
	if l != 67 {
		goto b
	}
	if d == 0 {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(C+d)))
	c = *(*int32)(unsafe.Add(a, _consts[113]))
	D = Fn3669(m, 33561840, 9, 1, c)
	a = m.M
	if n == B {
		goto h
	}
	o = n
	e = d + 4
i:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(E+e))))
	if uint32(p) < 128 {
		goto j
	}
	f = 63
k:
	q = f & 255
	F = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if q == F {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+20))
	G = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if g == G {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g + 1
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(f)
l:
	r = o + -1
	if r != 0 {
		o = r
		e = e + 2
		goto i
	}
h:
	h = 10
	I = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if h == I {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i == J {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i + 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(h)
m:
	Fn3688(m)
	a = m.M
	Fn2447(m)
	a = m.M
	Fn2424(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	t = R + d
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t + 4
	T = *(*int32)(unsafe.Add(a, _consts[113]))
	U = m.G0
	u = 16
	j = U - u
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	V = Fn3675(m, T, 33561853, b)
	a = m.M
	m.G0 = j + u
	Fn3688(m)
	a = m.M
	Fn2447(m)
	a = m.M
	Fn2424(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, _consts[208]))
	Fn21(m, O+k*164+-164, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = 1
	L = *(*int32)(unsafe.Add(a, _consts[113]))
	N = Fn3669(m, 33561894, 19, s, L)
	a = m.M
	Fn3688(m)
	a = m.M
	Fn2447(m)
	a = m.M
	Fn2424(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = p
	goto k
c:
	H = Fn3686(m, c, q)
	a = m.M
	goto l
d:
	K = Fn3686(m, c, h)
	a = m.M
	goto m
}
func Fn3723(m *base.Module, l0 int64) int32 {
	a := m.M
	var N, n, O, P, Q, R, d int32
	var S, o, c, p, l, q, r, T, s, t, u, v, w, x, y, z int64
	var A, b, U, e, B, V, f, C, W, g, D, X, h, E, Y, i int64
	var F, Z, j, G, aa, k, H, ab, I, ac, J, K, L int64
	_, _, _ = N, O, P
	N = 0
	n = 1
	S = *(*int64)(unsafe.Add(a, _consts[210]))
	o = S + l0
	c = *(*int64)(unsafe.Add(a, _consts[118]))
	p = 134217728
	if uint64(p) < uint64(c) {
		l = c
	} else {
		l = p
	}
	q = 268435456
	if uint64(l) < uint64(q) {
		r = l
	} else {
		r = q
	}
	if r < o {
		d = n
	} else {
		O = 0
		T = *(*int64)(unsafe.Add(a, _consts[211]))
		s = *(*int64)(unsafe.Add(a, _consts[212]))
		t = *(*int64)(unsafe.Add(a, _consts[213]))
		u = *(*int64)(unsafe.Add(a, _consts[214]))
		v = *(*int64)(unsafe.Add(a, _consts[215]))
		w = *(*int64)(unsafe.Add(a, _consts[216]))
		x = *(*int64)(unsafe.Add(a, _consts[217]))
		y = *(*int64)(unsafe.Add(a, _consts[218]))
		z = *(*int64)(unsafe.Add(a, _consts[219]))
		if uint64(z) < uint64(c) {
			A = z
		} else {
			A = c
		}
		P = 0
		b = *(*int64)(unsafe.Add(a, _consts[220]))
		U = *(*int64)(unsafe.Add(a, _consts[221]))
		if b-U < 8 {
			e = A
		} else {
			e = c
		}
		if uint64(y) < uint64(e) {
			B = y
		} else {
			B = e
		}
		V = *(*int64)(unsafe.Add(a, _consts[222]))
		if b-V < 8 {
			f = B
		} else {
			f = e
		}
		if uint64(x) < uint64(f) {
			C = x
		} else {
			C = f
		}
		W = *(*int64)(unsafe.Add(a, _consts[223]))
		if b-W < 8 {
			g = C
		} else {
			g = f
		}
		if uint64(w) < uint64(g) {
			D = w
		} else {
			D = g
		}
		X = *(*int64)(unsafe.Add(a, _consts[224]))
		if b-X < 8 {
			h = D
		} else {
			h = g
		}
		if uint64(v) < uint64(h) {
			E = v
		} else {
			E = h
		}
		Y = *(*int64)(unsafe.Add(a, _consts[225]))
		if b-Y < 8 {
			i = E
		} else {
			i = h
		}
		if uint64(u) < uint64(i) {
			F = u
		} else {
			F = i
		}
		Z = *(*int64)(unsafe.Add(a, _consts[226]))
		if b-Z < 8 {
			j = F
		} else {
			j = i
		}
		if uint64(t) < uint64(j) {
			G = t
		} else {
			G = j
		}
		aa = *(*int64)(unsafe.Add(a, _consts[227]))
		if b-aa < 8 {
			k = G
		} else {
			k = j
		}
		if uint64(s) < uint64(k) {
			H = s
		} else {
			H = k
		}
		ab = *(*int64)(unsafe.Add(a, _consts[228]))
		if b-ab < 8 {
			I = H
		} else {
			I = k
		}
		ac = *(*int64)(unsafe.Add(a, _consts[117]))
		J = I << (uint(base.I64_extend_i32_u(base.B2i32(25 < ac))) % 64)
		K = 268435456
		if uint64(J) < uint64(K) {
			L = J
		} else {
			L = K
		}
		if L < T {
			d = n
		} else {
			Q = 0
			R = *(*int32)(unsafe.Add(a, _consts[87]))
			if uint32(R) < 1073741825 {
				d = Q
			} else {
				d = base.B2i32(67108864 < o)
			}
		}
	}
	return d
}
func Fn3727(m *base.Module, l0 int32) {
	a := m.M
	var d, h, i, C, D, j, k, p, e, b, E, F, q, r, G, H int32
	var s, t, u, n, I, J, f, v, l, w, x, y, g, c, K int32
	var L, z, N, O, o, A, P, B, Q, R int64
	_ = K
	d = l0 * 12
	if 23 < uint32(l0+-32) {
		e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
		b = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
		if uint32(e) <= uint32(b) {
			g = b
			c = e
		} else {
			E = 0
			F = *(*int32)(unsafe.Add(a, _consts[230]))
			q = int32(uint32(b) >> 13)
			r = F + q*12
			G = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
			if G&8 == E {
				s = q
			} else {
				H = *(*int32)(unsafe.Add(a, uint32(r)+8))
				s = H
			}
			t = 4
			u = int32(uint32(b) >> (uint(t) % 32))
			n = int32(uint32(e) >> (uint(t) % 32))
			if uint32(n) <= uint32(u) {
				g = b
				c = e
			} else {
				I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[231]))))
				J = *(*int32)(unsafe.Add(a, _consts[138]))
				f = u
				for {
					v = int32(uint32(f) >> 1)
					l = J + v&2147483392 + v&224
					O = *(*int64)(unsafe.Add(a, uint32(l)))
					o = -1
					w = f & -64
					x = n - w
					if uint32(x) < 64 {
						A = o<<(uint(base.I64_extend_i32_u(x))%64) ^ o
					} else {
						A = o
					}
					P = *(*int64)(unsafe.Add(a, uint32(I<<3+34152208+int32(uint32(f-s<<9&268434944)>>3)&536870904)))
					B = A & (int64(-1) << (uint(base.I64_extend_i32_u(f)) % 64)) & P
					*(*int64)(unsafe.Add(a, uint32(l))) = O | B
					Q = *(*int64)(unsafe.Add(a, uint32(l)+16))
					*(*int64)(unsafe.Add(a, uint32(l)+16)) = Q | B
					y = w + 64
					if uint32(y) < uint32(n) {
						f = y
						continue
					}
					break
					break
				}
				g = b
				c = e
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229])))
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
		if uint32(i) <= uint32(h) {
			g = h
			c = i
		} else {
			C = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[8]))))
			D = *(*int32)(unsafe.Add(a, _consts[138]))
			j = h
			for {
				k = D + int32(uint32(j)>>5)&134217696
				L = *(*int64)(unsafe.Add(a, uint32(k)))
				z = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(j)>>4))) % 64)
				*(*int64)(unsafe.Add(a, uint32(k))) = L | z
				N = *(*int64)(unsafe.Add(a, uint32(k)+16))
				*(*int64)(unsafe.Add(a, uint32(k)+16)) = N | z
				p = j + C
				if uint32(p) < uint32(i) {
					j = p
					continue
				}
				break
				break
			}
			g = h
			c = i
		}
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[229]))) = c
	K = 0
	R = *(*int64)(unsafe.Add(a, _consts[115]))
	*(*int64)(unsafe.Add(a, _consts[115])) = R + base.I64_extend_i32_u(c-g)
	return
}
func Fn3733(m *base.Module) {
	a := m.M
	var x, b, y, z, A, f, B, g, C, h, D, E, i, F, G, H int32
	var I, j, k, J, l, K, L, N, e, n, O, o, p, q, r, s int32
	var P, Q, t, u, R, S, T, v int32
	var U, d, w float64
	var c, V, W int64
	_, _, _ = B, I, K
	x = m.G0
	b = x - 32
	m.G0 = b
	y = Fn3776(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[232]))
	A = Fn3769(m, z)
	a = m.M
	if y|A == 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[233]))
	if f < 1 {
		goto e
	}
	B = 0
	g = f + -1
	*(*int32)(unsafe.Add(a, _consts[233])) = g
	C = *(*int32)(unsafe.Add(a, _consts[234]))
	h = C + g<<3
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn3730(m, D, E)
	a = m.M
	goto a
b:
	Fn3777(m)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[239]))
	if l < 1 {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[240]))
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	e = L
	n = l
g:
	O = *(*int32)(unsafe.Add(a, uint32(e)))
	o = N + O
	c = *(*int64)(unsafe.Add(a, uint32(o)))
	if 18444492273895866367 < uint64(c) {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
c:
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	d = *(*float64)(unsafe.Add(a, uint32(b)))
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 4 {
		w = d
		goto i
	}
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		goto d
	}
	w = base.F64_add(d, float64(-2.251799813685248e+15))
i:
	r = 1
	s = base.I32_trunc_sat_f64_s(w)
	if s < r {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(s) < uint32(P) {
		t = r
		goto j
	}
d:
	Q = Fn3755(m, d, q)
	a = m.M
	t = Q
j:
	if t != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = -2251799813685248
k:
	u = n + -1
	if u != 0 {
		e = e + 4
		n = u
		goto g
	}
f:
	Fn3780(m)
	a = m.M
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[232]))
	T = Fn3770(m, S)
	a = m.M
	if T == R {
		goto l
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[241])) = v
	*(*int32)(unsafe.Add(a, _consts[242])) = v
l:
	m.G0 = b + 32
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[235]))
	if i != 0 {
		goto m
	}
	F = Fn3776(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[232]))
	H = Fn3769(m, G)
	a = m.M
	if F|H == 0 {
		goto b
	}
	goto a
m:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[235])) = i + -1
	j = *(*int32)(unsafe.Add(a, _consts[236]))
	*(*int32)(unsafe.Add(a, _consts[236])) = (j + 1) & 15
	k = j << 4
	U = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[237])))
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[238])))
	Fn3731(m, U, J)
	a = m.M
	goto a
h:
	if c&4398046511104 != 0 {
		p = b + 16
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn3749(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, h, i, y, d, z, A, B, C, D, j, E, k, F, e, l int32
	var n, o, b, G, p, H, I, f, J, K, L, N, O, q, r, s int32
	var P, c, t, Q, u, v, w, g int64
	_ = G
	if !(1 <= l0) {
		return 0
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[138]))
	i = int32(uint32(l0) >> 5)
	P = *(*int64)(unsafe.Add(a, uint32(h+i&67108608+i&224)))
	if int64(uint64(P)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[243]))
	d = int32(uint32(l0) >> 13)
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+d))))
	switch z + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		j = x
	}
h:
	c = base.I64_extend_i32_u(j)
a:
	if 16 <= c {
		goto i
	}
	return 0
b:
	return s
e:
	E = 0
	k = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(k) <= uint32(l0) {
		s = E
		goto b
	}
	c = base.I64_extend_i32_u(k) - base.I64_extend_i32_u(l0)
	goto a
g:
	C = *(*int32)(unsafe.Add(a, _consts[230]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d*12)+8))
	j = D << 13
	goto h
f:
	A = *(*int32)(unsafe.Add(a, _consts[230]))
	B = int32(*(*uint16)(unsafe.Add(a, uint32(A+d*12))))
	c = base.I64_extend_i32_u(B)
	goto a
i:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	e = F + l0
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(l) < uint32(n) {
		goto j
	}
	o = n
k:
	t = base.I64_extend_i32_u(o) << 3
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b != l0+16 {
		goto l
	}
	return base.B2i32(uint64(t+16) <= uint64(c))
j:
	o = l
	goto k
l:
	G = base.B2i32(b < 1)
	if b < 1 {
		goto c
	}
	p = int32(uint32(b) >> 5)
	Q = *(*int64)(unsafe.Add(a, uint32(h+p&67108608+p&224)))
	if int64(uint64(Q)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[243]))
	f = int32(uint32(b) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+f))))
	switch J + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
		q = H
	}
o:
	g = base.I64_extend_i32_u(q)
d:
	s = base.B2i32(t <= g)
	goto b
c:
	u = -1
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(r) <= uint32(b) {
		goto p
	}
	v = base.I64_extend_i32_u(r) - base.I64_extend_i32_s(b)
q:
	if b < 1 {
		goto r
	}
	w = v
s:
	g = w
	goto d
n:
	N = *(*int32)(unsafe.Add(a, _consts[230]))
	O = *(*int32)(unsafe.Add(a, uint32(N+f*12)+8))
	q = O << 13
	goto o
m:
	K = *(*int32)(unsafe.Add(a, _consts[230]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+f*12))))
	g = base.I64_extend_i32_u(L)
	goto d
p:
	v = u
	goto q
r:
	w = u
	goto s
}
func Fn3765(m *base.Module, l0 int32) {
	a := m.M
	var n, c, i, o, p, q, r, s, e, t, u, v, f, w, x, j int32
	var y, z, A, B, C, b, D, E, F, g, G, H, I, h, J, K int32
	var k, L, N, O, P int32
	var Q, d, R, l int64
	if l0 == 0 {
		goto a
	}
	if l0 < 1 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[138]))
	c = n + int32(uint32(l0)>>5)&67108832
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	i = int32(uint32(l0) >> 4)
	d = int64(1) << (uint(base.I64_extend_i32_u(i)) % 64)
	if Q&d == 0 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[244]))
	if p == o {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if R&d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[245])) = 1
f:
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l&d != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l | d
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[86]))
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[243]))
	e = int32(uint32(l0) >> 13)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+e))))
	switch t + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
b:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	b = *(*int32)(unsafe.Add(a, uint32(C+l0)+4))
	if b == l0+16 {
		goto a
	}
	if b < 1 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[86]))
	if E == D {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[243]))
	g = int32(uint32(b) >> 13)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+g))))
	switch G + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	return
d:
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	B = 246
	*(*uint8)(unsafe.Add(a, uint32(A+i))) = uint8(B)
	goto b
h:
	if l0&8191 != 0 {
		goto b
	}
	goto d
g:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[230]))
	f = v + e*12
	w = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if w&8 == u {
		j = e
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+8))
	j = x
k:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	z = base.I32_rem_u_s(l0-j<<13, y)
	if z == 0 {
		goto d
	}
	goto b
e:
	O = *(*int32)(unsafe.Add(a, _consts[11]))
	P = 246
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(b)>>4)))) = uint8(P)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[230]))
	h = I + g*12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if J&8 == H {
		k = g
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)+8))
	k = K
l:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	N = base.I32_rem_u_s(b-k<<13, L)
	if N == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn3768(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, d, A, B, C, k, v, e, f, l, D, g, E, F, n, G int32
	var h, H, I, w, J, b, K, i, x, L, o, p, c, N, O, P int32
	var q, Q, r, y int32
	var R, s, S, T, U, t, V, W, X, u, Y, Z int64
	var j, aa float64
	_ = L
	if l0 == 0 {
		goto e
	}
	if l0 < 1 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[138]))
	d = z + int32(uint32(l0)>>5)&67108832
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if R&s == 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[244]))
	if B == A {
		goto h
	}
	S = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if S&s == 0 {
		goto a
	}
h:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = T | s
a:
	if l1 < 5 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	k = l0 + 104
	v = l1 + -4
	e = C
i:
	f = e + k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[138]))
	g = D + int32(uint32(l)>>5)&67108832
	U = *(*int64)(unsafe.Add(a, uint32(g)))
	t = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if U&t == 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[244]))
	if F == E {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if V&t == 0 {
		goto b
	}
j:
	W = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = W | t
b:
	n = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if n < 1 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[138]))
	h = G + int32(uint32(n)>>5)&67108832
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	u = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(n)>>4))) % 64)
	if X&u == 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[244]))
	if I == H {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if Y&u == 0 {
		goto c
	}
k:
	Z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = Z | u
c:
	w = *(*int32)(unsafe.Add(a, uint32(f+8)))
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	if uint32(w) < uint32(J) {
		r = e
		goto f
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(f+13))))
	if uint32(b) < 3 {
		r = e
		goto f
	}
	j = base.F64_convert_i32_u(w)
	K = *(*int32)(unsafe.Add(a, _consts[246]))
	if K != 0 {
		goto l
	}
	Fn3731(m, j, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	r = Q
f:
	y = v + -1
	if y != 0 {
		k = k + 24
		v = y
		e = r
		goto i
	}
e:
	return
l:
	i = base.I32_trunc_sat_f64_s(j)
	if i != 0 {
		goto m
	}
	if b != 4 {
		goto d
	}
m:
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	if b&-129 != 67 {
		goto n
	}
	if uint32(i) < uint32(x) {
		goto d
	}
n:
	if i < 1 {
		goto o
	}
	if !(uint32(i) < uint32(x)) {
	}
o:
	L = 0
	o = *(*int32)(unsafe.Add(a, _consts[236]))
	p = *(*int32)(unsafe.Add(a, _consts[235]))
	if p != 16 {
		goto p
	}
	c = o << 4
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))) = b
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[237])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = j
	*(*int32)(unsafe.Add(a, _consts[236])) = (o + 1) & 15
	Fn3731(m, aa, O)
	a = m.M
	goto g
d:
	goto g
p:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[235])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[247]))) = P
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[238]))) = b
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[237]))) = j
	goto d
}
func Fn3834(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
	a := m.M
	var c, j, k, d, l, e, f, g, n, o, h, p, i, q, r int32
	var b, s, t, u, v, w, x, y, z, A, B, C int64
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = c
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = b
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = l8
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l1
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+152)) = c
	if l8 < 1 {
		goto a
	}
	j = l8 & 3
	if uint32(l8) < 4 {
		n = c
		goto b
	}
	k = 0
	d = k
	l = k
c:
	e = l0 + l2 + d
	f = l9 + d
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e+168))) = y
	z = *(*int64)(unsafe.Add(a, uint32(f+8)))
	*(*int64)(unsafe.Add(a, uint32(e+176))) = z
	A = *(*int64)(unsafe.Add(a, uint32(f+16)))
	*(*int64)(unsafe.Add(a, uint32(e+184))) = A
	B = *(*int64)(unsafe.Add(a, uint32(f+24)))
	*(*int64)(unsafe.Add(a, uint32(e+192))) = B
	g = l + 4
	if l8&2147483644 != g {
		d = d + 32
		l = g
		goto c
	}
	if j == 0 {
		goto a
	}
	n = g
b:
	o = n << 3
	h = l2 + o + l0 + 168
	p = j
	i = l9 + o
d:
	C = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = C
	q = 8
	r = p + -1
	if r != 0 {
		h = h + q
		p = r
		i = i + q
		goto d
	}
a:
	return
}
func Fn3850(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, w, x, d, h, i, j, k, y, l, n, c, z, A, B, e int32
	var C, f, o, p, D int32
	var b float64
	var q, r, s, t, u, g int64
	_ = y
	v = *(*int32)(unsafe.Add(a, _consts[248]))
	if uint32(l0) < uint32(v) {
		goto d
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[249]))
	d = l0<<1 + 64
	h = 3
	i = Fn1434(m, x, d<<(uint(h)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[249])) = i
	j = *(*int32)(unsafe.Add(a, _consts[248]))
	k = (d - j) << (uint(h) % 32)
	if k == w {
		goto e
	}
	base.MemoryFill(m, i+j<<3, int32(0), k)
e:
	*(*int32)(unsafe.Add(a, _consts[248])) = d
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	r = q + -1
	if 3 < uint64(r) {
		goto a
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	s = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(s) {
		goto g
	}
	t = s
h:
	g = t
b:
	D = *(*int32)(unsafe.Add(a, _consts[249]))
	*(*int64)(unsafe.Add(a, uint32(D+l0<<3))) = g
	return
a:
	g = q<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	g = base.I64_extend_i32_u(p) | -2212217395085312
	goto b
g:
	t = 9221120237041090560
	goto h
c:
	y = 0
	l = 4
	n = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(z) <= uint32(c) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = c + n
	A = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(c)>>4)))) = uint8(l)
	e = c
l:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + C
	u = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(u) < 4294967296 {
		goto m
	}
	o = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	p = e
	goto j
k:
	B = Fn3718(m, n, l)
	a = m.M
	e = B
	goto l
m:
	o = 1
	goto n
}
func Fn3860(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, b, k, l, s, t, u, v, n, o, c, w float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	s = float64(1.4426950407214463)
	t = base.F64_mul(l, s)
	u = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	v = base.F64_add(t, u)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	w = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(v, base.F64_add(base.F64_add(t, base.F64_sub(u, v)), base.F64_add(base.F64_mul(w, s), base.F64_mul(base.F64_add(w, l), float64(1.6751713164886512e-10)))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
func Fn3861(m *base.Module, l0 float64) float64 {
	var a, e, f, g, h int64
	var p, q, i, r int32
	var j, d, s, t, b, k, l, u, v, w, n, o, c, x float64
	a = base.I64_reinterpret_f64(l0)
	if 4503599627370496 <= a {
		goto c
	}
	p = base.F64_eq(l0, float64(0))
	if p != 0 {
		goto d
	}
	j = math.Float64frombits(uint64(0x7ff8000000000000))
e:
	if p != 0 {
		d = j
		goto a
	}
	if a < 0 {
		d = j
		goto a
	}
	g = int64(uint64(base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))) >> 32)
	i = -1077
	h = a & 4294967295
b:
	r = base.I32_wrap_i64(g) + 614242
	s = base.F64_convert_i32_s(int32(uint32(r)>>20) + i)
	t = base.F64_mul(s, float64(0.30102999566361177))
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(r&1048575+1072079006)<<32|h), float64(-1))
	k = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	l = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_sub(b, k)) & -4294967296)
	u = float64(0.4342944818781689)
	v = base.F64_mul(l, u)
	w = base.F64_add(t, v)
	n = base.F64_div(b, base.F64_add(b, float64(2)))
	o = base.F64_mul(n, n)
	c = base.F64_mul(o, o)
	x = base.F64_add(base.F64_sub(base.F64_sub(b, l), k), base.F64_mul(n, base.F64_add(k, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(o, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))))
	return base.F64_add(w, base.F64_add(base.F64_add(v, base.F64_sub(t, w)), base.F64_add(base.F64_mul(x, u), base.F64_add(base.F64_mul(s, float64(3.694239077158931e-13)), base.F64_mul(base.F64_add(x, l), float64(2.5082946711645275e-11))))))
a:
	return d
c:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	e = a & 4294967295
	q = -1023
	f = int64(uint64(a) >> 32)
	if f != 1072693248 {
		g = f
		i = q
		h = e
		goto b
	}
	if e != 0 {
		g = f
		i = q
		h = e
		goto b
	}
	d = float64(0)
	goto a
d:
	j = math.Float64frombits(uint64(0xfff0000000000000))
	goto e
}
func Fn3867(m *base.Module, l0 float64) float64 {
	G := m.M
	var p, f, b, j, q, r, s, t int64
	var k, l, a, c, u, v, n, w, x, y int32
	var F, z, A, B, C, D, g, h, E, d, o, e, i float64
	if base.F64_ne(l0, l0) != 0 {
		i = l0
		goto b
	}
	p = base.I64_reinterpret_f64(l0)
	k = base.I32_wrap_i64(int64(uint64(p) >> 63))
	f = int64(uint64(p)>>32) & 2147483647
	if 1082532650 < uint64(f) {
		goto d
	}
	if uint64(f) <= 1071001154 {
		goto e
	}
	if uint64(f) <= 1072734898 {
		goto f
	}
g:
	F = *(*float64)(unsafe.Add(G, uint32(k<<3)+uint32(_consts[250])))
	l = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(l0, float64(1.4426950408889634)), F))
h:
	z = base.F64_convert_i32_s(l)
	A = base.F64_add(l0, base.F64_mul(z, float64(-0.6931471803691238)))
	B = base.F64_mul(z, float64(1.9082149292705877e-10))
	C = A
	a = l
	D = B
	g = base.F64_sub(A, B)
i:
	h = base.F64_mul(g, g)
	E = base.F64_sub(g, base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(h, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	d = base.F64_add(base.F64_add(C, base.F64_sub(base.F64_div(base.F64_mul(g, E), base.F64_sub(float64(2), E)), D)), float64(1))
	if a == 0 {
		i = d
		goto b
	}
	if base.F64_ne(d, d) != 0 {
		o = d
		goto c
	}
	b = base.I64_reinterpret_f64(d)
	if 9218868437227405312 <= uint64(b&9223372036854775807) {
		o = d
		goto c
	}
	j = b & int64(-9223372036854775807-1)
	q = b << 1
	r = int64(uint64(q) >> 53)
	if r == 0 {
		goto j
	}
	c = base.I32_wrap_i64(r)
k:
	if a < 0 {
		goto l
	}
	if a <= 2046-c {
		goto m
	}
	e = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), d)
a:
	return e
b:
	return i
n:
	i = base.F64_add(l0, float64(1))
	goto b
f:
	l = k ^ 1 - k
	goto h
e:
	if uint64(f) <= 1043333120 {
		goto n
	}
	C = l0
	a = 0
	D = float64(0)
	g = l0
	goto i
d:
	if 2146435072 < uint64(f) {
		i = l0
		goto b
	}
	if base.F64_gt(l0, float64(709.782712893384)) != 0 {
		return math.Float64frombits(uint64(0x7ff0000000000000))
	}
	if base.F64_lt(l0, float64(-745.1332191019411)) == 0 {
		goto g
	}
	return float64(0)
o:
	e = base.F64_reinterpret_i64(b - base.I64_extend_i32_u(n)<<52)
	goto a
c:
	e = o
	goto a
j:
	c = 11 - base.I32_wrap_i64(base.I64_clz(q))
	goto k
l:
	v = 0
	n = v - a
	if v-c < a {
		goto o
	}
	if -52-c <= a {
		goto p
	}
	e = base.F64_reinterpret_i64(j)
	goto a
m:
	u = c + a
	if !(0 < u) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(a))%64) | j)
		goto a
	}
	if !(0 < c) {
		e = base.F64_reinterpret_i64(b<<(uint(base.I64_extend_i32_u(1-c))%64)&4503599627370495 | base.I64_extend_i32_u(u)<<52 | j)
		goto a
	}
	e = base.F64_reinterpret_i64(base.I64_extend_i32_u(a)<<52 + b)
	goto a
p:
	if 0 < c {
		goto q
	}
	s = 0
r:
	w = 1 - (a + c)
	if n < w {
		goto s
	}
	x = w
t:
	y = x + -1
	t = 1
	o = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(s|b&4503599627370495)>>(uint(base.I64_extend_i32_u(y))%64))+t)>>(uint(t)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(b) == base.I64_extend_i32_u(y&63)))^-1)), d)
	goto c
q:
	s = 4503599627370496
	goto r
s:
	x = n
	goto t
}
func Fn3882(m *base.Module, l0 int64, l1 int64) float32 {
	d := m.M
	var E, a, i, q, r, s, t, e, u, g, h, v, b int32
	var c, j, w, x, f, y, k, l, z, n, o, A, F, G, H, B int64
	var C, p, D int64
	E = m.G0
	a = E - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4647433340469641216) <= uint64(c+-4575938696385134592) {
		x = 9223090561878065152
		if c == x {
			s = base.B2i32(l0 != 0)
		} else {
			s = base.B2i32(uint64(x) < uint64(c))
		}
		if s != 0 {
			b = base.I32_wrap_i64(int64(uint64(c)>>25))&4194303 | 2143289344
		} else {
			if uint64(c) <= 4647433340469641215 {
				t = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 16257 - t
				if uint32(e) <= 112 {
					u = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (t + -1) & 127
					if g <= 63 {
						if g == 0 {
							k = l0
							l = f
						} else {
							y = base.I64_extend_i32_u(g)
							k = l0 << (uint(y) % 64)
							l = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(y)%64)
						}
					} else {
						k = 0
						l = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(u))) = k
					*(*int64)(unsafe.Add(d, uint32(u)+8)) = l
					if e <= 63 {
						if e == 0 {
							n = l0
							o = f
						} else {
							z = base.I64_extend_i32_u(e)
							n = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(z)%64))
							o = int64(uint64(f) >> (uint(z) % 64))
						}
					} else {
						n = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						o = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = n
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = o
					A = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = base.I32_wrap_i64(int64(uint64(A) >> 25))
					F = *(*int64)(unsafe.Add(d, uint32(a)))
					G = *(*int64)(unsafe.Add(d, uint32(a)+16))
					H = *(*int64)(unsafe.Add(d, uint32(a)+24))
					B = 0
					C = F | base.I64_extend_i32_u(base.B2i32(G|H != B))
					p = A & 33554431
					D = 16777216
					if p == D {
						v = base.B2i32(C == B)
					} else {
						v = base.B2i32(uint64(p) < uint64(D))
					}
					if v != 0 {
						if C|(p^16777216) != 0 {
							b = h
						} else {
							b = h&1 + h
						}
					} else {
						b = h + 1
					}
				} else {
					b = 0
				}
			} else {
				b = 2139095040
			}
		}
	} else {
		i = base.I32_wrap_i64(int64(uint64(c) >> 25))
		j = c & 33554431
		w = 16777216
		if j == w {
			q = base.B2i32(l0 != 0)
		} else {
			q = base.B2i32(uint64(w) < uint64(j))
		}
		if q == 0 {
			r = i + 1073741824
			if l0|(j^16777216) != 0 {
				b = r
			} else {
				b = r + i&1
			}
		} else {
			b = i + 1073741825
		}
	}
	m.G0 = a + 32
	return base.F32_reinterpret_i32(b | base.I32_wrap_i64(int64(uint64(l1)>>32))&-2147483648)
}
