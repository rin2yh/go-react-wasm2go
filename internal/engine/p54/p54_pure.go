package p54

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p53"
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
	Fn936(m, b+96)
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
	Fn26(m, b+80, l1, b+48)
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
	Fn26(m, b+64, l1, b+32)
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
	q = Fn2629(m, b+16, b)
	a = m.M
	if q == 0 {
		goto a
	}
	c = float64(1)
	goto c
}
func Fn31(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, c, u, d, g, v, e, w, x, h, y, i int32
	var j, z, A, B int32
	var C, f, k, D float64
	var l, E, n, F, G, H, I, J, K, o, L, p int64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+80)) < 131073 {
		goto b
	}
	Fn936(m, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
b:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c = t + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = C
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn103(m, b+2128, l1, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 1 {
		goto e
	}
	e = base.B2i32(n != 1) | base.F64_ne(f, k)
d:
	if e != 0 {
		goto a
	}
	w = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+2696)) = 0
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == x {
		goto a
	}
	if uint32(l1) < uint32(h) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	i = int32(uint32(l1) >> 5)
	j = y + i&134217472 + i&224
	J = *(*int64)(unsafe.Add(a, uint32(j)))
	K = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if J&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(K^-1) == 0 {
		goto a
	}
f:
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(l1)>>9)))) = uint8(A)
a:
	D = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = D
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn103(m, b+2128, l1, b)
	a = m.M
	B = m.ExcPending
	if B == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 2144
		return
	}
c:
	return
e:
	g = base.I32_wrap_i64(n)
	if d&127 != 67 {
		goto g
	}
	if g&-129 == 67 {
		F = *(*int64)(unsafe.Add(a, uint32(b)+2136))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+2128))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
		H = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
		I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
		v = Fn2629(m, b+32, b+16)
		a = m.M
		e = base.B2i32(v == 0)
		goto d
	}
g:
	if d != g {
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(k))
	goto d
}
func Fn33(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, c, u, v, d, g, w, e, x, y, h, z int32
	var i, j, A, B int32
	var C, D, f, k float64
	var l, E, n, F, o, G, H, I, J, K, L, p int64
	q = m.G0
	b = q - 2144
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+80)) < 131073 {
		goto c
	}
	Fn936(m, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c = t + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = C
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	Fn103(m, b+2128, l1, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	D = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = D
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn103(m, b+2128, l1, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 1 {
		goto e
	}
	e = base.B2i32(o != 1) | base.F64_ne(f, k)
d:
	if e != 0 {
		goto a
	}
	x = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(x)
	*(*int64)(unsafe.Add(a, uint32(c)+2696)) = 0
	y = 0
	h = *(*int32)(unsafe.Add(a, _consts[2]))
	if h == y {
		goto a
	}
	if uint32(l1) < uint32(h) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	i = int32(uint32(l1) >> 5)
	j = z + i&134217472 + i&224
	K = *(*int64)(unsafe.Add(a, uint32(j)))
	L = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if K&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(L^-1) == 0 {
		goto a
	}
f:
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(l1)>>9)))) = uint8(B)
a:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2144
	return
b:
	return
e:
	g = base.I32_wrap_i64(o)
	if d&127 != 67 {
		goto g
	}
	if g&-129 == 67 {
		G = *(*int64)(unsafe.Add(a, uint32(b)+2136))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+2128))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
		I = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = I
		J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
		w = Fn2629(m, b+16, b)
		a = m.M
		e = base.B2i32(w == 0)
		goto d
	}
g:
	if d != g {
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(k))
	goto d
}
func Fn51(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, d, l, n, o, p, e, q, f, r int32
	var s, t, g, c, u, v, w, x, y, z, A, B, C, D, E int64
	h = m.G0
	b = h - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+208)) < 131073 {
		goto a
	}
	Fn936(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l1)
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	d = k + l1
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+3664)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(d)+3656)) = 0
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	Fn2647(m, b+192, b+128, 87864, 1338704)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	e = Fn2516(m, o, 6)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + q
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 579
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(e)
	g = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn494(m, l0, b+112, l1, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		m.G0 = b + 2256
		return
	}
b:
	return
}
func Fn79(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, E, k, l, n, F, o, p, f, q, r int32
	var G, s, H, I, J, K int64
	var c, t, g, u, v, d, w, h, x, e, y, i, z, A, j float64
	B = m.G0
	b = B - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+64)) < 131073 {
		goto b
	}
	Fn936(m, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	if s == 1 {
		k = l0
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	Fn1034(m, b+48, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = b + 48
d:
	c = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1034(m, b+32, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = base.F64_neg(v)
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	f = p & n
	if 3 <= f {
		goto i
	}
	j = float64(2)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2112
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto j
	}
	t = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto k
	}
	u = g
l:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
j:
	n = l
	goto f
k:
	u = base.F64_add(g, t)
	goto l
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto m
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), w)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	x = h
o:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
m:
	p = o
	goto h
n:
	x = base.F64_add(h, w)
	goto o
i:
	if !(9 <= uint32(f)) {
		j = float64(8)
		goto c
	}
	e = base.F64_convert_i32_s(f)
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		r = f
		goto p
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto q
	}
	y = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto r
	}
	z = i
s:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
q:
	r = q
p:
	if r&134217727 != 0 {
		goto t
	}
	A = float64(2.68435456e+08)
u:
	j = A
	goto c
r:
	z = base.F64_add(i, y)
	goto s
t:
	A = float64(32)
	goto u
}
func Fn85(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, f, g, h int32
	var d, u, v, w, x, y, z, A, B, C, D, E int64
	var c, i, e, j, k float64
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
	Fn936(m, b+128)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn2647(m, b+112, b+64, 68472, 1376936)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	q = Fn2628(m, b+48, 88224, 10)
	a = m.M
	if q == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn2647(m, l0, b+32, 97280, 1377008)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn2647(m, b+96, b+16, 98288, 1377080)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if C == 1 {
		f = b + 96
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	Fn1034(m, b+80, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = b + 80
d:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if h&3 != 0 {
		goto c
	}
	k = float64(0)
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2176
	return
a:
	return
c:
	k = float64(1)
	goto g
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		g = 0
		goto h
	}
	i = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), i)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto i
	}
	j = e
j:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
h:
	h = g
	goto f
i:
	j = base.F64_add(e, i)
	goto j
}
func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, n, e, o, p, q, f, r, s int32
	var c, d, t, u, v, w, x, y, z, A, B, C, D, E, g int64
	var F, h, G float64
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
	Fn936(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l != 7 {
		goto c
	}
	F = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(F) != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	e = n + l1
	h = *(*float64)(unsafe.Add(a, uint32(e)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	d = int64(*(*uint8)(unsafe.Add(a, uint32(e)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn2647(m, b+112, b+32, 69816, 1423160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn104(m, b+96, l1, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2224
	return
a:
	return
c:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	f = q + l1
	y = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	G = *(*float64)(unsafe.Add(a, uint32(f)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = G
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	Fn2647(m, b+144, b+80, 99592, 1423232)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	Fn104(m, b+128, l1, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn122(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, s, t, u, e, v, f, g, w int32
	var x int32
	var h, y, z, A float64
	var d, B, C, D, E, F, i, G, H, I, j, J, K, k int64
	l = m.G0
	b = l - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+144)) < 131073 {
		goto c
	}
	Fn936(m, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
c:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	h = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = h
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn2647(m, b+96, b+64, 69816, 1407176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn104(m, b+80, l1, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = y
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn104(m, b+80, l1, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	if t != 7 {
		goto a
	}
	z = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	if base.I32_trunc_sat_f64_u(z) != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2696)) = A
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == u {
		goto a
	}
	if uint32(l1) < uint32(e) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	f = int32(uint32(l1) >> 5)
	g = v + f&134217472 + f&224
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	K = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if J&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(K^-1) == 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(l1)>>9)))) = uint8(x)
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2192
	return
b:
	return
}
func Fn124(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, c, p, q, r, s int32
	var f, g float64
	var d, t, u, v, w, x, e, y, h, i, z, A, j int64
	k = m.G0
	a = k - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+160)) < 131073 {
		goto b
	}
	Fn936(m, a+160)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	c = o + l1
	f = *(*float64)(unsafe.Add(b, uint32(c)+2664))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = f
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2672)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	Fn2647(m, a+112, a+80, 69816, 1408400)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn104(m, a+96, l1, a+64, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(c)+2680))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = g
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2688)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	y = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn2647(m, a+96, a+32, 69816, 1408472)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	*(*int64)(unsafe.Add(b, uint32(a))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	Fn104(m, a+96, l1, a+16, a)
	b = m.M
	s = m.ExcPending
	if s == 0 {
		j = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(b, uint32(l0))) = j
		m.G0 = a + 2208
		return
	}
a:
	return
}
func Fn143(m *base.Module, l0 int32, l1 int32) {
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
	Fn936(m, b+96)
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
	Fn2647(m, b+80, b+32, 93328, 1228112)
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
	Fn2647(m, b+64, b, 93328, 1228184)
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
	p = Fn2522(m, b+48)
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
	r = Fn2522(m, b+16)
	a = m.M
	if r == 0 {
		goto a
	}
	goto e
	goto e
}
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, b+128)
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
	Fn2647(m, b+112, b+64, 68944, 1321424)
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
	Fn1564(m, b+80, b+32, 68944, b+16, 1321496, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn161(m, b+80, l1, b)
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
	Fn1022(m, b+80, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	Fn2536(m, 42, 67584)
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
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, b+128)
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
	Fn2647(m, b+112, b+64, 106928, 1326536)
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
	Fn1564(m, b+80, b+32, 106928, b+16, 1326608, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn161(m, b+80, l1, b)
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
	Fn1022(m, b+80, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	goto d
e:
	Fn2536(m, 42, 67584)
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
func Fn192(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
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
	Fn936(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn2647(m, b+176, b+128, 67856, 1088000)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn2647(m, b+160, b+112, 70480, 1088072)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn2474(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, i, j, h, e, B, C, D, E, c, F, k int32
	var G, l, H, I, n, J, o, K, p, d, L, q, N, r, s, O int32
	var P, Q, R, t, S, T, U, V int32
	var W, X, f, u, Y, g, Z, aa, v, ab, ac, ad, ae, af, w int64
	var ag, ah float64
	x = m.G0
	b = x - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+192)) < 131073 {
		goto b
	}
	Fn936(m, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(B) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = e + j
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	c = e
e:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = l1
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	l = G + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	I = 0
	n = Fn2516(m, I, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 883
	K = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + p
	L = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(n)
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == K {
		goto c
	}
	if uint32(c) < uint32(q) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(c) >> 5)
	s = N + r&134217472 + r&224
	W = *(*int64)(unsafe.Add(a, uint32(s)))
	X = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if W&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(X^-1) == 0 {
		goto c
	}
f:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(c)>>9)))) = uint8(P)
c:
	ag = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn1726(m, b+160, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = p + R
	ah = *(*float64)(unsafe.Add(a, uint32(t)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	v = int64(*(*uint8)(unsafe.Add(a, uint32(t)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn1726(m, b+144, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T != 0 {
		goto g
	}
	Fn2536(m, 42, 67584)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	E = Fn2538(m, j, 37)
	a = m.M
	c = E
	goto e
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1564(m, b+96, b+16, 66984, b, 1317032, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2240
	return
}
func Fn220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, h, i int32
	var c, d, e, j, k, l, n int64
	var o float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn936(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == c {
		goto e
	}
	if d != 7 {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto c
	}
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
d:
	m.G0 = b + 2080
	return
b:
	return
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1716(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var O, b, P, Q, i, t, R, u, v, S, w, x, j, f, T, U int32
	var V, W, g, X, Y, h, y, z, A, c, B, C, Z, D, aa, ab int32
	var d, ac, e, k, E, l, ad, ae, af, n, o, p, ag, ah, F, G int32
	var ai, aj, q, r, s int32
	var H, ak, I, J, al, K, am, an, ao, ap, aq, ar, as, at, au, av int64
	var aw int64
	var ax, ay, L, az, N, aA float64
	O = m.G0
	b = O - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+112)) < 131073 {
		goto a
	}
	Fn936(m, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
a:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	t = i + l1
	ax = *(*float64)(unsafe.Add(a, uint32(t)+360))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(t)+368)))
	ay = *(*float64)(unsafe.Add(a, uint32(l4)))
	u = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	L = *(*float64)(unsafe.Add(a, uint32(l5)))
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	v = b + 96
	S = 3
	w = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	j = w * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	T = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(T) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = f + x
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(f)>>4)))) = uint8(V)
	g = f
e:
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_convert_i32_u(g)
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Y + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(S)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(X)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	y = g + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto f
	}
	A = z
g:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = A
	az = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = i + base.I32_trunc_sat_f64_u(az)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	B = u | base.I32_trunc_sat_f64_u(L)
	if B != 0 {
		goto h
	}
	C = 7
i:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(C)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ay
	if B != 0 {
		goto j
	}
	N = float64(0)
k:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = N
	Z = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(Z)
	D = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if D != 0 {
		goto l
	}
	aa = 0
	ab = m.G0
	d = ab - 32
	m.G0 = d
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[13])))
	k = Fn2607(m, e, e)
	a = m.M
	E = e << 3
	if E == aa {
		goto m
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+ad, l+70096, E)
m:
	if e < 1 {
		goto n
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 70096
	o = ae
	p = af
o:
	I = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if I&-8796093022208 != -1618481116086272 {
		F = p
		goto p
	}
	ag = Fn2616(m, base.I32_wrap_i64(I))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ag)
	J = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	al = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	Fn2613(m, k, o, d)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	F = ah
p:
	G = o + 1
	if e != G {
		n = n + 8
		o = G
		p = F
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	am = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	Fn1489(m, b+64, b+48, 1054016, b+32)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto b
	}
q:
	aj = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aj == 0 {
		goto r
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = as
	q = b + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if r < 6 {
		goto c
	}
	if r&2147483519 == 67 {
		goto c
	}
	aA = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.B2i32(r != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aA) != 0) != 0 {
		s = q
		goto s
	}
c:
	s = b
s:
	at = *(*int64)(unsafe.Add(a, uint32(s)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
t:
	m.G0 = b + 2160
	return
b:
	return
d:
	W = Fn2538(m, x, 7)
	a = m.M
	g = W
	goto e
f:
	A = y
	goto g
h:
	C = u
	goto i
j:
	N = L
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(D)
	goto q
r:
	av = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
	goto t
}
func Fn228(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+160, b+112, 67856, 1087136)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2647(m, b+144, b+96, 70392, 1087208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1722(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn229(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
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
	Fn936(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn2647(m, b+176, b+128, 67856, 1088648)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn2647(m, b+160, b+112, 70528, 1088720)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn2474(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, b, y, z, A, i, j, h, e, B, C, D, E, c, F, k int32
	var G, l, H, I, n, J, o, K, p, d, L, q, N, r, s, O int32
	var P, Q, R, t, S, T, U, V int32
	var W, X, f, u, Y, g, Z, aa, v, ab, ac, ad, ae, af, w int64
	var ag, ah float64
	x = m.G0
	b = x - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+192)) < 131073 {
		goto b
	}
	Fn936(m, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(B) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = e + j
	C = *(*int32)(unsafe.Add(a, _consts[10]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	c = e
e:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = l1
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	l = G + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	I = 0
	n = Fn2516(m, I, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + J
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 126
	K = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + p
	L = 6
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(L)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = base.F64_convert_i32_u(n)
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	if q == K {
		goto c
	}
	if uint32(c) < uint32(q) {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(c) >> 5)
	s = N + r&134217472 + r&224
	W = *(*int64)(unsafe.Add(a, uint32(s)))
	X = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if W&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(X^-1) == 0 {
		goto c
	}
f:
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+int32(uint32(c)>>9)))) = uint8(P)
c:
	ag = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ag
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Fn1726(m, b+160, b+80, b+64)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	t = p + R
	ah = *(*float64)(unsafe.Add(a, uint32(t)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ah
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	v = int64(*(*uint8)(unsafe.Add(a, uint32(t)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn1726(m, b+144, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if T != 0 {
		goto g
	}
	Fn2536(m, 42, 67584)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	E = Fn2538(m, j, 37)
	a = m.M
	c = E
	goto e
g:
	ac = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1564(m, b+96, b+16, 66984, b, 1102184, 1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2240
	return
}
func Fn243(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s int32
	var t, u float64
	var d, v, w, x, e, f, g, y, z, A, B, C, D, E, F, h int64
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
	Fn936(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn2647(m, b+144, b+80, 68560, 1128248)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn2628(m, b+64, 68624, 7)
	a = m.M
	if o == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	if e == 0 {
		goto d
	}
	f = 4679448920047222784
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1564(m, b+112, b+48, 68560, b+32, 1128320, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1564(m, b+112, b+16, 4392, b, 1128392, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	Fn2536(m, 42, 67584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s int32
	var t, u float64
	var d, v, w, x, e, f, g, y, z, A, B, C, D, E, F, h int64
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
	Fn936(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	t = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = t
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn2647(m, b+144, b+80, 68560, 1128464)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	o = Fn2628(m, b+64, 68624, 7)
	a = m.M
	if o == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	u = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	if e == 0 {
		goto d
	}
	f = 4679450019558850560
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1564(m, b+112, b+48, 68560, b+32, 1128536, 1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1564(m, b+112, b+16, 68608, b, 1128608, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
f:
	m.G0 = b + 2224
	return
a:
	return
d:
	Fn2536(m, 42, 67584)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, k, e, x, y, c, l, g, z, A, B, n, C int32
	var D, E, h, i, j int32
	var o, F, G, p, d, q, r, H, I, J, K, L, f, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, s, t, ad float64
	u = m.G0
	b = u - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+160)) < 131073 {
		goto b
	}
	Fn936(m, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if k != 33 {
		goto f
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	e = b + 128
	x = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(b+96)))
	g = l + base.I32_trunc_sat_f64_u(ab)
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z == x {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A != 0 {
		goto h
	}
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
a:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	H = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H
	n = base.I32_wrap_i64(r)
	if n == 33 {
		goto i
	}
	if n != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
d:
	m.G0 = c + 48
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	C = Fn2628(m, b+80, 7648, 8)
	a = m.M
	t = base.F64_convert_i32_s(C)
k:
	if base.F64_eq(t, float64(0)) != 0 {
		goto l
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn1715(m, b+144, b+64, b+48, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
m:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto n
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto e
	}
	if i&2147483519 == 67 {
		goto e
	}
	ad = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		j = h
		goto o
	}
e:
	j = b
o:
	X = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
p:
	m.G0 = b + 2208
	return
c:
	return
f:
	if k == 6 {
		goto q
	}
	s = float64(0)
r:
	t = s
	goto k
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+B)))
	if d == 0 {
		q = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2517(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto d
i:
	I = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = I
	J = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	ac = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ac))
	goto d
q:
	s = float64(1)
	goto r
l:
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	goto m
n:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto p
}
func Fn263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, c, v, g, h, w, x, y int32
	var i, z, A, j, k, l, e, B, C, D, E, F, n int64
	var o, G, d, p, f, q, H, I, J float64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+176)) < 131073 {
		goto b
	}
	Fn936(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2544)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	o = *(*float64)(unsafe.Add(a, uint32(c)+2536))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	if i == 1 {
		d = o
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn1034(m, b+144, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = G
c:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	if h&6 == 0 {
		goto f
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = H
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	I = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = I
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	J = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = J
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn1722(m, b+96, b+48, b+32, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		g = 0
		goto j
	}
	p = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto k
	}
	q = f
l:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
j:
	h = g
	goto e
k:
	q = base.F64_add(f, p)
	goto l
f:
	Fn261(m, b+144, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn267(m *base.Module, l0 int32, l1 int32) {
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
	Fn936(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	p = *(*int64)(unsafe.Add(b, _consts[20]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = p
	q = *(*int64)(unsafe.Add(b, _consts[21]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = q
	Fn2647(m, a+224, a+112, 67952, 1318400)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	e = 4678145998768308224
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
	Fn1017(m, a+208, a+96, a+80, a+64, a+48)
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
	Fn1715(m, a+128, a+32, a+16, a)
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
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+160, b+112, 67856, 1087568)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2647(m, b+144, b+96, 70440, 1087640)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1722(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+160, b+112, 67856, 1087784)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2647(m, b+144, b+96, 70456, 1087856)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1722(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ae, b, af, ag, C, ah, D, E, q, g, ai, aj, ak, al, h, am int32
	var an, i, F, G, H, j, k, ao, I, ap, aq, c, ar, e, r, J int32
	var s, as, at, au, t, u, v, av, aw, K, L, ax, ay, N, O, w int32
	var l, az, aA, aB, aC, n, aD, aE, o, P, Q, R, p, aF, S, aG int32
	var aH, d, aI, f, x, T, y, aJ, aK, aL, z, A, B, aM, aN, U int32
	var V, aO int32
	var W, aP, X, Y, aQ, Z, aR, aS, aT, aU, aa, ab, aV, ac, aW, aX int64
	var aY int64
	var aZ, ad, a0 float64
	ae = m.G0
	b = ae - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(af-(b+128)) < 131073 {
		goto b
	}
	Fn936(m, b+128)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
b:
	W = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	aZ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aP = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = b + 112
	ah = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[7]))))
	q = D * 12
	g = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	ai = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(ai) <= uint32(g) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = g + E
	aj = *(*int32)(unsafe.Add(a, _consts[10]))
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(g)>>4)))) = uint8(ak)
	h = g
d:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(h)
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	i = an + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	F = h + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto e
	}
	H = G
f:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+112))
	k = j + base.I32_trunc_sat_f64_u(ad)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(aP)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = aZ
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ao)
	I = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if I != 0 {
		goto g
	}
	ap = 0
	aq = m.G0
	c = aq - 32
	m.G0 = c
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[26])))
	r = Fn2607(m, e, e)
	a = m.M
	J = e << 3
	if J == ap {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+as, s+106648, J)
h:
	if e < 1 {
		goto i
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 106648
	u = at
	v = au
j:
	X = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if X&-8796093022208 != -1618481116086272 {
		K = v
		goto k
	}
	av = Fn2616(m, base.I32_wrap_i64(X))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(av)
	Y = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Y
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aQ
	Fn2613(m, r, u, c)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	K = aw
k:
	L = u + 1
	if e != L {
		t = t + 8
		u = L
		v = K
		goto j
	}
i:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(r)
	Z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aR = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aT
	Fn1489(m, b+80, b+48, 1069280, b+32)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
l:
	aU = *(*int64)(unsafe.Add(a, uint32(b)+120))
	ay = 2
	N = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[7]))))
	w = N * 12
	l = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(az) <= uint32(l) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = l + O
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
	aB = 7
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(l)>>4)))) = uint8(aB)
	n = l
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	o = aE + n
	*(*uint16)(unsafe.Add(a, uint32(o)+2)) = uint16(ay)
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = 65536
	P = n + 16
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto o
	}
	R = Q
p:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = R
	a0 = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = j + base.I32_trunc_sat_f64_u(a0)
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(aU)
	*(*float64)(unsafe.Add(a, uint32(p)+24)) = ad
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(aF)
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[24])))
	if S != 0 {
		goto q
	}
	aG = 0
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(aI)+uint32(_consts[25])))
	x = Fn2607(m, f, f)
	a = m.M
	T = f << 3
	if T == aG {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*int32)(unsafe.Add(a, uint32(y+x)+4))
	base.MemoryCopy(m, y+aJ, y+106672, T)
r:
	if f < 1 {
		goto s
	}
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	z = 106672
	A = aK
	B = aL
t:
	aa = *(*int64)(unsafe.Add(a, uint32(B+z)))
	if aa&-8796093022208 != -1618481116086272 {
		U = B
		goto u
	}
	aM = Fn2616(m, base.I32_wrap_i64(aa))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aM)
	ab = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ab
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	aV = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aV
	Fn2613(m, x, A, d)
	a = m.M
	aN = *(*int32)(unsafe.Add(a, _consts[1]))
	U = aN
u:
	V = A + 1
	if f != V {
		z = z + 8
		A = V
		B = U
		goto t
	}
s:
	m.G0 = d + 32
	ac = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(x)
	aW = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn1489(m, b+80, b+16, 1069352, b)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
v:
	m.G0 = b + 2176
	return
a:
	return
c:
	al = Fn2538(m, E, 7)
	a = m.M
	h = al
	goto d
e:
	H = F
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(I)
	goto l
m:
	aC = Fn2538(m, O, 7)
	a = m.M
	n = aC
	goto n
o:
	R = P
	goto p
