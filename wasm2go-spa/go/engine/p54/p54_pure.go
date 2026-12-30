package p54

import (
	base "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/wasm2go-spa/go/engine/p53"
	"math"
	"unsafe"
)

func Fn24(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, e, c, k, l, n, o int32
	var d, f, p, g float64
	var q, r, s, t, u, v, w, x, h int64
	i = m.G0
	b = i - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	e = j + l1
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	d = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(c) & 255
	if 1 < uint32((c+-1)&255) {
		goto e
	}
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) == 1 {
		goto c
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 80
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l != 7 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto a
	}
b:
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	Fn497(m, b+64, l1, b+32, b+16)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn2612(m, b+64, b, 87808, 1113056)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto d
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+64))
	h = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = g
	if base.I32_wrap_i64(h) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		goto b
	}
	goto a
e:
	if c&255 == 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	k = Fn2487(m, b+48)
	a = m.M
	if k == 0 {
		goto a
	}
	goto c
d:
	return
}
func Fn50(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, k, l, n, o, p, q, e, f, r, s, t, u int64
	var v, b, w, x, g, h, y int32
	var i, j, c float64
	d = 0
	v = m.G0
	b = v - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn250(m, b+80, l1, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l3))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn250(m, b+64, l1, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if f != 1 {
		goto d
	}
	if e != 1 {
		goto a
	}
	if base.F64_ne(j, i) != 0 {
		goto a
	}
	c = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 96
	return
c:
	return
a:
	c = float64(0)
	goto b
d:
	g = base.I32_wrap_i64(e)
	h = base.I32_wrap_i64(f)
	if h&-129 != 67 {
		goto e
	}
	if g&-129 == 67 {
		goto f
	}
e:
	if h != g {
		goto a
	}
	if base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(i) {
		goto a
	}
	c = float64(1)
	goto b
f:
	r = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	y = Fn2594(m, b+16, b)
	a = m.M
	if y == 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn55(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, c, s, d, g, t, e, u, v, h, w, i, j, x int32
	var y, z int32
	var A, f, k, B float64
	var l, C, n, D, E, F, G, H, I, o, J, p int64
	q = m.G0
	b = q - 96
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	A = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = A
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn95(m, b+80, l1, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = f
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 1 {
		goto d
	}
	e = base.B2i32(n != 1) | base.F64_ne(f, k)
b:
	if e != 0 {
		goto a
	}
	u = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+2696)) = 0
	v = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == v {
		goto a
	}
	if uint32(l1) < uint32(h) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	i = int32(uint32(l1) >> 5)
	j = w + i&134217472 + i&224
	H = *(*int64)(unsafe.Add(a, uint32(j)))
	I = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(I^-1) == 0 {
		goto a
	}
e:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(l1)>>9)))) = uint8(y)
a:
	B = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = B
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	J = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	Fn95(m, b+80, l1, b)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 96
		return
	}
c:
	return
d:
	g = base.I32_wrap_i64(n)
	if d&127 != 67 {
		goto f
	}
	if g&-129 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
		G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
		t = Fn2594(m, b+32, b+16)
		a = m.M
		e = base.B2i32(t == 0)
		goto b
	}
f:
	if d != g {
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(k))
	goto b
}
func Fn57(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, c, s, t, d, g, u, e, v, w, h, x, i, j int32
	var y, z int32
	var A, B, f, k float64
	var l, C, n, D, o, E, F, G, H, I, J, p int64
	q = m.G0
	b = q - 96
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	A = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = A
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn95(m, b+80, l1, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = B
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn95(m, b+80, l1, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = f
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if d != 1 {
		goto d
	}
	e = base.B2i32(o != 1) | base.F64_ne(f, k)
c:
	if e != 0 {
		goto a
	}
	v = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(v)
	*(*int64)(unsafe.Add(a, uint32(c)+2696)) = 0
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if h == w {
		goto a
	}
	if uint32(l1) < uint32(h) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	i = int32(uint32(l1) >> 5)
	j = x + i&134217472 + i&224
	I = *(*int64)(unsafe.Add(a, uint32(j)))
	J = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if I&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(J^-1) == 0 {
		goto a
	}
e:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(l1)>>9)))) = uint8(z)
a:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 96
	return
b:
	return
d:
	g = base.I32_wrap_i64(o)
	if d&127 != 67 {
		goto f
	}
	if g&-129 == 67 {
		E = *(*int64)(unsafe.Add(a, uint32(b)+88))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+80))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
		G = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b))) = G
		H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
		u = Fn2594(m, b+16, b)
		a = m.M
		e = base.B2i32(u == 0)
		goto c
	}
f:
	if d != g {
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(f) != base.I32_trunc_sat_f64_u(k))
	goto c
}
func Fn60(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var n, c, o, d float64
	var p, q, e, r, s, t, u, v, w, f int64
	g = m.G0
	b = g - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if h != 7 {
		goto a
	}
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto d
	}
a:
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn2612(m, b+64, b+32, 87824, 1419200)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	c = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = c
	if base.I32_wrap_i64(e) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(c) == 0 {
		goto c
	}
e:
	r = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn31(m, b+48, l1, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if k != 7 {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn2612(m, b+64, b, 87808, 1419272)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	if base.I32_wrap_i64(f) != 7 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto a
	}
d:
	m.G0 = b + 96
	return
b:
	return
}
func Fn64(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var p, a, q, r, s, e, f, g, t, u int32
	var h, i, j, v, w, x, y, z, k, A, B, C, l int64
	var c, n, d, o float64
	p = m.G0
	a = p - 160
	m.G0 = a
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = h
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if q == 0 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	j = 4674740811257085952
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	Fn1139(m, a+144, a+64, a+48, -1554927784)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	if x == 1 {
		e = a + 144
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	Fn1001(m, a+80, a+32)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = a + 80
c:
	c = *(*float64)(unsafe.Add(b, uint32(e)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	*(*float64)(unsafe.Add(b, uint32(a)+96)) = base.F64_convert_i32_s(g | 4)
	A = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	Fn1531(m, a+112, a+16, 32800, a, 1375856, 1)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	m.G0 = a + 160
	return
b:
	Fn2501(m, 42, 67560)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		f = 0
		goto f
	}
	n = float64(4.294967296e+09)
	d = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(d, float64(0)) != 0 {
		goto g
	}
	o = d
h:
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
f:
	g = f
	goto e
g:
	o = base.F64_add(d, n)
	goto h
}
func Fn72(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, k, l, n, D, o, p, f, q, r int32
	var E, s, F, G, H, I int64
	var c, t, g, u, v, d, w, h, x, e, y, i, z, A, j float64
	B = m.G0
	b = B - 64
	m.G0 = b
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	if s == 1 {
		k = l0
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn1001(m, b+48, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = b + 48
c:
	c = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn1001(m, b+32, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = base.F64_neg(v)
	if base.F64_lt(base.F64_abs(v), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	f = p & n
	if 3 <= f {
		goto h
	}
	j = float64(2)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 64
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto i
	}
	t = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto j
	}
	u = g
k:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
i:
	n = l
	goto e
j:
	u = base.F64_add(g, t)
	goto k
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto l
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), w)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto m
	}
	x = h
n:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
l:
	p = o
	goto g
m:
	x = base.F64_add(h, w)
	goto n
h:
	if !(9 <= uint32(f)) {
		j = float64(8)
		goto b
	}
	e = base.F64_convert_i32_s(f)
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		r = f
		goto o
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto p
	}
	y = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto q
	}
	z = i
r:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
p:
	r = q
o:
	if r&134217727 != 0 {
		goto s
	}
	A = float64(2.68435456e+08)
t:
	j = A
	goto b
q:
	z = base.F64_add(i, y)
	goto r
s:
	A = float64(32)
	goto t
}
func Fn78(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, f, g, h int32
	var d, s, t, u, v, w, x, y, z, A, B, C int64
	var c, i, e, j, k float64
	l = m.G0
	b = l - 128
	m.G0 = b
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn2612(m, b+112, b+64, 68448, 1376864)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	o = Fn2593(m, b+48, 88200, 10)
	a = m.M
	if o == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn2612(m, l0, b+32, 97256, 1376936)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn2612(m, b+96, b+16, 98264, 1377008)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if A == 1 {
		f = b + 96
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn1001(m, b+80, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = b + 80
c:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	if h&3 != 0 {
		goto b
	}
	k = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 128
	return
a:
	return
b:
	k = float64(1)
	goto f
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		g = 0
		goto g
	}
	i = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), i)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto h
	}
	j = e
i:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(j))
g:
	h = g
	goto e
h:
	j = base.F64_add(e, i)
	goto i
}
func Fn83(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, c, l, n, o int32
	var p, d, q, r, s, e float64
	var h, t, f, i, u, v, w, x, y, z, g int64
	j = m.G0
	b = j - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn2612(m, b+64, b+32, 67832, 1359296)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	d = *(*float64)(unsafe.Add(a, uint32(b)+64))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2752)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	q = *(*float64)(unsafe.Add(a, uint32(c)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = q
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	r = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = r
	if i == 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1531(m, b+48, b+16, 67832, b, 1359368, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	if base.I32_wrap_i64(f) != 7 {
		g = f
		e = d
		goto b
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		g = f
		e = d
		goto b
	}
	z = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2832)))
	s = *(*float64)(unsafe.Add(a, uint32(c)+2824))
	g = z
	e = s
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
a:
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn85(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, c, n, o, p, q int32
	var r, s, e, f, t float64
	var d, g, u, h, v, w, i, x, j int64
	k = m.G0
	b = k - 128
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
d:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	if n != 7 {
		goto e
	}
	r = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto b
	}
e:
	s = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn1693(m, b+96, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if 1 < uint64(h+-1) {
		goto f
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+96))
	f = float64(0)
	if base.F64_gt(e, f)|base.F64_lt(e, f) != 1 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 128
	return
c:
	return
a:
	t = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[5])))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = t
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn86(m, b+64, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto c
	}
	goto d
f:
	if h == 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	p = Fn2487(m, b+16)
	a = m.M
	if p != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, c, s, d, t, e, f, u, v, w, x, g, y, h int32
	var i, z, A, B, C, D int32
	var E, j float64
	var k, F, G, H, I, J, K, l, n, o, L, N, p int64
	q = m.G0
	b = q - 80
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	c = r + l1
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2136)) = E
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2144)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto a
	}
	s = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if d == s {
		goto a
	}
	if uint32(l1) < uint32(d) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	e = int32(uint32(l1) >> 5)
	f = t + e&134217472 + e&224
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	G = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(G^-1) == 0 {
		goto a
	}
d:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>9)))) = uint8(v)
a:
	w = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+2160)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(c)+2152)) = 0
	x = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if g == x {
		goto c
	}
	if uint32(l1) < uint32(g) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	h = int32(uint32(l1) >> 5)
	i = y + h&134217472 + h&224
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(I^-1) == 0 {
		goto c
	}
e:
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(l1)>>9)))) = uint8(A)
c:
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn2612(m, b+64, b+32, 87920, 1128968)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = l
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	switch base.I32_wrap_i64(l) {
	case 0:
		goto f
	default:
	case 7:
		goto g
	}
h:
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	Fn1531(m, b+64, b+16, 88056, b, 1129040, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
i:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 80
	return
b:
	return
g:
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto i
	}
	goto h
f:
	Fn2501(m, 42, 67560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn106(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o int32
	var p, q, r, s, t, u, c, d, v, w, e, f, x, y, z, A int64
	g = m.G0
	b = g - 144
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(h+l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn100(m, b+128, i, b+80, b+64)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k != 0 {
		goto b
	}
	Fn2501(m, 42, 67560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	c = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	Fn1531(m, b+128, b+48, 30856, b+32, 1118096, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn1531(m, b+128, b+16, 87808, b, 1118168, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 144
	return
}
func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, c, o, p, q, r, s, e, t, f, g, u, v int32
	var h, w, x, y float64
	var d, z, A, B, C, D, i, E, F, G, j, H, I, k int64
	l = m.G0
	b = l - 144
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	h = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = h
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn2612(m, b+96, b+64, 69792, 1407104)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn96(m, b+80, l1, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = w
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn96(m, b+80, l1, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	if r != 7 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	if base.I32_trunc_sat_f64_u(x) != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2696)) = y
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	s = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	if e == s {
		goto a
	}
	if uint32(l1) < uint32(e) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	f = int32(uint32(l1) >> 5)
	g = t + f&134217472 + f&224
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	I = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(I^-1) == 0 {
		goto a
	}
c:
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>9)))) = uint8(v)
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 144
	return
b:
	return
}
func Fn114(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, c, n, o, p, q int32
	var f, g float64
	var d, r, s, t, u, v, e, w, h, i, x, y, j int64
	k = m.G0
	a = k - 160
	m.G0 = a
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	c = l + l1
	f = *(*float64)(unsafe.Add(b, uint32(c)+2664))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = f
	d = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2672)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = r
	Fn2612(m, a+112, a+80, 69792, 1408328)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = v
	Fn96(m, a+96, l1, a+64, a+48)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(b, uint32(c)+2680))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = g
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+2688)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	w = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = w
	Fn2612(m, a+96, a+32, 69792, 1408400)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	*(*int64)(unsafe.Add(b, uint32(a))) = i
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	Fn96(m, a+96, l1, a+16, a)
	b = m.M
	q = m.ExcPending
	if q == 0 {
		j = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = j
		*(*int64)(unsafe.Add(b, uint32(l0))) = j
		m.G0 = a + 160
		return
	}
a:
	return
}
func Fn133(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, l, n, o, p, e, q, r, s, t, f, g, u, v int64
	var w, b, x, y, z, A int32
	var h, i, j, k float64
	c = 0
	w = m.G0
	b = w - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
e:
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(d+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto b
	}
a:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 96
	return
b:
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn2612(m, b+80, b+32, 93304, 1228112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(e+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+80))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto a
	}
d:
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn2612(m, b+64, b, 93304, 1228184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	goto e
f:
	if d == 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	x = Fn2487(m, b+48)
	a = m.M
	if x == 0 {
		goto a
	}
	goto b
c:
	return
g:
	if e == 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	z = Fn2487(m, b+16)
	a = m.M
	if z == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn139(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, e, f, g, r, h, s int32
	var i, t, u, v, w, x, y, z, A, j int64
	var B, c, k, d, l float64
	n = m.G0
	b = n - 80
	m.G0 = b
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn2612(m, b+48, b+32, 87784, 1341224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if v != 1 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(B, float64(30)) != 0 {
		goto c
	}
b:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	Fn2612(m, b+64, b+16, 88008, 1341296)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if y == 1 {
		e = b + 64
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn1001(m, b+48, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = b + 48
d:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if g&33554432 == 0 {
		goto g
	}
c:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = r + l1
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(h)+3632)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(h)+3624)) = 4607182418800017408
g:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 80
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		f = 0
		goto h
	}
	k = float64(4.294967296e+09)
	d = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), k)), c)
	if base.F64_lt(d, float64(0)) != 0 {
		goto i
	}
	l = d
j:
	f = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(l))
h:
	g = f
	goto f
i:
	l = base.F64_add(d, k)
	goto j
}
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, c int64
	var B float64
	d = m.G0
	b = d - 128
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn2612(m, b+112, b+64, 68920, 1321352)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f != 1 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
c:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	B = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_add(B, float64(-1))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1531(m, b+80, b+32, 68920, b+16, 1321424, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn151(m, b+80, l1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 128
	return
a:
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn989(m, b+80, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	Fn2501(m, 42, 67560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto f
}
func Fn153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, c int64
	var B float64
	d = m.G0
	b = d - 128
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn2612(m, b+112, b+64, 106904, 1326464)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if f != 1 {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
c:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	B = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_add(B, float64(-1))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	Fn1531(m, b+80, b+32, 106904, b+16, 1326536, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn151(m, b+80, l1, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 128
	return
a:
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	Fn989(m, b+80, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	goto c
d:
	Fn2501(m, 42, 67560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	goto f
}
func Fn160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, c, n, o, p, q, e, f, g int32
	var r, s, t, u float64
	var h, v, d, i, j, w, x, y, z, A, B, C, D, E, F int64
	k = m.G0
	b = k - 176
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	Fn161(m, b+160, n, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = s
	t = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = t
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
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn1682(m, b+112, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto b
	}
	if f&2147483519 == 67 {
		goto b
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(u) != 0) != 0 {
		g = e
		goto d
	}
b:
	g = b
d:
	C = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
e:
	m.G0 = b + 176
	return
a:
	return
c:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto e
}
func Fn181(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, B, n, C, D, E, F, G, H, I, J, K, L, N int64
	var O, b, g, o, P, p, q, Q, r, s, h, d, R, S, T, U int32
	var e, V, W, f, t, u, v, c, w, x, X, y, Y, Z, aa, ab int32
	var i, j, k int32
	var ac, ad, z, ae, A, af float64
	l = 0
	O = m.G0
	b = O - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	o = g + l1
	ac = *(*float64)(unsafe.Add(a, uint32(o)+360))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(o)+368)))
	ad = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	z = *(*float64)(unsafe.Add(a, uint32(l5)))
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	q = b + 96
	Q = 3
	r = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[9]))))
	h = r * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	R = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(R) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + s
	S = *(*int32)(unsafe.Add(a, _consts[12]))
	T = 7
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(d)>>4)))) = uint8(T)
	e = d
d:
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_convert_i32_u(e)
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	f = W + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(Q)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(V)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	t = e + 16
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto e
	}
	v = u
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v
	ae = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = g + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(B)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(P)
	w = p | base.I32_trunc_sat_f64_u(z)
	if w != 0 {
		goto g
	}
	x = 7
h:
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ad
	if w != 0 {
		goto i
	}
	A = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = A
	X = 3
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(X)
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	if y != 0 {
		goto k
	}
	Y = Fn2581(m, 70056)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(Y)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1456(m, b+64, b+48, 1054016, b+32)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
l:
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ab == 0 {
		goto m
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	af = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		k = i
		goto n
	}
b:
	k = b
n:
	J = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
o:
	m.G0 = b + 112
	return
c:
	U = Fn2503(m, s, 7)
	a = m.M
	e = U
	goto d
e:
	v = t
	goto f
g:
	x = p
	goto h
i:
	A = z
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(y)
	goto l
a:
	return
m:
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto o
}
func Fn183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	h = m.G0
	b = h - 208
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Fn2612(m, b+176, b+128, 67832, 1086920)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2612(m, b+160, b+112, 70344, 1086992)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2439(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 208
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto e
}
func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, g, l, w, n, x, o, p, h, d, y, z, A, B, e int32
	var C, D, f, q, r, s, c, E, t, F, G, H, I, i, j, k int32
	var J, K, L, N float64
	var O, u, P, Q, R, S, T, U, V, W, X, Y, Z int64
	v = m.G0
	b = v - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	l = g + l1
	J = *(*float64)(unsafe.Add(a, uint32(l)+56))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+64)))
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = b + 96
	x = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[9]))))
	h = o * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(y) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + p
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = 7
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(d)>>4)))) = uint8(A)
	e = d
d:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(e)
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	f = D + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	q = e + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto e
	}
	s = r
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = g + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(E)
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if t != 0 {
		goto g
	}
	F = Fn2581(m, 72624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(F)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn1456(m, b+64, b+48, 1054952, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(N) != 0) != 0 {
		k = i
		goto j
	}
b:
	k = b
j:
	W = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
k:
	m.G0 = b + 112
	return
c:
	B = Fn2503(m, p, 7)
	a = m.M
	e = B
	goto d
e:
	s = q
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(t)
	goto h
a:
	return
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto k
}
func Fn185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, d, h, i, j, k, l, n, o, p, q, r, s, e int64
	var t, b, u, f, v, w, x, y int32
	var z float64
	c = 0
	t = m.G0
	b = t - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g&4294967167 != 67 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	f = u + l1
	z = *(*float64)(unsafe.Add(a, uint32(f)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = z
	d = int64(*(*uint8)(unsafe.Add(a, uint32(f)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	h = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	Fn2612(m, b+112, b+64, 72408, 1095920)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	Fn2612(m, b+96, b+48, 72272, 1095992)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1682(m, b+80, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 144
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, c, i, j, k, l, n int32
	var d, o, p, q, r, e, s, t, u, v, w, x, f int64
	var y, z float64
	g = m.G0
	b = g - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = y
	if d == 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn1531(m, b+64, b+48, 98320, b+32, 1210832, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
	if e == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1531(m, b+64, b+16, 98336, b, 1210904, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
e:
	m.G0 = b + 96
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto e
}
func Fn208(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, F, p, G, H, I, J, q, K, L, N int64
	var O, b, r, P, s, t, l, c, Q, R, S, T, d, U, V, e int32
	var u, v, w, f, g, W, x, X, Y, Z, aa, y, z, n, h, ab int32
	var ac, ad, ae, i, af, ag, j, A, B, C, k, ah, D, ai, aj, ak int32
	var al, E, am float64
	o = 0
	O = m.G0
	b = O - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	r = b + 112
	P = 2
	s = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	t = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[9]))))
	l = s * 12
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11])))
	if uint32(Q) <= uint32(c) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))) = c + t
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	S = 7
	*(*uint8)(unsafe.Add(a, uint32(R+int32(uint32(c)>>4)))) = uint8(S)
	d = c
c:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(d)
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	e = V + d
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(P)
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(U)
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 65536
	u = d + 16
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto d
	}
	w = v
e:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = w
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(b)+112))
	g = f + base.I32_trunc_sat_f64_u(E)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = al
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(W)
	x = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if x != 0 {
		goto f
	}
	X = Fn2581(m, 106608)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(X)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn1456(m, b+80, b+48, 1069280, b+32)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aa = 2
	y = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[9]))))
	n = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if uint32(ab) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = h + z
	ac = *(*int32)(unsafe.Add(a, _consts[12]))
	ad = 7
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(h)>>4)))) = uint8(ad)
	i = h
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	j = ag + i
	*(*uint16)(unsafe.Add(a, uint32(j)+2)) = uint16(aa)
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(af)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = 65536
	A = i + 16
	B = 2147483647
	if uint32(A) < uint32(B) {
		goto j
	}
	C = B
k:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = C
	am = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = f + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = E
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ah)
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
	if D != 0 {
		goto l
	}
	ai = Fn2581(m, 106632)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(ai)
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1456(m, b+80, b+16, 1069352, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
m:
	m.G0 = b + 128
	return
b:
	T = Fn2503(m, t, 7)
	a = m.M
	d = T
	goto c
d:
	w = u
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(x)
	goto g
a:
	return
h:
	ae = Fn2503(m, z, 7)
	a = m.M
	i = ae
	goto i
j:
	C = A
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(k)+6)) = uint16(D)
	goto m
}
func Fn210(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, c, h, i, j int32
	var k, l float64
	var n, e, o, p, q, r, s, t, u, v, w, d, x, y, z, A int64
	var B, C int64
	f = m.G0
	b = f - 224
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	c = g + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+272)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	l = *(*float64)(unsafe.Add(a, uint32(c)+264))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = l
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	o = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	Fn2612(m, b+176, b+128, 70456, 1318688)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn1689(m, b+160, b+112, b+96, b+80, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1689(m, l0, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = b + 224
		return
	}
a:
	return
}
func Fn213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn2612(m, b+144, b+96, 67832, 1080296)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2612(m, b+128, b+80, 69280, 1080368)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1682(m, b+112, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 176
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto e
}
func Fn215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+160, b+112, 67832, 1086272)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+144, b+96, 70288, 1086344)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1689(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = b + 192
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
}
func Fn216(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	h = m.G0
	b = h - 208
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Fn2612(m, b+176, b+128, 67832, 1088648)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2612(m, b+160, b+112, 70504, 1088720)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2439(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 208
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto e
}
func Fn230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, c, k, l, n, o, p, q int32
	var r, s float64
	var d, t, u, v, e, f, g, w, x, y, z, A, B, C, D, h int64
	i = m.G0
	b = i - 176
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	r = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = r
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	Fn2612(m, b+144, b+80, 68536, 1128248)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	l = Fn2593(m, b+64, 68600, 7)
	a = m.M
	if l == 0 {
		goto b
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	s = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = s
	if e == 0 {
		goto c
	}
	f = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1531(m, b+112, b+48, 68536, b+32, 1128320, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn1531(m, b+112, b+16, 4392, b, 1128392, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
e:
	m.G0 = b + 176
	return
a:
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	q = m.ExcPending
	if q != 0 {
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
func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, i, j, C, D, E, F, k, G, H, l, n, I, J, K, o int64
	var L, b, N, p, q, g, e, O, P, Q, R, c, S, f, r, s int32
	var T, t, U, u, v, V, d, W, w, X, x, y, Y, Z, aa, ab int32
	var ac, z, ad, A, B, ae, af, ag, ah, ai, aj, ak int32
	var al, am, an float64
	h = 0
	L = m.G0
	b = L - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	p = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[9]))))
	g = p * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if uint32(O) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = e + q
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = 37
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(e)>>4)))) = uint8(Q)
	c = e
f:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+c))) = l1
	f = c + 32
	r = 0
g:
	s = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	t = T + f
	*(*uint8)(unsafe.Add(a, uint32(t+-16))) = uint8(s)
	i = 0
	*(*int64)(unsafe.Add(a, uint32(t+-24))) = i
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	u = U + f
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(u+-8))) = i
	v = r + 2
	if 2 != v {
		f = f + 32
		r = v
		goto g
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V+c)+4)) = 2
	d = N + c
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = al
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto b
	}
	W = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if w == W {
		goto b
	}
	if uint32(c) < uint32(w) {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	x = int32(uint32(c) >> 5)
	y = X + x&134217472 + x&224
	C = *(*int64)(unsafe.Add(a, uint32(y)))
	D = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if C&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(D^-1) == 0 {
		goto b
	}
h:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(c)>>9)))) = uint8(Z)
b:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn238(m, b+48, aa, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = am
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	ac = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == ac {
		goto c
	}
	if uint32(c) < uint32(z) {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(uint32(c) >> 5)
	B = ad + A&134217472 + A&224
	G = *(*int64)(unsafe.Add(a, uint32(B)))
	H = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if G&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(H^-1) == 0 {
		goto c
	}
i:
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>9)))) = uint8(af)
c:
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto d
	}
	an = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(an) != 0 {
		goto d
	}
j:
	Fn2501(m, 42, 68376)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = Fn2503(m, q, 37)
	a = m.M
	c = R
	goto f
a:
	return
d:
	ah = *(*int32)(unsafe.Add(a, _consts[18]))
	ai = Fn2579(m, ah+604, c)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(ai)
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1700(m, b+48, b+16, b)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 80
	return
}
func Fn254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, k, f, l, g, h, i, n, o, p, q, r, s, t, j int64
	var u, b, v, c, w, x, y, z int32
	var A, B, C float64
	d = 0
	u = m.G0
	b = u - 208
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	c = v + l1
	A = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = k
	Fn1693(m, b+176, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = B
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	l = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	Fn2612(m, b+176, b+64, 82144, 1240496)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = C
	g = 4681564930174877696
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	n = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	r = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn1689(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
c:
	m.G0 = b + 208
	return
a:
	return
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto c
}
func Fn256(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l int32
	var n, o, e, c, f, g, p, q, d, r, s, t, u, h int64
	i = m.G0
	a = i - 240
	m.G0 = a
	n = *(*int64)(unsafe.Add(b, _consts[19]))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = n
	o = *(*int64)(unsafe.Add(b, _consts[20]))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = o
	Fn2612(m, a+224, a+112, 67928, 1318328)
	b = m.M
	j = m.ExcPending
	if j != 0 {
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
	p = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	Fn984(m, a+208, a+96, a+80, a+64, a+48)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	r = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = u
	Fn1682(m, a+128, a+32, a+16, a)
	b = m.M
	l = m.ExcPending
	if l == 0 {
		h = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(b, uint32(l0))) = h
		m.G0 = a + 240
		return
	}
a:
	return
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn2612(m, b+144, b+96, 67832, 1086488)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2612(m, b+128, b+80, 70304, 1086560)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1682(m, b+112, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 176
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto e
}
func Fn265(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, d, e, f int32
	var c, o, p, q, r, s, t, u, v, w, x, y, z, A, B, C int64
	var D, E, F, G, H int64
	var I float64
	g = m.G0
	b = g - 160
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	Fn2612(m, b+144, b+96, 68448, 1107800)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	i = Fn2593(m, b+80, 84792, 7)
	a = m.M
	if i != 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	Fn2612(m, b+128, b+64, 68448, 1107872)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	k = Fn2593(m, b+48, 84808, 5)
	a = m.M
	if k == 0 {
		goto d
	}
c:
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn2612(m, b+112, b+32, 84760, 1107944)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if n == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto b
	}
	if e&2147483519 == 67 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(I) != 0) != 0 {
		f = d
		goto g
	}
b:
	f = b
g:
	E = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
h:
	m.G0 = b + 160
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	goto e
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto h
}
func Fn277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, g, h, d, i, j, k, l, n, o, p, q, r, s, e int64
	var t, b, u, v, w, x int32
	var f float64
	c = 0
	t = m.G0
	b = t - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn2612(m, b+64, b+48, 87936, 1239920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 0
	d = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	f = *(*float64)(unsafe.Add(a, uint32(b)+64))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	if base.I32_wrap_i64(d) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) == 0 {
		goto c
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	Fn2612(m, b+80, b+32, 96528, 1239992)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
c:
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn40(m, b+64, l1, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto d
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
e:
	m.G0 = b + 128
	return
a:
	return
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto e
}
func Fn298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	h = m.G0
	b = h - 208
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Fn2612(m, b+176, b+128, 67832, 1101392)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2612(m, b+160, b+112, 73488, 1101464)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2439(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 208
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto e
}
func Fn335(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, w, x, e, f, y, z, A, B int64
	var C, D, g int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	Fn2612(m, b+160, b+112, 72280, 1302344)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1689(m, b+144, b+96, b+80, b+64, b+48)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	e = 4679739740872769536
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn384(m, b+144, l1, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
c:
	m.G0 = b + 192
	return
a:
	return
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto c
}
func Fn338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, g, d, c, t, e, f, u, h, i, j, k, v, l int32
	var w, n, o, x, y, z, A, B int32
	var C, D float64
	var E, p, F, G, H, I, J, K, L, N, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E == 7 {
		goto d
	}
	c = g
e:
	if c == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = t
f:
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[23])))
	if int32(uint32(f)>>16) != e {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + u
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = D
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(j) {
		goto a
	}
	v = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l == v {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	n = int32(uint32(c) >> 5)
	o = w + n&134217472 + n&224
	F = *(*int64)(unsafe.Add(a, uint32(o)))
	G = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(G^-1) == 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(c)>>9)))) = uint8(y)
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
i:
	m.G0 = b + 48
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = base.I32_trunc_sat_f64_u(C)
	goto e
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1531(m, b+32, b+16, 105240, b, 1305728, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
j:
	return
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto i
}
func Fn341(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, i, g, j, y, z, k, l, h, d, A, B, C, D int32
	var e, E, F, f, n, o, p, c, q, r, G, s, H, I, J int32
	var K, L, N, O, P, t, Q, R, S int64
	var u, T, U, V, W, X, v float64
	w = m.G0
	b = w - 80
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn2612(m, b+64, b+32, 68440, 1077488)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	u = *(*float64)(unsafe.Add(a, uint32(b)+64))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	j = g + l1
	T = *(*float64)(unsafe.Add(a, uint32(j)+56))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+64)))
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	V = *(*float64)(unsafe.Add(a, uint32(l3)))
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	z = 5
	k = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[9]))))
	h = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	A = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(A) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + l
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	C = 7
	*(*uint8)(unsafe.Add(a, uint32(B+int32(uint32(d)>>4)))) = uint8(C)
	e = d
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	f = F + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(z)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(E)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	n = e + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto d
	}
	p = o
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = p
	X = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = g + base.I32_trunc_sat_f64_u(X)
	q = i | base.I32_trunc_sat_f64_u(u)
	if q != 0 {
		goto f
	}
	r = 7