q:
	*(*uint16)(unsafe.Add(a, uint32(p)+6)) = uint16(S)
	goto v
}
func Fn308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+160, b+112, 67856, 1085552)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2647(m, b+144, b+96, 70232, 1085624)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1722(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, L, q, i, r, N, O, s, t, j, f, P, Q int32
	var R, S, g, T, U, h, u, v, w, c, x, y, V, z, W, X int32
	var d, Y, e, k, A, l, Z, aa, ab, n, o, p, ac, ad, B, C int32
	var ae int32
	var af, ag, ah, ai, aj, D, E, ak, F, al, am, an int64
	var G, ao, ap, aq, ar, as, H float64
	I = m.G0
	b = I - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+80)) < 131073 {
		goto b
	}
	Fn936(m, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn2647(m, b+64, b+32, 68464, 1077488)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	G = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	r = i + l1
	ao = *(*float64)(unsafe.Add(a, uint32(r)+56))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(r)+64)))
	ap = *(*float64)(unsafe.Add(a, uint32(l4)))
	aq = *(*float64)(unsafe.Add(a, uint32(l3)))
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	O = 5
	s = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[7]))))
	j = s * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(P) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = f + t
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(R)
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	h = U + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	u = g + 16
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto e
	}
	w = v
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = w
	as = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = i + base.I32_trunc_sat_f64_u(as)
	x = q | base.I32_trunc_sat_f64_u(G)
	if x != 0 {
		goto g
	}
	y = 7
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ai)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ah)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ar
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ao
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = aq
	if x != 0 {
		goto i
	}
	H = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = H
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ap
	V = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(V)
	z = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if z != 0 {
		goto k
	}
	W = 0
	X = m.G0
	d = X - 32
	m.G0 = d
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[29])))
	k = Fn2607(m, e, e)
	a = m.M
	A = e << 3
	if A == W {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+Z, l+68496, A)
l:
	if e < 1 {
		goto m
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 68496
	o = aa
	p = ab
n:
	D = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if D&-8796093022208 != -1618481116086272 {
		B = p
		goto o
	}
	ac = Fn2616(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(ac)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	ak = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = ak
	Fn2613(m, k, o, d)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	B = ad
o:
	C = o + 1
	if e != C {
		n = n + 8
		o = C
		p = B
		goto n
	}
m:
	m.G0 = d + 32
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(k)
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn1489(m, b+64, b+16, 1052936, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
p:
	m.G0 = b + 2128
	return
a:
	return
c:
	S = Fn2538(m, t, 7)
	a = m.M
	g = S
	goto d
e:
	w = u
	goto f
g:
	y = q
	goto h
i:
	H = G
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(z)
	goto p
}
func Fn372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+160, b+112, 67856, 1087352)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2647(m, b+144, b+96, 70416, 1087424)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1722(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, b+128)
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
	Fn1564(m, b+96, b+48, 87576, b+32, 1110752, 1)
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
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	g = Fn2516(m, f, 6)
	a = m.M
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + v
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(h))) = u + 320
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
	Fn1733(m, b+64, b+16, b)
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
	Fn2536(m, 42, 68400)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2536(m, 42, 67584)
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
func Fn392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn936(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn2647(m, b+160, b+96, 72296, 1301984)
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
	Fn1715(m, b+144, b+80, b+64, b+48)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = 4681893134395768832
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
	Fn673(m, b+144, l1, b+32, b+16, b)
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
func Fn401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, b+64)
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
	Fn534(m, b+2112, l1, b+32, b+16)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn2647(m, b+2112, b, 87832, 1113056)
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
	n = Fn2522(m, b+48)
	a = m.M
	if n == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, g, p, q, r, s, t, c, d, e int32
	var u, h, i, v float64
	var j, w, x, y, z, A, f, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O int64
	k = m.G0
	b = k - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+176)) < 131073 {
		goto c
	}
	Fn936(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	g = o + l1
	u = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = u
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	Fn2647(m, b+112, b+80, 72280, 1301336)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn1726(m, b+160, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	Fn395(m, b+96, l1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	if 1 < uint64(f+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto h
	}
e:
	e = b
h:
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2224
	return
a:
	return
b:
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	goto d
f:
	if f == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	s = Fn2522(m, b+32)
	a = m.M
	if s != 0 {
		goto d
	}
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto i
}
func Fn428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var w, b, x, y, h, i, j, f, d, z, A, B, C, c, D, k int32
	var E, l, F, g, G, n, H, o, p, I, J, K, q, L, N, r int32
	var O, s, P, Q int32
	var R, S float64
	var t, T, U, V, u, e, W, X, Y, Z, aa, ab, ac, ad, ae, v int64
	w = m.G0
	b = w - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+144)) < 131073 {
		goto b
	}
	Fn936(m, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if uint32(z) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
e:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = l1
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	l = E + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	g = h + c
	R = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = R
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto a
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	if n == G {
		goto a
	}
	if uint32(c) < uint32(n) {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	o = int32(uint32(c) >> 5)
	p = H + o&134217472 + o&224
	T = *(*int64)(unsafe.Add(a, uint32(p)))
	U = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(U^-1) == 0 {
		goto a
	}
f:
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(c)>>9)))) = uint8(J)
a:
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	q = h + K
	V = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	S = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = S
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn2516(m, L, 6)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + O
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = N + 39
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(r)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	W = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	Fn2474(m, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
h:
	m.G0 = b + 2192
	return
c:
	return
d:
	C = Fn2538(m, j, 37)
	a = m.M
	c = C
	goto e
g:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto h
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+160, b+112, 67856, 1086056)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2647(m, b+144, b+96, 70288, 1086128)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1722(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var C, b, D, E, j, k, l, h, e, F, G, H, I, c, J, n int32
	var K, o, L, i, N, p, O, q, r, P, Q, d, f, R, S, s int32
	var T, t, U, V, u, W, v, w, X, Y int32
	var Z, aa, ab float64
	var x, ac, ad, ae, y, z, g, af, ag, ah, ai, A, aj, ak, B int64
	C = m.G0
	b = C - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+144)) < 131073 {
		goto c
	}
	Fn936(m, b+144)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto d
	}
c:
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[7]))))
	h = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(F) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = e + l
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	H = 37
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(e)>>4)))) = uint8(H)
	c = e
f:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J+c))) = l1
	n = 0
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	o = K + c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(n)
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L+c)+4)) = 1
	i = j + c
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = Z
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	if p == N {
		goto a
	}
	if uint32(c) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	q = int32(uint32(c) >> 5)
	r = O + q&134217472 + q&224
	ac = *(*int64)(unsafe.Add(a, uint32(r)))
	ad = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if ac&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ad^-1) == 0 {
		goto a
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(c)>>9)))) = uint8(Q)
a:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	f = j + d
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(f)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ae
	aa = *(*float64)(unsafe.Add(a, uint32(f)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aa
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	s = Fn2516(m, R, 6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + T
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(t))) = S + 95
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(s)
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	af = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	Fn1722(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+80))
	A = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(f)+256)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(f)+248)) = ab
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto b
	}
	V = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == V {
		goto b
	}
	if uint32(d) < uint32(u) {
		goto h
	}
	W = *(*int32)(unsafe.Add(a, _consts[4]))
	v = int32(uint32(d) >> 5)
	w = W + v&134217472 + v&224
	aj = *(*int64)(unsafe.Add(a, uint32(w)))
	ak = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if aj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ak^-1) == 0 {
		goto b
	}
h:
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(d)>>9)))) = uint8(Y)
b:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2192
	return
d:
	return
e:
	I = Fn2538(m, l, 37)
	a = m.M
	c = I
	goto f
}
func Fn446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, c, s, t, u, d, v, e, w, f, g, x, y int32
	var z int32
	var h, i, j, A, B, C, D, k, l, E, F, n, G, H, I, J int64
	var o int64
	var K, L float64
	p = m.G0
	b = p - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+128)) < 131073 {
		goto d
	}
	Fn936(m, b+128)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	c = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c < 6 {
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto b
	}
	if c|128 == 195 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	j = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn1160(m, b+112, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn1201(m, b+80, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+80))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	d = u + l1
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(n)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = L
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto c
	}
	v = 0
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if e == v {
		goto c
	}
	if uint32(l1) < uint32(e) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[4]))
	f = int32(uint32(l1) >> 5)
	g = w + f&134217472 + f&224
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	H = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if G&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(H^-1) == 0 {
		goto c
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>9)))) = uint8(y)
c:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
h:
	m.G0 = b + 2176
	return
a:
	return
b:
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	goto e
g:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto h
}
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn936(m, b+160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(x) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = e + n
	y = *(*int32)(unsafe.Add(a, _consts[10]))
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
	L = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	ab = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ab
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn2516(m, G, 6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + I
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 41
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
	Fn1722(m, b+144, b+80, b+64, b+48, b+32)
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
	A = Fn2538(m, n, 37)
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
func Fn471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K int64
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+160, b+112, 67856, 1086272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	Fn2647(m, b+144, b+96, 70312, 1086344)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1722(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
f:
	m.G0 = b + 2240
	return
a:
	return
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto f
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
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
	Fn936(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn2647(m, b+176, b+128, 67856, 1086920)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn2647(m, b+160, b+112, 70368, 1086992)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn2474(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn477(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, o, p, k, f, Q, R, S, T, d, U, q, g int32
	var r, V, s, t, u, v, W, X, Y, w, x, l, h, Z, aa, ab int32
	var e, i, y, ac, z, ad, n, A, B, ae, af, C, ag, D int32
	var E, ah, ai, aj, ak, al, am, an, ao, ap, aq, F, G, H, I, J int64
	var j, K, L, ar, as, at int64
	var c float64
	N = m.G0
	b = N - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+160)) < 131073 {
		goto c
	}
	Fn936(m, b+160)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
c:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	o = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[7]))))
	k = o * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8])))
	Q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[9])))
	if uint32(Q) <= uint32(f) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[8]))) = f + p
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	S = 72
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(f)>>4)))) = uint8(S)
	d = f
g:
	U = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	g = q + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, q+r, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	V = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = d + s
	*(*int32)(unsafe.Add(a, uint32(t))) = V
	u = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	v = 31
h:
	W = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if W == 0 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn2647(m, b+144, b+96, 68536, 1311416)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	Fn1715(m, b+128, b+80, b+64, b+48)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
j:
	D = v + -1
	if D != 0 {
		v = D
		goto h
	}
	m.G0 = b + 2208
	return
a:
	return
f:
	T = Fn2538(m, p, 72)
	a = m.M
	d = T
	goto g
i:
	w = 72
	x = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	l = u * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	Z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if uint32(Z) <= uint32(h) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8]))) = h + x
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(h)>>4)))) = uint8(w)
	e = h
l:
	i = s + e
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	y = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(y)))
	F = *(*int64)(unsafe.Add(a, uint32(y)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	H = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(H) {
		goto n
	}
	I = H
o:
	j = I
d:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	C = af + e
	*(*int32)(unsafe.Add(a, uint32(C))) = 1
	if j == 0 {
		goto p
	}
	K = j
q:
	*(*int64)(unsafe.Add(a, uint32(C+ae)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(e)
	ar = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int64)(unsafe.Add(a, uint32(l0)))
	at = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	Fn1169(m, b+128, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	goto j
k:
	ab = Fn2538(m, x, w)
	a = m.M
	e = ab
	goto l
b:
	j = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
m:
	if base.F64_ge(c, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
s:
	j = base.I64_extend_i32_u(B) | -2212217395085312
	goto d
n:
	I = 9221120237041090560
	goto o
e:
	ac = 0
	z = Fn2516(m, ac, 4)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	n = z + ad
	J = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(n))) = base.F64_lt(c, float64(0))
	if uint64(J) < 4294967296 {
		goto t
	}
	A = 2
u:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = A
	B = z
	goto s
t:
	A = 1
	goto u
p:
	K = -2243003720663040
	goto q
}
func Fn495(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var h, a, i, j, k, l, n, o, p int32
	var q, r, s, t, u, v, d, e, f, g, c, w, x, y, z, A int64
	var B, C, D int64
	h = m.G0
	a = h - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	i = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(i-(a+240)) < 131073 {
		goto b
	}
	Fn936(m, a+240)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	Fn2647(m, a+208, a+144, 103928, 1335752)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = v
	Fn1726(m, a+224, a+128, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	d = 4681827713453916160
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1543(m, a+192, a+96, -1907177079)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = f
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = x
	Fn1715(m, a+192, a+80, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = D
	Fn497(m, l0, a+32, a+16, a)
	b = m.M
	p = m.ExcPending
	if p == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
}
func Fn499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	s = *(*float64)(unsafe.Add(a, uint32(c)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	t = *(*float64)(unsafe.Add(a, uint32(c)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	Fn1715(m, b+160, b+96, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	Fn2647(m, b+144, b+48, 99472, 1282256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn2647(m, b+128, b+32, 87560, 1282328)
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
func Fn521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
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
	Fn936(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn2647(m, b+176, b+128, 67856, 1101392)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn2647(m, b+160, b+112, 73512, 1101464)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn2474(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, e, d, l, f, n, o, p, q int32
	var r, s float64
	var t, g, u, v, w, x, y, c, z, A, B, C, D, E, h int64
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
	Fn936(m, b+192)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	d = e + l1
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + l
	r = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	t = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	s = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = s
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	u = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	Fn2647(m, b+144, b+80, 70960, 1092176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	Fn1726(m, b+128, b+64, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1715(m, b+96, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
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
func Fn572(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, b+160)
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
	Fn1564(m, b+128, b+64, 94272, b+48, 1201760, 1)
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
	Fn1074(m, b+96, b+32)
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
	Fn1262(m, b+128, b+16, b)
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
	Fn2536(m, 42, 67584)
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
func Fn576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, d, e, f int32
	var c, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	var K float64
	g = m.G0
	b = g - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+160)) < 131073 {
		goto b
	}
	Fn936(m, b+160)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Fn2647(m, b+144, b+96, 68472, 1107800)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	k = Fn2628(m, b+80, 84816, 7)
	a = m.M
	if k != 0 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	Fn2647(m, b+128, b+64, 68472, 1107872)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	n = Fn2628(m, b+48, 84832, 5)
	a = m.M
	if n == 0 {
		goto e
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn2647(m, b+112, b+32, 84784, 1107944)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
f:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p == 0 {
		goto g
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(K) != 0) != 0 {
		f = d
		goto h
	}
c:
	f = b
h:
	G = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
i:
	m.G0 = b + 2208
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	goto f
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto i
}
func Fn592(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn936(m, a+224)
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
	Fn2647(m, a+176, a+128, 70480, 1318760)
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
	Fn1722(m, a+160, a+112, a+96, a+80, a+64)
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
	Fn1722(m, l0, a+48, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		m.G0 = a + 2272
		return
	}
a:
	return
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, b+208)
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
	Fn1726(m, b+176, b+96, b+80)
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
	Fn2647(m, b+176, b+64, 82168, 1240496)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = v
	g = 4681566579442319360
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
	Fn1722(m, b+112, b+48, b+32, b+16, b)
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
func Fn622(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn936(m, b+192)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn2647(m, b+160, b+112, 72304, 1302344)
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
	Fn1722(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 4679741390140211200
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
	Fn673(m, b+144, l1, b+32, b+16, b)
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
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, p, c, d, e int32
	var q, r float64
	var g, s, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N int64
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
	Fn936(m, b+208)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn2647(m, b+176, b+128, 67856, 1085336)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	Fn2647(m, b+160, b+112, 70208, 1085408)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn2474(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	J = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2256
	return
a:
	return
d:
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto f
}
func Fn650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, b, H, I, J, l, n, h, d, K, L, N, O, c, P, e int32
	var o, p, Q, q, R, r, s, S, f, T, t, U, u, v, V, W int32
	var X, w, Y, x, y, Z, aa, ab, ac, z, ad, A, ae, af, i, j int32
	var k int32
	var B, C, D, ag, ah, E, ai, aj, g, F, ak, al, am, an, ao, ap int64
	var aq, ar, as, at, au int64
	var av, aw, ax float64
	G = m.G0
	b = G - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+128)) < 131073 {
		goto c
	}
	Fn936(m, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
c:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	h = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(K) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = d + n
	L = *(*int32)(unsafe.Add(a, _consts[10]))
	N = 37
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(d)>>4)))) = uint8(N)
	c = d
g:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+c))) = l1
	e = c + 32
	o = 0
h:
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Q + e
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	C = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = C
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	r = R + e
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = C
	s = o + 2
	if 2 != s {
		e = e + 32
		o = s
		goto h
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(S+c)+4)) = 2
	f = J + c
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = av
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto a
	}
	T = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == T {
		goto a
	}
	if uint32(c) < uint32(t) {
		goto i
	}
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	u = int32(uint32(c) >> 5)
	v = U + u&134217472 + u&224
	ag = *(*int64)(unsafe.Add(a, uint32(v)))
	ah = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ah^-1) == 0 {
		goto a
	}
i:
	V = *(*int32)(unsafe.Add(a, _consts[3]))
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(c)>>9)))) = uint8(W)
a:
	aw = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(f)+8)) = aw
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto b
	}
	X = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if w == X {
		goto b
	}
	if uint32(c) < uint32(w) {
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	x = int32(uint32(c) >> 5)
	y = Y + x&134217472 + x&224
	ai = *(*int64)(unsafe.Add(a, uint32(y)))
	aj = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ai&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aj^-1) == 0 {
		goto b
	}
j:
	Z = *(*int32)(unsafe.Add(a, _consts[3]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c)>>9)))) = uint8(aa)
b:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	z = Fn2516(m, ab, 6)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	A = z + ad
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = ac + 413
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	F = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(z)
	ak = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	am = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn1715(m, b+96, b+64, b+48, b+32)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto k
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto e
	}
	if j&2147483519 == 67 {
		goto e
	}
	ax = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ax) != 0) != 0 {
		k = i
		goto l
	}
e:
	k = b
l:
	ar = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
m:
	m.G0 = b + 2176
	return
d:
	return
f:
	O = Fn2538(m, n, 37)
	a = m.M
	c = O
	goto g
k:
	at = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto m
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, w, x, i, j, h, e, y, z, A, B, c int32
	var C, k, f, l, D, E int32
	var d, n, o, F, G, H, I, p, J, K, L, g, q, N, O, P int64
	var Q, R int64
	var S, r float64
	s = m.G0
	b = s - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+208)) < 131073 {
		goto b
	}
	Fn936(m, b+208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == d {
		goto d
	}
	if n != 7 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(S) != 0 {
		goto c
	}
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
e:
	m.G0 = b + 2256
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn1716(m, b+192, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[7]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8])))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if uint32(y) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[8]))) = e + j
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	A = 72
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(e)>>4)))) = uint8(A)
	c = e
g:
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	f = k + c
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	l = c + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	base.MemoryFill(m, k+l, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(x+c))) = 0
	r = base.F64_convert_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = r
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	Fn1118(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	R = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn2481(m, l0, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto e
f:
	B = Fn2538(m, j, 72)
	a = m.M
	c = B
	goto g
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn936(m, b+176)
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
	Fn1659(m, b+160, b+48)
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
	Fn1715(m, b+128, b+32, b+16, b)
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
	Fn2647(m, b+144, b+96, 112352, 1478168)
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
	Fn1726(m, b+160, b+80, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, b, R, S, T, U, q, r, j, f, V, W, X, Y, e, s int32
	var Z, g, t, aa, u, ab, k, v, w, ac, ad, x, ae, y, af, z int32
	var ag, l, A, B, ah, C, ai, aj, ak, n, o, p, al int32
	var am, an, D, E, F, G, H, h, I, ao, ap, aq, ar, J, K, L int64
	var N, O, i, P, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var c, aE, d, aF float64
	Q = m.G0
	b = Q - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+160)) < 131073 {
		goto d
	}
	Fn936(m, b+160)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	Fn682(m, b+144, l1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	U = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[7]))))
	j = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(V) <= uint32(f) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = f + r
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = 72
	*(*uint8)(unsafe.Add(a, uint32(W+int32(uint32(f)>>4)))) = uint8(X)
	e = f
l:
	s = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Z + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = U
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	am = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	t = b + 80
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	D = *(*int64)(unsafe.Add(a, uint32(t)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto n
	}
	G = F
o:
	h = G
e:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	x = ad + e
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	if h == 0 {
		goto p
	}
	I = h
q:
	*(*int64)(unsafe.Add(a, uint32(x+ac)+16)) = I
	ae = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if ae != 0 {
		goto f
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(aE) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
r:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	y = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(y)))
	J = *(*int64)(unsafe.Add(a, uint32(y)+8))
	K = J + -1
	if 3 < uint64(K) {
		goto c
	}
	switch base.I32_wrap_i64(K) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	L = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(L) {
		goto t
	}
	N = L
u:
	i = N
g:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ah + e
	*(*int32)(unsafe.Add(a, uint32(C))) = 2
	if i == 0 {
		goto v
	}
	P = i
w:
	*(*int64)(unsafe.Add(a, uint32(C+8)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(e)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ai == 0 {
		goto x
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	Fn1564(m, b+96, b+48, 87960, b+32, 1134944, 1)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto y
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto h
	}
	if o&2147483519 == 67 {
		goto h
	}
	aF = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aF) != 0) != 0 {
		p = n
		goto z
	}
h:
	p = b
z:
	aA = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aB
A:
	m.G0 = b + 2208
	return
a:
	return
k:
	Y = Fn2538(m, r, 72)
	a = m.M
	e = Y
	goto l
b:
	h = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
m:
	if base.F64_ge(c, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
B:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	w = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
C:
	h = base.I64_extend_i32_u(w) | -2212217395085312
	goto e
n:
	G = 9221120237041090560
	goto o
i:
	aa = 0
	u = Fn2516(m, aa, 4)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	k = u + ab
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto D
	}
	v = 2
E:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	w = u
	goto C
D:
	v = 1
	goto E
p:
	I = -2243003720663040
	goto q
f:
	ao = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	goto r
c:
	i = J<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto g
s:
	if base.F64_ge(d, float64(0)) == 0 {
		goto F
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
F:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	B = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
G:
	i = base.I64_extend_i32_u(B) | -2212217395085312
	goto g
t:
	N = 9221120237041090560
	goto u
j:
	af = 0
	z = Fn2516(m, af, 4)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	l = z + ag
	O = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(d, float64(0))
	if uint64(O) < 4294967296 {
		goto H
	}
	A = 2
I:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = A
	B = z
	goto G
H:
	A = 1
	goto I
v:
	P = -2243003720663040
	goto w
x:
	Fn2536(m, 42, 67584)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aC = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aD
	goto A
}
func Fn713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var G, b, H, I, J, s, K, t, u, i, e, L, N, O, P, f int32
	var Q, R, g, v, w, x, y, h, S, z, T, U, c, V, d, j int32
	var A, k, W, X, Y, l, n, o, Z, aa, B, C, ab, ac, ad, ae int32
	var p, q, r, af int32
	var ag, ah, ai, D, E, aj, F, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay int64
	var az, aA, aB float64
	G = m.G0
	b = G - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+176)) < 131073 {
		goto b
	}
	Fn936(m, b+176)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	Fn682(m, b+160, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ah
	s = b + 128
	K = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	i = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	L = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if uint32(L) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = e + u
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(e)>>4)))) = uint8(O)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(f)
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	g = R + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	v = f + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	az = *(*float64)(unsafe.Add(a, uint32(b)+128))
	h = y + base.I32_trunc_sat_f64_u(az)
	aA = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = aA
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(ai)
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	if z != 0 {
		goto h
	}
	T = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[34])))
	j = Fn2607(m, d, d)
	a = m.M
	A = d << 3
	if A == T {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+W, k+99928, A)
i:
	if d < 1 {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 99928
	n = X
	o = Y
k:
	D = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if D&-8796093022208 != -1618481116086272 {
		B = o
		goto l
	}
	Z = Fn2616(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(Z)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	Fn2613(m, j, n, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aa
l:
	C = n + 1
	if d != C {
		l = l + 8
		n = C
		o = B
		goto k
	}
j:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(j)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	ak = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	Fn1489(m, b+96, b+80, 1063736, b+64)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ac == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	Fn1564(m, b+144, b+48, 87960, b+32, 1262672, 1)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ae == 0 {
		goto o
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto c
	}
	if q&2147483519 == 67 {
		goto c
	}
	aB = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aB) != 0) != 0 {
		r = p
		goto p
	}
c:
	r = b
p:
	av = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aw
q:
	m.G0 = b + 2224
	return
a:
	return
d:
	P = Fn2538(m, u, 7)
	a = m.M
	f = P
	goto e
f:
	x = v
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(z)
	goto m
n:
	Fn2536(m, 42, 67584)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ax = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
	goto q
}
func Fn728(m *base.Module, l0 int32, l1 int32) {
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
	Fn936(m, b+80)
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
	Fn2647(m, b+64, b+32, 72696, 1309544)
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
	Fn2647(m, b+64, b+16, 72696, 1309616)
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
	Fn2647(m, b+64, b, 72696, 1309688)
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
	l = Fn2522(m, b+48)
	a = m.M
	if l == 0 {
		c = g
		goto a
	}
	goto c
	goto c
}
func Fn738(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, J, c, l, K, s, t, u, v, w, x, L, y int32
	var N, z, O, A, B, P, Q, R, h int32
	var n, o, i, S, d, C, p, D, e, E, q, F, f, T, j float64
	var r, k, U, V, g, W, X int64
	G = m.G0
	b = G - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+48)) < 131073 {
		goto c
	}
	Fn936(m, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
c:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	c = J + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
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
	o = *(*float64)(unsafe.Add(a, uint32(c)+2248))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2256)))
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
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	i = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = i
	if k == 1 {
		d = i
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	Fn1034(m, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = S
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(u)
	v = t << (uint(u) % 32)
	e = base.F64_convert_i32_s(v)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		x = v
		goto i
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto j
	}
	E = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), E)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto k
	}
	F = q
l:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
j:
	x = w
i:
	if x&261888 != 0 {
		f = i
		g = k
		goto b
	}
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = 4643211215818981376
	f = i
	g = k
b:
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = f
	y = base.I32_wrap_i64(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = uint8(y)
	if uint64(g) < 3 {
		j = f
		h = y
		goto a
	}
	N = 0
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if z == N {
		goto e
	}
	if uint32(l1) < uint32(z) {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, _consts[4]))
	A = int32(uint32(l1) >> 5)
	B = O + A&134217472 + A&224
	W = *(*int64)(unsafe.Add(a, uint32(B)))
	X = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if W&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(X^-1) == 0 {
		goto e
	}
m:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l1)>>9)))) = uint8(Q)
e:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))))
	T = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	j = T
	h = R
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(h) & 255
	m.G0 = b + 2096
	return
d:
	return
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto n
	}
	C = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto o
	}
	D = p
p:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
n:
	t = s
	goto h
o:
	D = base.F64_add(p, C)
	goto p
k:
	F = base.F64_add(q, E)
	goto l
}
func Fn794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, f, e, w, x, c, h, g, y, z, A, i int32
	var B, C, D int32
	var j, E, F, k, G, H, l, d, n, o, I, J, K, L, N, p int64
	var q, O, P, Q, R, S, T int64
	var U, V, W, r, X float64
	s = m.G0
	b = s - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+160)) < 131073 {
		goto c
	}
	Fn936(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn2647(m, b+128, b+80, 82648, 1174256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+128))
	k = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	*(*float64)(unsafe.Add(a, uint32(l1))) = U
	f = base.I32_wrap_i64(k)
	if f != 33 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	e = b + 112
	w = 0
	x = m.G0
	c = x - 48
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(b+64)))
	g = h + base.I32_trunc_sat_f64_u(V)
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if y == w {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if z != 0 {
		goto h
	}
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
b:
	o = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	I = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	i = base.I32_wrap_i64(o)
	if i == 33 {
		goto i
	}
	if i != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665131079630323712
d:
	m.G0 = c + 48
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	B = Fn2628(m, b+48, 7664, 6)
	a = m.M
	r = base.F64_convert_i32_s(B)
k:
	if base.F64_eq(r, float64(0)) != 0 {
		goto e
	}
	p = 4679816156930899968
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn1123(m, b+128, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_eq(X, float64(0)) != 0 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn2647(m, b+144, b, 73920, 1174328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
l:
	m.G0 = b + 2208
	return
a:
	return
f:
	r = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67))
	goto k
h:
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+A)))
	if d == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2517(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665148671816368128
	goto d
i:
	J = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	Fn1316(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	W = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto l
}
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn936(m, b+80)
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
	Fn777(m, b+2128, b, b+48)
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
	Fn781(m, b+64, b, b+16)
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
	o = Fn2522(m, b+32)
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
	q = Fn2522(m, b)
	a = m.M
	if q == 0 {
		goto e
	}
	goto c
	goto c
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn936(m, b+128)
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
	l = Fn2628(m, b+80, 90248, 15)
	a = m.M
	if l != 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	n = Fn2628(m, b+64, 84832, 5)
	a = m.M
	if n != 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	o = Fn2628(m, b+48, 84816, 7)
	a = m.M
	if o == 0 {
		goto f
	}
d:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	f = p + l1
	K = *(*float64)(unsafe.Add(a, uint32(f)+1416))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = K
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1424)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	Fn798(m, b+96, b, b+32)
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
func Fn809(m *base.Module, l0 int32, l1 int32) {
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
	Fn936(m, b+96)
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
	Fn2647(m, b+64, b+48, 328, 1119896)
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
	Fn2647(m, b+80, b+16, 67664, 1119968)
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
	r = Fn2522(m, b+32)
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
	t = Fn2522(m, b)
	a = m.M
	d = base.B2i32(t == 0)
	goto e
}
func Fn850(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn936(m, b+208)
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
	Fn837(m, b+192, b, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+176, b+112, 82136, 1286000)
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
	Fn2474(m, b+160, b+96, b+80, b+64, b+48, b+32)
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
func Fn852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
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
	Fn936(m, b+208)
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
	Fn837(m, b+192, b, b+128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2647(m, b+176, b+112, 82168, 1286720)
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
	Fn2474(m, b+160, b+96, b+80, b+64, b+48, b+32)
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
func Fn855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn936(m, b+176)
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
	Fn2647(m, b+160, b+112, 87808, 1288880)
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
	Fn837(m, b+128, b, b+64)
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
	Fn856(m, b+160, b+48, b+32)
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
func Fn886(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s int32
	var g, e, t, u, v, w, x, c, y, z, A, B int64
	var d, h, C, f, i, j, D float64
	k = m.G0
	b = k - 2128
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+64)) < 131073 {
		goto e
	}
	Fn936(m, b+64)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = d
	if 1 < uint64(e+-1) {
		goto g
	}
	h = float64(0)
	if base.F64_gt(d, h)|base.F64_lt(d, h) == 1 {
		goto f
	}
	f = d
	c = e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	if 1 < uint64(c+-1) {
		goto h
	}
	i = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	m.G0 = b + 2128
	return
a:
	return
f:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn2647(m, l0, b+32, 87808, 1152008)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = base.F64_convert_i32_u(base.B2i32(x == 1) & base.F64_eq(C, float64(7)))
	c = 2
	goto b
g:
	if e == 0 {
		f = d
		c = 0
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	o = Fn2522(m, b+48)
	a = m.M
	if o == 0 {
		f = d
		c = e
		goto b
	}
	goto f
c:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn2647(m, b+2112, b, 87880, 1152080)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+2112))
	s = *(*int32)(unsafe.Add(a, uint32(b)+2120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(s != 7) | base.B2i32(base.I32_trunc_sat_f64_u(D) != 0))
	goto d
h:
	if c == 0 {
		goto d
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	q = Fn2522(m, b+16)
	a = m.M
	if q == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn915(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var V, c, d, t, l, n, b, u, e, v, o, h, w, x, y, z int32
	var i, f, W, g, X, A, B, Y, C, Z, D, E, aa, F, ab, G int32
	var H, ac, I, ad, p, J, j, K, L, ae, N, af, O int32
	var k, P, Q, R, q, r, ag, s, S, T, U int64
	V = m.G0
	c = V - 16
	m.G0 = c
	d = l1 - l0
	if uint32(d) <= 7 {
		goto a
	}
	t = 1
	l = int32(uint32(d)>>(uint(t)%32))&2147483646 + l0
	n = l + -1
	if uint32(l+t) < uint32(n) {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = 1
	P = 0
	Q = base.I64_extend_i32_u(d)
	e = (64 - base.I32_wrap_i64(base.I64_clz(Q+-1))) & 65535
	if e <= 63 {
		goto c
	}
	q = 0
	r = k << (uint(base.I64_extend_i32_u(e)) % 64)
b:
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	if b == 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)))
	v = b & 3
	o = n
	s = Q
	h = u + b*n
d:
	w = 0
	S = s<<13 ^ s
	T = int64(uint64(S)>>7) ^ S
	U = T<<17 ^ T
	x = base.I32_wrap_i64(U & (ag + 4294967295))
	if uint32(x) < uint32(d) {
		goto e
	}
	y = d
f:
	z = u + (l0+x-y)*b
	if uint32(b) < 4 {
		J = w
		goto g
	}
	i = 0
h:
	f = h + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	g = z + i
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(W)
	A = 1
	B = f + A
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	C = g + A
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(Y)
	D = 2
	E = f + D
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	F = g + D
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	*(*uint8)(unsafe.Add(a, uint32(E))) = uint8(ab)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(aa)
	G = 3
	H = f + G
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	I = g + G
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(ac)
	p = i + 4
	if b&-4 != p {
		i = p
		goto h
	}
	if v == 0 {
		goto i
	}
	J = p
g:
	j = J
	K = v
j:
	L = h + j
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = z + j
	af = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(af)
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(ae)
	O = K + -1
	if O != 0 {
		j = j + 1
		K = O
		goto j
	}
i:
	if base.B2i32(uint32(l) < uint32(o)) == 0 {
		o = o + 1
		s = U
		h = h + b
		goto d
	}
a:
	m.G0 = c + 16
	return
c:
	if e == 0 {
		q = k
		r = P
		goto b
	}
	R = base.I64_extend_i32_u(e)
	q = k << (uint(R) % 64)
	r = int64(uint64(k)>>(uint(base.I64_extend_i32_u(0-e))%64)) | P<<(uint(R)%64)
	goto b
e:
	y = w
	goto f
}
func Fn948(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, d, s, e, t, f, u, v, w, g, x int32
	var y int32
	var z, A, B, C, D, E, F, G, h, c, H, I, J, i, K, L int64
	var j int64
	var N, k, l float64
	n = m.G0
	b = n - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+176)) < 131073 {
		goto c
	}
	Fn936(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn1154(m, b+160, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+160))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	Fn1519(m, b+144, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = G
	d = 0
	s = *(*int32)(unsafe.Add(a, _consts[41]))
	e = Fn2516(m, d, 6)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + t
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(f))) = s + 20
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(e)
	h = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn1266(m, b+128, b+48, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(i+-1) {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2224
	return
a:
	return
b:
	w = *(*int32)(unsafe.Add(a, _consts[42]))
	g = w + base.I32_trunc_sat_f64_u(N)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	y = x & 254
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(y)
	goto d
e:
	if i == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	v = Fn2522(m, b)
	a = m.M
	if v != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, k, l, n, o, g, d, w, x, y, z, c int32
	var A, p, e, q, B, C, D, h, i, j int32
	var E, F, G, r, H, I, J, K, L, f, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y int64
	var Z, aa float64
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
	Fn936(m, b+224)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	v = 0
	E = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	F = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = F
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = k + l1
	G = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	Z = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Z
	n = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[7]))))
	g = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = d + o
	x = *(*int32)(unsafe.Add(a, _consts[10]))
	y = 72
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
e:
	A = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	e = p + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = 0
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	Fn1576(m, b+160, b+112, b+96, b+80)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn1715(m, b+144, b+64, b+48, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto c
	}
	if i&2147483519 == 67 {
		goto c
	}
	aa = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aa) != 0) != 0 {
		j = h
		goto g
	}
c:
	j = b
g:
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
h:
	m.G0 = b + 2272
	return
a:
	return
d:
	z = Fn2538(m, o, 72)
	a = m.M
	c = z
	goto e
f:
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto h
}
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn936(m, b+224)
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
	j = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[7]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(w) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = e + k
	x = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn1118(m, b+176, b+96, b+80)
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
	Fn1118(m, b+112, b+64, b+48)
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
	Fn1576(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	z = Fn2538(m, k, 72)
	a = m.M
	d = z
	goto d
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn936(m, a+208)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
a:
	g = 0
	k = *(*int64)(unsafe.Add(b, _consts[45]))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	h = 8
	l = *(*int64)(unsafe.Add(b, _consts[46]))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = *(*int64)(unsafe.Add(b, _consts[47]))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = n
	o = *(*int64)(unsafe.Add(b, _consts[48]))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	r = *(*int64)(unsafe.Add(b, _consts[39]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, _consts[40]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = p
	Fn1154(m, a+160, a+112, a+96)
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
	Fn2475(m, l0, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 2256
		return
	}
b:
	return
}
func Fn971(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, i, q, H, I, J, K, r, s, j, f, L, N int32
	var O, P, g, Q, R, h, t, u, v, d, S, w, T, U, c, V int32
	var e, k, x, l, W, X, Y, n, o, p, Z, aa, y, z, ab int32
	var ac, ad, ae, af float64
	var A, ag, ah, ai, aj, ak, al, am, B, C, an, D, ao, ap, aq int64
	E = m.G0
	b = E - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+144)) < 131073 {
		goto b
	}
	Fn936(m, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	q = i + l1
	ac = *(*float64)(unsafe.Add(a, uint32(q)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ac
	A = int64(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	ag = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn1724(m, b+128, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	Fn2647(m, b+96, b+48, 4392, 1050984)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	ad = *(*float64)(unsafe.Add(a, uint32(b)+96))
	al = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Fn2647(m, b+96, b+32, 4384, 1051056)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+96))
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	K = 2
	r = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[7]))))
	j = r * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8])))
	L = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if uint32(L) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[8]))) = f + s
	N = *(*int32)(unsafe.Add(a, _consts[10]))
	O = 7
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(f)>>4)))) = uint8(O)
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	h = R + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(K)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Q)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	t = g + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto e
	}
	v = u
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v
	af = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = i + base.I32_trunc_sat_f64_u(af)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(am)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ae
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ad
	S = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(S)
	w = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[49])))
	if w != 0 {
		goto g
	}
	T = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[50])))
	k = Fn2607(m, e, e)
	a = m.M
	x = e << 3
	if x == T {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*int32)(unsafe.Add(a, uint32(l+k)+4))
	base.MemoryCopy(m, l+W, l+64888, x)
h:
	if e < 1 {
		goto i
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 64888
	o = X
	p = Y
j:
	B = *(*int64)(unsafe.Add(a, uint32(p+n)))
	if B&-8796093022208 != -1618481116086272 {
		y = p
		goto k
	}
	Z = Fn2616(m, base.I32_wrap_i64(B))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(Z)
	C = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	Fn2613(m, k, o, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aa
k:
	z = o + 1
	if e != z {
		n = n + 8
		o = z
		p = y
		goto j
	}
i:
	m.G0 = c + 32
	D = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(k)
	ao = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn1489(m, b+96, b+16, 1050264, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
l:
	m.G0 = b + 2192
	return
a:
	return
c:
	P = Fn2538(m, s, 7)
	a = m.M
	g = P
	goto d
e:
	v = t
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(w)
	goto l
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, i, j, k, l, n, o, p, q, r, s, t, u, v int32
	var w int32
	var c, x, y, e, z, A, B, C int64
	var D, E, f, g float64
	_ = p
	h = m.G0
	b = h - 4160
	m.G0 = b
	d = 33030144
	if uint32(d) <= uint32(b+64) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+64)) < 131073 {
		goto c
	}
	Fn936(m, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	k = 0
	*(*int32)(unsafe.Add(a, _consts[51])) = k
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn978(m, b+2112, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	if uint32(d) <= uint32(b+2112) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+2112)) < 131073 {
		goto d
	}
	Fn936(m, b+2112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	*(*float64)(unsafe.Add(a, _consts[52])) = D
	p = 0
	*(*int64)(unsafe.Add(a, _consts[53])) = 3
	E = *(*float64)(unsafe.Add(a, _consts[54]))
	if 33030144 <= uint32(b+2112) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+2112)) < 131073 {
		goto e
	}
	Fn936(m, b+2112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(E), int32(1))
	a = m.M
	s = 0
	*(*int32)(unsafe.Add(a, _consts[55])) = s
	Fn979(m, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Fn979(m, l0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if 1 < uint64(e+-1) {
		goto g
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto b
	}
f:
	m.G0 = b + 4160
	return
a:
	return
b:
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn2534(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if e == 0 {
		goto f
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	v = Fn2522(m, b+16)
	a = m.M
	if v == 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1002(m *base.Module, l0 int64) {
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
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(v) < uint32(aa) {
		w = u
		goto l
	}
c:
	ab = Fn2575(m, i, t)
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
	ah = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(e) < uint32(ah) {
		d = K
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[56]))
	if uint32(ai) <= uint32(e) {
		d = K
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[57]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>3)&536870910))))
	d = ak
e:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[58]))
	if d == f {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[59]))
	L = al + d<<2
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[60]))
	o = *(*int32)(unsafe.Add(a, _consts[61]))
	ao = *(*int32)(unsafe.Add(a, _consts[62]))
	if o != ao {
		g = N
		p = o
		goto o
	}
	ap = 0
	O = o<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[62])) = O
	P = Fn932(m, N, O<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[60])) = P
	aq = *(*int32)(unsafe.Add(a, _consts[61]))
	g = P
	p = aq
o:
	ar = 0
	h = p + 1
	*(*int32)(unsafe.Add(a, _consts[61])) = h
	*(*int32)(unsafe.Add(a, uint32(g+p<<2))) = f
	as = *(*int32)(unsafe.Add(a, _consts[62]))
	if h != as {
		S = g
		q = h
		goto p
	}
	at = 0
	Q = h<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[62])) = Q
	R = Fn932(m, g, Q<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[60])) = R
	au = *(*int32)(unsafe.Add(a, _consts[61]))
	S = R
	q = au
p:
	*(*int32)(unsafe.Add(a, _consts[61])) = q + 1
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
	Fn2517(m, c, l0)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	X = aA
s:
	I = base.I32_wrap_i64(X)
	if uint32(I) < 3 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn2548(m, av, I)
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
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G) < uint32(ae) {
		H = F
		goto u
	}
g:
	af = Fn2575(m, k, E)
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
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A) < uint32(ac) {
		B = z
		goto w
	}
h:
	ad = Fn2575(m, j, y)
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
func Fn1006(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, e, f, g, h, s, t, u, v, w int32
	var i, x, y, z int32
	var c, j, k, d, A, B, C, D, E, F int64
	_, _, _ = s, v, x
	l = m.G0
	b = l - 608
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	if n != 0 {
		goto a
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[64]))
	*(*int32)(unsafe.Add(a, _consts[64])) = p + 1
	*(*int32)(unsafe.Add(a, _consts[65])) = o
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[66]))
	if r == q {
		goto a
	}
	e = 0
	*(*int32)(unsafe.Add(a, _consts[67])) = 1
	*(*int32)(unsafe.Add(a, _consts[68])) = l1
	*(*int32)(unsafe.Add(a, _consts[66])) = e
	f = b + 48
	g = 33846288
	h = 512
	base.MemoryCopy(m, f, g, h)
	Fn2546(m, e)
	a = m.M
	base.MemoryCopy(m, g, f, h)
	*(*int32)(unsafe.Add(a, _consts[67])) = e
a:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[63]))
	*(*int32)(unsafe.Add(a, _consts[63])) = t + 1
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
	A = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn1751(m, b+560, b+32, b+16, b, 2, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[63]))
	i = w + -1
	*(*int32)(unsafe.Add(a, _consts[63])) = i
	if i != 0 {
		goto e
	}
	x = 0
	*(*int32)(unsafe.Add(a, _consts[63])) = 1
	C = *(*int64)(unsafe.Add(a, _consts[52]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	Fn1040(m, b+592)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	z = 0
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, _consts[53])) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, _consts[52])) = F
	*(*int32)(unsafe.Add(a, _consts[63])) = z
e:
	m.G0 = b + 608
	return
c:
	k = 9221120237041090560
	goto d
b:
	return
}
func Fn1035(m *base.Module, l0 int32, l1 int32) {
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
	l = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[7]))))
	i = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if uint32(C) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8]))) = f + n
	D = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn1121(m, b+64, b+32)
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
	Fn2621(m, b+80, d, b)
	a = m.M
	goto g
e:
	F = Fn2538(m, n, 72)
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
	L = Fn2522(m, b+16)
	a = m.M
	if L == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn1042(m *base.Module, l0 int32, l1 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[71]))
	G = ak + l1
	r = *(*int32)(unsafe.Add(a, _consts[72]))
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
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	if am != 0 {
		goto n
	}
	Fn2540(m)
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
	P = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	N = *(*int32)(unsafe.Add(a, _consts[71]))
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[74])) = 195
	aU = 0
	*(*float64)(unsafe.Add(a, _consts[73])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[72])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[75]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[7]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aZ = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[77]))
	ay = Fn2510(m, ax, 33561962, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aV = *(*int64)(unsafe.Add(a, _consts[78]))
	aW = *(*int64)(unsafe.Add(a, _consts[79]))
	Q = aV + aW
	A = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aX = *(*int64)(unsafe.Add(a, _consts[81]))
	if aX < 51 {
		C = A
		goto y
	}
	aY = *(*int64)(unsafe.Add(a, _consts[82]))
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
	V = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn2560(m, i, 0)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[75]))))
	ap = Fn2558(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[7]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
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
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if aG != 0 {
		goto L
	}
	Fn2540(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a4 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a4) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[77]))
	aS = Fn2510(m, aR, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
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
	a0 = *(*int64)(unsafe.Add(a, _consts[78]))
	a1 = *(*int64)(unsafe.Add(a, _consts[79]))
	Z = a0 + a1
	D = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	a2 = *(*int64)(unsafe.Add(a, _consts[81]))
	if a2 < 51 {
		F = D
		goto P
	}
	a3 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn2560(m, j, 0)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[75]))))
	aJ = Fn2558(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn1043(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[83]))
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
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	if al != 0 {
		goto o
	}
	Fn2540(m)
	a = m.M
	goto f
m:
	Fn2536(m, 45, 30904)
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
	Q = *(*float64)(unsafe.Add(a, _consts[84]))
	if base.F64_eq(Q, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+A, P+base.I32_trunc_sat_f64_u(Q), r)
g:
	*(*int64)(unsafe.Add(a, _consts[85])) = 195
	aS = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	goto d
n:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[75]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[7]))))
	w = N * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	ay = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(ay) <= uint32(f) {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = f + n
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[10]))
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
	av = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = av
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aY = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aw = *(*int32)(unsafe.Add(a, _consts[77]))
	ax = Fn2510(m, aw, 33561962, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto x
z:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = e + l
	aq = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aU = *(*int64)(unsafe.Add(a, _consts[78]))
	aV = *(*int64)(unsafe.Add(a, _consts[79]))
	R = aU + aV
	B = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aW = *(*int64)(unsafe.Add(a, _consts[81]))
	if aW < 51 {
		D = B
		goto A
	}
	aX = *(*int64)(unsafe.Add(a, _consts[82]))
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
	W = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, R)
	a = m.M
L:
	if uint32(i) < 8193 {
		goto M
	}
	an = Fn2560(m, i, 0)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[75]))))
	ao = Fn2558(m, t)
	a = m.M
	if ao == 0 {
		goto y
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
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
	aF = *(*int32)(unsafe.Add(a, _consts[2]))
	if aF != 0 {
		goto N
	}
	Fn2540(m)
	a = m.M
	goto h
O:
	k = z
	goto a
P:
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aP
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a3 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a3) >> 20)
	aQ = *(*int32)(unsafe.Add(a, _consts[77]))
	aR = Fn2510(m, aQ, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = h + o
	aK = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aZ = *(*int64)(unsafe.Add(a, _consts[78]))
	a0 = *(*int64)(unsafe.Add(a, _consts[79]))
	aa = aZ + a0
	E = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	a1 = *(*int64)(unsafe.Add(a, _consts[81]))
	if a1 < 51 {
		G = E
		goto R
	}
	a2 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	af = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, aa)
	a = m.M
ac:
	if uint32(j) < 8193 {
		goto ad
	}
	aH = Fn2560(m, j, 0)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[75]))))
	aI = Fn2558(m, x)
	a = m.M
	if aI == 0 {
		goto P
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[7]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aJ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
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
func Fn1051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aq, ar, as, n, I, J, t, K, L, N, b, at, d, i, au, av int32
	var aw, u, ax, o, v, e, ay, az, aA, aB, aC, w, aD, aE, aF, aG int32
	var O, p, x, f, aH, aI, aJ, aK, aL, aM, aN, g, j, aO, aP, aQ int32
	var y, aR, q, z, h, aS, aT, aU, aV, aW, A, aX, aY, aZ, a0, k int32
	var P, B, Q, R, a1, a2, a3, S, T, U, l int32
	var a4, c, V, W, X float64
	var a5, a6, Y, C, a7, a8, Z, aa, D, ab, E, ac, ad, r, ae, af int64
	var ag, a9, ba, bb, ah, F, bc, bd, ai, aj, G, ak, H, al, am, s int64
	var an, ao, ap, be int64
	_, _, _, _, _, _, _, _, _ = as, av, aD, aG, aP, aX, a0, a1, a2
	aq = l0
	ar = l1
	as = 0
	n = *(*int32)(unsafe.Add(a, _consts[86]))
	I = n + 1
	J = I * 24
	t = *(*int32)(unsafe.Add(a, _consts[87]))
	if t < J {
		goto h
	}
	a4 = *(*float64)(unsafe.Add(a, _consts[88]))
	X = a4
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[86])) = I
	a3 = *(*int32)(unsafe.Add(a, _consts[1]))
	S = n*24 + base.I32_trunc_sat_f64_u(X)
	T = 2147483647
	if uint32(S) < uint32(T) {
		goto j
	}
	U = T
k:
	l = a3 + U
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+1)) = uint8(ar)
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(aq)
	return n
h:
	if t != 0 {
		goto l
	}
	c = float64(8192)
m:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	N = base.I32_trunc_sat_f64_s(c)
n:
	b = N
o:
	if b < J {
		b = b << 1
		goto o
	}
	if uint32(b) < 8193 {
		goto p
	}
	at = m.G0
	d = at - 32
	m.G0 = d
	i = b
e:
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	if au != 0 {
		goto q
	}
	Fn2540(m)
	a = m.M
	goto e
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto r
	}
	K = 2147483647
s:
	if base.F64_ne(c, c) != 0 {
		goto t
	}
	L = K
u:
	N = L
	goto n