g:
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(N)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = W
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = T
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = V
	if q != 0 {
		goto h
	}
	v = float64(0)
i:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = v
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = U
	G = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(G)
	s = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	if s != 0 {
		goto j
	}
	H = Fn2581(m, 68456)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(H)
	Q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1456(m, b+64, b+16, 1052936, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	m.G0 = b + 80
	return
a:
	return
b:
	D = Fn2503(m, l, 7)
	a = m.M
	e = D
	goto c
d:
	p = n
	goto e
f:
	r = i
	goto g
h:
	v = u
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(s)
	goto k
}
func Fn352(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, g, l, w, n, x, o, p, h, d, y, z, A, B, e int32
	var C, D, f, q, r, s, c, E, t, F, G, H, I, i, j, k int32
	var J, K, L, N float64
	var O, u, P, Q, R, S, T, U, V, W, X, Y, Z int64
	v = m.G0
	b = v - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	l = g + l1
	J = *(*float64)(unsafe.Add(a, uint32(l)+328))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l)+336)))
	K = *(*float64)(unsafe.Add(a, uint32(l4)))
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	n = b + 96
	x = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[9]))))
	h = o * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(y) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + p
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = 7
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(d)>>4)))) = uint8(A)
	e = d
d:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_convert_i32_u(e)
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	f = D + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(x)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(C)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	q = e + 16
	r = 2147483647
	if uint32(q) < uint32(r) {
		goto e
	}
	s = r
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = s
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = g + base.I32_trunc_sat_f64_u(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = K
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	E = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(E)
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[26])))
	if t != 0 {
		goto g
	}
	F = Fn2581(m, 69864)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(F)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	P = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	Fn1456(m, b+64, b+48, 1053800, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	I = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if I == 0 {
		goto i
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto b
	}
	if j&2147483519 == 67 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(N) != 0) != 0 {
		k = i
		goto j
	}
b:
	k = b
j:
	W = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
k:
	m.G0 = b + 112
	return
c:
	B = Fn2503(m, p, 7)
	a = m.M
	e = B
	goto d
e:
	s = q
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(t)
	goto h
a:
	return
i:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto k
}
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn2612(m, b+144, b+96, 67832, 1088432)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2612(m, b+128, b+80, 70488, 1088504)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1682(m, b+112, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 176
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto e
}
func Fn364(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, c, k, l, n, o, p int32
	var d, e, f, q, r, s, g, t, u, v, w, x, y, z, h int64
	var A, B, C float64
	i = m.G0
	b = i - 160
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	c = j + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	A = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = A
	if d == 0 {
		goto b
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	Fn1531(m, b+128, b+64, 94248, b+48, 1201760, 1)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = B
	s = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = s
	C = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = C
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	t = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn1041(m, b+96, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1229(m, b+128, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
d:
	m.G0 = b + 160
	return
b:
	Fn2501(m, 42, 67560)
	a = m.M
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
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto d
}
func Fn368(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, k, e, v, w, c, l, g, x, y, z, n, A, B, C int32
	var h, i, j int32
	var o, D, E, p, d, q, r, F, G, H, I, J, f, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, s, t, ab float64
	u = m.G0
	b = u - 160
	m.G0 = b
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if k != 33 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	e = b + 128
	v = 0
	w = m.G0
	c = w - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*float64)(unsafe.Add(a, uint32(b+96)))
	g = l + base.I32_trunc_sat_f64_u(Z)
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if x == v {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if y != 0 {
		goto f
	}
e:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
a:
	r = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = r
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F
	n = base.I32_wrap_i64(r)
	if n == 33 {
		goto g
	}
	if n != 6 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
b:
	m.G0 = c + 48
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	A = Fn2593(m, b+80, 7560, 8)
	a = m.M
	t = base.F64_convert_i32_s(A)
i:
	if base.F64_eq(t, float64(0)) != 0 {
		goto j
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1682(m, b+144, b+64, b+48, b+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto k
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 0 {
		goto m
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto c
	}
	if i&2147483519 == 67 {
		goto c
	}
	ab = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ab) != 0) != 0 {
		j = h
		goto n
	}
c:
	j = b
n:
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
o:
	m.G0 = b + 160
	return
d:
	if k == 6 {
		goto p
	}
	s = float64(0)
q:
	t = s
	goto i
f:
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+z)))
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
		Fn2482(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto b
g:
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	aa = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aa))
	goto b
p:
	s = float64(1)
	goto q
j:
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	goto l
k:
	return
m:
	X = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto o
}
func Fn372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, h, i, j, k, l, n, o, p, q, r, s, t, u, v, w int64
	var x int64
	var y, b, z, d, A, B, C, D, e, f, g int32
	var E, F, G float64
	c = 0
	y = m.G0
	b = y - 208
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	d = z + l1
	E = *(*float64)(unsafe.Add(a, uint32(d)+2984))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*float64)(unsafe.Add(a, uint32(d)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2992)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	k = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	Fn1682(m, b+160, b+96, b+80, b+64)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	Fn2612(m, b+144, b+48, 99448, 1282256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	Fn2612(m, b+128, b+32, 87536, 1282328)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto c
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto b
	}
	if f&2147483519 == 67 {
		goto b
	}
	G = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(G) != 0) != 0 {
		g = e
		goto d
	}
b:
	g = b
d:
	u = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
e:
	m.G0 = b + 208
	return
a:
	return
c:
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto e
}
func Fn374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, c, l, n, o, p int32
	var q float64
	var d, r, s, t, u, v, w, x, e, f, g, h, y, z, A, B int64
	var i int64
	j = m.G0
	b = j - 192
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	c = k + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	r = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	Fn2612(m, b+160, b+96, 72272, 1301984)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1682(m, b+144, b+80, b+64, b+48)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	e = 4681891485128327168
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn384(m, b+144, l1, b+32, b+16, b)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
c:
	m.G0 = b + 192
	return
a:
	return
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto c
}
func Fn397(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var s, b, k, l, n, g, e, t, u, v, w, c, x, o, y, p int32
	var z, d, A, B, q, C, D, E, F, G, h, i, j int32
	var H, r, f, I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W int64
	var X, Y, Z float64
	s = m.G0
	b = s - 160
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[9]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	t = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if uint32(t) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = e + n
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	v = 37
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(e)>>4)))) = uint8(v)
	c = e
d:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(x+c))) = l1
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = y + c + o
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(o)
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z+c)+4)) = 1
	d = k + c
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	q = k + B
	H = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	X = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = X
	C = *(*int32)(unsafe.Add(a, _consts[18]))
	D = Fn2579(m, C+41, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(D)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	Fn1689(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	O = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Y = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = Y
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	Z = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 0 {
		j = h
		goto f
	}
b:
	j = b
f:
	T = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
g:
	m.G0 = b + 160
	return
c:
	w = Fn2503(m, n, 37)
	a = m.M
	c = w
	goto d
a:
	return
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto g
}
func Fn399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn2612(m, b+144, b+96, 67832, 1085768)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2612(m, b+128, b+80, 70224, 1085840)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1682(m, b+112, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 176
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto e
}
func Fn400(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+160, b+112, 67832, 1086056)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+144, b+96, 70264, 1086128)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1689(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = b + 192
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
}
func Fn406(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64) {
	a := m.M
	var A, b, j, k, l, h, e, B, C, D, E, c, F, n, G, o int32
	var H, i, I, p, J, q, r, K, L, d, f, N, O, P, Q, R int32
	var s, S, t, u, T, U int32
	var V, W, X float64
	var v, Y, Z, aa, w, x, g, ab, ac, ad, ae, y, af, ag, z int64
	A = m.G0
	b = A - 144
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[9]))))
	h = k * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(B) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = e + l
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	c = e
e:
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = l1
	n = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	o = G + c + n
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(n)
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	i = j + c
	V = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = V
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto a
	}
	I = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p == I {
		goto a
	}
	if uint32(c) < uint32(p) {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	q = int32(uint32(c) >> 5)
	r = J + q&134217472 + q&224
	Y = *(*int64)(unsafe.Add(a, uint32(r)))
	Z = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if Y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Z^-1) == 0 {
		goto a
	}
f:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(c)>>9)))) = uint8(L)
a:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	f = j + d
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(f)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aa
	W = *(*float64)(unsafe.Add(a, uint32(f)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = W
	N = *(*int32)(unsafe.Add(a, _consts[18]))
	O = Fn2579(m, N+95, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = l3
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(O)
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	Fn1689(m, b+80, b+48, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+80))
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(f)+256)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(f)+248)) = X
	if uint32(base.I32_wrap_i64(y)) < 3 {
		goto b
	}
	R = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if s == R {
		goto b
	}
	if uint32(d) < uint32(s) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	t = int32(uint32(d) >> 5)
	u = S + t&134217472 + t&224
	af = *(*int64)(unsafe.Add(a, uint32(u)))
	ag = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&(ag^-1) == 0 {
		goto b
	}
g:
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(d)>>9)))) = uint8(U)
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 144
	return
d:
	E = Fn2503(m, l, 37)
	a = m.M
	c = E
	goto e
c:
	return
}
func Fn417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, f, g, l, n, h, i, o, p, q, r, s, j int64
	var t, b, u, c, v, e, w, x, y, z, A, B, C, D int32
	var E, k float64
	d = 0
	t = m.G0
	b = t - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	c = u + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	E = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = E
	if f == d {
		goto c
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	l = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	h = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1531(m, b+96, b+48, 87552, b+32, 1110752, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(e)
	if e == 0 {
		goto b
	}
	if e != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) == 0 {
		goto b
	}
d:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[18]))
	y = Fn2579(m, x+320, w)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(y)
	i = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	Fn1700(m, b+64, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto e
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
f:
	m.G0 = b + 128
	return
b:
	Fn2501(m, 42, 68376)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 67560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto f
}
func Fn434(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var u, b, h, i, j, f, d, v, w, x, y, c, z, k, A, l int32
	var B, g, C, n, D, o, p, E, F, G, q, H, I, J, K, L int32
	var N, O float64
	var r, P, Q, R, s, e, S, T, U, V, W, X, Y, Z, aa, t int64
	u = m.G0
	b = u - 144
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[9]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	v = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	if uint32(v) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = d + j
	w = *(*int32)(unsafe.Add(a, _consts[12]))
	x = 37
	*(*uint8)(unsafe.Add(a, uint32(w+int32(uint32(d)>>4)))) = uint8(x)
	c = d
d:
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(z+c))) = l1
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	l = A + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(B+c)+4)) = 1
	g = h + c
	N = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = N
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto a
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	if n == C {
		goto a
	}
	if uint32(c) < uint32(n) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	o = int32(uint32(c) >> 5)
	p = D + o&134217472 + o&224
	P = *(*int64)(unsafe.Add(a, uint32(p)))
	Q = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if P&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Q^-1) == 0 {
		goto a
	}
e:
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(c)>>9)))) = uint8(F)
a:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	q = h + G
	R = int64(*(*uint8)(unsafe.Add(a, uint32(q)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	O = *(*float64)(unsafe.Add(a, uint32(q)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = O
	H = *(*int32)(unsafe.Add(a, _consts[18]))
	I = Fn2579(m, H+39, c)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(I)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	S = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn2439(m, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto f
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
g:
	m.G0 = b + 144
	return
c:
	y = Fn2503(m, j, 37)
	a = m.M
	c = y
	goto d
b:
	return
f:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto g
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+160, b+112, 67832, 1085552)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+144, b+96, 70208, 1085624)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1689(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = b + 192
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
}
func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+160, b+112, 67832, 1087784)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+144, b+96, 70432, 1087856)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1689(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = b + 192
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
}
func Fn472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var f, a, g, c, h, i, j int32
	var k, l float64
	var n, e, o, p, q, r, s, t, u, d, v, w, x, y, z, A int64
	f = m.G0
	a = f - 208
	m.G0 = a
	g = *(*int32)(unsafe.Add(b, _consts[0]))
	c = g + l1
	k = *(*float64)(unsafe.Add(b, uint32(c)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = k
	n = int64(*(*uint8)(unsafe.Add(b, uint32(c)+272)))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	l = *(*float64)(unsafe.Add(b, uint32(c)+264))
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = l
	e = int64(*(*uint8)(unsafe.Add(b, uint32(c)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	o = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = o
	Fn2612(m, a+160, a+112, 70488, 1318616)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	Fn1682(m, a+144, a+96, a+80, a+64)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	v = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a))) = z
	A = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn1689(m, l0, a+48, a+32, a+16, a)
	b = m.M
	j = m.ExcPending
	if j == 0 {
		m.G0 = a + 208
		return
	}
a:
	return
}
func Fn474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, g, h, i, j, k, l, n, o, e, p, d, q, r, s, t int64
	var f int64
	var u, b, v, w, x, y, z int32
	var A float64
	c = 0
	u = m.G0
	b = u - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v != 28 {
		goto c
	}
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	Fn1626(m, b+160, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	p = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	if e == 0 {
		goto b
	}
	if e != 7 {
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(A) == 0 {
		goto b
	}
e:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	Fn1682(m, b+128, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 176
	return
c:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	Fn2612(m, b+144, b+96, 112328, 1478096)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	Fn1693(m, b+160, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y == 0 {
		goto d
	}
a:
	return
}
func Fn479(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+160, b+112, 67832, 1087352)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+144, b+96, 70392, 1087424)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1689(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = b + 192
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
}
func Fn480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	h = m.G0
	b = h - 208
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Fn2612(m, b+176, b+128, 67832, 1088000)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2612(m, b+160, b+112, 70456, 1088072)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2439(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 208
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto e
}
func Fn518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, c, i, j, k, l, n int32
	var d, o, p, q, r, e, s, t, u, v, w, x, f int64
	var y, z float64
	g = m.G0
	b = g - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = y
	if d == 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn1531(m, b+64, b+48, 98320, b+32, 1324520, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
	if e == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1531(m, b+64, b+16, 98336, b, 1324592, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
e:
	m.G0 = b + 96
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto e
}
func Fn523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I, J, K int64
	h = m.G0
	b = h - 208
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	Fn2612(m, b+176, b+128, 67832, 1085336)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	Fn2612(m, b+160, b+112, 70184, 1085408)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2439(m, b+144, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
e:
	m.G0 = b + 208
	return
a:
	return
c:
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto e
}
func Fn524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 176
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn2612(m, b+144, b+96, 67832, 1088216)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2612(m, b+128, b+80, 70472, 1088288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn1682(m, b+112, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 176
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto e
}
func Fn527(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, e, d, j, f, k, l, n, o int32
	var p, q float64
	var r, g, s, t, u, v, w, c, x, y, z, A, B, C, h int64
	i = m.G0
	b = i - 192
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	f = e + j
	p = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = p
	r = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	q = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	Fn2612(m, b+144, b+80, 70936, 1092176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Fn1693(m, b+128, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn1682(m, b+96, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
c:
	m.G0 = b + 192
	return
a:
	return
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto c
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, f, p, c, d, e int32
	var g, h, q, r, s, t, u, v, i, w, x, y, z, A, B, C int64
	var D int64
	var E, F, G, j, H float64
	k = m.G0
	b = k - 112
	m.G0 = b
	g = 4680428584907571200
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn1090(m, b+96, b+64, b+48)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(E, float64(0)) != 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn2612(m, b+96, b+32, 82832, 1106864)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	F = *(*float64)(unsafe.Add(a, uint32(b)+96))
	i = u
	j = F
d:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = j
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	H = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(H) != 0) != 0 {
		e = c
		goto f
	}
b:
	e = b
f:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
g:
	m.G0 = b + 112
	return
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	f = o + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1184)))
	G = *(*float64)(unsafe.Add(a, uint32(f)+1176))
	i = v
	j = G
	goto d
e:
	C = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto g
}
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, g, d, c, t, e, f, u, h, i, j, k, v, l int32
	var w, n, o, x, y, z, A, B int32
	var C, D float64
	var E, p, F, G, H, I, J, K, L, N, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto c
	}
	g = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if E == 7 {
		goto d
	}
	c = g
e:
	if c == 0 {
		e = g
		goto f
	}
	t = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	e = t
f:
	if e == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(d+e<<2&28)+uint32(_consts[28])))
	if int32(uint32(f)>>16) != e {
		goto b
	}
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	h = d + u
	i = f & 65535
	j = 3
	k = i << (uint(j) % 32)
	D = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(h+k+f&65528)+8)) = D
	*(*uint8)(unsafe.Add(a, uint32(h+i+k&524224))) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < uint32(j) {
		goto a
	}
	v = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l == v {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	n = int32(uint32(c) >> 5)
	o = w + n&134217472 + n&224
	F = *(*int64)(unsafe.Add(a, uint32(o)))
	G = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if F&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(G^-1) == 0 {
		goto a
	}
g:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(c)>>9)))) = uint8(y)
a:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A == 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
i:
	m.G0 = b + 48
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = base.I32_trunc_sat_f64_u(C)
	goto e
b:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1531(m, b+32, b+16, 105240, b, 1305872, 1)
	a = m.M
	z = m.ExcPending
	if z == 0 {
		goto a
	}
j:
	return
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto i
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+160, b+112, 67832, 1087136)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+144, b+96, 70368, 1087208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1689(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = b + 192
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
}
func Fn580(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, u, b, v, g, h, f, d, w, x, y, z, c, A, i, B int32
	var j, C, k, D, l, E, n, o, F, G, H, I, J, K, L, N int32
	var p, q, O, P, Q, R, r, e, S, T, U, V, W, s int64
	var X float64
	t = 0
	p = 0
	u = m.G0
	b = u - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	g = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[9]))))
	f = g * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	w = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	if uint32(w) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = d + h
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	c = d
d:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A+c))) = t
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	j = B + c + i
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(i)
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C+c)+4)) = 1
	k = v + c
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = X
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto a
	}
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l == D {
		goto a
	}
	if uint32(c) < uint32(l) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	n = int32(uint32(c) >> 5)
	o = E + n&134217472 + n&224
	O = *(*int64)(unsafe.Add(a, uint32(o)))
	P = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if O&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(P^-1) == 0 {
		goto a
	}
e:
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(c)>>9)))) = uint8(G)
a:
	Q = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	Fn2612(m, b+112, b+48, 70976, 1282904)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[18]))
	J = Fn2579(m, I+715, c)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(J)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn1682(m, b+64, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
g:
	m.G0 = b + 128
	return
c:
	z = Fn2503(m, h, 37)
	a = m.M
	c = z
	goto d
b:
	return
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto g
}
func Fn582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, d, e, f int32
	var n, o, c, g, h, p, q, r, s, t, u, v, w, x, y, z int64
	var A int64
	var B float64
	i = m.G0
	b = i - 176
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, _consts[19]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	o = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn2612(m, b+160, b+96, 70976, 1347488)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	g = 4647503709213818880
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	Fn1689(m, b+144, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto b
	}
	if e&2147483519 == 67 {
		goto b
	}
	B = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		f = d
		goto d
	}
b:
	f = b
d:
	x = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
e:
	m.G0 = b + 176
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto e
}
func Fn595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, f, j, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G, H, I int64
	h = m.G0
	b = h - 192
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	f = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+160, b+112, 67832, 1087568)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	Fn2612(m, b+144, b+96, 70416, 1087640)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1689(m, b+128, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	F = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
e:
	m.G0 = b + 192
	return
a:
	return
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto e
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, f, p, q, r, s, g, h, t, u, i, v, w, x, y int64
	var j int64
	var z, b, c, A, B, C, k, D, l, E, n, o, F, G, H int32
	var I, J float64
	d = 0
	z = m.G0
	b = z - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	c = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if c < 6 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(I) == 0) != 0 {
		goto a
	}
	if c|128 == 195 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	f = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn1127(m, b+112, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn1168(m, b+80, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto c
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+80))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	k = C + l1
	i = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*uint8)(unsafe.Add(a, uint32(k)+32)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(k)+24)) = J
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto b
	}
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	if l == D {
		goto b
	}
	if uint32(l1) < uint32(l) {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	n = int32(uint32(l1) >> 5)
	o = E + n&134217472 + n&224
	v = *(*int64)(unsafe.Add(a, uint32(o)))
	w = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if v&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(w^-1) == 0 {
		goto b
	}
e:
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l1)>>9)))) = uint8(G)
b:
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H == 0 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
g:
	m.G0 = b + 128
	return
a:
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	goto d
c:
	return
f:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto g
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var l, n, o, E, F, p, G, H, d, q, I, J, K, L, N, O int64
	var P, Q, R, S, T int64
	var U, b, V, r, s, h, e, W, X, Y, Z, c, aa, f, t, u int32
	var ab, v, ac, w, x, ad, g, ae, y, af, z, A, ag, ah, ai, B int32
	var aj, C, D, ak, al, am, an, ao, ap, aq, i, j, k int32
	var ar, as, at float64
	l = 0
	U = m.G0
	b = U - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[9]))))
	h = r * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	W = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(W) <= uint32(e) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = e + s
	X = *(*int32)(unsafe.Add(a, _consts[12]))
	Y = 37
	*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(e)>>4)))) = uint8(Y)
	c = e
f:
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(aa+c))) = l1
	f = c + 32
	t = 0
g:
	u = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	v = ab + f
	*(*uint8)(unsafe.Add(a, uint32(v+-16))) = uint8(u)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(v+-24))) = n
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ac + f
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(w+-8))) = n
	x = t + 2
	if 2 != x {
		f = f + 32
		t = x
		goto g
	}
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(ad+c)+4)) = 2
	g = V + c
	ar = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = ar
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto a
	}
	ae = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if y == ae {
		goto a
	}
	if uint32(c) < uint32(y) {
		goto h
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	z = int32(uint32(c) >> 5)
	A = af + z&134217472 + z&224
	E = *(*int64)(unsafe.Add(a, uint32(A)))
	F = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if E&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(F^-1) == 0 {
		goto a
	}
h:
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(c)>>9)))) = uint8(ah)
a:
	as = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = as
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(p)
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto b
	}
	ai = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	if B == ai {
		goto b
	}
	if uint32(c) < uint32(B) {
		goto i
	}
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	C = int32(uint32(c) >> 5)
	D = aj + C&134217472 + C&224
	G = *(*int64)(unsafe.Add(a, uint32(D)))
	H = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if G&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(H^-1) == 0 {
		goto b
	}
i:
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	al = 1
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(c)>>9)))) = uint8(al)
b:
	am = *(*int32)(unsafe.Add(a, _consts[18]))
	an = Fn2579(m, am+413, c)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto c
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(an)
	I = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	Fn1682(m, b+96, b+64, b+48, b+32)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aq == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	i = b + 16
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j < 6 {
		goto d
	}
	if j&2147483519 == 67 {
		goto d
	}
	at = *(*float64)(unsafe.Add(a, uint32(i)))
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(at) != 0) != 0 {
		k = i
		goto k
	}
d:
	k = b
k:
	Q = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
l:
	m.G0 = b + 128
	return
e:
	Z = Fn2503(m, s, 37)
	a = m.M
	c = Z
	goto f
c:
	return
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto l
}
func Fn621(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, c, i, j, k, l, n int32
	var d, o, p, q, r, e, s, t, u, v, w, x, f int64
	var y, z float64
	g = m.G0
	b = g - 96
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = y
	if d == 0 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn1531(m, b+64, b+48, 98320, b+32, 1304720, 1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	z = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = z
	if e == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn1531(m, b+64, b+16, 98336, b, 1304792, 1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
e:
	m.G0 = b + 96
	return
c:
	Fn2501(m, 42, 67560)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2501(m, 42, 67560)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto e
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, b, o, p, j, k, f, d, q, r, s, t, c, l, u, e int32
	var v, w, x, y, z, A, g, h, i, B int32
	var C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U int64
	var V, W float64
	n = m.G0
	b = n - 160
	m.G0 = b
	Fn631(m, b+144, l1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = 2
	j = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[9]))))
	f = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[11])))
	if uint32(q) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = d + k
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	s = 72
	*(*uint8)(unsafe.Add(a, uint32(r+int32(uint32(d)>>4)))) = uint8(s)
	c = d
e:
	l = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	e = u + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	Fn2575(m, c, 0, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if w != 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
f:
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn2575(m, c, 1, b+64)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(c)
	y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if y == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn1531(m, b+96, b+48, 87936, b+32, 1134944, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto c
	}
	if h&2147483519 == 67 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		i = g
		goto i
	}
c:
	i = b
i:
	R = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
j:
	m.G0 = b + 160
	return
a:
	return
d:
	t = Fn2503(m, k, 72)
	a = m.M
	c = t
	goto e
b:
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	goto f
g:
	Fn2501(m, 42, 67560)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto j
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, i, j, f, k, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A, B, C, D, E int64
	var F, G int64
	h = m.G0
	b = h - 176
	m.G0 = b
	Fn319(m, b+160, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	f = j + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn2612(m, b+128, b+96, 87936, 1277504)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn654(m, b+112, l1, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 176
	return
a:
	return
c:
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto e
}
func Fn676(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n int32
	var e, o, p, q, r, s, t, u, v, w, x, y int64
	var d, f, g, h, z, A, B, c float64
	i = m.G0
	b = i - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(e+-1) {
		goto d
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
	m.G0 = b + 80
	return
c:
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn2612(m, b+64, b+32, 72672, 1309544)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	h = float64(1)
	s = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if s != 1 {
		goto e
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(z, float64(1)) != 0 {
		c = h
		goto a
	}
e:
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	Fn2612(m, b+64, b+16, 72672, 1309616)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if v != 1 {
		goto f
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+64))
	if base.F64_eq(A, float64(9)) != 0 {
		c = h
		goto a
	}
f:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn2612(m, b+64, b, 72672, 1309688)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	B = *(*float64)(unsafe.Add(a, uint32(b)+64))
	c = base.F64_convert_i32_u(base.B2i32(y == 1) & base.F64_eq(B, float64(11)))
	goto a
d:
	g = float64(0)
	if e == 0 {
		c = g
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	j = Fn2487(m, b+48)
	a = m.M
	if j == 0 {
		c = g
		goto a
	}
	goto c
b:
	return
}
func Fn686(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, c, H, b, l, I, s, t, u, v, w, x, J, y, K, z int32
	var L, A, B, N, O, P, h int32
	var n, o, i, Q, d, C, p, D, e, E, q, F, f, R, j float64
	var r, k, S, T, g, U, V int64
	G = m.G0
	c = G - 48
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	b = H + l1
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))))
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
	o = *(*float64)(unsafe.Add(a, uint32(b)+2248))
	r = int64(*(*uint8)(unsafe.Add(a, uint32(b)+2256)))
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
	k = int64(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = k
	i = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = i
	if k == 1 {
		d = i
		goto d
	}
	S = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	Fn1001(m, c+16, c)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+16))
	d = Q
d:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(u)
	v = t << (uint(u) % 32)
	e = base.F64_convert_i32_s(v)
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		x = v
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto i
	}
	E = float64(4.294967296e+09)
	q = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), E)), e)
	if base.F64_lt(q, float64(0)) != 0 {
		goto j
	}
	F = q
k:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
i:
	x = w
h:
	if x&261888 != 0 {
		f = i
		g = k
		goto b
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[32]))) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = 4643211215818981376
	f = i
	g = k
b:
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = f
	y = base.I32_wrap_i64(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = uint8(y)
	if uint64(g) < 3 {
		j = f
		h = y
		goto a
	}
	K = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if z == K {
		goto c
	}
	if uint32(l1) < uint32(z) {
		goto l
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(uint32(l1) >> 5)
	B = L + A&134217472 + A&224
	U = *(*int64)(unsafe.Add(a, uint32(B)))
	V = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if U&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(V^-1) == 0 {
		goto c
	}
l:
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(l1)>>9)))) = uint8(O)
c:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))))
	R = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	j = R
	h = P
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(h) & 255
	m.G0 = c + 48
	return
e:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto m
	}
	C = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(p, float64(0)) != 0 {
		goto n
	}
	D = p
o:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
m:
	t = s
	goto g
n:
	D = base.F64_add(p, C)
	goto o
j:
	F = base.F64_add(q, E)
	goto k
}
func Fn707(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, i, v, j, k, h, d, w, x, y, z, e, A, B, f int32
	var l, n, o, p, c, C, q, D, E, F, G, H, I int32
	var J, K float64
	var L, g, r, N, O, P, Q, R, s, t, S, T, U, V int64
	u = m.G0
	b = u - 128
	m.G0 = b
	J = *(*float64)(unsafe.Add(a, uint32(l2)))
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = b + 80
	v = 5
	j = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[9]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	w = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(w) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + k
	x = *(*int32)(unsafe.Add(a, _consts[12]))
	y = 7
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	e = d
c:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_convert_i32_u(e)
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	f = B + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(v)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	l = e + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto d
	}
	o = n
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = p + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 117901057
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = J
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = g
	C = 5
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
	if q != 0 {
		goto f
	}
	D = Fn2581(m, 91408)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(D)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn1456(m, b+96, b+48, 1059992, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = R
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G != 0 {
		goto h
	}
	Fn2501(m, 42, 67560)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = Fn2503(m, k, 7)
	a = m.M
	e = z
	goto c
d:
	o = l
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(q)
	goto g
a:
	return
h:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	t = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	Fn1531(m, b+112, b+16, 87784, b, 1149560, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 128
	return
}
func Fn756(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, n, o, d, p, q, r, s, h, t, u int64
	var v, b, w, x, y, z, e int32
	var A, f, i, j, k, l, c float64
	g = 0
	v = m.G0
	b = v - 96
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	Fn2612(m, b+64, b+48, 328, 1119896)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+64))
	d = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l1))) = A
	if 1 < uint64(d+-1) {
		goto e
	}
	f = float64(0)
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(i, f)|base.F64_lt(i, f) == 1 {
		goto c
	}
	c = f
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 96
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn2612(m, b+80, b+16, 67640, 1119968)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if 1 < uint64(h+-1) {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+80))
	l = float64(0)
	e = base.F64_gt(k, l) | base.F64_lt(k, l) ^ 1
d:
	c = base.F64_convert_i32_u(e ^ 1)
	goto a
e:
	j = float64(0)
	if d == 0 {
		c = j
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	x = Fn2487(m, b+32)
	a = m.M
	if x == 0 {
		c = j
		goto a
	}
	goto c
f:
	if base.B2i32(h == 0) != 0 {
		e = 1
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	z = Fn2487(m, b)
	a = m.M
	e = base.B2i32(z == 0)
	goto d
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, a, j, k, l, n int32
	var o, p, d, e, q, r, f, c, g, s, t, h int64
	var u float64
	i = m.G0
	a = i - 160
	m.G0 = a
	o = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = p
	Fn2612(m, a+144, a+80, 4488, 1404008)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if k != 7 {
		goto b
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
b:
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	e = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = e
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	Fn494(m, a+144, l1, a+64, a+48)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	c = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	s = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = g
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	Fn268(m, a+144, l1, a+32, a+16, a)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 160
	return
a:
	return
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, f, g int64
	var B, C, D, E int64
	var F float64
	h = m.G0
	b = h - 208
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn783(m, b+192, b, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+176, b+112, 82112, 1286000)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn2439(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 208
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v, w, x, y, z, A, f, g int64
	var B, C, D, E int64
	var F float64
	h = m.G0
	b = h - 208
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn783(m, b+192, b, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = q
	Fn2612(m, b+176, b+112, 82144, 1286720)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	Fn2439(m, b+160, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(F) != 0) != 0 {
		e = c
		goto d
	}
b:
	e = b
d:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
e:
	m.G0 = b + 208
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto e
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, c, d, e, p, q, r, f, g, h int32
	var s, t, u, i, j, v, w, x, y, z, A, B, k, C, D, E int64
	var F, G, H, I, J, K, L, N int64
	var O, P, Q float64
	l = m.G0
	b = l - 176
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn2612(m, b+160, b+112, 87784, 1288880)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if u != 1 {
		goto c
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(O, float64(6)) != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto f
	}
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	c = b + 96
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto d
	}
	if d&2147483519 == 67 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(P) != 0) != 0 {
		e = c
		goto g
	}
d:
	e = b + 80
g:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
b:
	m.G0 = b + 176
	return
a:
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	Fn783(m, b+128, b, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = B
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l4))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn802(m, b+160, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	Q = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		h = f
		goto i
	}
e:
	h = b
i:
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	goto b
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
h:
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto b
}
func Fn833(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, f, g, h, i, j, k, l, n, o int64
	var p, b, q, r, s int32
	var t, u, c, e, v float64
	d = 0
	p = m.G0
	b = p - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn2612(m, b+48, b+32, 87784, 1153808)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+56))
	if h != 1 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(t, float64(5)) != 0 {
		c = float64(1)
		goto c
	}
b:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	Fn2612(m, l0, b+16, 87784, 1153880)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = base.F64_convert_i32_u(base.B2i32(k == 1) & base.F64_eq(u, float64(3)))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn2612(m, b+48, b, 87784, 1153952)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(o == 1) & base.F64_eq(v, float64(27)))
d:
	m.G0 = b + 64
	return
a:
	return
}
func Fn849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, o, p, q, r, s, t, c, u, v, w, x, e, y, z, f int64
	var g int64
	var A, b, B, C, h, i int32
	var j, D, k, l, n float64
	d = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	Fn414(m, b+64, l1, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn414(m, b+64, l1, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = c
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l3))) = u
	if c == 0 {
		goto c
	}
	j = *(*float64)(unsafe.Add(a, uint32(l3)))
	if c != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto b
	}
c:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	h = Fn2593(m, b, 98520, 4)
	a = m.M
	D = *(*float64)(unsafe.Add(a, uint32(l2)))
	if h != 0 {
		goto d
	}
	k = D
e:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h != 0 {
		goto f
	}
	e = x
g:
	g = e
	n = k
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 80
	return
a:
	return
b:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	i = Fn2593(m, b+16, 98520, 4)
	a = m.M
	if i != 0 {
		goto i
	}
	l = j
j:
	if i != 0 {
		goto k
	}
	f = c
l:
	g = f
	n = l
	goto h
d:
	k = float64(0)
	goto e
f:
	e = 7
	goto g
i:
	l = float64(0)
	goto j
k:
	f = 7
	goto l
}
func Fn879(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	b := m.M
	var o, a, f, g, h, i, c int32
	var j, k, p, q, l, n, r, s, d, e, t, u int64
	o = m.G0
	a = o - 80
	m.G0 = a
	if l3 < 16384 {
		if -16383 < l3 {
			d = l1
			e = l2
			c = l3
		} else {
			Fn2653(m, a+64, l1, l2, 0, 32088147345014784)
			b = m.M
			l = *(*int64)(unsafe.Add(b, uint32(a)+72))
			n = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if uint32(l3) <= 4294934644 {
				Fn2653(m, a+48, n, l, 0, 32088147345014784)
				b = m.M
				h = -48920
				if uint32(h) < uint32(l3) {
					i = l3
				} else {
					i = h
				}
				r = *(*int64)(unsafe.Add(b, uint32(a)+56))
				s = *(*int64)(unsafe.Add(b, uint32(a)+48))
				d = s
				e = r
				c = i + 32538
			} else {
				d = n
				e = l
				c = l3 + 16269
			}
		}
	} else {
		Fn2653(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		j = *(*int64)(unsafe.Add(b, uint32(a)+40))
		k = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if 32767 <= uint32(l3) {
			Fn2653(m, a+16, k, j, 0, 9222809086901354496)
			b = m.M
			f = 49149
			if uint32(l3) < uint32(f) {
				g = l3
			} else {
				g = f
			}
			p = *(*int64)(unsafe.Add(b, uint32(a)+24))
			q = *(*int64)(unsafe.Add(b, uint32(a)+16))
			d = q
			e = p
			c = g + -32766
		} else {
			d = k
			e = j
			c = l3 + -16383
		}
	}
	Fn2653(m, a, d, e, 0, base.I64_extend_i32_u(c+16383)<<48)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 80
	return
}
func Fn891(m *base.Module, l0 int32) int32 {
	c := m.M
	var a, d, C, k, l, n, e, o, f, p, g, D, q, r, E, s int32
	var t, u, v, w, h, x, i, y, j, F, z, b int32
	var A, B int64
	a = l0
c:
	d = int32(*(*uint8)(unsafe.Add(c, uint32(a))))
	if uint32(d+-9) < 5 {
		goto b
	}
	switch d + -32 {
	case 0:
		goto b
	default:
		s = a
		t = d
	case 11:
		goto d
	case 13:
		goto e
	}
f:
	u = t + -48
	if uint32(u&255) <= 9 {
		goto g
	}
	return 0
a:
	return b
d:
	r = a + 1
	E = int32(*(*uint8)(unsafe.Add(c, uint32(r))))
	s = r
	t = E
	goto f
e:
	C = int32(*(*uint8)(unsafe.Add(c, uint32(a+1))))
	k = C + -48
	if uint32(k&255) <= 9 {
		goto h
	}
	return 0
b:
	a = a + 1
	goto c
h:
	l = 0
	n = k
	e = a + 2
i:
	o = -2147483648
	A = base.I64_extend_i32_s(l) * 10
	f = base.I32_wrap_i64(A)
	if base.I32_wrap_i64(int64(uint64(A)>>32)) != f>>31 {
		b = o
		goto a
	}
	p = n & 255
	g = f - p
	if base.B2i32(0 < p)^base.B2i32(g < f) != 0 {
		b = o
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(c, uint32(e))))
	q = D + -48
	if uint32(q&255) < 10 {
		l = g
		n = q
		e = e + 1
		goto i
	}
	b = g
	goto a
g:
	v = 0
	w = u
	h = s + 1
j:
	x = 2147483647
	B = base.I64_extend_i32_s(v) * 10
	i = base.I32_wrap_i64(B)
	if base.I32_wrap_i64(int64(uint64(B)>>32)) != i>>31 {
		b = x
		goto a
	}
	y = w & 255
	j = i + y
	if base.B2i32(y < 0)^base.B2i32(j < i) != 0 {
		b = x
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(c, uint32(h))))
	z = F + -48
	if uint32(z&255) < 10 {
		v = j
		w = z
		h = h + 1
		goto j
	}
	b = j
	goto a
}
func Fn904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, d, n, o, p, q, r, s, e, z, t, u, f, b int32
	var g, A, h, v, i, B, w, x, j, y int32
	k = l0 + 4
	if uint32(k) < uint32(l0) {
		goto a
	}
	c = k
b:
	l = int32(1) << (uint(l1) % 32)
	if uint32(l) < uint32(c) {
		goto c
	}
	d = l
d:
	n = base.I32_clz(d + -1)
	if n != 0 {
		goto e
	}
	y = 0
f:
	return y
e:
	o = 32 - n
	p = o&65535 + -3
	if uint32(p) < 13 {
		goto g
	}
	q = 32 - base.I32_clz(int32(uint32(d+65539)>>16)+-1)
	r = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(q)&65535) % 64))
	s = q & 65535 << 2
	e = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	if e == 0 {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(r<<16+e+-4)))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37]))) = z
	return e
a:
	c = -1
	goto b
c:
	d = c
	goto d
g:
	f = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(o)&65535) % 64))
	b = p << 2
	g = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+g+-4)))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35]))) = A
	return g
h:
	t = base.MemoryGrow(m, r)
	a = m.M
	if t == -1 {
		goto j
	}
	u = t << 16
k:
	return u
j:
	u = 0
	goto k
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36])))
	if h&65535 != 0 {
		goto l
	}
	v = 0
	i = *(*int32)(unsafe.Add(a, _consts[37]))
	if i == v {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, _consts[37])) = B
	j = i
n:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = j + f
	return j
l:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[36]))) = h + f
	return h
m:
	w = 1
	x = base.MemoryGrow(m, w)
	a = m.M
	if uint32(x+w) < 2 {
		y = v
		goto f
	}
	j = x << 16
	goto n
}
func Fn925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, t, b, k, l, n, o, g, d, u, v, w, x, c, y, p int32
	var e, q, z, A, B, h, i, j int32
	var C, D, E, r, F, G, H, I, J, f, K, L, N, O, P, Q int64
	var R, S, T, U, V, W int64
	var X, Y float64
	s = 0
	t = m.G0
	b = t - 224
	m.G0 = b
	C = *(*int64)(unsafe.Add(a, _consts[39]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = C
	D = *(*int64)(unsafe.Add(a, _consts[40]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(l)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	X = *(*float64)(unsafe.Add(a, uint32(l)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = X
	n = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[9]))))
	g = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if uint32(u) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = d + o
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = 72
	*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(d)>>4)))) = uint8(w)
	c = d
d:
	y = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	e = p + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	q = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	base.MemoryFill(m, p+q, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(k+c))) = 0
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn1543(m, b+160, b+112, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn1682(m, b+144, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	h = b + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if i < 6 {
		goto b
	}
	if i&2147483519 == 67 {
		goto b
	}
	Y = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		j = h
		goto f
	}
b:
	j = b
f:
	T = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
g:
	m.G0 = b + 224
	return
c:
	x = Fn2503(m, o, 72)
	a = m.M
	c = x
	goto d
a:
	return
e:
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto g
}
func Fn927(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, t, b, i, c, j, k, g, e, u, v, w, x, d, y, l int32
	var f, n, z, A, B int32
	var C, D, o, p, E, F, q, G, H, I, r, J, K, L, N, O int64
	var P, Q, h, R float64
	s = 0
	t = m.G0
	b = t - 224
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	C = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = P
	D = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = D
	Q = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Q
	j = int32(*(*uint8)(unsafe.Add(a, _consts[8])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[9]))))
	g = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	u = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[11])))
	if uint32(u) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10]))) = e + k
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	w = 72
	*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(e)>>4)))) = uint8(w)
	d = e
c:
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	base.MemoryFill(m, l+n, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+d))) = 0
	h = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = h
	R = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = R
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn1085(m, b+176, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn1085(m, b+112, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = h
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn1543(m, l0, b+32, b+16, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	m.G0 = b + 224
	return
b:
	x = Fn2503(m, k, 72)
	a = m.M
	d = x
	goto c
a:
	return
}
func Fn931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var d, e, b, f, g, h int32
	var i, j, k, l, n, o, p, q, c, r, s, t, u, v, w, x int64
	var y, z, A int64
	_, _ = d, f
	d = 0
	e = m.G0
	b = e - 192
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	f = 8
	j = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	l = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1121(m, b+144, b+112, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	Fn2440(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 192
		return
	}
a:
	return
}
func Fn932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, b, f, g, h int32
	var i, j, k, l, n, o, p, q, c, r, s, t, u, v, w, x int64
	var y int64
	_, _ = d, f
	d = 0
	e = m.G0
	b = e - 208
	m.G0 = b
	i = *(*int64)(unsafe.Add(a, _consts[41]))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	f = 8
	j = *(*int64)(unsafe.Add(a, _consts[42]))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	l = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	q = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1121(m, b+160, b+112, b+96)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	r = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	Fn2440(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = b + 208
		return
	}
a:
	return
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, g, i, t, u, v, w, j, k, h, d, x, y, z, A int32
	var e, B, C, f, l, n, o, c, D, p, E, F, G int32
	var H, I, J, K float64
	var q, L, N, O, P, Q, R, S, r, T, U, V int64
	s = m.G0
	b = s - 144
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = g + l1
	H = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = H
	q = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	L = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	Fn1691(m, b+128, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2612(m, b+96, b+48, 4392, 1050984)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	R = *(*int64)(unsafe.Add(a, uint32(b)+104))
	Fn2612(m, b+96, b+32, 4384, 1051056)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+96))
	S = *(*int64)(unsafe.Add(a, uint32(b)+104))
	w = 2
	j = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[9]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[11])))
	if uint32(x) <= uint32(d) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = d + k
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	z = 7
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(d)>>4)))) = uint8(z)
	e = d
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	f = C + e
	*(*uint16)(unsafe.Add(a, uint32(f)+2)) = uint16(w)
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 65536
	l = e + 16
	n = 2147483647
	if uint32(l) < uint32(n) {
		goto d
	}
	o = n
e:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	K = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = g + base.I32_trunc_sat_f64_u(K)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = J
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = I
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	if p != 0 {
		goto f
	}
	E = Fn2581(m, 64872)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(E)
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn1456(m, b+96, b+16, 1050264, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
g:
	m.G0 = b + 144
	return
a:
	return
b:
	A = Fn2503(m, k, 7)
	a = m.M
	e = A
	goto c
d:
	o = l
	goto e
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto g
}
func Fn969(m *base.Module, l0 int64) {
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
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v) < uint32(aa) {
		w = u
		goto l
	}
c:
	ab = Fn2540(m, i, t)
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
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(e) < uint32(ah) {
		d = K
		goto e
	}
	ai = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(ai) <= uint32(e) {
		d = K
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, _consts[51]))
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(aj+int32(uint32(e)>>3)&536870910))))
	d = ak
e:
	if d == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[52]))
	if d == f {
		goto a
	}
	al = *(*int32)(unsafe.Add(a, _consts[53]))
	L = al + d<<2
	am = *(*int32)(unsafe.Add(a, uint32(L)))
	if am == f {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = f
	an = 0
	N = *(*int32)(unsafe.Add(a, _consts[54]))
	o = *(*int32)(unsafe.Add(a, _consts[55]))
	ao = *(*int32)(unsafe.Add(a, _consts[56]))
	if o != ao {
		g = N
		p = o
		goto o
	}
	ap = 0
	O = o<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[56])) = O
	P = Fn906(m, N, O<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[54])) = P
	aq = *(*int32)(unsafe.Add(a, _consts[55]))
	g = P
	p = aq
o:
	ar = 0
	h = p + 1
	*(*int32)(unsafe.Add(a, _consts[55])) = h
	*(*int32)(unsafe.Add(a, uint32(g+p<<2))) = f
	as = *(*int32)(unsafe.Add(a, _consts[56]))
	if h != as {
		S = g
		q = h
		goto p
	}
	at = 0
	Q = h<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[56])) = Q
	R = Fn906(m, g, Q<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[54])) = R
	au = *(*int32)(unsafe.Add(a, _consts[55]))
	S = R
	q = au
p:
	*(*int32)(unsafe.Add(a, _consts[55])) = q + 1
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
	Fn2482(m, c, l0)
	a = m.M
	aA = *(*int64)(unsafe.Add(a, uint32(c)+8))
	X = aA
s:
	I = base.I32_wrap_i64(X)
	if uint32(I) < 3 {
		goto f
	}
	av = *(*float64)(unsafe.Add(a, uint32(c)))
	Fn2513(m, av, I)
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
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G) < uint32(ae) {
		H = F
		goto u
	}
g:
	af = Fn2540(m, k, E)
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
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(A) < uint32(ac) {
		B = z
		goto w
	}
h:
	ad = Fn2540(m, j, y)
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
func Fn1009(m *base.Module, l0 int32, l1 int32) {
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
	ak = *(*int32)(unsafe.Add(a, _consts[57]))
	G = ak + l1
	r = *(*int32)(unsafe.Add(a, _consts[58]))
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
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if am != 0 {
		goto n
	}
	Fn2505(m)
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
	P = *(*float64)(unsafe.Add(a, _consts[59]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	aT = 0
	N = *(*int32)(unsafe.Add(a, _consts[57]))
	if N == aT {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, O+z, O+base.I32_trunc_sat_f64_u(P), N)
g:
	*(*int64)(unsafe.Add(a, _consts[60])) = 195
	aU = 0
	*(*float64)(unsafe.Add(a, _consts[59])) = base.F64_convert_i32_u(z)
	*(*int32)(unsafe.Add(a, _consts[58])) = b
	goto d
m:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[61]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[9]))))
	v = K * 12
	f = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	az = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	if uint32(az) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = f + n
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[12]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(f)>>4)))) = uint8(aC)
	if n == aA {
		k = f
		goto a
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aE+f, aD, n)
	k = f
	goto a
v:
	k = u
	goto a
w:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aZ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = Fn2475(m, ax, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = e + l
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(e)>>4)))) = uint8(as)
	if l == 0 {
		u = e
		goto b
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, au+e, at, l)
	u = e
	goto b
n:
	an = 0
	aV = *(*int64)(unsafe.Add(a, _consts[64]))
	aW = *(*int64)(unsafe.Add(a, _consts[65]))
	Q = aV + aW
	A = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aX = *(*int64)(unsafe.Add(a, _consts[67]))
	if aX < 51 {
		C = A
		goto y
	}
	aY = *(*int64)(unsafe.Add(a, _consts[68]))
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
	V = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	ao = Fn2525(m, i, 0)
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
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[61]))))
	ap = Fn2523(m, s)
	a = m.M
	if ap == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[9]))))
	t = s * 12
	e = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	aq = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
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
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if aG != 0 {
		goto L
	}
	Fn2505(m)
	a = m.M
	goto h
M:
	k = y
	goto a
N:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a4 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a4) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[63]))
	aS = Fn2475(m, aR, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10]))) = h + o
	aL = *(*int32)(unsafe.Add(a, _consts[12]))
	aM = -2
	*(*uint8)(unsafe.Add(a, uint32(aL+int32(uint32(h)>>4)))) = uint8(aM)
	if o == 0 {
		y = h
		goto c
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aO+h, aN, o)
	y = h
	goto c
L:
	aH = 0
	a0 = *(*int64)(unsafe.Add(a, _consts[64]))
	a1 = *(*int64)(unsafe.Add(a, _consts[65]))
	Z = a0 + a1
	D = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	a2 = *(*int64)(unsafe.Add(a, _consts[67]))
	if a2 < 51 {
		F = D
		goto P
	}
	a3 = *(*int64)(unsafe.Add(a, _consts[68]))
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
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aI = Fn2525(m, j, 0)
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
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[61]))))
	aJ = Fn2523(m, w)
	a = m.M
	if aJ == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[9]))))
	x = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	aK = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[11])))
	if uint32(aK) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	z = k
	goto t
}
func Fn1017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g int32
	var h float64
	var i, j int64
	c = m.G0
	b = c - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = int32(*(*uint16)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(h))+4)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f & 1)
b:
	m.G0 = b + 16
	return
a:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn1417(m, l0, b, 1)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		goto b
	}
	return
}
func Fn1028(m *base.Module, l0 int32, l1 int32) {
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
	s = *(*int32)(unsafe.Add(a, _consts[69]))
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
	ak = *(*int32)(unsafe.Add(a, _consts[1]))
	if ak != 0 {
		goto n
	}
	Fn2505(m)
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
	P = *(*float64)(unsafe.Add(a, _consts[70]))
	if base.F64_eq(P, float64(0)) != 0 {
		goto g
	}
	if r == 0 {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, O+A, O+base.I32_trunc_sat_f64_u(P), r)
g:
	*(*int64)(unsafe.Add(a, _consts[71])) = 195
	aR = 0
	*(*float64)(unsafe.Add(a, _consts[70])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[69])) = b
	goto d
m:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[61]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(L<<1)+uint32(_consts[9]))))
	w = L * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	ax = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	if uint32(ax) <= uint32(f) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))) = f + n
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[12]))
	aA = 254
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(f)>>4)))) = uint8(aA)
	if n == ay {
		k = f
		goto a
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aC+f, aB, n)
	k = f
	goto a
v:
	k = v
	goto a
w:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = au
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	aW = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aW) >> 20)
	av = *(*int32)(unsafe.Add(a, _consts[63]))
	aw = Fn2475(m, av, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = e + l
	ap = *(*int32)(unsafe.Add(a, _consts[12]))
	aq = -2
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(e)>>4)))) = uint8(aq)
	if l == 0 {
		v = e
		goto b
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, as+e, ar, l)
	v = e
	goto b
n:
	al = 0
	aS = *(*int64)(unsafe.Add(a, _consts[64]))
	aT = *(*int64)(unsafe.Add(a, _consts[65]))
	Q = aS + aT
	B = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aU = *(*int64)(unsafe.Add(a, _consts[67]))
	if aU < 51 {
		D = B
		goto y
	}
	aV = *(*int64)(unsafe.Add(a, _consts[68]))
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
	V = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, Q)
	a = m.M
J:
	if uint32(i) < 8193 {
		goto K
	}
	am = Fn2525(m, i, 0)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[61]))))
	an = Fn2523(m, t)
	a = m.M
	if an == 0 {
		goto w
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[9]))))
	u = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	ao = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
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
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	if aE != 0 {
		goto L
	}
	Fn2505(m)
	a = m.M
	goto h
M:
	k = z
	goto a
N:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	a1 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a1) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[63]))
	aQ = Fn2475(m, aP, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10]))) = h + o
	aJ = *(*int32)(unsafe.Add(a, _consts[12]))
	aK = -2
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	if o == 0 {
		z = h
		goto c
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aM+h, aL, o)
	z = h
	goto c
L:
	aF = 0
	aX = *(*int64)(unsafe.Add(a, _consts[64]))
	aY = *(*int64)(unsafe.Add(a, _consts[65]))
	Z = aX + aY
	E = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aZ = *(*int64)(unsafe.Add(a, _consts[67]))
	if aZ < 51 {
		G = E
		goto P
	}
	a0 = *(*int64)(unsafe.Add(a, _consts[68]))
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
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, Z)
	a = m.M
aa:
	if uint32(j) < 8193 {
		goto ab
	}
	aG = Fn2525(m, j, 0)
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
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[61]))))
	aH = Fn2523(m, x)
	a = m.M
	if aH == 0 {
		goto N
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[9]))))
	y = x * 12
	h = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	aI = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[11])))
	if uint32(aI) <= uint32(h) {
		j = o
		goto h
	}
	goto O
s:
	A = k
	goto t
}
func Fn1059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, t, f, i, j, g, k, l, u, v, w, c int32
	var n, d, x, y, z, o int64
	var p, q, e, r float64
	_ = t
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if n == 1 {
		goto d
	}
	p = float64(0)
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	if n != 1 {
		goto f
	}
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	h = Fn2607(m, b+16, b)
	a = m.M
	if h != 2 {
		c = h
		goto a
	}
	t = base.B2i32(base.I32_wrap_i64(d) == 2)
	if base.I32_wrap_i64(d) == 2 {
		goto g
	}
	e = q
h:
	if base.I32_wrap_i64(d) == 2 {
		goto i
	}
	o = d
j:
	f = base.I32_wrap_i64(o)
	i = f & -129
	if i != 67 {
		goto b
	}
	if f != 1 {
		goto b
	}
	if base.F64_eq(e, float64(0)) != 0 {
		goto k
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if c != 0 {
		goto l
	}
	r = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
f:
	m.G0 = b + 32
	return
d:
	p = float64(1)
	goto e
g:
	e = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(q))
	goto h
c:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(v+l)))
	c = base.B2i32(w == u)
	goto a
b:
	g = 0
	if f != 1 {
		c = g
		goto a
	}
	if i != 67 {
		c = g
		goto a
	}
	if base.F64_ne(e, float64(0)) != 0 {
		c = g
		goto a
	}
	k = base.I32_trunc_sat_f64_u(e)
	if k != 0 {
		l = k
		goto c
	}
	c = 1
	goto a
i:
	o = 1
	goto j
k:
	j = base.I32_trunc_sat_f64_u(e)
	if j != 0 {
		l = j
		goto c
	}
	c = 1
	goto a
l:
	r = float64(0)
	goto m
}
func Fn1068(m *base.Module, l0 int32, l1 int32) {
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
	b = *(*int32)(unsafe.Add(a, _consts[0]))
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
	at = *(*int32)(unsafe.Add(a, _consts[1]))
	if at != 0 {
		goto i
	}
	Fn2505(m)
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
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+13)>>3))+uint32(_consts[61]))))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[9]))))
	t = O * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	aD = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	if uint32(aD) <= uint32(j) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = j + P
	aE = *(*int32)(unsafe.Add(a, _consts[12]))
	aF = 67
	*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(j)>>4)))) = uint8(aF)
	f = j
	goto a
n:
	f = N
	goto a
o:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	a0 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a0) >> 20)
	aB = *(*int32)(unsafe.Add(a, _consts[63]))
	aC = Fn2475(m, aB, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = d + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = i + L
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(i)>>4)))) = uint8(K)
	N = i
	goto d
i:
	au = 0
	aW = *(*int64)(unsafe.Add(a, _consts[64]))
	aX = *(*int64)(unsafe.Add(a, _consts[65]))
	aa = aW + aX
	C = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aY = *(*int64)(unsafe.Add(a, _consts[67]))
	if aY < 51 {
		E = C
		goto q
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[68]))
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
	af = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, aa)
	a = m.M
B:
	if uint32(g) < 8193 {
		goto C
	}
	av = Fn2525(m, g, K)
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
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[61]))))
	aw = Fn2523(m, r)
	a = m.M
	if aw == 0 {
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[9]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	ax = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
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
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	if aH != 0 {
		goto D
	}
	Fn2505(m)
	a = m.M
	goto e
E:
	f = S
	goto a
F:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a5 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a5) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[63]))
	aQ = Fn2475(m, aP, 16784746, e)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = e + 32
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = k + R
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(Q)
	S = k
	goto f
D:
	aI = 0
	a1 = *(*int64)(unsafe.Add(a, _consts[64]))
	a2 = *(*int64)(unsafe.Add(a, _consts[65]))
	aj = a1 + a2
	F = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	a3 = *(*int64)(unsafe.Add(a, _consts[67]))
	if a3 < 51 {
		H = F
		goto G
	}
	a4 = *(*int64)(unsafe.Add(a, _consts[68]))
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
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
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
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, aj)
	a = m.M
R:
	if uint32(h) < 8193 {
		goto S
	}
	aJ = Fn2525(m, h, Q)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[61]))))
	aK = Fn2523(m, u)
	a = m.M
	if aK == 0 {
		goto F
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[9]))))
	v = u * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	if uint32(aL) <= uint32(k) {
		h = R
		goto e
	}
	goto g
	goto g
}
func Fn1094(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, k, w, l, x, b, n, c, o, y, d, p, z, e, q, A int32
	var f, r, B, g, s, C, h, t, D, i, u, E, j, F int32
	var G float64
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	l = Fn2481(m, w, 195)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		return
	}
	b = k + l
	n = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint16)(unsafe.Add(a, uint32(k+base.I32_trunc_sat_f64_u(G))+4)))
	if c&64 == n {
		d = v
	} else {
		o = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		y = 100
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(y)
		d = o
	}
	if c&1 != 0 {
		p = d + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		z = 103
		*(*uint8)(unsafe.Add(a, uint32(b+d)+4)) = uint8(z)
		e = p
	} else {
		e = d
	}
	if c&2 != 0 {
		q = e + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		A = 105
		*(*uint8)(unsafe.Add(a, uint32(b+e)+4)) = uint8(A)
		f = q
	} else {
		f = e
	}
	if c&4 != 0 {
		r = f + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		B = 109
		*(*uint8)(unsafe.Add(a, uint32(b+f)+4)) = uint8(B)
		g = r
	} else {
		g = f
	}
	if c&8 != 0 {
		s = g + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = s
		C = 115
		*(*uint8)(unsafe.Add(a, uint32(b+g)+4)) = uint8(C)
		h = s
	} else {
		h = g
	}
	if c&16 != 0 {
		t = h + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		D = 117
		*(*uint8)(unsafe.Add(a, uint32(b+h)+4)) = uint8(D)
		i = t
	} else {
		i = h
	}
	if c&128 != 0 {
		u = i + 1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		E = 118
		*(*uint8)(unsafe.Add(a, uint32(b+i)+4)) = uint8(E)
		j = u
	} else {
		j = i
	}
	if c&32 == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
		F = 121
		*(*uint8)(unsafe.Add(a, uint32(b+j)+4)) = uint8(F)
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	return
}
func Fn1168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e int32
	var f, g, h, i, j, k, l, n, o, p, q, r, s, t, u, v int64
	var w, x, y, z int64
	c = m.G0
	b = c - 80
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f&4294967167 == 67 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g&4294967167 != 67 {
		goto c
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = n
b:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o&4294967167 == 67 {
		goto e
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p&4294967167 != 67 {
		goto f
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
a:
	u = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
e:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1167(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 80
	return
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	Fn982(m, b+64, b+48)
	a = m.M
	d = m.ExcPending
	if d == 0 {
		goto d
	}
g:
	return
f:
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	Fn982(m, b+64, b+32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn1175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, I, b, l, n, f, J, K, L, o, p, q, j, r, N, O int32
	var c, s, t, g, P, Q, R, u, v, w, k, x, y, z, A int32
	var S, B, C, T, D, E, F, U, V, d, G, W, X, e float64
	var h, Y, Z, i, aa, ab int64
	_, _ = H, N
	H = 0
	I = m.G0
	b = I - 64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, _consts[73]))
	n = l1
c:
	B = float64(0)
	f = l + base.I32_trunc_sat_f64_u(S) + n*24
	J = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	switch J + -4 {
	case 0:
		goto d
	default:
		e = B
	case 2, 5:
		goto e
	case 4:
		goto f
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 64
	return
g:
	e = B
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != -1 {
		n = A
		goto c
	}
	goto g
f:
	q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if q != -1 {
		goto h
	}
	e = float64(1)
	goto a
d:
	K = *(*int32)(unsafe.Add(a, _consts[74]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(L)
	if K&4 != 0 {
		goto i
	}
	C = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = C
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	o = Fn2607(m, b+16, b)
	a = m.M
	if o == 2 {
		goto k
	}
	p = o
l:
	e = base.F64_convert_i32_s(p)
	goto a
i:
	C = float64(16)
	goto j
k:
	p = 0
	goto l
h:
	j = q
m:
	r = b + 48
	N = 0
	O = m.G0
	c = O - 64
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, _consts[73]))
	t = j
n:
	D = float64(0)
	g = s + base.I32_trunc_sat_f64_u(T) + t*24
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch P + -4 {
	case 0:
		goto o
	default:
		d = D
	case 2, 5:
		goto p
	case 4:
		goto q
	}
b:
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(r))) = d
	m.G0 = c + 64
	G = float64(0)
	W = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(W, G) != 0 {
		e = G
		goto a
	}
	X = *(*float64)(unsafe.Add(a, _consts[73]))
	z = *(*int32)(unsafe.Add(a, uint32(l+j*24+base.I32_trunc_sat_f64_u(X))+16))
	if z != -1 {
		j = z
		goto m
	}
	e = float64(1)
	goto a
r:
	d = D
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if y != -1 {
		t = y
		goto n
	}
	goto r
q:
	w = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if w != -1 {
		goto s
	}
	d = float64(1)
	goto b
o:
	Q = *(*int32)(unsafe.Add(a, _consts[74]))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(R)
	if Q&4 != 0 {
		goto t
	}
	E = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = E
	i = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = i
	aa = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c))) = ab
	u = Fn2607(m, c+16, c)
	a = m.M
	if u == 2 {
		goto v
	}
	v = u
w:
	d = base.F64_convert_i32_s(v)
	goto b
t:
	E = float64(16)
	goto u
v:
	v = 0
	goto w
s:
	k = w
x:
	Fn1175(m, c+48, k)
	a = m.M
	F = float64(0)
	U = *(*float64)(unsafe.Add(a, uint32(c)+48))
	if base.F64_eq(U, F) != 0 {
		d = F
		goto b
	}
	V = *(*float64)(unsafe.Add(a, _consts[73]))
	x = *(*int32)(unsafe.Add(a, uint32(s+k*24+base.I32_trunc_sat_f64_u(V))+16))
	if x != -1 {
		k = x
		goto x
	}
	d = float64(1)
	goto b
}
func Fn1177(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, g, I, J, K, d, o, j, L, p, b, N, q, h, k, c int32
	var O, P, Q, R, S, T, U, e, r, l, V, W, s, t, X, Y int32
	var i, Z, u, v, w, x, aa, ab, n, ac, y, z, ad, ae, af, A int32
	var B, C, ag, D, E int32
	var f, F, ah, ai, aj, ak float64
	var G int64
	_, _, _ = K, X, Y
	H = m.G0
	g = H - 16
	m.G0 = g
	I = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if I&2 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	C = J
f:
	ag = 0
	D = Fn1018(m, 1, ag)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, _consts[73]))
	*(*int32)(unsafe.Add(a, uint32(C+D*24+base.I32_trunc_sat_f64_u(ak))+4)) = l0
	E = D
g:
	m.G0 = g + 16
	return E
e:
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[75]))
	o = (d + 1) << 3
	j = *(*int32)(unsafe.Add(a, _consts[76]))
	if o <= j {
		goto h
	}
	if j != 0 {
		goto i
	}
	f = float64(4096)
j:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(f)
k:
	b = p
l:
	if b < o {
		b = b << 1
		goto l
	}
	if uint32(b) < 8193 {
		goto m
	}
	N = Fn2503(m, b, 0)
	a = m.M
	e = N
a:
	r = 2147483647
	if uint32(e) < uint32(r) {
		goto n
	}
	l = r
o:
	F = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(F, float64(0)) != 0 {
		goto c
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[75]))
	s = W << 3
	if s == V {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, t+l, t+base.I32_trunc_sat_f64_u(F), s)
c:
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	X = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, _consts[76])) = b
h:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	ah = *(*float64)(unsafe.Add(a, _consts[77]))
	u = Z<<3 + base.I32_trunc_sat_f64_u(ah)
	v = 2147483647
	if uint32(u) < uint32(v) {
		goto p
	}
	w = v
q:
	x = i + w
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(x))) = l0
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[75]))
	n = 1
	*(*int32)(unsafe.Add(a, _consts[75])) = ab + n
	ac = *(*int32)(unsafe.Add(a, _consts[74]))
	y = Fn1178(m, d, n, base.B2i32(ac&144 == aa))
	a = m.M
	if n < y {
		goto d
	}
	ai = *(*float64)(unsafe.Add(a, _consts[77]))
	z = i + base.I32_trunc_sat_f64_u(ai) + d<<3
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	if ad != l0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if ae == l0 {
		goto r
	}
d:
	af = 0
	A = Fn1018(m, 2, af)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, _consts[73]))
	B = i + A*24 + base.I32_trunc_sat_f64_u(aj)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	E = A
	goto g
b:
	L = Fn2490(m, f)
	a = m.M
	p = L
	goto k
i:
	f = base.F64_convert_i32_s(j)
	goto j
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[61]))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[9]))))
	k = q * 12
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[11])))
	if uint32(O) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10]))) = c + h
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[12]))
	R = 254
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>4)))) = uint8(R)
	if h == P {
		e = c
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, T+c, S, h)
	e = c
	goto a
s:
	U = Fn2503(m, h, 0)
	a = m.M
	e = U
	goto a
n:
	l = e
	goto o
p:
	w = u
	goto q
r:
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	C = i
	goto f
}
func Fn1181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	q = *(*int32)(unsafe.Add(a, _consts[75]))
	if l1 < 1 {
		o = an
		x = q
		goto c
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	a1 = *(*float64)(unsafe.Add(a, _consts[77]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[75]))
	G = (ar + 1) << 3
	t = *(*int32)(unsafe.Add(a, _consts[76]))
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
	at = Fn2503(m, b, 0)
	a = m.M
	g = at
a:
	J = 2147483647
	if uint32(g) < uint32(J) {
		goto p
	}
	v = J
q:
	ah = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(ah, float64(0)) != 0 {
		goto e
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[75]))
	K = aC << 3
	if K == aB {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, L+v, L+base.I32_trunc_sat_f64_u(ah), K)
e:
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	aD = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(v)
	*(*int32)(unsafe.Add(a, _consts[76])) = b
j:
	al = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = al
	*(*int64)(unsafe.Add(a, uint32(d))) = al
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[75]))
	ai = *(*float64)(unsafe.Add(a, _consts[77]))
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
	aH = *(*int32)(unsafe.Add(a, _consts[75]))
	S = aH + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = S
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
	aJ = *(*int32)(unsafe.Add(a, _consts[75]))
	V = (aJ + 1) << 3
	y = *(*int32)(unsafe.Add(a, _consts[76]))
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
	aL = Fn2503(m, c, 0)
	a = m.M
	h = aL
b:
	Y = 2147483647
	if uint32(h) < uint32(Y) {
		goto A
	}
	A = Y
B:
	ak = *(*float64)(unsafe.Add(a, _consts[77]))
	if base.F64_eq(ak, float64(0)) != 0 {
		goto g
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[75]))
	Z = aU << 3
	if Z == aT {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, aa+A, aa+base.I32_trunc_sat_f64_u(ak), Z)
g:
	*(*int64)(unsafe.Add(a, _consts[78])) = 195
	aV = 0
	*(*float64)(unsafe.Add(a, _consts[77])) = base.F64_convert_i32_u(A)
	*(*int32)(unsafe.Add(a, _consts[76])) = c
u:
	am = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = am
	*(*int64)(unsafe.Add(a, uint32(d))) = am
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[0]))
	aY = *(*int32)(unsafe.Add(a, _consts[75]))
	a2 = *(*float64)(unsafe.Add(a, _consts[77]))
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
	a0 = *(*int32)(unsafe.Add(a, _consts[75]))
	af = a0 + 1
	*(*int32)(unsafe.Add(a, _consts[75])) = af
	ag = af
t:
	m.G0 = d + 16
	return ag - q
d:
	as = Fn2490(m, i)
	a = m.M
	H = as
	goto m
k:
	i = base.F64_convert_i32_s(t)
	goto l
o:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[61]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[9]))))
	u = I * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	au = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	if uint32(au) <= uint32(e) {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = e + l
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	ax = 254
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(e)>>4)))) = uint8(ax)
	if l == av {
		g = e
		goto a
	}
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, az+e, ay, l)
	g = e
	goto a
E:
	aA = Fn2503(m, l, 0)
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
	aK = Fn2490(m, j)
	a = m.M
	W = aK
	goto x
v:
	j = base.F64_convert_i32_s(y)
	goto w
z:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[61]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[9]))))
	z = X * 12
	f = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	aM = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[11])))
	if uint32(aM) <= uint32(f) {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10]))) = f + p
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[12]))
	aP = 254
	*(*uint8)(unsafe.Add(a, uint32(aO+int32(uint32(f)>>4)))) = uint8(aP)
	if p == aN {
		h = f
		goto b
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aR+f, aQ, p)
	h = f
	goto b
F:
	aS = Fn2503(m, p, 0)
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
func Fn1214(m *base.Module, l0 int32, l1 int32) {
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
	r = *(*int32)(unsafe.Add(a, _consts[0]))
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
	Fn2501(m, 42, 4952)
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
	Fn1167(m, b+112, b+48, b+32)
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
	Fn1167(m, l0, b+16, b)
	a = m.M
	goto e
f:
	return
}
func Fn1218(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e float64
	var t, u, v, w, Q, k, R, S, x int64
	var T, U, V, W, y, z, X, A, B, Y, Z, aa, ab, ac, ad, l int32
	var ae, af, ag, n, ah, ai, C, aj, ak, al, am, b, D, an, ao, ap int32
	var i, f, E, c, F, g, G, d, o, j, h, aq, H, ar, as, at int32
	var p, q, r, I, s, au, J, K, av, L, N, O, P, aw, ax int32
	_, _, _ = am, an, aw
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	u = t + -1
	if 3 < uint64(u) {
		goto b
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto f
	}
	v = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(v) {
		goto g
	}
	w = v
h:
	k = w
c:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(V+l1)+16)) = k
	if l1 == U {
		goto a
	}
	W = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if y == W {
		goto a
	}
	z = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(y) {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	A = int32(uint32(l1) >> 5)
	B = X + A&134217472 + A&224
	R = *(*int64)(unsafe.Add(a, uint32(B)))
	S = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if R&(int64(1)<<(uint(base.I64_extend_i32_u(z))%64))&(S^-1) == 0 {
		goto j
	}
i:
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(l1)>>9)))) = uint8(Z)
j:
	aa = *(*int32)(unsafe.Add(a, _consts[12]))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+z))))
	switch ab + -246 {
	case 0, 2:
		goto a
	default:
	}
	ac = 248
	ad = *(*int32)(unsafe.Add(a, _consts[79]))
	l = int32(uint32(l1) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+l))))
	switch ae + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	if l1 == 0 {
		goto m
	}
	am = 0
	b = *(*int32)(unsafe.Add(a, _consts[80]))
	D = *(*int32)(unsafe.Add(a, _consts[81]))
	if b == D {
		goto n
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[82]))
	ap = *(*int32)(unsafe.Add(a, _consts[83]))
	L = b
	N = D
	O = ao
	P = ap
o:
	*(*int32)(unsafe.Add(a, uint32(P+(N+-1)&(L+O)<<2))) = l1
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*int32)(unsafe.Add(a, _consts[80])) = ax + 1
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	return
b:
	k = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto c
f:
	if base.F64_ge(e, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	Q = Fn2603(m, e)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto q
	}
	k = Q
	goto c
g:
	w = 9221120237041090560
	goto h
q:
	return
d:
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(l1)>>4)))) = uint8(ac)
	goto a
l:
	if l1&8191 != 0 {
		goto a
	}
	goto d
k:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[84]))
	n = ag + l*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if ah&8 == af {
		C = l
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(n)+8))
	C = ai
r:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	ak = base.I32_rem_u_s(l1-C<<13, aj)
	if ak == 0 {
		goto d
	}
	goto a
s:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if b != 0 {
		goto t
	}
	i = 64
u:
	f = Fn903(m, i<<2)
	a = m.M
	if f == 0 {
		goto s
	}
	E = 0
	c = *(*int32)(unsafe.Add(a, _consts[83]))
	if b == E {
		goto e
	}
	F = b & 3
	g = b + -1
	G = *(*int32)(unsafe.Add(a, _consts[82]))
	if uint32(b) < 4 {
		q = E
		goto v
	}
	d = f
	o = 0
w:
	j = G + o
	h = 2
	aq = *(*int32)(unsafe.Add(a, uint32(c+j&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(d))) = aq
	H = 4
	ar = *(*int32)(unsafe.Add(a, uint32(c+(j+1)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(d+H))) = ar
	as = *(*int32)(unsafe.Add(a, uint32(c+(j+h)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(d+8))) = as
	at = *(*int32)(unsafe.Add(a, uint32(c+(j+3)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = at
	p = o + H
	if b&-4 != p {
		d = d + 16
		o = p
		goto w
	}
	if F == 0 {
		goto e
	}
	q = p
v:
	r = q + G
	I = F
	s = f + q<<2
x:
	au = *(*int32)(unsafe.Add(a, uint32(c+r&g<<2)))
	*(*int32)(unsafe.Add(a, uint32(s))) = au
	J = I + -1
	if J != 0 {
		r = r + 1
		I = J
		s = s + 4
		goto x
	}
e:
	Fn905(m, c)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[81])) = i
	*(*int32)(unsafe.Add(a, _consts[83])) = f
	*(*int32)(unsafe.Add(a, _consts[82])) = K
	av = *(*int32)(unsafe.Add(a, _consts[80]))
	L = av
	N = i
	O = K
	P = f
	goto o
t:
	i = b << 1
	goto u
}
func Fn1221(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, h, w, i, f, x, y, z, j, A, c, k, B, l, g int32
	var C, D, E, F, G, H, I, J, K int32
	var L, N, O, P float64
	var n, d, o, p, q, r, e, s, t, u int64
	v = m.G0
	b = v - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto e
	}
	if h != 33 {
		goto f
	}
	w = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = i + base.I32_trunc_sat_f64_u(L)
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x == w {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if y != 0 {
		goto h
	}
g:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	A = m.G0
	c = A - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k == 6 {
		goto i
	}
	if k != 33 {
		goto j
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	g = l + base.I32_trunc_sat_f64_u(N)
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if C == B {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if D != 0 {
		goto l
	}
k:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	Fn1221(m, l0, c)
	a = m.M
c:
	m.G0 = c + 48
d:
	m.G0 = b + 48
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(I+base.I32_trunc_sat_f64_u(P))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[85]))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(K)>>4) & 1)
	goto d
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
h:
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+z)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		j = b + 32
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(b)))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(O))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[85]))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(int32(uint32(H)>>4) & 1)
	goto c
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
l:
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+E)))
	if e == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
}
func Fn1241(m *base.Module, l0 int32, l1 int32) {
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
	Fn1245(m, b+64, b+32)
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
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(b)+48))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(p))+4)))
	c = base.F64_convert_i32_u(w & 1)
	goto a
e:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn1129(m, b+48, b)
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
	s = Fn2487(m, b+16)
	a = m.M
	c = base.F64_convert_i32_u(base.B2i32(s == 0))
	goto a
g:
	j = f
	goto h
}
func Fn1269(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, g, d, h, i, s, t, u, j, v, w, x, k, y, z int32
	var A, l int32
	var B, C, n, D, E, o, c float64
	var p, F, G, H, I, J, K, L, e, f, q int64
	_ = t
	r = m.G0
	b = r - 64
	m.G0 = b
	B = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = B
d:
	d = base.I32_trunc_sat_f64_u(n)
	h = g + d
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if i&16 != 0 {
		goto e
	}
	s = i | 16
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(s)
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = u + 1
e:
	if d == base.I32_trunc_sat_f64_u(C) {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	j = base.I32_wrap_i64(p)
	if j == 7 {
		goto c
	}
	if j != 33 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	Fn1131(m, b+32, b+16)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	D = *(*float64)(unsafe.Add(a, uint32(b)+32))
	o = D
	e = I
g:
	if base.I32_wrap_i64(e) != 0 {
		c = o
		f = e
		goto h
	}
i:
	z = Fn1328(m)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	c = base.F64_convert_i32_u(z)
	f = 7
h:
	l = base.I32_trunc_sat_f64_u(c)
	if l == d {
		goto a
	}
	if f&4294967295 != 7 {
		goto a
	}
	if l == 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l1))) = c
	n = c
	goto d
j:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 64
	return
a:
	goto j
c:
	E = *(*float64)(unsafe.Add(a, uint32(b)+48))
	k = g + base.I32_trunc_sat_f64_u(E)
	L = int64(*(*uint8)(unsafe.Add(a, uint32(k)+5)))
	y = *(*int32)(unsafe.Add(a, uint32(k)+8))
	o = base.F64_convert_i32_s(y)
	e = L
	goto g
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	Fn1129(m, b+48, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if x != 7 {
		goto i
	}
	goto c
b:
	return
}
func Fn1280(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, u, b, h, f, v, w, x, i, j, y, z, c, k, g, A int32
	var B, C, l int32
	var D, E float64
	var n, d, o, p, F, G, H, q, e, r, s, I, J, K int64
	t = 0
	u = m.G0
	b = u - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = h + base.I32_trunc_sat_f64_u(D)
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if v == t {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if w != 0 {
		goto f
	}
e:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	j = base.I32_wrap_i64(p)
	if j == 33 {
		goto g
	}
	if j != 6 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	m.G0 = b + 48
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+x)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		i = b + 32
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto c
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	y = 0
	z = m.G0
	c = z - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	g = k + base.I32_trunc_sat_f64_u(E)
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == y {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if B != 0 {
		goto j
	}
i:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	I = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I
	l = base.I32_wrap_i64(s)
	if l == 33 {
		goto k
	}
	if l != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = c + 48
	goto c
j:
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	e = *(*int64)(unsafe.Add(a, uint32(k+C)))
	if e == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
k:
	J = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = K
	Fn1280(m, l0, c)
	a = m.M
	goto d
}
func Fn1283(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, v, b, i, g, w, x, y, j, k, f, z, A, c, l, h int32
	var B, C, D, n int32
	var E, F, G, H float64
	var o, d, p, q, I, J, K, r, e, s, t, L, N, O int64
	u = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = i + base.I32_trunc_sat_f64_u(E)
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == u {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x != 0 {
		goto f
	}
e:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
a:
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	k = base.I32_wrap_i64(q)
	if k == 33 {
		goto g
	}
	if k != 6 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4665034322607079424
c:
	m.G0 = b + 48
	return
f:
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+y)))
	if d == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		j = b + 32
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(j))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4665051914793123840
	goto c
g:
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	f = b + 32
	z = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(b)))
	h = l + base.I32_trunc_sat_f64_u(F)
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B == z {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C != 0 {
		goto j
	}
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = r
b:
	t = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t
	L = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = L
	n = base.I32_wrap_i64(t)
	if n == 33 {
		goto k
	}
	if n != 6 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
d:
	m.G0 = c + 48
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	H = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(H))
	goto c
j:
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(l+D)))
	if e == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = s
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = s
		goto b
	}
	if !(18444492273895866367 < uint64(e)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
		goto b
	}
	if e&4398046511104 != 0 {
		Fn2482(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto d
k:
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	Fn1283(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	G = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(G))
	goto d
}
func Fn1309(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[87]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[87])) = 1
	d = 4678141600721797120
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1129(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1310(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1516(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[88]))
	if p != 0 {
		goto c
	}
	q = Fn1311(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1148(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57544
a:
	return 0
}
func Fn1311(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[88]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[88])) = 1
	d = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1129(m, a+208, a+96)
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
	Fn1516(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4644477853214179328
	p = Fn1313(m)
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
	Fn1516(m, a+144, a+32, a+16, a, 0)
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
func Fn1320(m *base.Module) int32 {
	b := m.M
	var k, a, l, n, o, p, q, r int32
	var c, d, e, f, g, h, i, s, t, j, u, v, w, x, y int64
	k = m.G0
	a = k - 224
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[89]))
	if l != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[89])) = 1
	d = 4678148197791563776
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn1129(m, a+208, a+96)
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
	Fn1516(m, a+144, a+80, a+64, a+48, 10)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = 4644477853214179328
	p = Fn1321(m)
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
	Fn1516(m, a+144, a+32, a+16, a, 0)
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
func Fn1331(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[90]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[90])) = 1
	d = 4678154794861330432
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1129(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1332(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1516(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[88]))
	if p != 0 {
		goto c
	}
	q = Fn1311(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1148(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57640
a:
	return 0
}
func Fn1333(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[91]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[91])) = 1
	d = 4678155894372958208
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1129(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1334(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1516(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[88]))
	if p != 0 {
		goto c
	}
	q = Fn1311(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1148(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57648
a:
	return 0
}
func Fn1344(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[92]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[92])) = 1
	d = 4678161391931097088
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1129(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1345(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1516(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[88]))
	if p != 0 {
		goto c
	}
	q = Fn1311(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1148(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57688
a:
	return 0
}
func Fn1346(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[93]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[93])) = 1
	d = 4678162491442724864
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1129(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1347(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1516(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[88]))
	if p != 0 {
		goto c
	}
	q = Fn1311(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1148(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57696
a:
	return 0
}
func Fn1348(m *base.Module) int32 {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s int32
	var c, d, e, f, t, u, v, w, x, g, h, y, z int64
	_ = q
	i = m.G0
	a = i - 192
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	j = *(*int32)(unsafe.Add(b, _consts[94]))
	if j != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[94])) = 1
	d = 4678163590954352640
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	Fn1129(m, a+176, a+80)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4644477853214179328
	l = Fn1349(m)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(l)
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	t = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = x
	Fn1516(m, a+112, a+64, a+48, a+32, 0)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(b, _consts[88]))
	if p != 0 {
		goto c
	}
	q = Fn1311(m)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4678145998768308224
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	y = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = z
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	Fn1148(m, a+112, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	m.G0 = a + 192
	return 57704
a:
	return 0
}
func Fn1383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, f, F, G, aq, c, g, ar, as, at, r, au, H, s, j int32
	var av, aw, I, ax, ay, az, aA, J, K, t, k, aB, aC, aD, L, aE int32
	var d, h, aF, aG, aH, u, aI, N, v, l, aJ, aK, O, aL, aM, aN int32
	var aO, e, P, w, Q, R, x, n, b, S, T, U, y, V, W, X int32
	var aP float64
	var aQ, aR, Y, z, aS, aT, Z, aa, A, ab, B, ac, ad, o, ae, af int64
	var ag, aU, aV, aW, ah, C, aX, aY, ai, aj, D, ak, E, al, am, p int64
	var an, ao, ap, aZ int64
	_, _, _, _, _, _ = as, ax, aA, aG, aL, aO
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = base.I32_trunc_sat_f64_u(aP)
	f = *(*int32)(unsafe.Add(a, uint32(i+q)))
	F = f + 6
	if uint32(F) < 8193 {
		goto g
	}
	G = 195
	aq = m.G0
	c = aq - 32
	m.G0 = c
	g = F
b:
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	if ar != 0 {
		goto h
	}
	Fn2505(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i+e))) = f
	if f < 1 {
		goto i
	}
	P = 2147483647
	if uint32(q) < uint32(P) {
		goto j
	}
	w = P
k:
	Q = 2147483647
	if uint32(e) < uint32(Q) {
		goto l
	}
	R = Q
m:
	x = w
	n = R
n:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(i+4+x))))
	if 90 < uint32(b) {
		goto o
	}
	if 64 < uint32(b) {
		goto p
	}
	S = b
q:
	y = S
c:
	*(*uint8)(unsafe.Add(a, uint32(i+n)+4)) = uint8(y)
	V = n + 1
	if V < n {
		goto r
	}
	W = V