l:
	c = base.F64_convert_i32_s(t)
	goto m
r:
	K = -2147483648
	goto s
t:
	L = 0
	goto u
a:
	P = 2147483647
	if uint32(k) < uint32(P) {
		goto v
	}
	B = P
w:
	V = base.F64_convert_i32_u(B)
	W = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(W, float64(0)) != 0 {
		goto f
	}
	Q = n * 24
	if Q == 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, R+B, R+base.I32_trunc_sat_f64_u(W), Q)
f:
	*(*int64)(unsafe.Add(a, _consts[89])) = 195
	a1 = 0
	*(*float64)(unsafe.Add(a, _consts[88])) = V
	*(*int32)(unsafe.Add(a, _consts[87])) = b
	X = V
	goto i
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[75]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[7]))))
	x = O * 12
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aH) <= uint32(f) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = f + p
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(f)>>4)))) = uint8(aK)
	if p == aI {
		k = f
		goto a
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aM+f, aL, p)
	k = f
	goto a
y:
	k = w
	goto a
z:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a9) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[77]))
	aG = Fn2510(m, aF, 33561962, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = e + o
	az = *(*int32)(unsafe.Add(a, _consts[10]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(e)>>4)))) = uint8(aA)
	if o == 0 {
		w = e
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aC+e, aB, o)
	w = e
	goto b
q:
	av = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[78]))
	a6 = *(*int64)(unsafe.Add(a, _consts[79]))
	Y = a5 + a6
	C = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	a7 = *(*int64)(unsafe.Add(a, _consts[81]))
	if a7 < 51 {
		E = C
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[82]))
	Z = a8 << 1
	aa = 134217728
	if Z < aa {
		goto C
	}
	D = aa
D:
	if C < D {
		goto E
	}
	ab = C
F:
	E = ab
B:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(ad) < uint64(ac) {
		goto G
	}
	r = 0
H:
	ae = 1048576
	if uint64(ae) < uint64(r) {
		goto I
	}
	af = ae
J:
	if uint64(r) < uint64(E) {
		goto K
	}
	ag = E
L:
	if Y < ag {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Y)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	aw = Fn2560(m, i, 0)
	a = m.M
	w = aw
	goto b
C:
	D = Z
	goto D
E:
	ab = D
	goto F
G:
	r = int64(uint64(ac-ad) >> 2)
	goto H
I:
	af = r
	goto J
K:
	ag = af
	goto L
N:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[75]))))
	ax = Fn2558(m, u)
	a = m.M
	if ax == 0 {
		goto z
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	v = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(ay) <= uint32(e) {
		i = o
		goto e
	}
	goto A
x:
	aN = m.G0
	g = aN - 32
	m.G0 = g
	j = p
g:
	aO = *(*int32)(unsafe.Add(a, _consts[2]))
	if aO != 0 {
		goto O
	}
	Fn2540(m)
	a = m.M
	goto g
P:
	k = A
	goto a
Q:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	be = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(be) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[77]))
	a0 = Fn2510(m, aZ, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = h + q
	aT = *(*int32)(unsafe.Add(a, _consts[10]))
	aU = -2
	*(*uint8)(unsafe.Add(a, uint32(aT+int32(uint32(h)>>4)))) = uint8(aU)
	if q == 0 {
		A = h
		goto c
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aW+h, aV, q)
	A = h
	goto c
O:
	aP = 0
	ba = *(*int64)(unsafe.Add(a, _consts[78]))
	bb = *(*int64)(unsafe.Add(a, _consts[79]))
	ah = ba + bb
	F = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	bc = *(*int64)(unsafe.Add(a, _consts[81]))
	if bc < 51 {
		H = F
		goto S
	}
	bd = *(*int64)(unsafe.Add(a, _consts[82]))
	ai = bd << 1
	aj = 134217728
	if ai < aj {
		goto T
	}
	G = aj
U:
	if F < G {
		goto V
	}
	ak = F
W:
	H = ak
S:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(am) < uint64(al) {
		goto X
	}
	s = 0
Y:
	an = 1048576
	if uint64(an) < uint64(s) {
		goto Z
	}
	ao = an
aa:
	if uint64(s) < uint64(H) {
		goto ab
	}
	ap = H
ac:
	if ah < ap {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, ah)
	a = m.M
ad:
	if uint32(j) < 8193 {
		goto ae
	}
	aQ = Fn2560(m, j, 0)
	a = m.M
	A = aQ
	goto c
T:
	G = ai
	goto U
V:
	ak = G
	goto W
X:
	s = int64(uint64(al-am) >> 2)
	goto Y
Z:
	ao = s
	goto aa
ab:
	ap = ao
	goto ac
ae:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[75]))))
	aR = Fn2558(m, y)
	a = m.M
	if aR == 0 {
		goto Q
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	z = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aS) <= uint32(h) {
		j = q
		goto g
	}
	goto R
v:
	B = k
	goto w
j:
	U = S
	goto k
}
func Fn1053(m *base.Module, l0 int32, l1 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[90]))
	G = (ak + l1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[91]))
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
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	if am != 0 {
		goto n
	}
	Fn2540(m)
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
	P = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[90]))
	N = aU << 3
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[91])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[75]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[7]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aw = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a0 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[77]))
	ay = Fn2510(m, ax, 33561962, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aW = *(*int64)(unsafe.Add(a, _consts[78]))
	aX = *(*int64)(unsafe.Add(a, _consts[79]))
	Q = aW + aX
	A = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aY = *(*int64)(unsafe.Add(a, _consts[81]))
	if aY < 51 {
		C = A
		goto y
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[82]))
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
	V = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn2560(m, i, 0)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[75]))))
	ap = Fn2558(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[7]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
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
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	if aG != 0 {
		goto L
	}
	Fn2540(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a5 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a5) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[77]))
	aS = Fn2510(m, aR, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[10]))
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
	a1 = *(*int64)(unsafe.Add(a, _consts[78]))
	a2 = *(*int64)(unsafe.Add(a, _consts[79]))
	Z = a1 + a2
	D = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	a3 = *(*int64)(unsafe.Add(a, _consts[81]))
	if a3 < 51 {
		F = D
		goto P
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn2560(m, j, 0)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[75]))))
	aJ = Fn2558(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn1061(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[94]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	if ak != 0 {
		goto n
	}
	Fn2540(m)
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
	P = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, O+A, O+base.I32_trunc_sat_f64_u(P), r)
g:
	*(*int64)(unsafe.Add(a, _consts[96])) = 195
	aR = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[94])) = b
	goto d
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[75]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[7]))))
	w = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(ax) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = f + n
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[10]))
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
	au = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aW = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aW) >> 20)
	av = *(*int32)(unsafe.Add(a, _consts[77]))
	aw = Fn2510(m, av, 33561962, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = e + l
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aS = *(*int64)(unsafe.Add(a, _consts[78]))
	aT = *(*int64)(unsafe.Add(a, _consts[79]))
	Q = aS + aT
	B = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aU = *(*int64)(unsafe.Add(a, _consts[81]))
	if aU < 51 {
		D = B
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, _consts[82]))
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
	V = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	am = Fn2560(m, i, 0)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[75]))))
	an = Fn2558(m, t)
	a = m.M
	if an == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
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
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE != 0 {
		goto L
	}
	Fn2540(m)
	a = m.M
	goto h
M:
	k = z
	goto a
N:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a1 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[77]))
	aQ = Fn2510(m, aP, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = h + o
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aX = *(*int64)(unsafe.Add(a, _consts[78]))
	aY = *(*int64)(unsafe.Add(a, _consts[79]))
	Z = aX + aY
	E = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aZ = *(*int64)(unsafe.Add(a, _consts[81]))
	if aZ < 51 {
		G = E
		goto P
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aG = Fn2560(m, j, 0)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[75]))))
	aH = Fn2558(m, x)
	a = m.M
	if aH == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[7]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(aI) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	A = k
	goto t
}
func Fn1063(m *base.Module, l0 int32) int32 {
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
	A = 33777696
f:
	n = *(*int64)(unsafe.Add(a, uint32(A)))
	if l0 != 0 {
		goto g
	}
	B = 33777688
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
	C = Fn2642(m, c+16, c)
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
	F = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[7]))))
	p = F * 12
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	if uint32(am) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8]))) = e + i
	an = *(*int32)(unsafe.Add(a, _consts[10]))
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
	A = 33777680
	goto f
g:
	B = 33777672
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
	ar = Fn2538(m, i, ak)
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
	Fn1060(m, s, d)
	a = m.M
	at = base.B2i32(d == 2)
	if d == 2 {
		goto x
	}
	K = 33777384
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
	N = 33777336
C:
	aD = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aD)
	if d == 2 {
		goto D
	}
	P = 33778232
E:
	if d == 1 {
		goto F
	}
	Q = P
G:
	if d != 0 {
		goto H
	}
	R = 33778220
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
	*(*int64)(unsafe.Add(a, _consts[98])) = 195
	*(*float64)(unsafe.Add(a, _consts[99])) = o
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
	K = 33777368
	goto y
z:
	L = 33777352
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
	P = 33778228
	goto E
F:
	Q = 33778224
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
	aE = Fn2683(m, ad, ae)
	a = m.M
	af = aE
	goto Q
R:
	Z = 0
	goto S
T:
	*(*int64)(unsafe.Add(a, _consts[100])) = 195
	*(*float64)(unsafe.Add(a, _consts[101])) = o
	h = o
	goto a
}
func Fn1065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	X = *(*int32)(unsafe.Add(a, _consts[2]))
	if X == a0 {
		goto d
	}
	Y = int32(uint32(l3) >> 4)
	if uint32(l3) < uint32(X) {
		goto t
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	Z = int32(uint32(l3) >> 5)
	aa = a1 + Z&134217472 + Z&224
	bp = *(*int64)(unsafe.Add(a, uint32(aa)))
	bq = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bp&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bq^-1) == 0 {
		goto u
	}
t:
	a2 = *(*int32)(unsafe.Add(a, _consts[3]))
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(l3)>>9)))) = uint8(a3)
u:
	a4 = *(*int32)(unsafe.Add(a, _consts[10]))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4+Y))))
	switch a5 + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn2561(m, l3, 248)
	a = m.M
d:
	Fn2519(m, l3)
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
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	if R == aS {
		goto f
	}
	S = int32(uint32(l2) >> 4)
	if uint32(l2) < uint32(R) {
		goto z
	}
	aT = *(*int32)(unsafe.Add(a, _consts[4]))
	T = int32(uint32(l2) >> 5)
	U = aT + T&134217472 + T&224
	bm = *(*int64)(unsafe.Add(a, uint32(U)))
	bn = *(*int64)(unsafe.Add(a, uint32(U)+16))
	if bm&(int64(1)<<(uint(base.I64_extend_i32_u(S))%64))&(bn^-1) == 0 {
		goto A
	}
z:
	aU = *(*int32)(unsafe.Add(a, _consts[3]))
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l2)>>9)))) = uint8(aV)
A:
	aW = *(*int32)(unsafe.Add(a, _consts[10]))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW+S))))
	switch aX + -246 {
	case 0, 2:
		goto f
	default:
	}
	Fn2561(m, l2, 248)
	a = m.M
f:
	Fn2519(m, l2)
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
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if x == aA {
		goto a
	}
	y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(x) {
		goto C
	}
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	z = int32(uint32(c) >> 5)
	A = aB + z&134217472 + z&224
	bd = *(*int64)(unsafe.Add(a, uint32(A)))
	be = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if bd&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(be^-1) == 0 {
		goto D
	}
C:
	aC = *(*int32)(unsafe.Add(a, _consts[3]))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>9)))) = uint8(aD)
D:
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(aE+y))))
	if B == 32 {
		goto a
	}
	if B == 246 {
		goto a
	}
	Fn2561(m, c, 32)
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
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if I == aL {
		goto b
	}
	J = int32(uint32(e) >> 4)
	if uint32(e) < uint32(I) {
		goto F
	}
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	K = int32(uint32(e) >> 5)
	L = aM + K&134217472 + K&224
	bj = *(*int64)(unsafe.Add(a, uint32(L)))
	bk = *(*int64)(unsafe.Add(a, uint32(L)+16))
	if bj&(int64(1)<<(uint(base.I64_extend_i32_u(J))%64))&(bk^-1) == 0 {
		goto G
	}
F:
	aN = *(*int32)(unsafe.Add(a, _consts[3]))
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>9)))) = uint8(aO)
G:
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(aP+J))))
	if N == 32 {
		goto b
	}
	if N == 246 {
		goto b
	}
	Fn2561(m, e, 32)
	a = m.M
b:
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = ac
	*(*int64)(unsafe.Add(a, uint32(C))) = ac
	goto k
B:
	*(*int32)(unsafe.Add(a, uint32(s+d)+24)) = l2
	au = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if t == au {
		goto g
	}
	u = int32(uint32(d) >> 4)
	if uint32(d) < uint32(t) {
		goto H
	}
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	v = int32(uint32(d) >> 5)
	w = av + v&134217472 + v&224
	bb = *(*int64)(unsafe.Add(a, uint32(w)))
	bc = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if bb&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(bc^-1) == 0 {
		goto I
	}
H:
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(d)>>9)))) = uint8(ax)
I:
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+u))))
	switch az + -246 {
	case 0, 2:
		goto g
	default:
	}
	Fn2561(m, d, 248)
	a = m.M
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(D+f)+24)) = l3
	aF = 0
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E == aF {
		goto h
	}
	F = int32(uint32(f) >> 4)
	if uint32(f) < uint32(E) {
		goto J
	}
	aG = *(*int32)(unsafe.Add(a, _consts[4]))
	G = int32(uint32(f) >> 5)
	H = aG + G&134217472 + G&224
	bh = *(*int64)(unsafe.Add(a, uint32(H)))
	bi = *(*int64)(unsafe.Add(a, uint32(H)+16))
	if bh&(int64(1)<<(uint(base.I64_extend_i32_u(F))%64))&(bi^-1) == 0 {
		goto K
	}
J:
	aH = *(*int32)(unsafe.Add(a, _consts[3]))
	aI = 1
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(f)>>9)))) = uint8(aI)
K:
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+F))))
	switch aK + -246 {
	case 0, 2:
		goto h
	default:
	}
	Fn2561(m, f, 248)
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
	bl = Fn2638(m, i)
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
	bo = Fn2638(m, j)
	a = m.M
	q = bo
	goto j
r:
	an = 9221120237041090560
	goto s
}
func Fn1071(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, e, o, b, f, U, p, q, V, r, W, h, s, t, X, Y int32
	var u, v, Z, w, x, aa, ab, ac, y, ad, ae, i, af, ag, ah, j int32
	var ai, aj, z, ak, al, am, c, A, B, C, an, ao, ap, D, E, aq int32
	var F, G, ar, as, at, au int32
	var av, d, g float64
	var H, I, J, K, L, k, N, aw, ax, ay, l, O, P, Q, az, n int64
	var aA, aB, R, S int64
	T = m.G0
	e = T - 32
	m.G0 = e
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(av)
	f = o + b
	U = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if U != 0 {
		goto e
	}
	p = f + 8
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	I = H + -1
	if 3 < uint64(I) {
		goto b
	}
	switch base.I32_wrap_i64(I) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	J = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(J) {
		goto k
	}
	K = J
l:
	k = K
f:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(p))) = N
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = N
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	if b == 0 {
		goto a
	}
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if u == Y {
		goto a
	}
	v = int32(uint32(b) >> 4)
	if uint32(b) < uint32(u) {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	w = int32(uint32(b) >> 5)
	x = Z + w&134217472 + w&224
	aw = *(*int64)(unsafe.Add(a, uint32(x)))
	ax = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(v))%64))&(ax^-1) == 0 {
		goto n
	}
m:
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(b)>>9)))) = uint8(ab)
n:
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ac+v))))
	if y == 32 {
		goto a
	}
	if y == 246 {
		goto a
	}
	ad = 32
	ae = *(*int32)(unsafe.Add(a, _consts[102]))
	i = int32(uint32(b) >> 13)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+i))))
	switch af + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	if q == 0 {
		goto e
	}
	c = q
q:
	A = o + c
	B = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = 0
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ay
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	C = e + 16
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	O = l + -1
	if 3 < uint64(O) {
		goto c
	}
	switch base.I32_wrap_i64(O) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	P = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(P) {
		goto s
	}
	Q = P
t:
	n = Q
g:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ao+c)+16)) = n
	if c == an {
		goto d
	}
	ap = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if D == ap {
		goto d
	}
	E = int32(uint32(c) >> 4)
	if uint32(c) < uint32(D) {
		goto u
	}
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	F = int32(uint32(c) >> 5)
	G = aq + F&134217472 + F&224
	aA = *(*int64)(unsafe.Add(a, uint32(G)))
	aB = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(aB^-1) == 0 {
		goto v
	}
u:
	ar = *(*int32)(unsafe.Add(a, _consts[3]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>9)))) = uint8(as)
v:
	at = *(*int32)(unsafe.Add(a, _consts[10]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+E))))
	switch au + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn2561(m, c, 248)
	a = m.M
d:
	Fn2519(m, c)
	a = m.M
	R = 0
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(C))) = R
	if B != 0 {
		c = B
		goto q
	}
e:
	S = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = e + 32
	return
b:
	k = H<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
w:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
x:
	k = base.I64_extend_i32_u(t) | -2212217395085312
	goto f
k:
	K = 9221120237041090560
	goto l
h:
	V = 0
	r = Fn2516(m, V, 4)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	h = r + W
	L = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(d, float64(0))
	if uint64(L) < 4294967296 {
		goto y
	}
	s = 2
z:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = s
	t = r
	goto x
y:
	s = 1
	goto z
i:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>4)))) = uint8(ad)
	goto a
p:
	if b&8191 != 0 {
		goto a
	}
	goto i
o:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[103]))
	j = ah + i*12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ai&8 == ag {
		z = i
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = aj
A:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	al = base.I32_rem_u_s(b-z<<13, ak)
	if al == 0 {
		goto i
	}
	goto a
c:
	n = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
r:
	if base.F64_ge(g, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	az = Fn2638(m, g)
	a = m.M
	n = az
	goto g
s:
	Q = 9221120237041090560
	goto t
}
func Fn1101(m *base.Module, l0 int32, l1 int32) {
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
	at = *(*int32)(unsafe.Add(a, _consts[2]))
	if at != 0 {
		goto i
	}
	Fn2540(m)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+13)>>3))+uint32(_consts[75]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[7]))))
	t = O * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[9])))
	if uint32(aD) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[8]))) = j + P
	aE = *(*int32)(unsafe.Add(a, _consts[10]))
	aF = 67
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(j)>>4)))) = uint8(aF)
	f = j
	goto a
n:
	f = N
	goto a
o:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	a0 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	aB = *(*int32)(unsafe.Add(a, _consts[77]))
	aC = Fn2510(m, aB, 33561962, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = i + L
	ay = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(i)>>4)))) = uint8(K)
	N = i
	goto d
i:
	au = 0
	aW = *(*int64)(unsafe.Add(a, _consts[78]))
	aX = *(*int64)(unsafe.Add(a, _consts[79]))
	aa = aW + aX
	C = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aY = *(*int64)(unsafe.Add(a, _consts[81]))
	if aY < 51 {
		E = C
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[82]))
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
	af = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, aa)
	a = m.M
B:
	if uint32(g) < 8193 {
		goto C
	}
	av = Fn2560(m, g, K)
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[75]))))
	aw = Fn2558(m, r)
	a = m.M
	if aw == 0 {
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[7]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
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
	aH = *(*int32)(unsafe.Add(a, _consts[2]))
	if aH != 0 {
		goto D
	}
	Fn2540(m)
	a = m.M
	goto e
E:
	f = S
	goto a
F:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a5 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a5) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[77]))
	aQ = Fn2510(m, aP, 33561962, e)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = k + R
	aM = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto f
D:
	aI = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[78]))
	a2 = *(*int64)(unsafe.Add(a, _consts[79]))
	aj = a1 + a2
	F = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	a3 = *(*int64)(unsafe.Add(a, _consts[81]))
	if a3 < 51 {
		H = F
		goto G
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, aj)
	a = m.M
R:
	if uint32(h) < 8193 {
		goto S
	}
	aJ = Fn2560(m, h, Q)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[75]))))
	aK = Fn2558(m, u)
	a = m.M
	if aK == 0 {
		goto F
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[7]))))
	v = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(aL) <= uint32(k) {
		h = R
		goto e
	}
	goto g
	goto g
}
func Fn1107(m *base.Module, l0 int32, l1 int32) {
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
	ay = *(*int32)(unsafe.Add(a, _consts[2]))
	if ay != 0 {
		goto p
	}
	Fn2540(m)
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
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[75]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[7]))))
	A = U * 12
	p = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(aI) <= uint32(p) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = p + V
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	aK = 195
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(p)>>4)))) = uint8(aK)
	r = p
	goto c
w:
	r = T
	goto c
x:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aF
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a1 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aG = *(*int32)(unsafe.Add(a, _consts[77]))
	aH = Fn2510(m, aG, 33561962, g)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = g + 32
	goto w
y:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = o + S
	aD = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(o)>>4)))) = uint8(R)
	T = o
	goto h
p:
	az = 0
	aX = *(*int64)(unsafe.Add(a, _consts[78]))
	aY = *(*int64)(unsafe.Add(a, _consts[79]))
	ae = aX + aY
	D = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aZ = *(*int64)(unsafe.Add(a, _consts[81]))
	if aZ < 51 {
		F = D
		goto z
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, ae)
	a = m.M
K:
	if uint32(i) < 8193 {
		goto L
	}
	aA = Fn2560(m, i, R)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[75]))))
	aB = Fn2558(m, y)
	a = m.M
	if aB == 0 {
		goto x
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[7]))))
	z = y * 12
	o = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aC = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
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
	aM = *(*int32)(unsafe.Add(a, _consts[2]))
	if aM != 0 {
		goto M
	}
	Fn2540(m)
	a = m.M
	goto i
N:
	r = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	a6 = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(a6) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[77]))
	aV = Fn2510(m, aU, 33561962, h)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))) = q + X
	aR = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(q)>>4)))) = uint8(W)
	Y = q
	goto j
M:
	aN = 0
	a2 = *(*int64)(unsafe.Add(a, _consts[78]))
	a3 = *(*int64)(unsafe.Add(a, _consts[79]))
	an = a2 + a3
	G = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	a4 = *(*int64)(unsafe.Add(a, _consts[81]))
	if a4 < 51 {
		I = G
		goto Q
	}
	a5 = *(*int64)(unsafe.Add(a, _consts[82]))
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
	as = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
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
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, an)
	a = m.M
ab:
	if uint32(j) < 8193 {
		goto ac
	}
	aO = Fn2560(m, j, W)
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
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[75]))))
	aP = Fn2558(m, B)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[7]))))
	C = B * 12
	q = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[8])))
	aQ = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	if uint32(aQ) <= uint32(q) {
		j = X
		goto i
	}
	goto P
t:
	ac = f
	goto u
}
func Fn1119(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1154(m, l0, b+16, b)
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
	L = Fn2525(m, n)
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
	N = Fn2525(m, c)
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
	Fn1022(m, b+64, b+32)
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
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(R<<3 + 376)
		goto f
	}
	S = 1
	C = int32(*(*uint8)(unsafe.Add(a, _consts[104])))
	D = 67
	E = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(S)%32))+uint32(_consts[7]))))
	s = C * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	T = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if uint32(T) <= uint32(k) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))) = k + E
	U = *(*int32)(unsafe.Add(a, _consts[10]))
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
	V = Fn2538(m, E, D)
	a = m.M
	t = V
	goto w
}
func Fn1129(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aB, c, aC, A, d, e, S, T, aD, U, V, B, n, aE, aF, aG int32
	var aH, f, W, X, C, D, o, p, q, aI, Y, aJ, Z, aK, aL, E int32
	var F, aa, G, H, ab, aM, ac, I, r, J, ad, aN, ae, s, aO, t int32
	var u, af, j, ag, ah, k, K, aP, L, N, aQ, ai, aj, l, ak, al int32
	var v, aR, am, an, O, ao, ap, P, aq, ar, as, Q, R, w, aS, aT int32
	var at, au, av, aw, ax, ay, x int32
	var aU, aV, aW, y, aX, z, b, az, g, aA, h, i float64
	var aY, aZ, a0 int64
	aB = m.G0
	c = aB - 16
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aC != 195 {
		goto l
	}
	aU = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(aU)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+A)))
	S = e << 1
	T = S + 6
	if uint32(T) < 8193 {
		goto m
	}
	aD = Fn2538(m, T, 67)
	a = m.M
	f = aD
d:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto e
	}
	W = e & 3
	if uint32(e) < 4 {
		F = 0
		goto n
	}
	X = 0
	C = f
	D = A
o:
	o = d + C
	p = 4
	q = d + D
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(q+p))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(aI)
	Y = 6
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(q+5))))
	*(*uint16)(unsafe.Add(a, uint32(o+Y))) = uint16(aJ)
	Z = 8
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(q+Y))))
	*(*uint16)(unsafe.Add(a, uint32(o+Z))) = uint16(aK)
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(q+7))))
	*(*uint16)(unsafe.Add(a, uint32(o+10))) = uint16(aL)
	E = X + p
	if e&-4 != E {
		X = E
		C = C + Z
		D = D + p
		goto o
	}
	if W == 0 {
		goto e
	}
	F = E
n:
	aa = 4
	G = F + A + d + aa
	H = f + F<<1 + d + aa
	ab = W
p:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(aM)
	ac = ab + -1
	if ac != 0 {
		G = G + 1
		H = H + 2
		ab = ac
		goto p
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
l:
	aV = *(*float64)(unsafe.Add(a, uint32(l0)))
	I = base.I32_trunc_sat_f64_u(aV)
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aW = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = base.I32_trunc_sat_f64_u(aW)
	ad = *(*int32)(unsafe.Add(a, uint32(r+J)))
	if ad != -1 {
		aj = ad
		goto q
	}
	aY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aZ
	y = float64(0)
	aN = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	aX = *(*float64)(unsafe.Add(a, uint32(c)))
	s = ae + base.I32_trunc_sat_f64_u(aX)
	aO = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	u = *(*int32)(unsafe.Add(a, uint32(ae+(aO-t)+-4)))
	if u < aN {
		b = y
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	if -1 < af {
		N = af
		goto f
	}
	a0 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	j = base.I32_wrap_i64(a0)
	if 83 <= j {
		goto r
	}
	k = 1
b:
	K = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if -1 < K {
		goto s
	}
	if u < t {
		b = y
		goto a
	}
	z = base.F64_floor(base.F64_div(base.F64_convert_i32_s(u-t), base.F64_convert_i32_u(k)))
	if base.F64_gt(z, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(z, float64(2.147483648e+09)) == 0 {
		goto g
	}
	L = base.I32_trunc_sat_f64_s(z)
t:
	if L < 0 {
		b = y
		goto a
	}
	N = L
f:
	b = base.F64_convert_i32_u(N)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto h
	}
	ai = base.I32_trunc_sat_f64_s(b)
u:
	aj = ai
q:
	if uint32(I) < 2147483647 {
		goto v
	}
	l = 2147483647
w:
	az = base.F64_convert_i32_s(aj)
	g = base.F64_add(az, az)
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	v = base.I32_trunc_sat_f64_s(g)
x:
	aR = *(*int32)(unsafe.Add(a, uint32(r+I)))
	aA = base.F64_convert_i32_s(aR)
	h = base.F64_sub(base.F64_add(base.F64_add(aA, aA), base.F64_convert_i32_u(l)), base.F64_convert_i32_s(v))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	O = base.I32_trunc_sat_f64_s(h)
y:
	ao = -1
	ap = l2 << 1
	P = l + ap
	if O < P {
		x = ao
		goto c
	}
	aq = 2147483647
	if uint32(J) < uint32(aq) {
		goto z
	}
	ar = aq
A:
	as = 4
	Q = l + ap + r + as
	R = P
B:
	if v < 1 {
		au = P
		goto C
	}
	w = 0
D:
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(Q+w))))
	aT = int32(*(*uint16)(unsafe.Add(a, uint32(ar+r+as+w))))
	if aS != aT {
		goto E
	}
	at = w + 2
	if at < v {
		w = at
		goto D
	}
	au = R
C:
	i = base.F64_mul(base.F64_convert_i32_s(au-l), float64(0.5))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto k
	}
	x = base.I32_trunc_sat_f64_s(i)
c:
	m.G0 = c + 16
	return x
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+13)>>3))+uint32(_consts[75]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[7]))))
	B = U * 12
	n = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	aE = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	if !(uint32(aE) <= uint32(n)) {
		*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))) = n + V
		aF = *(*int32)(unsafe.Add(a, _consts[10]))
		aG = 67
		*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(n)>>4)))) = uint8(aG)
		f = n
		goto d
	}
	aH = Fn2538(m, V, 67)
	a = m.M
	f = aH
	goto d
r:
	if !(85 <= uint32(j)) {
		k = 2
		goto b
	}
	if !(87 <= uint32(j)) {
		k = 4
		goto b
	}
	if j == 90 {
		goto F
	}
	ag = 8
G:
	if j == 89 {
		goto H
	}
	ah = ag
I:
	k = ah
	goto b
F:
	ag = 4
	goto G
H:
	ah = 2
	goto I
g:
	aP = Fn2525(m, z)
	a = m.M
	L = aP
	goto t
s:
	if K*k+t <= u {
		N = K
		goto f
	}
	b = y
	goto a
h:
	aQ = Fn2525(m, b)
	a = m.M
	ai = aQ
	goto u
v:
	l = I
	goto w
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto J
	}
	ak = 2147483647
K:
	if base.F64_ne(g, g) != 0 {
		goto L
	}
	al = ak
M:
	v = al
	goto x
J:
	ak = -2147483648
	goto K
L:
	al = 0
	goto M
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto N
	}
	am = 2147483647
O:
	if base.F64_ne(h, h) != 0 {
		goto P
	}
	an = am
Q:
	O = an
	goto y
N:
	am = -2147483648
	goto O
P:
	an = 0
	goto Q
z:
	ar = J
	goto A
R:
	x = ao
	goto c
E:
	ax = 2
	ay = R + ax
	if ay <= O {
		Q = Q + ax
		R = ay
		goto B
	}
	goto R
k:
	if base.F64_lt(i, float64(0)) != 0 {
		goto S
	}
	av = 2147483647
T:
	if base.F64_ne(i, i) != 0 {
		goto U
	}
	aw = av
V:
	x = aw
	goto c
S:
	av = -2147483648
	goto T
U:
	aw = 0
	goto V
}
func Fn1149(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var f int64
	var d, a, g, h, i, j, e, b, k, l float64
	f = 0
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	d = *(*float64)(unsafe.Add(c, uint32(l1)))
	a = base.F64_add(base.F64_floor(base.F64_div(d, float64(3.1556952e+10))), float64(1970))
	g = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(a, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(a, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(a, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(a, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(g, d) == 0 {
		goto d
	}
	b = base.F64_add(a, float64(-1))
a:
	k = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, k)), k)), float64(0)) != 0 {
		goto e
	}
	l = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, l)), l)), float64(0)) != 0 {
		goto b
	}
	if base.F64_ne(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto b
	}
e:
	*(*int64)(unsafe.Add(c, uint32(l0))) = 4607182418800017408
b:
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = 1
	return
d:
	h = float64(366)
	i = float64(400)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, i)), i)), float64(0)) != 0 {
		e = h
		goto c
	}
	j = float64(100)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, j)), j)), float64(0)) != 0 {
		goto f
	}
	if base.F64_eq(base.F64_add(a, base.F64_mul(base.F64_floor(base.F64_mul(a, float64(0.25))), float64(-4))), float64(0)) != 0 {
		e = h
		goto c
	}
f:
	e = float64(365)
c:
	if base.F64_le(base.F64_add(base.F64_mul(e, float64(8.64e+07)), g), d) == 0 {
		b = a
		goto a
	}
	b = base.F64_add(a, float64(1))
	goto a
}
func Fn1150(m *base.Module, l0 int32, l1 int32) {
	e := m.M
	var c, a, f, g, h, i, d, b float64
	c = *(*float64)(unsafe.Add(e, uint32(l1)))
	a = base.F64_add(base.F64_floor(base.F64_div(c, float64(3.1556952e+10))), float64(1970))
	f = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(a, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(a, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(a, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(a, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(f, c) == 0 {
		goto c
	}
	b = base.F64_add(a, float64(-1))
a:
	*(*int64)(unsafe.Add(e, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(e, uint32(l0))) = base.F64_sub(base.F64_floor(base.F64_div(c, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(b, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(b, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(b, float64(-1901)), float64(100))))))
	return
c:
	g = float64(366)
	h = float64(400)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, h)), h)), float64(0)) != 0 {
		d = g
		goto b
	}
	i = float64(100)
	if base.F64_eq(base.F64_sub(a, base.F64_mul(base.F64_floor(base.F64_div(a, i)), i)), float64(0)) != 0 {
		goto d
	}
	if base.F64_eq(base.F64_add(a, base.F64_mul(base.F64_floor(base.F64_mul(a, float64(0.25))), float64(-4))), float64(0)) != 0 {
		d = g
		goto b
	}
d:
	d = float64(365)
b:
	if base.F64_le(base.F64_add(base.F64_mul(d, float64(8.64e+07)), f), c) == 0 {
		b = a
		goto a
	}
	b = base.F64_add(a, float64(1))
	goto a
}
func Fn1198(m *base.Module, l0 int32, l1 int32) {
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
	Fn1198(m, l0, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
j:
	m.G0 = b + 48
	return
a:
	Fn2536(m, 42, 7248)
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
func Fn1199(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, q, b, g, d, h, e, f, r, s, t, i, u, v, j int32
	var w, x, c, k, l, n, y, o, z, A, B, C, D, E, F, G int64
	var H int64
	var I float64
	p = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = g + base.I32_trunc_sat_f64_u(I)
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if h < 1 {
		goto d
	}
	e = p
	f = g
e:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(r) <= uint32(e) {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(s) <= uint32(e) {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+t)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
b:
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	if o&4294967167 == 67 {
		goto g
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn1015(m, b+80, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
g:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if B&4294967167 == 67 {
		goto h
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn1015(m, b+96, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
h:
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1200(m, l0, b+16, b)
	a = m.M
	j = e + 1
	if h != j {
		e = j
		f = f + 8
		goto e
	}
d:
	m.G0 = b + 112
	return
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	goto b
f:
	if c&4398046511104 != 0 {
		i = b + 96
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
c:
	return
}
func Fn1212(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, Y, i, j, s, b, k, t, Z, u, d, v, w, x, y, z int32
	var A, B, aa, C, D, l, E, F, G, H, I, n, ab, e, f, J int32
	var g, c, K, o, p, L, N, O, ac, P, Q, R, S, T, U, V int32
	var W, h, X, q int32
	var ad, ae float64
	_, _ = Y, ab
	r = l1 + l0
	if l1 < 2 {
		goto d
	}
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, _consts[92]))
	j = base.I32_trunc_sat_f64_u(ad)
	s = i + j
	b = l0 + 1
e:
	k = b << 3
	t = s + k
	Z = *(*int32)(unsafe.Add(a, uint32(t)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if b <= l0 {
		l = k
		goto a
	}
	d = k
	v = b + -1
f:
	w = s + d
	x = *(*int32)(unsafe.Add(a, uint32(w+-8)))
	if x <= u {
		l = d
		goto a
	}
	y = j + d
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto g
	}
	A = z
h:
	B = i + A
	aa = *(*int32)(unsafe.Add(a, uint32(w+-4)))
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(B))) = x
	C = d + -8
	D = v + -1
	if l0 <= D {
		d = C
		v = D
		goto f
	}
	l = C
a:
	E = l + j
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto i
	}
	G = F
j:
	H = i + G
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(H))) = u
	I = b + 1
	if I < b {
		goto k
	}
	n = I
l:
	if n < r {
		b = n
		goto e
	}
d:
	if l1 < 1 {
		q = l0
		goto m
	}
	ab = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, _consts[92]))
	f = base.I32_trunc_sat_f64_u(ae)
	J = e + f
	g = e + (f + l0<<3)
	c = l0
	K = l0
n:
	o = c << 3
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if c <= l0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(J+o+-4)))
	if N+1 < L {
		goto b
	}
	if p <= N {
		h = c
		goto c
	}
	O = o + -8
	ac = *(*int32)(unsafe.Add(a, uint32(J+O)))
	P = O + f
	Q = 2147483647
	if uint32(P) < uint32(Q) {
		goto o
	}
	R = Q
p:
	S = e + R
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(S))) = ac
	h = c
c:
	X = K + 1
	if X < r {
		g = g + 8
		c = h
		K = X
		goto n
	}
	q = h
m:
	*(*int32)(unsafe.Add(a, _consts[90])) = q
	return q - l0
g:
	A = y
	goto h
i:
	G = E
	goto j
k:
	n = 2147483647
	goto l
b:
	T = o + f
	U = 2147483647
	if uint32(T) < uint32(U) {
		goto q
	}
	V = U
r:
	W = e + V
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	h = c + 1
	goto c
o:
	R = P
	goto p
q:
	V = T
	goto r
}
func Fn1223(m *base.Module, l0 int32) int32 {
	a := m.M
	var a3, r, c, s, a4, U, a5, a6, a7, V, W, D, E, a8, t, d int32
	var u, a9, X, ba, bb, bc, Y, Z, F, G, aa, v, ab, bd, ac, H int32
	var ad, be, ae, af, I, ag, ah, ai, bf, bg, aj, ak, al, j, b, w int32
	var am, an, ao, ap, J, aq, bh, x, e, y, bi, ar, bj, bk, bl, as int32
	var at, K, L, au, z, av, bm, aw, N, ax, bn, ay, az, O, aA, aB int32
	var aC, bo, bp, aD, aE, aF, k, f, aG, aH, P, aI, aJ, aK, bq, br int32
	var A, g, B, bs, aL, bt, bu, bv, aM, aN, Q, R, aO, C, aP, bw int32
	var aQ, S, aR, bx, aS, aT, T, aU, aV, aW, by, bz, aX, aY, aZ, l int32
	var h, a0, a1, a2, n int32
	var bA, bB, bC, bD, bE, o, bF, bG, i, bH, bI, bJ, p, bK, bL, bM float64
	var bN, bO, q, bP float64
	_, _, _, _ = a3, a8, bh, br
	a3 = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, _consts[88]))
	c = r + l0*24 + base.I32_trunc_sat_f64_u(bA)
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch s + -1 {
	case 0:
		goto p
	case 1:
		goto q
	case 2:
		n = 1
		goto d
	default:
	}
	if s&251 != 0 {
		goto r
	}
	return 0
d:
	return n
q:
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a5 != 0 {
		goto s
	}
	return 65535
p:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if 65535 < a4 {
		goto t
	}
	U = 1
u:
	return U
t:
	U = 2
	goto u
s:
	bB = *(*float64)(unsafe.Add(a, _consts[92]))
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(bB)+a6<<3)))
	if 65535 < a7 {
		goto v
	}
	V = 1
w:
	return V
v:
	V = 2
	goto w
r:
	if s&253 == 5 {
		return 0
	}
	switch s + -6 {
	case 0, 3:
		goto x
	default:
		n = 0
		goto d
	case 2:
		goto y
	case 4:
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aK == aJ {
		n = aJ
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	br = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	bM = *(*float64)(unsafe.Add(a, _consts[88]))
	g = A + bq*24 + base.I32_trunc_sat_f64_u(bM)
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch B + -1 {
	case 0:
		goto z
	case 1:
		goto A
	case 2:
		l = 1
		goto e
	default:
	}
	if B&251 != 0 {
		goto B
	}
	h = 0
a:
	a0 = h * aK
	a1 = 65535
	if a0 < a1 {
		goto C
	}
	a2 = a1
D:
	n = a2
	goto d
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap == -1 {
		n = 0
		goto d
	}
	J = ap
	aq = 0
E:
	bh = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	bH = *(*float64)(unsafe.Add(a, _consts[88]))
	e = x + J*24 + base.I32_trunc_sat_f64_u(bH)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	switch y + -1 {
	case 0:
		goto F
	case 1:
		goto G
	case 2:
		k = 1
		goto f
	default:
	}
	if y&251 != 0 {
		goto H
	}
	f = 0
b:
	aG = f + aq
	aH = 65535
	if aG < aH {
		goto I
	}
	P = aH
J:
	bL = *(*float64)(unsafe.Add(a, _consts[88]))
	aI = *(*int32)(unsafe.Add(a, uint32(r+J*24+base.I32_trunc_sat_f64_u(bL))+16))
	if aI != -1 {
		J = aI
		aq = P
		goto E
	}
	n = P
	goto d
y:
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W == -1 {
		goto h
	}
	D = W
	E = 65535
K:
	a8 = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, _consts[88]))
	d = t + D*24 + base.I32_trunc_sat_f64_u(bC)
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	switch u + -1 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		j = 1
		goto g
	default:
	}
	if u&251 != 0 {
		goto N
	}
	b = 0
c:
	if b < E {
		goto O
	}
	w = E
P:
	bG = *(*float64)(unsafe.Add(a, _consts[88]))
	am = *(*int32)(unsafe.Add(a, uint32(r+D*24+base.I32_trunc_sat_f64_u(bG))+16))
	if am != -1 {
		D = am
		E = w
		goto K
	}
	if w == 65535 {
		goto h
	}
	i = base.F64_convert_i32_s(w)
Q:
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto i
	}
	return base.I32_trunc_sat_f64_s(i)
h:
	i = float64(0)
	goto Q
g:
	b = j
	goto c
M:
	ba = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ba != 0 {
		goto R
	}
	b = 65535
	goto c
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 65535 < a9 {
		goto S
	}
	X = 1
T:
	b = X
	goto c
S:
	X = 2
	goto T
R:
	bD = *(*float64)(unsafe.Add(a, _consts[92]))
	bb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(t+base.I32_trunc_sat_f64_u(bD)+bb<<3)))
	if 65535 < bc {
		goto U
	}
	Y = 1
V:
	b = Y
	goto c
U:
	Y = 2
	goto V
N:
	if u&253 == 5 {
		b = 0
		goto c
	}
	switch u + -6 {
	case 0, 3:
		goto W
	default:
		j = 0
		goto g
	case 2:
		goto X
	case 4:
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ai == ah {
		j = ah
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bg = Fn1223(m, bf)
	a = m.M
	aj = bg * ai
	ak = 65535
	if aj < ak {
		goto Y
	}
	al = ak
Z:
	j = al
	goto g
W:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac == -1 {
		j = 0
		goto g
	}
	H = ac
	ad = 0
aa:
	be = Fn1223(m, H)
	a = m.M
	ae = be + ad
	af = 65535
	if ae < af {
		goto ab
	}
	I = af
ac:
	bF = *(*float64)(unsafe.Add(a, _consts[88]))
	ag = *(*int32)(unsafe.Add(a, uint32(t+H*24+base.I32_trunc_sat_f64_u(bF))+16))
	if ag != -1 {
		H = ag
		ad = I
		goto aa
	}
	j = I
	goto g
X:
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if Z == -1 {
		goto j
	}
	F = Z
	G = 65535
ad:
	aa = Fn1223(m, F)
	a = m.M
	if aa < G {
		goto ae
	}
	v = G
af:
	bE = *(*float64)(unsafe.Add(a, _consts[88]))
	ab = *(*int32)(unsafe.Add(a, uint32(t+F*24+base.I32_trunc_sat_f64_u(bE))+16))
	if ab != -1 {
		F = ab
		G = v
		goto ad
	}
	if v == 65535 {
		goto j
	}
	o = base.F64_convert_i32_s(v)
ag:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto k
	}
	b = base.I32_trunc_sat_f64_s(o)
	goto c
j:
	o = float64(0)
	goto ag
ae:
	v = aa
	goto af
k:
	bd = Fn2525(m, o)
	a = m.M
	b = bd
	goto c
ab:
	I = ae
	goto ac
Y:
	al = aj
	goto Z
O:
	w = b
	goto P
i:
	if base.F64_lt(i, float64(0)) != 0 {
		goto ah
	}
	an = 2147483647
ai:
	if base.F64_ne(i, i) != 0 {
		goto aj
	}
	ao = an
ak:
	return ao
ah:
	an = -2147483648
	goto ai
aj:
	ao = 0
	goto ak
f:
	f = k
	goto b
G:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bj != 0 {
		goto al
	}
	f = 65535
	goto b
F:
	bi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if 65535 < bi {
		goto am
	}
	ar = 1
an:
	f = ar
	goto b
am:
	ar = 2
	goto an
al:
	bI = *(*float64)(unsafe.Add(a, _consts[92]))
	bk = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(x+base.I32_trunc_sat_f64_u(bI)+bk<<3)))
	if 65535 < bl {
		goto ao
	}
	as = 1
ap:
	f = as
	goto b
ao:
	as = 2
	goto ap
H:
	if y&253 == 5 {
		f = 0
		goto b
	}
	switch y + -6 {
	case 0, 3:
		goto aq
	default:
		k = 0
		goto f
	case 2:
		goto ar
	case 4:
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aC == aB {
		k = aB
		goto f
	}
	bo = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bp = Fn1223(m, bo)
	a = m.M
	aD = bp * aC
	aE = 65535
	if aD < aE {
		goto as
	}
	aF = aE
at:
	k = aF
	goto f
aq:
	aw = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if aw == -1 {
		k = 0
		goto f
	}
	N = aw
	ax = 0
au:
	bn = Fn1223(m, N)
	a = m.M
	ay = bn + ax
	az = 65535
	if ay < az {
		goto av
	}
	O = az
aw:
	bK = *(*float64)(unsafe.Add(a, _consts[88]))
	aA = *(*int32)(unsafe.Add(a, uint32(x+N*24+base.I32_trunc_sat_f64_u(bK))+16))
	if aA != -1 {
		N = aA
		ax = O
		goto au
	}
	k = O
	goto f
ar:
	at = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if at == -1 {
		goto l
	}
	K = at
	L = 65535
ax:
	au = Fn1223(m, K)
	a = m.M
	if au < L {
		goto ay
	}
	z = L
az:
	bJ = *(*float64)(unsafe.Add(a, _consts[88]))
	av = *(*int32)(unsafe.Add(a, uint32(x+K*24+base.I32_trunc_sat_f64_u(bJ))+16))
	if av != -1 {
		K = av
		L = z
		goto ax
	}
	if z == 65535 {
		goto l
	}
	p = base.F64_convert_i32_s(z)
aA:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto m
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto m
	}
	f = base.I32_trunc_sat_f64_s(p)
	goto b
l:
	p = float64(0)
	goto aA
ay:
	z = au
	goto az
m:
	bm = Fn2525(m, p)
	a = m.M
	f = bm
	goto b
av:
	O = ay
	goto aw
as:
	aF = aD
	goto at
I:
	P = aG
	goto J
e:
	h = l
	goto a
A:
	bt = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bt != 0 {
		goto aB
	}
	h = 65535
	goto a
z:
	bs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if 65535 < bs {
		goto aC
	}
	aL = 1
aD:
	h = aL
	goto a
aC:
	aL = 2
	goto aD
aB:
	bN = *(*float64)(unsafe.Add(a, _consts[92]))
	bu = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(A+base.I32_trunc_sat_f64_u(bN)+bu<<3)))
	if 65535 < bv {
		goto aE
	}
	aM = 1
aF:
	h = aM
	goto a
aE:
	aM = 2
	goto aF
B:
	if B&253 == 5 {
		h = 0
		goto a
	}
	switch B + -6 {
	case 0, 3:
		goto aG
	default:
		l = 0
		goto e
	case 2:
		goto aH
	case 4:
	}
	aV = 0
	aW = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aW == aV {
		l = aV
		goto e
	}
	by = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bz = Fn1223(m, by)
	a = m.M
	aX = bz * aW
	aY = 65535
	if aX < aY {
		goto aI
	}
	aZ = aY
aJ:
	l = aZ
	goto e
aG:
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aQ == -1 {
		l = 0
		goto e
	}
	S = aQ
	aR = 0
aK:
	bx = Fn1223(m, S)
	a = m.M
	aS = bx + aR
	aT = 65535
	if aS < aT {
		goto aL
	}
	T = aT
aM:
	bP = *(*float64)(unsafe.Add(a, _consts[88]))
	aU = *(*int32)(unsafe.Add(a, uint32(A+S*24+base.I32_trunc_sat_f64_u(bP))+16))
	if aU != -1 {
		S = aU
		aR = T
		goto aK
	}
	l = T
	goto e
aH:
	aN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aN == -1 {
		goto n
	}
	Q = aN
	R = 65535
aN:
	aO = Fn1223(m, Q)
	a = m.M
	if aO < R {
		goto aO
	}
	C = R
aP:
	bO = *(*float64)(unsafe.Add(a, _consts[88]))
	aP = *(*int32)(unsafe.Add(a, uint32(A+Q*24+base.I32_trunc_sat_f64_u(bO))+16))
	if aP != -1 {
		Q = aP
		R = C
		goto aN
	}
	if C == 65535 {
		goto n
	}
	q = base.F64_convert_i32_s(C)