s:
	X = x + 1
	if X < w+f {
		x = X
		n = W
		goto n
	}
i:
	return
g:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[61]))))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[9]))))
	t = J * 12
	k = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	aB = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	if uint32(aB) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = k + K
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	aD = 195
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(k)>>4)))) = uint8(aD)
	e = k
	goto a
u:
	e = I
	goto a
v:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ay
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	aU = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aU) >> 20)
	az = *(*int32)(unsafe.Add(a, _consts[63]))
	aA = Fn2475(m, az, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = c + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = j + H
	aw = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aw+int32(uint32(j)>>4)))) = uint8(G)
	I = j
	goto d
h:
	as = 0
	aQ = *(*int64)(unsafe.Add(a, _consts[64]))
	aR = *(*int64)(unsafe.Add(a, _consts[65]))
	Y = aQ + aR
	z = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aS = *(*int64)(unsafe.Add(a, _consts[67]))
	if aS < 51 {
		B = z
		goto x
	}
	aT = *(*int64)(unsafe.Add(a, _consts[68]))
	Z = aT << 1
	aa = 134217728
	if Z < aa {
		goto y
	}
	A = aa
z:
	if z < A {
		goto A
	}
	ab = z
B:
	B = ab
x:
	ac = 134217728
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(ad) < uint64(ac) {
		goto C
	}
	o = 0
D:
	ae = 1048576
	if uint64(ae) < uint64(o) {
		goto E
	}
	af = ae
F:
	if uint64(o) < uint64(B) {
		goto G
	}
	ag = B
H:
	if Y < ag {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, Y)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	at = Fn2525(m, g, G)
	a = m.M
	I = at
	goto d
y:
	A = Z
	goto z
A:
	ab = A
	goto B
C:
	o = int64(uint64(ac-ad) >> 2)
	goto D
E:
	af = o
	goto F
G:
	ag = af
	goto H
J:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[61]))))
	au = Fn2523(m, r)
	a = m.M
	if au == 0 {
		goto v
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[9]))))
	s = r * 12
	j = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	av = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	if uint32(av) <= uint32(j) {
		g = H
		goto b
	}
	goto w
t:
	L = 195
	aE = m.G0
	d = aE - 32
	m.G0 = d
	h = K
e:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	if aF != 0 {
		goto K
	}
	Fn2505(m)
	a = m.M
	goto e
L:
	e = O
	goto a
M:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aM
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	aZ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aZ) >> 20)
	aN = *(*int32)(unsafe.Add(a, _consts[63]))
	aO = Fn2475(m, aN, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = d + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = l + N
	aK = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(l)>>4)))) = uint8(L)
	O = l
	goto f
K:
	aG = 0
	aV = *(*int64)(unsafe.Add(a, _consts[64]))
	aW = *(*int64)(unsafe.Add(a, _consts[65]))
	ah = aV + aW
	C = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aX = *(*int64)(unsafe.Add(a, _consts[67]))
	if aX < 51 {
		E = C
		goto O
	}
	aY = *(*int64)(unsafe.Add(a, _consts[68]))
	ai = aY << 1
	aj = 134217728
	if ai < aj {
		goto P
	}
	D = aj
Q:
	if C < D {
		goto R
	}
	ak = C
S:
	E = ak
O:
	al = 134217728
	am = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(am) < uint64(al) {
		goto T
	}
	p = 0
U:
	an = 1048576
	if uint64(an) < uint64(p) {
		goto V
	}
	ao = an
W:
	if uint64(p) < uint64(E) {
		goto X
	}
	ap = E
Y:
	if ah < ap {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, ah)
	a = m.M
Z:
	if uint32(h) < 8193 {
		goto aa
	}
	aH = Fn2525(m, h, L)
	a = m.M
	O = aH
	goto f
P:
	D = ai
	goto Q
R:
	ak = D
	goto S
T:
	p = int64(uint64(al-am) >> 2)
	goto U
V:
	ao = p
	goto W
X:
	ap = ao
	goto Y
aa:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[61]))))
	aI = Fn2523(m, u)
	a = m.M
	if aI == 0 {
		goto M
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[9]))))
	v = u * 12
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	aJ = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	if uint32(aJ) <= uint32(l) {
		h = N
		goto e
	}
	goto N
j:
	w = q
	goto k
l:
	R = e
	goto m
o:
	if uint32(b) < 192 {
		y = b
		goto c
	}
	if b != 215 {
		goto ab
	}
	T = b
ac:
	if uint32(b) < 223 {
		goto ad
	}
	U = b
ae:
	y = U
	goto c
p:
	S = b + 32
	goto q
ab:
	T = b + 32
	goto ac
ad:
	U = T
	goto ae
r:
	W = 2147483647
	goto s
}
func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	n = Fn1376(m, b+96)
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
	f = Fn1377(m, b+80, b+64, b+48)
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
	Fn2501(m, 42, 36936)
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
	Fn1394(m, b+128, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn1414(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t int32
	var c, u, v, e, w, g, x, h, i, f, j int64
	var y, d, k float64
	_, _ = n, q
	l = m.G0
	b = l - 16
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, _consts[95]))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int64)(unsafe.Add(a, uint32(o+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[95])) = u
	Fn1415(m, b, l1)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	k = base.F64_reinterpret_i64(c)
e:
	h = base.I64_reinterpret_f64(k)
	if 18444492273895866367 < uint64(h) {
		goto f
	}
	i = h
g:
	f = i
c:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	*(*int64)(unsafe.Add(a, _consts[95])) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	m.G0 = b + 16
	return
d:
	if c&4398046511104 == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	d = y
	e = v
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int64)(unsafe.Add(a, uint32(r+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[95])) = w
	Fn1415(m, b, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	g = e + -1
	if 3 < uint64(g) {
		goto b
	}
	switch base.I32_wrap_i64(g) {
	default:
		k = d
		goto e
	case 1, 2:
		goto b
	case 3:
		goto j
	}
a:
	return
h:
	d = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	e = int64(uint64(c)>>43) & 255
	goto i
b:
	f = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto c
j:
	if base.F64_ge(d, float64(0)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
k:
	x = Fn2603(m, d)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = x
	goto c
f:
	i = 9221120237041090560
	goto g
}
func Fn1434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, g, q, r int32
	var s, c float64
	var t, u, h, v, w, x, y, z, i, A, B, C, D, E int64
	j = m.G0
	b = j - 144
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto c
	}
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	n = Fn1376(m, b+96)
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
	f = Fn1377(m, b+80, b+64, b+48)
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
	Fn2501(m, 42, 36880)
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
	Fn1394(m, b+128, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	c = float64(1)
	goto b
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, f, p, g, h, q, r, i, s, t, u int32
	var v, w, j, k, d float64
	var x, y, l, z, A, B, C, D int64
	n = m.G0
	b = n - 96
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
	m.G0 = b + 96
	return
d:
	Fn2501(m, 42, 3928)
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
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 12
	f = base.I32_trunc_sat_f64_u(w)
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(f)
	j = float64(0)
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+f)+8))
	if h == p {
		d = j
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	q = Fn1376(m, b+48)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_s(q)
	A = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	i = Fn1377(m, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	if i == -1 {
		d = j
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if t != 0 {
		goto g
	}
	k = float64(0)
h:
	d = k
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto f
a:
	return
g:
	k = float64(1)
	goto h
}
func Fn1480(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, b, z, l, A, n, u, S, T, U, B, V, C, D int32
	var E, W, o, v, w, p, q, F, c, d, x, j, r, X, e, G float64
	var Y, H, Z, aa, y, k, s, ab, f, I, ac, J, ad, ae, af, g float64
	var K, ag, L, ah, ai, h, t, N float64
	var i, O, P, aj, ak, al, am, an int64
	Q = 0
	E = float64(0)
	R = m.G0
	b = R - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = z + base.I32_trunc_sat_f64_u(W)
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if A < 1 {
		N = E
		goto e
	}
	n = Q
	o = E
	u = z
f:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(S) <= uint32(n) {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(T) <= uint32(n) {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)+4))
	i = *(*int64)(unsafe.Add(a, uint32(u+U)))
	if i == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(i) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	aj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	if base.I32_wrap_i64(P) != 1 {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
i:
	v = *(*float64)(unsafe.Add(a, uint32(b)+16))
	w = math.Float64frombits(uint64(0x7ff0000000000000))
	p = base.F64_abs(o)
	if base.F64_eq(p, w) != 0 {
		h = w
		goto a
	}
	q = base.F64_abs(v)
	if base.F64_eq(q, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		h = w
		goto a
	}
	F = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_ne(o, o) != 0 {
		h = F
		goto a
	}
	if base.F64_ne(v, v) != 0 {
		h = F
		goto a
	}
	C = base.F64_gt(q, p)
	if C != 0 {
		goto j
	}
	c = p
k:
	if C != 0 {
		goto l
	}
	d = q
m:
	if base.F64_eq(d, float64(0)) != 0 {
		h = c
		goto a
	}
	if base.F64_eq(base.F64_sub(c, d), c) != 0 {
		h = c
		goto a
	}
	if base.F64_gt(c, float64(9.480751908109176e+153)) == 0 {
		goto n
	}
	x = float64(4.6841138145405905e-170)
	j = base.F64_mul(c, x)
	r = base.F64_mul(d, x)
	X = Fn878(m, j, j, base.F64_mul(r, r))
	a = m.M
	e = base.F64_sqrt(X)
	G = base.F64_mul(e, e)
	Y = Fn878(m, e, e, base.F64_neg(G))
	a = m.M
	H = base.F64_mul(j, j)
	Z = Fn878(m, base.F64_neg(r), r, base.F64_sub(G, H))
	a = m.M
	aa = Fn878(m, j, j, base.F64_neg(H))
	a = m.M
	t = base.F64_div(base.F64_sub(e, base.F64_div(base.F64_sub(base.F64_add(Y, Z), aa), base.F64_add(e, e))), x)
d:
	D = n + 1
	if A != D {
		n = D
		o = t
		u = u + 8
		goto f
	}
	N = t
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = N
	m.G0 = b + 48
	return
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	goto c
g:
	if i&4398046511104 != 0 {
		B = b + 16
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto c
h:
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn989(m, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		goto i
	}
	return
a:
	t = h
	goto d
j:
	c = q
	goto k
l:
	d = p
	goto m
n:
	if base.F64_lt(d, float64(1.4916681462400413e-154)) != 0 {
		y = float64(4.6841138145405905e-170)
		k = base.F64_div(c, y)
		s = base.F64_div(d, y)
		ab = Fn878(m, k, k, base.F64_mul(s, s))
		a = m.M
		f = base.F64_sqrt(ab)
		I = base.F64_mul(f, f)
		ac = Fn878(m, f, f, base.F64_neg(I))
		a = m.M
		J = base.F64_mul(k, k)
		ad = Fn878(m, base.F64_neg(s), s, base.F64_sub(I, J))
		a = m.M
		ae = Fn878(m, k, k, base.F64_neg(J))
		a = m.M
		t = base.F64_mul(base.F64_sub(f, base.F64_div(base.F64_sub(base.F64_add(ac, ad), ae), base.F64_add(f, f))), y)
		goto d
	}
	af = Fn878(m, c, c, base.F64_mul(d, d))
	a = m.M
	g = base.F64_sqrt(af)
	K = base.F64_mul(g, g)
	ag = Fn878(m, g, g, base.F64_neg(K))
	a = m.M
	L = base.F64_mul(c, c)
	ah = Fn878(m, base.F64_neg(d), d, base.F64_sub(K, L))
	a = m.M
	ai = Fn878(m, c, c, base.F64_neg(L))
	a = m.M
	h = base.F64_sub(g, base.F64_div(base.F64_sub(base.F64_add(ag, ah), ai), base.F64_add(g, g)))
	goto a
}
func Fn1481(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, e, u, v, f, i, j, k, l int32
	var w, x, y, z, A, B, C, D, E, F int64
	var c, d, n, g, o, p, h, q float64
	r = m.G0
	b = r - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if w == 1 {
		e = l1
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 1 {
		goto c
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	e = b + 32
a:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if B == 1 {
		f = l2
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u != 1 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	f = b + 32
b:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(l * j)
	m.G0 = b + 48
	return
c:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn989(m, b+32, b+16)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		e = b + 32
		goto a
	}
i:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	Fn989(m, b+32, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto i
	}
	f = b + 32
	goto b
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		i = 0
		goto j
	}
	n = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), n)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto k
	}
	o = g
l:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(o))
j:
	j = i
	goto f
k:
	o = base.F64_add(g, n)
	goto l
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		k = 0
		goto m
	}
	p = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), p)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	q = h
o:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
m:
	l = k
	goto h
n:
	q = base.F64_add(h, p)
	goto o
}
func Fn1495(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, e, f, d, r, s, t, g, u, v, w int32
	var x float64
	var h, c, i, j, k, l, n int64
	o = m.G0
	b = o - 64
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if p != 51 {
		goto c
	}
	q = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(x)
	d = e + f
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if r == q {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if s != 0 {
		goto e
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
a:
	j = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	u = Fn2607(m, b+16, b)
	a = m.M
	switch u {
	case 0, 2:
		goto f
	default:
	}
	Fn2501(m, 42, 42624)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2501(m, 42, 42560)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+t)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		g = b + 48
		*(*int64)(unsafe.Add(a, uint32(g)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(g))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
	m.G0 = b + 64
	return
b:
	return
}
func Fn1501(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n int32
	var c, d, e, o, p, q, r, f, g, s, t, u, v, w, x, y int64
	var z, A int64
	h = m.G0
	b = h - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1127(m, b+128, b+80, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	f = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1127(m, b+128, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = v
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 5 {
		goto b
	}
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if w != 5 {
		goto c
	}
b:
	Fn2501(m, 42, 56632)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn2604(m, l0, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	m.G0 = b + 144
	return
}
func Fn1505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, l, d, z, h, i, e, n, o, p, q, f, j, g, A, r int32
	var c, s, t, B, u, v, C, w, k, D, E int32
	var F, b float64
	var x int64
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = l + base.I32_trunc_sat_f64_u(F)
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	h = l + z
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+19)))
	e = i & 31
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	o = int32(1) << (uint(i) % 32)
	if o < 16 {
		f = y
		goto b
	}
	if 15 < uint32(e) {
		goto d
	}
	b = base.F64_convert_i32_u(int32(5) << (uint(e) % 32))
e:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto c
	}
	f = base.I32_trunc_sat_f64_s(b)
b:
	j = int32(int64(h) + int64(int32(20)<<(uint(i)%32)))
	if f == 0 {
		goto f
	}
	base.MemoryFill(m, j, int32(0), f)
f:
	if n < 1 {
		goto g
	}
	g = 0
h:
	A = *(*int32)(unsafe.Add(a, uint32(h+g*20)))
	r = A
i:
	c = r & int32(int64(int32(2)<<(uint(e)%32))+int64(int32(-1)))
	if o < 32769 {
		goto j
	}
	s = 2
	t = j + int32(uint32(c)>>(uint(s)%32))*20 + c<<(uint(s)%32)&12
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	if B != 0 {
		goto a
	}
	u = g + 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	k = u
k:
	if k != n {
		g = k
		goto h
	}
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	D = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	E = D & 223
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(E)
	return
c:
	if base.F64_lt(b, float64(0)) != 0 {
		goto l
	}
	p = 2147483647
m:
	if base.F64_ne(b, b) != 0 {
		goto n
	}
	q = p
o:
	f = q
	goto b
d:
	b = base.F64_convert_i32_s(int32(10) << (uint(e) % 32))
	goto e
l:
	p = -2147483648
	goto m
n:
	q = 0
	goto o
p:
	w = g + 1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	k = w
	goto k
a:
	r = c + 1
	goto i
j:
	v = j + c>>3*20 + c<<1&14
	C = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if C == 0 {
		goto p
	}
	goto a
	goto a
}
func Fn1532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[79]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, n, c, e, o, p, f, g, h, i, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I float64
	j = m.G0
	b = j - 96
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 9 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 == 67 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t&4294967167 != 67 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
e:
	y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = z
c:
	d = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = n + base.I32_trunc_sat_f64_u(I)
	e = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if o == d {
		goto f
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn1193(m, l0, b+48, b+32, 0, e)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
g:
	m.G0 = b + 96
	return
b:
	Fn2501(m, 42, 30752)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn982(m, b+80, b+64)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto e
	}
a:
	return
f:
	if e&33 == 0 {
		i = d
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = 0
	if g < f {
		goto i
	}
	h = g
j:
	i = h
h:
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1014(m, l0, b+16, b, 0, i)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
i:
	h = f
	goto j
}
func Fn1554(m *base.Module, l0 float64, l1 float64) float64 {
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
	W = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[96])))
	X = *(*float64)(unsafe.Add(j, uint32(E)+uint32(_consts[97])))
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
		Y = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[98])))
		return Y
	}
	ab = *(*float64)(unsafe.Add(j, uint32(r<<3)+uint32(_consts[99])))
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
	Z = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[96])))
	aa = *(*float64)(unsafe.Add(j, uint32(G)+uint32(_consts[97])))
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
func Fn1559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, j, f, k, v, l, n, w, x, y int32
	var z, b, o, g, p, A, B, d, h, q, r, e, s, t, i float64
	var C, D int64
	u = m.G0
	c = u - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = base.I32_trunc_sat_f64_u(z)
	k = *(*int32)(unsafe.Add(a, uint32(j+f)))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto a
	}
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(b, float64(0)) == 0 {
		goto a
	}
	if base.F64_lt(b, base.F64_convert_i32_s(k)) == 0 {
		goto a
	}
	if base.F64_lt(base.F64_abs(b), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(b))
e:
	t = base.F64_add(base.F64_convert_i32_u(f), base.F64_convert_i32_s(n))
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(t))+4)))
	i = base.F64_convert_i32_u(y)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 32
	return
a:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 1 {
		goto g
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = A
h:
	h = float64(0)
	if base.F64_gt(d, h)|base.F64_lt(d, h) != 1 {
		e = h
		goto b
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto i
	}
	e = d
b:
	s = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(e, float64(0)) != 0 {
		i = s
		goto c
	}
	if base.F64_ge(e, base.F64_convert_i32_s(k)) != 0 {
		i = s
		goto c
	}
	t = base.F64_add(e, base.F64_convert_i32_u(f))
	goto f
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(b)&9223372036854775807 {
		l = 0
		goto j
	}
	o = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(b, base.F64_mul(base.F64_trunc(base.F64_mul(b, float64(2.3283064365386963e-10))), o)), b)
	if base.F64_lt(g, float64(0)) != 0 {
		goto k
	}
	p = g
l:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(p))
j:
	n = l
	goto e
k:
	p = base.F64_add(g, o)
	goto l
g:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = D
	Fn989(m, c+16, c)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		B = *(*float64)(unsafe.Add(a, uint32(c)+16))
		d = B
		goto h
	}
	return
i:
	q = float64(0)
	r = base.F64_trunc(d)
	if base.F64_eq(r, q) != 0 {
		e = q
		goto b
	}
	e = r
	goto b
}
func Fn1563(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, d, f, g, h, c, i, j, k int32
	var l float64
	var n, o, p, q, r, s, t, u, v, w int64
	e = m.G0
	b = e - 112
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto a
	}
	if d < 6 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(l) == 0) != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	f = Fn2593(m, b+64, 240, 6)
	a = m.M
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	g = Fn2593(m, b+48, 30496, 7)
	a = m.M
	if f|g == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4642648265865560064
	c = b + 96
d:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 195
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn1564(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	m.G0 = b + 112
	return
e:
	Fn2501(m, 42, 40088)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn2501(m, 42, 40024)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	h = Fn2593(m, b+32, 2784, 6)
	a = m.M
	if h == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4658340495817179136
	c = b + 80
	goto d
b:
	return
}
func Fn1565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, h, i, c, j, k, l, n, o, p int64
	var q, b, f, g, r, s, t int32
	var u float64
	d = 0
	q = m.G0
	b = q - 112
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 6 {
		goto c
	}
	if f != 33 {
		goto d
	}
c:
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if e == 0 {
		goto e
	}
	if e != 7 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(u) != 0 {
		goto a
	}
e:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100]))) = 2
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))) = 4504424261091328
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 72
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4697255167261671424
f:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn2446(m, l0, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = b + 112
	return
d:
	Fn2501(m, 42, 33256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	Fn1036(m, b+96, b+64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto f
	}
b:
	return
}
func Fn1586(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, c, w, j, k, x, l, n, y, z, A, B, C, D int32
	var e, E, F, G, f, H, I, o, J, K, L, N, p, q, O, r int32
	var s, P, Q, R, t, S, T, g, U, V, W, h, X, Y, u, Z int32
	var aa, ab int32
	var ac float64
	var ad, ae, af, ag, v int64
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ac)
	d = i + b
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	if b == 0 {
		goto a
	}
	N = 0
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if p == N {
		goto a
	}
	q = int32(uint32(b) >> 4)
	if uint32(b) < uint32(p) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	r = int32(uint32(b) >> 5)
	s = O + r&134217472 + r&224
	af = *(*int64)(unsafe.Add(a, uint32(s)))
	ag = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if af&(int64(1)<<(uint(base.I64_extend_i32_u(q))%64))&(ag^-1) == 0 {
		goto h
	}
g:
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(b)>>9)))) = uint8(Q)
h:
	R = *(*int32)(unsafe.Add(a, _consts[12]))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(R+q))))
	if t == 32 {
		goto a
	}
	if t == 246 {
		goto a
	}
	S = 32
	T = *(*int32)(unsafe.Add(a, _consts[79]))
	g = int32(uint32(b) >> 13)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+g))))
	switch U + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	return
f:
	*(*int32)(unsafe.Add(a, uint32(i+c)+24)) = l2
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if j == w {
		goto b
	}
	k = int32(uint32(c) >> 4)
	if uint32(c) < uint32(j) {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	l = int32(uint32(c) >> 5)
	n = x + l&134217472 + l&224
	ad = *(*int64)(unsafe.Add(a, uint32(n)))
	ae = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if ad&(int64(1)<<(uint(base.I64_extend_i32_u(k))%64))&(ae^-1) == 0 {
		goto l
	}
k:
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(c)>>9)))) = uint8(z)
l:
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+k))))
	switch B + -246 {
	case 0, 2:
		goto b
	default:
	}
	C = 248
	D = *(*int32)(unsafe.Add(a, _consts[79]))
	e = int32(uint32(c) >> 13)
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+e))))
	switch E + -1 {
	case 0:
		goto m
	case 1:
		goto n
	default:
	}
c:
	goto b
d:
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(c)>>4)))) = uint8(C)
	goto c
n:
	if c&8191 != 0 {
		goto c
	}
	goto d
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[84]))
	f = G + e*12
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	if H&8 == F {
		o = e
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)+8))
	o = I
o:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = base.I32_rem_u_s(c-o<<13, J)
	if K == 0 {
		goto d
	}
	goto c
e:
	ab = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>4)))) = uint8(S)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto e
i:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[84]))
	h = W + g*12
	X = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if X&8 == V {
		u = g
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	u = Y
p:
	Z = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	aa = base.I32_rem_u_s(b-u<<13, Z)
	if aa == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn1589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aD, q, aE, K, aF, L, N, O, P, Q, R, S, T, aG, U, r int32
	var s, V, t, u, aH, h, v, aI, aJ, W, X, i, Y, w, aK, x int32
	var aL, Z, j, y, aa, ab, ac, k, ad, ae, af, ag, z, l, n, ah int32
	var ai, A, aj, ak, o, aM, d int32
	var aN, b, e, al, am, f, an float64
	var g, B, c, ao, ap, aq, ar, as, at, au, av, aw, ax, ay, C, D int64
	var E, F, az, aA, G, H, p, I, aB, J, aC int64
	_, _, _ = aE, aF, aH
	aD = m.G0
	q = aD - 16
	m.G0 = q
	Fn1027(m, q, l0)
	a = m.M
	aE = base.B2i32(l0 == 2)
	if l0 == 2 {
		goto i
	}
	K = 17000080
j:
	aF = base.B2i32(l0 == 1)
	if l0 == 1 {
		goto k
	}
	L = K
l:
	if l0 != 0 {
		goto m
	}
	N = 17000032
n:
	aN = *(*float64)(unsafe.Add(a, uint32(N)))
	O = base.I32_trunc_sat_f64_u(aN)
	if l0 == 2 {
		goto o
	}
	P = 17000928
p:
	if l0 == 1 {
		goto q
	}
	Q = P
r:
	if l0 != 0 {
		goto s
	}
	R = 17000916
t:
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = S + -1
	if T < 1 {
		goto u
	}
	aG = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	r = aG
	s = T
v:
	V = 1
	t = int32(uint32(s+r+V) >> (uint(V) % 32))
	u = *(*int32)(unsafe.Add(a, uint32(U+O+t<<4)))
	aH = base.B2i32(l1 < u)
	if l1 < u {
		goto w
	}
	h = t
x:
	if l1 < u {
		goto y
	}
	v = s
z:
	if h < v {
		r = h
		s = v
		goto v
	}
	W = h << 4
	X = U
A:
	i = X + O + W
	Y = *(*int32)(unsafe.Add(a, uint32(i)))
	if l1 < Y {
		d = l1
		goto a
	}
	w = l1 - Y
	b = base.F64_convert_i32_s(w)
	aK = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	e = base.F64_convert_i32_s(x)
	if w < 1 {
		goto c
	}
	if x < 1 {
		goto c
	}
	aL = base.I32_rem_u_s(w, x)
	an = base.F64_convert_i32_u(aL)
B:
	if base.F64_ne(an, float64(0)) != 0 {
		d = l1
		goto a
	}
	if base.F64_ge(base.F64_div(b, e), base.F64_convert_i32_s(aK)) != 0 {
		d = l1
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = aM + l1
a:
	m.G0 = q + 16
	return d
i:
	K = 17000064
	goto j
k:
	L = 17000048
	goto l
m:
	N = L
	goto n
u:
	if S == 0 {
		d = l1
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[0]))
	W = aI
	X = aJ
	goto A
o:
	P = 17000924
	goto p
q:
	Q = 17000920
	goto r
s:
	R = Q
	goto t
w:
	h = r
	goto x
y:
	v = t + -1
	goto z
c:
	g = base.I64_reinterpret_f64(e)
	B = g << 1
	if B == 0 {
		goto d
	}
	if base.F64_ne(e, e) != 0 {
		goto d
	}
	c = base.I64_reinterpret_f64(b)
	Z = 2047
	j = base.I32_wrap_i64(int64(uint64(c)>>52)) & Z
	if j != Z {
		goto C
	}
d:
	al = base.F64_mul(b, e)
	f = base.F64_div(al, al)
b:
	an = f
	goto B
C:
	ao = c << 1
	if uint64(B) < uint64(ao) {
		goto D
	}
	if ao == B {
		goto E
	}
	am = b
F:
	f = am
	goto b
D:
	y = base.I32_wrap_i64(int64(uint64(g)>>52)) & 2047
	if j != 0 {
		goto G
	}
	aa = 0
	ap = c << 12
	if ap < 0 {
		k = aa
		goto H
	}
	aq = ap
	ab = aa
I:
	ac = ab + -1
	ar = aq << 1
	if -1 < ar {
		aq = ar
		ab = ac
		goto I
	}
	k = ac
H:
	as = c << (uint(base.I64_extend_i32_u(1-k)) % 64)
	if y != 0 {
		au = as
		ad = k
		goto e
	}
	av = as
	ae = k
J:
	aw = g << 12
	if 0 <= aw {
		goto K
	}
	z = 0
L:
	C = g << (uint(base.I64_extend_i32_u(1-z)) % 64)
	D = av
	l = ae
	n = z
M:
	if l <= n {
		G = D
		A = l
		goto f
	}
	E = D
	ah = l
N:
	F = E - C
	if F <= -1 {
		az = E
		goto g
	}
	if F != 0 {
		az = F
		goto g
	}
	f = base.F64_mul(b, float64(0))
	goto b
E:
	am = base.F64_mul(b, float64(0))
	goto F
e:
	C = g&4503599627370495 | 4503599627370496
	D = au
	l = ad
	n = y
	goto M
G:
	at = c&4503599627370495 | 4503599627370496
	if y == 0 {
		av = at
		ae = j
		goto J
	}
	au = at
	ad = j
	goto e
K:
	ax = aw
	af = 0
O:
	ag = af + -1
	ay = ax << 1
	if -1 < ay {
		ax = ay
		af = ag
		goto O
	}
	z = ag
	goto L
f:
	H = G - C
	if H <= -1 {
		p = G
		goto h
	}
	if H != 0 {
		p = H
		goto h
	}
	f = base.F64_mul(b, float64(0))
	goto b
P:
	G = aA
	A = n
	goto f
g:
	aA = az << 1
	ai = ah + -1
	if n < ai {
		E = aA
		ah = ai
		goto N
	}
	goto P
h:
	if 4503599627370495 < uint64(p) {
		J = p
		o = A
		goto Q
	}
	I = p
	aj = A
R:
	ak = aj + -1
	aB = I << 1
	if uint64(I) < 2251799813685248 {
		I = aB
		aj = ak
		goto R
	}
	J = aB
	o = ak
Q:
	if o <= 0 {
		goto S
	}
	aC = J + -4503599627370496 | base.I64_extend_i32_u(o)<<52
T:
	f = base.F64_reinterpret_i64(aC | c&int64(-9223372036854775807-1))
	goto b
S:
	aC = int64(uint64(J) >> (uint(base.I64_extend_i32_u(1-o)) % 64))
	goto T
}
func Fn1591(m *base.Module, l0 int32) int32 {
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
func Fn1635(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, O, P, f, s, Q, R, t, g, S, T, U, V, u, d int32
	var W, v, w, X, h, o, i, x, k, l, Y, b, y, p, q, z int32
	var Z, aa, A, B, C, D, n, ab, E, F, ac, G, H, ad, j, e int32
	var I, J, r, K, L int32
	N = m.G0
	c = N - 16
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if O&1 != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[102])))
	if P&1 != 0 {
		goto b
	}
	f = 3