aQ:
	if base.F64_gt(q, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(q, float64(2.147483648e+09)) == 0 {
		goto o
	}
	h = base.I32_trunc_sat_f64_s(q)
	goto a
n:
	q = float64(0)
	goto aQ
aO:
	C = aO
	goto aP
o:
	bw = Fn2525(m, q)
	a = m.M
	h = bw
	goto a
aL:
	T = aS
	goto aM
aI:
	aZ = aX
	goto aJ
C:
	a2 = a0
	goto D
}
func Fn1247(m *base.Module, l0 int32, l1 int32) {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4662316329863217152
e:
	m.G0 = b + 144
	return
c:
	Fn2536(m, 42, 4952)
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
	g = 4662333922049261568
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1200(m, b+112, b+48, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	h = 4662351514235305984
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	Fn1200(m, l0, b+16, b)
	a = m.M
	goto e
f:
	return
}
func Fn1274(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, o, h, i, p, c, f, j, d float64
	var q, b, g, k, r, s, t, u, v, w int32
	var l, x, y, z, n, A, B, C, D int64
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
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	k = base.I32_wrap_i64(l)
	if k == 7 {
		goto c
	}
	if k != 33 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	Fn1278(m, b+64, b+32)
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
	Fn1162(m, b+48, b)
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
	s = Fn2522(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(s == 0))
	goto a
g:
	j = f
	goto h
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, j, k, l, n, f, o, p, q, r, s, t, g, u, v, w int64
	var x, y, z int64
	var A, b, c, B, C, D, d, E, F, G int32
	var H, I, h, i float64
	e = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(H) == 0) != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	l = *(*int64)(unsafe.Add(a, _consts[105]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, _consts[106]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn1154(m, b+144, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if f == 0 {
		goto c
	}
	if f != 7 {
		goto e
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(I) == 0 {
		goto c
	}
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	Fn1715(m, b+128, b+80, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = float64(0)
	d = base.F64_gt(h, i) | base.F64_lt(h, i)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
g:
	m.G0 = b + 160
	return
h:
	Fn2536(m, 42, 5584)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2536(m, 42, 5536)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	if c != 6 {
		goto h
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1280(m, l0, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
f:
	if base.B2i32(g == 0) != 0 {
		d = 0
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	D = Fn2522(m, b+32)
	a = m.M
	d = D
	goto d
}
func Fn1311(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, i, j, v, e, w, c, k, x, l, f, y, z, A int32
	var B, C, D, E, F int32
	var n, o, G, H, g, I, J, K, L, h, N, O, P, p, d, q int64
	var r, s, Q, R int64
	var S, T, U, V, W float64
	t = m.G0
	b = t - 128
	m.G0 = b
	n = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn1172(m, b+112, b+64, b+48, -1793307432)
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678152595838074880
e:
	m.G0 = b + 128
	return
a:
	return
h:
	Fn2536(m, 42, 31664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2536(m, 42, 31624)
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
	K = *(*int64)(unsafe.Add(a, _consts[107]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, _consts[108]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn1154(m, b+80, b+32, b+16)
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678152595838074880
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
	Fn1254(m, e, c)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[109]))))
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
		Fn2517(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, n, N, O, P, Q, o, p, q, r, s, e, t, R, S int64
	var u, v, w, x, y, f, z, g, A, B, T, U, V, W int64
	var X, b, Y, Z, aa, h, C, ab, D, ac, i, E, F, G, H, ad int32
	var I, ae, j, J, K, L, af int32
	var c, d float64
	k = 0
	X = m.G0
	b = X - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	l = 4674338390001319936
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	Fn1154(m, b+192, b+112, b+96)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b)+200))
	if Z == 6 {
		goto h
	}
	Fn2536(m, 42, 38216)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110]))) = 2
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))) = 4506417125916672
	P = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	C = b + 80
	c = *(*float64)(unsafe.Add(a, uint32(C)))
	o = *(*int64)(unsafe.Add(a, uint32(C)+8))
	p = o + -1
	if 3 < uint64(p) {
		goto b
	}
	switch base.I32_wrap_i64(p) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	q = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(q) {
		goto j
	}
	r = q
k:
	e = r
d:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[111]))) = 1
	if e == 0 {
		goto l
	}
	t = e
m:
	*(*int64)(unsafe.Add(a, uint32(G)+uint32(_consts[112]))) = t
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	H = b + 64
	d = *(*float64)(unsafe.Add(a, uint32(H)))
	u = *(*int64)(unsafe.Add(a, uint32(H)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto c
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	w = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(w) {
		goto o
	}
	x = w
p:
	f = x
e:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[111]))) = 2
	if f == 0 {
		goto q
	}
	z = f
r:
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[113]))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111]))) = 2
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	A = 4697257160126496768
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn2481(m, l0, b+48, b+32, b+16, b)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	m.G0 = b + 208
	return
b:
	e = o<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	F = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
t:
	e = base.I64_extend_i32_u(F) | -2212217395085312
	goto d
j:
	r = 9221120237041090560
	goto k
f:
	ab = 0
	D = Fn2516(m, ab, 4)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	i = D + ac
	s = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(s) < 4294967296 {
		goto u
	}
	E = 2
v:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = E
	F = D
	goto t
u:
	E = 1
	goto v
l:
	t = -2243003720663040
	goto m
c:
	f = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
n:
	if base.F64_ge(d, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
x:
	f = base.I64_extend_i32_u(K) | -2212217395085312
	goto e
o:
	x = 9221120237041090560
	goto p
g:
	ad = 0
	I = Fn2516(m, ad, 4)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	j = I + ae
	y = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(d, float64(0))
	if uint64(y) < 4294967296 {
		goto y
	}
	J = 2
z:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = J
	K = I
	goto x
y:
	J = 1
	goto z
q:
	z = -2243003720663040
	goto r
}
func Fn1344(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[114]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[114])) = 1
	d = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1162(m, a+208, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4676070120815067136
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	h = 4678216367512485888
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
	Fn1549(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4644477853214179328
	p = Fn1346(m)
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
	Fn1549(m, a+144, a+32, a+16, a, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return 57576
a:
	return 0
}
func Fn1353(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[115]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[115])) = 1
	d = 4678148197791563776
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1162(m, a+208, a+96)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4676154783210405888
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	h = 4678228462140391424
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
	Fn1549(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4644477853214179328
	p = Fn1354(m)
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
	Fn1549(m, a+144, a+32, a+16, a, 0)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	m.G0 = a + 224
	return 57592
a:
	return 0
}
func Fn1355(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[116]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[116])) = 1
	e = 4678149297303191552
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn1162(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4678239457256669184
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
	t = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn1552(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	o = Fn1356(m)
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
	Fn1549(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 57600
a:
	return 0
}
func Fn1371(m *base.Module) int32 {
	b := m.M
	var j, a, k, l, n, o, p, q int32
	var d, e, f, g, h, c, r, s, t, u, i, v, w, x, y, z int64
	j = m.G0
	a = j - 240
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	k = *(*int32)(unsafe.Add(b, _consts[117]))
	if k != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[117])) = 1
	e = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn1162(m, a+224, a+112)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	h = 4678889268628684800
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
	t = *(*int64)(unsafe.Add(b, _consts[107]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = t
	u = *(*int64)(unsafe.Add(b, _consts[108]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = u
	Fn1552(m, a+160, a+96, a+80, a+64, a+48, 3)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	o = Fn1372(m)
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
	Fn1549(m, a+160, a+32, a+16, a, 0)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	m.G0 = a + 240
	return 57664
a:
	return 0
}
func Fn1388(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[118]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[7]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[118])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678324119652007936
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1345(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1354(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1181(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676269132419694592
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1345(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[118]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn2538(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1390(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[121]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[7]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[121])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678336214279913472
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1345(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1354(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1181(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676272430954577920
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1345(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[121]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn2538(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1391(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[122]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[7]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[122])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678338413303169024
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1345(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1354(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1181(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676274629977833472
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1345(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[122]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn2538(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1392(m *base.Module) int32 {
	a := m.M
	var x, b, g, y, h, i, j, e, d, z, A, B, c, f, k, l int32
	var n, C, D, E, F, G, H, o int32
	var p, q, r, s, t, I, u, J, K, L, v, w, N, O, P, Q int64
	x = m.G0
	b = x - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[123]))
	if g != 0 {
		o = g
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[7]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	if uint32(z) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = y + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976907264
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[123])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(c)
	p = 4661348759630774272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	q = 4678340612326424576
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	Fn1345(m, b+160, b+112, b+96, b+80, 10)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = Fn1354(m)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(D)
	u = 7
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn1181(m, b+160, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	v = 4676276829001089024
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, _consts[119]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[120]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1345(m, b+160, b+32, b+16, b, 2)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[123]))
	o = H
b:
	m.G0 = b + 224
	return o
c:
	B = Fn2538(m, j, i)
	a = m.M
	c = B
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1451(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, g, h, i, c, n, o, p, q int32
	var r, s, d, j, k, e float64
	var t, u, v, w, f, x, y, z, A, B, C, D, E, F int64
	l = m.G0
	b = l - 80
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = g & -129
	if h == 67 {
		goto a
	}
	if g < 6 {
		goto a
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(r) != i) == i {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s) == 0) != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, _consts[124]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1197(m, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if base.I32_wrap_i64(f) != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto f
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	if 1 < uint64(f+-1) {
		goto g
	}
	j = float64(0)
	e = base.F64_convert_i32_s(base.F64_gt(d, j) | base.F64_lt(d, j))
c:
	if base.F64_ne(e, float64(0)) != 0 {
		goto h
	}
a:
	if h != 67 {
		goto i
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 80
	return
h:
	Fn2536(m, 42, 5408)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	if c == 9 {
		goto j
	}
	k = float64(0)
k:
	e = k
	goto c
g:
	if base.B2i32(f == 0) != 0 {
		e = base.F64_convert_i32_s(int32(0))
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	o = Fn2522(m, b+16)
	a = m.M
	e = base.F64_convert_i32_s(o)
	goto c
j:
	k = float64(1)
	goto k
i:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if B&4294967167 == 67 {
		C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
		D = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn1015(m, l0, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn1472(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, j, t, u int32
	var v, w, d float64
	var x, y, k, z, A, B, C, D, l, E, F, G, H, I int64
	n = m.G0
	b = n - 160
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 31 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 5 {
		goto b
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(v) == e) == e {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 160
	return
d:
	Fn2536(m, 42, 37080)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(f)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		goto g
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	q = Fn1409(m, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	i = Fn1410(m, b+80, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i != -1 {
		goto h
	}
g:
	d = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
h:
	j = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if j != 0 {
		goto i
	}
	d = float64(0)
	goto c
a:
	return
i:
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(j + -1)
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn1427(m, b+128, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	d = float64(1)
	goto c
}
func Fn1475(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = Fn1409(m, b+96)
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
	g = Fn1410(m, b+80, b+64, b+48)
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
	Fn2536(m, 42, 42832)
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
	Fn1427(m, b+128, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn1496(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ao, c, j, s, g, G, H, ap, d, h, aq, ar, as, t, at, I int32
	var u, k, au, av, J, aw, ax, ay, az, K, L, v, l, aA, aB, aC int32
	var N, aD, e, i, aE, aF, aG, w, aH, O, x, n, aI, aJ, P, aK int32
	var aL, aM, aN, f, Q, y, R, S, o, z, b, p, T, U, V int32
	var aO float64
	var aP, aQ, W, A, aR, aS, X, Y, B, Z, C, aa, ab, q, ac, ad int64
	var ae, aT, aU, aV, af, D, aW, aX, ag, ah, E, ai, F, aj, ak, r int64
	var al, am, an, aY, aZ, a0, a1, a2 int64
	_, _, _, _, _, _ = ar, aw, az, aF, aK, aN
	ao = m.G0
	c = ao - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	aO = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(aO)
	g = *(*int32)(unsafe.Add(a, uint32(j+s)))
	G = g + 6
	if uint32(G) < 8193 {
		goto h
	}
	H = 195
	ap = m.G0
	d = ap - 32
	m.G0 = d
	h = G
c:
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	if aq != 0 {
		goto i
	}
	Fn2540(m)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(j+f))) = g
	if g < 1 {
		goto j
	}
	Q = 2147483647
	if uint32(s) < uint32(Q) {
		goto k
	}
	y = Q
l:
	R = 2147483647
	if uint32(f) < uint32(R) {
		goto m
	}
	S = R
n:
	o = S
	z = y
o:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(j+4+z))))
	if uint32(b) < 97 {
		p = b
		goto b
	}
	if uint32(b) <= 122 {
		goto p
	}
	if uint32(b) < 224 {
		goto q
	}
	switch b + -247 {
	case 0:
		p = b
		goto b
	default:
	case 8:
		goto r
	}
p:
	p = b + -32
b:
	*(*uint8)(unsafe.Add(a, uint32(j+o)+4)) = uint8(p)
	T = o + 1
	if T < o {
		goto s
	}
	U = T
t:
	V = z + 1
	if V < y+g {
		o = U
		z = V
		goto o
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
d:
	m.G0 = c + 32
	return
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+13)>>3))+uint32(_consts[75]))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[7]))))
	v = K * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	aA = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	if uint32(aA) <= uint32(l) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8]))) = l + L
	aB = *(*int32)(unsafe.Add(a, _consts[10]))
	aC = 195
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(l)>>4)))) = uint8(aC)
	f = l
	goto a
v:
	f = J
	goto a
w:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aT = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aT) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[77]))
	az = Fn2510(m, ay, 33561962, d)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))) = k + I
	av = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(k)>>4)))) = uint8(H)
	J = k
	goto e
i:
	ar = 0
	aP = *(*int64)(unsafe.Add(a, _consts[78]))
	aQ = *(*int64)(unsafe.Add(a, _consts[79]))
	W = aP + aQ
	A = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aR = *(*int64)(unsafe.Add(a, _consts[81]))
	if aR < 51 {
		C = A
		goto y
	}
	aS = *(*int64)(unsafe.Add(a, _consts[82]))
	X = aS << 1
	Y = 134217728
	if X < Y {
		goto z
	}
	B = Y
A:
	if A < B {
		goto B
	}
	Z = A
C:
	C = Z
y:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(ab) < uint64(aa) {
		goto D
	}
	q = 0
E:
	ac = 1048576
	if uint64(ac) < uint64(q) {
		goto F
	}
	ad = ac
G:
	if uint64(q) < uint64(C) {
		goto H
	}
	ae = C
I:
	if W < ae {
		goto J
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, W)
	a = m.M
J:
	if uint32(h) < 8193 {
		goto K
	}
	as = Fn2560(m, h, H)
	a = m.M
	J = as
	goto e
z:
	B = X
	goto A
B:
	Z = B
	goto C
D:
	q = int64(uint64(aa-ab) >> 2)
	goto E
F:
	ad = q
	goto G
H:
	ae = ad
	goto I
K:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[75]))))
	at = Fn2558(m, t)
	a = m.M
	if at == 0 {
		goto w
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[7]))))
	u = t * 12
	k = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	if uint32(au) <= uint32(k) {
		h = I
		goto c
	}
	goto x
u:
	N = 195
	aD = m.G0
	e = aD - 32
	m.G0 = e
	i = L
f:
	aE = *(*int32)(unsafe.Add(a, _consts[2]))
	if aE != 0 {
		goto L
	}
	Fn2540(m)
	a = m.M
	goto f
M:
	f = P
	goto a
N:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	aY = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aY) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[77]))
	aN = Fn2510(m, aM, 33561962, e)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = n + O
	aJ = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(n)>>4)))) = uint8(N)
	P = n
	goto g
L:
	aF = 0
	aU = *(*int64)(unsafe.Add(a, _consts[78]))
	aV = *(*int64)(unsafe.Add(a, _consts[79]))
	af = aU + aV
	D = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aW = *(*int64)(unsafe.Add(a, _consts[81]))
	if aW < 51 {
		F = D
		goto P
	}
	aX = *(*int64)(unsafe.Add(a, _consts[82]))
	ag = aX << 1
	ah = 134217728
	if ag < ah {
		goto Q
	}
	E = ah
R:
	if D < E {
		goto S
	}
	ai = D
T:
	F = ai
P:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(ak) < uint64(aj) {
		goto U
	}
	r = 0
V:
	al = 1048576
	if uint64(al) < uint64(r) {
		goto W
	}
	am = al
X:
	if uint64(r) < uint64(F) {
		goto Y
	}
	an = F
Z:
	if af < an {
		goto aa
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, af)
	a = m.M
aa:
	if uint32(i) < 8193 {
		goto ab
	}
	aG = Fn2560(m, i, N)
	a = m.M
	P = aG
	goto g
Q:
	E = ag
	goto R
S:
	ai = E
	goto T
U:
	r = int64(uint64(aj-ak) >> 2)
	goto V
W:
	am = r
	goto X
Y:
	an = am
	goto Z
ab:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[75]))))
	aH = Fn2558(m, w)
	a = m.M
	if aH == 0 {
		goto N
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	n = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aI = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aI) <= uint32(n) {
		i = O
		goto f
	}
	goto O
k:
	y = s
	goto l
m:
	S = f
	goto n
q:
	if b == 223 {
		goto ac
	}
	if b != 181 {
		p = b
		goto b
	}
ac:
	a1 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = a2
	Fn1128(m, l0, c+16, 1)
	a = m.M
	goto d
r:
	aZ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = a0
	Fn1128(m, l0, c, 1)
	a = m.M
	goto d
s:
	U = 2147483647
	goto t
}
func Fn1498(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, j, k, g, e, E, F, G, H, d, I, l, f, n, J int32
	var o, p, q int32
	var K, L, N, O, r, s, h, t, P int64
	var i, u, v, w, x, y, z, c, A, B, C float64
	D = m.G0
	b = D - 96
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[7]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8])))
	E = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	if uint32(E) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))) = e + k
	F = *(*int32)(unsafe.Add(a, _consts[10]))
	G = 72
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(G)
	d = e
d:
	I = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 6
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(48))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn2613(m, d, 0, b+48)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	Fn2613(m, d, 1, b+32)
	a = m.M
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	Fn2613(m, d, 2, b+16)
	a = m.M
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	i = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch J + -53 {
	case 0:
		goto e
	case 1:
		goto f
	case 2:
		goto g
	default:
		c = float64(0)
	}
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	q = base.I32_trunc_sat_f64_s(c)
h:
	A = base.F64_convert_i32_s(l3)
	if q&1 != 0 {
		goto i
	}
	B = A
j:
	if l3 != 1 {
		goto k
	}
	C = B
l:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = C
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	P = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn2613(m, d, 3, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 96
	return
c:
	H = Fn2538(m, k, 72)
	a = m.M
	d = H
	goto d
e:
	if base.I32_trunc_sat_f64_u(i) == 58872 {
		goto m
	}
	y = float64(0)
n:
	if h == 6 {
		goto o
	}
	z = float64(0)
p:
	c = z
	goto a
g:
	if base.I32_trunc_sat_f64_u(i) == 58976 {
		goto q
	}
	w = float64(0)
r:
	if h == 6 {
		goto s
	}
	x = float64(0)
t:
	c = x
	goto a
f:
	if base.I32_trunc_sat_f64_u(i) == 58960 {
		goto u
	}
	u = float64(0)
v:
	if h == 6 {
		goto w
	}
	v = float64(0)
x:
	c = v
	goto a
u:
	u = float64(1)
	goto v
w:
	v = u
	goto x
q:
	w = float64(1)
	goto r
s:
	x = w
	goto t
m:
	y = float64(1)
	goto n
o:
	z = y
	goto p
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto y
	}
	o = 2147483647
z:
	if base.F64_ne(c, c) != 0 {
		goto A
	}
	p = o
B:
	q = p
	goto h
y:
	o = -2147483648
	goto z
A:
	p = 0
	goto B
i:
	B = float64(4)
	goto j
k:
	C = A
	goto l
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, i, j, z, k, l, A, B, n, e, f, c, o, C, D int32
	var p, E, q, F, r, s, t, G, H, I, J, K, L, N, O, u int32
	var v, g, w, x, P, h, Q int32
	var d, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = z, B, C, H, J
	y = m.G0
	b = y - 160
	m.G0 = b
	i = -1
	j = 0
e:
	if i == 1 {
		t = j
		goto b
	}
	z = 0
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[126])) = l
	A = *(*int32)(unsafe.Add(a, _consts[127]))
	if k < A {
		q = l
		goto c
	}
	B = 0
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	e = *(*int32)(unsafe.Add(a, _consts[127]))
	if n <= e {
		o = e
		goto f
	}
	f = e
g:
	if f != 0 {
		goto h
	}
	c = 8
i:
	if c < n {
		f = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[127])) = c
	o = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[128]))
	p = Fn932(m, D, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[128])) = p
	if p != 0 {
		goto j
	}
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto k
a:
	O = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if O == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
b:
	if t != 0 {
		goto o
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	Fn1722(m, l0, b+56, b+40, b+24, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = I + -1
	m.G0 = b + 160
	return
c:
	F = *(*int32)(unsafe.Add(a, _consts[128]))
	r = F + q*164 + -164
	s = b + 108
	if s == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
j:
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	q = E
	goto c
h:
	c = f << 1
	goto i
p:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	*(*int32)(unsafe.Add(a, _consts[126])) = K + -1
	X = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, _consts[130]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn1502(m, b+112, b+88)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn2534(m, b+72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
m:
	u = int32(ad)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 108
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto d
	}
	if w == 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if P == w {
		goto q
	}
	h = 0
r:
	if h != 0 {
		goto s
	}
	Fn21(m, g, v)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	i = h
	j = v
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
q:
	h = x
	goto r
}
func Fn1550(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, t, u, e, f, g, v, w, h, i, x, y, j, k, z, A int64
	var l, n int64
	var B, b, o, p, q, c, C, D, E, F, G, H int32
	var I, r, s float64
	d = 0
	B = m.G0
	b = B - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = base.I32_trunc_sat_f64_u(I)
	q = *(*int32)(unsafe.Add(a, uint32(o+p)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	c = Fn1116(m, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	if c == -1 {
		goto d
	}
	if c < q {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
a:
	m.G0 = b + 192
	return
d:
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) != 195 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	G = *(*int32)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(s))))
	if G != 6 {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	l = 4644055640749113344
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	H = Fn2629(m, b+16, b)
	a = m.M
	if H == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(q)
	goto a
b:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(p)
	r = base.F64_convert_i32_s(c)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 195 {
		goto f
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = r
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn1119(m, l0, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
f:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = r
	h = 67
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	Fn1119(m, l0, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto a
}
func Fn1568(m *base.Module, l0 int32, l1 int32) int32 {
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
	bX = *(*float64)(unsafe.Add(a, _consts[92]))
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
	bY = *(*float64)(unsafe.Add(a, _consts[92]))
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
	*(*int32)(unsafe.Add(a, _consts[90])) = D
	ay = D - l0
	az = ay + l0
	bl = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, _consts[90]))
	if ay < 1 {
		aS = bl
		goto f
	}
	bm = 0
	bZ = *(*float64)(unsafe.Add(a, _consts[92]))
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
	bo = *(*int32)(unsafe.Add(a, _consts[90]))
	aE = (bo + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[91]))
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
	bq = Fn2538(m, b, 0)
	a = m.M
	j = bq
a:
	aH = 2147483647
	if uint32(j) < uint32(aH) {
		goto F
	}
	I = aH
G:
	ba = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(ba, float64(0)) != 0 {
		goto h
	}
	by = 0
	bz = *(*int32)(unsafe.Add(a, _consts[90]))
	aI = bz << 3
	if aI == by {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aJ+I, aJ+base.I32_trunc_sat_f64_u(ba), aI)
h:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	bA = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[91])) = b
z:
	bd = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bd
	*(*int64)(unsafe.Add(a, uint32(d))) = bd
	bB = 0
	bC = *(*int32)(unsafe.Add(a, _consts[90]))
	bb = *(*float64)(unsafe.Add(a, _consts[92]))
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
	bE = *(*int32)(unsafe.Add(a, _consts[90]))
	aP = bE + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = aP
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
	*(*int32)(unsafe.Add(a, _consts[90])) = P + l0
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
	bG = *(*int32)(unsafe.Add(a, _consts[90]))
	aT = (bG + 1) << 3
	L = *(*int32)(unsafe.Add(a, _consts[91]))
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
	bI = Fn2538(m, c, 0)
	a = m.M
	k = bI
b:
	aW = 2147483647
	if uint32(k) < uint32(aW) {
		goto U
	}
	O = aW
V:
	bc = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(bc, float64(0)) != 0 {
		goto j
	}
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[90]))
	aX = bR << 3
	if aX == bQ {
		goto j
	}
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aY+O, aY+base.I32_trunc_sat_f64_u(bc), aX)
j:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	bS = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(O)
	*(*int32)(unsafe.Add(a, _consts[91])) = c
O:
	be = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = be
	*(*int64)(unsafe.Add(a, uint32(d))) = be
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[90]))
	b0 = *(*float64)(unsafe.Add(a, _consts[92]))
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
	bW = *(*int32)(unsafe.Add(a, _consts[90]))
	a4 = bW + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = a4
	a5 = aZ
	a6 = a4
	goto K
g:
	bp = Fn2525(m, l)
	a = m.M
	aF = bp
	goto C
A:
	l = base.F64_convert_i32_s(G)
	goto B
E:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[75]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<1)+uint32(_consts[7]))))
	H = aG * 12
	g = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8])))
	br = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	if uint32(br) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[8]))) = g + u
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bx = Fn2538(m, u, 0)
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
	bH = Fn2525(m, n)
	a = m.M
	aU = bH
	goto R
P:
	n = base.F64_convert_i32_s(L)
	goto Q
T:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[75]))))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<1)+uint32(_consts[7]))))
	N = aV * 12
	h = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8])))
	bJ = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[9])))
	if uint32(bJ) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[8]))) = h + v
	bK = 0
	bL = *(*int32)(unsafe.Add(a, _consts[10]))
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
	bP = Fn2538(m, v, 0)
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
func Fn1631(m *base.Module, l0 int32) int32 {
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
	a2 = *(*float64)(unsafe.Add(a, _consts[131]))
	if base.F64_ne(a2, float64(0)) != 0 {
		goto i
	}
	Fn1059(m, b)
	a = m.M
i:
	am = 0
	s = *(*int32)(unsafe.Add(a, _consts[90]))
	t = *(*int32)(unsafe.Add(a, _consts[132]))
	if t < 1 {
		B = s
		goto d
	}
	an = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	a3 = *(*float64)(unsafe.Add(a, _consts[131]))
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
	aK = *(*int32)(unsafe.Add(a, _consts[90]))
	W = (aK + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[91]))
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
	aM = Fn2538(m, d, 0)
	a = m.M
	k = aM