f:
	s = Fn1047(m, f, c+8)
	a = m.M
	if s == 0 {
		goto g
	}
	if s != 8 {
		goto c
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[102])) = uint8(Q)
b:
	m.G0 = c + 16
	u = l0 + -1
h:
	d = u + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if W == 47 {
		u = d
		goto h
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[103]))
	if w == v {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[104]))
	h = v
	o = w
	i = -1
j:
	x = X + o<<3
	k = *(*int32)(unsafe.Add(a, uint32(x+-8)))
	l = 0
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k+l))))
	if Y != 0 {
		l = l + 1
		goto k
	}
	b = l + 0
	if i == -1 {
		goto l
	}
	if uint32(b) <= uint32(h) {
		j = h
		e = i
		goto a
	}
l:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if b != 0 {
		goto m
	}
	if y&255 != 47 {
		goto d
	}
m:
	if b == 0 {
		goto n
	}
	p = d
	q = k
	z = b
o:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	A = Z - aa
	if A != 0 {
		D = A
		goto p
	}
	B = 1
	C = z + -1
	if C != 0 {
		p = p + B
		q = q + B
		z = C
		goto o
	}
n:
	D = 0
p:
	if D != 0 {
		j = h
		e = i
		goto a
	}
	if b == 0 {
		G = y
		goto q
	}
	n = b
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k+-1+n))))
	if ab != 47 {
		F = n
		goto s
	}
	E = n + -1
	if E != 0 {
		n = E
		goto r
	}
	F = 0
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+F))))
	G = ac
q:
	H = G & 255
	if H == 47 {
		goto d
	}
	if H != 0 {
		j = h
		e = i
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	ad = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	j = b
	e = ad
a:
	I = o + -1
	if I != 0 {
		h = j
		o = I
		i = e
		goto j
	}
	if e != -1 {
		goto t
	}
i:
	*(*int32)(unsafe.Add(a, _consts[105])) = 44
	return -1
e:
	Fn1631(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1631(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if R != 0 {
		goto u
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = Fn903(m, t+1)
	a = m.M
	if g == 0 {
		goto e
	}
	S = Fn1048(m, f, g, t)
	a = m.M
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g+T))) = uint8(U)
	V = Fn1633(m, f, g)
	a = m.M
	if V != 0 {
		goto e
	}
	Fn905(m, g)
	a = m.M
u:
	f = f + 1
	goto f
t:
	J = d + j + -1
v:
	r = J + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if K == 47 {
		J = r
		goto v
	}
	if K != 0 {
		goto w
	}
	L = 16784551
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	return e
w:
	L = r
	goto x
}
func Fn1652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, d, k, i, A, ag, B, C, ah, l, ai, b, D, n, E, o int32
	var aj, p, F, ak, G, q, r, s, t, H, u, al, v, I, am, J int32
	var w, K, an, f, L, ao, N, ap, O, aq, e, P, j, ar, Q, c int32
	var as, g, R, at, S, T, U, au, h, V, W, av, aw, x, ax, X int32
	var Y, y, z int32
	var Z, aa, ab, ac, ad, ae int64
	af = m.G0
	d = af - 32
	m.G0 = d
	k = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	i = 16784506
	A = 4
k:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ag == k&255 {
		goto l
	}
	B = A + -1
	if B == 0 {
		C = 0
		goto f
	}
	i = i + 1
	A = B
	goto k
d:
	m.G0 = d + 32
	return z
m:
	l = Fn904(m, 1160, 4)
	a = m.M
	if l == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = base.I64_extend_i32_u(int32(1144))<<5 | 4
	b = l + 16
o:
	if b != 0 {
		goto p
	}
	z = 0
	goto d
q:
	if C != 0 {
		goto m
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
	z = ah
	goto d
f:
	goto q
l:
	C = i
	goto f
p:
	D = 0
	base.MemoryFill(m, b, D, int32(112))
	n = -1
r:
	E = 1
	o = n + E
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1+n+E))))
	if aj != 0 {
		n = o
		goto r
	}
	if o != 0 {
		goto s
	}
	q = 0
g:
	if q != 0 {
		s = D
		goto t
	}
	if k == 114 {
		goto u
	}
	r = 4
v:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	s = r
t:
	t = -1
w:
	H = 1
	u = t + H
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1+t+H))))
	if al != 0 {
		t = u
		goto w
	}
	if u != 0 {
		goto x
	}
	w = 0
h:
	if w == 0 {
		O = k
		goto y
	}
	K = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = K
	an = m.G0
	f = an - 32
	m.G0 = f
	switch K {
	case 0:
		goto a
	case 1:
		goto a
	case 2:
		goto z
	case 3:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
a:
	m.G0 = f + 32
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	O = ap
y:
	if O&255 != 97 {
		U = s
		goto B
	}
	aq = m.G0
	e = aq - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		c = 3
		goto c
	case 1:
		goto C
	case 2:
		goto D
	case 3:
		goto E
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
i:
	c = -1
c:
	m.G0 = e + 32
	if c&1 != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = c | 1
	as = m.G0
	g = as - 32
	m.G0 = g
	switch int32(3) {
	case 0:
		goto b
	case 1:
		goto b
	case 2:
		goto G
	case 3:
		goto H
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
b:
	m.G0 = g + 32
F:
	T = s | 128
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	U = T
B:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1024
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 120
	if U&8 != 0 {
		goto j
	}
	au = m.G0
	h = au - 32
	m.G0 = h
	V = Fn1045(m, l0, h+8)
	a = m.M
	if V != 0 {
		x = V
		goto e
	}
	W = 59
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if av != 2 {
		x = W
		goto e
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	if aw&36 != 0 {
		x = W
		goto e
	}
	X = 1
I:
	m.G0 = h + 32
	if X == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 10
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 7
	Y = Fn1649(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	if y == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(y)+48)) = b
J:
	*(*int32)(unsafe.Add(a, uint32(Y))) = b
	Fn1650(m)
	a = m.M
	z = b
	goto d
n:
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 48
	b = ai
	goto o
K:
	q = F
	goto g
s:
	p = 0
L:
	F = l1 + p
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ak == 43 {
		goto K
	}
	G = p + 1
	if o != G {
		p = G
		goto L
	}
	q = 0
	goto g
u:
	r = 8
	goto v
M:
	w = I
	goto h
x:
	v = 0
N:
	I = l1 + v
	am = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if am == 101 {
		goto M
	}
	J = v + 1
	if u != J {
		v = J
		goto N
	}
	w = 0
	goto h
A:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	ao = *(*int32)(unsafe.Add(a, uint32(d+16)))
	N = Fn1046(m, l0, ao&4095)
	a = m.M
	if N != 0 {
		goto O
	}
	goto a
z:
	L = Fn1045(m, l0, f+8)
	a = m.M
	if L != 0 {
		*(*int32)(unsafe.Add(a, _consts[105])) = L
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	aa = Z & 64
	if Z&16386 == 0 {
		goto P
	}
	if aa == 0 {
		goto a
	}
	goto a
P:
	if aa == 0 {
		goto a
	}
	goto a
O:
	*(*int32)(unsafe.Add(a, _consts[105])) = N
	goto a
E:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	ar = *(*int32)(unsafe.Add(a, 0))
	Q = Fn1046(m, l0, ar&4095)
	a = m.M
	if Q != 0 {
		goto Q
	}
	c = 0
	goto c
D:
	P = Fn1045(m, l0, e+8)
	a = m.M
	if P == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = P
	goto i
C:
	c = 0
	goto c
R:
	ab = *(*int64)(unsafe.Add(a, uint32(e)+16))
	ac = ab & 64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if ab&16386 == 0 {
		goto S
	}
	if ac == 0 {
		goto T
	}
	c = j | 335544320
	goto c
S:
	if ac == 0 {
		goto U
	}
	c = j | 268435456
	goto c
T:
	c = j | 67108864
	goto c
U:
	c = j | 134217728
	goto c
Q:
	*(*int32)(unsafe.Add(a, _consts[105])) = Q
	goto i
H:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = d + 4
	at = *(*int32)(unsafe.Add(a, uint32(d)))
	S = Fn1046(m, l0, at&4095)
	a = m.M
	if S != 0 {
		goto V
	}
	goto b
G:
	R = Fn1045(m, l0, g+8)
	a = m.M
	if R != 0 {
		*(*int32)(unsafe.Add(a, _consts[105])) = R
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(g)+16))
	ae = ad & 64
	if ad&16386 == 0 {
		goto W
	}
	if ae == 0 {
		goto b
	}
	goto b
W:
	if ae == 0 {
		goto b
	}
	goto b
V:
	*(*int32)(unsafe.Add(a, _consts[105])) = S
	goto b
e:
	ax = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = x
	X = ax
	goto I
}
func Fn1654(m *base.Module) {
	a := m.M
	var f, b, u, v, g, w, x, h, i, y, j, z, c, A, B, k int32
	var C, D, l, n, E, F, d, G, H, o, I, J, p, q, K, L int32
	var e, N, O, r, P, Q, s, t, R int32
	var S, T, U, V int64
	_, _, _, _, _, _, _, _ = x, D, J, Q, S, T, U, V
	f = *(*int32)(unsafe.Add(a, _consts[106]))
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
	c = *(*int32)(unsafe.Add(a, _consts[107]))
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
	d = *(*int32)(unsafe.Add(a, _consts[107]))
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
	e = *(*int32)(unsafe.Add(a, _consts[108]))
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
func Fn1664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, f, g, l, n, o, A, p, q, r, h, i, s, t, u int32
	var c, v, w, j, d, x, y, B, k, z int32
	if l3 != 0 {
		goto d
	}
	b = 16998920
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if l1 != 0 {
		goto f
	}
	if e != 0 {
		goto a
	}
	return 0
d:
	b = l3
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	return -2
b:
	return k
a:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 25
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	k = -1
	goto b
f:
	if l2 == 0 {
		k = -2
		goto b
	}
	if e == 0 {
		goto g
	}
	h = l1
	i = e
	s = l2
h:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	u = int32(uint32(t) >> 3)
	if 7 < uint32(u+-16|(i>>26+u)) {
		goto a
	}
	c = s + -1
	v = i
	w = t
	j = h + 1
i:
	d = w&255 + -128 | v<<6
	if d < 0 {
		goto j
	}
	x = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if l0 == x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
k:
	return l2 - c
g:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = base.I32_extend8_s(f)
	if g < 0 {
		goto l
	}
	if l0 == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
m:
	return base.B2i32(g != 0)
l:
	l = *(*int32)(unsafe.Add(a, _consts[109]))
	if l != 0 {
		o = l
		goto n
	}
	n = 16998892
	*(*int32)(unsafe.Add(a, _consts[109])) = n
	o = n
n:
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if A != 0 {
		goto o
	}
	if l0 == 0 {
		k = 1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g & 57343
	return 1
o:
	p = f + -194
	if 50 < uint32(p) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p<<2)+uint32(_consts[110])))
	r = l2 + -1
	if r == 0 {
		z = q
		goto c
	}
	h = l1 + 1
	i = q
	s = r
	goto h
j:
	if c == 0 {
		z = d
		goto c
	}
	y = int32(*(*int8)(unsafe.Add(a, uint32(j))))
	if y < -64 {
		c = c + -1
		v = d
		w = y
		j = j + 1
		goto i
	}
	goto a
	goto a
}
func Fn1670(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, v, w, d, x, y, z, A, e, h, b, f, B, C, i int32
	var D, E, F, j, k, G, c, l, n, H, I, o, J, K, L, p int32
	var q, N, r int32
	var O, s, P, t int64
	_, _, _, _ = E, K, O, P
	if l0 != 0 {
		goto c
	}
	g = 0
	u = *(*int32)(unsafe.Add(a, _consts[107]))
	if u == g {
		d = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[107]))
	w = Fn1670(m, v)
	a = m.M
	d = w
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[108]))
	if y == x {
		e = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[108]))
	A = Fn1670(m, z)
	a = m.M
	e = A | d
e:
	h = *(*int32)(unsafe.Add(a, _consts[106]))
	if h == 0 {
		n = e
		goto f
	}
	b = h
	f = e
g:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if B == C {
		c = f
		goto a
	}
	i = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, b, i, i)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if F != 0 {
		goto h
	}
	c = -1
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if l != 0 {
		b = l
		f = c
		goto g
	}
	n = c
f:
	return n
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == I {
		goto b
	}
	o = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, l0, o, o)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if L != 0 {
		goto b
	}
	return -1
h:
	j = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == k {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	O = m.T0[G].(func(*base.Module, int32, int64, int32) int64)(m, b, base.I64_extend_i32_s(j-k), 1)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = s
	c = f
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == q {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	P = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, l0, base.I64_extend_i32_s(p-q), 1)
	a = m.M
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = t
	return r
}
func Fn1682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, u, v, c, w, x, y, z int64
	var A float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn1681(m, l0, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	p = Fn2475(m, o, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(A)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1843 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[111])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1688(m, l0, b+128, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	p = Fn2475(m, o, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(E)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1843 <= uint32(f) {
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
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[111])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, e, f, k, l, n, d, o, p int32
	var q, r, s, t, c, u, v int64
	var w float64
	_ = p
	g = m.G0
	b = g - 176
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 6 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = t
	Fn1692(m, l0, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(d))) = 16784570
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	p = Fn2475(m, o, 16784588, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(w)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1843 <= uint32(f) {
		goto d
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[111])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e), b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn2122(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 208
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn778(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn2288(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 240
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn463(m, l0, b+144, h, b+128, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 240
	return
}
func Fn2321(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 208
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn846(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn2439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn2437(m, l0, b+144, b+128, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(c))) = 16784570
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	p = Fn2475(m, o, 16784588, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1843 <= uint32(f) {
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
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[111])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e)|12884901888, b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn2440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn2438(m, l0, b+160, b+144, b+128, b+112, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16784208
	*(*int32)(unsafe.Add(a, uint32(c))) = 16784570
	n = *(*int32)(unsafe.Add(a, _consts[63]))
	o = Fn2475(m, n, 16784588, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(L)
	e = *(*int32)(unsafe.Add(a, uint32(i+d)))
	if 1843 <= uint32(e) {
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
	j = *(*int32)(unsafe.Add(a, uint32(e<<2)+uint32(_consts[111])))
	m.T0[j].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(d)|17179869184, b+64, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto c
	}
b:
	return
}
func Fn2458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, e, f, g, k, l, n, h, i, o, p, q, c, d, r, s int32
	var t, u, j int32
	a = l1
	if l0 == 0 {
		j = 1
		goto a
	}
	if 127 < uint32(a) {
		goto b
	}
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
a:
	return j
b:
	e = *(*int32)(unsafe.Add(b, _consts[109]))
	if e != 0 {
		g = e
		goto c
	}
	f = 16998892
	*(*int32)(unsafe.Add(b, _consts[109])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[105])) = 25
f:
	j = -1
	goto a
d:
	if 2047 < uint32(a) {
		goto g
	}
	l = a&63 | 128
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(l)
	n = int32(uint32(a)>>6) | 192
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(n)
	return 2
e:
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return 1
g:
	if uint32(a) < 55296 {
		goto h
	}
	if a&-8192 != 57344 {
		goto i
	}
h:
	h = 63
	i = 128
	o = a&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(o)
	p = int32(uint32(a)>>12) | 224
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(p)
	q = int32(uint32(a)>>6)&h | i
	*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(q)
	return 3
i:
	if !(1048575 < uint32(a+-65536)) {
		c = 63
		d = 128
		r = a&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+3)) = uint8(r)
		s = int32(uint32(a)>>18) | 240
		*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(s)
		t = int32(uint32(a)>>6)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+2)) = uint8(t)
		u = int32(uint32(a)>>12)&c | d
		*(*uint8)(unsafe.Add(b, uint32(l0)+1)) = uint8(u)
		return 4
	}
	*(*int32)(unsafe.Add(b, _consts[105])) = 25
	goto f
}
func Fn2460(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, w, b, x, j, y, z, k, A, e, l, n, o, f, B, p int32
	var q, C, g, h, d, D, E, F, r, s, t, u, v int32
	var c int64
	_ = E
	i = 0
	w = m.G0
	b = w - 288
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+284)) = l2
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+280)) = l2
	x = Fn2461(m, i, l1, b+280, b+80, b+240)
	a = m.M
	if i <= x {
		goto a
	}
	v = -1
b:
	m.G0 = b + 288
	return v
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j & -33
	y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if y != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = b
	e = z
d:
	l = -1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = n + l | n
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o&8 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o | 32
	p = -1
f:
	if p != 0 {
		g = l
		h = e
		goto g
	}
	q = e
h:
	C = Fn2461(m, l0, l1, b+280, b+80, b+240)
	a = m.M
	g = C
	h = q
g:
	if h == 0 {
		s = g
		goto i
	}
	d = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d
	F = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	if F != 0 {
		goto j
	}
	r = -1
k:
	s = r
i:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t | j&32
	if t&32 != 0 {
		goto l
	}
	u = s
m:
	v = u
	goto b
c:
	k = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 0 {
		q = k
		goto h
	}
	e = k
	goto d
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + B
	p = 0
	goto f
j:
	r = g
	goto k
l:
	u = -1
	goto m
}
func Fn2493(m *base.Module) int32 {
	a := m.M
	var ai, b, J, K, i, L, j, o, aj, ak, p, N, q, r, al, O int32
	var am, P, d, e, an, Q, c, k, R, l, s, ao, ap, t, S, u int32
	var v, aq, T, ar, U, f, n, as, V, at, W, X, w, au, x, av int32
	var Y, aw, ax, ay, Z, az, y, aa, aA, z, g, ab, aB, aC, A, ac int32
	var B, aD, C, ad, aE, ae, D, E, af, F, aF, G, ag, aG, ah, H int32
	var I, aH, aI, aJ, h int32
	_, _, _ = av, aA, aI
	ai = m.G0
	b = ai - 1040
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	if -1 < J {
		h = J
		goto a
	}
	K = 1
	i = 16784526
	Fn2449(m)
	a = m.M
	L = Fn880(m, i, 61)
	a = m.M
	if L != i {
		goto h
	}
	e = 0
i:
	an = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
	if e == an {
		h = K
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q == 0 {
		h = K
		goto a
	}
	if Q != 58 {
		c = e
		goto j
	}
	c = e + 1
j:
	k = 16784529
	Fn2449(m)
	a = m.M
	R = Fn880(m, k, 61)
	a = m.M
	if R != k {
		goto k
	}
	n = 0
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if as == 47 {
		goto m
	}
	V = 16784293
n:
	if n != 0 {
		goto o
	}
	X = 16784301
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	w = 16
	au = m.G0
	x = au - w
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = b
	av = Fn2464(m, b+w, 1024, V, b)
	a = m.M
	m.G0 = x + w
	Y = 16784503
	aw = int32(*(*int8)(unsafe.Add(a, _consts[113])))
	ax = Fn886(m, 16784506, aw, 4)
	a = m.M
	if ax != 0 {
		goto q
	}
	ay = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = 28
	g = ay
r:
	if g == 0 {
		goto d
	}
	ab = 4
	aB = Fn2467(m, b+12, 1, ab, g)
	a = m.M
	if aB != ab {
		goto d
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aC != 1718180436 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = 1
s:
	aI = Fn1672(m, g)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, _consts[112]))
	h = aJ
a:
	m.G0 = b + 1040
	return h
h:
	j = 0
	o = L - i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[114]))))
	if aj != 0 {
		d = j
		goto b
	}
	ak = 0
	p = *(*int32)(unsafe.Add(a, _consts[115]))
	if p == ak {
		d = j
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(p)))
	if N == 0 {
		d = j
		goto b
	}
	q = N
	r = p + 4
t:
	al = Fn885(m, i, q, o)
	a = m.M
	if al != 0 {
		goto u
	}
	O = q + o
	am = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if am == 61 {
		goto v
	}
u:
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	if P != 0 {
		q = P
		r = r + 4
		goto t
	}
	d = j
b:
	e = d
	goto i
v:
	d = O + 1
	goto b
k:
	l = 0
	s = R - k
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[116]))))
	if ao != 0 {
		f = l
		goto c
	}
	ap = 0
	t = *(*int32)(unsafe.Add(a, _consts[115]))
	if t == ap {
		f = l
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if S == 0 {
		f = l
		goto c
	}
	u = S
	v = t + 4
w:
	aq = Fn885(m, k, u, s)
	a = m.M
	if aq != 0 {
		goto x
	}
	T = u + s
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ar == 61 {
		goto y
	}
x:
	U = *(*int32)(unsafe.Add(a, uint32(v)))
	if U != 0 {
		u = U
		v = v + 4
		goto w
	}
	f = l
c:
	n = f
	goto l
y:
	f = T + 1
	goto c
m:
	V = 16784277
	goto n
o:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if at != 0 {
		goto z
	}
	W = 16784301
A:
	X = W
	goto p
z:
	W = n
	goto A
d:
	A = -1
B:
	ac = 1
	B = A + ac
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c+A+ac))))
	if aD != 0 {
		A = B
		goto B
	}
	if B != 0 {
		goto C
	}
	D = 0
e:
	if D != 0 {
		I = 0
		goto D
	}
	E = -1
E:
	af = 1
	F = E + af
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(c+E+af))))
	if aF != 0 {
		E = F
		goto E
	}
	if F != 0 {
		goto F
	}
	H = 0
f:
	I = base.B2i32(H == 0)
D:
	aH = 0
	*(*int32)(unsafe.Add(a, _consts[112])) = I
	if g == aH {
		h = I
		goto a
	}
	goto s
q:
	Z = 0
	az = Fn1630(m, Y)
	a = m.M
	y = Fn1638(m, b+16, az)
	a = m.M
	if y < Z {
		z = Z
		goto g
	}
	aa = Fn1652(m, y, Y)
	a = m.M
	if aa != 0 {
		z = aa
		goto g
	}
	aA = Fn908(m, y)
	a = m.M
	z = 0
g:
	g = z
	goto r
G:
	D = ad
	goto e
C:
	C = 0
H:
	ad = c + C
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aE == 44 {
		goto G
	}
	ae = C + 1
	if B != ae {
		C = ae
		goto H
	}
	D = 0
	goto e
I:
	H = ag
	goto f
F:
	G = 0
J:
	ag = c + G
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if aG == 47 {
		goto I
	}
	ah = G + 1
	if F != ah {
		G = ah
		goto J
	}
	H = 0
	goto f
}
func Fn2505(m *base.Module) {
	a := m.M
	var n, b, f, o, p, d, g, h, q, i, c, j, r, s, t, u int32
	var k, e, v, l, w, x int32
	_, _, _, _, _ = o, q, s, v, x
	n = m.G0
	b = n - 16
	m.G0 = b
	f = base.MemoryGrow(m, int32(2048))
	a = m.M
	if f == -1 {
		j = 1
		r = *(*int32)(unsafe.Add(a, _consts[63]))
		s = Fn2454(m, 16784674, 33, j, r)
		a = m.M
		Fn2473(m)
		a = m.M
		Fn1654(m)
		a = m.M
		Fn1631(m, j)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = 0
		*(*int64)(unsafe.Add(a, _consts[117])) = 134217728
		*(*int32)(unsafe.Add(a, _consts[0])) = f << 16
		p = *(*int32)(unsafe.Add(a, _consts[118]))
		d = (p + 8191) & -8192
		*(*int32)(unsafe.Add(a, _consts[1])) = d
		*(*int32)(unsafe.Add(a, _consts[50])) = d
		g = d + 65536
		if 134217729 <= uint32(g) {
			*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(g&-1048576) + 1048576
			t = *(*int32)(unsafe.Add(a, _consts[63]))
			u = m.G0
			k = 16
			e = u - k
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
			v = Fn2460(m, t, 16784708, b)
			a = m.M
			m.G0 = e + k
			Fn2473(m)
			a = m.M
			Fn1654(m)
			a = m.M
			Fn1631(m, 1)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			h = base.MemoryGrow(m, int32(300))
			a = m.M
			if h == -1 {
				l = 1
				w = *(*int32)(unsafe.Add(a, _consts[63]))
				x = Fn2454(m, 16784634, 39, l, w)
				a = m.M
				Fn2473(m)
				a = m.M
				Fn1654(m)
				a = m.M
				Fn1631(m, l)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				q = 0
				i = 16
				c = h << (uint(i) % 32)
				*(*int32)(unsafe.Add(a, _consts[12])) = c
				*(*int32)(unsafe.Add(a, _consts[3])) = c + 8388608
				*(*int32)(unsafe.Add(a, _consts[2])) = c + 12582912
				*(*int32)(unsafe.Add(a, _consts[79])) = c + 12845056
				*(*int32)(unsafe.Add(a, _consts[84])) = c + 13369344
				m.G0 = b + i
				return
			}
		}
	}
}
func Fn2512(m *base.Module, l0 int32) {
	a := m.M
	var d, h, i, C, D, j, k, p, e, b, E, F, q, r, G, H int32
	var s, t, u, n, I, J, f, v, l, w, x, y, g, c, K int32
	var L, z, N, O, o, A, P, B, Q, R int64
	_ = K
	d = l0 * 12
	if 23 < uint32(l0+-32) {
		e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
		b = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
		if uint32(e) <= uint32(b) {
			g = b
			c = e
		} else {
			E = 0
			F = *(*int32)(unsafe.Add(a, _consts[84]))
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
				I = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[120]))))
				J = *(*int32)(unsafe.Add(a, _consts[3]))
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
					P = *(*int64)(unsafe.Add(a, uint32(I<<3+16985264+int32(uint32(f-s<<9&268434944)>>3)&536870904)))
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
		h = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119])))
		i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
		if uint32(i) <= uint32(h) {
			g = h
			c = i
		} else {
			C = int32(*(*uint16)(unsafe.Add(a, uint32(l0<<1)+uint32(_consts[9]))))
			D = *(*int32)(unsafe.Add(a, _consts[3]))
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
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[119]))) = c
	K = 0
	R = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, _consts[65])) = R + base.I64_extend_i32_u(c-g)
	return
}
func Fn2517(m *base.Module) {
	a := m.M
	var H, I, n, o, p, J, h, f, K, i, d, L, N, O, P, b int32
	var g, Q, e, R, S, T, j, q, U, V, r, W, s, X, c, k int32
	var Y, t, u, Z, v, w, aa, ab, x, l, ac, ad, y, z, ae, A int32
	var af, B, ag, ah, ai, C, aj, D, E, ak, al, am, an, F, G int32
	var ao, ap, aq, ar, as int64
	var at float64
	_, _, _, _ = H, ae, aj, al
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	n = 9
	o = int32(uint32(I) >> (uint(n) % 32))
	p = o & 8388600
	J = *(*int32)(unsafe.Add(a, _consts[50]))
	h = int32(uint32(J) >> (uint(n) % 32))
	if uint32(h) <= uint32(p) {
		goto c
	}
	f = p
g:
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = *(*int64)(unsafe.Add(a, uint32(K+f)))
	if ao == 0 {
		goto d
	}
	i = 0
h:
	d = i | f
	if uint32(d) < uint32(o) {
		goto b
	}
	if uint32(h) <= uint32(d) {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+d))))
	if O == L {
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[121])) = P
	b = d << 9
	g = b + 512
	Q = *(*int32)(unsafe.Add(a, _consts[79]))
	e = int32(uint32(b) >> 13)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+e))))
	switch R + -1 {
	case 0:
		goto i
	case 1:
		x = e
		goto e
	case 2:
		goto j
	default:
	}
a:
	z = *(*int32)(unsafe.Add(a, _consts[122]))
	if z < 1 {
		goto k
	}
	ae = 0
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[122])) = A
	af = *(*int32)(unsafe.Add(a, _consts[123]))
	B = af + A<<3
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn2515(m, ag, ah)
	a = m.M
	goto a
c:
	return
d:
	G = f + 8
	if uint32(G) < uint32(h) {
		f = G
		goto g
	}
	goto c
b:
	F = i + 1
	if F != 8 {
		i = F
		goto h
	}
	goto d
e:
	l = x << 13
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(l) < uint32(ac) {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	y = ad + int32(uint32(l)>>5)
	ar = *(*int64)(unsafe.Add(a, uint32(y)))
	as = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ar&(as^-1)&1 == 0 {
		goto a
	}
l:
	Fn2569(m, l, b, g)
	a = m.M
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, _consts[84]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+e*12)+8))
	x = ab
	goto e
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[84]))
	j = T + e*12
	q = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if U&8 == S {
		r = e
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	r = V
m:
	W = base.I32_rem_u_s(b-r<<13, q)
	s = b - W
	if uint32(g) <= uint32(s) {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	c = s
	k = X
n:
	if uint32(c) < uint32(k) {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	t = int32(uint32(c) >> 5)
	u = Y + t&134217472 + t&224
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aq^-1) == 0 {
		v = k
		goto p
	}
o:
	Fn2569(m, c, b, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Z
p:
	w = c + q
	if uint32(w) < uint32(g) {
		c = w
		k = v
		goto n
	}
	goto a
f:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[2]))
	an = *(*int32)(unsafe.Add(a, _consts[121]))
	*(*uint8)(unsafe.Add(a, uint32(am+d))) = uint8(an)
	goto b
k:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[124]))
	if C == ai {
		goto f
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = C + -1
	D = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = (D + 1) & 15
	E = D << 4
	at = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[126])))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[127])))
	Fn2516(m, at, ak)
	a = m.M
	goto a
	goto f
}
func Fn2522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ad, z, i, ae, e, c, j, b, A, af, ag, k, B, C, D, r int32
	var ah, ai, f, E, F, s, G, H, l, g, aj, I, d, J, K, L int32
	var ak, al, n, N, O, P, t, am, an, h, Q, R, u, S, T, o int32
	var p, v, U, V, W, X, ao, ap, Y, q, aq, w, ar, x, as, y int32
	var Z, aa int32
	var at, au, av, ab, aw, ax, ay, ac int64
	_ = ap
	ad = 0
	z = 1
	i = l1 << 13
	ae = *(*int32)(unsafe.Add(a, _consts[84]))
	e = ae + l1*12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = l0 << (uint(z) % 32)
	b = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[128]))))
	A = int32(uint32(i) >> 4)
	if 23 < uint32(l0+-32) {
		goto e
	}
	if uint32(b) <= uint32(c) {
		l = c
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))))
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	k = c
f:
	B = A + k
	C = 1
	D = int32(uint32(B) >> (uint(C) % 32))
	at = *(*int64)(unsafe.Add(a, uint32(ag+D&2147483392+D&224)))
	if base.I32_wrap_i64(int64(uint64(at)>>(uint(base.I64_extend_i32_u(B))%64)))&C == ad {
		l = k
		goto a
	}
	r = k + int32(uint32(af)>>4)
	if uint32(r) < uint32(b) {
		k = r
		goto f
	}
	l = r
a:
	g = l
c:
	if !(uint32(g) < uint32(b)) {
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(b)
		return 0
	}
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))))
	I = 4
	d = g + int32(uint32(aj)>>(uint(I)%32))
	J = 1
	K = int32(uint32(i) >> (uint(I) % 32))
	L = l0 << (uint(J) % 32)
	if 23 < uint32(l0+-32) {
		goto g
	}
	if uint32(b) <= uint32(d) {
		o = d
		goto b
	}
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[9]))))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	n = d
h:
	N = K + n
	O = 1
	P = int32(uint32(N) >> (uint(O) % 32))
	aw = *(*int64)(unsafe.Add(a, uint32(al+P&2147483392+P&224)))
	if base.I32_wrap_i64(int64(uint64(aw)>>(uint(base.I64_extend_i32_u(N))%64)))&O == J {
		o = n
		goto b
	}
	t = n + int32(uint32(ak)>>4)
	if uint32(t) < uint32(b) {
		n = t
		goto h
	}
	o = t
b:
	p = o
d:
	v = l0 * 12
	U = 4
	V = g<<(uint(U)%32) + i
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119]))) = V
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10]))) = V
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11]))) = p<<(uint(U)%32) + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if W&1 != 0 {
		aa = z
		goto i
	}
	X = 1
	ao = W | X
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ao)
	ap = 0
	Y = *(*int32)(unsafe.Add(a, _consts[129]))
	q = *(*int32)(unsafe.Add(a, _consts[130]))
	aq = *(*int32)(unsafe.Add(a, _consts[131]))
	if q != aq {
		y = q
		Z = Y
		goto j
	}
	if q != 0 {
		goto k
	}
	w = 64
l:
	*(*int32)(unsafe.Add(a, _consts[131])) = w
	ar = 0
	x = Fn906(m, Y, w<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[129])) = x
	if x == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[130]))
	y = as
	Z = x
j:
	*(*int32)(unsafe.Add(a, _consts[130])) = y + 1
	*(*int32)(unsafe.Add(a, uint32(Z+y<<2))) = l1
	aa = X
i:
	return aa
e:
	if !(uint32(c) < uint32(b)) {
		g = b
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[120]))))
	ai = *(*int32)(unsafe.Add(a, _consts[3]))
	f = c & -64
	E = c
n:
	au = *(*int64)(unsafe.Add(a, uint32(ah<<3+16985264+int32(uint32(f)>>3))))
	F = int32(uint32(A+f) >> 1)
	av = *(*int64)(unsafe.Add(a, uint32(ai+F&2147483392+F&224)))
	ab = au & (int64(-1) << (uint(base.I64_extend_i32_u(E)) % 64)) & (av ^ -1)
	if ab != 0 {
		goto o
	}
	s = f + 64
	if uint32(s) < uint32(b) {
		f = s
		E = s
		goto n
	}
	g = b
	goto c
o:
	G = base.I32_wrap_i64(base.I64_ctz(ab)) + f
	if uint32(G) < uint32(b) {
		goto p
	}
	H = b
q:
	l = H
	goto a
p:
	H = G
	goto q
g:
	if !(uint32(d) < uint32(b)) {
		p = b
		goto d
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[120]))))
	an = *(*int32)(unsafe.Add(a, _consts[3]))
	h = d & -64
	Q = d
r:
	ax = *(*int64)(unsafe.Add(a, uint32(am<<3+16985264+int32(uint32(h)>>3))))
	R = int32(uint32(K+h) >> 1)
	ay = *(*int64)(unsafe.Add(a, uint32(an+R&2147483392+R&224)))
	ac = ax & (int64(-1) << (uint(base.I64_extend_i32_u(Q)) % 64)) & (ay ^ 0)
	if ac != 0 {
		goto s
	}
	u = h + 64
	if uint32(u) < uint32(b) {
		h = u
		Q = u
		goto r
	}
	p = b
	goto d
s:
	S = base.I32_wrap_i64(base.I64_ctz(ac)) + h
	if uint32(S) < uint32(b) {
		goto t
	}
	T = b
u:
	o = T
	goto b
t:
	T = S
	goto u
m:
	base.Wasm_trap_unreachable()
	for {
	}
k:
	w = q << 1
	goto l
}
func Fn2524(m *base.Module, l0 int64) {
	a := m.M
	var am, u, c, an, e, ao, v, ap, aq, ar, p, w, x, q, f, y int32
	var z, as, A, at, B, au, av, aw, ax, g int32
	var C, D, E, ay, az, aA, F, r, G, H, s, I, J, K, aB, aC int64
	var L, N, aD, aE, O, d, P, t, Q, R, aF, S, T, U, V, W int64
	var X, Y, Z, aa, b, aG, h, ab, aH, i, ac, aI, j, ad, aJ, k int64
	var ae, aK, l, af, aL, n, ag, aM, o, ah, aN, ai, aO, aj, ak, al int64
	_, _, _, _, _ = ap, as, at, au, av
	am = m.G0
	u = 16
	c = am - u
	m.G0 = c
	an = m.G0
	e = an - u
	m.G0 = e
	ao = *(*int32)(unsafe.Add(a, _consts[132]))
	v = Fn1044(m, ao, 1, e+8)
	a = m.M
	if v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[105])) = v
g:
	m.G0 = e + 16
	ap = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
	az = *(*int64)(unsafe.Add(a, _consts[134]))
	aA = *(*int64)(unsafe.Add(a, uint32(c)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ar = base.I32_div_s(aq, int32(1000000))
	F = aA*1000 + base.I64_extend_i32_s(ar)
	*(*int64)(unsafe.Add(a, _consts[134])) = F
	r = *(*int64)(unsafe.Add(a, _consts[68]))
	G = r << 3
	H = 1048576
	if uint64(H) < uint64(G) {
		goto h
	}
	s = H
i:
	I = 8388608
	if uint64(s) < uint64(I) {
		goto j
	}
	J = I
k:
	if 8388607 < uint64(r) {
		goto l
	}
	p = base.I32_wrap_i64(J)
m:
	K = F - az
	if 49 < K {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, _consts[66]))
	x = w << 1
	if uint32(p) < uint32(x) {
		f = w
		goto c
	}
	z = x
o:
	*(*int32)(unsafe.Add(a, _consts[66])) = z
a:
	as = 0
	aB = *(*int64)(unsafe.Add(a, _consts[67]))
	A = base.B2i32(8388607 < uint64(r)) & base.B2i32(aB < 51)
	Fn2511(m, A)
	a = m.M
	aC = *(*int64)(unsafe.Add(a, _consts[135]))
	L = 1
	if L < l0 {
		goto p
	}
	N = L
q:
	aD = base.I64_div_s(aC*100, N)
	*(*int64)(unsafe.Add(a, _consts[67])) = aD
	if A != 1 {
		goto d
	}
	at = 0
	B = 1
	aE = *(*int64)(unsafe.Add(a, _consts[136]))
	O = aE + 0
	d = *(*int64)(unsafe.Add(a, _consts[68]))
	P = 134217728
	if uint64(P) < uint64(d) {
		goto r
	}
	t = P
s:
	Q = 268435456
	if uint64(t) < uint64(Q) {
		goto t
	}
	R = Q
u:
	if R < O {
		g = B
		goto b
	}
	au = 0
	aF = *(*int64)(unsafe.Add(a, _consts[137]))
	S = *(*int64)(unsafe.Add(a, _consts[138]))
	T = *(*int64)(unsafe.Add(a, _consts[139]))
	U = *(*int64)(unsafe.Add(a, _consts[140]))
	V = *(*int64)(unsafe.Add(a, _consts[141]))
	W = *(*int64)(unsafe.Add(a, _consts[142]))
	X = *(*int64)(unsafe.Add(a, _consts[143]))
	Y = *(*int64)(unsafe.Add(a, _consts[144]))
	Z = *(*int64)(unsafe.Add(a, _consts[145]))
	if uint64(Z) < uint64(d) {
		goto v
	}
	aa = d
w:
	av = 0
	b = *(*int64)(unsafe.Add(a, _consts[146]))
	aG = *(*int64)(unsafe.Add(a, _consts[147]))
	if b-aG < 8 {
		goto x
	}
	h = d
y:
	if uint64(Y) < uint64(h) {
		goto z
	}
	ab = h
A:
	aH = *(*int64)(unsafe.Add(a, _consts[148]))
	if b-aH < 8 {
		goto B
	}
	i = h
C:
	if uint64(X) < uint64(i) {
		goto D
	}
	ac = i
E:
	aI = *(*int64)(unsafe.Add(a, _consts[149]))
	if b-aI < 8 {
		goto F
	}
	j = i
G:
	if uint64(W) < uint64(j) {
		goto H
	}
	ad = j
I:
	aJ = *(*int64)(unsafe.Add(a, _consts[150]))
	if b-aJ < 8 {
		goto J
	}
	k = j
K:
	if uint64(V) < uint64(k) {
		goto L
	}
	ae = k
M:
	aK = *(*int64)(unsafe.Add(a, _consts[151]))
	if b-aK < 8 {
		goto N
	}
	l = k
O:
	if uint64(U) < uint64(l) {
		goto P
	}
	af = l
Q:
	aL = *(*int64)(unsafe.Add(a, _consts[152]))
	if b-aL < 8 {
		goto R
	}
	n = l
S:
	if uint64(T) < uint64(n) {
		goto T
	}
	ag = n
U:
	aM = *(*int64)(unsafe.Add(a, _consts[153]))
	if b-aM < 8 {
		goto V
	}
	o = n
W:
	if uint64(S) < uint64(o) {
		goto X
	}
	ah = o
Y:
	aN = *(*int64)(unsafe.Add(a, _consts[154]))
	if b-aN < 8 {
		goto Z
	}
	ai = o
aa:
	aO = *(*int64)(unsafe.Add(a, _consts[67]))
	aj = ai << (uint(base.I64_extend_i32_u(base.B2i32(25 < aO))) % 64)
	ak = 268435456
	if uint64(aj) < uint64(ak) {
		goto ab
	}
	al = ak
ac:
	if al < aF {
		g = B
		goto b
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[50]))
	if uint32(ax) < 1073741825 {
		g = aw
		goto b
	}
	g = base.B2i32(67108864 < O)
b:
	if g == 0 {
		goto d
	}
	Fn2511(m, 0)
	a = m.M
d:
	m.G0 = c + 16
	return
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	D = 1000000000
	E = base.I64_div_u_s(C, D)
	*(*int64)(unsafe.Add(a, uint32(c))) = E
	ay = C - E*D
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(ay)
	goto g
h:
	s = G
	goto i
j:
	J = s
	goto k
l:
	p = 33554432
	goto m
e:
	z = int32(uint32(y) >> 1)
	goto o
ad:
	if uint32(q) < 1048577 {
		goto a
	}
	y = q
	goto e
c:
	if uint32(f) <= uint32(p) {
		goto a
	}
	if 1048576 < uint32(f) {
		y = f
		goto e
	}
	goto a
n:
	q = *(*int32)(unsafe.Add(a, _consts[66]))
	if 1000 < uint64(K) {
		goto ad
	}
	f = q
	goto c
p:
	N = l0
	goto q
r:
	t = d
	goto s
t:
	R = t
	goto u
v:
	aa = Z
	goto w
x:
	h = aa
	goto y
z:
	ab = Y
	goto A
B:
	i = ab
	goto C
D:
	ac = X
	goto E
F:
	j = ac
	goto G
H:
	ad = W
	goto I
J:
	k = ad
	goto K
L:
	ae = V
	goto M
N:
	l = ae
	goto O
P:
	af = U
	goto Q
R:
	n = af
	goto S
T:
	ag = T
	goto U
V:
	o = ag
	goto W
X:
	ah = S
	goto Y
Z:
	ai = ah
	goto aa
ab:
	al = aj
	goto ac
}
func Fn2528(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, e, f, q, r, g, s, h, i, t, u, v, j, k int32
	var w, c, x, y, z, d, A, B, l, C, D, E int32
	var F, n, G, H, I int64
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	if b == o {
		goto a
	}
	if l1&15 != 0 {
		goto b
	}
	if uint32(l1) < uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	e = int32(uint32(l1) >> 5)
	f = p + e&134217472 + e&224
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	n = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l1)>>4))) % 64)
	if F&n == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if G&n == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = 1
		*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(l2)>>9)))) = uint8(r)
		return
	}
a:
	return
b:
	if l0 == 0 {
		goto a
	}
	g = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(b) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	h = int32(uint32(l0) >> 5)
	i = s + h&134217472 + h&224
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(g))%64))&(I^-1) == 0 {
		goto e
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(l0)>>9)))) = uint8(u)
e:
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	j = v + g
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 72 {
		goto a
	}
	if k == 246 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[79]))
	c = int32(uint32(l0) >> 13)
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+c))))
	switch x + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		goto a
	}
c:
	E = 72
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(E)
	goto a
g:
	if l0&8191 != 0 {
		goto a
	}
	goto c
f:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[84]))
	d = z + c*12
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if A&8 == y {
		l = c
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l = B
h:
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	D = base.I32_rem_u_s(l0-l<<13, C)
	if D == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn2539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, k, l, n, o, p, T, U, g, c, d, e, V, q, h int32
	var r, s, t, u, v, w, x, W, y, z, A, B, C, D, E, F int32
	var G, X, Y, H int32
	var i, I, J, K, L, N, f, O, P, Z, aa, j, Q, R, ab, ac int64
	_, _ = U, X
	S = 0
	b = *(*int32)(unsafe.Add(a, _consts[155]))
	if b == S {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[156]))
	l = b + -1
	i = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	I = 33
	J = (int64(uint64(i)>>(uint(I)%64)) ^ i) * -49064778989728563
	n = l & base.I32_wrap_i64(int64(uint64(J)>>(uint(I)%64))^J)
	K = *(*int64)(unsafe.Add(a, uint32(k+n<<3)))
	if K == 0 {
		goto a
	}
	L = K
	o = n
b:
	if L != i {
		goto c
	}
	return 0
a:
	T = *(*int32)(unsafe.Add(a, _consts[157]))
	if T<<1 < b {
		y = b
		goto d
	}
	U = 0
	g = *(*int32)(unsafe.Add(a, _consts[156]))
	c = *(*int32)(unsafe.Add(a, _consts[155]))
	if c != 0 {
		goto e
	}
	d = 1024
f:
	e = Fn907(m, d, 8)
	a = m.M
	if e == 0 {
		goto g
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[155])) = d
	*(*int32)(unsafe.Add(a, _consts[156])) = e
	if g == V {
		goto h
	}
	if c < 1 {
		goto i
	}
	q = d + -1
	h = 0
j:
	f = *(*int64)(unsafe.Add(a, uint32(g+h<<3)))
	if f == 0 {
		goto k
	}
	O = 33
	P = (int64(uint64(f)>>(uint(O)%64)) ^ f) * -49064778989728563
	r = q & base.I32_wrap_i64(int64(uint64(P)>>(uint(O)%64))^P)
	s = e + r<<3
	Z = *(*int64)(unsafe.Add(a, uint32(s)))
	if Z == 0 {
		w = s
		goto l
	}
	t = r
m:
	u = (t + 1) & q
	v = e + u<<3
	aa = *(*int64)(unsafe.Add(a, uint32(v)))
	if aa != 0 {
		t = u
		goto m
	}
	w = v
l:
	*(*int64)(unsafe.Add(a, uint32(w))) = f
k:
	x = h + 1
	if x != c {
		h = x
		goto j
	}
i:
	Fn905(m, g)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, _consts[155]))
	y = W
d:
	z = *(*int32)(unsafe.Add(a, _consts[156]))
	A = y + -1
	j = base.I64_extend_i32_u(l0)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	Q = 33
	R = (int64(uint64(j)>>(uint(Q)%64)) ^ j) * -49064778989728563
	B = A & base.I32_wrap_i64(int64(uint64(R)>>(uint(Q)%64))^R)
	C = z + B<<3
	ab = *(*int64)(unsafe.Add(a, uint32(C)))
	if ab == 0 {
		G = C
		goto n
	}
	D = B
o:
	E = (D + 1) & A
	F = z + E<<3
	ac = *(*int64)(unsafe.Add(a, uint32(F)))
	if ac != 0 {
		D = E
		goto o
	}
	G = F
n:
	*(*int64)(unsafe.Add(a, uint32(G))) = j
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[157]))
	H = 1
	*(*int32)(unsafe.Add(a, _consts[157])) = Y + H
	return H
c:
	p = (o + 1) & l
	N = *(*int64)(unsafe.Add(a, uint32(k+p<<3)))
	if N != 0 {
		L = N
		o = p
		goto b
	}
	goto a
g:
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = c << 1
	goto f
}
func Fn2540(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var d, c, x, g, h, i, j, k, l, n, o, y, e, p, z, A int32
	var b int32
	var q float64
	var f, r, s, t, u, v, B, w, C, D int64
	d = 1
	if uint32(l1) < 3 {
		b = d
		goto a
	}
	if l1 != 4 {
		q = l0
		goto d
	}
	if base.F64_lt(l0, float64(2.251799813685248e+15)) != 0 {
		b = d
		goto a
	}
	q = base.F64_add(l0, float64(-2.251799813685248e+15))
d:
	c = base.I32_trunc_sat_f64_s(q)
	if c == 0 {
		b = d
		goto a
	}
	if c < 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(x) <= uint32(c) {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[155]))
	if h == g {
		b = g
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[156]))
	k = h + -1
	f = base.I64_extend_i32_u(c)<<8 | base.I64_extend_i32_u(l1&255) | int64(-9223372036854775807-1)
	r = 33
	s = (int64(uint64(f)>>(uint(r)%64)) ^ f) * -49064778989728563
	l = k & base.I32_wrap_i64(int64(uint64(s)>>(uint(r)%64))^s)
	t = *(*int64)(unsafe.Add(a, uint32(j+l<<3)))
	if t == 0 {
		b = i
		goto a
	}
	n = l
	u = t
e:
	if u != f {
		goto f
	}
	return 1
a:
	return b
b:
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	e = y + int32(uint32(c)>>5)&134217696
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	p = int32(uint32(c) >> 4)
	w = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if B&w == 0 {
		b = 0
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[158]))
	if A == z {
		goto c
	}
	C = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if base.B2i32(C&w == 0) == 0 {
		goto c
	}
	return 1
f:
	o = (n + 1) & k
	v = *(*int64)(unsafe.Add(a, uint32(j+o<<3)))
	if base.B2i32(v == 0) == 0 {
		n = o
		u = v
		goto e
	}
	b = i
	goto a
c:
	D = *(*int64)(unsafe.Add(a, uint32(e)+8))
	b = base.I32_wrap_i64(int64(uint64(D)>>(uint(base.I64_extend_i32_u(p&63))%64))) & 1
	goto a
}
func Fn2550(m *base.Module, l0 int32) {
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
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	c = n + int32(uint32(l0)>>5)&67108832
	Q = *(*int64)(unsafe.Add(a, uint32(c)))
	i = int32(uint32(l0) >> 4)
	d = int64(1) << (uint(base.I64_extend_i32_u(i)) % 64)
	if Q&d == 0 {
		goto c
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[158]))
	if p == o {
		goto f
	}
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if R&d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
f:
	l = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l&d != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l | d
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	if r == q {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[79]))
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	b = *(*int32)(unsafe.Add(a, uint32(C+l0)+4))
	if b == l0+16 {
		goto a
	}
	if b < 1 {
		goto a
	}
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == D {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[79]))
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
	A = *(*int32)(unsafe.Add(a, _consts[12]))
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
	v = *(*int32)(unsafe.Add(a, _consts[84]))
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
	O = *(*int32)(unsafe.Add(a, _consts[12]))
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
	I = *(*int32)(unsafe.Add(a, _consts[84]))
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
func Fn2553(m *base.Module, l0 int32, l1 int32) {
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
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	d = z + int32(uint32(l0)>>5)&67108832
	R = *(*int64)(unsafe.Add(a, uint32(d)))
	s = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l0)>>4))) % 64)
	if R&s == 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[158]))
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
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	k = l0 + 104
	v = l1 + -4
	e = C
i:
	f = e + k
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	g = D + int32(uint32(l)>>5)&67108832
	U = *(*int64)(unsafe.Add(a, uint32(g)))
	t = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if U&t == 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[158]))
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
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	h = G + int32(uint32(n)>>5)&67108832
	X = *(*int64)(unsafe.Add(a, uint32(h)))
	u = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(n)>>4))) % 64)
	if X&u == 0 {
		goto c
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[158]))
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
	J = *(*int32)(unsafe.Add(a, _consts[1]))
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
	K = *(*int32)(unsafe.Add(a, _consts[159]))
	if K != 0 {
		goto l
	}
	Fn2516(m, j, b)
	a = m.M
g:
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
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
	x = *(*int32)(unsafe.Add(a, _consts[1]))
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
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	if p != 16 {
		goto p
	}
	c = o << 4
	N = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = b
	aa = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = j
	*(*int32)(unsafe.Add(a, _consts[125])) = (o + 1) & 15
	Fn2516(m, aa, O)
	a = m.M
	goto g
d:
	goto g
p:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[160]))) = P
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[127]))) = b
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[126]))) = j
	goto d
}
func Fn2557(m *base.Module, l0 int32) {
	a := m.M
	var A, c, b, n, o, g, B, C, D, E, F, j, G, H, I, k int32
	var J, K, p, L, N, O, P, Q, R, e, S, T, q, d, U, r int32
	var V, W, X, s, Y, Z, t, u, l, aa, h, ab, ac, v, ad, w int32
	var x int32
	var ae, f, af, ag, y, ah, ai, i, aj, z int64
	_, _ = O, V
	if l0 < 1 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	c = A
	b = l0
g:
	n = int32(uint32(b) >> 5)
	ae = *(*int64)(unsafe.Add(a, uint32(c+n&67108608+n&224)))
	o = int32(uint32(b) >> 4)
	f = int64(1) << (uint(base.I64_extend_i32_u(o)) % 64)
	if ae&f == 0 {
		goto d
	}
	g = c + int32(uint32(b)>>8)&8388604<<3
	af = *(*int64)(unsafe.Add(a, uint32(g)))
	if af&f == 0 {
		goto c
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[158]))
	if C == B {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if ag&f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
h:
	y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if y&f != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y | f
c:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if E == D {
		e = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[79]))
	j = int32(uint32(b) >> 13)
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+j))))
	switch G + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		e = c
	}
a:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(T+b)))
	if S < q {
		c = e
		b = q
		goto g
	}
d:
	if l0 < 1 {
		goto e
	}
	d = l0
k:
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	r = int32(uint32(d) >> 5)
	ah = *(*int64)(unsafe.Add(a, uint32(U+r&67108608+r&224)))
	if int64(uint64(ah)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto e
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)+4))
	s = 195
	Fn2513(m, base.F64_convert_i32_u(X), s)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d)+8))
	Fn2513(m, base.F64_convert_i32_u(Z), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + d
	l = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l < 1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[3]))
	h = aa + int32(uint32(l)>>5)&67108832
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if ai&i == 0 {
		goto b
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[158]))
	if ac == ab {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if aj&i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[121])) = 1
l:
	z = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if z&i != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = z | i
b:
	v = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if v == 0 {
		w = t
		goto m
	}
	Fn2513(m, base.F64_convert_i32_s(v), 72)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	w = ad
m:
	x = *(*int32)(unsafe.Add(a, uint32(w+d)))
	if 0 < x {
		d = x
		goto k
	}
e:
	return
f:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Q = 253
	*(*uint8)(unsafe.Add(a, uint32(P+o))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	e = R
	goto a
j:
	if b&8191 != 0 {
		e = c
		goto a
	}
	goto f
i:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[84]))
	k = I + j*12
	J = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if J&8 == H {
		p = j
		goto n
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)+8))
	p = K
n:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	N = base.I32_rem_u_s(b-p<<13, L)
	if N == 0 {
		goto f
	}
	e = c
	goto a
}
func Fn2569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, G, H, I, j, J, K, L, N, O, k, x, l, y, z, n int32
	var A, P, Q, R, o, B, C, b, e, p, S, q, T, U, r, s int32
	var c, V, W, X, t, Y, f, D, Z, u, v, d, aa, ab, ac, w int32
	var E int32
	var g int64
	var h, ad, i, ae float64
	_, _, _ = P, U, Z
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(l0)>>4)))))
	switch H + -245 {
	case 0, 1, 4:
		goto b
	default:
	case 5:
		goto f
	}
	Fn2558(m, l0)
	a = m.M
b:
	return
f:
	I = *(*int32)(unsafe.Add(a, _consts[79]))
	j = int32(uint32(l0) >> 13)
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+j))))
	switch J + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
		k = F
	}
d:
	x = k + l0
	if uint32(x) < uint32(l2) {
		goto i
	}
	l = l2
j:
	y = l1 - l0
	if uint32(l1) < uint32(y) {
		goto k
	}
	z = y
l:
	n = z&-8 + l0
	if uint32(l) <= uint32(n) {
		goto b
	}
	A = int32(uint32(l-n) >> 3)
	if A == 0 {
		goto b
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	o = Q + n
	B = A
m:
	g = *(*int64)(unsafe.Add(a, uint32(o)))
	if uint64(g) < 18444492273895866368 {
		goto a
	}
	C = base.I32_wrap_i64(int64(uint64(g) >> 43))
	b = C & 255
	if uint32(b) < 3 {
		goto a
	}
	e = base.I32_wrap_i64(g)
	if b != 4 {
		goto n
	}
	if g&4398046511104 == 0 {
		goto a
	}
	h = base.F64_add(base.F64_convert_i32_u(e), float64(2.251799813685248e+15))
	p = 4
	S = *(*int32)(unsafe.Add(a, _consts[159]))
	if S != 0 {
		goto o
	}
	Fn2516(m, h, p)
	a = m.M
a:
	E = B + -1
	if E != 0 {
		o = o + 8
		B = E
		goto m
	}
	goto b
h:
	N = *(*int32)(unsafe.Add(a, _consts[84]))
	O = *(*int32)(unsafe.Add(a, uint32(N+j*12)+8))
	k = O << 13
	goto d
g:
	K = *(*int32)(unsafe.Add(a, _consts[84]))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(K+j*12))))
	k = L
	goto d
i:
	l = x
	goto j
k:
	z = 0
	goto l
n:
	if e == 0 {
		goto a
	}
	if uint32(R) <= uint32(e) {
		goto p
	}
	if C&127 == 67 {
		goto a
	}
p:
	i = base.F64_convert_i32_u(e)
	Y = *(*int32)(unsafe.Add(a, _consts[159]))
	if Y != 0 {
		goto q
	}
	Fn2516(m, i, b)
	a = m.M
e:
	goto a