b:
	Z = 2147483647
	if uint32(k) < uint32(Z) {
		goto u
	}
	A = Z
v:
	ai = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(ai, float64(0)) != 0 {
		goto f
	}
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[90]))
	aa = aV << 3
	if aa == aU {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ab+A, ab+base.I32_trunc_sat_f64_u(ai), aa)
f:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	aW = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[91])) = d
o:
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	aZ = *(*int32)(unsafe.Add(a, _consts[90]))
	a5 = *(*float64)(unsafe.Add(a, _consts[92]))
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
	a1 = *(*int32)(unsafe.Add(a, _consts[90]))
	ag = a1 + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = ag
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
	as = *(*int32)(unsafe.Add(a, _consts[90]))
	J = (as + 1) << 3
	v = *(*int32)(unsafe.Add(a, _consts[91]))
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
	au = Fn2538(m, c, 0)
	a = m.M
	i = au
c:
	N = 2147483647
	if uint32(i) < uint32(N) {
		goto E
	}
	x = N
F:
	ah = *(*float64)(unsafe.Add(a, _consts[92]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto h
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[90]))
	O = aD << 3
	if O == aC {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, P+x, P+base.I32_trunc_sat_f64_u(ah), O)
h:
	*(*int64)(unsafe.Add(a, _consts[93])) = 195
	aE = 0
	*(*float64)(unsafe.Add(a, _consts[92])) = base.F64_convert_i32_u(x)
	*(*int32)(unsafe.Add(a, _consts[91])) = c
y:
	aj = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[90]))
	a4 = *(*float64)(unsafe.Add(a, _consts[92]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[90]))
	U = aI + 1
	*(*int32)(unsafe.Add(a, _consts[90])) = U
	j = U
	f = -1
	goto a
n:
	ap = *(*int32)(unsafe.Add(a, uint32(p)))
	j = o
	f = ap
	goto a
g:
	at = Fn2525(m, l)
	a = m.M
	K = at
	goto B
z:
	l = base.F64_convert_i32_s(v)
	goto A
D:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[75]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[7]))))
	w = L * 12
	e = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	av = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[9])))
	if uint32(av) <= uint32(e) {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))) = e + q
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aB = Fn2538(m, q, 0)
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
	aL = Fn2525(m, n)
	a = m.M
	X = aL
	goto r
p:
	n = base.F64_convert_i32_s(y)
	goto q
t:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[75]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[7]))))
	z = Y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	aN = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	if uint32(aN) <= uint32(g) {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8]))) = g + r
	aO = 0
	aP = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aT = Fn2538(m, r, 0)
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
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	x = *(*int32)(unsafe.Add(a, _consts[133]))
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
	*(*int32)(unsafe.Add(a, _consts[133])) = k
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
	*(*int32)(unsafe.Add(a, _consts[133])) = p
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
	*(*int32)(unsafe.Add(a, _consts[133])) = K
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
func Fn1687(m *base.Module) {
	a := m.M
	var f, b, u, v, g, w, x, h, i, y, j, z, c, A, B, k int32
	var C, D, l, n, E, F, d, G, H, o, I, J, p, q, K, L int32
	var e, N, O, r, P, Q, s, t, R int32
	var S, T, U, V int64
	_, _, _, _, _, _, _, _ = x, D, J, Q, S, T, U, V
	f = *(*int32)(unsafe.Add(a, _consts[134]))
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
	c = *(*int32)(unsafe.Add(a, _consts[135]))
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
	d = *(*int32)(unsafe.Add(a, _consts[135]))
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
	e = *(*int32)(unsafe.Add(a, _consts[136]))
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
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1751(m, l0, b+32, b+16, b, 2, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto e
	}
	m.G0 = b + 80
	return
h:
	Fn2536(m, 42, 0)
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
	j = Fn2516(m, C, 4)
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
	n = Fn2516(m, E, 4)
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
func Fn1747(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, g, d, c, y, e, f, z, h, i, j int32
	var k, A, l, B, n, o, C, D, E, F, G int32
	var p, H, I, J, q, K, L, N, O, P, Q, R, S int64
	var r, s, T, U float64
	t = m.G0
	b = t - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+48)) < 131073 {
		goto c
	}
	Fn936(m, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	Fn2536(m, 42, 119648)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = y
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[137])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + z
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = U
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(j) {
		goto a
	}
	A = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l == A {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(c) >> 5)
	o = B + n&134217472 + n&224
	K = *(*int64)(unsafe.Add(a, uint32(o)))
	L = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if K&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(L^-1) == 0 {
		goto a
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(c)>>9)))) = uint8(D)
a:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2112
	return
g:
	if p == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	w = Fn2522(m, b+32)
	a = m.M
	if w == 0 {
		goto e
	}
	goto d
h:
	Fn2536(m, 42, 119608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(T)
	goto j
f:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn1564(m, b+2096, b+16, 119600, b, 1481336, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, g, d, c, y, e, f, z, h, i, j int32
	var k, A, l, B, n, o, C, D, E, F, G int32
	var p, H, I, J, q, K, L, N, O, P, Q, R, S int64
	var r, s, T, U float64
	t = m.G0
	b = t - 2112
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+48)) < 131073 {
		goto c
	}
	Fn936(m, b+48)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto g
	}
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
e:
	Fn2536(m, 42, 119704)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto h
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto i
	}
	c = g
j:
	if c == 0 {
		e = g
		goto k
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = y
k:
	if e == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[138])))
	if int32(uint32(f)>>16) != e {
		goto f
	}
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + z
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = U
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < uint32(j) {
		goto a
	}
	A = 0
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if l == A {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	n = int32(uint32(c) >> 5)
	o = B + n&134217472 + n&224
	K = *(*int64)(unsafe.Add(a, uint32(o)))
	L = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if K&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(L^-1) == 0 {
		goto a
	}
l:
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(c)>>9)))) = uint8(D)
a:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	m.G0 = b + 2112
	return
g:
	if p == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	w = Fn2522(m, b+32)
	a = m.M
	if w == 0 {
		goto e
	}
	goto d
h:
	Fn2536(m, 42, 119608)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	c = base.I32_trunc_sat_f64_u(T)
	goto j
f:
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn1564(m, b+2096, b+16, 119696, b, 1481408, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2425(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn509(m, l0, f, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 272
	return
}
func Fn2475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2473(m, l0, b+160, b+144, b+128, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561786
	n = *(*int32)(unsafe.Add(a, _consts[77]))
	o = Fn2510(m, n, 33561804, c)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(L)
	e = *(*int32)(unsafe.Add(a, uint32(i+d)))
	if 1845 <= uint32(e) {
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
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[139])))
	m.T0[j].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(d)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn2483(m *base.Module) {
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
	base.MemoryCopy(m, g+147456, int32(33751040), int32(7728))
	p = int32(*(*int16)(unsafe.Add(a, _consts[140])))
	if p != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 28
	d = -1
a:
	if d < 16385 {
		goto m
	}
	base.MemoryCopy(m, g+16384, int32(33619968), int32(131072))
e:
	Fn1749(m)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto n
	}
	m.G0 = b + 4128
	return
m:
	ad = 33561515
	aK = int32(*(*int8)(unsafe.Add(a, _consts[142])))
	aL = Fn912(m, 33561722, aK, 4)
	a = m.M
	if aL != 0 {
		goto o
	}
	aM = 0
	*(*int32)(unsafe.Add(a, _consts[141])) = 28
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
	G = Fn912(m, i, 10, ah)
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
	aV = Fn1700(m, b+32, 33561561, b)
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
	Q = Fn912(m, l, 10, aq)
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
	a3 = Fn1705(m, c)
	a = m.M
q:
	base.MemoryCopy(m, g+16384, int32(33619968), int32(131072))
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
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[143]))))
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
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[143]))))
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
	aN = Fn1663(m, ad)
	a = m.M
	E = Fn1671(m, 33561477, aN)
	a = m.M
	if E < ae {
		F = ae
		goto k
	}
	af = Fn1685(m, E, ad)
	a = m.M
	if af != 0 {
		F = af
		goto k
	}
	aO = Fn934(m, E)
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
	aj = Fn1689(m, c)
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
	as = Fn1689(m, c)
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
	ba = Fn1705(m, c)
	a = m.M
	bb = m.G0
	Z = bb - 16
	m.G0 = Z
	bc = *(*int32)(unsafe.Add(a, _consts[144]))
	aF = Fn1667(m, b+32, Z+12, 33776180, bc)
	a = m.M
	aG = -1
	if aF != aG {
		goto ac
	}
	*(*int32)(unsafe.Add(a, _consts[141])) = 44
	aa = aG
ad:
	m.G0 = Z + 16
	base.MemoryCopy(m, g+16384, int32(33619968), int32(131072))
	if aa < 0 {
		goto e
	}
	bf = Fn934(m, aa)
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
	bd = *(*int32)(unsafe.Add(a, _consts[145]))
	be = Fn1669(m, aF, bd, 67108864)
	a = m.M
	aa = be
	goto ad
n:
	return
}
func Fn2504(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var s, t, c, u, T, d, i, v, U, e, j, w, V, f, x, b int32
	var k, y, z, A, l, B, g, C, W, n, D, E, F, G, h, X int32
	var H, I, Y, J, o int32
	var K, L, N, p, O, q, P, Q, r, R, S int64
	s = -1
	if uint64(l0+-67908586878892801) < 18310926899920143615 {
		o = s
	} else {
		K = l0 + -951868800
		L = 86400
		N = base.I64_div_s(K, L)
		p = K - N*L
		O = 63
		q = p>>(uint(O)%64) + N
		P = 146097
		Q = base.I64_div_s(q, P)
		r = q - Q*P
		t = base.I32_wrap_i64(r)
		if r < 0 {
			c = t + 146097
		} else {
			c = t
		}
		u = 36524
		T = base.I32_div_u_s(c, u)
		if uint32(c+-146096) < uint32(u) {
			d = 3
		} else {
			d = T
		}
		i = d*-36524 + c
		v = 1461
		U = base.I32_div_s(i, v)
		if uint32(i+-36525) < uint32(v) {
			e = 24
		} else {
			e = U
		}
		j = e*-1461 + i
		w = 365
		V = base.I32_div_s(j, w)
		if uint32(j+-1460) < uint32(w) {
			f = 3
		} else {
			f = V
		}
		x = 31
		R = base.I64_rem_s(q+3, int64(7))
		b = f*-365 + j
		if b < x {
			g = 0
			C = b
		} else {
			k = 0
			y = x
			z = b
			for {
				A = k + 1
				l = z - y
				B = int32(*(*int8)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))))
				if B <= l {
					k = A
					y = B
					z = l
					continue
				}
				break
				break
			}
			g = A
			C = l
		}
		W = base.B2i32(9 < uint32(g))
		S = (r>>(uint(O)%64)+Q)*400 + base.I64_extend_i32_s(e<<2+d*100+f) + base.I64_extend_i32_u(W)
		if uint64(S+-2147483548) < 18446744069414584320 {
			o = s
		} else {
			n = 0
			if b < 306 {
				D = b + base.B2i32(f == n)&(base.B2i32(d == n)|base.B2i32(e != n)) + 59
			} else {
				D = b + -306
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+28)) = D
			E = base.I32_wrap_i64(R)
			if R < 0 {
				F = E + 7
			} else {
				F = E
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+24)) = F
			*(*int32)(unsafe.Add(a, uint32(l1)+12)) = C + 1
			G = base.I32_wrap_i64(p)
			if p < 0 {
				h = G + 86400
			} else {
				h = G
			}
			X = base.I32_div_u_s(h, int32(3600))
			*(*int32)(unsafe.Add(a, uint32(l1)+8)) = X
			*(*int32)(unsafe.Add(a, uint32(l1)+20)) = base.I32_wrap_i64(S) + 100
			H = 60
			I = base.I32_div_u_s(h, H)
			Y = base.I32_rem_u_s(I, H)
			*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Y
			if 9 < uint32(g) {
				J = -10
			} else {
				J = 2
			}
			*(*int32)(unsafe.Add(a, uint32(l1)+16)) = J + g
			*(*int32)(unsafe.Add(a, uint32(l1))) = h - I*60
			o = 0
		}
	}
	return o
}
func Fn2519(m *base.Module, l0 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[147]))
	s = *(*int32)(unsafe.Add(a, _consts[148]))
	if b == s {
		goto d
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[150]))
	Q = *(*int32)(unsafe.Add(a, _consts[149]))
	H = b
	I = s
	J = P
	K = Q
e:
	*(*int32)(unsafe.Add(a, uint32(K+(I+-1)&(H+J)<<2))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[147])) = ab + 1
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
	k = Fn930(m, t+16, 4)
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
	c = *(*int32)(unsafe.Add(a, _consts[149]))
	if b == u {
		goto a
	}
	v = b & 3
	f = b + -1
	w = *(*int32)(unsafe.Add(a, _consts[150]))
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
	X = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = X
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[151]))) = j
o:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[148])) = h
	*(*int32)(unsafe.Add(a, _consts[149])) = d
	*(*int32)(unsafe.Add(a, _consts[150])) = G
	Z = *(*int32)(unsafe.Add(a, _consts[147]))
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
	*(*int32)(unsafe.Add(a, _consts[141])) = 48
	d = R
	goto j
b:
	goto o
n:
	D = 16
	E = 32 - base.I32_clz(int32(uint32(r+65543)>>(uint(D)%32))+-1)
	F = E & 65535 << 2
	Y = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(j+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = Y
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[152]))) = j
	goto b
}
func Fn2534(m *base.Module, l0 int32) {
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
	*(*int64)(unsafe.Add(a, _consts[130])) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[129])) = X
	Fn2535(m)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	if 1 <= k {
		goto e
	}
	y = int32(*(*uint8)(unsafe.Add(a, _consts[153])))
	if y != 0 {
		goto b
	}
	z = 1
	*(*uint8)(unsafe.Add(a, _consts[153])) = uint8(z)
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn1015(m, b+32, b+16)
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
	c = *(*int32)(unsafe.Add(a, _consts[77]))
	D = Fn2489(m, 33561776, 9, 1, c)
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
	Fn2508(m)
	a = m.M
	Fn1687(m)
	a = m.M
	Fn1664(m, 1)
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
	T = *(*int32)(unsafe.Add(a, _consts[77]))
	U = m.G0
	u = 16
	j = U - u
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	V = Fn2495(m, T, 33561789, b)
	a = m.M
	m.G0 = j + u
	Fn2508(m)
	a = m.M
	Fn1687(m)
	a = m.M
	Fn1664(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	O = *(*int32)(unsafe.Add(a, _consts[128]))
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
	L = *(*int32)(unsafe.Add(a, _consts[77]))
	N = Fn2489(m, 33561830, 19, s, L)
	a = m.M
	Fn2508(m)
	a = m.M
	Fn1687(m)
	a = m.M
	Fn1664(m, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	f = p
	goto k
c:
	H = Fn2506(m, c, q)
	a = m.M
	goto l
d:
	K = Fn2506(m, c, h)
	a = m.M
	goto m
}
func Fn2538(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ae, b, d, af, ag, g, z, ah, ai, l, A, B, aj, C, e, D int32
	var ak, al, am, an, E, ao, ap, aq, ar, as, f, at, au, av, n, F int32
	var G, o, h, H, I, aw, J, ax, ay, p, az, i, q, c, aA, aB int32
	var aC, K, L, N, aD, aE, j, r, aF, aG, aH, aI, s, aJ int32
	var aK, aL, t, u, aM, aN, O, P, v, Q, w, R, S, k, T, U int64
	var V, aO, aP, W, x, X, Y, y, Z, aa, ab, aQ, aR, ac, ad, aS int64
	var aT int64
	_, _, _, _, _, _, _, _, _, _, _ = ah, aj, al, an, ap, aq, ar, at, aw, aF, aJ
	ae = m.G0
	b = ae - 32
	m.G0 = b
	d = l0
c:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if af != 0 {
		goto g
	}
	ag = m.G0
	g = ag - 16
	m.G0 = g
	z = base.MemoryGrow(m, int32(2048))
	a = m.M
	if z == -1 {
		goto h
	}
	ah = 0
	*(*int64)(unsafe.Add(a, _consts[154])) = 134217728
	*(*int32)(unsafe.Add(a, _consts[1])) = z << 16
	ai = *(*int32)(unsafe.Add(a, _consts[155]))
	l = (ai + 8191) & -8192
	*(*int32)(unsafe.Add(a, _consts[2])) = l
	*(*int32)(unsafe.Add(a, _consts[56])) = l
	A = l + 65536
	if 134217729 <= uint32(A) {
		goto i
	}
	B = base.MemoryGrow(m, int32(300))
	a = m.M
	if B == -1 {
		goto j
	}
	aj = 0
	C = 16
	e = B << (uint(C) % 32)
	*(*int32)(unsafe.Add(a, _consts[10])) = e
	*(*int32)(unsafe.Add(a, _consts[4])) = e + 8388608
	*(*int32)(unsafe.Add(a, _consts[3])) = e + 12582912
	*(*int32)(unsafe.Add(a, _consts[102])) = e + 12845056
	*(*int32)(unsafe.Add(a, _consts[103])) = e + 13369344
	m.G0 = g + C
	goto c
k:
	r = 16
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b+r))) = aG
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aT = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aT) >> 20)
	aH = *(*int32)(unsafe.Add(a, _consts[77]))
	aI = m.G0
	s = aI - r
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = b
	aJ = Fn2495(m, aH, 33561962, b)
	a = m.M
	m.G0 = s + r
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))) = c + i
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	if l1 == 250 {
		goto m
	}
	K = aB
n:
	if uint32(l1) < 196 {
		goto o
	}
	L = K
p:
	if l1 != 0 {
		goto q
	}
	N = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(c)>>4)))) = uint8(N)
	if l1 != 0 {
		j = c
		goto a
	}
	if i == 0 {
		j = c
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aE+c, aD, i)
	j = c
	goto a
g:
	aq = 0
	aK = *(*int64)(unsafe.Add(a, _consts[78]))
	aL = *(*int64)(unsafe.Add(a, _consts[79]))
	t = aK + aL
	u = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	aM = *(*int64)(unsafe.Add(a, _consts[81]))
	if aM < 51 {
		w = u
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[82]))
	O = aN << 1
	P = 134217728
	if O < P {
		goto t
	}
	v = P
u:
	if u < v {
		goto v
	}
	Q = u
w:
	w = Q
s:
	R = 134217728
	S = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(S) < uint64(R) {
		goto x
	}
	k = 0
y:
	T = 1048576
	if uint64(T) < uint64(k) {
		goto z
	}
	U = T
A:
	if uint64(k) < uint64(w) {
		goto B
	}
	V = w
C:
	if t < V {
		goto D
	}
	ar = 0
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	as = m.G0
	f = as - 16
	m.G0 = f
	at = Fn1088(m, 33758772, f)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[156])) = 1
	aO = *(*int64)(unsafe.Add(a, _consts[157]))
	aP = *(*int64)(unsafe.Add(a, uint32(f)))
	au = *(*int32)(unsafe.Add(a, uint32(f)+8))
	av = base.I32_div_s(au, int32(1000000))
	W = aP*1000 + base.I64_extend_i32_s(av)
	*(*int64)(unsafe.Add(a, _consts[157])) = W
	x = *(*int64)(unsafe.Add(a, _consts[82]))
	X = x << 3
	Y = 1048576
	if uint64(Y) < uint64(X) {
		goto E
	}
	y = Y
F:
	Z = 8388608
	if uint64(y) < uint64(Z) {
		goto G
	}
	aa = Z
H:
	if 8388607 < uint64(x) {
		goto I
	}
	n = base.I32_wrap_i64(aa)
J:
	ab = W - aO
	if 49 < ab {
		goto K
	}
	F = *(*int32)(unsafe.Add(a, _consts[80]))
	G = F << 1
	if uint32(n) < uint32(G) {
		h = F
		goto d
	}
	I = G
L:
	*(*int32)(unsafe.Add(a, _consts[80])) = I
b:
	aw = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[81]))
	J = base.B2i32(8388607 < uint64(x)) & base.B2i32(aQ < 51)
	Fn2546(m, J)
	a = m.M
	aR = *(*int64)(unsafe.Add(a, _consts[158]))
	ac = 1
	if ac < t {
		goto M
	}
	ad = ac
N:
	aS = base.I64_div_s(aR*100, ad)
	*(*int64)(unsafe.Add(a, _consts[81])) = aS
	if J != 1 {
		goto e
	}
	ax = Fn2543(m, 0)
	a = m.M
	if ax == 0 {
		goto e
	}
	Fn2546(m, 0)
	a = m.M
e:
	m.G0 = f + 16
D:
	if uint32(d) < 8193 {
		goto O
	}
	ay = Fn2560(m, d, l1)
	a = m.M
	j = ay
	goto a
j:
	E = 1
	ao = *(*int32)(unsafe.Add(a, _consts[77]))
	ap = Fn2489(m, 33561850, 39, E, ao)
	a = m.M
	Fn2509(m, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(A&-1048576) + 1048576
	am = *(*int32)(unsafe.Add(a, _consts[77]))
	an = Fn2510(m, am, 33561924, g)
	a = m.M
	Fn2509(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = 1
	ak = *(*int32)(unsafe.Add(a, _consts[77]))
	al = Fn2489(m, 33561890, 33, D, ak)
	a = m.M
	Fn2509(m, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	v = O
	goto u
v:
	Q = v
	goto w
x:
	k = int64(uint64(R-S) >> 2)
	goto y
z:
	U = k
	goto A
B:
	V = U
	goto C
E:
	y = X
	goto F
G:
	aa = y
	goto H
I:
	n = 33554432
	goto J
f:
	I = int32(uint32(H) >> 1)
	goto L
P:
	if uint32(o) < 1048577 {
		goto b
	}
	H = o
	goto f
d:
	if uint32(h) <= uint32(n) {
		goto b
	}
	if 1048576 < uint32(h) {
		H = h
		goto f
	}
	goto b
K:
	o = *(*int32)(unsafe.Add(a, _consts[80]))
	if 1000 < uint64(ab) {
		goto P
	}
	h = o
	goto d
M:
	ad = t
	goto N
O:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[75]))))
	az = Fn2558(m, p)
	a = m.M
	if az == 0 {
		goto k
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[7]))))
	q = p * 12
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	aA = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	if uint32(aA) <= uint32(c) {
		d = i
		goto c
	}
	goto l
m:
	K = l1
	goto n
o:
	L = l1
	goto p
q:
	N = L
	goto r
}
func Fn2543(m *base.Module, l0 int64) int32 {
	a := m.M
	var N, n, O, P, Q, R, d int32
	var S, o, c, p, l, q, r, T, s, t, u, v, w, x, y, z int64
	var A, b, U, e, B, V, f, C, W, g, D, X, h, E, Y, i int64
	var F, Z, j, G, aa, k, H, ab, I, ac, J, K, L int64
	_, _, _ = N, O, P
	N = 0
	n = 1
	S = *(*int64)(unsafe.Add(a, _consts[159]))
	o = S + l0
	c = *(*int64)(unsafe.Add(a, _consts[82]))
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
		T = *(*int64)(unsafe.Add(a, _consts[160]))
		s = *(*int64)(unsafe.Add(a, _consts[161]))
		t = *(*int64)(unsafe.Add(a, _consts[162]))
		u = *(*int64)(unsafe.Add(a, _consts[163]))
		v = *(*int64)(unsafe.Add(a, _consts[164]))
		w = *(*int64)(unsafe.Add(a, _consts[165]))
		x = *(*int64)(unsafe.Add(a, _consts[166]))
		y = *(*int64)(unsafe.Add(a, _consts[167]))
		z = *(*int64)(unsafe.Add(a, _consts[168]))
		if uint64(z) < uint64(c) {
			A = z
		} else {
			A = c
		}
		P = 0
		b = *(*int64)(unsafe.Add(a, _consts[169]))
		U = *(*int64)(unsafe.Add(a, _consts[170]))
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
		V = *(*int64)(unsafe.Add(a, _consts[171]))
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
		W = *(*int64)(unsafe.Add(a, _consts[172]))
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
		X = *(*int64)(unsafe.Add(a, _consts[173]))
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
		Y = *(*int64)(unsafe.Add(a, _consts[174]))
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
		Z = *(*int64)(unsafe.Add(a, _consts[175]))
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
		aa = *(*int64)(unsafe.Add(a, _consts[176]))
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
		ab = *(*int64)(unsafe.Add(a, _consts[177]))
		if b-ab < 8 {
			I = H
		} else {
			I = k
		}
		ac = *(*int64)(unsafe.Add(a, _consts[81]))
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
			R = *(*int32)(unsafe.Add(a, _consts[56]))
			if uint32(R) < 1073741825 {
				d = Q
			} else {
				d = base.B2i32(67108864 < o)
			}
		}
	}
	return d
}
func Fn2547(m *base.Module, l0 int32) {
	a := m.M
	var d, h, i, C, D, j, k, p, e, b, E, F, q, r, G, H int32
	var s, t, u, n, I, J, f, v, l, w, x, y, g, c, K int32
	var L, z, N, O, o, A, P, B, Q, R int64
	_ = K
	d = l0 * 12
	if 23 < uint32(l0+-32) {
		e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
		b = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
		if uint32(e) <= uint32(b) {
			g = b
			c = e
		} else {
			E = 0
			F = *(*int32)(unsafe.Add(a, _consts[103]))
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
				I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[179]))))
				J = *(*int32)(unsafe.Add(a, _consts[4]))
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
					P = *(*int64)(unsafe.Add(a, uint32(I<<3+33762560+int32(uint32(f-s<<9&268434944)>>3)&536870904)))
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
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178])))
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[8])))
		if uint32(i) <= uint32(h) {
			g = h
			c = i
		} else {
			C = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[7]))))
			D = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[178]))) = c
	K = 0
	R = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, _consts[79])) = R + base.I64_extend_i32_u(c-g)
	return
}
func Fn2553(m *base.Module) {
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
	y = Fn2596(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[180]))
	A = Fn2589(m, z)
	a = m.M
	if y|A == 0 {
		goto b
	}
a:
	f = *(*int32)(unsafe.Add(a, _consts[181]))
	if f < 1 {
		goto e
	}
	B = 0
	g = f + -1
	*(*int32)(unsafe.Add(a, _consts[181])) = g
	C = *(*int32)(unsafe.Add(a, _consts[182]))
	h = C + g<<3
	D = *(*int32)(unsafe.Add(a, uint32(h)))
	E = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn2550(m, D, E)
	a = m.M
	goto a
b:
	Fn2597(m)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[187]))
	if l < 1 {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[188]))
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
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(s) < uint32(P) {
		t = r
		goto j
	}
d:
	Q = Fn2575(m, d, q)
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
	Fn2600(m)
	a = m.M
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[180]))
	T = Fn2590(m, S)
	a = m.M
	if T == R {
		goto l
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[189])) = v
	*(*int32)(unsafe.Add(a, _consts[190])) = v
l:
	m.G0 = b + 32
	return
e:
	i = *(*int32)(unsafe.Add(a, _consts[183]))
	if i != 0 {
		goto m
	}
	F = Fn2596(m)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[180]))
	H = Fn2589(m, G)
	a = m.M
	if F|H == 0 {
		goto b
	}
	goto a
m:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[183])) = i + -1
	j = *(*int32)(unsafe.Add(a, _consts[184]))
	*(*int32)(unsafe.Add(a, _consts[184])) = (j + 1) & 15
	k = j << 4
	U = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[185])))
	J = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[186])))
	Fn2551(m, U, J)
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
func Fn2568(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, q, r, I, i, J, K, L, N, O, s, P, t, u, Q, e int32
	var R, S, v, w, d, T, U, x, j, V, k, W, X, Y, Z, aa int32
	var l, y, c, z, f, b, ab, A, ac, ad, n, ae, af, ag, ah, ai int32
	var B, C, g int32
	var aj, h, ak, D, al, o, am, E, F, G, p int64
	_ = ab
	if !(1 <= l0) {
		return 0
	}
	H = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	r = int32(uint32(l0) >> 5)
	aj = *(*int64)(unsafe.Add(a, uint32(q+r&67108608+r&224)))
	if int64(uint64(aj)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, _consts[102]))
	i = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+i))))
	switch J + -1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
		s = H
	}
j:
	h = base.I64_extend_i32_u(s)
c:
	u = 0
	if h < 16 {
		g = u
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Q + l0
	R = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if R != 0 {
		goto k
	}
	S = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + l0
	d = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if d < 1 {
		c = S
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	x = int32(uint32(d) >> 5)
	ak = *(*int64)(unsafe.Add(a, uint32(U+x&67108608+x&224)))
	if int64(uint64(ak)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		c = T
		goto a
	}
	j = 0
	V = *(*int32)(unsafe.Add(a, _consts[102]))
	k = int32(uint32(d) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+k))))
	switch W + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = j
	}
a:
	return c
b:
	return g
g:
	P = 0
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(t) <= uint32(l0) {
		g = P
		goto b
	}
	h = base.I64_extend_i32_u(t) - base.I64_extend_i32_u(l0)
	goto c
i:
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	O = *(*int32)(unsafe.Add(a, uint32(N+i*12)+8))
	s = O << 13
	goto j
h:
	K = *(*int32)(unsafe.Add(a, _consts[103]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+i*12))))
	h = base.I64_extend_i32_u(L)
	goto c
k:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(f) < uint32(z) {
		g = u
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b != 0 {
		goto n
	}
	return base.B2i32(z == 0)
d:
	if uint32(l) < 80 {
		c = j
		goto a
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(v+d)+19)))
	if y&224 != 160 {
		c = j
		goto a
	}
	D = base.I64_extend_i32_u(y & 31)
	al = int64(*(*uint32)(unsafe.Add(a, uint32(w))))
	c = base.B2i32(uint64(al) <= uint64(int64(1)<<(uint(D)%64))) & base.B2i32(uint64(int64(20)<<(uint(D)%64)) <= uint64(base.I64_extend_i32_u(l)))
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, _consts[103]))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+k*12)+8))
	l = aa << 13
	goto d
l:
	X = *(*int32)(unsafe.Add(a, _consts[103]))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X+k*12))))
	l = Y
	goto d
n:
	if uint32(f) < 9 {
		goto o
	}
	o = base.I64_extend_i32_u(f) * 9
p:
	if b != l0+16 {
		goto q
	}
	return base.B2i32(uint64(o+16) <= uint64(h))
o:
	o = base.I64_extend_i32_u(f<<3+8) & 65528
	goto p
q:
	ab = base.B2i32(b < 1)
	if b < 1 {
		goto e
	}
	A = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(q+A&67108608+A&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto e
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[102]))
	n = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+n))))
	switch ae + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		B = ac
	}
t:
	p = base.I64_extend_i32_u(B)
f:
	g = base.B2i32(o <= p)
	goto b
e:
	E = -1
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(C) <= uint32(b) {
		goto u
	}
	F = base.I64_extend_i32_u(C) - base.I64_extend_i32_s(b)
v:
	if b < 1 {
		goto w
	}
	G = F
x:
	p = G
	goto f
s:
	ah = *(*int32)(unsafe.Add(a, _consts[103]))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n*12)+8))
	B = ai << 13
	goto t
r:
	af = *(*int32)(unsafe.Add(a, _consts[103]))
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(af+n*12))))
	p = base.I64_extend_i32_u(ag)
	goto f
u:
	F = E
	goto v
w:
	G = E
	goto x
}
func Fn2569(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, h, i, y, d, z, A, B, C, D, j, E, k, F, e, l int32
	var n, o, b, G, p, H, I, f, J, K, L, N, O, q, r, s int32
	var P, c, t, Q, u, v, w, g int64
	_ = G
	if !(1 <= l0) {
		return 0
	}
	x = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	i = int32(uint32(l0) >> 5)
	P = *(*int64)(unsafe.Add(a, uint32(h+i&67108608+i&224)))
	if int64(uint64(P)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[102]))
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
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(k) <= uint32(l0) {
		s = E
		goto b
	}
	c = base.I64_extend_i32_u(k) - base.I64_extend_i32_u(l0)
	goto a
g:
	C = *(*int32)(unsafe.Add(a, _consts[103]))
	D = *(*int32)(unsafe.Add(a, uint32(C+d*12)+8))
	j = D << 13
	goto h
f:
	A = *(*int32)(unsafe.Add(a, _consts[103]))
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
	I = *(*int32)(unsafe.Add(a, _consts[102]))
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
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	O = *(*int32)(unsafe.Add(a, uint32(N+f*12)+8))
	q = O << 13
	goto o
m:
	K = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn2585(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[4]))
	c = n + int32(uint32(l0)>>5)&67108832
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	i = int32(uint32(l0) >> 4)
	d = int64(1) << (uint(base.I64_extend_i32_u(i)) % 64)
	if Q&d == 0 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[191]))
	if p == o {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if R&d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[192])) = 1
f:
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l&d != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l | d
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[102]))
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
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if E == D {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[102]))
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
	A = *(*int32)(unsafe.Add(a, _consts[10]))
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
	v = *(*int32)(unsafe.Add(a, _consts[103]))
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
	O = *(*int32)(unsafe.Add(a, _consts[10]))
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
	I = *(*int32)(unsafe.Add(a, _consts[103]))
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
func Fn2590(m *base.Module, l0 int32) int32 {
	a := m.M
	var aa, e, p, ab, B, ac, ad, ae, f, C, q, r, h, i, s, D int32
	var l, E, af, j, t, g, ag, F, G, H, I, J, K, L, N, ah int32
	var u, O, ai, aj, b, v, P, w, ak, al, x, Q, n, am, y int32
	var an, c, ao, R, z, S, T, U, V, W, ap, X, aq, ar int64
	var Y, as, d, o, A, k, Z float64
	aa = m.G0
	e = aa - 16
	m.G0 = e
	p = 1
	if l0 < p {
		y = p
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	B = int32(uint32(l0) >> 5)
	an = *(*int64)(unsafe.Add(a, uint32(ab+B&67108608+B&224)))
	if int64(uint64(an)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		y = p
		goto b
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[193]))
	ae = *(*int32)(unsafe.Add(a, _consts[191]))
	if ae != 0 {
		goto h
	}
	f = ac
i:
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	q = C + l0
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(r) <= uint32(f) {
		n = f
		goto j
	}
	h = l0 + f<<4 + C + 16
	i = f
	s = f
k:
	c = *(*int64)(unsafe.Add(a, uint32(h+-8)))
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	Y = base.F64_reinterpret_i64(c)
	l = 1
	o = Y
	A = Y
c:
	E = base.I32_trunc_sat_f64_s(A)
	if E < 1 {
		j = l
		k = o
		goto d
	}
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(E) < uint32(af) {
		goto m
	}
	j = l
	k = o
d:
	t = 1
	if uint32(j) < 3 {
		b = t
		goto a
	}
	if j != 4 {
		Z = k
		goto n
	}
	if base.F64_lt(k, float64(2.251799813685248e+15)) != 0 {
		b = t
		goto a
	}
	Z = base.F64_add(k, float64(-2.251799813685248e+15))
n:
	g = base.I32_trunc_sat_f64_s(Z)
	if g == 0 {
		b = t
		goto a
	}
	if g < 1 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(ag) <= uint32(g) {
		goto e
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[194]))
	if G == F {
		b = F
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[195]))
	J = G + -1
	z = base.I64_extend_i32_u(g)<<8 | base.I64_extend_i32_u(j&255) | int64(-9223372036854775807-1)
	S = 33
	T = (int64(uint64(z)>>(uint(S)%64)) ^ z) * -49064778989728563
	K = J & base.I32_wrap_i64(int64(uint64(T)>>(uint(S)%64))^T)
	U = *(*int64)(unsafe.Add(a, uint32(I+K<<3)))
	if U == 0 {
		b = H
		goto a
	}
	L = K
	V = U
o:
	if V != z {
		goto p
	}
	v = 1
f:
	if v == 0 {
		x = i
		goto q
	}
m:
	if s == i {
		goto r
	}
	P = 4
	w = q + 8 + i<<(uint(P)%32)
	ak = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(w))) = c
	al = *(*int32)(unsafe.Add(a, uint32(h+P)))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = al
r:
	x = i + 1
q:
	Q = s + 1
	if r != Q {
		h = h + 16
		i = x
		s = Q
		goto k
	}
	n = x
j:
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	am = *(*int32)(unsafe.Add(a, _consts[191]))
	if am != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[193])) = n
s:
	y = base.B2i32(n != r)
b:
	m.G0 = e + 16
	return y
h:
	f = ad
	goto i
l:
	if c&4398046511104 == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	ao = *(*int64)(unsafe.Add(a, uint32(e)+8))
	as = *(*float64)(unsafe.Add(a, uint32(e)))
	d = as
	R = ao
u:
	D = base.I32_wrap_i64(R)
	if D == 4 {
		goto v
	}
	l = D
	o = d
	A = d
	goto c
t:
	d = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	R = int64(uint64(c)>>43) & 255
	goto u
v:
	if base.F64_lt(d, float64(2.251799813685248e+15)) != 0 {
		j = 4
		k = d
		goto d
	}
	l = 4
	o = d
	A = base.F64_add(d, float64(-2.251799813685248e+15))
	goto c
a:
	v = b
	goto f
e:
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	u = ah + int32(uint32(g)>>5)&134217696
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	O = int32(uint32(g) >> 4)
	X = int64(1) << (uint(base.I64_extend_i32_u(O)) % 64)
	if ap&X == 0 {
		b = 0
		goto a
	}
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[191]))
	if aj == ai {
		goto g
	}
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if base.B2i32(aq&X == 0) == 0 {
		goto g
	}
	v = 1
	goto f
p:
	N = (L + 1) & J
	W = *(*int64)(unsafe.Add(a, uint32(I+N<<3)))
	if base.B2i32(W == 0) == 0 {
		L = N
		V = W
		goto o
	}
	b = H
	goto a
g:
	ar = *(*int64)(unsafe.Add(a, uint32(u)+8))
	b = base.I32_wrap_i64(int64(uint64(ar)>>(uint(base.I64_extend_i32_u(O&63))%64))) & 1
	goto a
}
func Fn2634(m *base.Module, l0 int32, l1 float64) {
	a := m.M
	var ar, g, as, H, I, h, at, au, av, r, aw, ax, s, ay, az, aA int32
	var J, K, i, aB, aC, aD, t, aE, L, aF, N, O, j, aG, aH, aI int32
	var u, aJ, aK, v, aL, d, P, Q, aM, b, e, aN, aO, aP, w, aQ int32
	var R, x, k, aR, aS, S, aT, aU, aV, aW, T, U, y, l, aX, aY int32
	var aZ, V, a0, c, f, a1, a2, a3, z, a4, W, A, n, a5, a6, X int32
	var a7, a8, a9, ba, o, bb, bc, Y int32
	var bd, be, bf, Z, B, bg, bh, aa, ab, C, ac, D, ad, ae, p, af int64
	var ag, ah, bi, bj, bk, ai, E, bl, bm, aj, ak, F, al, G, am, an int64
	var q, ao, ap, aq, bn int64
	_, _, _, _, _, _, _, _, _, _, _ = as, aw, aA, aF, aJ, aO, aT, aW, a2, a7, ba
	ar = m.G0
	g = ar - 32
	m.G0 = g
	if base.F64_eq(l1, l1) != 0 {
		goto h
	}
	as = 0
	H = 195
	I = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	at = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(at) <= uint32(h) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = h + I
	au = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(H)
	r = h
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + ax
	*(*int32)(unsafe.Add(a, uint32(s))) = 3
	ay = int32(*(*uint16)(unsafe.Add(a, _consts[196])))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(ay)
	az = int32(*(*uint8)(unsafe.Add(a, _consts[197])))
	*(*uint8)(unsafe.Add(a, uint32(s)+6)) = uint8(az)
a:
	m.G0 = g + 32
	return
h:
	if base.F64_ne(l1, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	aA = 0
	J = 195
	K = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	aB = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aB) <= uint32(i) {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = i + K
	aC = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(i)>>4)))) = uint8(J)
	t = i
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(t)
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	L = t + aE
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = 8751735898823355977
	*(*int32)(unsafe.Add(a, uint32(L))) = 8
	goto a
i:
	av = Fn2538(m, I, H)
	a = m.M
	r = av
	goto j
k:
	if base.F64_ne(l1, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto n
	}
	aF = 0
	N = 195
	O = int32(*(*uint16)(unsafe.Add(a, _consts[7])))
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	aG = *(*int32)(unsafe.Add(a, _consts[9]))
	if uint32(aG) <= uint32(j) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[8])) = j + O
	aH = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(j)>>4)))) = uint8(N)
	u = j
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(u)
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	v = u + aK
	*(*int32)(unsafe.Add(a, uint32(v))) = 9
	bd = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = bd
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[199])))
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(aL)
	goto a
l:
	aD = Fn2538(m, K, J)
	a = m.M
	t = aD
	goto m
n:
	d = Fn2633(m, g, l1)
	a = m.M
	P = d + 4
	if uint32(P) < 8193 {
		goto q
	}
	Q = 195
	aM = m.G0
	b = aM - 32
	m.G0 = b
	e = P
c:
	aN = *(*int32)(unsafe.Add(a, _consts[2]))
	if aN != 0 {
		goto r
	}
	Fn2540(m)
	a = m.M
	goto c
o:
	aI = Fn2538(m, O, N)
	a = m.M
	u = aI
	goto p
b:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = bc + o
	*(*int32)(unsafe.Add(a, uint32(Y))) = d
	if d == bb {
		goto s
	}
	base.MemoryCopy(m, Y+4, g, d)
s:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	goto a
q:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+11)>>3))+uint32(_consts[75]))))
	U = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[7]))))
	y = T * 12
	l = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8])))
	aX = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	if uint32(aX) <= uint32(l) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))) = l + U
	aY = *(*int32)(unsafe.Add(a, _consts[10]))
	aZ = 195
	*(*uint8)(unsafe.Add(a, uint32(aY+int32(uint32(l)>>4)))) = uint8(aZ)
	o = l
	goto b
u:
	o = S
	goto b
v:
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aU
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	bi = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(bi) >> 20)
	aV = *(*int32)(unsafe.Add(a, _consts[77]))
	aW = Fn2510(m, aV, 33561962, b)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8]))) = k + R
	aS = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(aS+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto d
r:
	aO = 0
	be = *(*int64)(unsafe.Add(a, _consts[78]))
	bf = *(*int64)(unsafe.Add(a, _consts[79]))
	Z = be + bf
	B = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	bg = *(*int64)(unsafe.Add(a, _consts[81]))
	if bg < 51 {
		D = B
		goto x
	}
	bh = *(*int64)(unsafe.Add(a, _consts[82]))
	aa = bh << 1
	ab = 134217728
	if aa < ab {
		goto y
	}
	C = ab
z:
	if B < C {
		goto A
	}
	ac = B
B:
	D = ac
x:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(ae) < uint64(ad) {
		goto C
	}
	p = 0
D:
	af = 1048576
	if uint64(af) < uint64(p) {
		goto E
	}
	ag = af
F:
	if uint64(p) < uint64(D) {
		goto G
	}
	ah = D
H:
	if Z < ah {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, Z)
	a = m.M
I:
	if uint32(e) < 8193 {
		goto J
	}
	aP = Fn2560(m, e, Q)
	a = m.M
	S = aP
	goto d
y:
	C = aa
	goto z
A:
	ac = C
	goto B
C:
	p = int64(uint64(ad-ae) >> 2)
	goto D
E:
	ag = p
	goto F
G:
	ah = ag
	goto H
J:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[75]))))
	aQ = Fn2558(m, w)
	a = m.M
	if aQ == 0 {
		goto v
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[7]))))
	x = w * 12
	k = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	aR = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	if uint32(aR) <= uint32(k) {
		e = R
		goto c
	}
	goto w
t:
	V = 195
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	f = U
e:
	a1 = *(*int32)(unsafe.Add(a, _consts[2]))
	if a1 != 0 {
		goto K
	}
	Fn2540(m)
	a = m.M
	goto e
L:
	o = X
	goto b
M:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = a8
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	bn = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bn) >> 20)
	a9 = *(*int32)(unsafe.Add(a, _consts[77]))
	ba = Fn2510(m, a9, 33561962, c)
	a = m.M
	Fn1336(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	goto L
g:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))) = n + W
	a6 = *(*int32)(unsafe.Add(a, _consts[10]))
	*(*uint8)(unsafe.Add(a, uint32(a6+int32(uint32(n)>>4)))) = uint8(V)
	X = n
	goto f
K:
	a2 = 0
	bj = *(*int64)(unsafe.Add(a, _consts[78]))
	bk = *(*int64)(unsafe.Add(a, _consts[79]))
	ai = bj + bk
	E = int64(*(*uint32)(unsafe.Add(a, _consts[80])))
	bl = *(*int64)(unsafe.Add(a, _consts[81]))
	if bl < 51 {
		G = E
		goto N
	}
	bm = *(*int64)(unsafe.Add(a, _consts[82]))
	aj = bm << 1
	ak = 134217728
	if aj < ak {
		goto O
	}
	F = ak
P:
	if E < F {
		goto Q
	}
	al = E
R:
	G = al
N:
	am = 134217728
	an = int64(*(*uint32)(unsafe.Add(a, _consts[56])))
	if uint64(an) < uint64(am) {
		goto S
	}
	q = 0
T:
	ao = 1048576
	if uint64(ao) < uint64(q) {
		goto U
	}
	ap = ao
V:
	if uint64(q) < uint64(G) {
		goto W
	}
	aq = G
X:
	if ai < aq {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[78])) = 0
	Fn2559(m, ai)
	a = m.M
Y:
	if uint32(f) < 8193 {
		goto Z
	}
	a3 = Fn2560(m, f, V)
	a = m.M
	X = a3
	goto f
O:
	F = aj
	goto P
Q:
	al = F
	goto R
S:
	q = int64(uint64(am-an) >> 2)
	goto T
U:
	ap = q
	goto V
W:
	aq = ap
	goto X
Z:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[75]))))
	a4 = Fn2558(m, z)
	a = m.M
	if a4 == 0 {
		goto M
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[7]))))
	A = z * 12
	n = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[8])))
	a5 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	if uint32(a5) <= uint32(n) {
		f = W
		goto e
	}
	goto g
	goto g
}
func Fn2678(m *base.Module, l0 float64) float64 {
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
func Fn2679(m *base.Module, l0 float64) float64 {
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
func Fn2699(m *base.Module, l0 int64, l1 int64) float64 {
	d := m.M
	var y, a, o, p, e, q, g int32
	var c, i, r, s, t, f, u, j, k, v, l, n, w, z, h, A int64
	var B, x, b int64
	y = m.G0
	a = y - 32
	m.G0 = a
	c = l1 & 9223372036854775807
	if uint64(c+-4899634919602388992) <= uint64(c+-4323737117252386816) {
		t = 9223090561878065152
		if c == t {
			o = base.B2i32(l0 != 0)
		} else {
			o = base.B2i32(uint64(t) < uint64(c))
		}
		if o != 0 {
			b = (int64(uint64(l0)>>60)|c<<4)&2251799813685247 | 9221120237041090560
		} else {
			if uint64(c) <= 4899634919602388991 {
				p = base.I32_wrap_i64(int64(uint64(c) >> 48))
				e = 15361 - p
				if uint32(e) <= 112 {
					q = a + 16
					f = l1&281474976710655 | 281474976710656
					g = (p + -1) & 127
					if g <= 63 {
						if g == 0 {
							j = l0
							k = f
						} else {
							u = base.I64_extend_i32_u(g)
							j = l0 << (uint(u) % 64)
							k = int64(uint64(l0)>>(uint(base.I64_extend_i32_u(0-g))%64)) | f<<(uint(u)%64)
						}
					} else {
						j = 0
						k = l0 << (uint(base.I64_extend_i32_u(g)) % 64)
					}
					*(*int64)(unsafe.Add(d, uint32(q))) = j
					*(*int64)(unsafe.Add(d, uint32(q)+8)) = k
					if e <= 63 {
						if e == 0 {
							l = l0
							n = f
						} else {
							v = base.I64_extend_i32_u(e)
							l = f<<(uint(base.I64_extend_i32_u(0-e))%64) | int64(uint64(l0)>>(uint(v)%64))
							n = int64(uint64(f) >> (uint(v) % 64))
						}
					} else {
						l = int64(uint64(f) >> (uint(base.I64_extend_i32_u(e)) % 64))
						n = 0
					}
					*(*int64)(unsafe.Add(d, uint32(a))) = l
					*(*int64)(unsafe.Add(d, uint32(a)+8)) = n
					w = *(*int64)(unsafe.Add(d, uint32(a)))
					z = *(*int64)(unsafe.Add(d, uint32(a)+8))
					h = int64(uint64(w)>>60) | z<<4
					A = *(*int64)(unsafe.Add(d, uint32(a)+16))
					B = *(*int64)(unsafe.Add(d, uint32(a)+24))
					x = w&1152921504606846975 | base.I64_extend_i32_u(base.B2i32(A|B != 0))
					if uint64(x) < 576460752303423489 {
						if x != 576460752303423488 {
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
				b = 9218868437227405312
			}
		}
	} else {
		i = int64(uint64(l0)>>60) | c<<4
		r = l0 & 1152921504606846975
		if uint64(r) <= 576460752303423488 {
			s = i + 4611686018427387904
			if r != 576460752303423488 {
				b = s
			} else {
				b = s + i&1
			}
		} else {
			b = i + 4611686018427387905
		}
	}
	m.G0 = a + 32
	return base.F64_reinterpret_i64(b | l1&int64(-9223372036854775807-1))
}
func Fn2700(m *base.Module, l0 int64, l1 int64) float32 {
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