o:
	q = base.I32_trunc_sat_f64_s(h)
	if q == 0 {
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if q < 1 {
		goto r
	}
	if !(uint32(q) < uint32(T)) {
	}
r:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[125]))
	s = *(*int32)(unsafe.Add(a, _consts[124]))
	if s == 16 {
		c = r << 4
		V = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = V
		W = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = p
		ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[126])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = h
		*(*int32)(unsafe.Add(a, _consts[125])) = (r + 1) & 15
		Fn2516(m, ad, W)
		a = m.M
		goto a
	}
	X = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[160]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[127]))) = p
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[126]))) = h
	goto a
q:
	f = base.I32_trunc_sat_f64_s(i)
	if f != 0 {
		goto s
	}
	if b != 4 {
		goto c
	}
s:
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if b&-129 != 67 {
		goto t
	}
	if uint32(f) < uint32(D) {
		goto c
	}
t:
	if f < 1 {
		goto u
	}
	if !(uint32(f) < uint32(D)) {
	}
u:
	Z = 0
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	v = *(*int32)(unsafe.Add(a, _consts[124]))
	if v != 16 {
		goto v
	}
	d = u << 4
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[160]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127]))) = b
	ae = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[126])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[126]))) = i
	*(*int32)(unsafe.Add(a, _consts[125])) = (u + 1) & 15
	Fn2516(m, ae, ab)
	a = m.M
	goto e
c:
	goto e
v:
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160]))) = ac
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[127]))) = b
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[126]))) = i
	goto c
}
func Fn2570(m *base.Module, l0 int32) {
	a := m.M
	var c, e, X, f, Y, Z, aa, k, z, ab, ac, A, ad, B, ae, b int32
	var l, af, C, D, ag, ah, ai, aj, n, ak, al, am, an, ao, o, E int32
	var p, F, G, q, H, ap, aq, ar, r, I, J, s, g, K, as, L int32
	var N, at, au, O, d, av, aw, P, ax, ay, az, aA, t, aB, aC, aD int32
	var aE, aF, u, Q, v, R, S, w, T, aG, aH, aI, x, U, V, y int32
	var h, W int32
	var aJ, aK, i, aL, aM, j int64
	_, _ = ap, aG
	c = l0 << 9
	e = c + 512
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	f = int32(uint32(c) >> 13)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+f))))
	switch Y + -1 {
	case 0:
		goto i
	case 1:
		O = f
		goto f
	case 2:
		goto j
	default:
	}
c:
	return
f:
	d = O << 13
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(d) < uint32(av) {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, _consts[3]))
	P = aw + int32(uint32(d)>>5)
	aL = *(*int64)(unsafe.Add(a, uint32(P)))
	aM = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aL&(aM^-1)&1 == 0 {
		goto c
	}
k:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[12]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(d)>>4)))))
	switch az + -245 {
	case 0, 1, 4:
		goto d
	default:
	case 5:
		goto l
	}
	Fn2558(m, d)
	a = m.M
d:
	goto c
j:
	at = *(*int32)(unsafe.Add(a, _consts[84]))
	au = *(*int32)(unsafe.Add(a, uint32(at+f*12)+8))
	O = au
	goto f
i:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[84]))
	k = aa + f*12
	z = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ab&8 == Z {
		A = f
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = ac
m:
	ad = base.I32_rem_u_s(c-A<<13, z)
	B = c - ad
	if uint32(e) <= uint32(B) {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	b = B
	l = ae
n:
	if uint32(b) < uint32(l) {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	C = int32(uint32(b) >> 5)
	D = af + C&134217472 + C&224
	aJ = *(*int64)(unsafe.Add(a, uint32(D)))
	aK = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if aJ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(aK^-1) == 0 {
		L = l
		goto p
	}
o:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[12]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(b)>>4)))))
	switch ai + -245 {
	case 0, 1, 4:
		goto e
	default:
	case 5:
		goto q
	}
	Fn2558(m, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	L = as
p:
	N = b + z
	if uint32(N) < uint32(e) {
		b = N
		l = L
		goto n
	}
	goto c
q:
	aj = *(*int32)(unsafe.Add(a, _consts[79]))
	n = int32(uint32(b) >> 13)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+n))))
	switch ak + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
		o = ag
	}
g:
	E = o + b
	if uint32(E) < uint32(e) {
		goto t
	}
	p = e
u:
	F = c - b
	if uint32(c) < uint32(F) {
		goto v
	}
	G = F
w:
	q = G&-8 + b
	if uint32(p) <= uint32(q) {
		goto e
	}
	H = int32(uint32(p-q) >> 3)
	if H == 0 {
		goto e
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[0]))
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	r = aq + q
	I = H
x:
	i = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(i) < 18444492273895866368 {
		goto a
	}
	J = base.I32_wrap_i64(int64(uint64(i) >> 43))
	s = J & 255
	if uint32(s) < 3 {
		goto a
	}
	g = base.I32_wrap_i64(i)
	if s != 4 {
		goto y
	}
	if i&4398046511104 == 0 {
		goto a
	}
	Fn2513(m, base.F64_add(base.F64_convert_i32_u(g), float64(2.251799813685248e+15)), 4)
	a = m.M
a:
	K = I + -1
	if K != 0 {
		r = r + 8
		I = K
		goto x
	}
	goto e
s:
	an = *(*int32)(unsafe.Add(a, _consts[84]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+n*12)+8))
	o = ao << 13
	goto g
r:
	al = *(*int32)(unsafe.Add(a, _consts[84]))
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al+n*12))))
	o = am
	goto g
t:
	p = E
	goto u
v:
	G = 0
	goto w
y:
	if g == 0 {
		goto a
	}
	if uint32(ar) <= uint32(g) {
		goto z
	}
	if J&127 == 67 {
		goto a
	}
z:
	Fn2513(m, base.F64_convert_i32_u(g), s)
	a = m.M
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, _consts[79]))
	t = int32(uint32(d) >> 13)
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+t))))
	switch aB + -1 {
	case 0:
		goto A
	case 1:
		goto B
	default:
		u = ax
	}
h:
	Q = u + d
	if uint32(Q) < uint32(e) {
		goto C
	}
	v = e
D:
	R = c - d
	if uint32(c) < uint32(R) {
		goto E
	}
	S = R
F:
	w = S&-8 + d
	if uint32(v) <= uint32(w) {
		goto d
	}
	T = int32(uint32(v-w) >> 3)
	if T == 0 {
		goto d
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*int32)(unsafe.Add(a, _consts[1]))
	x = aH + w
	U = T
G:
	j = *(*int64)(unsafe.Add(a, uint32(x)))
	if uint64(j) < 18444492273895866368 {
		goto b
	}
	V = base.I32_wrap_i64(int64(uint64(j) >> 43))
	y = V & 255
	if uint32(y) < 3 {
		goto b
	}
	h = base.I32_wrap_i64(j)
	if y != 4 {
		goto H
	}
	if j&4398046511104 == 0 {
		goto b
	}
	Fn2513(m, base.F64_add(base.F64_convert_i32_u(h), float64(2.251799813685248e+15)), 4)
	a = m.M
b:
	W = U + -1
	if W != 0 {
		x = x + 8
		U = W
		goto G
	}
	goto d
B:
	aE = *(*int32)(unsafe.Add(a, _consts[84]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t*12)+8))
	u = aF << 13
	goto h
A:
	aC = *(*int32)(unsafe.Add(a, _consts[84]))
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(aC+t*12))))
	u = aD
	goto h
C:
	v = Q
	goto D
E:
	S = 0
	goto F
H:
	if h == 0 {
		goto b
	}
	if uint32(aI) <= uint32(h) {
		goto I
	}
	if V&127 == 67 {
		goto b
	}
I:
	Fn2513(m, base.F64_convert_i32_u(h), y)
	a = m.M
	goto b
}
func Fn2574(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var e, f, g, h, i, c, j int64
	var k, p, q, d, l, n, r, o int32
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = e + -1
	if 3 < uint64(f) {
		goto a
	}
	switch base.I32_wrap_i64(f) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	g = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(g) {
		goto e
	}
	h = g
f:
	c = h
b:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	o = r + l0
	*(*int32)(unsafe.Add(a, uint32(o))) = l1 + 1
	if c == 0 {
		goto g
	}
	j = c
h:
	*(*int64)(unsafe.Add(a, uint32(o+l1<<3)+16)) = j
	return
a:
	c = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
d:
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
	n = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(n) | -2212217395085312
	goto b
e:
	h = 9221120237041090560
	goto f
c:
	k = Fn2481(m, 0, 4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + q
	i = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_lt(b, float64(0))
	if uint64(i) < 4294967296 {
		goto l
	}
	l = 2
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	n = k
	goto j
k:
	return
l:
	l = 1
	goto m
g:
	j = -2243003720663040
	goto h
}
func Fn2575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var e, f, g, h, i, c, j int64
	var k, p, q, d, l, n, r, o int32
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = e + -1
	if 3 < uint64(f) {
		goto a
	}
	switch base.I32_wrap_i64(f) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	g = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(g) {
		goto e
	}
	h = g
f:
	c = h
b:
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	o = r + l0
	*(*int32)(unsafe.Add(a, uint32(o))) = l1 + 1
	if c == 0 {
		goto g
	}
	j = c
h:
	*(*int64)(unsafe.Add(a, uint32(o+l1<<3)+16)) = j
	return
a:
	c = e<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
d:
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
	n = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(n) | -2212217395085312
	goto b
e:
	h = 9221120237041090560
	goto f
c:
	k = Fn2481(m, 0, 4)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	d = k + q
	i = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_lt(b, float64(0))
	if uint64(i) < 4294967296 {
		goto l
	}
	l = 2
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	n = k
	goto j
k:
	return
l:
	l = 1
	goto m
g:
	j = -2243003720663040
	goto h
}
func Fn2580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, A, al, c, e, am, an, ao, o, ap, B, p, g, aq, ar, C int32
	var as, at, au, av, D, E, q, h, aw, ax, ay, F, az, d, f, aA int32
	var aB, aC, r, aD, G, s, i, aE, aF, H, aG, aH, aI, aJ, b, I int32
	var J, j, K, L, aK, N, aL, O, t, P, aM, aN, Q, aO, R int32
	var aP, aQ, S, u, aR, aS, T, U, v, V, w, W, X, k, Y, Z int64
	var aa, aT, aU, aV, ab, x, aW, aX, ac, ad, y, ae, z, af, ag, l int64
	var ah, ai, aj, aY, ak int64
	_, _, _, _, _, _ = an, as, av, aB, aG, aJ
	n = l1 << 4
	if uint32(n) < 8192 {
		goto g
	}
	A = 37
	al = m.G0
	c = al - 32
	m.G0 = c
	e = n | 8
b:
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	if am != 0 {
		goto h
	}
	Fn2505(m)
	a = m.M
	goto b
a:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(J+b))) = l0
	if l1 == I {
		R = J
		goto i
	}
	if l1 == 1 {
		P = I
		goto j
	}
	j = b + 32
	K = 0
k:
	L = 0
	aK = *(*int32)(unsafe.Add(a, _consts[0]))
	N = aK + j
	*(*uint8)(unsafe.Add(a, uint32(N+-16))) = uint8(L)
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(N+-24))) = ak
	aL = *(*int32)(unsafe.Add(a, _consts[0]))
	O = aL + j
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(O+-8))) = ak
	t = K + 2
	if l1&-2 != t {
		j = j + 32
		K = t
		goto k
	}
	if l1&1 == 0 {
		goto l
	}
	P = t
j:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = aN + b + P<<4
	*(*int64)(unsafe.Add(a, uint32(Q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(Q)+16)) = uint8(aM)
l:
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	R = aO
i:
	*(*int32)(unsafe.Add(a, uint32(R+b)+4)) = l1
	return b
g:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[161]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[9]))))
	q = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[11])))
	if uint32(aw) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10]))) = h + E
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(h)>>4)))) = uint8(ay)
	b = h
	goto a
n:
	b = C
	goto a
o:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	av = Fn2475(m, au, 16784746, c)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10]))) = g + B
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(g)>>4)))) = uint8(A)
	C = g
	goto c
h:
	an = 0
	aP = *(*int64)(unsafe.Add(a, _consts[64]))
	aQ = *(*int64)(unsafe.Add(a, _consts[65]))
	S = aP + aQ
	u = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aR = *(*int64)(unsafe.Add(a, _consts[67]))
	if aR < 51 {
		w = u
		goto q
	}
	aS = *(*int64)(unsafe.Add(a, _consts[68]))
	T = aS << 1
	U = 134217728
	if T < U {
		goto r
	}
	v = U
s:
	if u < v {
		goto t
	}
	V = u
u:
	w = V
q:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(X) < uint64(W) {
		goto v
	}
	k = 0
w:
	Y = 1048576
	if uint64(Y) < uint64(k) {
		goto x
	}
	Z = Y
y:
	if uint64(k) < uint64(w) {
		goto z
	}
	aa = w
A:
	if S < aa {
		goto B
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, S)
	a = m.M
B:
	if uint32(e) < 8193 {
		goto C
	}
	ao = Fn2525(m, e, A)
	a = m.M
	C = ao
	goto c
r:
	v = T
	goto s
t:
	V = v
	goto u
v:
	k = int64(uint64(W-X) >> 2)
	goto w
x:
	Z = k
	goto y
z:
	aa = Z
	goto A
C:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	ap = Fn2523(m, o)
	a = m.M
	if ap == 0 {
		goto o
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[9]))))
	p = o * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[11])))
	if uint32(aq) <= uint32(g) {
		e = B
		goto b
	}
	goto p
m:
	F = 37
	az = m.G0
	d = az - 32
	m.G0 = d
	f = E
d:
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	if aA != 0 {
		goto D
	}
	Fn2505(m)
	a = m.M
	goto d
E:
	b = H
	goto a
F:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aY = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aI = *(*int32)(unsafe.Add(a, _consts[63]))
	aJ = Fn2475(m, aI, 16784746, d)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 32
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10]))) = i + G
	aF = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(i)>>4)))) = uint8(F)
	H = i
	goto e
D:
	aB = 0
	aU = *(*int64)(unsafe.Add(a, _consts[64]))
	aV = *(*int64)(unsafe.Add(a, _consts[65]))
	ab = aU + aV
	x = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aW = *(*int64)(unsafe.Add(a, _consts[67]))
	if aW < 51 {
		z = x
		goto G
	}
	aX = *(*int64)(unsafe.Add(a, _consts[68]))
	ac = aX << 1
	ad = 134217728
	if ac < ad {
		goto H
	}
	y = ad
I:
	if x < y {
		goto J
	}
	ae = x
K:
	z = ae
G:
	af = 134217728
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(ag) < uint64(af) {
		goto L
	}
	l = 0
M:
	ah = 1048576
	if uint64(ah) < uint64(l) {
		goto N
	}
	ai = ah
O:
	if uint64(l) < uint64(z) {
		goto P
	}
	aj = z
Q:
	if ab < aj {
		goto R
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, ab)
	a = m.M
R:
	if uint32(f) < 8193 {
		goto S
	}
	aC = Fn2525(m, f, F)
	a = m.M
	H = aC
	goto e
H:
	y = ac
	goto I
J:
	ae = y
	goto K
L:
	l = int64(uint64(af-ag) >> 2)
	goto M
N:
	ai = l
	goto O
P:
	aj = ai
	goto Q
S:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[61]))))
	aD = Fn2523(m, r)
	a = m.M
	if aD == 0 {
		goto F
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[9]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[10])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	if uint32(aE) <= uint32(i) {
		f = G
		goto d
	}
	goto f
	goto f
}
func Fn2594(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, g, h, t, i, c, j, S, k, T, u, d, e, b, v, U int32
	var V, w, W, X, Y, Z, x, aa, ab, ac, ad, l, n, y, ae, af int32
	var z, A, B, C, D, E, o, p, F, ag, ah, G, H, I, J, K int32
	var L, q, r, N, ai, aj, O, P, Q, R, f int32
	var ak, al float64
	var am, an, ao, ap int64
	s = 1
	ak = *(*float64)(unsafe.Add(a, uint32(l0)))
	g = base.I32_trunc_sat_f64_u(ak)
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(al)
	if g == h {
		f = s
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	i = t + g
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	j = t + h
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if c == S {
		goto d
	}
	return 0
a:
	return f
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != T {
		goto e
	}
	u = 4
	d = j + u
	e = i + u
	b = c << (uint(base.B2i32(k == 67)) % 32)
	if 8 < uint32(int32(int64(b)+int64(int32(-8)))) {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(e)))
	an = *(*int64)(unsafe.Add(a, uint32(d)))
	v = -8
	ao = *(*int64)(unsafe.Add(a, uint32(int32(int64(e)+int64(b))+v)))
	ap = *(*int64)(unsafe.Add(a, uint32(int32(int64(d)+int64(b))+v)))
	return base.B2i32(am == an) & base.B2i32(ao == ap)
e:
	if k != 195 {
		goto g
	}
	if c != 0 {
		goto h
	}
	J = 1
i:
	return J
f:
	if b&-4 == 4 {
		U = *(*int32)(unsafe.Add(a, uint32(e)))
		V = *(*int32)(unsafe.Add(a, uint32(d)))
		w = -4
		W = *(*int32)(unsafe.Add(a, uint32(int32(int64(e)+int64(b))+w)))
		X = *(*int32)(unsafe.Add(a, uint32(int32(int64(d)+int64(b))+w)))
		return base.B2i32(U == V) & base.B2i32(W == X)
	}
	if 3 < uint32(b) {
		goto j
	}
	if b == 0 {
		f = s
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if Y == Z {
		goto k
	}
	return 0
j:
	if b == 0 {
		goto l
	}
	l = e
	n = d
	y = b
m:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	z = ae - af
	if z != 0 {
		C = z
		goto n
	}
	A = 1
	B = y + -1
	if B != 0 {
		l = l + A
		n = n + A
		y = B
		goto m
	}
l:
	C = 0
n:
	return base.B2i32(C == 0)
k:
	x = 1
	if b == x {
		f = x
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(i)+5)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+5)))
	if aa != ab {
		f = 0
		goto a
	}
	if b == 2 {
		f = 1
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i)+6)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j)+6)))
	return base.B2i32(ac == ad)
g:
	if c != 0 {
		goto o
	}
	R = 1
p:
	f = R
	goto a
h:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	E = 4
	o = D + g + E
	p = D + h + E
	F = c
q:
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ag != ah {
		goto r
	}
	G = 1
	H = F + -1
	if H == 0 {
		I = G
		goto b
	}
	o = o + G
	p = p + 2
	F = H
	goto q
b:
	J = I
	goto i
r:
	I = 0
	goto b
o:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = 4
	q = K + h + L
	r = K + g + L
	N = c
s:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ai != aj {
		goto t
	}
	O = 1
	P = N + -1
	if P == 0 {
		Q = O
		goto c
	}
	q = q + O
	r = r + 2
	N = P
	goto s
c:
	R = Q
	goto p
t:
	Q = 0
	goto c
}
func Fn2618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) {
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
func Fn2619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, F, G, am, g, i, an, ao, ap, s, aq, k, t, d, ar, as int32
	var at, H, I, J, au, av, l, aw, ax, ay, az, K, n, u, e, aA int32
	var aB, aC, L, N, O, aD, aE, aF, h, j, aG, aH, aI, v, aJ, o int32
	var w, f, aK, aL, aM, P, Q, R, aN, aO, p, aP, aQ, aR, aS, c int32
	var aT, aU, aV, x, aW, aX, aY, y, aZ, a0, S, a1, a2, a3, a4, T int32
	var a5, a6, U, z, a7, a8, V, W, A, X, B, Y, Z, q, aa, ab int64
	var ac, a9, ba, bb, ad, C, bc, bd, ae, af, D, ag, E, ah, ai, r int64
	var aj, ak, al, be int64
	_, _, _, _, _, _ = ao, aw, az, aH, aP, aS
	b = l0
	F = l1 + l2<<3
	G = F + 168
	if uint32(G) < 8193 {
		goto h
	}
	am = m.G0
	g = am - 32
	m.G0 = g
	i = G
e:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	if an != 0 {
		goto i
	}
	Fn2505(m)
	a = m.M
	goto e
b:
	if c < 1 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	if aU == aT {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[79]))
	x = int32(uint32(c) >> 13)
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(aV+x))))
	switch aW + -1 {
	case 0:
		goto j
	case 1:
		goto k
	default:
	}
a:
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	T = a4 + c
	*(*int32)(unsafe.Add(a, uint32(T)+116)) = c
	return T
h:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(F+175)>>3))+uint32(_consts[61]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[9]))))
	u = K * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[11])))
	if uint32(aA) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10]))) = e + n
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == 250 {
		goto m
	}
	L = aB
n:
	if uint32(b) < 196 {
		goto o
	}
	N = L
p:
	if b != 0 {
		goto q
	}
	O = -2
r:
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(e)>>4)))) = uint8(O)
	if b != 0 {
		c = e
		goto b
	}
	if n == 0 {
		c = e
		goto b
	}
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aE+e, aD, n)
	c = e
	goto b
s:
	c = l
	goto b
t:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a9) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	az = Fn2475(m, ay, 16784746, g)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10]))) = d + k
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == 250 {
		goto v
	}
	H = as
w:
	if uint32(b) < 196 {
		goto x
	}
	I = H
y:
	if b != 0 {
		goto z
	}
	J = -2
A:
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(d)>>4)))) = uint8(J)
	if b != 0 {
		l = d
		goto c
	}
	if k == 0 {
		l = d
		goto c
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, av+d, au, k)
	l = d
	goto c
i:
	ao = 0
	a5 = *(*int64)(unsafe.Add(a, _consts[64]))
	a6 = *(*int64)(unsafe.Add(a, _consts[65]))
	U = a5 + a6
	z = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	a7 = *(*int64)(unsafe.Add(a, _consts[67]))
	if a7 < 51 {
		B = z
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[68]))
	V = a8 << 1
	W = 134217728
	if V < W {
		goto C
	}
	A = W
D:
	if z < A {
		goto E
	}
	X = z
F:
	B = X
B:
	Y = 134217728
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(Z) < uint64(Y) {
		goto G
	}
	q = 0
H:
	aa = 1048576
	if uint64(aa) < uint64(q) {
		goto I
	}
	ab = aa
J:
	if uint64(q) < uint64(B) {
		goto K
	}
	ac = B
L:
	if U < ac {
		goto M
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, U)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	ap = Fn2525(m, i, b)
	a = m.M
	l = ap
	goto c
C:
	A = V
	goto D
E:
	X = A
	goto F
G:
	q = int64(uint64(Y-Z) >> 2)
	goto H
I:
	ab = q
	goto J
K:
	ac = ab
	goto L
N:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[61]))))
	aq = Fn2523(m, s)
	a = m.M
	if aq == 0 {
		goto t
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[9]))))
	t = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[10])))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[11])))
	if uint32(ar) <= uint32(d) {
		i = k
		goto e
	}
	goto u
v:
	H = b
	goto w
x:
	I = b
	goto y
z:
	J = I
	goto A
l:
	aF = m.G0
	h = aF - 32
	m.G0 = h
	j = n
f:
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	if aG != 0 {
		goto O
	}
	Fn2505(m)
	a = m.M
	goto f
m:
	L = b
	goto n
o:
	N = b
	goto p
q:
	O = N
	goto r
P:
	c = p
	goto b
Q:
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	be = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(be) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[63]))
	aS = Fn2475(m, aR, 16784746, h)
	a = m.M
	Fn1303(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10]))) = f + o
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[12]))
	if b == 250 {
		goto S
	}
	P = aL
T:
	if uint32(b) < 196 {
		goto U
	}
	Q = P
V:
	if b != 0 {
		goto W
	}
	R = -2
X:
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(f)>>4)))) = uint8(R)
	if b != 0 {
		p = f
		goto d
	}
	if o == 0 {
		p = f
		goto d
	}
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aO+f, aN, o)
	p = f
	goto d
O:
	aH = 0
	ba = *(*int64)(unsafe.Add(a, _consts[64]))
	bb = *(*int64)(unsafe.Add(a, _consts[65]))
	ad = ba + bb
	C = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	bc = *(*int64)(unsafe.Add(a, _consts[67]))
	if bc < 51 {
		E = C
		goto Y
	}
	bd = *(*int64)(unsafe.Add(a, _consts[68]))
	ae = bd << 1
	af = 134217728
	if ae < af {
		goto Z
	}
	D = af
aa:
	if C < D {
		goto ab
	}
	ag = C
ac:
	E = ag
Y:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[50])))
	if uint64(ai) < uint64(ah) {
		goto ad
	}
	r = 0
ae:
	aj = 1048576
	if uint64(aj) < uint64(r) {
		goto af
	}
	ak = aj
ag:
	if uint64(r) < uint64(E) {
		goto ah
	}
	al = E
ai:
	if ad < al {
		goto aj
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn2524(m, ad)
	a = m.M
aj:
	if uint32(j) < 8193 {
		goto ak
	}
	aI = Fn2525(m, j, b)
	a = m.M
	p = aI
	goto d
Z:
	D = ae
	goto aa
ab:
	ag = D
	goto ac
ad:
	r = int64(uint64(ah-ai) >> 2)
	goto ae
af:
	ak = r
	goto ag
ah:
	al = ak
	goto ai
ak:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[61]))))
	aJ = Fn2523(m, v)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[9]))))
	w = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[10])))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[11])))
	if uint32(aK) <= uint32(f) {
		j = o
		goto f
	}
	goto R
S:
	P = b
	goto T
U:
	Q = b
	goto V
W:
	R = Q
	goto X
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[12]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(c)>>4)))) = uint8(b)
	goto a
k:
	if c&8191 != 0 {
		goto a
	}
	goto g
j:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[84]))
	y = aY + x*12
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if aZ&8 == aX {
		S = x
		goto al
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	S = a0
al:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	a2 = base.I32_rem_u_s(c-S<<13, a1)
	if a2 == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn2634(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, t, u, c, f, g, h, i, j, v, w, d, k, l, x int32
	var b float64
	var n, o, p, q, r, e int64
	s = *(*int32)(unsafe.Add(a, _consts[162]))
	if uint32(l0) < uint32(s) {
		goto d
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[163]))
	c = l0<<1 + 64
	f = 3
	g = Fn906(m, u, c<<(uint(f)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[163])) = g
	h = *(*int32)(unsafe.Add(a, _consts[162]))
	i = (c - h) << (uint(f) % 32)
	if i == t {
		goto e
	}
	base.MemoryFill(m, g+h<<3, int32(0), i)
e:
	*(*int32)(unsafe.Add(a, _consts[162])) = c
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = n + -1
	if 3 < uint64(o) {
		goto a
	}
	switch base.I32_wrap_i64(o) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	p = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(p) {
		goto g
	}
	q = p
h:
	e = q
b:
	x = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(x+l0<<3))) = e
	return
a:
	e = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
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
	l = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	e = base.I64_extend_i32_u(l) | -2212217395085312
	goto b
g:
	q = 9221120237041090560
	goto h
c:
	j = Fn2481(m, 0, 4)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + w
	r = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = base.F64_lt(b, float64(0))
	if uint64(r) < 4294967296 {
		goto l
	}
	k = 2
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
	l = j
	goto j
k:
	return
l:
	k = 1
	goto m
}
func Fn2639(m *base.Module, l0 float64, l1 int32) float64 {
	var a, c, f, g, h, i int64
	var b, j, k, d, l, n, o int32
	var e float64
	if base.F64_ne(l0, l0) != 0 {
		e = l0
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	if 9218868437227405312 <= uint64(a&9223372036854775807) {
		e = l0
		goto a
	}
	c = a & int64(-9223372036854775807-1)
	f = a << 1
	g = int64(uint64(f) >> 53)
	if g == 0 {
		goto b
	}
	b = base.I32_wrap_i64(g)
c:
	if l1 < 0 {
		goto d
	}
	if l1 <= 2046-b {
		goto e
	}
	return base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), l0)
f:
	return base.F64_reinterpret_i64(a - base.I64_extend_i32_u(d)<<52)
a:
	return e
b:
	b = 11 - base.I32_wrap_i64(base.I64_clz(f))
	goto c
d:
	k = 0
	d = k - l1
	if k-b < l1 {
		goto f
	}
	if -52-b <= l1 {
		goto g
	}
	return base.F64_reinterpret_i64(c)
e:
	j = b + l1
	if !(0 < j) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(l1))%64) | c)
	}
	if !(0 < b) {
		return base.F64_reinterpret_i64(a<<(uint(base.I64_extend_i32_u(1-b))%64)&4503599627370495 | base.I64_extend_i32_u(j)<<52 | c)
	}
	return base.F64_reinterpret_i64(base.I64_extend_i32_u(l1)<<52 + a)
g:
	if 0 < b {
		goto h
	}
	h = 0
i:
	l = 1 - (l1 + b)
	if d < l {
		goto j
	}
	n = l
k:
	o = n + -1
	i = 1
	e = base.F64_copysign(base.F64_reinterpret_i64(int64(uint64(int64(uint64(h|a&4503599627370495)>>(uint(base.I64_extend_i32_u(o))%64))+i)>>(uint(i)%64))&(base.I64_extend_i32_u(base.B2i32(base.I64_ctz(a) == base.I64_extend_i32_u(o&63)))^-1)), l0)
	goto a
h:
	h = 4503599627370496
	goto i
j:
	n = d
	goto k
}
func Fn2650(m *base.Module, l0 float64) float64 {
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
	F = *(*float64)(unsafe.Add(G, uint32(k<<3)+uint32(_consts[164])))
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
