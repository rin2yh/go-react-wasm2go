package p35

import (
	base "github.com/rin2yh/goreact/internal/engineserver/base"
	_ "github.com/rin2yh/goreact/internal/engineserver/p34"
	"math"
	"unsafe"
)

func Fn45(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n int32
	var o float64
	var d, p, q, r, s, t, u, v, w, x, y, z, e int64
	f = m.G0
	b = f - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+144)) < 131073 {
		goto b
	}
	Fn390(m, b+144)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	o = *(*float64)(unsafe.Add(a, uint32(c)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = o
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	p = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn1867(m, b+112, b+64, 70752, 1084296)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	Fn1867(m, b+96, b+48, 70608, 1084368)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1159(m, b+80, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto c
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
d:
	m.G0 = b + 2192
	return
a:
	return
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto d
}
func Fn55(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn390(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn471(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn1756(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn97(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e int32
	var l, n, o, p, q, r, s, t, u, v int64
	var w float64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+64)) < 131073 {
		goto b
	}
	Fn390(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
b:
	Fn92(m, b+48, l1)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	Fn1867(m, b+48, b+32, 69208, 1148376)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if k == 0 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(w) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2112
	return
a:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn99(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, e, f, g int32
	var q, r, s float64
	var d, h, i, t, u, v, w, x, y, z, A, B, C, D, E int64
	j = m.G0
	b = j - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+160)) < 131073 {
		goto a
	}
	Fn390(m, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	c = n + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+1352))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+1448))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1456)))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1360)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1166(m, b+112, b+80, b+64, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		g = e
		goto e
	}
c:
	g = b
e:
	B = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
f:
	m.G0 = b + 2208
	return
b:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto f
}
func Fn100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f int32
	var n, o float64
	var p, q, r, s, t, u, v, w, x, y int64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn92(m, b+32, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	n = *(*float64)(unsafe.Add(a, uint32(l5)))
	if k|base.I32_trunc_sat_f64_u(n) != 0 {
		goto d
	}
	c = l4
e:
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto f
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	o = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(o) != 0) != 0 {
		f = d
		goto g
	}
c:
	f = b
g:
	v = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
h:
	m.G0 = b + 2096
	return
b:
	return
d:
	c = l5
	goto e
f:
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto h
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, n, J, o, p, h, e, K, L, N, O, d int32
	var q, P, f, r, s, t, Q, u, R, i, v, w, S, x, T, j int32
	var k, l int32
	var U, c, V float64
	var y, W, z, A, B, C, D, g, E, X, Y, Z, aa, ab, ac, ad int64
	var ae int64
	F = m.G0
	b = F - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(G-(b+80)) < 131073 {
		goto b
	}
	Fn390(m, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
b:
	Fn92(m, b+64, l1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	J = 2
	o = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[3]))))
	h = o * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	if uint32(K) <= uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4]))) = e + p
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = 72
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	d = e
h:
	q = 0
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	f = P + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	r = n + d
	*(*int32)(unsafe.Add(a, uint32(r))) = 1
	*(*int64)(unsafe.Add(a, uint32(r)+16)) = -2234207627640832
	s = n + l1
	U = *(*float64)(unsafe.Add(a, uint32(s)+1480))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = U
	y = int64(*(*uint8)(unsafe.Add(a, uint32(s)+1488)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	W = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	t = b + 32
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	z = *(*int64)(unsafe.Add(a, uint32(t)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto a
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto i
	}
	B = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(B) {
		goto j
	}
	C = B
k:
	g = C
d:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	x = S + d
	*(*int32)(unsafe.Add(a, uint32(x))) = 2
	if g == 0 {
		goto l
	}
	E = g
m:
	*(*int64)(unsafe.Add(a, uint32(x+8)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_u(d)
	T = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if T == 0 {
		goto n
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	j = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if k < 6 {
		goto e
	}
	if k&2147483519 == 67 {
		goto e
	}
	V = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		l = j
		goto o
	}
e:
	l = b
o:
	ab = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
p:
	m.G0 = b + 2128
	return
c:
	return
g:
	O = Fn1760(m, p, 72)
	a = m.M
	d = O
	goto h
a:
	g = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
q:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	w = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
r:
	g = base.I64_extend_i32_u(w) | -2212217395085312
	goto d
j:
	C = 9221120237041090560
	goto k
f:
	Q = 0
	u = Fn1738(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	i = u + R
	D = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(c, float64(0))
	if uint64(D) < 4294967296 {
		goto s
	}
	v = 2
t:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = v
	w = u
	goto r
s:
	v = 1
	goto t
l:
	E = -2243003720663040
	goto m
n:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto p
}
func Fn103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var S, b, T, U, V, W, q, r, j, f, X, Y, Z, aa, e, s int32
	var ab, g, t, ac, u, ad, k, v, w, ae, af, x, ag, y, z, ah int32
	var A, ai, l, B, C, aj, D, ak, n, o, p int32
	var al, am, E, F, G, H, I, h, J, K, an, L, N, O, P, Q int64
	var i, R, ao, ap, aq, ar, as, at, au, av int64
	var c, aw, d, ax float64
	S = m.G0
	b = S - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(T-(b+96)) < 131073 {
		goto c
	}
	Fn390(m, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto d
	}
c:
	Fn92(m, b+80, l1)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto d
	}
	W = 2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[2])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	j = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	X = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(X) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = f + r
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = 72
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(f)>>4)))) = uint8(Z)
	e = f
k:
	s = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	g = ab + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	t = b + 48
	c = *(*float64)(unsafe.Add(a, uint32(t)))
	E = *(*int64)(unsafe.Add(a, uint32(t)+8))
	F = E + -1
	if 3 < uint64(F) {
		goto a
	}
	switch base.I32_wrap_i64(F) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto l
	}
	G = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(G) {
		goto m
	}
	H = G
n:
	h = H
e:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[0]))
	x = af + e
	*(*int32)(unsafe.Add(a, uint32(x))) = 1
	if h == 0 {
		goto o
	}
	J = h
p:
	*(*int64)(unsafe.Add(a, uint32(x+ae)+16)) = J
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	y = ag + l1
	aw = *(*float64)(unsafe.Add(a, uint32(y)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = aw
	K = int64(*(*uint8)(unsafe.Add(a, uint32(y)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	an = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	z = b + 32
	d = *(*float64)(unsafe.Add(a, uint32(z)))
	L = *(*int64)(unsafe.Add(a, uint32(z)+8))
	N = L + -1
	if 3 < uint64(N) {
		goto b
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto q
	}
	O = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(O) {
		goto r
	}
	P = O
s:
	i = P
f:
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	D = aj + e
	*(*int32)(unsafe.Add(a, uint32(D))) = 2
	if i == 0 {
		goto t
	}
	R = i
u:
	*(*int64)(unsafe.Add(a, uint32(D+8)+16)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(e)
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ak == 0 {
		goto v
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	n = b + 16
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if o < 6 {
		goto g
	}
	if o&2147483519 == 67 {
		goto g
	}
	ax = *(*float64)(unsafe.Add(a, uint32(n)))
	if base.B2i32(o != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ax) != 0) != 0 {
		p = n
		goto w
	}
g:
	p = b
w:
	as = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
x:
	m.G0 = b + 2144
	return
d:
	return
j:
	aa = Fn1760(m, r, 72)
	a = m.M
	e = aa
	goto k
a:
	h = E<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
l:
	if base.F64_ge(c, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
y:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	w = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
z:
	h = base.I64_extend_i32_u(w) | -2212217395085312
	goto e
m:
	H = 9221120237041090560
	goto n
h:
	ac = 0
	u = Fn1738(m, ac, 4)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, _consts[0]))
	k = u + ad
	I = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(c, float64(0))
	if uint64(I) < 4294967296 {
		goto A
	}
	v = 2
B:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = v
	w = u
	goto z
A:
	v = 1
	goto B
o:
	J = -2243003720663040
	goto p
b:
	i = L<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
D:
	i = base.I64_extend_i32_u(C) | -2212217395085312
	goto f
r:
	P = 9221120237041090560
	goto s
i:
	ah = 0
	A = Fn1738(m, ah, 4)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	l = A + ai
	Q = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = Q
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(d, float64(0))
	if uint64(Q) < 4294967296 {
		goto E
	}
	B = 2
F:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	C = A
	goto D
E:
	B = 1
	goto F
t:
	R = -2243003720663040
	goto u
v:
	au = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	goto x
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, l, f, n, c, d, e int32
	var o, p, q, r, s, t, u, v, w int64
	var x, y float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	Fn92(m, b+32, l1)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	f = l + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1552)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	x = *(*float64)(unsafe.Add(a, uint32(f)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = x
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == k {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	t = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 2096
	return
b:
	return
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	goto f
}
func Fn131(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn390(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn471(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn1756(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn146(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, c, d, e int32
	var o, p float64
	var g, q, r, s, t, u, v, w, x, y, z, A int64
	h = m.G0
	b = h - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+96)) < 131073 {
		goto a
	}
	Fn390(m, b+96)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
a:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	o = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = s
	Fn1160(m, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	p = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(p) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2144
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn149(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r int64
	var s float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn390(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2080
	return
c:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn152(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, j, k, l int32
	var n, o float64
	var d, p, q, r, s, t, u, e int64
	f = m.G0
	b = f - 2096
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn390(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	c = i + l1
	n = *(*float64)(unsafe.Add(a, uint32(c)+8))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2088)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2080)) = n
	if d != 1 {
		goto c
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
d:
	o = *(*float64)(unsafe.Add(a, uint32(b)+16))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = base.F64_add(o, float64(1))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
f:
	m.G0 = b + 2096
	return
b:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2088))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2080))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn477(m, b+16, b)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	goto d
e:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn155(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, i, j, e, d, z, A, B, C, c, D int32
	var k, E, l, F, n, G, o, H, p, q, I, J, K, L, r, N int32
	var s, O, f, g, h int32
	var P, Q float64
	var t, R, S, T, U, V, W, X, Y, Z, aa int64
	u = m.G0
	b = u - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+48)) < 131073 {
		goto b
	}
	Fn390(m, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
b:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[3]))))
	e = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(z) <= uint32(d) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = d + j
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = 37
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(B)
	c = d
f:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(D+c))) = x
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(F+c)+4)) = 1
	n = y + c
	P = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = P
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(t)
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto a
	}
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	if o == G {
		goto a
	}
	if uint32(c) < uint32(o) {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, _consts[10]))
	p = int32(uint32(c) >> 5)
	q = H + p&134217472 + p&224
	R = *(*int64)(unsafe.Add(a, uint32(q)))
	S = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if R&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(S^-1) == 0 {
		goto a
	}
g:
	I = *(*int32)(unsafe.Add(a, _consts[9]))
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(c)>>9)))) = uint8(J)
a:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	r = Fn1738(m, K, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	s = r + N
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(s))) = L + 47
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(r)
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto c
	}
	if g&2147483519 == 67 {
		goto c
	}
	Q = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Q) != 0) != 0 {
		h = f
		goto i
	}
c:
	h = b
i:
	X = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
j:
	m.G0 = b + 2096
	return
d:
	return
e:
	C = Fn1760(m, j, 37)
	a = m.M
	c = C
	goto f
h:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto j
}
func Fn178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn390(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn1170(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn1758(m, 42, 67216)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn529(m, b+64, b+16, 66616, b, 1251768, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn390(m, b+32)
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
	Fn1160(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto d
	goto d
}
func Fn182(m *base.Module, l0 int32, l1 int32, l2 int32, l3 float64, l4 int32) {
	a := m.M
	var C, b, D, E, F, p, q, i, f, G, H, I, J, g, K, L int32
	var h, r, s, t, u, c, N, O, v, P, Q, d, R, e, j, w int32
	var k, S, T, U, l, n, o, V, W, x, y, X int32
	var Y, Z, aa, ab float64
	var ac, ad, ae, z, A, af, B, ag, ah, ai int64
	C = m.G0
	b = C - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+64)) < 131073 {
		goto a
	}
	Fn390(m, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
a:
	Y = *(*float64)(unsafe.Add(a, uint32(l4)))
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	F = 4
	p = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	i = p * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	G = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(G) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = f + q
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	I = 7
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(f)>>4)))) = uint8(I)
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	h = L + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(F)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(K)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	r = g + 16
	s = 2147483647
	if uint32(r) < uint32(s) {
		goto e
	}
	t = s
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = t
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = u + base.I32_trunc_sat_f64_u(ab)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(N)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aa
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = l3
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = Y
	O = 4
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(O)
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[13])))
	if v != 0 {
		goto g
	}
	P = 0
	Q = m.G0
	d = Q - 32
	m.G0 = d
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[14])))
	j = Fn1828(m, e, e)
	a = m.M
	w = e << 3
	if w == P {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+S, k+94904, w)
h:
	if e < 1 {
		goto i
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 94904
	n = T
	o = U
j:
	z = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if z&-8796093022208 != -1618481116086272 {
		x = o
		goto k
	}
	V = Fn1837(m, base.I32_wrap_i64(z))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(V)
	A = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = A
	af = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = af
	Fn1834(m, j, n, d)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	x = W
k:
	y = n + 1
	if e != y {
		l = l + 8
		n = y
		o = x
		goto j
	}
i:
	m.G0 = d + 32
	B = 72
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = base.F64_convert_i32_u(j)
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	Fn721(m, b+32, b+16, 1058232, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
l:
	m.G0 = b + 2112
	return
b:
	return
c:
	J = Fn1760(m, q, 7)
	a = m.M
	g = J
	goto d
e:
	t = r
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(v)
	goto l
}
func Fn187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, c, D, E, F, G, b, H, d, I, e, f, J, K, L, N int32
	var g, O, h, i, P, Q, R, S, j, T, k, l, U, V, W, X int32
	var n, Y, o, p, Z, aa, ab, ac, ad, q, ae, r, s, af, ag, ah int32
	var ai, aj, t, ak, u, v, al, am, an, ao, w, ap, x, y, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, z, aA, aB, A, aC, aD, aE, aF int64
	var B int64
	C = m.G0
	c = C - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-c) < 131073 {
		goto a
	}
	Fn390(m, c)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto i
	}
a:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	b = G + l1
	H = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+1184)) = uint8(H)
	*(*int64)(unsafe.Add(a, uint32(b)+1176)) = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == F {
		goto b
	}
	if uint32(l1) < uint32(d) {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	e = int32(uint32(l1) >> 5)
	f = I + e&134217472 + e&224
	as = *(*int64)(unsafe.Add(a, uint32(f)))
	at = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if as&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(at^-1) == 0 {
		goto b
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[9]))
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(l1)>>9)))) = uint8(K)
b:
	L = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+1312)) = uint8(L)
	*(*int64)(unsafe.Add(a, uint32(b)+1304)) = 0
	N = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if g == N {
		goto c
	}
	if uint32(l1) < uint32(g) {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	h = int32(uint32(l1) >> 5)
	i = O + h&134217472 + h&224
	au = *(*int64)(unsafe.Add(a, uint32(i)))
	av = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(av^-1) == 0 {
		goto c
	}
k:
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(l1)>>9)))) = uint8(Q)
c:
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+1296)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(b)+1288)) = 0
	S = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	if j == S {
		goto d
	}
	if uint32(l1) < uint32(j) {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[10]))
	k = int32(uint32(l1) >> 5)
	l = T + k&134217472 + k&224
	aw = *(*int64)(unsafe.Add(a, uint32(l)))
	ax = *(*int64)(unsafe.Add(a, uint32(l)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ax^-1) == 0 {
		goto d
	}
l:
	U = *(*int32)(unsafe.Add(a, _consts[9]))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l1)>>9)))) = uint8(V)
d:
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+1280)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(b)+1272)) = 0
	X = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	if n == X {
		goto e
	}
	if uint32(l1) < uint32(n) {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	o = int32(uint32(l1) >> 5)
	p = Y + o&134217472 + o&224
	ay = *(*int64)(unsafe.Add(a, uint32(p)))
	az = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(az^-1) == 0 {
		goto e
	}
m:
	Z = *(*int32)(unsafe.Add(a, _consts[9]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(l1)>>9)))) = uint8(aa)
e:
	ab = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1328)) = uint8(ab)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1320)) = z
	ac = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+1232)) = uint8(ac)
	*(*int64)(unsafe.Add(a, uint32(b)+1224)) = z
	ad = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	if q == ad {
		goto f
	}
	if uint32(l1) < uint32(q) {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, _consts[10]))
	r = int32(uint32(l1) >> 5)
	s = ae + r&134217472 + r&224
	aA = *(*int64)(unsafe.Add(a, uint32(s)))
	aB = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if aA&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aB^-1) == 0 {
		goto f
	}
n:
	af = *(*int32)(unsafe.Add(a, _consts[9]))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af+int32(uint32(l1)>>9)))) = uint8(ag)
f:
	ah = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+1344)) = uint8(ah)
	A = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1336)) = A
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1200)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+1192)) = A
	aj = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if t == aj {
		goto g
	}
	if uint32(l1) < uint32(t) {
		goto o
	}
	ak = *(*int32)(unsafe.Add(a, _consts[10]))
	u = int32(uint32(l1) >> 5)
	v = ak + u&134217472 + u&224
	aC = *(*int64)(unsafe.Add(a, uint32(v)))
	aD = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aC&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aD^-1) == 0 {
		goto g
	}
o:
	al = *(*int32)(unsafe.Add(a, _consts[9]))
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(l1)>>9)))) = uint8(am)
g:
	an = 7
	*(*uint8)(unsafe.Add(a, uint32(b)+1216)) = uint8(an)
	*(*int64)(unsafe.Add(a, uint32(b)+1208)) = 0
	ao = 0
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	if w == ao {
		goto h
	}
	if uint32(l1) < uint32(w) {
		goto p
	}
	ap = *(*int32)(unsafe.Add(a, _consts[10]))
	x = int32(uint32(l1) >> 5)
	y = ap + x&134217472 + x&224
	aE = *(*int64)(unsafe.Add(a, uint32(y)))
	aF = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aE&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aF^-1) == 0 {
		goto h
	}
p:
	aq = *(*int32)(unsafe.Add(a, _consts[9]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l1)>>9)))) = uint8(ar)
h:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = c + 2048
	return
i:
	return
}
func Fn203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, e int32
	var f, g, h, i, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn390(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = 4681561081884180480
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn202(m, b+128, l1, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn204(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, o, c, d, e int32
	var f, g, h, i, p, q, r, s, t, u, v, w, x, y, z, A int64
	var B float64
	j = m.G0
	b = j - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(k-(b+144)) < 131073 {
		goto a
	}
	Fn390(m, b+144)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto b
	}
a:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	h = 4681578124314411008
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn202(m, b+128, l1, b+80, b+64, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	B = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(B) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	x = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
f:
	m.G0 = b + 2192
	return
b:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto f
}
func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, c, d, e int32
	var j, k, l, n, o, p, q, r int64
	var s float64
	f = m.G0
	b = f - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+32)) < 131073 {
		goto a
	}
	Fn390(m, b+32)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2080
	return
c:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto f
}
func Fn264(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l, n, o int32
	var p float64
	var c, e, q, r, s, t, u, f int64
	g = m.G0
	b = g - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+128)) < 131073 {
		goto b
	}
	Fn390(m, b+128)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	p = *(*float64)(unsafe.Add(a, uint32(d)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	k = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn1170(m, b+96, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	if k != 0 {
		goto c
	}
	Fn1758(m, 42, 67216)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn529(m, b+64, b+16, 66616, b, 1077600, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2176
	return
}
func Fn277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, o, p, q, r, s, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn390(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1159(m, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, h, i, j, c, d, e int32
	var k, l, n, o, p, q, r, s, t, u int64
	var v float64
	f = m.G0
	b = f - 2112
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+64)) < 131073 {
		goto a
	}
	Fn390(m, b+64)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
a:
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn1867(m, b+48, b+32, 69208, 1146864)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(v) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
f:
	m.G0 = b + 2112
	return
b:
	return
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto f
}
func Fn279(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1584)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+1576))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn286(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, d, p, e, f, q, r, s int32
	var t float64
	var g, u, v, w, x, h int64
	i = m.G0
	b = i - 2048
	m.G0 = b
	if 33030144 <= uint32(b) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-b) < 131073 {
		goto b
	}
	Fn390(m, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	n = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4607182418800017408
	t = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = t
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(g)
	if uint32(base.I32_wrap_i64(g)) < 3 {
		goto a
	}
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == o {
		goto a
	}
	if uint32(l1) < uint32(d) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	e = int32(uint32(l1) >> 5)
	f = p + e&134217472 + e&224
	u = *(*int64)(unsafe.Add(a, uint32(f)))
	v = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if u&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(v^-1) == 0 {
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, _consts[9]))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(q+int32(uint32(l1)>>9)))) = uint8(r)
a:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
f:
	m.G0 = b + 2048
	return
c:
	return
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto f
}
func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var c, a, d, e, f, g, h int32
	var i, j, k, l, n, o, p, q, r, s int64
	c = m.G0
	a = c - 2160
	m.G0 = a
	if 33030144 <= uint32(a+112) {
		goto b
	}
	d = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(d-(a+112)) < 131073 {
		goto b
	}
	Fn390(m, a+112)
	b = m.M
	e = m.ExcPending
	if e != 0 {
		goto a
	}
b:
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	Fn1867(m, a+96, a+64, 68104, 1066008)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	Fn1867(m, a+80, a+48, 67200, 1066080)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+104))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+96))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	q = *(*int64)(unsafe.Add(b, uint32(l3)))
	r = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	Fn290(m, l0, l1, a+32, a+16, a)
	b = m.M
	h = m.ExcPending
	if h == 0 {
		m.G0 = a + 2160
		return
	}
a:
	return
}
func Fn300(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, e int32
	var f, g, l, n, o, p int64
	var q float64
	h = m.G0
	b = h - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	o = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, j, k, f, l, c, d, e int32
	var n, o, p, q, r, s, t, u, v int64
	var w, x float64
	g = m.G0
	b = g - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	w = *(*float64)(unsafe.Add(a, uint32(f)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = w
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == j {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto b
	}
	if d&2147483519 == 67 {
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(x) != 0) != 0 {
		e = c
		goto e
	}
b:
	e = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
f:
	m.G0 = b + 2096
	return
c:
	return
d:
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto f
}
func Fn320(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, a, f, g, h, d, i, j, k int32
	var l, n, o, p, q, c, r, s, t, u, v, w int64
	var x float64
	e = m.G0
	a = e - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	f = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(f-(a+160)) < 131073 {
		goto b
	}
	Fn390(m, a+160)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(b, _consts[0]))
	d = h + l1
	l = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	x = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = x
	n = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = o
	Fn1867(m, a+128, a+80, 70600, 1253208)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	Fn1867(m, a+112, a+64, 70760, 1253280)
	b = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	r = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = u
	v = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = w
	Fn1166(m, l0, a+48, a+32, a+16, a)
	b = m.M
	k = m.ExcPending
	if k == 0 {
		m.G0 = a + 2208
		return
	}
a:
	return
}
func Fn327(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var G, b, H, I, s, J, t, u, i, e, K, L, N, O, f, P int32
	var Q, g, v, w, x, y, h, R, S, z, T, U, c, V, d, j int32
	var A, k, W, X, Y, l, n, o, Z, aa, B, C, ab, ac, p, q int32
	var r int32
	var ad, ae float64
	var D, E, af, F, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	G = m.G0
	b = G - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(H-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
a:
	s = b + 96
	J = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	i = t * 12
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if uint32(K) <= uint32(e) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4]))) = e + u
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = 7
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(e)>>4)))) = uint8(N)
	f = e
e:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(f)
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	g = Q + f
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(J)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(P)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 65536
	v = f + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto f
	}
	x = w
g:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	ad = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = y + base.I32_trunc_sat_f64_u(ad)
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	S = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(S)
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	if z != 0 {
		goto h
	}
	T = 0
	U = m.G0
	c = U - 32
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[17])))
	j = Fn1828(m, d, d)
	a = m.M
	A = d << 3
	if A == T {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(k+j)+4))
	base.MemoryCopy(m, k+W, k+69480, A)
i:
	if d < 1 {
		goto j
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	l = 69480
	n = X
	o = Y
k:
	D = *(*int64)(unsafe.Add(a, uint32(o+l)))
	if D&-8796093022208 != -1618481116086272 {
		B = o
		goto l
	}
	Z = Fn1837(m, base.I32_wrap_i64(D))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(Z)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = E
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = E
	af = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = af
	Fn1834(m, j, n, c)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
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
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(j)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn721(m, b+64, b+48, 1053552, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
m:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac == 0 {
		goto n
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	p = b + 16
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if q < 6 {
		goto c
	}
	if q&2147483519 == 67 {
		goto c
	}
	ae = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.B2i32(q != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		r = p
		goto o
	}
c:
	r = b
o:
	an = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
p:
	m.G0 = b + 2160
	return
b:
	return
d:
	O = Fn1760(m, u, 7)
	a = m.M
	f = O
	goto e
f:
	x = v
	goto g
h:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(z)
	goto m
n:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto p
}
func Fn328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, i, j, k, f, l, n, o, c, d, e int32
	var p, q float64
	var g, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	h = m.G0
	b = h - 2176
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(i-(b+128)) < 131073 {
		goto b
	}
	Fn390(m, b+128)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	f = k + l1
	p = *(*float64)(unsafe.Add(a, uint32(f)+184))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+192)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	r = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	Fn1867(m, b+96, b+64, 67488, 1073640)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn1174(m, b+80, b+48, b+32)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	c = b + 16
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto c
	}
	if d&2147483519 == 67 {
		goto c
	}
	q = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(q) != 0) != 0 {
		e = c
		goto e
	}
c:
	e = b
e:
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
f:
	m.G0 = b + 2176
	return
a:
	return
d:
	C = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	goto f
}
func Fn334(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, d, e, f int32
	var c, l, n, o, p, q, r, s, t, u, v, w, x int64
	var y float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	o = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn1159(m, b+96, b+64, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 0 {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(y) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	u = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	w = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, d, k, l int32
	var n float64
	var c, e, o, p, q, r, s, f int64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+96)) < 131073 {
		goto a
	}
	Fn390(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	d = j + l1
	n = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1159(m, b+48, b+32, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l == 0 {
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
d:
	m.G0 = b + 2144
	return
b:
	return
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn345(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var d, a, e, f, g, h int32
	var c, i, j int64
	d = m.G0
	a = d - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto b
	}
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	if uint32(e-(a+160)) < 131073 {
		goto b
	}
	Fn390(m, a+160)
	b = m.M
	f = m.ExcPending
	if f != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn471(m, a+144, a+64, a+48, a+32, a+16)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	Fn1756(m, a)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, e, f int32
	var q, r, s float64
	var g, h, t, u, v, w, x, y, z, A, B, C int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn347(m, b+64, n, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, d, e, f int32
	var q, r, s float64
	var g, h, t, u, v, w, x, y, z, A, B, C int64
	i = m.G0
	b = i - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(j-(b+112)) < 131073 {
		goto a
	}
	Fn390(m, b+112)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	c = l + l1
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = q
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = r
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	t = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	Fn347(m, b+64, n, b+48, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p == 0 {
		goto d
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	s = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(s) != 0) != 0 {
		f = d
		goto e
	}
c:
	f = b
e:
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
f:
	m.G0 = b + 2160
	return
b:
	return
d:
	B = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto f
}
func Fn357(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn359(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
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
			Fn1908(m, a+64, l1, l2, 0, 32088147345014784)
			b = m.M
			l = *(*int64)(unsafe.Add(b, uint32(a)+72))
			n = *(*int64)(unsafe.Add(b, uint32(a)+64))
			if uint32(l3) <= 4294934644 {
				Fn1908(m, a+48, n, l, 0, 32088147345014784)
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
		Fn1908(m, a+32, l1, l2, 0, 9222809086901354496)
		b = m.M
		j = *(*int64)(unsafe.Add(b, uint32(a)+40))
		k = *(*int64)(unsafe.Add(b, uint32(a)+32))
		if 32767 <= uint32(l3) {
			Fn1908(m, a+16, k, j, 0, 9222809086901354496)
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
	Fn1908(m, a, d, e, 0, base.I64_extend_i32_u(c+16383)<<48)
	b = m.M
	t = *(*int64)(unsafe.Add(b, uint32(a)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 80
	return
}
func Fn363(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, h, q, i, c, j, r, d, s, f, t, k, l, n, o, p int32
	var g, a int64
	b = 0
b:
	h = b + 1
	q = int32(*(*uint8)(unsafe.Add(e, uint32(l0+b))))
	if q != 0 {
		b = h
		goto b
	}
	o = 0
	i = b + o
	c = o
c:
	j = c + 1
	r = int32(*(*uint8)(unsafe.Add(e, uint32(l1+c))))
	if r != 0 {
		c = j
		goto c
	}
	g = 0
	if h == 1 {
		a = g
		goto a
	}
	if j == 1 {
		a = g
		goto a
	}
	p = 0
	d = p
d:
	s = int32(*(*uint8)(unsafe.Add(e, uint32(l0+d))))
	f = 0
e:
	t = int32(*(*uint8)(unsafe.Add(e, uint32(l1+f))))
	if s&255 == t {
		goto f
	}
	k = f + 1
	if c+p == k {
		goto g
	}
	f = k
	goto e
a:
	if a&4294967296 == 0 {
		goto h
	}
	n = base.I32_wrap_i64(a)
i:
	return n
j:
	a = g
	goto a
g:
	l = d + 1
	if i != l {
		d = l
		goto d
	}
	goto j
f:
	a = base.I64_extend_i32_u(d) | 4294967296
	goto a
h:
	n = i
	goto i
}
func Fn371(m *base.Module, l0 int32) int32 {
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
func Fn372(m *base.Module, l0 float64) float64 {
	F := m.M
	var aI, G, aJ, H, r, aa, I, k, aK, J, s, ab, K, l, aL, L int32
	var t, ac, N, n int32
	var j, a, ad, ae, y, z, af, f, O, ag, o, ah, ai, aj, u, ak float64
	var P, al, Q, am, g, b, an, ao, A, B, ap, h, R, aq, p, ar float64
	var as, at, v, au, S, av, T, aw, c, d, ax, ay, C, D, az, i float64
	var U, aA, q, aB, aC, aD, w, aE, V, aF, W, aG, e, x, aH float64
	var E, X, Y, Z int64
	aI = m.G0
	G = aI - 16
	m.G0 = G
	j = base.F64_abs(l0)
	E = base.I64_reinterpret_f64(j)
	if uint64(E) < 4603122931675955200 {
		goto k
	}
	if uint64(E) <= 4626322721511309311 {
		goto l
	}
	x = base.F64_add(base.F64_div(math.Float64frombits(uint64(0x8000000000000000)), j), float64(1))
d:
	m.G0 = G + 16
	if base.I64_reinterpret_f64(l0) < 0 {
		goto m
	}
	aH = x
n:
	return aH
k:
	if 4598272728187797503 < uint64(E) {
		goto o
	}
	if uint64(E) < 4503599627370496 {
		goto p
	}
	b = base.F64_mul(j, float64(-2))
	aK = m.G0
	J = aK - 16
	m.G0 = J
	if base.F64_eq(b, b) != 0 {
		goto q
	}
	c = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = J + 16
	x = base.F64_div(base.F64_neg(c), base.F64_add(c, float64(2)))
	goto d
l:
	a = base.F64_add(j, j)
	aJ = m.G0
	H = aJ - 16
	m.G0 = H
	if base.F64_eq(a, a) != 0 {
		goto r
	}
	g = math.Float64frombits(uint64(0x7ff8000000000000))
b:
	m.G0 = H + 16
	x = base.F64_sub(float64(1), base.F64_div(float64(2), base.F64_add(g, float64(2))))
	goto d
r:
	ad = float64(-1)
	if base.F64_eq(a, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		g = ad
		goto b
	}
	X = base.I64_reinterpret_f64(a)
	r = base.I32_wrap_i64(int64(uint64(X)>>32)) & 2147483647
	if 1078159481 < uint32(r) {
		goto s
	}
	if uint32(r) <= 1071001154 {
		goto t
	}
	if 1072734898 <= uint32(r) {
		goto e
	}
	if X <= -1 {
		goto u
	}
	y = base.F64_add(a, float64(-0.6931471803691238))
	I = 1
	z = float64(1.9082149292705877e-10)
f:
	af = base.F64_sub(y, z)
	f = af
	k = I
	O = base.F64_sub(base.F64_sub(y, af), z)
v:
	ag = base.F64_mul(f, float64(0.5))
	o = base.F64_mul(f, ag)
	ah = base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, base.F64_add(base.F64_mul(o, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	ai = base.F64_sub(float64(3), base.F64_mul(ag, ah))
	aj = base.F64_mul(o, base.F64_div(base.F64_sub(ah, ai), base.F64_sub(float64(6), base.F64_mul(f, ai))))
	if k != 0 {
		goto w
	}
	g = base.F64_sub(f, base.F64_sub(base.F64_mul(f, aj), o))
	goto b
x:
	if uint32(r) <= 1048575 {
		goto y
	}
	g = a
	goto b
u:
	y = base.F64_add(a, float64(0.6931471803691238))
	I = -1
	z = float64(-1.9082149292705877e-10)
	goto f
e:
	aa = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	ae = base.F64_convert_i32_s(aa)
	y = base.F64_add(a, base.F64_mul(ae, float64(-0.6931471803691238)))
	I = aa
	z = base.F64_mul(ae, float64(1.9082149292705877e-10))
	goto f
t:
	if uint32(r) < 1016070144 {
		goto x
	}
	f = a
	k = 0
	O = float64(0)
	goto v
s:
	if !(uint32(r) <= 2146435072) {
		g = a
		goto b
	}
	if X < 0 {
		g = ad
		goto b
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto e
	}
	g = math.Float64frombits(uint64(0x7ff0000000000000))
	goto b
y:
	*(*float32)(unsafe.Add(F, uint32(H)+12)) = base.F32_demote_f64(a)
	g = a
	goto b
w:
	u = base.F64_sub(base.F64_sub(base.F64_mul(f, base.F64_sub(aj, O)), O), o)
	switch k + 1 {
	case 0:
		goto z
	default:
	case 2:
		goto A
	}
	P = base.F64_reinterpret_i64(base.I64_extend_i32_u(k+1023) << 52)
	if 56 < uint32(k) {
		goto B
	}
	al = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-k) << 52)
	if 19 < uint32(k) {
		goto C
	}
	g = base.F64_mul(base.F64_add(base.F64_sub(float64(1), al), base.F64_sub(f, u)), P)
	goto b
D:
	g = base.F64_mul(base.F64_sub(u, base.F64_add(f, float64(0.5))), float64(-2))
	goto b
A:
	if base.F64_lt(f, float64(-0.25)) != 0 {
		goto D
	}
	ak = base.F64_sub(f, u)
	g = base.F64_add(base.F64_add(ak, ak), float64(1))
	goto b
z:
	g = base.F64_add(base.F64_mul(base.F64_sub(f, u), float64(0.5)), float64(-0.5))
	goto b
B:
	Q = base.F64_add(base.F64_sub(f, u), float64(1))
	if k == 1024 {
		goto E
	}
	am = base.F64_mul(Q, P)
F:
	g = base.F64_add(am, float64(-1))
	goto b
C:
	g = base.F64_mul(base.F64_add(base.F64_sub(f, base.F64_add(u, al)), float64(1)), P)
	goto b
E:
	am = base.F64_mul(base.F64_add(Q, Q), float64(8.98846567431158e+307))
	goto F
o:
	d = base.F64_add(j, j)
	aL = m.G0
	L = aL - 16
	m.G0 = L
	if base.F64_eq(d, d) != 0 {
		goto G
	}
	e = math.Float64frombits(uint64(0x7ff8000000000000))
c:
	m.G0 = L + 16
	x = base.F64_div(e, base.F64_add(e, float64(2)))
	goto d
p:
	*(*float32)(unsafe.Add(F, uint32(G)+12)) = base.F32_demote_f64(j)
	x = j
	goto d
q:
	an = float64(-1)
	if base.F64_eq(b, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		c = an
		goto a
	}
	Y = base.I64_reinterpret_f64(b)
	s = base.I32_wrap_i64(int64(uint64(Y)>>32)) & 2147483647
	if 1078159481 < uint32(s) {
		goto H
	}
	if uint32(s) <= 1071001154 {
		goto I
	}
	if 1072734898 <= uint32(s) {
		goto g
	}
	if Y <= -1 {
		goto J
	}
	A = base.F64_add(b, float64(-0.6931471803691238))
	K = 1
	B = float64(1.9082149292705877e-10)
h:
	ap = base.F64_sub(A, B)
	h = ap
	l = K
	R = base.F64_sub(base.F64_sub(A, ap), B)
K:
	aq = base.F64_mul(h, float64(0.5))
	p = base.F64_mul(h, aq)
	ar = base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, base.F64_add(base.F64_mul(p, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	as = base.F64_sub(float64(3), base.F64_mul(aq, ar))
	at = base.F64_mul(p, base.F64_div(base.F64_sub(ar, as), base.F64_sub(float64(6), base.F64_mul(h, as))))
	if l != 0 {
		goto L
	}
	c = base.F64_sub(h, base.F64_sub(base.F64_mul(h, at), p))
	goto a
M:
	if uint32(s) <= 1048575 {
		goto N
	}
	c = b
	goto a
J:
	A = base.F64_add(b, float64(0.6931471803691238))
	K = -1
	B = float64(-1.9082149292705877e-10)
	goto h
g:
	ab = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	ao = base.F64_convert_i32_s(ab)
	A = base.F64_add(b, base.F64_mul(ao, float64(-0.6931471803691238)))
	K = ab
	B = base.F64_mul(ao, float64(1.9082149292705877e-10))
	goto h
I:
	if uint32(s) < 1016070144 {
		goto M
	}
	h = b
	l = 0
	R = float64(0)
	goto K
H:
	if !(uint32(s) <= 2146435072) {
		c = b
		goto a
	}
	if Y < 0 {
		c = an
		goto a
	}
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto g
	}
	c = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
N:
	*(*float32)(unsafe.Add(F, uint32(J)+12)) = base.F32_demote_f64(b)
	c = b
	goto a
L:
	v = base.F64_sub(base.F64_sub(base.F64_mul(h, base.F64_sub(at, R)), R), p)
	switch l + 1 {
	case 0:
		goto O
	default:
	case 2:
		goto P
	}
	S = base.F64_reinterpret_i64(base.I64_extend_i32_u(l+1023) << 52)
	if 56 < uint32(l) {
		goto Q
	}
	av = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-l) << 52)
	if 19 < uint32(l) {
		goto R
	}
	c = base.F64_mul(base.F64_add(base.F64_sub(float64(1), av), base.F64_sub(h, v)), S)
	goto a
S:
	c = base.F64_mul(base.F64_sub(v, base.F64_add(h, float64(0.5))), float64(-2))
	goto a
P:
	if base.F64_lt(h, float64(-0.25)) != 0 {
		goto S
	}
	au = base.F64_sub(h, v)
	c = base.F64_add(base.F64_add(au, au), float64(1))
	goto a
O:
	c = base.F64_add(base.F64_mul(base.F64_sub(h, v), float64(0.5)), float64(-0.5))
	goto a
Q:
	T = base.F64_add(base.F64_sub(h, v), float64(1))
	if l == 1024 {
		goto T
	}
	aw = base.F64_mul(T, S)
U:
	c = base.F64_add(aw, float64(-1))
	goto a
R:
	c = base.F64_mul(base.F64_add(base.F64_sub(h, base.F64_add(v, av)), float64(1)), S)
	goto a
T:
	aw = base.F64_mul(base.F64_add(T, T), float64(8.98846567431158e+307))
	goto U
G:
	ax = float64(-1)
	if base.F64_eq(d, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		e = ax
		goto c
	}
	Z = base.I64_reinterpret_f64(d)
	t = base.I32_wrap_i64(int64(uint64(Z)>>32)) & 2147483647
	if 1078159481 < uint32(t) {
		goto V
	}
	if uint32(t) <= 1071001154 {
		goto W
	}
	if 1072734898 <= uint32(t) {
		goto i
	}
	if Z <= -1 {
		goto X
	}
	C = base.F64_add(d, float64(-0.6931471803691238))
	N = 1
	D = float64(1.9082149292705877e-10)
j:
	az = base.F64_sub(C, D)
	i = az
	n = N
	U = base.F64_sub(base.F64_sub(C, az), D)
Y:
	aA = base.F64_mul(i, float64(0.5))
	q = base.F64_mul(i, aA)
	aB = base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, base.F64_add(base.F64_mul(q, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	aC = base.F64_sub(float64(3), base.F64_mul(aA, aB))
	aD = base.F64_mul(q, base.F64_div(base.F64_sub(aB, aC), base.F64_sub(float64(6), base.F64_mul(i, aC))))
	if n != 0 {
		goto Z
	}
	e = base.F64_sub(i, base.F64_sub(base.F64_mul(i, aD), q))
	goto c
aa:
	if uint32(t) <= 1048575 {
		goto ab
	}
	e = d
	goto c
X:
	C = base.F64_add(d, float64(0.6931471803691238))
	N = -1
	D = float64(-1.9082149292705877e-10)
	goto j
i:
	ac = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), d)))
	ay = base.F64_convert_i32_s(ac)
	C = base.F64_add(d, base.F64_mul(ay, float64(-0.6931471803691238)))
	N = ac
	D = base.F64_mul(ay, float64(1.9082149292705877e-10))
	goto j
W:
	if uint32(t) < 1016070144 {
		goto aa
	}
	i = d
	n = 0
	U = float64(0)
	goto Y
V:
	if !(uint32(t) <= 2146435072) {
		e = d
		goto c
	}
	if Z < 0 {
		e = ax
		goto c
	}
	if base.F64_gt(d, float64(709.782712893384)) == 0 {
		goto i
	}
	e = math.Float64frombits(uint64(0x7ff0000000000000))
	goto c
ab:
	*(*float32)(unsafe.Add(F, uint32(L)+12)) = base.F32_demote_f64(d)
	e = d
	goto c
Z:
	w = base.F64_sub(base.F64_sub(base.F64_mul(i, base.F64_sub(aD, U)), U), q)
	switch n + 1 {
	case 0:
		goto ac
	default:
	case 2:
		goto ad
	}
	V = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+1023) << 52)
	if 56 < uint32(n) {
		goto ae
	}
	aF = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-n) << 52)
	if 19 < uint32(n) {
		goto af
	}
	e = base.F64_mul(base.F64_add(base.F64_sub(float64(1), aF), base.F64_sub(i, w)), V)
	goto c
ag:
	e = base.F64_mul(base.F64_sub(w, base.F64_add(i, float64(0.5))), float64(-2))
	goto c
ad:
	if base.F64_lt(i, float64(-0.25)) != 0 {
		goto ag
	}
	aE = base.F64_sub(i, w)
	e = base.F64_add(base.F64_add(aE, aE), float64(1))
	goto c
ac:
	e = base.F64_add(base.F64_mul(base.F64_sub(i, w), float64(0.5)), float64(-0.5))
	goto c
ae:
	W = base.F64_add(base.F64_sub(i, w), float64(1))
	if n == 1024 {
		goto ah
	}
	aG = base.F64_mul(W, V)
ai:
	e = base.F64_add(aG, float64(-1))
	goto c
af:
	e = base.F64_mul(base.F64_add(base.F64_sub(i, base.F64_add(w, aF)), float64(1)), V)
	goto c
ah:
	aG = base.F64_mul(base.F64_add(W, W), float64(8.98846567431158e+307))
	goto ai
m:
	aH = base.F64_neg(x)
	goto n
}
func Fn376(m *base.Module, l0 float64, l1 int32) float64 {
	j := m.M
	var e, f, g, h, d, b int32
	var a, i, c int64
	if base.F64_eq(l0, l0) != 0 {
		e = 0
		a = base.I64_reinterpret_f64(l0)
		f = base.I32_wrap_i64(int64(uint64(a) >> 52))
		g = 2047
		h = f & g
		if h == g {
			b = e
			c = a
		} else {
			if h != 0 {
				b = f&2047 + -1022
				c = a&-9218868437227405313 | 4602678819172646912
			} else {
				if a&4503599627370495 == 0 {
					b = e
					c = a
				} else {
					d = base.I32_wrap_i64(base.I64_clz(a << 12))
					if uint32(d&63) < 51 {
						i = a << (uint(base.I64_extend_i32_u(d+1)) % 64) & 4503599627370495
					} else {
						i = 0
					}
					b = -1022 - d
					c = a&int64(-9223372036854775807-1) | i | 4602678819172646912
				}
			}
		}
		*(*int32)(unsafe.Add(j, uint32(l1))) = b
		return base.F64_reinterpret_i64(c)
	}
	*(*int32)(unsafe.Add(j, uint32(l1))) = 0
	return l0
}
func Fn377(m *base.Module, l0 float64) float64 {
	q := m.M
	var K, a, L, N, r, s, O, c, w, P, e, Q, R, S, g, T float64
	var x, U, y, V, b, W, X, d, aq, Y, Z, aa, ab, ac, i, j float64
	var ad, ae, ar, t, u, af, z, as, ag, ah, ai, aj, ak, k, l, al float64
	var am, at, v, n float64
	var A, au, B, h, an, C, f, D, E, F, G, H, I int32
	var J, ao, o, ap, p int64
	K = float64(1)
	if base.F64_eq(l0, float64(0)) != 0 {
		z = K
		goto d
	}
	a = base.F64_abs(l0)
	A = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072049729 < uint32(A) {
		goto i
	}
	if uint32(A) < 1045430272 {
		z = K
		goto d
	}
	au = m.G0
	B = au - 16
	m.G0 = B
	if base.F64_eq(a, a) != 0 {
		goto j
	}
	b = math.Float64frombits(uint64(0x7ff8000000000000))
a:
	m.G0 = B + 16
	W = float64(1)
	X = base.F64_add(b, W)
	return base.F64_add(base.F64_div(base.F64_mul(b, b), base.F64_add(X, X)), W)
k:
	if base.F64_ne(a, a) != 0 {
		v = a
		goto b
	}
	ap = base.I64_reinterpret_f64(a)
	G = base.I32_wrap_i64(int64(uint64(ap) >> 63))
	p = int64(uint64(ap)>>32) & 2147483647
	if 1082532650 < uint64(p) {
		goto l
	}
	if uint64(p) <= 1071001154 {
		goto m
	}
	if uint64(p) <= 1072734898 {
		goto n
	}
o:
	as = *(*float64)(unsafe.Add(q, uint32(G<<3)+uint32(_consts[18])))
	H = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), as))
p:
	ag = base.F64_convert_i32_s(H)
	ah = base.F64_add(a, base.F64_mul(ag, float64(-0.6931471803691238)))
	ai = base.F64_mul(ag, float64(1.9082149292705877e-10))
	aj = ah
	I = H
	ak = ai
	k = base.F64_sub(ah, ai)
q:
	l = base.F64_mul(k, k)
	al = base.F64_sub(k, base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, base.F64_add(base.F64_mul(l, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	am = base.F64_add(base.F64_add(aj, base.F64_sub(base.F64_div(base.F64_mul(k, al), base.F64_sub(float64(2), al)), ak)), float64(1))
	if I == 0 {
		v = am
		goto b
	}
	at = Fn1894(m, am, I)
	q = m.M
	n = at
e:
	return base.F64_mul(base.F64_add(n, base.F64_div(float64(1), n)), float64(0.5))
d:
	return z
i:
	if uint32(A) < 1082535490 {
		goto k
	}
	d = base.F64_add(a, float64(-1416.0996898839683))
	if base.F64_ne(d, d) != 0 {
		t = d
		goto c
	}
	ao = base.I64_reinterpret_f64(d)
	D = base.I32_wrap_i64(int64(uint64(ao) >> 63))
	o = int64(uint64(ao)>>32) & 2147483647
	if 1082532650 < uint64(o) {
		goto r
	}
	if uint64(o) <= 1071001154 {
		goto s
	}
	if uint64(o) <= 1072734898 {
		goto t
	}
u:
	aq = *(*float64)(unsafe.Add(q, uint32(D<<3)+uint32(_consts[18])))
	E = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(d, float64(1.4426950408889634)), aq))
v:
	Y = base.F64_convert_i32_s(E)
	Z = base.F64_add(d, base.F64_mul(Y, float64(-0.6931471803691238)))
	aa = base.F64_mul(Y, float64(1.9082149292705877e-10))
	ab = Z
	F = E
	ac = aa
	i = base.F64_sub(Z, aa)
w:
	j = base.F64_mul(i, i)
	ad = base.F64_sub(i, base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, base.F64_add(base.F64_mul(j, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	ae = base.F64_add(base.F64_add(ab, base.F64_sub(base.F64_div(base.F64_mul(i, ad), base.F64_sub(float64(2), ad)), ac)), float64(1))
	if F == 0 {
		t = ae
		goto c
	}
	ar = Fn1894(m, ae, F)
	q = m.M
	u = ar
f:
	af = float64(2.247116418577895e+307)
	z = base.F64_mul(base.F64_mul(u, af), af)
	goto d
j:
	L = float64(-1)
	if base.F64_eq(a, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		b = L
		goto a
	}
	J = base.I64_reinterpret_f64(a)
	h = base.I32_wrap_i64(int64(uint64(J)>>32)) & 2147483647
	if 1078159481 < uint32(h) {
		goto x
	}
	if uint32(h) <= 1071001154 {
		goto y
	}
	if 1072734898 <= uint32(h) {
		goto g
	}
	if J <= -1 {
		goto z
	}
	r = base.F64_add(a, float64(-0.6931471803691238))
	C = 1
	s = float64(1.9082149292705877e-10)
h:
	O = base.F64_sub(r, s)
	c = O
	f = C
	w = base.F64_sub(base.F64_sub(r, O), s)
A:
	P = base.F64_mul(c, float64(0.5))
	e = base.F64_mul(c, P)
	Q = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	R = base.F64_sub(float64(3), base.F64_mul(P, Q))
	S = base.F64_mul(e, base.F64_div(base.F64_sub(Q, R), base.F64_sub(float64(6), base.F64_mul(c, R))))
	if f != 0 {
		goto B
	}
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, S), e))
	goto a
C:
	if uint32(h) <= 1048575 {
		goto D
	}
	b = a
	goto a
z:
	r = base.F64_add(a, float64(0.6931471803691238))
	C = -1
	s = float64(-1.9082149292705877e-10)
	goto h
g:
	an = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	N = base.F64_convert_i32_s(an)
	r = base.F64_add(a, base.F64_mul(N, float64(-0.6931471803691238)))
	C = an
	s = base.F64_mul(N, float64(1.9082149292705877e-10))
	goto h
y:
	if uint32(h) < 1016070144 {
		goto C
	}
	c = a
	f = 0
	w = float64(0)
	goto A
x:
	if !(uint32(h) <= 2146435072) {
		b = a
		goto a
	}
	if J < 0 {
		b = L
		goto a
	}
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto g
	}
	b = math.Float64frombits(uint64(0x7ff0000000000000))
	goto a
D:
	*(*float32)(unsafe.Add(q, uint32(B)+12)) = base.F32_demote_f64(a)
	b = a
	goto a
B:
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(S, w)), w), e)
	switch f + 1 {
	case 0:
		goto E
	default:
	case 2:
		goto F
	}
	x = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if 56 < uint32(f) {
		goto G
	}
	U = base.F64_reinterpret_i64(base.I64_extend_i32_u(1023-f) << 52)
	if 19 < uint32(f) {
		goto H
	}
	b = base.F64_mul(base.F64_add(base.F64_sub(float64(1), U), base.F64_sub(c, g)), x)
	goto a
I:
	b = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
F:
	if base.F64_lt(c, float64(-0.25)) != 0 {
		goto I
	}
	T = base.F64_sub(c, g)
	b = base.F64_add(base.F64_add(T, T), float64(1))
	goto a
E:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
G:
	y = base.F64_add(base.F64_sub(c, g), float64(1))
	if f == 1024 {
		goto J
	}
	V = base.F64_mul(y, x)
K:
	b = base.F64_add(V, float64(-1))
	goto a
H:
	b = base.F64_mul(base.F64_add(base.F64_sub(c, base.F64_add(g, U)), float64(1)), x)
	goto a
J:
	V = base.F64_mul(base.F64_add(y, y), float64(8.98846567431158e+307))
	goto K
c:
	u = t
	goto f
L:
	t = base.F64_add(d, float64(1))
	goto c
t:
	E = D ^ 1 - D
	goto v
s:
	if uint64(o) <= 1043333120 {
		goto L
	}
	ab = d
	F = 0
	ac = float64(0)
	i = d
	goto w
r:
	if 2146435072 < uint64(o) {
		t = d
		goto c
	}
	if base.F64_gt(d, float64(709.782712893384)) != 0 {
		u = math.Float64frombits(uint64(0x7ff0000000000000))
		goto f
	}
	if base.F64_lt(d, float64(-745.1332191019411)) == 0 {
		goto u
	}
	u = float64(0)
	goto f
b:
	n = v
	goto e
M:
	v = base.F64_add(a, float64(1))
	goto b
n:
	H = G ^ 1 - G
	goto p
m:
	if uint64(p) <= 1043333120 {
		goto M
	}
	aj = a
	I = 0
	ak = float64(0)
	k = a
	goto q
l:
	if 2146435072 < uint64(p) {
		v = a
		goto b
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		n = math.Float64frombits(uint64(0x7ff0000000000000))
		goto e
	}
	if base.F64_lt(a, float64(-745.1332191019411)) == 0 {
		goto o
	}
	n = float64(0)
	goto e
}
func Fn378(m *base.Module, l0 float64) float64 {
	var e, f, g int64
	var d, h, i, j, n int32
	var c, b, a, k, l float64
	e = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(e)>>32)) & 2147483647
	if !(uint32(d) < 2146435072) {
		return base.F64_add(l0, l0)
	}
	if uint32(d) < 1048576 {
		goto a
	}
	g = e
	i = d
	j = 715094163
b:
	n = base.I32_div_u_s(i, int32(3))
	c = base.F64_reinterpret_i64(base.I64_extend_i32_u(n+j)<<32 | g&int64(-9223372036854775807-1))
	b = base.F64_mul(base.F64_mul(c, c), base.F64_div(c, l0))
	a = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(base.F64_add(base.F64_mul(base.F64_mul(b, base.F64_mul(b, b)), base.F64_add(base.F64_mul(b, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177))), c))&-1073741824 + 2147483648)
	k = base.F64_div(l0, base.F64_mul(a, a))
	l = base.F64_add(base.F64_mul(base.F64_div(base.F64_sub(k, a), base.F64_add(base.F64_add(a, a), k)), a), a)
c:
	return l
a:
	f = base.I64_reinterpret_f64(base.F64_mul(l0, float64(1.8014398509481984e+16)))
	h = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if h == 0 {
		l = l0
		goto c
	}
	g = f
	i = h
	j = 696219795
	goto b
}
func Fn382(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int32) {
	a := m.M
	var A, b, j, k, l, n, o, p, c, d, B, e int32
	var q, r, s, t, u, v, w, x, h, i, C, y, D, z, f, g int64
	_ = B
	A = m.G0
	b = A - 16
	m.G0 = b
	q = l2 & 9223372036854775807
	r = 9223090561878065152
	if q == r {
		j = base.B2i32(l1 != 0)
	} else {
		j = base.B2i32(uint64(r) < uint64(q))
	}
	s = l2 & 9223372036854775807
	t = 9223090561878065152
	if s == t {
		k = base.B2i32(l1 != 0)
	} else {
		k = base.B2i32(uint64(t) < uint64(s))
	}
	if j|k == 0 {
		l = 0
		n = base.I32_wrap_i64(int64(uint64(l2) >> 48))
		o = 32767
		p = n & o
		if p == o {
			f = l1
			g = l2
			e = l
		} else {
			if p != 0 {
				f = l1
				g = l2&-9223090561878065153 | 4611123068473966592
				e = n&32767 + -16382
			} else {
				if l1|l2&281474976710655 == 0 {
					f = l1
					g = l2
					e = l
				} else {
					u = 16
					v = l2<<(uint(u)%64) | int64(uint64(l1)>>48)
					if v != 0 {
						w = base.I64_clz(v)
					} else {
						w = base.I64_clz(l1<<(uint(u)%64)) + 64
					}
					c = base.I32_wrap_i64(w)
					d = (c + 1) & 127
					if d <= 63 {
						if d == 0 {
							h = l1
							i = l2
						} else {
							x = base.I64_extend_i32_u(d)
							h = l1 << (uint(x) % 64)
							i = int64(uint64(l1)>>(uint(base.I64_extend_i32_u(0-d))%64)) | l2<<(uint(x)%64)
						}
					} else {
						h = 0
						i = l1 << (uint(base.I64_extend_i32_u(d)) % 64)
					}
					*(*int64)(unsafe.Add(a, uint32(b))) = h
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
					C = *(*int64)(unsafe.Add(a, uint32(b)))
					B = base.B2i32(uint32(c&127) < 111)
					if uint32(c&127) < 111 {
						y = C
					} else {
						y = 0
					}
					D = *(*int64)(unsafe.Add(a, uint32(b)+8))
					if uint32(c&127) < 111 {
						z = D & 281474976710655
					} else {
						z = 0
					}
					f = y
					g = l2&int64(-9223372036854775807-1) | z | 4611123068473966592
					e = -16382 - c
				}
			}
		}
	} else {
		f = l1
		g = l2
		e = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 16
	return
}
func Fn383(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, d, n, e, o, p, q, r, s, t, f, A, u, v, g, c int32
	var h, B, i, w, j, C, x, y, k, z, b, D int32
	l = l0 + 20
	if uint32(l) < uint32(l0+16) {
		goto b
	}
	d = l
c:
	n = 16
	if uint32(n) < uint32(d) {
		goto d
	}
	e = n
e:
	o = base.I32_clz(e + -1)
	if o != 0 {
		goto f
	}
	z = 0
g:
	b = z
a:
	if b != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l0)<<5 | 4
		return b + 16
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	return D
f:
	p = 32 - o
	q = p&65535 + -3
	if uint32(q) < 13 {
		goto h
	}
	r = 32 - base.I32_clz(int32(uint32(e+65539)>>16)+-1)
	s = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(r)&65535) % 64))
	t = r & 65535 << 2
	f = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21])))
	if f == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(s<<16+f+-4)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[21]))) = A
	b = f
	goto a
b:
	d = -1
	goto c
d:
	e = d
	goto e
h:
	g = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(p)&65535) % 64))
	c = q << 2
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	if h == 0 {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(g+h+-4)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = B
	b = h
	goto a
i:
	u = base.MemoryGrow(m, s)
	a = m.M
	if u == -1 {
		goto k
	}
	v = u << 16
l:
	b = v
	goto a
k:
	v = 0
	goto l
j:
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if i&65535 != 0 {
		goto m
	}
	w = 0
	j = *(*int32)(unsafe.Add(a, _consts[21]))
	if j == w {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, _consts[21])) = C
	k = j
o:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = k + g
	b = k
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = i + g
	b = i
	goto a
n:
	x = 1
	y = base.MemoryGrow(m, x)
	a = m.M
	if uint32(y+x) < 2 {
		z = w
		goto g
	}
	k = y << 16
	goto o
}
func Fn385(m *base.Module, l0 int32) {
	a := m.M
	var d int64
	var e, b, c, f, g, k, h, i, j, l int32
	if l0 == 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(l0+-8)))
	e = int32(1) << (uint(base.I32_wrap_i64(d)) % 32)
	b = l0 - e
	c = int32(int64(base.I32_wrap_i64(int64(uint64(d)>>5))) + int64(e))
	if 32768 < uint32(c+4) {
		goto b
	}
	f = 32 - base.I32_clz(c+3)
	g = f & 65535 << 2
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(f)&65535)%64))+-4))) = k
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = b
	return
a:
	return
b:
	h = 16
	i = 32 - base.I32_clz(int32(uint32(c+65543)>>(uint(h)%32))+-1)
	j = i & 65535 << 2
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(i)&65535)%64))<<(uint(h)%32)+-4))) = l
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = b
	goto a
}
func Fn387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r int64
	var c, s, g, t, h, u, v, w, x, y, z, i, N, A, B, j int32
	var e, k, O, l, C, n, P, D, E, o, F, b, Q, d, G, H int32
	var p, R, I, J, K, q, L, f int32
	r = base.I64_extend_i32_u(l0) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(r)>>32)) != 0 {
		goto c
	}
	c = base.I32_wrap_i64(r)
	s = c + 20
	if uint32(s) < uint32(c+16) {
		goto d
	}
	g = s
e:
	t = 16
	if uint32(t) < uint32(g) {
		goto f
	}
	h = t
g:
	u = base.I32_clz(h + -1)
	if u != 0 {
		goto h
	}
	F = 0
i:
	b = F
a:
	if b != 0 {
		goto j
	}
c:
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	f = Q
b:
	return f
j:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(c)<<5 | 4
	d = b + 16
	if c == 0 {
		f = d
		goto b
	}
	G = c & 7
	if G == 0 {
		K = d
		goto k
	}
	H = G
	p = d
l:
	R = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(R)
	I = p + 1
	J = H + -1
	if J != 0 {
		H = J
		p = I
		goto l
	}
	K = I
k:
	if uint32(c) < 8 {
		f = d
		goto b
	}
	q = K
m:
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	L = q + 8
	if L != d+c {
		q = L
		goto m
	}
	f = d
	goto b
h:
	v = 32 - u
	w = v&65535 + -3
	if uint32(w) < 13 {
		goto n
	}
	x = 32 - base.I32_clz(int32(uint32(h+65539)>>16)+-1)
	y = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(x)&65535) % 64))
	z = x & 65535 << 2
	i = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	if i == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(y<<16+i+-4)))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21]))) = N
	b = i
	goto a
d:
	g = -1
	goto e
f:
	h = g
	goto g
n:
	j = base.I32_wrap_i64(int64(1) << (uint(base.I64_extend_i32_u(v)&65535) % 64))
	e = w << 2
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
	if k == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+k+-4)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = O
	b = k
	goto a
o:
	A = base.MemoryGrow(m, y)
	a = m.M
	if A == -1 {
		goto q
	}
	B = A << 16
r:
	b = B
	goto a
q:
	B = 0
	goto r
p:
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	if l&65535 != 0 {
		goto s
	}
	C = 0
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	if n == C {
		goto t
	}
	P = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, _consts[21])) = P
	o = n
u:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = o + j
	b = o
	goto a
s:
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = l + j
	b = l
	goto a
t:
	D = 1
	E = base.MemoryGrow(m, D)
	a = m.M
	if uint32(E+D) < 2 {
		F = C
		goto i
	}
	o = E << 16
	goto u
}
func Fn390(m *base.Module, l0 int32) {
	a := m.M
	var y, z, b, A, j, B, C, D, E, k, F, l, n, f, d, G int32
	var H, I, g, J, K, e, L, o, N, h, p, q, O int32
	var P, Q, r, s, t, u, v, i, w, R int64
	var c, S, x float64
	_, _, _, _ = y, C, D, J
	y = 0
	z = m.G0
	b = z - 48
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = l0
	if uint32(l0) <= uint32(A) {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, _consts[26]))
	if uint32(l0) < uint32(j) {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[25])) = j
a:
	m.G0 = b + 48
	return
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[26]))
	*(*int32)(unsafe.Add(a, _consts[25])) = E + -8388608
	k = 45
	F = 1
	l = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<(uint(F)%32))+uint32(_consts[3]))))
	f = l * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4])))
	G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	if uint32(G) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = d + n
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(d)>>4)))) = uint8(k)
	g = d
i:
	P = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	J = 0
	Q = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	e = b + 16
	r = *(*int64)(unsafe.Add(a, uint32(e)+8))
	s = r + -1
	if 3 < uint64(s) {
		goto b
	}
	switch base.I32_wrap_i64(s) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	t = *(*int64)(unsafe.Add(a, uint32(e)))
	if 18444492273895866367 < uint64(t) {
		goto k
	}
	u = t
l:
	i = u
c:
	*(*int64)(unsafe.Add(a, uint32(g+K))) = i
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(g)
	w = 45
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn1756(m, b)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = *(*int32)(unsafe.Add(a, _consts[25]))
	if uint32(l0) < uint32(B) {
		goto g
	}
	C = m.Host.Unwind(m)
	a = m.M
	goto a
h:
	I = Fn1760(m, n, k)
	a = m.M
	g = I
	goto i
d:
	i = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(x)) | -2251799813685248
	goto c
b:
	S = *(*float64)(unsafe.Add(a, uint32(e)))
	x = S
	goto d
j:
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto n
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		x = c
		goto d
	}
n:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	q = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
o:
	i = base.I64_extend_i32_u(q) | -2212217395085312
	goto c
k:
	u = 9221120237041090560
	goto l
e:
	L = 0
	o = Fn1738(m, L, 4)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	h = o + N
	v = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(c, float64(0))
	if uint64(v) < 4294967296 {
		goto p
	}
	p = 2
q:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p
	q = o
	goto o
p:
	p = 1
	goto q
m:
	return
}
func Fn393(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, d, j int32
	var e, c, k, l int64
	var n float64
	f = m.G0
	b = f - 2064
	m.G0 = b
	if 33030144 <= uint32(b+16) {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(g-(b+16)) < 131073 {
		goto a
	}
	Fn390(m, b+16)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto d
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, _consts[30]))
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = base.I32_trunc_sat_f64_u(n)
	if uint32(i) <= uint32(d) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[31]))
	c = *(*int64)(unsafe.Add(a, uint32(j+d<<3)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
c:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
b:
	m.G0 = b + 2064
	return
d:
	return
e:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn403(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, j, k, d, y, l, n, z, A, e, f, g int32
	var o, p, q, r, h, c int32
	var s, t, B, C, i, D int64
	var E float64
	u = m.G0
	b = u - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+80)) < 131073 {
		goto c
	}
	Fn390(m, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn1160(m, b+64, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	j = 63744
	k = 1
	if i&-129 == 67 {
		goto e
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2128
	return
d:
	return
e:
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.I32_trunc_sat_f64_u(E)
	if j == d {
		c = 1
		goto a
	}
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + d
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != k {
		h = y
		goto b
	}
	if i == 195 {
		goto f
	}
	A = Fn1848(m, j, d, k)
	a = m.M
	c = A
	goto a
b:
	c = h
	goto a
f:
	e = n + 4
	f = l + 63748
	g = 0
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = base.B2i32(o == p)
	if o != p {
		h = q
		goto b
	}
	r = 1
	if g != 0 {
		e = e + r
		f = f + r
		g = g + -1
		goto g
	}
	h = q
	goto b
}
func Fn418(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, j, k, d, y, l, n, z, A, e, f, g int32
	var o, p, q, r, h, c int32
	var s, t, B, C, i, D int64
	var E float64
	u = m.G0
	b = u - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(v-(b+80)) < 131073 {
		goto c
	}
	Fn390(m, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto d
	}
c:
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	Fn1160(m, b+64, b+32, b+16)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	j = 63744
	k = 1
	if i&-129 == 67 {
		goto e
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(c)
	m.G0 = b + 2128
	return
d:
	return
e:
	E = *(*float64)(unsafe.Add(a, uint32(b)))
	d = base.I32_trunc_sat_f64_u(E)
	if j == d {
		c = 1
		goto a
	}
	y = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + d
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if z != k {
		h = y
		goto b
	}
	if i == 195 {
		goto f
	}
	A = Fn1848(m, j, d, k)
	a = m.M
	c = A
	goto a
b:
	c = h
	goto a
f:
	e = n + 4
	f = l + 63748
	g = 0
g:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	q = base.B2i32(o == p)
	if o != p {
		h = q
		goto b
	}
	r = 1
	if g != 0 {
		e = e + r
		f = f + r
		g = g + -1
		goto g
	}
	h = q
	goto b
}
func Fn431(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, p, q, r, e, F, f, g, G, H, I, J, K int32
	var L, c, s, t, h, N, u, v, O, P, i, j, k, w, x, y int32
	var z, l, d int32
	var Q, R, A, n, S int64
	var T, o, B, U float64
	C = m.G0
	b = C - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(D-(b+32)) < 131073 {
		goto d
	}
	Fn390(m, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto e
	}
d:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	p = b + 16
	q = 64616
	r = 7
	A = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if A&-129 == 67 {
		goto f
	}
	c = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	o = base.F64_convert_i32_s(c)
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	B = float64(0)
	if base.F64_gt(o, B)|base.F64_lt(o, B) != 0 {
		goto g
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	s = 64632
	t = 1
	if n&-129 == 67 {
		goto h
	}
	d = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(d)
g:
	m.G0 = b + 2080
	return
e:
	return
f:
	T = *(*float64)(unsafe.Add(a, uint32(p)))
	e = base.I32_trunc_sat_f64_u(T)
	if q == e {
		c = 1
		goto a
	}
	F = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if G != r {
		goto i
	}
	if A == 195 {
		goto j
	}
	H = Fn1848(m, q, e, r)
	a = m.M
	c = H
	goto a
i:
	c = F
	goto a
j:
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	K = *(*int32)(unsafe.Add(a, uint32(g+7)))
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	c = base.B2i32(I == J) & base.B2i32(K == L)
	goto a
h:
	U = *(*float64)(unsafe.Add(a, uint32(b)))
	h = base.I32_trunc_sat_f64_u(U)
	if s == h {
		d = 1
		goto b
	}
	N = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	v = u + h
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O != t {
		l = N
		goto c
	}
	if n == 195 {
		goto k
	}
	P = Fn1848(m, s, h, t)
	a = m.M
	d = P
	goto b
c:
	d = l
	goto b
k:
	i = v + 4
	j = u + 64636
	k = 0
l:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	y = base.B2i32(w == x)
	if w != x {
		l = y
		goto c
	}
	z = 1
	if k != 0 {
		i = i + z
		j = j + z
		k = k + -1
		goto l
	}
	l = y
	goto c
}
func Fn434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, f, g, e, d, w, x, y, z, b, A int32
	var h, B, i, C, j, D, k, E, l, n, F, G, H, I, o, J int32
	var p int32
	var K float64
	var q, L, N int64
	r = m.G0
	c = r - 2048
	m.G0 = c
	if 33030144 <= uint32(c) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(s-c) < 131073 {
		goto b
	}
	Fn390(m, c)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
b:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	f = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[3]))))
	e = f * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(w) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = d + g
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	y = 37
	*(*uint8)(unsafe.Add(a, uint32(x+int32(uint32(d)>>4)))) = uint8(y)
	b = d
e:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(A+b))) = u
	h = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	i = B + b + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h)
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(C+b)+4)) = 1
	j = v + b
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = K
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto a
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	if k == D {
		goto a
	}
	if uint32(b) < uint32(k) {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	l = int32(uint32(b) >> 5)
	n = E + l&134217472 + l&224
	L = *(*int64)(unsafe.Add(a, uint32(n)))
	N = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if L&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(N^-1) == 0 {
		goto a
	}
f:
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	G = 1
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(b)>>9)))) = uint8(G)
a:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[34]))
	o = Fn1738(m, H, 6)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	p = o + J
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(p))) = I + 52
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	m.G0 = c + 2048
	return
c:
	return
d:
	z = Fn1760(m, g, 37)
	a = m.M
	b = z
	goto e
}
func Fn435(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h, c, i int32
	var j float64
	var d, k, l, n int64
	e = m.G0
	b = e - 2096
	m.G0 = b
	if 33030144 <= uint32(b+48) {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(f-(b+48)) < 131073 {
		goto a
	}
	Fn390(m, b+48)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	c = h + l1
	j = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = j
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn436(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		m.G0 = b + 2096
		return
	}
b:
	return
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, k, l int32
	var c, n, o, p, q, d, e, r, s, t, u, f int64
	var v float64
	g = m.G0
	b = g - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(h-(b+112)) < 131073 {
		goto b
	}
	Fn390(m, b+112)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if j != 0 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(v) != 0 {
		goto c
	}
	n = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn1160(m, l0, b+16, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
d:
	m.G0 = b + 2160
	return
a:
	return
c:
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn395(m, b+80, b+64, b+48, b+32)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	goto d
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ac, x, ad, ae, af, y, b, c, ag, z, ah, ai, A, j, aj, ak int32
	var B, C, al, d, k, am, e, an, ao, D, E, ap, F, l, aq, G int32
	var ar, as, n, H, I, o, J, at, f, g, au, K, av, aw, L, p int32
	var ax, ay, N, O, az, h, q, aA, i, aB, aC, P, Q, aD, R, r int32
	var aE, aF, aG, s, S, T, aH, U, t, aI, V, W, aJ, X, u, aK int32
	var aL, Y, v, aM, Z, aa, aN, ab, w int32
	_, _, _, _, _, _, _, _, _, _, _ = ai, ak, am, ao, aw, ay, aA, aC, aE, aH, aK
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[37]))
	if x == ac {
		goto a
	}
	if l1 == 4 {
		goto a
	}
	if l1 == 67 {
		goto a
	}
	if l1 == 195 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(l0) < uint32(ad) {
		goto d
	}
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[38]))
	y = af + int32(uint32(l0)>>3)&536870910
	if l2 == ae {
		goto e
	}
	b = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if b == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[37]))
	if b == c {
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[39]))
	z = ag + b<<2
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	if ah == c {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = c
	ai = 0
	A = *(*int32)(unsafe.Add(a, _consts[40]))
	j = *(*int32)(unsafe.Add(a, _consts[41]))
	aj = *(*int32)(unsafe.Add(a, _consts[42]))
	if j != aj {
		d = A
		k = j
		goto f
	}
	ak = 0
	B = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[42])) = B
	C = Fn386(m, A, B<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = C
	al = *(*int32)(unsafe.Add(a, _consts[41]))
	d = C
	k = al
f:
	am = 0
	e = k + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = e
	*(*int32)(unsafe.Add(a, uint32(d+k<<2))) = c
	an = *(*int32)(unsafe.Add(a, _consts[42]))
	if e != an {
		F = d
		l = e
		goto g
	}
	ao = 0
	D = e<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[42])) = D
	E = Fn386(m, d, D<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = E
	ap = *(*int32)(unsafe.Add(a, _consts[41]))
	F = E
	l = ap
g:
	*(*int32)(unsafe.Add(a, _consts[41])) = l + 1
	*(*int32)(unsafe.Add(a, uint32(F+l<<2))) = b
b:
	return
h:
	aH = 33729912
	U = *(*int32)(unsafe.Add(a, _consts[43]))
	t = *(*int32)(unsafe.Add(a, _consts[44]))
	aI = *(*int32)(unsafe.Add(a, _consts[45]))
	if t != aI {
		X = U
		u = t
		goto i
	}
	V = t<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[45])) = V
	W = Fn386(m, U, V<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = W
	aJ = *(*int32)(unsafe.Add(a, _consts[44]))
	X = W
	u = aJ
i:
	*(*int32)(unsafe.Add(a, _consts[44])) = u + 1
	*(*int32)(unsafe.Add(a, uint32(X+u<<2))) = l0
	aK = 33729912
	aL = *(*int32)(unsafe.Add(a, _consts[37]))
	Y = *(*int32)(unsafe.Add(a, _consts[43]))
	v = *(*int32)(unsafe.Add(a, _consts[44]))
	aM = *(*int32)(unsafe.Add(a, _consts[45]))
	if v != aM {
		ab = Y
		w = v
		goto j
	}
	Z = v<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[45])) = Z
	aa = Fn386(m, Y, Z<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[43])) = aa
	aN = *(*int32)(unsafe.Add(a, _consts[44]))
	ab = aa
	w = aN
j:
	*(*int32)(unsafe.Add(a, _consts[44])) = w + 1
	*(*int32)(unsafe.Add(a, uint32(ab+w<<2))) = aL
	return
a:
	return
d:
	if l1 == 6 {
		goto a
	}
	if l2 == 0 {
		goto h
	}
	aq = 0
	G = *(*int32)(unsafe.Add(a, _consts[44]))
	if G == aq {
		goto a
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[43]))
	n = 4
	H = ar
	I = G
	o = as
k:
	J = o + n
	at = *(*int32)(unsafe.Add(a, uint32(J+-4)))
	if at != l0 {
		s = I
		S = o
		goto l
	}
	f = *(*int32)(unsafe.Add(a, uint32(J)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[37]))
	if f == g {
		goto c
	}
	au = *(*int32)(unsafe.Add(a, _consts[39]))
	K = au + f<<2
	av = *(*int32)(unsafe.Add(a, uint32(K)))
	if av == g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = g
	aw = 0
	L = *(*int32)(unsafe.Add(a, _consts[40]))
	p = *(*int32)(unsafe.Add(a, _consts[41]))
	ax = *(*int32)(unsafe.Add(a, _consts[42]))
	if p != ax {
		h = L
		q = p
		goto m
	}
	ay = 0
	N = p<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[42])) = N
	O = Fn386(m, L, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = O
	az = *(*int32)(unsafe.Add(a, _consts[41]))
	h = O
	q = az
m:
	aA = 0
	i = q + 1
	*(*int32)(unsafe.Add(a, _consts[41])) = i
	*(*int32)(unsafe.Add(a, uint32(h+q<<2))) = g
	aB = *(*int32)(unsafe.Add(a, _consts[42]))
	if i != aB {
		R = h
		r = i
		goto n
	}
	aC = 0
	P = i<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[42])) = P
	Q = Fn386(m, h, P<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[40])) = Q
	aD = *(*int32)(unsafe.Add(a, _consts[41]))
	R = Q
	r = aD
n:
	*(*int32)(unsafe.Add(a, _consts[41])) = r + 1
	*(*int32)(unsafe.Add(a, uint32(R+r<<2))) = f
c:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[44]))
	aG = *(*int32)(unsafe.Add(a, _consts[43]))
	s = aF
	S = aG
l:
	T = H + 2
	if uint32(T) < uint32(s) {
		n = n + 8
		H = T
		I = s
		o = S
		goto k
	}
	goto a
e:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(x)
	return
}
func Fn451(m *base.Module, l0 int32) {
	a := m.M
	var b, p, h, q, r, i, e, s, t, j, k, u, c, f, v, d int32
	var w, x, l, n, y, o, g int32
	_, _, _, _ = r, t, v, x
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, _consts[37]))
		if l0 == b {
		} else {
			p = *(*int32)(unsafe.Add(a, _consts[39]))
			h = p + l0<<2
			q = *(*int32)(unsafe.Add(a, uint32(h)))
			if q == b {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = b
				r = 0
				i = *(*int32)(unsafe.Add(a, _consts[40]))
				e = *(*int32)(unsafe.Add(a, _consts[41]))
				s = *(*int32)(unsafe.Add(a, _consts[42]))
				if e != s {
					c = i
					f = e
				} else {
					t = 0
					j = e<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[42])) = j
					k = Fn386(m, i, j<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[40])) = k
					u = *(*int32)(unsafe.Add(a, _consts[41]))
					c = k
					f = u
				}
				v = 0
				d = f + 1
				*(*int32)(unsafe.Add(a, _consts[41])) = d
				*(*int32)(unsafe.Add(a, uint32(c+f<<2))) = b
				w = *(*int32)(unsafe.Add(a, _consts[42]))
				if d != w {
					o = c
					g = d
				} else {
					x = 0
					l = d<<1 + 64
					*(*int32)(unsafe.Add(a, _consts[42])) = l
					n = Fn386(m, c, l<<2)
					a = m.M
					*(*int32)(unsafe.Add(a, _consts[40])) = n
					y = *(*int32)(unsafe.Add(a, _consts[41]))
					o = n
					g = y
				}
				*(*int32)(unsafe.Add(a, _consts[41])) = g + 1
				*(*int32)(unsafe.Add(a, uint32(o+g<<2))) = l0
			}
		}
	}
	return
}
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, p, d, q, b, r, f, s, t, u, c, v, w, x, y, g int32
	var z, h, A, i, B, C, D, j, E, k, l, F int32
	var e, n, G, H float64
	_, _ = z, E
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[37]))
	d = *(*int32)(unsafe.Add(a, _consts[38]))
	if d == o {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q != 4 {
		n = e
		goto e
	}
	if base.F64_lt(e, float64(2.251799813685248e+15)) != 0 {
		b = 0
		goto f
	}
	n = base.F64_add(e, float64(-2.251799813685248e+15))
e:
	b = base.I32_trunc_sat_f64_s(n)
f:
	r = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(b) < uint32(f) {
		c = r
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[46]))
	if uint32(t) <= uint32(b) {
		c = s
		goto c
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(b)>>3)&536870910))))
	c = u
c:
	*(*int32)(unsafe.Add(a, _consts[37])) = c
	if uint32(l1) < uint32(f) {
		goto a
	}
	if c != 0 {
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(d+int32(uint32(l1)>>3)&536870910))))
	*(*int32)(unsafe.Add(a, _consts[37])) = v
a:
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn1773(m, G, w)
	a = m.M
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[38]))
	if y == x {
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, _consts[47]))
	if g < 1 {
		goto g
	}
	z = 0
	h = g + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = h
	A = *(*int32)(unsafe.Add(a, _consts[48]))
	i = A + h<<3
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	C = *(*int32)(unsafe.Add(a, uint32(i)+4))
	Fn1772(m, B, C)
	a = m.M
	goto d
b:
	*(*int32)(unsafe.Add(a, _consts[37])) = p
	return
g:
	D = 0
	j = *(*int32)(unsafe.Add(a, _consts[49]))
	if j == D {
		goto b
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = j + -1
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = (k + 1) & 15
	l = k << 4
	H = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[51])))
	F = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[52])))
	Fn1773(m, H, F)
	a = m.M
	goto d
	goto b
}
func Fn461(m *base.Module) {
	a := m.M
	var f, b, g, h, i, j, k, c, d, e, l, n int32
	_ = l
	f = m.G0
	b = f - 512
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[53]))
	if g != 0 {
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[54]))
		*(*int32)(unsafe.Add(a, _consts[54])) = i + 1
		*(*int32)(unsafe.Add(a, _consts[55])) = h
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[56]))
		if k == j {
		} else {
			c = 0
			*(*int32)(unsafe.Add(a, _consts[57])) = 1
			*(*int32)(unsafe.Add(a, _consts[56])) = c
			*(*int32)(unsafe.Add(a, _consts[58])) = c
			d = 33800064
			e = 512
			base.MemoryCopy(m, b, d, e)
			Fn1768(m, c)
			a = m.M
			base.MemoryCopy(m, d, b, e)
			*(*int32)(unsafe.Add(a, _consts[57])) = c
		}
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[53]))
	*(*int32)(unsafe.Add(a, _consts[53])) = n + 1
	m.G0 = b + 512
	return
}
func Fn464(m *base.Module) {
	b := m.M
	var d, e, a, f, g, h, i int32
	var c, j, k int64
	_, _ = d, h
	d = 0
	e = m.G0
	a = e - 112
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, _consts[53]))
	*(*int32)(unsafe.Add(b, _consts[53])) = f + 1
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = -4611686018427387904
	j = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, _consts[60]))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a))) = c
	Fn1195(m, a+48, a+32, a+16, a, 2, a+96)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	h = 0
	i = *(*int32)(unsafe.Add(b, _consts[53]))
	*(*int32)(unsafe.Add(b, _consts[53])) = i + -1
	m.G0 = a + 112
	return
}
func Fn473(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, A, o, B, C, ag, b, e, ah, ai, aj, p, ak, D, q, h int32
	var al, am, E, an, ao, ap, aq, F, G, r, i, ar, as, at, H, au int32
	var c, f, av, aw, ax, s, ay, I, t, j, az, aA, J, aB, aC, aD int32
	var aE, g, aF, aG, k, K, L, N int32
	var aH, aI, O, u, aJ, aK, P, Q, v, R, w, S, T, l, U, V int64
	var W, aL, aM, aN, X, x, aO, aP, Y, Z, y, aa, z, ab, ac, n int64
	var ad, ae, af, aQ int64
	_, _, _, _, _, _ = ai, an, aq, aw, aB, aE
	if 8 < l1 {
		goto f
	}
	d = l1
g:
	A = 9
	if d < A {
		goto h
	}
	o = d * A
i:
	B = o + 16
	if uint32(B) < 8193 {
		goto j
	}
	C = 7
	ag = m.G0
	b = ag - 32
	m.G0 = b
	e = B
b:
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	if ah != 0 {
		goto k
	}
	Fn1762(m)
	a = m.M
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(g)
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[0]))
	k = aG + g
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(d)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	K = g + 16
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto l
	}
	N = L
m:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = N
	return
j:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+23)>>3))+uint32(_consts[61]))))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	r = F * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ar) <= uint32(i) {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = i + G
	as = *(*int32)(unsafe.Add(a, _consts[6]))
	at = 7
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(i)>>4)))) = uint8(at)
	g = i
	goto a
f:
	d = (l1 + 7) & 2147483640
	goto g
h:
	o = d<<3 + 8
	goto i
o:
	g = E
	goto a
p:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ao
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	aL = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aL) >> 20)
	ap = *(*int32)(unsafe.Add(a, _consts[63]))
	aq = Fn1732(m, ap, 33561946, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = h + D
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(h)>>4)))) = uint8(C)
	E = h
	goto c
k:
	ai = 0
	aH = *(*int64)(unsafe.Add(a, _consts[64]))
	aI = *(*int64)(unsafe.Add(a, _consts[65]))
	O = aH + aI
	u = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aJ = *(*int64)(unsafe.Add(a, _consts[67]))
	if aJ < 51 {
		w = u
		goto r
	}
	aK = *(*int64)(unsafe.Add(a, _consts[68]))
	P = aK << 1
	Q = 134217728
	if P < Q {
		goto s
	}
	v = Q
t:
	if u < v {
		goto u
	}
	R = u
v:
	w = R
r:
	S = 134217728
	T = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(T) < uint64(S) {
		goto w
	}
	l = 0
x:
	U = 1048576
	if uint64(U) < uint64(l) {
		goto y
	}
	V = U
z:
	if uint64(l) < uint64(w) {
		goto A
	}
	W = w
B:
	if O < W {
		goto C
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, O)
	a = m.M
C:
	if uint32(e) < 8193 {
		goto D
	}
	aj = Fn1782(m, e, C)
	a = m.M
	E = aj
	goto c
s:
	v = P
	goto t
u:
	R = v
	goto v
w:
	l = int64(uint64(S-T) >> 2)
	goto x
y:
	V = l
	goto z
A:
	W = V
	goto B
D:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	ak = Fn1780(m, p)
	a = m.M
	if ak == 0 {
		goto p
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	al = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(al) <= uint32(h) {
		e = D
		goto b
	}
	goto q
n:
	H = 7
	au = m.G0
	c = au - 32
	m.G0 = c
	f = G
d:
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	if av != 0 {
		goto E
	}
	Fn1762(m)
	a = m.M
	goto d
F:
	g = J
	goto a
G:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aC
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	aQ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aQ) >> 20)
	aD = *(*int32)(unsafe.Add(a, _consts[63]))
	aE = Fn1732(m, aD, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto F
H:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = j + I
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(j)>>4)))) = uint8(H)
	J = j
	goto e
E:
	aw = 0
	aM = *(*int64)(unsafe.Add(a, _consts[64]))
	aN = *(*int64)(unsafe.Add(a, _consts[65]))
	X = aM + aN
	x = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aO = *(*int64)(unsafe.Add(a, _consts[67]))
	if aO < 51 {
		z = x
		goto I
	}
	aP = *(*int64)(unsafe.Add(a, _consts[68]))
	Y = aP << 1
	Z = 134217728
	if Y < Z {
		goto J
	}
	y = Z
K:
	if x < y {
		goto L
	}
	aa = x
M:
	z = aa
I:
	ab = 134217728
	ac = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(ac) < uint64(ab) {
		goto N
	}
	n = 0
O:
	ad = 1048576
	if uint64(ad) < uint64(n) {
		goto P
	}
	ae = ad
Q:
	if uint64(n) < uint64(z) {
		goto R
	}
	af = z
S:
	if X < af {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, X)
	a = m.M
T:
	if uint32(f) < 8193 {
		goto U
	}
	ax = Fn1782(m, f, H)
	a = m.M
	J = ax
	goto e
J:
	y = Y
	goto K
L:
	aa = y
	goto M
N:
	n = int64(uint64(ab-ac) >> 2)
	goto O
P:
	ae = n
	goto Q
R:
	af = ae
	goto S
U:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+7)>>3))+uint32(_consts[61]))))
	ay = Fn1780(m, s)
	a = m.M
	if ay == 0 {
		goto G
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	t = s * 12
	j = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	az = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if uint32(az) <= uint32(j) {
		f = I
		goto d
	}
	goto H
l:
	N = K
	goto m
}
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, g, r, s, t, h, E, i, j, F, G, H, I, J, K int32
	var c, u, v, w, k, L, l, n, N, O, P, Q, R, S, d, x int32
	var y, z, o, T, p, q, U, V, W, X, Y, Z, e, f, aa, ab int32
	var ac int32
	var ad, ae, af, ag float64
	var ah, ai, A, aj, ak, B, al, am, C, an, ao, ap, aq int64
	D = m.G0
	b = D - 112
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	r = b + 64
	s = 240
	t = 6
	A = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if A&-129 == 67 {
		goto f
	}
	c = 0
a:
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ak
	u = b + 48
	v = 30584
	w = 7
	B = *(*int64)(unsafe.Add(a, uint32(u)+8))
	if B&-129 == 67 {
		goto g
	}
	d = 0
b:
	if c|d == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = 4642648265865560064
	f = b + 96
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn487(m, l0, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto e
	}
	m.G0 = b + 112
	return
j:
	Fn1758(m, 42, 39976)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn1758(m, 42, 39912)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ae = *(*float64)(unsafe.Add(a, uint32(r)))
	h = base.I32_trunc_sat_f64_u(ae)
	if s == h {
		c = 1
		goto a
	}
	E = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = i + h
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if F != t {
		goto k
	}
	if A == 195 {
		goto l
	}
	G = Fn1848(m, s, h, t)
	a = m.M
	c = G
	goto a
k:
	c = E
	goto a
l:
	H = *(*int32)(unsafe.Add(a, uint32(j+4)))
	I = *(*int32)(unsafe.Add(a, uint32(i+244)))
	J = *(*int32)(unsafe.Add(a, uint32(j+6)))
	K = *(*int32)(unsafe.Add(a, uint32(i+246)))
	c = base.B2i32(H == I) & base.B2i32(J == K)
	goto a
h:
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	x = b + 32
	y = 2784
	z = 6
	C = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if C&-129 == 67 {
		goto m
	}
	e = 0
c:
	if e == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = 4658340495817179136
	f = b + 80
	goto i
g:
	af = *(*float64)(unsafe.Add(a, uint32(u)))
	k = base.I32_trunc_sat_f64_u(af)
	if v == k {
		d = 1
		goto b
	}
	L = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + k
	N = *(*int32)(unsafe.Add(a, uint32(n)))
	if N != w {
		goto n
	}
	if B == 195 {
		goto o
	}
	O = Fn1848(m, v, k, w)
	a = m.M
	d = O
	goto b
n:
	d = L
	goto b
o:
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[69])))
	R = *(*int32)(unsafe.Add(a, uint32(n+7)))
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[70])))
	d = base.B2i32(P == Q) & base.B2i32(R == S)
	goto b
m:
	ag = *(*float64)(unsafe.Add(a, uint32(x)))
	o = base.I32_trunc_sat_f64_u(ag)
	if y == o {
		e = 1
		goto c
	}
	T = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = p + o
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U != z {
		goto p
	}
	if C == 195 {
		goto q
	}
	V = Fn1848(m, y, o, z)
	a = m.M
	e = V
	goto c
p:
	e = T
	goto c
q:
	W = *(*int32)(unsafe.Add(a, uint32(q+4)))
	X = *(*int32)(unsafe.Add(a, uint32(p+2788)))
	Y = *(*int32)(unsafe.Add(a, uint32(q+6)))
	Z = *(*int32)(unsafe.Add(a, uint32(p+2790)))
	e = base.B2i32(W == X) & base.B2i32(Y == Z)
	goto c
e:
	return
}
func Fn489(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, f, g, h, i int32
	var j, k, c, d, l, n, o, p, q, r int64
	var s float64
	e = m.G0
	b = e - 80
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != 7 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto a
	}
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	d = 4658340495817179136
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn795(m, b+48, b+32, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if h != 1 {
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
c:
	m.G0 = b + 80
	return
b:
	return
d:
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn477(m, l0, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, q, r int32
	var g, s, h, c float64
	var t, u, i, v, w, x, y, z int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 12 {
		goto c
	}
	g = float64(0)
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		c = g
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn699(m, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn700(m, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == -1 {
		c = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if q != 0 {
		goto d
	}
	h = float64(0)
e:
	c = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
c:
	Fn1758(m, 42, 3984)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = float64(1)
	goto e
}
func Fn506(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, c, e, f, g int32
	var h float64
	var i, j, k, l int64
	d = m.G0
	b = d - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(h) == 0) != 0 {
		goto a
	}
	if c != 33 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j
	Fn849(m, l0, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
d:
	m.G0 = b + 32
	return
a:
	Fn1758(m, 42, 31784)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	Fn814(m, l0, b+16, 3)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto d
	}
b:
	return
}
func Fn508(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, k, d, l, n int32
	var e, o, p, q, r, s, t, u int64
	var v, w float64
	f = m.G0
	b = f - 64
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	c = base.I32_wrap_i64(e)
	if c == 7 {
		goto c
	}
	if c != 33 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	Fn722(m, b+48, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_ne(v, float64(0)) != 0 {
		goto b
	}
	Fn1758(m, 42, 56624)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 64
	return
c:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = k + base.I32_trunc_sat_f64_u(w)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	n = l | 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(n)
	goto b
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn797(m, b+32, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if j != 7 {
		goto b
	}
	goto c
a:
	return
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, e, f, l, d, n, g, h int32
	var o, i, p float64
	var c, j, q, r, s int64
	k = m.G0
	b = k - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = e + base.I32_trunc_sat_f64_u(o)
	l = *(*int32)(unsafe.Add(a, uint32(f)+12))
	d = e + l
	n = int32(*(*uint16)(unsafe.Add(a, uint32(f)+6)))
	if n != 0 {
		h = l2 << 3
		s = int64(*(*uint8)(unsafe.Add(a, uint32(d+l2+h&-64))))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		p = *(*float64)(unsafe.Add(a, uint32(d+h+l2&-8+8)))
		*(*float64)(unsafe.Add(a, uint32(l0))) = p
	} else {
		g = d + l2*20
		i = *(*float64)(unsafe.Add(a, uint32(g)+8))
		c = int64(*(*uint8)(unsafe.Add(a, uint32(g)+17)))
		if c != 58 {
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
			*(*float64)(unsafe.Add(a, uint32(l0))) = i
		} else {
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
			*(*float64)(unsafe.Add(a, uint32(b)+16)) = i
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
			j = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
			*(*int64)(unsafe.Add(a, uint32(b))) = j
			Fn1847(m, b+32, b)
			a = m.M
			q = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
			r = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0))) = r
		}
	}
	m.G0 = b + 48
	return
}
func Fn544(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, c, f, k, l, n, o, g, p, q, r, s int32
	var t, u, v, w, h float64
	var d, i, x, y, z, A, B, C, D, e int64
	j = m.G0
	b = j - 64
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c&-129 == 67 {
		goto b
	}
	if c < 6 {
		goto b
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(t) == 0) != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto c
	}
	if d != 7 {
		goto f
	}
	u = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(u) == 0 {
		goto c
	}
f:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	f = base.I32_wrap_i64(i)
	if f == 7 {
		goto d
	}
	if f != 33 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn799(m, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	v = *(*float64)(unsafe.Add(a, uint32(b)+32))
	e = A
	h = v
h:
	if base.I32_wrap_i64(e) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
i:
	m.G0 = b + 64
	return
c:
	Fn1758(m, 42, 5720)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn1758(m, 42, 38616)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn714(m, l0, base.I32_wrap_i64(d))
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto i
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(b)+48))
	g = o + base.I32_trunc_sat_f64_u(w)
	D = int64(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e = D
	h = base.F64_convert_i32_s(p)
	goto h
g:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn797(m, b+48, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if n != 7 {
		goto e
	}
	goto d
a:
	return
}
func Fn554(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, c, d, i, j int32
	var k, l float64
	var e, f, n, o, p int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 31 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if c&-129 == 67 {
		goto a
	}
	if c < 5 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = 0
	if base.B2i32(c == 7)&base.B2i32(base.I32_trunc_sat_f64_u(k) == d) == d {
		goto c
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
d:
	m.G0 = b + 48
	return
b:
	Fn1758(m, 42, 3824)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(l))
	f = 12
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn702(m, l0, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		goto d
	}
e:
	return
}
func Fn573(m *base.Module, l0 int32, l1 int32) {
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
	h = Fn1863(m, b+16, b)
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
func Fn580(m *base.Module, l0 int32) int32 {
	b := m.M
	var f, v, c, a float64
	var w, n, g, x, h, i, o, d, p, q, e, j, r, s, k, l int32
	var t, u int32
	var y int64
	f = float64(0)
	w = 0
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	v = *(*float64)(unsafe.Add(b, uint32(l0)))
	g = n + base.I32_trunc_sat_f64_u(v)
	x = *(*int32)(unsafe.Add(b, uint32(g)+4))
	h = *(*int32)(unsafe.Add(b, uint32(g)+8))
	i = *(*int32)(unsafe.Add(b, uint32(n+(x-h)+-4)))
	if i < w {
		a = f
		goto a
	}
	o = *(*int32)(unsafe.Add(b, uint32(g)))
	if -1 < o {
		l = o
		goto c
	}
	y = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	d = base.I32_wrap_i64(y)
	if 83 <= d {
		goto f
	}
	e = 1
b:
	j = *(*int32)(unsafe.Add(b, uint32(g)+12))
	if -1 < j {
		goto g
	}
	if i < h {
		a = f
		goto a
	}
	c = base.F64_floor(base.F64_div(base.F64_convert_i32_s(i-h), base.F64_convert_i32_u(e)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto d
	}
	k = base.I32_trunc_sat_f64_s(c)
h:
	if k < 0 {
		a = f
		goto a
	}
	l = k
c:
	a = base.F64_convert_i32_u(l)
a:
	if base.F64_gt(a, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(a, float64(2.147483648e+09)) == 0 {
		goto e
	}
	return base.I32_trunc_sat_f64_s(a)
f:
	if !(85 <= uint32(d)) {
		e = 2
		goto b
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto b
	}
	if d == 90 {
		goto i
	}
	p = 8
j:
	if d == 89 {
		goto k
	}
	q = p
l:
	e = q
	goto b
i:
	p = 4
	goto j
k:
	q = 2
	goto l
d:
	if base.F64_lt(c, float64(0)) != 0 {
		goto m
	}
	r = 2147483647
n:
	if base.F64_ne(c, c) != 0 {
		goto o
	}
	s = r
p:
	k = s
	goto h
g:
	if j*e+h <= i {
		l = j
		goto c
	}
	a = f
	goto a
m:
	r = -2147483648
	goto n
o:
	s = 0
	goto p
e:
	if base.F64_lt(a, float64(0)) != 0 {
		goto q
	}
	t = 2147483647
r:
	if base.F64_ne(a, a) != 0 {
		goto s
	}
	u = t
t:
	return u
q:
	t = -2147483648
	goto r
s:
	u = 0
	goto t
}
func Fn595(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l int64
	var n float64
	f = m.G0
	b = f - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto a
	}
d:
	d = base.I32_wrap_i64(e)
	if uint32(d+-1) < 2 {
		goto b
	}
	if d == 195 {
		goto b
	}
	if d != 67 {
		goto e
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn896(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn1758(m, 42, 5200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto f
c:
	return
}
func Fn601(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, l, h, e, C, c, n, D, i, o, p, j, q int32
	var r, E, F, G, d, H, I int32
	var J, s, t, u, f, v, K float64
	var k, L, w, g, N, O, P, x, y, Q int64
	_ = D
	z = m.G0
	b = z - 64
	m.G0 = b
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if A != 10 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*float64)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(J))))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	l = 32
	h = b + l
	e = b + 16
	C = m.G0
	c = C - l
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	w = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	if w == k {
		goto f
	}
	t = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(h))) = t
	if w != 1 {
		goto h
	}
	u = *(*float64)(unsafe.Add(a, uint32(e)))
	g = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = g
	N = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	P = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	n = Fn1863(m, c+16, c)
	a = m.M
	if n != 2 {
		d = n
		goto a
	}
	D = base.B2i32(base.I32_wrap_i64(g) == 2)
	if base.I32_wrap_i64(g) == 2 {
		goto i
	}
	f = u
j:
	if base.I32_wrap_i64(g) == 2 {
		goto k
	}
	x = g
l:
	i = base.I32_wrap_i64(x)
	o = i & -129
	if o != 67 {
		goto b
	}
	if i != 1 {
		goto b
	}
	if base.F64_eq(f, float64(0)) != 0 {
		goto m
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	if d != 0 {
		goto n
	}
	v = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(h))) = v
h:
	m.G0 = c + 32
	K = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(K, float64(0)) == 0 {
		*(*float64)(unsafe.Add(a, uint32(b)+48)) = s
		y = 1
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
		Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b))) = Q
		Fn882(m, l0, b)
		a = m.M
		m.G0 = b + 64
		return
	}
	Fn1758(m, 45, 41208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn1758(m, 42, 30520)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	t = float64(1)
	goto g
i:
	f = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(u))
	goto j
d:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(F+r)))
	d = base.B2i32(G == E)
	goto a
b:
	j = 0
	if i != 1 {
		d = j
		goto a
	}
	if o != 67 {
		d = j
		goto a
	}
	if base.F64_ne(f, float64(0)) != 0 {
		d = j
		goto a
	}
	q = base.I32_trunc_sat_f64_u(f)
	if q != 0 {
		r = q
		goto d
	}
	d = 1
	goto a
k:
	x = 1
	goto l
m:
	p = base.I32_trunc_sat_f64_u(f)
	if p != 0 {
		r = p
		goto d
	}
	d = 1
	goto a
n:
	v = float64(0)
	goto o
c:
	return
}
func Fn608(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var e, c, i, j, k, l int64
	var n float64
	f = m.G0
	b = f - 80
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == 0 {
		goto a
	}
	if e != 7 {
		goto d
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(n) == 0 {
		goto a
	}
d:
	d = base.I32_wrap_i64(e)
	if uint32(d+-1) < 2 {
		goto b
	}
	if d == 195 {
		goto b
	}
	if d != 67 {
		goto e
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	Fn896(m, l0, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto c
	}
f:
	m.G0 = b + 80
	return
a:
	Fn1758(m, 42, 5200)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto f
c:
	return
}
func Fn617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, r, h, C, i, j, s, e, t, u, f, n, D int32
	var o, p, E, v int32
	var w, F, G, H, I, J int64
	var K, L, c, q, x, y, g, N, k, d, l float64
	z = m.G0
	b = z - 48
	m.G0 = b
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(w) != 1 {
		l = float64(0)
		goto b
	}
	if w != 1 {
		goto i
	}
	K = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = K
j:
	q = float64(0)
	if base.F64_gt(c, q) == 0 {
		goto e
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto e
	}
	x = base.F64_trunc(c)
	if base.F64_eq(c, x) != 0 {
		goto c
	}
	if base.F64_eq(base.F64_copysign(base.F64_sub(c, x), c), float64(0)) != 0 {
		goto c
	}
	l = q
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 48
	return
i:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn489(m, b+32, b+16)
	a = m.M
	A = m.ExcPending
	if A == 0 {
		L = *(*float64)(unsafe.Add(a, uint32(b)+32))
		c = L
		goto j
	}
	return
c:
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	g = float64(0)
	B = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	N = *(*float64)(unsafe.Add(a, uint32(b)))
	h = r + base.I32_trunc_sat_f64_u(N)
	C = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(r+(C-i)+-4)))
	if j < B {
		d = g
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < s {
		p = s
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e = base.I32_wrap_i64(J)
	if 83 <= e {
		goto k
	}
	f = 1
d:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		d = g
		goto a
	}
	k = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto g
	}
	o = base.I32_trunc_sat_f64_s(k)
m:
	if o < 0 {
		d = g
		goto a
	}
	p = o
f:
	d = base.F64_convert_i32_u(p)
a:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(d)
n:
	l = base.F64_convert_i32_u(base.F64_ge(y, g) & base.F64_lt(y, base.F64_convert_i32_s(v)))
	goto b
e:
	if base.F64_ne(base.F64_sub(c, base.F64_trunc(c)), float64(0)) != 0 {
		l = q
		goto b
	}
	goto c
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto d
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto d
	}
	if e == 90 {
		goto o
	}
	t = 8
p:
	if e == 89 {
		goto q
	}
	u = t
r:
	f = u
	goto d
o:
	t = 4
	goto p
q:
	u = 2
	goto r
g:
	D = Fn1747(m, k)
	a = m.M
	o = D
	goto m
l:
	if n*f+i <= j {
		p = n
		goto f
	}
	d = g
	goto a
h:
	E = Fn1747(m, d)
	a = m.M
	v = E
	goto n
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, c, s, t, u, I, v, h, J, i, j, w, f, x, y, g int32
	var p, K, q, r, L, z, A, N, B, C, D, E, O, P int32
	var k, d, Q, R, l, S, n, b, e, F, G, o float64
	var T, U, V int64
	H = m.G0
	c = H - 16
	m.G0 = c
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = base.F64_add(k, float64(1))
	Q = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_eq(Q, float64(0)) != 0 {
		o = d
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(R)
	u = *(*int32)(unsafe.Add(a, uint32(s+t)))
	if u != -1 {
		A = u
		goto h
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	l = float64(0)
	I = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, uint32(c)))
	h = v + base.I32_trunc_sat_f64_u(S)
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(v+(J-i)+-4)))
	if j < I {
		b = l
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < w {
		r = w
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(c)+8))
	f = base.I32_wrap_i64(V)
	if 83 <= f {
		goto i
	}
	g = 1
c:
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < p {
		goto j
	}
	if j < i {
		b = l
		goto a
	}
	n = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(g)))
	if base.F64_gt(n, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(n, float64(2.147483648e+09)) == 0 {
		goto e
	}
	q = base.I32_trunc_sat_f64_s(n)
k:
	if q < 0 {
		b = l
		goto a
	}
	r = q
d:
	b = base.F64_convert_i32_u(r)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto f
	}
	z = base.I32_trunc_sat_f64_s(b)
l:
	A = z
h:
	if base.F64_ge(d, base.F64_convert_i32_s(A)) != 0 {
		o = d
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 67 {
		o = d
		goto b
	}
	e = base.F64_add(base.F64_add(k, k), base.F64_convert_i32_u(t))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	D = base.I32_trunc_sat_f64_s(e)
m:
	E = s + D
	O = int32(*(*uint16)(unsafe.Add(a, uint32(E)+6)))
	if uint32((O+8192)&65535) < 64512 {
		goto n
	}
	F = base.F64_add(k, float64(2))
o:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(E)+4)))
	if P&64512 != 55296 {
		goto p
	}
	G = F
q:
	o = G
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = c + 16
	return
i:
	if !(85 <= uint32(f)) {
		g = 2
		goto c
	}
	if !(87 <= uint32(f)) {
		g = 4
		goto c
	}
	if f == 90 {
		goto r
	}
	x = 8
s:
	if f == 89 {
		goto t
	}
	y = x
u:
	g = y
	goto c
r:
	x = 4
	goto s
t:
	y = 2
	goto u
e:
	K = Fn1747(m, n)
	a = m.M
	q = K
	goto k
j:
	if p*g+i <= j {
		r = p
		goto d
	}
	b = l
	goto a
f:
	L = Fn1747(m, b)
	a = m.M
	z = L
	goto l
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	B = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	C = B
y:
	D = C
	goto m
v:
	B = -2147483648
	goto w
x:
	C = 0
	goto y
n:
	F = d
	goto o
p:
	G = d
	goto q
}
func Fn625(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D int32
	var U, V, W float64
	var X, Y, Z, aa, ab, ac, ad, ae, af int64
	E = m.G0
	b = E - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X&4294967167 != 67 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(V)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn1760(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn899(m, b+32, b, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 56
	W = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(W))
	m.G0 = b + 48
	return
g:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto b
	}
	Fn1758(m, 42, 40384)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 40384)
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
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn694(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[61]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[6]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn1760(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D, U int32
	var V, W float64
	var X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	E = m.G0
	b = E - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X&4294967167 != 67 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
i:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ad
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(W)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn1760(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn537(m, l0, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	m.G0 = b + 64
	return
g:
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(V) != 0 {
		goto b
	}
	Fn1758(m, 42, 38040)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 38040)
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
h:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn694(m, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[61]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[6]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn1760(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn635(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, s, F, G, H, I, j, c, d, t, u, J, v, w, k int32
	var f, K, L, N, O, e, x, y, l, n, g, h, i, P, z, Q int32
	var A, R, S, o, p, B, q, r, C, T, D int32
	var U, V float64
	var W, X, Y, Z, aa, ab, ac, ad, ae int64
	E = m.G0
	b = E - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch s {
	case 0:
		goto f
	case 1, 2, 3, 4, 5, 6:
		goto b
	case 7:
		goto g
	default:
	}
	if s == 67 {
		goto c
	}
b:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if W&4294967167 != 67 {
		goto h
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
i:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ac
	I = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if I != 195 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = base.I32_trunc_sat_f64_u(V)
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(c+j)))
	t = d << 1
	u = t + 6
	if uint32(u) < 8193 {
		goto j
	}
	J = Fn1760(m, u, 67)
	a = m.M
	e = J
d:
	*(*int32)(unsafe.Add(a, uint32(c+e))) = d
	if d == 0 {
		goto e
	}
	x = d & 3
	if uint32(d) < 4 {
		p = 0
		goto k
	}
	y = 0
	l = e
	n = j
l:
	g = c + l
	h = 4
	i = c + n
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i+h))))
	*(*uint16)(unsafe.Add(a, uint32(g+h))) = uint16(P)
	z = 6
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+z))) = uint16(Q)
	A = 8
	R = int32(*(*uint8)(unsafe.Add(a, uint32(i+z))))
	*(*uint16)(unsafe.Add(a, uint32(g+A))) = uint16(R)
	S = int32(*(*uint8)(unsafe.Add(a, uint32(i+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(S)
	o = y + h
	if d&-4 != o {
		y = o
		l = l + A
		n = n + h
		goto l
	}
	if x == 0 {
		goto e
	}
	p = o
k:
	B = 4
	q = p + j + c + B
	r = e + p<<1 + c + B
	C = x
m:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(T)
	D = C + -1
	if D != 0 {
		q = q + 1
		r = r + 2
		C = D
		goto m
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(e)
c:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn620(m, l0, b, 0)
	a = m.M
	m.G0 = b + 48
	return
g:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(U) != 0 {
		goto b
	}
	Fn1758(m, 42, 34104)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn1758(m, 42, 34104)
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
h:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn694(m, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(t+13)>>3))+uint32(_consts[61]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	k = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	K = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if !(uint32(K) <= uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = f + w
		L = *(*int32)(unsafe.Add(a, _consts[6]))
		N = 67
		*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(f)>>4)))) = uint8(N)
		e = f
		goto d
	}
	O = Fn1760(m, w, 67)
	a = m.M
	e = O
	goto d
}
func Fn638(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, c, e, f, r, s, t, d, u int32
	var g, j, k, l, h, v float64
	var w, x, i, n, y, z, A, o int64
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto d
	}
	j = float64(0)
	if base.F64_gt(g, j)|base.F64_lt(g, j) != 1 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 80
	return
a:
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	y = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn881(m, b+64, b+16, b)
	a = m.M
	goto c
d:
	if e&255 == 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	f = b + 32
	i = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if i != 1 {
		goto e
	}
	k = *(*float64)(unsafe.Add(a, uint32(f)))
	l = float64(0)
	d = base.F64_gt(k, l) | base.F64_lt(k, l)
b:
	if d != 0 {
		goto c
	}
	goto a
e:
	h = *(*float64)(unsafe.Add(a, uint32(f)))
	if i&-129 == 67 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(h))))
		d = base.B2i32(t != r)
		goto b
	}
	if i == 4 {
		d = base.F64_ne(h, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) != 0)
	goto b
}
func Fn692(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var K, L, b, N, l, n, j, e, O, P, Q, R, c, S, f, o int32
	var p, T, q, U, r, s, V, g, W, t, X, u, v, Y, Z, aa int32
	var w, x, k, h, ab, ac, ad, ae, d, af, y, i, z, ag, A, B int32
	var ah, C, D, E, ai, F int32
	var G, H, aj, ak, I, al, J, am int64
	var an float64
	K = 0
	L = m.G0
	b = L - 48
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	j = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	O = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(O) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = e + n
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = 37
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(e)>>4)))) = uint8(Q)
	c = e
c:
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(S+c))) = K
	f = c + 32
	o = 0
d:
	p = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	q = T + f
	*(*uint8)(unsafe.Add(a, uint32(q+-16))) = uint8(p)
	G = 0
	*(*int64)(unsafe.Add(a, uint32(q+-24))) = G
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	r = U + f
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(r+-8))) = G
	s = o + 2
	if 2 != s {
		f = f + 32
		o = s
		goto d
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(V+c)+4)) = 2
	g = N + c
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = an
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(g)+32)) = uint8(H)
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto a
	}
	W = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if t == W {
		goto a
	}
	if uint32(c) < uint32(t) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	u = int32(uint32(c) >> 5)
	v = X + u&134217472 + u&224
	aj = *(*int64)(unsafe.Add(a, uint32(v)))
	ak = *(*int64)(unsafe.Add(a, uint32(v)+16))
	if aj&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(ak^-1) == 0 {
		goto a
	}
e:
	Y = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(c)>>9)))) = uint8(Z)
a:
	aa = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(aa)
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	w = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[3]))))
	k = w * 12
	h = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	ab = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(ab) <= uint32(h) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = h + x
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	ad = 72
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(h)>>4)))) = uint8(ad)
	d = h
g:
	af = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	i = y + d
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = af
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	z = d + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, y+z, int32(0), int32(32))
	ag = 0
	A = *(*int32)(unsafe.Add(a, _consts[72]))
	B = Fn1738(m, ag, 6)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	C = B + ah
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(C))) = A + 2
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(B)
	I = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	al = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	D = 0
	Fn1834(m, d, D, b+16)
	a = m.M
	E = Fn1738(m, D, 6)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + ai
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(F))) = A + 3
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(E)
	J = 6
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	am = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	Fn1834(m, d, 1, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 48
	return
b:
	R = Fn1760(m, n, 37)
	a = m.M
	c = R
	goto c
f:
	ae = Fn1760(m, x, 72)
	a = m.M
	d = ae
	goto g
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, g, h int32
	var c, i, j, k, l, n, o, p, d int64
	e = m.G0
	b = e - 96
	m.G0 = b
	f = Fn656(m)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(f)
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	l = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn517(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	h = m.ExcPending
	if h == 0 {
		d = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = b + 96
		return
	}
a:
	return
}
func Fn697(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j int32
	var c, d, e, k, l, n, o, p, f int64
	g = m.G0
	b = g - 112
	m.G0 = b
	h = Fn656(m)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	c = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	d = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(h)
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn517(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	j = m.ExcPending
	if j == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 112
		return
	}
a:
	return
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, f, g, h, i, j, k, e int64
	var l, b, n int32
	c = 0
	l = m.G0
	b = l - 96
	m.G0 = b
	d = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn705(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		return
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g int32
	var c, d, h, i, j, k, l, n, e int64
	f = m.G0
	b = f - 96
	m.G0 = b
	c = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	d = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = d
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	Fn705(m, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 96
	return
}
func Fn709(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, h, p, e, q, r, s, d, t, u, v, w int32
	var x, y, i, z, A, f, B, C, D, E int64
	var j, k, l, n, g, F, c float64
	o = m.G0
	b = o - 80
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 7 {
		goto c
	}
	if h != 33 {
		goto e
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	Fn501(m, b+64, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto d
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if 1 < uint64(i+-1) {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+64))
	k = float64(0)
	c = base.F64_convert_i32_u(base.F64_gt(j, k) | base.F64_lt(j, k) ^ 1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
c:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(F))+4)))
	c = base.F64_convert_i32_u(w & 1)
	goto a
e:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn797(m, b+48, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = E
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if u != 7 {
		c = float64(0)
		goto a
	}
	goto c
d:
	return
f:
	if base.B2i32(i == 0) != 0 {
		c = base.F64_convert_i32_u(int32(1))
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	e = b + 16
	f = *(*int64)(unsafe.Add(a, uint32(e)+8))
	if f != 1 {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(e)))
	n = float64(0)
	d = base.F64_gt(l, n) | base.F64_lt(l, n)
b:
	c = base.F64_convert_i32_u(base.B2i32(d == 0))
	goto a
g:
	g = *(*float64)(unsafe.Add(a, uint32(e)))
	if f&-129 == 67 {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[0]))
		s = *(*int32)(unsafe.Add(a, uint32(r+base.I32_trunc_sat_f64_u(g))))
		d = base.B2i32(s != q)
		goto b
	}
	if f == 4 {
		d = base.F64_ne(g, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(g) != 0)
	goto b
}
func Fn711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, g, l int32
	var e, n, d float64
	var f, h, i, o, p, q, c, r, s, t, u int64
	j = m.G0
	b = j - 80
	m.G0 = b
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(f) != 7 {
		d = e
		c = f
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		d = e
		c = f
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	i = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	Fn795(m, b+48, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto c
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+48))
	q = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = n
	c = q
b:
	g = base.I32_wrap_i64(c)
	if g != 5 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
a:
	m.G0 = b + 80
	return
c:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = d
	if g&-129 == 67 {
		r = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn694(m, l0, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn715(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, i, j, d, k int32
	var l, n, o, p, q, r, e, s int64
	var t float64
	f = m.G0
	b = f - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c == 7 {
		goto a
	}
	if c != 33 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	Fn799(m, l0, b+16)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
c:
	m.G0 = b + 48
	return
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = j + base.I32_trunc_sat_f64_u(t)
	s = int64(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(k)
	goto c
d:
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn797(m, b+32, b)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = r
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if i == 7 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto c
b:
	return
}
func Fn719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var G, o, H, I, J, b, d, K, L, N, i, O, f, j, c, P int32
	var Q, R, S, T, g, U, V, W, X, Y, p, Z, q, r, s, t int32
	var u, v, e int32
	var aa, ab, w, k, ac, ad, x, y, l, z, n, A, B, h, C, D int64
	var E, ae, F int64
	_, _, _ = L, U, X
	G = 0
	o = *(*int32)(unsafe.Add(a, _consts[75]))
	if o == G {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	q = o
	r = H
e:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	s = 15
	t = l2 ^ l1<<(uint(s)%32)
	u = (int32(uint32(t)>>(uint(s)%32)) ^ t) * -2048144777
	v = (int32(uint32(u)>>13) ^ u) * -1028477379
	e = r + q + (int32(uint32(v)>>16)^v)&4095*20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	return
d:
	I = 0
	J = m.G0
	b = J - 32
	m.G0 = b
	d = 81920
b:
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	if K != 0 {
		goto f
	}
	Fn1762(m)
	a = m.M
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[75])) = g
	Y = 0
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, g+p, Y, int32(81920))
	Z = *(*int32)(unsafe.Add(a, _consts[75]))
	q = Z
	r = p
	goto e
h:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = V
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	ae = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(ae) >> 20)
	W = *(*int32)(unsafe.Add(a, _consts[63]))
	X = Fn1732(m, W, 33561946, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4]))) = c + f
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = -2
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(c)>>4)))) = uint8(R)
	if f == 0 {
		g = c
		goto a
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, T+c, S, f)
	g = c
	goto a
f:
	L = 0
	aa = *(*int64)(unsafe.Add(a, _consts[64]))
	ab = *(*int64)(unsafe.Add(a, _consts[65]))
	w = aa + ab
	k = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	ac = *(*int64)(unsafe.Add(a, _consts[67]))
	if ac < 51 {
		n = k
		goto i
	}
	ad = *(*int64)(unsafe.Add(a, _consts[68]))
	x = ad << 1
	y = 134217728
	if x < y {
		goto j
	}
	l = y
k:
	if k < l {
		goto l
	}
	z = k
m:
	n = z
i:
	A = 134217728
	B = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(B) < uint64(A) {
		goto n
	}
	h = 0
o:
	C = 1048576
	if uint64(C) < uint64(h) {
		goto p
	}
	D = C
q:
	if uint64(h) < uint64(n) {
		goto r
	}
	E = n
s:
	if w < E {
		goto t
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, w)
	a = m.M
t:
	if uint32(d) < 8193 {
		goto u
	}
	N = Fn1782(m, d, I)
	a = m.M
	g = N
	goto a
j:
	l = x
	goto k
l:
	z = l
	goto m
n:
	h = int64(uint64(A-B) >> 2)
	goto o
p:
	D = h
	goto q
r:
	E = D
	goto s
u:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[61]))))
	O = Fn1780(m, i)
	a = m.M
	if O == 0 {
		goto h
	}
	f = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[3]))))
	j = i * 12
	c = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[4])))
	P = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5])))
	if uint32(P) <= uint32(c) {
		d = f
		goto b
	}
	goto c
	goto c
}
func Fn726(m *base.Module, l0 int32, l1 int32) {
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
	Fn726(m, l0, c)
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
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[76]))))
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
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[76]))))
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
		Fn1739(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
}
func Fn731(m *base.Module, l0 int32, l1 int32) {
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
		Fn1739(m, c+32, e)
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
	Fn731(m, l0, c)
	a = m.M
	goto d
}
func Fn732(m *base.Module, l0 int32, l1 int32) {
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4665131079630323712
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
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4665148671816368128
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
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665131079630323712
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
		Fn1739(m, c+32, e)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665148671816368128
	goto d
k:
	N = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	O = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	Fn732(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	G = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(G))
	goto d
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, d, e, n, o, f, p, q, r int32
	var g, s, h, c float64
	var t, u, i, v, w, x, y, z int64
	j = m.G0
	b = j - 80
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 11 {
		goto c
	}
	g = float64(0)
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(s))+8))
	if e == l {
		c = g
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	n = Fn699(m, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(n)
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	f = Fn700(m, b+32, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	if f == -1 {
		c = g
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(d+e+f<<2)))
	if q != 0 {
		goto d
	}
	h = float64(0)
e:
	c = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
c:
	Fn1758(m, 42, 40512)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	h = float64(1)
	goto e
}
func Fn740(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn739(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 80
	return
c:
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	Fn694(m, b+64, b+48)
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
	Fn694(m, b+64, b+32)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto g
	}
	goto a
	goto a
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, e, j, k, l, n, f, o, p, q int32
	var c, g, r, s, t, u, v, w, x, d int64
	var y, z, A, h float64
	i = m.G0
	b = i - 64
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto b
	}
	if c != 7 {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(y) == 0 {
		goto b
	}
e:
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	e = base.I32_wrap_i64(g)
	if e == 7 {
		goto c
	}
	if e != 33 {
		goto f
	}
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	Fn799(m, b+32, b+16)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+40))
	z = *(*float64)(unsafe.Add(a, uint32(b)+32))
	d = u
	h = z
g:
	if base.I32_wrap_i64(d) == 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
h:
	m.G0 = b + 64
	return
b:
	Fn1758(m, 42, 5720)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn714(m, l0, base.I32_wrap_i64(c))
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto h
c:
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*float64)(unsafe.Add(a, uint32(b)+48))
	f = n + base.I32_trunc_sat_f64_u(A)
	x = int64(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	o = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d = x
	h = base.F64_convert_i32_s(o)
	goto g
f:
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	Fn797(m, b+48, b)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if l != 7 {
		goto d
	}
	goto c
a:
	return
}
func Fn749(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var g, a, h, i int32
	var c, d, e, f, j, k, l, n int64
	g = m.G0
	a = g - 144
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	e = 4678114112931102720
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = e
	f = 7
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	j = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	Fn480(m, a+128, a+64, a+48, a+32, a+16)
	b = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	Fn1756(m, a)
	b = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
}
func Fn751(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var al, am, b, C, D, E, i, an, ao, j, k, F, l, c, d, ap int32
	var aq, n, G, H, I, o, ar, as, p, q, J, r, e, f, at, K int32
	var L, N, O, s, g, P, t, Q, R, u, v, S, w, T, U, V int32
	var W, au, X, Y, Z, aa, x, h, ab, y, ac, ad, z, A, ae, B int32
	var af, ag, ah, ai int32
	var av, aw, ax, ay float64
	var aj, ak int64
	al = 0
	am = m.G0
	b = am - 16
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = C + l1*24
	av = *(*float64)(unsafe.Add(a, _consts[77]))
	E = base.I32_trunc_sat_f64_u(av)
	i = D + E
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if an != 6 {
		j = al
		k = 65535
	} else {
		ao = *(*int32)(unsafe.Add(a, uint32(i)+4))
		j = 1
		k = ao
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if F == -1 {
		B = j
		af = k
		ag = E
	} else {
		l = F
		c = j
		d = k
		for {
			ap = 0
			aq = m.G0
			n = aq - 16
			m.G0 = n
			G = *(*int32)(unsafe.Add(a, _consts[0]))
			H = G + l*24
			aw = *(*float64)(unsafe.Add(a, _consts[77]))
			I = base.I32_trunc_sat_f64_u(aw)
			o = H + I
			ar = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
			if ar != 6 {
				p = ap
				q = 65535
			} else {
				as = *(*int32)(unsafe.Add(a, uint32(o)+4))
				p = 1
				q = as
			}
			J = *(*int32)(unsafe.Add(a, uint32(o)+12))
			if J == -1 {
				w = p
				T = q
				U = I
			} else {
				r = J
				e = p
				f = q
				for {
					Fn751(m, n, r)
					a = m.M
					at = 0
					ax = *(*float64)(unsafe.Add(a, _consts[77]))
					K = base.I32_trunc_sat_f64_u(ax)
					L = G + r*24 + K
					N = *(*int32)(unsafe.Add(a, uint32(L)+20))
					O = int32(uint32(N) >> 16)
					if O == at {
						u = e
						v = f
					} else {
						s = N & 65535
						if s < f {
							g = s
						} else {
							g = f
						}
						P = g + e
						t = s + O
						if t < P {
							Q = P
						} else {
							Q = t
						}
						if e != 0 {
							R = Q
						} else {
							R = t
						}
						u = R - g
						v = g
					}
					S = *(*int32)(unsafe.Add(a, uint32(L)+16))
					if S != -1 {
						r = S
						e = u
						f = v
						continue
					}
					break
					break
				}
				w = u
				T = v
				U = K
			}
			aj = 0
			*(*int64)(unsafe.Add(a, uint32(b))) = aj
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
			if w != 0 {
				V = T
			} else {
				V = 0
			}
			W = 16
			*(*int32)(unsafe.Add(a, uint32(H+U)+20)) = V | w<<(uint(W)%32)
			m.G0 = n + W
			au = 0
			ay = *(*float64)(unsafe.Add(a, _consts[77]))
			X = base.I32_trunc_sat_f64_u(ay)
			Y = C + l*24 + X
			Z = *(*int32)(unsafe.Add(a, uint32(Y)+20))
			aa = int32(uint32(Z) >> 16)
			if aa == au {
				z = c
				A = d
			} else {
				x = Z & 65535
				if x < d {
					h = x
				} else {
					h = d
				}
				ab = h + c
				y = x + aa
				if y < ab {
					ac = ab
				} else {
					ac = y
				}
				if c != 0 {
					ad = ac
				} else {
					ad = y
				}
				z = ad - h
				A = h
			}
			ae = *(*int32)(unsafe.Add(a, uint32(Y)+16))
			if ae != -1 {
				l = ae
				c = z
				d = A
				continue
			}
			break
			break
		}
		B = z
		af = A
		ag = X
	}
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	if B != 0 {
		ah = af
	} else {
		ah = 0
	}
	ai = 16
	*(*int32)(unsafe.Add(a, uint32(D+ag)+20)) = ah | B<<(uint(ai)%32)
	m.G0 = b + ai
	return
}
func Fn752(m *base.Module, l0 int32) int32 {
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
	I = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if I&2 != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	C = J
f:
	ag = 0
	D = Fn859(m, 1, ag)
	a = m.M
	ak = *(*float64)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, uint32(C+D*24+base.I32_trunc_sat_f64_u(ak))+4)) = l0
	E = D
g:
	m.G0 = g + 16
	return E
e:
	K = 0
	d = *(*int32)(unsafe.Add(a, _consts[79]))
	o = (d + 1) << 3
	j = *(*int32)(unsafe.Add(a, _consts[80]))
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
	N = Fn1760(m, b, 0)
	a = m.M
	e = N
a:
	r = 2147483647
	if uint32(e) < uint32(r) {
		goto n
	}
	l = r
o:
	F = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(F, float64(0)) != 0 {
		goto c
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[79]))
	s = W << 3
	if s == V {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, t+l, t+base.I32_trunc_sat_f64_u(F), s)
c:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	X = 0
	*(*float64)(unsafe.Add(a, _consts[81])) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, _consts[80])) = b
h:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(g))) = G
	Y = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, _consts[79]))
	ah = *(*float64)(unsafe.Add(a, _consts[81]))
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
	ab = *(*int32)(unsafe.Add(a, _consts[79]))
	n = 1
	*(*int32)(unsafe.Add(a, _consts[79])) = ab + n
	ac = *(*int32)(unsafe.Add(a, _consts[78]))
	y = Fn753(m, d, n, base.B2i32(ac&144 == aa))
	a = m.M
	if n < y {
		goto d
	}
	ai = *(*float64)(unsafe.Add(a, _consts[81]))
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
	A = Fn859(m, 2, af)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, _consts[77]))
	B = i + A*24 + base.I32_trunc_sat_f64_u(aj)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = d
	E = A
	goto g
b:
	L = Fn1747(m, f)
	a = m.M
	p = L
	goto k
i:
	f = base.F64_convert_i32_s(j)
	goto j
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[61]))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	k = q * 12
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(O) <= uint32(c) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = c + h
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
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
	U = Fn1760(m, h, 0)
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
	*(*int32)(unsafe.Add(a, _consts[79])) = d
	C = i
	goto f
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Y, bC, w, x, Z, b, y, aa, bD, ab, g, ac, ad, ae, af, ag int32
	var ah, ai, bE, aj, ak, z, al, am, an, ao, ap, A, bF, i, j, aq int32
	var k, c, ar, B, C, as, at, au, bG, av, aw, ax, ay, az, aA, aB int32
	var aC, l, aD, D, n, bH, aE, bI, d, bJ, aF, aG, bK, E, F, aH int32
	var e, G, aI, bL, aJ, h, aK, aL, aM, aN, aO, aP, aQ, bM, aR, aS int32
	var H, aT, aU, aV, aW, aX, I, bN, o, p, aY, q, f, aZ, J, K int32
	var a0, a1, a2, bO, a3, a4, a5, a6, a7, a8, a9, ba, r, bb, L, N int32
	var O, bP, bQ, s, P, bR, bc, t, Q, R, bd, be, bf, bS, bT, bg int32
	var bh, bi, bj, bk, bU, bV, bl, u, bm, bn, S, v, T, bW, bX, bY int32
	var bo, bp, bq, br, bZ, b0, bs, bt, U, bu, bv, bw, V, W, bx, b1 int32
	var b2, b3, b4, b5, by, bz int32
	var b6, b7, b8, b9, ca, cb, X, bA, bB, cc, cd, ce, cf float64
	_, _, _, _, _, _, _, _ = bC, bF, bK, bN, bS, bU, bW, bZ
	Y = l1 + l0
	if l1 < 2 {
		goto j
	}
	bC = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	b6 = *(*float64)(unsafe.Add(a, _consts[81]))
	x = base.I32_trunc_sat_f64_u(b6)
	Z = w + x
	b = l0 + 1
k:
	y = b << 3
	aa = Z + y
	bD = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)))
	if b <= l0 {
		z = y
		goto b
	}
	g = y
	ac = b + -1
l:
	ad = Z + g
	ae = *(*int32)(unsafe.Add(a, uint32(ad+-8)))
	if ae <= ab {
		z = g
		goto b
	}
	af = x + g
	ag = 2147483647
	if uint32(af) < uint32(ag) {
		goto m
	}
	ah = ag
n:
	ai = w + ah
	bE = *(*int32)(unsafe.Add(a, uint32(ad+-4)))
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = bE
	*(*int32)(unsafe.Add(a, uint32(ai))) = ae
	aj = g + -8
	ak = ac + -1
	if l0 <= ak {
		g = aj
		ac = ak
		goto l
	}
	z = aj
b:
	al = z + x
	am = 2147483647
	if uint32(al) < uint32(am) {
		goto o
	}
	an = am
p:
	ao = w + an
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = bD
	*(*int32)(unsafe.Add(a, uint32(ao))) = ab
	ap = b + 1
	if ap < b {
		goto q
	}
	A = ap
r:
	if A < Y {
		b = A
		goto k
	}
j:
	if l1 < 1 {
		D = l0
		goto s
	}
	bF = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	b7 = *(*float64)(unsafe.Add(a, _consts[81]))
	j = base.I32_trunc_sat_f64_u(b7)
	aq = i + j
	k = i + (j + l0<<3)
	c = l0
	ar = l0
t:
	B = c << 3
	C = *(*int32)(unsafe.Add(a, uint32(k+4)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	if c <= l0 {
		goto c
	}
	at = *(*int32)(unsafe.Add(a, uint32(aq+B+-4)))
	if at+1 < as {
		goto c
	}
	if C <= at {
		l = c
		goto d
	}
	au = B + -8
	bG = *(*int32)(unsafe.Add(a, uint32(aq+au)))
	av = au + j
	aw = 2147483647
	if uint32(av) < uint32(aw) {
		goto u
	}
	ax = aw
v:
	ay = i + ax
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(ay))) = bG
	l = c
d:
	aD = ar + 1
	if aD < Y {
		k = k + 8
		c = l
		ar = aD
		goto t
	}
	D = l
s:
	*(*int32)(unsafe.Add(a, _consts[79])) = D
	n = D - l0
	bH = 0
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	if aE&2 == bH {
		d = n
		goto e
	}
	if n < 1 {
		d = n
		goto e
	}
	bI = Fn753(m, l0, n, base.B2i32(aE&144 == 0))
	a = m.M
	d = bI
e:
	b8 = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ne(b8, float64(0)) != 0 {
		goto w
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[0]))
	V = d
	W = bJ
x:
	if V != 1 {
		goto a
	}
	ce = *(*float64)(unsafe.Add(a, _consts[81]))
	bx = W + base.I32_trunc_sat_f64_u(ce) + l0<<3
	b1 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if b1 != 0 {
		goto a
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if b2 < 1114111 {
		goto a
	}
	b3 = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = l0
	b4 = Fn859(m, 3, b3)
	a = m.M
	return b4
m:
	ah = af
	goto n
o:
	an = al
	goto p
q:
	A = 2147483647
	goto r
c:
	az = B + j
	aA = 2147483647
	if uint32(az) < uint32(aA) {
		goto y
	}
	aB = aA
z:
	aC = i + aB
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(aC))) = as
	l = c + 1
	goto d
u:
	ax = av
	goto v
y:
	aB = az
	goto z
w:
	aF = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = d + l0
	if d < 2 {
		goto A
	}
	bK = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	b9 = *(*float64)(unsafe.Add(a, _consts[81]))
	F = base.I32_trunc_sat_f64_u(b9)
	aH = E + F
	e = l0 + 1
B:
	G = e << 3
	aI = aH + G
	bL = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if e <= l0 {
		H = G
		goto f
	}
	h = G
	aK = e + -1
C:
	aL = aH + h
	aM = *(*int32)(unsafe.Add(a, uint32(aL+-8)))
	if aM <= aJ {
		H = h
		goto f
	}
	aN = F + h
	aO = 2147483647
	if uint32(aN) < uint32(aO) {
		goto D
	}
	aP = aO
E:
	aQ = E + aP
	bM = *(*int32)(unsafe.Add(a, uint32(aL+-4)))
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = bM
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aM
	aR = h + -8
	aS = aK + -1
	if l0 <= aS {
		h = aR
		aK = aS
		goto C
	}
	H = aR
f:
	aT = H + F
	aU = 2147483647
	if uint32(aT) < uint32(aU) {
		goto F
	}
	aV = aU
G:
	aW = E + aV
	*(*int32)(unsafe.Add(a, uint32(aW)+4)) = bL
	*(*int32)(unsafe.Add(a, uint32(aW))) = aJ
	aX = e + 1
	if aX < e {
		goto H
	}
	I = aX
I:
	if I < aG {
		e = I
		goto B
	}
A:
	if d < 1 {
		L = l0
		goto J
	}
	bN = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	ca = *(*float64)(unsafe.Add(a, _consts[81]))
	p = base.I32_trunc_sat_f64_u(ca)
	aY = o + p
	q = o + (p + l0<<3)
	f = l0
	aZ = l0
K:
	J = f << 3
	K = *(*int32)(unsafe.Add(a, uint32(q+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(q)))
	if f <= l0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(aY+J+-4)))
	if a1+1 < a0 {
		goto g
	}
	if K <= a1 {
		r = f
		goto h
	}
	a2 = J + -8
	bO = *(*int32)(unsafe.Add(a, uint32(aY+a2)))
	a3 = a2 + p
	a4 = 2147483647
	if uint32(a3) < uint32(a4) {
		goto L
	}
	a5 = a4
M:
	a6 = o + a5
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(a6))) = bO
	r = f
h:
	bb = aZ + 1
	if bb < aG {
		q = q + 8
		f = r
		aZ = bb
		goto K
	}
	L = r
J:
	*(*int32)(unsafe.Add(a, _consts[79])) = L
	N = L - l0
	O = 1114111
	bP = 0
	bQ = m.G0
	s = bQ - 16
	m.G0 = s
	P = *(*int32)(unsafe.Add(a, _consts[79]))
	if N < 1 {
		v = bP
		T = P
		goto i
	}
	bR = 0
	bc = *(*int32)(unsafe.Add(a, _consts[0]))
	cb = *(*float64)(unsafe.Add(a, _consts[81]))
	t = bc + l0<<3
	Q = l0 + 1
	R = bR
	bd = P
	X = cb
N:
	be = base.I32_trunc_sat_f64_u(X)
	bf = *(*int32)(unsafe.Add(a, uint32(t+be)))
	if bf <= R {
		u = bd
		bB = X
		bm = be
		goto O
	}
	Fn861(m, s, 1)
	a = m.M
	bS = 0
	bT = *(*int32)(unsafe.Add(a, _consts[79]))
	bA = *(*float64)(unsafe.Add(a, _consts[81]))
	bg = base.I32_trunc_sat_f64_u(bA)
	bh = bT<<3 + bg
	bi = 2147483647
	if uint32(bh) < uint32(bi) {
		goto P
	}
	bj = bi
Q:
	bk = bc + bj
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = bf + -1
	*(*int32)(unsafe.Add(a, uint32(bk))) = R
	bU = 0
	bV = *(*int32)(unsafe.Add(a, _consts[79]))
	bl = bV + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = bl
	u = bl
	bB = bA
	bm = bg
O:
	bn = *(*int32)(unsafe.Add(a, uint32(t+bm+4)))
	S = bn + 1
	if O <= bn {
		v = S
		T = u
		goto i
	}
	if Q < N+l0 {
		t = t + 8
		Q = Q + 1
		R = S
		bd = u
		X = bB
		goto N
	}
	v = S
	T = u
i:
	if O < v {
		bt = T
		goto R
	}
	Fn861(m, s, 1)
	a = m.M
	bW = 0
	bX = *(*int32)(unsafe.Add(a, _consts[0]))
	bY = *(*int32)(unsafe.Add(a, _consts[79]))
	cc = *(*float64)(unsafe.Add(a, _consts[81]))
	bo = bY<<3 + base.I32_trunc_sat_f64_u(cc)
	bp = 2147483647
	if uint32(bo) < uint32(bp) {
		goto S
	}
	bq = bp
T:
	br = bX + bq
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(br))) = v
	bZ = 0
	b0 = *(*int32)(unsafe.Add(a, _consts[79]))
	bs = b0 + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = bs
	bt = bs
R:
	m.G0 = s + 16
	U = bt - P
	bu = U << 3
	if bu == 0 {
		goto U
	}
	cd = *(*float64)(unsafe.Add(a, _consts[81]))
	bv = aF + base.I32_trunc_sat_f64_u(cd)
	bw = 3
	base.MemoryCopy(m, bv+l0<<(uint(bw)%32), bv+(N+l0)<<(uint(bw)%32), bu)
U:
	*(*int32)(unsafe.Add(a, _consts[79])) = U + l0
	V = U
	W = aF
	goto x
D:
	aP = aN
	goto E
F:
	aV = aT
	goto G
H:
	I = 2147483647
	goto I
g:
	a7 = J + p
	a8 = 2147483647
	if uint32(a7) < uint32(a8) {
		goto V
	}
	a9 = a8
W:
	ba = o + a9
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(ba))) = a0
	r = f + 1
	goto h
L:
	a5 = a3
	goto M
V:
	a9 = a7
	goto W
P:
	bj = bh
	goto Q
S:
	bq = bo
	goto T
a:
	b5 = 0
	by = Fn859(m, 2, b5)
	a = m.M
	cf = *(*float64)(unsafe.Add(a, _consts[77]))
	bz = W + by*24 + base.I32_trunc_sat_f64_u(cf)
	*(*int32)(unsafe.Add(a, uint32(bz)+8)) = V
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = l0
	return by
}
func Fn780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, f, g, v, w, x, n, o, y, z, A, B, C, D, p, h int32
	var i, X, q, Y, Z, E, r, aa, F, b, ab, G, j, s, c, ac int32
	var ad, ae, af, ag, ah, ai, d, H, t, aj, ak, I, J, al, am, an int32
	var K, L, N, O, ao, ap, P, k, Q, R, l int32
	var aq, u, e, S, T, U float64
	var V int64
	_, _, _, _ = Y, al, am, ao
	W = m.G0
	f = W - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[79]))
	if l1 < 1 {
		l = g
		goto a
	}
	if l3 < 1 {
		l = g
		goto a
	}
	v = 0
	aq = *(*float64)(unsafe.Add(a, _consts[81]))
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = g
	u = aq
	n = v
	o = v
e:
	y = w + base.I32_trunc_sat_f64_u(u)
	z = 3
	A = y + (o+l0)<<(uint(z)%32)
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = y + (n+l2)<<(uint(z)%32)
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D < B {
		goto f
	}
	p = D
g:
	h = *(*int32)(unsafe.Add(a, uint32(A)+4))
	i = *(*int32)(unsafe.Add(a, uint32(C)+4))
	X = base.B2i32(h < i)
	if h < i {
		goto h
	}
	q = i
i:
	if q < p {
		k = x
		U = u
		goto j
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[79]))
	E = (Z + 1) << 3
	r = *(*int32)(unsafe.Add(a, _consts[80]))
	if E <= r {
		goto k
	}
	if r != 0 {
		goto l
	}
	e = float64(4096)
m:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_s(e)
n:
	b = F
o:
	if b < E {
		b = b << 1
		goto o
	}
	if uint32(b) < 8193 {
		goto p
	}
	ab = Fn1760(m, b, 0)
	a = m.M
	d = ab
b:
	H = 2147483647
	if uint32(d) < uint32(H) {
		goto q
	}
	t = H
r:
	S = *(*float64)(unsafe.Add(a, _consts[81]))
	if base.F64_eq(S, float64(0)) != 0 {
		goto d
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[79]))
	I = ak << 3
	if I == aj {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, J+t, J+base.I32_trunc_sat_f64_u(S), I)
d:
	*(*int64)(unsafe.Add(a, _consts[82])) = 195
	al = 0
	*(*float64)(unsafe.Add(a, _consts[81])) = base.F64_convert_i32_u(t)
	*(*int32)(unsafe.Add(a, _consts[80])) = b
k:
	V = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[79]))
	T = *(*float64)(unsafe.Add(a, _consts[81]))
	K = an<<3 + base.I32_trunc_sat_f64_u(T)
	L = 2147483647
	if uint32(K) < uint32(L) {
		goto s
	}
	N = L
t:
	O = w + N
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(O))) = p
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[79]))
	P = ap + 1
	*(*int32)(unsafe.Add(a, _consts[79])) = P
	k = P
	U = T
j:
	Q = o + X
	if l1 <= Q {
		l = k
		goto a
	}
	R = n + base.B2i32(i <= h)
	if R < l3 {
		x = k
		u = U
		n = R
		o = Q
		goto e
	}
	l = k
a:
	m.G0 = f + 16
	return l - g
f:
	p = B
	goto g
h:
	q = h
	goto i
c:
	aa = Fn1747(m, e)
	a = m.M
	F = aa
	goto n
l:
	e = base.F64_convert_i32_s(r)
	goto m
p:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[61]))))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[3]))))
	s = G * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	ac = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(ac) <= uint32(c) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = c + j
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = 254
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(c)>>4)))) = uint8(af)
	if j == ad {
		d = c
		goto b
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ah+c, ag, j)
	d = c
	goto b
u:
	ai = Fn1760(m, j, 0)
	a = m.M
	d = ai
	goto b
q:
	t = d
	goto r
s:
	N = K
	goto t
}
func Fn798(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j int32
	var k, c float64
	var d, e, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g == 195 {
		h = *(*int32)(unsafe.Add(a, _consts[0]))
		k = *(*float64)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(h+base.I32_trunc_sat_f64_u(k))))
		if i == 6 {
			d = 195
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
			e = 4644055640749113344
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
			l = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
			n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
			*(*int64)(unsafe.Add(a, uint32(b))) = e
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
			j = Fn1850(m, b+16, b)
			a = m.M
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
			if j != 0 {
				c = float64(1)
			} else {
				c = float64(0)
			}
			*(*float64)(unsafe.Add(a, uint32(l0))) = c
		} else {
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
			*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		}
	} else {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	}
	m.G0 = b + 48
	return
}
func Fn815(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, g, r, h, i, j, e, c, s, t, u, d, f, k, l int32
	var n, v, w, x, y int32
	var o, z float64
	var p, A, B, C, D, E, F, G int64
	q = m.G0
	b = q - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 6 {
		goto b
	}
	if g&-129 == 67 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[3]))))
	e = h * 12
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	if uint32(s) <= uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = c + j
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(c)>>4)))) = uint8(i)
	d = c
d:
	f = r + d
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474976841728
	k = d + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	o = base.F64_convert_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn816(m, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w != 0 {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(z) == 0 {
		goto h
	}
g:
	D = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn505(m, b+64, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 96
	return
b:
	Fn1758(m, 42, 31704)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = Fn1760(m, j, i)
	a = m.M
	d = u
	goto d
e:
	n = k
	goto f
a:
	return
}
func Fn820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, f, c, i, j int32
	var d, k, l, n, o, g int64
	var p float64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto b
	}
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(p)
	if d != 7 {
		goto d
	}
	if e == 0 {
		goto b
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f < 6 {
		goto a
	}
	if f&-129 == 67 {
		goto a
	}
	c = base.I32_wrap_i64(d)
	if c&-129 == 67 {
		goto a
	}
	if c < 6 {
		goto a
	}
	if base.B2i32(c == 7)&base.B2i32(e == 0) != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn801(m, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto c
	}
a:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 48
	return
b:
	Fn1758(m, 42, 41320)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
}
func Fn827(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, f, i, e, g, j, k, h, l, r, s, t, u, v, n int32
	var o, w, p, x, y, q, c int32
	d = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(b+l0)+8))
	i = b + l1
	e = int32(*(*uint16)(unsafe.Add(a, uint32(i)+8)))
	g = *(*int32)(unsafe.Add(a, uint32(i)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if -1 < j {
		goto c
	}
	if j == -2 {
		k = l0
		goto b
	}
	if g != f {
		goto d
	}
	k = g
b:
	h = b + k
	l = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if l != 0 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r <= e {
		c = d
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)+12))
	n = b + s
	o = 20
f:
	w = *(*int32)(unsafe.Add(a, uint32(n+o*e)))
	if w == l2 {
		goto g
	}
	p = 0
h:
	return p
a:
	return c
c:
	x = *(*int32)(unsafe.Add(a, _consts[83]))
	if j != x {
		c = d
		goto a
	}
	if f == 0 {
		goto i
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b+f)+4)))
	if y&16 == 0 {
		c = d
		goto a
	}
i:
	if g != 0 {
		goto j
	}
	q = -1
k:
	c = q
	goto a
d:
	if f != 0 {
		c = d
		goto a
	}
	k = g
	goto b
e:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(t) <= uint32(e) {
		c = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[84]))
	v = *(*int32)(unsafe.Add(a, uint32(b+u+l*24)+8))
	n = b + v + 8
	o = 12
	goto f
g:
	p = e + 1
	goto h
j:
	q = e + 1
	goto k
}
func Fn853(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, b, z, g, n, A, o, j, B, p, c, C, q, h, k int32
	var d, D, E, F, G, H, I, J, e, r, l, K, s, t, L, N int32
	var O, P, Q int32
	var R, f, u, S float64
	var i, T, U, v, w int64
	_, _ = x, L
	x = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	R = *(*float64)(unsafe.Add(a, _consts[85]))
	z = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(z)
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	g = b + 48
	n = base.I32_trunc_sat_f64_u(R)
	Fn1842(m, g, n, b+16)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Fn1842(m, g, n, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[86]))
	o = A + 4
	j = *(*int32)(unsafe.Add(a, _consts[87]))
	if o <= j {
		goto d
	}
	if j != 0 {
		goto e
	}
	f = float64(4096)
f:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto b
	}
	p = base.I32_trunc_sat_f64_s(f)
g:
	c = p
h:
	if c < o {
		c = c << 1
		goto h
	}
	if uint32(c) < 8193 {
		goto i
	}
	C = Fn1760(m, c, 0)
	a = m.M
	e = C
a:
	r = 2147483647
	if uint32(e) < uint32(r) {
		goto j
	}
	l = r
k:
	u = *(*float64)(unsafe.Add(a, _consts[88]))
	if base.F64_eq(u, float64(0)) != 0 {
		goto c
	}
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[86]))
	if s == K {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryCopy(m, t+l, t+base.I32_trunc_sat_f64_u(u), s)
c:
	*(*int64)(unsafe.Add(a, _consts[89])) = 195
	L = 0
	*(*float64)(unsafe.Add(a, _consts[88])) = base.F64_convert_i32_u(l)
	*(*int32)(unsafe.Add(a, _consts[87])) = c
d:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(g))) = v
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	S = *(*float64)(unsafe.Add(a, _consts[88]))
	P = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, uint32(O+base.I32_trunc_sat_f64_u(S)+P))) = N
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	Q = *(*int32)(unsafe.Add(a, _consts[86]))
	*(*int32)(unsafe.Add(a, _consts[86])) = Q + 4
	m.G0 = b + 64
	return
b:
	B = Fn1747(m, f)
	a = m.M
	p = B
	goto g
e:
	f = base.F64_convert_i32_s(j)
	goto f
i:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(c+7)>>3))+uint32(_consts[61]))))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	k = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
	D = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
	if uint32(D) <= uint32(d) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = d + h
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = 254
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(d)>>4)))) = uint8(G)
	if h == E {
		e = d
		goto a
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, I+d, H, h)
	e = d
	goto a
l:
	J = Fn1760(m, h, 0)
	a = m.M
	e = J
	goto a
j:
	l = e
	goto k
}
func Fn874(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, j, e, t, f, g, k, c, l, n, d, o, h, p, q, r int32
	var i int32
	var u, b float64
	s = 0
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = j + base.I32_trunc_sat_f64_u(u)
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	g = *(*int32)(unsafe.Add(a, uint32(j+(t-f)+-4)))
	if !(s <= g) {
		return -1
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if -1 < k {
		i = k
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 83 <= c {
		goto d
	}
	d = 1
b:
	o = -1
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if o < h {
		goto e
	}
	if g < f {
		i = o
		goto a
	}
	b = base.F64_floor(base.F64_div(base.F64_convert_i32_s(g-f), base.F64_convert_i32_u(d)))
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto c
	}
	return base.I32_trunc_sat_f64_s(b)
a:
	return i
d:
	if !(85 <= uint32(c)) {
		d = 2
		goto b
	}
	if !(87 <= uint32(c)) {
		d = 4
		goto b
	}
	if c == 90 {
		goto f
	}
	l = 8
g:
	if c == 89 {
		goto h
	}
	n = l
i:
	d = n
	goto b
f:
	l = 4
	goto g
h:
	n = 2
	goto i
e:
	if g < h*d+f {
		goto j
	}
	r = h
k:
	i = r
	goto a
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
	return q
l:
	p = -2147483648
	goto m
n:
	q = 0
	goto o
j:
	r = -1
	goto k
}
func Fn883(m *base.Module, l0 float64) float64 {
	e := m.M
	var d, Q, a, R, s, S, T, U, t, u, C, av, V, W, aw, ax float64
	var ay, f, X, D, o, Y, p, Z, b, aa, v, ab, ac, ad, w, x float64
	var E, az, ae, af, aA, aB, aC, g, ag, F, q, ah, ai, c, y, aj float64
	var ak, j, al, G, H, am, I, k, l, r, an float64
	var ao, h, ap, J, K, i, aq, L, N, n, z int64
	var O, A, ar, B, as, aD, P, at, au int32
	d = base.F64_abs(l0)
	ao = base.I64_reinterpret_f64(l0)
	O = base.I32_wrap_i64(int64(uint64(ao)>>52)) & 2047
	if uint32(O) < 1049 {
		goto k
	}
	h = base.I64_reinterpret_f64(d)
	if 854320534781951 < uint64(h+-4606619468846596096) {
		goto l
	}
	if h != 4607182418800017408 {
		goto m
	}
	o = float64(0)
b:
	r = base.F64_add(o, float64(0.6931471805599453))
d:
	if ao < 0 {
		goto n
	}
	an = r
o:
	return an
k:
	if uint32(O) < 1024 {
		goto p
	}
	Y = float64(1)
	p = base.F64_add(base.F64_add(d, d), base.F64_div(Y, base.F64_add(d, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), Y)))))
	i = base.I64_reinterpret_f64(p)
	if 854320534781951 < uint64(i+-4606619468846596096) {
		goto q
	}
	if i != 4607182418800017408 {
		goto r
	}
	q = float64(0)
c:
	r = q
	goto d
g:
	K = J + -4604367669032910848
	A = base.I32_wrap_i64(int64(uint64(K)>>45)) & 127 << 4
	av = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[90])))
	ar = 20
	V = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(K)>>52)) << (uint(ar) % 32) >> (uint(ar) % 32))
	W = base.F64_add(av, base.F64_mul(V, float64(0.6931471805598903)))
	aw = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[91])))
	ax = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[92])))
	ay = *(*float64)(unsafe.Add(e, uint32(A)+uint32(_consts[93])))
	f = base.F64_mul(aw, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(J-K&-4503599627370496), ax), ay))
	X = base.F64_add(W, f)
	D = base.F64_mul(f, f)
	o = base.F64_add(X, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(V, float64(5.497923018708371e-14)), base.F64_add(f, base.F64_sub(W, X))), base.F64_mul(D, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(f, D), base.F64_add(base.F64_add(base.F64_mul(f, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(D, base.F64_add(base.F64_mul(f, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto b
e:
	o = C
	goto b
m:
	a = base.F64_add(d, float64(-1))
	R = base.F64_mul(a, float64(1.34217728e+08))
	s = base.F64_sub(base.F64_add(a, R), R)
	S = float64(-0.5)
	T = base.F64_mul(base.F64_mul(s, s), S)
	U = base.F64_add(a, T)
	t = base.F64_mul(a, a)
	u = base.F64_mul(a, t)
	C = base.F64_add(U, base.F64_add(base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(t, float64(0.19999999999320328))), base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(t, float64(-0.12499997863982555))), base.F64_mul(u, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(t, float64(0.09181994006195467))), base.F64_mul(u, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(T, base.F64_sub(a, U)), base.F64_mul(base.F64_add(a, s), base.F64_mul(base.F64_sub(a, s), S)))))
	goto e
l:
	if 9232379236109516800 <= uint64(h+-9218868437227405312) {
		J = h
		goto g
	}
	if base.F64_ne(d, float64(0)) == 0 {
		o = math.Float64frombits(uint64(0xfff0000000000000))
		goto b
	}
	if h == 9218868437227405312 {
		o = d
		goto b
	}
	Q = math.Float64frombits(uint64(0x7ff8000000000000))
	if h < 0 {
		C = Q
		goto e
	}
	ap = 9218868437227405312
	if h&ap == ap {
		C = Q
		goto e
	}
	J = base.I64_reinterpret_f64(base.F64_mul(d, float64(4.503599627370496e+15))) + -234187180623265792
	goto g
p:
	if uint32(O) < 997 {
		r = d
		goto d
	}
	ah = base.F64_mul(l0, l0)
	ai = float64(1)
	c = base.F64_add(d, base.F64_div(ah, base.F64_add(base.F64_sqrt(base.F64_add(ah, ai)), ai)))
	aD = m.G0
	P = aD - 16
	m.G0 = P
	n = base.I64_reinterpret_f64(c)
	if 4601133429810003968 <= n {
		goto s
	}
	if n != -4616189618054758400 {
		goto t
	}
	l = base.F64_div(c, float64(0))
a:
	m.G0 = P + 16
	r = l
	goto d
h:
	N = L + -4604367669032910848
	B = base.I32_wrap_i64(int64(uint64(N)>>45)) & 127 << 4
	az = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[90])))
	as = 20
	ae = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(N)>>52)) << (uint(as) % 32) >> (uint(as) % 32))
	af = base.F64_add(az, base.F64_mul(ae, float64(0.6931471805598903)))
	aA = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[91])))
	aB = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[92])))
	aC = *(*float64)(unsafe.Add(e, uint32(B)+uint32(_consts[93])))
	g = base.F64_mul(aA, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(L-N&-4503599627370496), aB), aC))
	ag = base.F64_add(af, g)
	F = base.F64_mul(g, g)
	q = base.F64_add(ag, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(ae, float64(5.497923018708371e-14)), base.F64_add(g, base.F64_sub(af, ag))), base.F64_mul(F, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(g, F), base.F64_add(base.F64_add(base.F64_mul(g, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(F, base.F64_add(base.F64_mul(g, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
	goto c
f:
	q = E
	goto c
r:
	b = base.F64_add(p, float64(-1))
	aa = base.F64_mul(b, float64(1.34217728e+08))
	v = base.F64_sub(base.F64_add(b, aa), aa)
	ab = float64(-0.5)
	ac = base.F64_mul(base.F64_mul(v, v), ab)
	ad = base.F64_add(b, ac)
	w = base.F64_mul(b, b)
	x = base.F64_mul(b, w)
	E = base.F64_add(ad, base.F64_add(base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(w, float64(0.19999999999320328))), base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(w, float64(-0.12499997863982555))), base.F64_mul(x, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(b, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(w, float64(0.09181994006195467))), base.F64_mul(x, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(ac, base.F64_sub(b, ad)), base.F64_mul(base.F64_add(b, v), base.F64_mul(base.F64_sub(b, v), ab)))))
	goto f
q:
	if 9232379236109516800 <= uint64(i+-9218868437227405312) {
		L = i
		goto h
	}
	if base.F64_ne(p, float64(0)) == 0 {
		q = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	if i == 9218868437227405312 {
		q = p
		goto c
	}
	Z = math.Float64frombits(uint64(0x7ff8000000000000))
	if i < 0 {
		E = Z
		goto f
	}
	aq = 9218868437227405312
	if i&aq == aq {
		E = Z
		goto f
	}
	L = base.I64_reinterpret_f64(base.F64_mul(p, float64(4.503599627370496e+15))) + -234187180623265792
	goto h
i:
	H = base.F64_div(j, base.F64_add(j, float64(2)))
	am = base.F64_mul(j, base.F64_mul(j, float64(0.5)))
	I = base.F64_mul(H, H)
	k = base.F64_mul(I, I)
	l = base.F64_add(base.F64_mul(G, float64(0.6931471803691238)), base.F64_add(j, base.F64_sub(base.F64_add(base.F64_add(al, base.F64_mul(G, float64(1.9082149292705877e-10))), base.F64_mul(H, base.F64_add(am, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(I, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, base.F64_add(base.F64_mul(k, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), am)))
	goto a
j:
	y = base.F64_add(c, float64(1))
	z = base.I64_reinterpret_f64(y)
	au = base.I32_wrap_i64(int64(uint64(z)>>32)) + 614242
	if 4847738649376194560 <= uint64(z) {
		ak = float64(0)
		goto u
	}
	if 4613551468752928767 < uint64(z) {
		goto v
	}
	aj = base.F64_sub(c, base.F64_add(y, float64(-1)))
w:
	ak = base.F64_div(aj, y)
u:
	j = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(au&1048575+1072079006)<<32|z&4294967295), float64(-1))
	al = ak
	G = base.F64_convert_i32_s(int32(uint32(au)>>20) + -1023)
	goto i
t:
	if uint64(n) < 13830554455654793216 {
		goto x
	}
	l = base.F64_div(base.F64_sub(c, c), float64(0))
	goto a
s:
	if 9218868437227405311 < uint64(n) {
		l = c
		goto a
	}
	goto j
x:
	at = base.I32_wrap_i64(int64(uint64(n) >> 32))
	if 2034237439 < uint32(at<<1) {
		goto y
	}
	if at&2146435072 != 0 {
		l = c
		goto a
	}
	*(*float32)(unsafe.Add(e, uint32(P)+12)) = base.F32_demote_f64(c)
	l = c
	goto a
y:
	if 13822319959671308288 <= uint64(n) {
		goto j
	}
	j = c
	al = float64(0)
	G = float64(0)
	goto i
v:
	aj = base.F64_add(base.F64_sub(c, y), float64(1))
	goto w
n:
	an = base.F64_neg(r)
	goto o
}
func Fn888(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, c, e, f, r, s, t, d, u, v int32
	var g, j, k, l, h, w float64
	var x, y, i, n, z, A, B, o int64
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	c = q + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	g = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto d
	}
	j = float64(0)
	if base.F64_gt(g, j)|base.F64_lt(g, j) != 1 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 80
	return
a:
	u = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4607182418800017408
	w = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = w
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn530(m, b+48, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto e
	}
	goto c
d:
	if e&255 == 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	f = b + 32
	i = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if i != 1 {
		goto f
	}
	k = *(*float64)(unsafe.Add(a, uint32(f)))
	l = float64(0)
	d = base.F64_gt(k, l) | base.F64_lt(k, l)
b:
	if d != 0 {
		goto c
	}
	goto a
f:
	h = *(*float64)(unsafe.Add(a, uint32(f)))
	if i&-129 == 67 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[0]))
		t = *(*int32)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(h))))
		d = base.B2i32(t != r)
		goto b
	}
	if i == 4 {
		d = base.F64_ne(h, float64(0))
		goto b
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(h) != 0)
	goto b
e:
	return
}
func Fn893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d int32
	var e, f, n, o int64
	var g, c, h, i, j float64
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	f = e & 4294967295
	if f == 1 {
		goto b
	}
	g = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	if f != 1 {
		goto d
	}
	if e == 1 {
		d = l1
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn489(m, b+16, b)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto f
	}
	d = b + 16
e:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.F64_gt(c, float64(0)) == 0 {
		goto a
	}
	if base.F64_le(c, float64(2.147483647e+09)) == 0 {
		goto a
	}
	if base.F64_eq(c, base.F64_trunc(c)) != 0 {
		j = float64(1)
		goto g
	}
a:
	h = float64(0)
	if base.F64_eq(base.F64_sub(c, base.F64_trunc(c)), h) != 0 {
		goto h
	}
	i = h
i:
	j = i
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = j
d:
	m.G0 = b + 32
	return
b:
	g = float64(1)
	goto c
f:
	return
h:
	i = float64(1)
	goto i
}
func Fn901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var i, j, e float64
	var c, k, l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 2 {
		goto b
	}
	if d != 34 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto e
	}
	e = float64(2616)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
c:
	Fn1758(m, 42, 32648)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
e:
	e = float64(2608)
	goto f
g:
	return
}
func Fn902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h int32
	var i, j, e float64
	var c, k, l int64
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 2 {
		goto b
	}
	if d != 34 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(i))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = l
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	j = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto e
	}
	e = float64(0)
f:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
c:
	Fn1758(m, 42, 37472)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
e:
	e = float64(1)
	goto f
g:
	return
}
func Fn917(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, j, v, w, k, l, p, q, h, e, i int32
	var x, y, z, A, B, C, D, E, F, G, r, n int64
	var d, f, H, I, J, g, K, o, c float64
	s = m.G0
	b = s - 48
	m.G0 = b
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if x == 1 {
		j = l1
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	j = b + 32
b:
	d = *(*float64)(unsafe.Add(a, uint32(j)))
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if C == 1 {
		k = l2
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v != 1 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	k = b + 32
c:
	f = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	if base.F64_eq(f, f)&base.F64_eq(d, d) != 0 {
		goto g
	}
	c = base.F64_add(d, f)
a:
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 48
	return
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	Fn477(m, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		j = b + 32
		goto b
	}
h:
	return
f:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn477(m, b+32, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto h
	}
	k = b + 32
	goto c
g:
	r = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(int64(uint64(r) >> 32))
	p = base.I32_wrap_i64(r)
	if l+-1072693248|p == 0 {
		H = Fn379(m, d)
		a = m.M
		c = H
		goto a
	}
	q = int32(uint32(l)>>30) & 2
	n = base.I64_reinterpret_f64(d)
	h = q | base.I32_wrap_i64(int64(uint64(n)>>63))
	e = base.I32_wrap_i64(int64(uint64(n)>>32)) & 2147483647
	if e|base.I32_wrap_i64(n) != 0 {
		goto i
	}
	switch h {
	default:
		o = d
	case 2:
		goto j
	case 3:
		goto k
	}
d:
	c = o
	goto a
i:
	i = l & 2147483647
	if i|p != 0 {
		goto l
	}
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
k:
	c = float64(-3.141592653589793)
	goto a
j:
	c = float64(3.141592653589793)
	goto a
l:
	if i != 2146435072 {
		goto m
	}
	if e == 2146435072 {
		I = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[94])))
		c = I
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(h<<3)+uint32(_consts[95])))
	o = K
	goto d
m:
	if e == 2146435072 {
		goto n
	}
	if uint32(e) <= uint32(i+67108864) {
		goto o
	}
n:
	c = base.F64_copysign(float64(1.5707963267948966), d)
	goto a
o:
	if q == 0 {
		goto p
	}
	if uint32(e+67108864) < uint32(i) {
		g = float64(0)
		goto q
	}
p:
	J = Fn379(m, base.F64_abs(base.F64_div(d, f)))
	a = m.M
	g = J
q:
	switch h {
	default:
		o = g
		goto d
	case 1:
		goto r
	case 2:
		goto s
	case 3:
	}
	c = base.F64_add(base.F64_add(g, float64(-1.2246467991473532e-16)), float64(-3.141592653589793))
	goto a
s:
	c = base.F64_sub(float64(3.141592653589793), base.F64_add(g, float64(-1.2246467991473532e-16)))
	goto a
r:
	c = base.F64_neg(g)
	goto a
}
func Fn925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, d int32
	var j, k, l, n, o int64
	var c, e, f float64
	g = m.G0
	b = g - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j == 1 {
		d = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = b + 16
a:
	c = *(*float64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = float64(0)
	if base.F64_gt(c, e)|base.F64_lt(c, e) != 0 {
		goto c
	}
	f = c
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn477(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		d = b + 16
		goto a
	}
	return
c:
	f = base.F64_copysign(float64(1), c)
	goto d
}
func Fn929(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l int32
	var c, n, o, p, q int64
	var d, r, s, e, f, g, h, i float64
	j = m.G0
	b = j - 64
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(c) != 1 {
		i = float64(0)
		goto a
	}
	if c != 1 {
		goto b
	}
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = d
	f = d
c:
	g = base.F64_sub(f, e)
	if base.F64_eq(g, g) != 0 {
		goto d
	}
	h = float64(0)
e:
	i = h
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 64
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	Fn489(m, b+48, b+16)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+48))
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn489(m, b+32, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		s = *(*float64)(unsafe.Add(a, uint32(b)+32))
		e = s
		f = r
		goto c
	}
f:
	return
d:
	h = float64(1)
	goto e
}
func Fn930(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto a
	}
	if c != 7 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto a
	}
c:
	if base.I32_wrap_i64(c) != 33 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn847(m, b+32, b, 1)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
e:
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n))
	m.G0 = b + 48
	return
a:
	Fn1758(m, 42, 5680)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn814(m, b+32, b+16, 1)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var u, v, w, x, y, k, V, W, z int64
	var X, A, Y, l, B, C, Z, aa, ab, D, E, ac, F, G, ad, ae int32
	var af, ag, ah, ai, n, aj, ak, al, o, am, an, H, ao, ap, aq, ar int32
	var c, I, as, at, au, i, f, J, d, K, g, L, e, p, j, h int32
	var av, N, aw, ax, ay, q, r, s, O, t, az, P, Q, aA, R, S int32
	var T, U, aB, aC int32
	_, _, _ = ar, as, aB
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto g
	}
	w = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(w) {
		goto h
	}
	x = w
i:
	k = x
c:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int64)(unsafe.Add(a, uint32(aa+l1)+16)) = k
	if l1 == Z {
		goto a
	}
	ab = 0
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	if D == ab {
		goto a
	}
	E = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(D) {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	F = int32(uint32(l1) >> 5)
	G = ac + F&134217472 + F&224
	V = *(*int64)(unsafe.Add(a, uint32(G)))
	W = *(*int64)(unsafe.Add(a, uint32(G)+16))
	if V&(int64(1)<<(uint(base.I64_extend_i32_u(E))%64))&(W^-1) == 0 {
		goto k
	}
j:
	ad = *(*int32)(unsafe.Add(a, _consts[9]))
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(l1)>>9)))) = uint8(ae)
k:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+E))))
	switch ag + -246 {
	case 0, 2:
		goto a
	default:
	}
	ah = 248
	ai = *(*int32)(unsafe.Add(a, _consts[96]))
	n = int32(uint32(l1) >> 13)
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+n))))
	switch aj + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	if l1 == 0 {
		goto n
	}
	ar = 0
	c = *(*int32)(unsafe.Add(a, _consts[97]))
	I = *(*int32)(unsafe.Add(a, _consts[98]))
	if c == I {
		goto o
	}
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[99]))
	au = *(*int32)(unsafe.Add(a, _consts[100]))
	R = c
	S = I
	T = at
	U = au
p:
	*(*int32)(unsafe.Add(a, uint32(U+(S+-1)&(R+T)<<2))) = l1
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[97]))
	*(*int32)(unsafe.Add(a, _consts[97])) = aC + 1
n:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto c
g:
	if base.F64_ge(b, float64(0)) == 0 {
		goto q
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto b
	}
q:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	C = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
r:
	k = base.I64_extend_i32_u(C) | -2212217395085312
	goto c
h:
	x = 9221120237041090560
	goto i
d:
	X = 0
	A = Fn1738(m, X, 4)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	l = A + Y
	y = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l))) = base.F64_lt(b, float64(0))
	if uint64(y) < 4294967296 {
		goto s
	}
	B = 2
t:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = B
	C = A
	goto r
s:
	B = 1
	goto t
e:
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l1)>>4)))) = uint8(ah)
	goto a
m:
	if l1&8191 != 0 {
		goto a
	}
	goto e
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[101]))
	o = al + n*12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if am&8 == ak {
		H = n
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	H = an
u:
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ap = base.I32_rem_u_s(l1-H<<13, ao)
	if ap == 0 {
		goto e
	}
	goto a
v:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if c != 0 {
		goto w
	}
	i = 64
x:
	f = Fn383(m, i<<2)
	a = m.M
	if f == 0 {
		goto v
	}
	J = 0
	d = *(*int32)(unsafe.Add(a, _consts[100]))
	if c == J {
		goto f
	}
	K = c & 3
	g = c + -1
	L = *(*int32)(unsafe.Add(a, _consts[99]))
	if uint32(c) < 4 {
		r = J
		goto y
	}
	e = f
	p = 0
z:
	j = L + p
	h = 2
	av = *(*int32)(unsafe.Add(a, uint32(d+j&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e))) = av
	N = 4
	aw = *(*int32)(unsafe.Add(a, uint32(d+(j+1)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+N))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(d+(j+h)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+8))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(d+(j+3)&g<<(uint(h)%32))))
	*(*int32)(unsafe.Add(a, uint32(e+12))) = ay
	q = p + N
	if c&-4 != q {
		e = e + 16
		p = q
		goto z
	}
	if K == 0 {
		goto f
	}
	r = q
y:
	s = r + L
	O = K
	t = f + r<<2
A:
	az = *(*int32)(unsafe.Add(a, uint32(d+s&g<<2)))
	*(*int32)(unsafe.Add(a, uint32(t))) = az
	P = O + -1
	if P != 0 {
		s = s + 1
		O = P
		t = t + 4
		goto A
	}
f:
	Fn385(m, d)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[98])) = i
	*(*int32)(unsafe.Add(a, _consts[100])) = f
	*(*int32)(unsafe.Add(a, _consts[99])) = Q
	aA = *(*int32)(unsafe.Add(a, _consts[97]))
	R = aA
	S = i
	T = Q
	U = f
	goto p
w:
	i = c << 1
	goto x
}
func Fn945(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, c, s, t, u, v, w, x, y, h, z, e, i, j int32
	var d, A, B, f, C, k, l, n, o, g, p int64
	var D, b, q float64
	_, _ = s, v
	r = m.G0
	c = r - 16
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, _consts[102]))
	if 18444492273895866367 < uint64(d) {
		goto e
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	A = *(*int64)(unsafe.Add(a, uint32(t+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[102])) = A
	Fn728(m, c, l1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	q = base.F64_reinterpret_i64(d)
f:
	n = base.I64_reinterpret_f64(q)
	if 18444492273895866367 < uint64(n) {
		goto g
	}
	o = n
h:
	g = o
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, _consts[102])) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	m.G0 = c + 16
	return
e:
	if d&4398046511104 == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	B = *(*int64)(unsafe.Add(a, uint32(c)+8))
	D = *(*float64)(unsafe.Add(a, uint32(c)))
	b = D
	f = B
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int64)(unsafe.Add(a, uint32(w+l1)+40))
	*(*int64)(unsafe.Add(a, _consts[102])) = C
	Fn728(m, c, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	k = f + -1
	if 3 < uint64(k) {
		goto a
	}
	switch base.I32_wrap_i64(k) {
	default:
		q = b
		goto f
	case 1, 2:
		goto a
	case 3:
		goto k
	}
b:
	return
i:
	b = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	f = int64(uint64(d)>>43) & 255
	goto j
a:
	g = f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto c
k:
	if base.F64_ge(b, float64(0)) == 0 {
		goto l
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
l:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	j = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
m:
	g = base.I64_extend_i32_u(j) | -2212217395085312
	goto c
d:
	y = 0
	h = Fn1738(m, y, 4)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	e = h + z
	l = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(b, float64(0))
	if uint64(l) < 4294967296 {
		goto n
	}
	i = 2
o:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = i
	j = h
	goto m
n:
	i = 1
	goto o
g:
	o = 9221120237041090560
	goto h
}
func Fn947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var n, b, c, f, g, h, i, e, d, j, k, l int32
	var o float64
	_ = n
	if l4 <= l0 {
		l = l4
	} else {
		n = 0
		b = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*float64)(unsafe.Add(a, _consts[103]))
		c = base.I32_trunc_sat_f64_u(o) + l4<<3 + -8
		f = l4
		for {
			g = 2147483647
			if uint32(c) < uint32(g) {
				h = c
			} else {
				h = g
			}
			i = b + h
			e = *(*int32)(unsafe.Add(a, uint32(i)+4))
			d = *(*int32)(unsafe.Add(a, uint32(i)))
			if 65535 < d {
				j = d << 2
				if 131071 < uint32(d) {
					*(*int32)(unsafe.Add(a, uint32(b+l3+j)+uint32(_consts[104]))) = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(b+l2+j)+uint32(_consts[105]))) = e
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(b+l1+d<<2))) = e
			}
			k = f + -1
			if l0 < k {
				c = c + -8
				f = k
				continue
			}
			break
			break
		}
		l = l0
	}
	return l
}
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h, i, j, k, c, l, n, o, p, q, r int64
	d = m.G0
	b = d - 112
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if e == 72 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn878(m, b+96, b+64)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l3))) = k
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 112
		return
	}
b:
	return
}
func Fn981(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var d, c, e, a, b, f, g, h, i float64
	var j int64
	if l2&2147483648 != 0 {
		j = l1 + 4602678819172646912
		c = base.F64_reinterpret_i64(j)
		e = base.F64_mul(c, l0)
		a = base.F64_add(e, c)
		if base.F64_lt(base.F64_abs(a), float64(1)) == 0 {
			i = a
		} else {
			if base.F64_lt(a, float64(0)) != 0 {
				b = float64(-1)
			} else {
				b = float64(1)
			}
			f = base.F64_add(a, b)
			g = base.F64_sub(base.F64_add(f, base.F64_add(base.F64_add(e, base.F64_sub(c, a)), base.F64_add(a, base.F64_sub(b, f)))), b)
			if base.F64_eq(g, float64(0)) != 0 {
				h = base.F64_reinterpret_i64(j & int64(-9223372036854775807-1))
			} else {
				h = g
			}
			i = h
		}
		return base.F64_mul(i, float64(2.2250738585072014e-308))
	}
	d = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(d, l0), d), float64(5.486124068793689e+303))
}
func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e == 11 {
		goto a
	}
	Fn1758(m, 42, 33768)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	Fn843(m, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = n
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = 2
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[107]))) = 4504424261091328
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
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	m.G0 = b + 112
	return
d:
	Fn1758(m, 42, 33344)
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
	Fn878(m, b+96, b+64)
	a = m.M
	r = m.ExcPending
	if r == 0 {
		goto f
	}
b:
	return
}
func Fn1006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, d, f, g int32
	var c, h, i, j, k, l, n int64
	e = m.G0
	b = e - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 6 {
		goto a
	}
	if d == 33 {
		goto a
	}
	Fn1758(m, 42, 40616)
	a = m.M
	f = m.ExcPending
	if f != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	l = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1703(m, l0, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g == 0 {
		m.G0 = b + 80
		return
	}
b:
	return
}
func Fn1012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, h, i, z, j, k, A, B, l, d, e, c, n, C, D int32
	var o, E, p, F, q, r, s, G, H, t, u, f, v, w, I, g int32
	var J, K, L int32
	var N, O, P, x int64
	_, _, _, _ = z, B, C, K
	y = m.G0
	b = y - 48
	m.G0 = b
	h = -1
	i = 0
e:
	if h == 1 {
		s = i
		goto a
	}
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[108]))
	k = j + 1
	*(*int32)(unsafe.Add(a, _consts[108])) = k
	A = *(*int32)(unsafe.Add(a, _consts[109]))
	if j < A {
		p = k
		goto b
	}
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[108]))
	d = *(*int32)(unsafe.Add(a, _consts[109]))
	if l <= d {
		n = d
		goto f
	}
	e = d
g:
	if e != 0 {
		goto h
	}
	c = 8
i:
	if c < l {
		e = c
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[109])) = c
	n = c
f:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	o = Fn386(m, D, n*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[110])) = o
	if o != 0 {
		goto j
	}
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[108]))
	*(*int32)(unsafe.Add(a, _consts[108])) = L + -1
	m.G0 = b + 48
	return
c:
	goto k
l:
	H = int32(m.ExcTag)
	P = int64(m.ExcVals[0])
	m.ExcPending = 0
	if H == 0 {
		goto m
	}
	m.ExcPending = 1
n:
	return
a:
	if s != 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	Fn839(m, b+32, b+8)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto l
	}
	goto c
b:
	F = *(*int32)(unsafe.Add(a, _consts[110]))
	q = F + p*164 + -164
	r = b + 28
	if r == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = 0
	goto a
j:
	E = *(*int32)(unsafe.Add(a, _consts[108]))
	p = E
	goto b
h:
	c = e << 1
	goto i
o:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	t = int32(P)
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(t+4)))
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	v = b + 28
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if w == 0 {
		goto d
	}
	if v == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if I == v {
		goto p
	}
	g = 0
q:
	if g != 0 {
		goto r
	}
	Fn22(m, f, u)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto n
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	h = g
	i = u
	goto e
d:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	g = w
	goto q
}
func Fn1021(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, c int32
	var n, o, p, q, r int64
	var f, d, g, e, h, i float64
	j = m.G0
	b = j - 32
	m.G0 = b
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n == 1 {
		c = l1
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 1 {
		goto b
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	c = b + 16
a:
	f = *(*float64)(unsafe.Add(a, uint32(c)))
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		i = float64(32)
		goto c
	}
	d = base.F64_trunc(f)
	g = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), g)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto d
	}
	h = e
e:
	i = base.F64_convert_i32_u(base.I32_clz(base.I32_trunc_sat_f64_u(h)))
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 32
	return
b:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	Fn477(m, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		c = b + 16
		goto a
	}
	return
d:
	h = base.F64_add(e, g)
	goto e
}
func Fn1023(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, f, i, j, k, l, n, e, o, p, q int32
	var v, w, x, y, z, g, h int64
	var c, d, r float64
	s = m.G0
	b = s - 32
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v == 1 {
		f = l1
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 1 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	f = b + 16
b:
	c = *(*float64)(unsafe.Add(a, uint32(f)))
	g = base.I64_reinterpret_f64(c) & 9223372036854775807
	if base.B2i32(g != 0)&base.B2i32(g != 9218868437227405312)&base.B2i32(g < 9218868437227405313) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
c:
	m.G0 = b + 32
	return
d:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn477(m, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		f = b + 16
		goto b
	}
	return
e:
	d = base.F64_abs(c)
	if base.F64_ge(d, float64(65520)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(math.Float64frombits(uint64(0x7ff0000000000000)), c)
		goto c
	}
	i = b + 16
	if base.F64_eq(d, d) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	o = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = -13
	if p < o {
		goto h
	}
	q = p
i:
	r = Fn357(m, float64(1), q+-11)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(base.F64_mul(r, base.F64_nearest(base.F64_div(d, r))), c)
	goto c
f:
	j = 0
	h = base.I64_reinterpret_f64(d)
	k = base.I32_wrap_i64(int64(uint64(h) >> 52))
	l = 2047
	n = k & l
	if n == l {
		e = j
		goto a
	}
	if n != 0 {
		goto j
	}
	if h&4503599627370495 == 0 {
		e = j
		goto a
	}
	e = -1022 - base.I32_wrap_i64(base.I64_clz(h<<12))
a:
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	goto g
j:
	e = k&2047 + -1022
	goto a
h:
	q = o
	goto i
}
func Fn1024(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn477(m, b+32, b+16)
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
	Fn477(m, b+32, b)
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
func Fn1028(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, d, l, n, e int32
	var o, p, q, r, s, t, u, v, w, x int64
	var f, h, c, y, g float64
	i = m.G0
	b = i - 48
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o == 1 {
		d = l1
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto d
	}
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	d = b + 32
a:
	f = *(*float64)(unsafe.Add(a, uint32(d)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t == 1 {
		e = l2
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l != 1 {
		goto e
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	e = b + 32
b:
	h = math.Float64frombits(uint64(0x7ff8000000000000))
	c = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.F64_ne(c, c) != 0 {
		g = h
		goto c
	}
	if base.F64_ne(f, float64(1))&base.F64_ne(f, float64(-1)) != 0 {
		goto f
	}
	if base.F64_eq(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		g = h
		goto c
	}
f:
	y = Fn979(m, f, c)
	a = m.M
	g = y
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 48
	return
d:
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	Fn477(m, b+32, b+16)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		d = b + 32
		goto a
	}
g:
	return
e:
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn477(m, b+32, b)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto g
	}
	e = b + 32
	goto b
}
func Fn1030(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, c int32
	var j, k, l, n, o int64
	var d, e, f float64
	g = m.G0
	b = g - 32
	m.G0 = b
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j == 1 {
		c = l1
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != 1 {
		goto b
	}
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	c = b + 16
a:
	d = *(*float64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	e = base.F64_floor(d)
	if base.F64_ge(base.F64_sub(d, e), float64(0.5)) != 0 {
		goto c
	}
	f = e
d:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_copysign(f, d)
	m.G0 = b + 32
	return
b:
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn477(m, b+16, b)
	a = m.M
	i = m.ExcPending
	if i == 0 {
		c = b + 16
		goto a
	}
	return
c:
	f = base.F64_add(e, float64(1))
	goto d
}
func Fn1033(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, d, f, g int32
	var h, i float64
	var c, j, k int64
	e = m.G0
	b = e - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 1 {
		goto b
	}
	if d != 35 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(h))))
	if 18444492273895866367 < uint64(c) {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = k
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 16
	return
c:
	Fn1758(m, 42, 40064)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
e:
	return
}
func Fn1034(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k int64
	var l, n float64
	d = m.G0
	b = d - 48
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if c == 0 {
		goto a
	}
	if c != 7 {
		goto c
	}
	l = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto a
	}
c:
	if base.I32_wrap_i64(c) != 33 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	Fn847(m, b+32, b, 0)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		goto b
	}
e:
	n = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(n))
	m.G0 = b + 48
	return
a:
	Fn1758(m, 42, 5760)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	Fn814(m, b+32, b+16, 5)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto e
	}
b:
	return
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l int32
	var c, d, e, n, o, p, q, f, g, r, s, t, u, v, w, x int64
	var y, z int64
	h = m.G0
	b = h - 144
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	d = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = d
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn795(m, b+128, b+80, b+64)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = q
	f = 4674136079861809152
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn795(m, b+128, b+48, b+32)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l2))) = u
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k == 5 {
		goto b
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if v != 5 {
		goto c
	}
b:
	Fn1758(m, 42, 56320)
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
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1860(m, l0, b+16, b)
	a = m.M
	m.G0 = b + 144
	return
}
func Fn1042(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, d int32
	var e float64
	var c, f, i, j int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = h + l1
	e = *(*float64)(unsafe.Add(a, uint32(d)+8))
	c = int64(*(*uint8)(unsafe.Add(a, uint32(d)+17)))
	if c != 58 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*float64)(unsafe.Add(a, uint32(l0))) = e
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*float64)(unsafe.Add(a, uint32(b)+16)) = e
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		f = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
		*(*int64)(unsafe.Add(a, uint32(b))) = f
		Fn1847(m, b+32, b)
		a = m.M
		i = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0))) = j
	}
	m.G0 = b + 48
	return
}
func Fn1044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, j, t, J, ak, u, K, L, N, al, b, g, am, an, ao, v int32
	var ap, k, w, c, aq, ar, as, at, au, x, av, aw, ax, ay, O, l int32
	var y, d, az, aA, aB, aC, aD, e, h, aE, aF, aG, z, aH, n, A int32
	var f, aI, aJ, aK, aL, aM, B, aN, aO, aP, aQ, i, P, o, p, Q int32
	var R, C int32
	var aR, aS, S, D, aT, aU, T, U, E, V, F, W, X, q, Y, Z int64
	var aa, aV, aW, aX, ab, G, aY, aZ, ac, ad, H, ae, I, af, ag, r int64
	var ah, ai, aj, a0 int64
	_, _, _, _, _, _ = an, av, ay, aF, aN, aQ
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	j = s + l0
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	J = t + l1
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if J <= ak {
		C = l0
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	K = J << 1
	L = K << (uint(u) % 32)
	N = int32(int64(L) + int64(int32(12)))
	if uint32(N) < 8193 {
		goto g
	}
	al = m.G0
	b = al - 32
	m.G0 = b
	g = N
e:
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	if am != 0 {
		goto h
	}
	Fn1762(m)
	a = m.M
	goto e
b:
	return C
a:
	P = 2147483647
	if uint32(i) < uint32(P) {
		goto i
	}
	o = P
j:
	p = s + o
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(p))) = t
	Q = t << (uint(u&31) % 32)
	if Q == 0 {
		C = o
		goto b
	}
	R = 12
	base.MemoryCopy(m, p+R, j+R, Q)
	C = o
	goto b
g:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(L)+int64(int32(19))))>>3))+uint32(_consts[61]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[3]))))
	y = O * 12
	d = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	az = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(az) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = d + l
	aA = 0
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = 254
	*(*uint8)(unsafe.Add(a, uint32(aB+int32(uint32(d)>>4)))) = uint8(aC)
	if l == aA {
		i = d
		goto a
	}
	base.MemoryFill(m, s+d, int32(0), l)
	i = d
	goto a
l:
	i = x
	goto a
m:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aV = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aV) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = Fn1732(m, ax, 33561946, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = c + k
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = -2
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(c)>>4)))) = uint8(as)
	if k == 0 {
		x = c
		goto c
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, au+c, at, k)
	x = c
	goto c
h:
	an = 0
	aR = *(*int64)(unsafe.Add(a, _consts[64]))
	aS = *(*int64)(unsafe.Add(a, _consts[65]))
	S = aR + aS
	D = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aT = *(*int64)(unsafe.Add(a, _consts[67]))
	if aT < 51 {
		F = D
		goto o
	}
	aU = *(*int64)(unsafe.Add(a, _consts[68]))
	T = aU << 1
	U = 134217728
	if T < U {
		goto p
	}
	E = U
q:
	if D < E {
		goto r
	}
	V = D
s:
	F = V
o:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(X) < uint64(W) {
		goto t
	}
	q = 0
u:
	Y = 1048576
	if uint64(Y) < uint64(q) {
		goto v
	}
	Z = Y
w:
	if uint64(q) < uint64(F) {
		goto x
	}
	aa = F
y:
	if S < aa {
		goto z
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, S)
	a = m.M
z:
	if uint32(g) < 8193 {
		goto A
	}
	ao = Fn1782(m, g, 0)
	a = m.M
	x = ao
	goto c
p:
	E = T
	goto q
r:
	V = E
	goto s
t:
	q = int64(uint64(W-X) >> 2)
	goto u
v:
	Z = q
	goto w
x:
	aa = Z
	goto y
A:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[61]))))
	ap = Fn1780(m, v)
	a = m.M
	if ap == 0 {
		goto m
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	w = v * 12
	c = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
	if uint32(aq) <= uint32(c) {
		g = k
		goto e
	}
	goto n
k:
	aD = m.G0
	e = aD - 32
	m.G0 = e
	h = l
f:
	aE = *(*int32)(unsafe.Add(a, _consts[8]))
	if aE != 0 {
		goto B
	}
	Fn1762(m)
	a = m.M
	goto f
C:
	i = B
	goto a
D:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aO
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	a0 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(a0) >> 20)
	aP = *(*int32)(unsafe.Add(a, _consts[63]))
	aQ = Fn1732(m, aP, 33561946, e)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = e + 32
	goto C
E:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4]))) = f + n
	aJ = *(*int32)(unsafe.Add(a, _consts[6]))
	aK = -2
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(f)>>4)))) = uint8(aK)
	if n == 0 {
		B = f
		goto d
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aM+f, aL, n)
	B = f
	goto d
B:
	aF = 0
	aW = *(*int64)(unsafe.Add(a, _consts[64]))
	aX = *(*int64)(unsafe.Add(a, _consts[65]))
	ab = aW + aX
	G = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aY = *(*int64)(unsafe.Add(a, _consts[67]))
	if aY < 51 {
		I = G
		goto F
	}
	aZ = *(*int64)(unsafe.Add(a, _consts[68]))
	ac = aZ << 1
	ad = 134217728
	if ac < ad {
		goto G
	}
	H = ad
H:
	if G < H {
		goto I
	}
	ae = G
J:
	I = ae
F:
	af = 134217728
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(ag) < uint64(af) {
		goto K
	}
	r = 0
L:
	ah = 1048576
	if uint64(ah) < uint64(r) {
		goto M
	}
	ai = ah
N:
	if uint64(r) < uint64(I) {
		goto O
	}
	aj = I
P:
	if ab < aj {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, ab)
	a = m.M
Q:
	if uint32(h) < 8193 {
		goto R
	}
	aG = Fn1782(m, h, 0)
	a = m.M
	B = aG
	goto d
G:
	H = ac
	goto H
I:
	ae = H
	goto J
K:
	r = int64(uint64(af-ag) >> 2)
	goto L
M:
	ai = r
	goto N
O:
	aj = ai
	goto P
R:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[61]))))
	aH = Fn1780(m, z)
	a = m.M
	if aH == 0 {
		goto D
	}
	n = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[3]))))
	A = z * 12
	f = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[4])))
	aI = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[5])))
	if uint32(aI) <= uint32(f) {
		h = n
		goto f
	}
	goto E
i:
	o = i
	goto j
}
func Fn1047(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, ah, b, u, I, J, K, v, k, w, L, ai, x, N, O, P int32
	var aj, Q, l, y, c, ak, al, am, an, ao, f, R, n, o, S, T int32
	var g, h, z, ap, aq, ar, U, V, W, X, as, Y, d, A, p, B int32
	var Z, at, C, aa, ab, ac, au, ad, q, D, e, av, aw, ax, ay, az int32
	var i, ae, r, s, af, ag, t, j, E, aA int32
	var F float64
	var G, aB, aC int64
	H = l2
	ah = m.G0
	b = ah - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	I = u + l0
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J <= l1 {
		d = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = J + -1
	F = *(*float64)(unsafe.Add(a, uint32(l4)))
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if base.I32_wrap_i64(G) != 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_u(F)
	if K == 0 {
		d = l0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = F
	if K != 0 {
		goto d
	}
	d = l0
a:
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	p = A + d
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	Z = B + 1
	at = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if Z <= at {
		t = d
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aa = Z << 1
	ab = aa << (uint(C) % 32)
	ac = int32(int64(ab) + int64(int32(12)))
	if uint32(ac) < 8193 {
		goto h
	}
	au = Fn1760(m, ac, 0)
	a = m.M
	i = au
b:
	ae = 2147483647
	if uint32(i) < uint32(ae) {
		goto i
	}
	r = ae
j:
	s = A + r
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(s))) = B
	af = B << (uint(C&31) % 32)
	if af == 0 {
		t = r
		goto e
	}
	ag = 12
	base.MemoryCopy(m, s+ag, p+ag, af)
	t = r
e:
	j = u + t
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	aA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aA == 0 {
		goto k
	}
	*(*uint16)(unsafe.Add(a, uint32(j+E<<1)+12)) = uint16(H)
l:
	*(*int32)(unsafe.Add(a, uint32(j))) = E + 1
	m.G0 = b + 32
	return t
d:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	k = v + l0
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	L = w + 1
	ai = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if L <= ai {
		g = l0
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(k)+8))
	N = L << 1
	O = N << (uint(x) % 32)
	P = int32(int64(O) + int64(int32(12)))
	if uint32(P) < 8193 {
		goto m
	}
	aj = Fn1760(m, P, 0)
	a = m.M
	f = aj
c:
	R = 2147483647
	if uint32(f) < uint32(R) {
		goto n
	}
	n = R
o:
	o = v + n
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = N
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	S = w << (uint(x&31) % 32)
	if S == 0 {
		g = n
		goto f
	}
	T = 12
	base.MemoryCopy(m, o+T, k+T, S)
	g = n
f:
	h = u + g
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	ap = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ap == 0 {
		goto p
	}
	aq = 10
	*(*uint16)(unsafe.Add(a, uint32(h+z<<1)+12)) = uint16(aq)
q:
	U = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = z + U
	if l3 < U {
		d = g
		goto a
	}
	V = g
	W = l3
r:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	X = Fn614(m, V, b)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto s
	}
	Y = W + -1
	if Y != 0 {
		V = X
		W = Y
		goto r
	}
	d = X
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = F
	goto d
m:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(O)+int64(int32(19))))>>3))+uint32(_consts[61]))))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[3]))))
	y = Q * 12
	c = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[5])))
	if uint32(ak) <= uint32(c) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[4]))) = c + l
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = 254
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(c)>>4)))) = uint8(an)
	if l == al {
		f = c
		goto c
	}
	base.MemoryFill(m, v+c, int32(0), l)
	f = c
	goto c
t:
	ao = Fn1760(m, l, 0)
	a = m.M
	f = ao
	goto c
n:
	n = f
	goto o
p:
	ar = 10
	*(*uint8)(unsafe.Add(a, uint32(h+z)+12)) = uint8(ar)
	goto q
s:
	return 0
h:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(ab)+int64(int32(19))))>>3))+uint32(_consts[61]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(ad<<1)+uint32(_consts[3]))))
	D = ad * 12
	e = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4])))
	av = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if uint32(av) <= uint32(e) {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[4]))) = e + q
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = 254
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(e)>>4)))) = uint8(ay)
	if q == aw {
		i = e
		goto b
	}
	base.MemoryFill(m, A+e, int32(0), q)
	i = e
	goto b
u:
	az = Fn1760(m, q, 0)
	a = m.M
	i = az
	goto b
i:
	r = i
	goto j
k:
	*(*uint8)(unsafe.Add(a, uint32(j+E)+12)) = uint8(H)
	goto l
}
func Fn1049(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, F, g, h, l, r, G, n, s, t, u, H, v, i, o int32
	var b, I, J, K, L, N, d, w, j, k, x, y, e, f, p, O int32
	var P, Q, z, A, B, C, R, D, q int32
	var S float64
	var T, U int64
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F != 0 {
		goto d
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		q = l0
		goto b
	}
d:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l0
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	r = l + 1
	G = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if r <= G {
		e = l0
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	s = r << 1
	t = s << (uint(n) % 32)
	u = int32(int64(t) + int64(int32(12)))
	if uint32(u) < 8193 {
		goto e
	}
	H = Fn1760(m, u, 0)
	a = m.M
	d = H
a:
	w = 2147483647
	if uint32(d) < uint32(w) {
		goto f
	}
	j = w
g:
	k = g + j
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	x = l << (uint(n&31) % 32)
	if x == 0 {
		e = j
		goto c
	}
	y = 12
	base.MemoryCopy(m, k+y, h+y, x)
	e = j
c:
	f = g + e
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	O = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if O == 0 {
		goto h
	}
	P = 10
	*(*uint16)(unsafe.Add(a, uint32(f+p<<1)+12)) = uint16(P)
i:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = p + z
	if l1 < z {
		q = e
		goto b
	}
	A = e
	B = l1
j:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = U
	C = Fn614(m, A, c)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto k
	}
	D = B + -1
	if D != 0 {
		A = C
		B = D
		goto j
	}
	q = C
b:
	m.G0 = c + 16
	return q
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(t)+int64(int32(19))))>>3))+uint32(_consts[61]))))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	o = v * 12
	b = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	I = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(I) <= uint32(b) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = b + i
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[6]))
	L = 254
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(b)>>4)))) = uint8(L)
	if i == J {
		d = b
		goto a
	}
	base.MemoryFill(m, g+b, int32(0), i)
	d = b
	goto a
l:
	N = Fn1760(m, i, 0)
	a = m.M
	d = N
	goto a
f:
	j = d
	goto g
h:
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(f+p)+12)) = uint8(Q)
	goto i
k:
	return 0
}
func Fn1054(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, a, f, g, c, k, l, n int32
	var o, e float64
	var h, p, d, q, r, s, t, i int64
	j = m.G0
	a = j - 144
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = 72
	o = *(*float64)(unsafe.Add(b, _consts[111]))
	f = base.I32_trunc_sat_f64_u(o)
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = base.F64_convert_i32_u(f)
	e = base.F64_convert_i32_s(l1)
	if -1 < l1 {
		c = l1
		goto b
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto c
	}
	g = 0
d:
	c = g
b:
	if 2147483646 < uint32(c) {
		goto a
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(b, _consts[86]))
	*(*float64)(unsafe.Add(b, uint32(a)+112)) = base.F64_convert_i32_s(k)
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = h
	p = *(*int64)(unsafe.Add(b, uint32(a)+112))
	*(*int64)(unsafe.Add(b, uint32(a))) = p
	Fn1834(m, f, c, a)
	b = m.M
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 144
	return
c:
	g = -1
	goto d
a:
	*(*float64)(unsafe.Add(b, uint32(a)+80)) = e
	l = *(*int32)(unsafe.Add(b, _consts[86]))
	*(*float64)(unsafe.Add(b, uint32(a)+64)) = base.F64_convert_i32_s(l)
	d = 1
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	q = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	s = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = s
	t = *(*int64)(unsafe.Add(b, uint32(a)+64))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = t
	Fn794(m, a+96, a+48, a+32, a+16)
	b = m.M
	n = m.ExcPending
	if n == 0 {
		goto e
	}
	return
}
func Fn1060(m *base.Module) int32 {
	a := m.M
	var h, d, g, i, j, k, l, n, o, b, p, q, e, r, s, t int32
	var u, v, w, f, c int32
	var x, y, z, A, B, C float64
	_, _, _, _, _ = h, i, l, r, u
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[112]))
	g = *(*int32)(unsafe.Add(a, _consts[113]))
	if g <= d {
		b = -1
	} else {
		x = *(*float64)(unsafe.Add(a, _consts[114]))
		if base.F64_eq(x, float64(0)) != 0 {
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[0]))
			z = *(*float64)(unsafe.Add(a, _consts[115]))
			o = int32(*(*uint8)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(z)+d)+4)))
			b = o
		} else {
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[0]))
			y = *(*float64)(unsafe.Add(a, _consts[115]))
			k = int32(*(*uint16)(unsafe.Add(a, uint32(j+base.I32_trunc_sat_f64_u(y)+d<<1)+4)))
			b = k
		}
	}
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
	if b&-1024 != 55296 {
		c = b
	} else {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[78]))
		if q&144 == p {
			c = b
		} else {
			e = d + 1
			if g <= e {
				c = b
			} else {
				A = *(*float64)(unsafe.Add(a, _consts[114]))
				if base.F64_eq(A, float64(0)) != 0 {
					u = 0
					v = *(*int32)(unsafe.Add(a, _consts[0]))
					C = *(*float64)(unsafe.Add(a, _consts[115]))
					w = int32(*(*uint8)(unsafe.Add(a, uint32(v+base.I32_trunc_sat_f64_u(C)+e)+4)))
					f = w
				} else {
					r = 0
					s = *(*int32)(unsafe.Add(a, _consts[0]))
					B = *(*float64)(unsafe.Add(a, _consts[115]))
					t = int32(*(*uint16)(unsafe.Add(a, uint32(s+base.I32_trunc_sat_f64_u(B)+e<<1)+4)))
					f = t
				}
				if f&64512 != 56320 {
					c = b
				} else {
					*(*int32)(unsafe.Add(a, _consts[116])) = 2
					c = b<<10 + f + -56613888
				}
			}
		}
	}
	return c
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h float64
	var i, j, k, l, n, o, p, c int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 57312 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&4294967167 != 67 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[117])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[118])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn1758(m, 42, 44440)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn694(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g int32
	var h float64
	var i, j, k, l, n, o, p, c int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 6 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(h) != 57312 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if i&4294967167 != 67 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
c:
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, _consts[117])) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, _consts[118])) = p
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 32
	return
a:
	Fn1758(m, 42, 44440)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto d
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn694(m, b+16, b)
	a = m.M
	f = m.ExcPending
	if f == 0 {
		goto c
	}
d:
	return
}
func Fn1101(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, i, j, d, u, v, k, l, w, n, x, o, e int32
	var y, f, z, g, A, B, C, p, h, q, D int32
	var E, F float64
	var c, G, H, I int64
	_, _, _ = v, x, A
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s != 28 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(E)
	j = 2147483647
	if uint32(i) < uint32(j) {
		goto d
	}
	d = j
e:
	c = *(*int64)(unsafe.Add(a, uint32(t+d)))
	if 18444492273895866367 < uint64(c) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(b))) = c
a:
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if u != 0 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(F) == 0 {
		goto b
	}
g:
	v = 0
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = k + d
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if w == n {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = n
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[119]))
	e = *(*int32)(unsafe.Add(a, _consts[55]))
	y = *(*int32)(unsafe.Add(a, _consts[120]))
	if e != y {
		p = k
		h = e
		q = o
		goto h
	}
	if e != 0 {
		goto i
	}
	f = 64
j:
	*(*int32)(unsafe.Add(a, _consts[120])) = f
	z = 0
	g = Fn386(m, o, f<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = g
	if g == z {
		goto k
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[55]))
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	p = C
	h = B
	q = g
h:
	*(*int32)(unsafe.Add(a, _consts[55])) = h + 1
	I = *(*int64)(unsafe.Add(a, uint32(p+d)))
	*(*int64)(unsafe.Add(a, uint32(q+h<<3))) = I
b:
	m.G0 = b + 16
	return
c:
	Fn1758(m, 42, 39448)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto l
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if c&4398046511104 == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	goto a
d:
	d = i
	goto e
m:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
k:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = e << 1
	goto j
l:
	return
}
func Fn1109(m *base.Module) {
	a := m.M
	var B, d, C, D, e, o, E, F, h, i, G, b, H, I, J, K int32
	var f, L, p, j, k, q, N, c, O, r, s, P, Q, t, l, u int32
	var g, n, v, w, R, x, y, z, S int32
	var A int64
	_, _ = K, N
	B = m.G0
	d = B - 16
	m.G0 = d
	C = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if C&1 != 0 {
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if D&1 != 0 {
		goto b
	}
	e = 3
j:
	o = Fn561(m, e, d+8)
	a = m.M
	if o == 0 {
		goto k
	}
	if o != 8 {
		goto c
	}
	E = 1
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(E)
b:
	m.G0 = d + 16
	return
d:
	Fn567(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn567(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if F != 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = Fn384(m, h+17, 4)
	a = m.M
	if i == 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(h+1)<<5 | 4
	b = i + 16
m:
	if b == 0 {
		goto d
	}
	H = Fn562(m, e, b, h)
	a = m.M
	if H != 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(b+I))) = uint8(J)
	switch e + 2 {
	case 0, 1:
		goto f
	default:
	}
	if b == 0 {
		goto f
	}
	K = 0
	f = *(*int32)(unsafe.Add(a, _consts[122]))
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	if f != L {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, _consts[124]))
	if f != 0 {
		goto n
	}
	j = 4
o:
	k = Fn387(m, 8, j)
	a = m.M
	if k != 0 {
		goto p
	}
	l = -1
h:
	if l != 0 {
		goto d
	}
	if b == 0 {
		goto i
	}
	A = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	u = int32(1) << (uint(base.I32_wrap_i64(A)) % 32)
	g = b - u
	n = int32(int64(base.I32_wrap_i64(int64(uint64(A)>>5))) + int64(u))
	if 32768 < uint32(n+4) {
		goto q
	}
	v = 32 - base.I32_clz(n+3)
	w = v & 65535 << 2
	R = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(v)&65535)%64))+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[24]))) = g
e:
	e = e + 1
	goto j
l:
	G = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	b = G
	goto m
f:
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	c = b
a:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch O + -46 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	s = Fn362(m, c)
	a = m.M
	if s != 0 {
		goto u
	}
	l = -1
	goto h
p:
	q = f << 3
	if q == 0 {
		goto v
	}
	base.MemoryCopy(m, k, p, q)
v:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = j
	*(*int32)(unsafe.Add(a, _consts[124])) = k
	Fn385(m, p)
	a = m.M
	goto g
n:
	j = f << 1
	goto o
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if r == 0 {
		c = c + 1
		goto a
	}
	if r != 47 {
		goto t
	}
	c = c + 2
	goto a
s:
	c = c + 1
	goto a
u:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = f + 1
	Q = *(*int32)(unsafe.Add(a, _consts[124]))
	t = Q + f<<3
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	l = P
	goto h
i:
	goto e
q:
	x = 16
	y = 32 - base.I32_clz(int32(uint32(n+65543)>>(uint(x)%32))+-1)
	z = y & 65535 << 2
	S = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(y)&65535)%64))<<(uint(x)%32)+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[21]))) = g
	goto i
}
func Fn1110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, g, l, d, n, N, e, s, t, o, O, u, v, w int32
	var p, x, f, y, P, z, h, q, A, B, Q, C, D, E, R, b int32
	var S, F, r, i, T, j, k, U, G, V, W, H int32
	var I, J int64
	_ = K
	switch l0 + 2 {
	case 0, 1:
		goto c
	default:
	}
	if l1 == 0 {
		goto c
	}
	K = 0
	c = *(*int32)(unsafe.Add(a, _consts[122]))
	L = *(*int32)(unsafe.Add(a, _consts[123]))
	if c != L {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, _consts[124]))
	if c != 0 {
		goto g
	}
	l = 4
h:
	I = base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(I)>>32)) != 0 {
		goto i
	}
	d = base.I32_wrap_i64(I)
	n = Fn384(m, d+16, 4)
	a = m.M
	if n != 0 {
		goto j
	}
i:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	f = N
a:
	if f != 0 {
		goto k
	}
	return -1
c:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	b = l1
b:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	switch S + -46 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
n:
	r = 0
o:
	i = r + 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+r))))
	if T != 0 {
		r = i
		goto o
	}
	j = Fn383(m, i)
	a = m.M
	if j == 0 {
		goto e
	}
	if i == 0 {
		goto e
	}
	k = 0
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+k))))
	*(*uint8)(unsafe.Add(a, uint32(j+k))) = uint8(U)
	G = k + 1
	if uint32(G) < uint32(i) {
		k = G
		goto p
	}
e:
	if j != 0 {
		goto q
	}
	return -1
k:
	y = c << 3
	if y == 0 {
		goto r
	}
	base.MemoryCopy(m, f, g, y)
r:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = l
	*(*int32)(unsafe.Add(a, _consts[124])) = f
	if g == P {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(g+-8)))
	z = int32(1) << (uint(base.I32_wrap_i64(J)) % 32)
	h = g - z
	q = int32(int64(base.I32_wrap_i64(int64(uint64(J)>>5))) + int64(z))
	if 32768 < uint32(q+4) {
		goto s
	}
	A = 32 - base.I32_clz(q+3)
	B = A & 65535 << 2
	Q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(A)&65535)%64))+-4))) = Q
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[24]))) = h
t:
	goto d
g:
	l = c << 1
	goto h
j:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(d)<<5 | 4
	e = n + 16
	if d == 0 {
		f = e
		goto a
	}
	s = d & 7
	if s == 0 {
		w = e
		goto u
	}
	t = s
	o = e
v:
	O = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(O)
	u = o + 1
	v = t + -1
	if v != 0 {
		t = v
		o = u
		goto v
	}
	w = u
u:
	if uint32(d) < 8 {
		f = e
		goto a
	}
	p = w
w:
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	x = p + 8
	if x != e+d {
		p = x
		goto w
	}
	f = e
	goto a
f:
	goto t
s:
	C = 16
	D = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(C)%32))+-1)
	E = D & 65535 << 2
	R = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(D)&65535)%64))<<(uint(C)%32)+-4))) = R
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21]))) = h
	goto f
l:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if F == 0 {
		b = b + 1
		goto b
	}
	if F != 47 {
		goto n
	}
	b = b + 2
	goto b
m:
	b = b + 1
	goto b
q:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = c + 1
	W = *(*int32)(unsafe.Add(a, _consts[124]))
	H = W + c<<3
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(H))) = j
	return V
}
func Fn1112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var N, c, O, P, f, s, Q, R, t, g, S, T, U, V, u, d int32
	var W, v, w, X, h, o, i, x, k, l, Y, b, y, p, q, z int32
	var Z, aa, A, B, C, D, n, ab, E, F, ac, G, H, ad, j, e int32
	var I, J, r, K, L int32
	N = m.G0
	c = N - 16
	m.G0 = c
	O = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if O&1 != 0 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[121])))
	if P&1 != 0 {
		goto b
	}
	f = 3
f:
	s = Fn561(m, f, c+8)
	a = m.M
	if s == 0 {
		goto g
	}
	if s != 8 {
		goto c
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, _consts[121])) = uint8(Q)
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
	w = *(*int32)(unsafe.Add(a, _consts[122]))
	if w == v {
		goto i
	}
	X = *(*int32)(unsafe.Add(a, _consts[124]))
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
	*(*int32)(unsafe.Add(a, _consts[23])) = 44
	return -1
e:
	Fn1108(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn1108(m, 71)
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
	g = Fn383(m, t+1)
	a = m.M
	if g == 0 {
		goto e
	}
	S = Fn562(m, f, g, t)
	a = m.M
	if S != 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(g+T))) = uint8(U)
	V = Fn1110(m, f, g)
	a = m.M
	if V != 0 {
		goto e
	}
	Fn385(m, g)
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
	L = 33561751
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = L
	return e
w:
	L = r
	goto x
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, j, p, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2&503316480+-33554432) >> 25)
	if 9 < uint32(e) {
		goto c
	}
	f = int32(1) << (uint(e) % 32)
	if f&642 != 0 {
		goto d
	}
	if f&9 != 0 {
		l = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn559(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = g
	c = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	d = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	k = d
i:
	l = k
	goto b
f:
	d = -4194626
	goto g
h:
	k = d | 4194625
	goto i
e:
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = Fn566(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[23])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, e, d, j, f, b int32
	var g, h int64
	i = m.G0
	c = i - 32
	m.G0 = c
	switch l1 + -1 {
	case 0:
		b = l1
		goto a
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
b:
	b = -1
a:
	m.G0 = c + 32
	return b
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn560(m, l0, j&4095)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
	goto a
d:
	e = Fn559(m, l0, c+8)
	a = m.M
	if e == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = e
	goto b
c:
	b = 0
	goto a
g:
	g = *(*int64)(unsafe.Add(a, uint32(c)+16))
	h = g & 64
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if g&16386 == 0 {
		goto h
	}
	if h == 0 {
		goto i
	}
	b = d | 335544320
	goto a
h:
	if h == 0 {
		goto j
	}
	b = d | 268435456
	goto a
i:
	b = d | 67108864
	goto a
j:
	b = d | 134217728
	goto a
f:
	*(*int32)(unsafe.Add(a, _consts[23])) = f
	goto b
}
func Fn1121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, p, b, q, G, r, s, H, I, f, t, J, j, u, c, d int32
	var k, v, w, K, L, e, N, x, g, O, y, z, A, B, P, C int32
	var Q, l, R, h, D, E, S, i, n, T, o int32
	F = m.G0
	p = 16
	b = F - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	G = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = G - q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = 2
	H = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	I = m.G0
	f = I - p
	m.G0 = f
	t = Fn565(m, H, b, s, f+12)
	a = m.M
	if t == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = t
	j = -1
e:
	m.G0 = f + 16
	u = r + l2
	if j == u {
		goto a
	}
	c = j
	d = b
	k = s
	v = u
f:
	if -1 < c {
		goto g
	}
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = K | 32
	if k == 2 {
		o = w
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = l2 - L
b:
	m.G0 = b + 16
	return o
a:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	T = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n + T
	o = l2
	goto b
d:
	J = *(*int32)(unsafe.Add(a, uint32(f)+12))
	j = J
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	N = base.B2i32(uint32(e) < uint32(c))
	if uint32(e) < uint32(c) {
		goto h
	}
	x = 0
i:
	g = d + x
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < uint32(c) {
		goto j
	}
	y = 0
k:
	z = c - y
	*(*int32)(unsafe.Add(a, uint32(g))) = O + z
	if uint32(e) < uint32(c) {
		goto l
	}
	A = 4
m:
	B = d + A
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = P - z
	C = v - c
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = k - N
	R = m.G0
	h = R - 16
	m.G0 = h
	D = -1
	if D < l {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = 28
	i = D
c:
	m.G0 = h + 16
	if C != i {
		c = i
		d = g
		k = l
		v = C
		goto f
	}
	goto a
h:
	x = 8
	goto i
j:
	y = e
	goto k
l:
	A = 12
	goto m
n:
	E = Fn565(m, Q, g, l, h+12)
	a = m.M
	if E != 0 {
		*(*int32)(unsafe.Add(a, _consts[23])) = E
		i = -1
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+12))
	i = S
	goto c
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, v, b, g, k, l, n, w, e, o, x, p, y, c, h, q int32
	var z, r, d, s, A, t, u, f, B, C, i int32
	j = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(g != j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == j {
		y = m.G0
		c = y - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		h = Fn563(m, n, c+8, 1, c+4)
		a = m.M
		if h == 0 {
			z = *(*int32)(unsafe.Add(a, uint32(c)+4))
			r = z
		} else {
			if h == 76 {
				q = 8
			} else {
				q = h
			}
			*(*int32)(unsafe.Add(a, _consts[23])) = q
			r = -1
		}
		m.G0 = c + 16
		d = r
	} else {
		w = m.G0
		e = w - 16
		m.G0 = e
		o = Fn563(m, n, b, 2, e+12)
		a = m.M
		if o == 0 {
			x = *(*int32)(unsafe.Add(a, uint32(e)+12))
			p = x
		} else {
			*(*int32)(unsafe.Add(a, _consts[23])) = o
			p = -1
		}
		m.G0 = e + 16
		d = p
	}
	s = 0
	if s < d {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(u) < uint32(d) {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + (d - u)
			B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if B == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
				C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))) = uint8(C)
			}
			i = l2
		} else {
			i = d
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = A | t
		i = s
	}
	m.G0 = b + 16
	return i
}
func Fn1134(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, g, d, v, l, n, h, w, E, x, e, o, b, F, i int32
	var j, p, G, H, y, k, z, A, I, B, q, r, s, C, f, D int32
	var J, t int32
	if 1 < l1 {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+60))
	*(*int32)(unsafe.Add(a, uint32(l2)+60)) = u + -1 | u
	if l1 == 1 {
		D = l0
		goto d
	}
	return 0
b:
	return t
d:
	J = 0
	*(*uint8)(unsafe.Add(a, uint32(D))) = uint8(J)
	t = l0
	goto b
h:
	c = l1 + -1
	g = l0
i:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d == v {
		y = c
		k = g
		goto e
	}
	l = v - d
	n = 0
	if l == n {
		e = n
		goto c
	}
	h = d
	w = l
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if E == 10 {
		goto k
	}
	x = w + -1
	if x == 0 {
		e = n
		goto c
	}
	h = h + 1
	w = x
	goto j
a:
	if l0 != 0 {
		D = f
		goto d
	}
	return 0
l:
	f = s
	goto a
f:
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(r)
	s = q + 1
	if r&255 == 10 {
		f = s
		goto a
	}
	C = B + -1
	if C != 0 {
		c = C
		g = s
		goto i
	}
	goto l
e:
	z = Fn1133(m, l2)
	a = m.M
	if -1 < z {
		B = y
		q = k
		r = z
		goto f
	}
	A = 0
	if k == l0 {
		t = A
		goto b
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if I&16 == 0 {
		t = A
		goto b
	}
	f = k
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	i = F + b
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i
	j = g + b
	if e != 0 {
		f = j
		goto a
	}
	p = c - b
	if p == 0 {
		f = j
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i == G {
		y = p
		k = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = i + 1
	H = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	B = p
	q = j
	r = H
	goto f
m:
	if e != 0 {
		goto n
	}
	o = l
o:
	if uint32(o) < uint32(c) {
		goto p
	}
	b = c
q:
	if b == 0 {
		goto g
	}
	base.MemoryCopy(m, g, d, b)
	goto g
c:
	goto m
k:
	e = h
	goto c
n:
	o = e - d + 1
	goto o
p:
	b = o
	goto q
}
func Fn1136(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, c, h, i, j, k int64
	var l, n, d, r, s, e, o, b, f, g, p int32
	q = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c = q + base.I64_extend_i32_s(l-n)
	h = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if h == 0 {
		goto b
	}
	if h <= c {
		e = l
		o = n
		goto c
	}
b:
	d = Fn1133(m, l0)
	a = m.M
	if -1 < d {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = r
	o = s
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = c + base.I64_extend_i32_s(o-e)
	return -1
d:
	i = c + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if j == 0 {
		g = f
		goto a
	}
	k = j - i
	if base.I64_extend_i32_s(f-b) <= k {
		g = f
		goto a
	}
	g = b + base.I32_wrap_i64(k)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = i + base.I64_extend_i32_s(p-b)
	if uint32(p) < uint32(b) {
		goto e
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(d)
e:
	return d
}
func Fn1147(m *base.Module, l0 int32) int32 {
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
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	if u == g {
		d = g
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[125]))
	w = Fn1147(m, v)
	a = m.M
	d = w
d:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[126]))
	if y == x {
		e = d
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	A = Fn1147(m, z)
	a = m.M
	e = A | d
e:
	h = *(*int32)(unsafe.Add(a, _consts[127]))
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
func Fn1158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, g, s, e, h, i, t, u int32
	var c float64
	var j, k, l, n, o, f, d, v, w, x, y int64
	p = m.G0
	b = p - 80
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q != 33 {
		goto e
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = j + -1
	if 3 < uint64(k) {
		goto a
	}
	switch base.I32_wrap_i64(k) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	l = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(l) {
		goto g
	}
	n = l
h:
	f = n
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn1195(m, l0, b+40, b+24, b+8, 1, b+72)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	m.G0 = b + 80
	return
e:
	Fn1758(m, 42, 0)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto b
f:
	if base.F64_ge(c, float64(0)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
i:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto d
	}
	i = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
j:
	f = base.I64_extend_i32_u(i) | -2212217395085312
	goto b
g:
	n = 9221120237041090560
	goto h
d:
	r = 0
	g = Fn1738(m, r, 4)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	e = g + s
	o = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(c, float64(0))
	if uint64(o) < 4294967296 {
		goto k
	}
	h = 2
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = h
	i = g
	goto j
k:
	h = 1
	goto l
c:
	return
}
func Fn1167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, o, B, C, D, p, q, E, r, f, F, g, h int32
	var s, d, t, u, e, k, G, l, n, H, v, w, I int32
	var x, J, K, L, N, O int64
	var P, Q, i, R, j, c float64
	y = m.G0
	b = y - 2080
	m.G0 = b
	if 33030144 <= uint32(b+32) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	if uint32(z-(b+32)) < 131073 {
		goto c
	}
	Fn390(m, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto d
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if o != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	P = *(*float64)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(B+base.I32_trunc_sat_f64_u(P))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(C)
e:
	m.G0 = b + 2080
	return
d:
	return
i:
	if o&64 == 0 {
		goto j
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Q = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(D+base.I32_trunc_sat_f64_u(Q))))
	if p != -1 {
		w = p
		goto k
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	q = b + 16
	i = float64(0)
	E = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*float64)(unsafe.Add(a, uint32(q)))
	f = r + base.I32_trunc_sat_f64_u(R)
	F = *(*int32)(unsafe.Add(a, uint32(f)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	h = *(*int32)(unsafe.Add(a, uint32(r+(F-g)+-4)))
	if h < E {
		c = i
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < s {
		n = s
		goto f
	}
	L = *(*int64)(unsafe.Add(a, uint32(q)+8))
	d = base.I32_wrap_i64(L)
	if 83 <= d {
		goto l
	}
	e = 1
b:
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if -1 < k {
		goto m
	}
	if h < g {
		c = i
		goto a
	}
	j = base.F64_floor(base.F64_div(base.F64_convert_i32_s(h-g), base.F64_convert_i32_u(e)))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto g
	}
	l = base.I32_trunc_sat_f64_s(j)
n:
	if l < 0 {
		c = i
		goto a
	}
	n = l
f:
	c = base.F64_convert_i32_u(n)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	v = base.I32_trunc_sat_f64_s(c)
o:
	w = v
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(w)
	goto e
j:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	Fn1867(m, l0, b, 304, 1285608)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto d
	}
	goto e
l:
	if !(85 <= uint32(d)) {
		e = 2
		goto b
	}
	if !(87 <= uint32(d)) {
		e = 4
		goto b
	}
	if d == 90 {
		goto p
	}
	t = 8
q:
	if d == 89 {
		goto r
	}
	u = t
s:
	e = u
	goto b
p:
	t = 4
	goto q
r:
	u = 2
	goto s
g:
	G = Fn1747(m, j)
	a = m.M
	l = G
	goto n
m:
	if k*e+g <= h {
		n = k
		goto f
	}
	c = i
	goto a
h:
	H = Fn1747(m, c)
	a = m.M
	v = H
	goto o
}
func Fn1170(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1169(m, l0, b+96, b+80)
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
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561408
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561770
	o = *(*int32)(unsafe.Add(a, _consts[63]))
	p = Fn1732(m, o, 33561788, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = base.I32_trunc_sat_f64_u(w)
	f = *(*int32)(unsafe.Add(a, uint32(j+e)))
	if 1274 <= uint32(f) {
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
	k = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[128])))
	m.T0[k].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, l0, base.I64_extend_i32_u(e), b+64, b+48, b+32, b+16, b)
	a = m.M
	l = m.ExcPending
	if l == 0 {
		goto c
	}
b:
	return
}
func Fn1206(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn468(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1495(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn115(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1499(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn147(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1505(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 176
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn295(m, l0, b+112, h, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 176
	return
}
func Fn1507(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn296(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1514(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn36(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1515(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn259(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1528(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn72(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1531(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn261(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1532(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn329(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1535(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn40(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1536(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn74(m, l0, f, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 80
	return
}
func Fn1539(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn303(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1544(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn42(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1547(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn305(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1563(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn122(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1568(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn123(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1572(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e int32
	var c, f, g, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 112
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	Fn83(m, l0, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	e = m.ExcPending
	if e != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1585(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn269(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1587(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn272(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1594(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn341(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1595(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn165(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1596(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn166(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1597(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn167(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1598(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn168(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1599(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn169(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1609(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn93(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1611(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn234(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1615(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn95(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1630(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn239(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1643(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o int64
	f = m.G0
	b = f - 96
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	Fn132(m, l0, b+48, h, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1651(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn210(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn1652(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn211(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn1654(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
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
	Fn242(m, l0, b+128, h, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 208
	return
}
func Fn1655(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn135(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1657(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn27(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn1660(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q int64
	f = m.G0
	b = f - 112
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn175(m, l0, b+64, h, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 112
	return
}
func Fn1661(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn28(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn1662(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s, t, u int64
	f = m.G0
	b = f - 144
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn31(m, l0, b+96, h, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 144
	return
}
func Fn1665(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var f, b, d, g, h, i int32
	var c, e, j, k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 128
	m.G0 = b
	d = base.I32_wrap_i64(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	e = 6
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(g+d)+4))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	j = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s
	Fn106(m, l0, b+80, h, b+64, b+48, b+32, b+16, b)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		return
	}
	m.G0 = b + 128
	return
}
func Fn1673(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var d, b, e, f, g int32
	var c, h, i, j, k, l, n, o, p int64
	d = m.G0
	b = d - 96
	m.G0 = b
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	Fn109(m, l0, f, b+64, b+48, b+32, b+16, b)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = b + 96
	return
}
func Fn1707(m *base.Module) {
	a := m.M
	var Y, d, Z, r, s, t, j, aa, b, e, k, ab, f, u, v, l int32
	var ac, w, x, y, n, z, c, A, g, o, B, C, ad, D, E, F int32
	var ae, af, G, h, p, H, I, ag, J, K, L, ah, N, i, q, O int32
	var P, ai, Q, R, S, aj, T int32
	var U, V, W, X int64
	Y = m.G0
	d = Y - 16
	m.G0 = d
	Z = Fn557(m, d+12, d+8)
	a = m.M
	if Z != 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if r != 0 {
		goto g
	}
	T = 33732120
h:
	*(*int32)(unsafe.Add(a, _consts[129])) = T
	m.G0 = d + 16
	return
c:
	Fn567(m, 71)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = r + 1
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = Fn384(m, t+16, 4)
	a = m.M
	if j == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(t)<<5 | 4
	b = j + 16
j:
	if b == 0 {
		goto a
	}
	U = base.I64_extend_i32_u(s) * base.I64_extend_i32_u(int32(4))
	if base.I32_wrap_i64(int64(uint64(U)>>32)) != 0 {
		goto k
	}
	e = base.I32_wrap_i64(U)
	k = Fn384(m, e+16, 4)
	a = m.M
	if k != 0 {
		goto l
	}
k:
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	c = ab
b:
	if c != 0 {
		goto m
	}
	if b == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	A = int32(1) << (uint(base.I32_wrap_i64(V)) % 32)
	g = b - A
	o = int32(int64(base.I32_wrap_i64(int64(uint64(V)>>5))) + int64(A))
	if 32768 < uint32(o+4) {
		goto n
	}
	B = 32 - base.I32_clz(o+3)
	C = B & 65535 << 2
	ad = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(B)&65535)%64))+-4))) = ad
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[24]))) = g
a:
	Fn567(m, 70)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	af = Fn556(m, c, b)
	a = m.M
	if af == 0 {
		T = c
		goto h
	}
	if b == 0 {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(b+-8)))
	G = int32(1) << (uint(base.I32_wrap_i64(W)) % 32)
	h = b - G
	p = int32(int64(base.I32_wrap_i64(int64(uint64(W)>>5))) + int64(G))
	if 32768 < uint32(p+4) {
		goto o
	}
	H = 32 - base.I32_clz(p+3)
	I = H & 65535 << 2
	ag = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[24]))) = h
p:
	if c == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(c+-8)))
	N = int32(1) << (uint(base.I32_wrap_i64(X)) % 32)
	i = c - N
	q = int32(int64(base.I32_wrap_i64(int64(uint64(X)>>5))) + int64(N))
	if 32768 < uint32(q+4) {
		goto q
	}
	O = 32 - base.I32_clz(q+3)
	P = O & 65535 << 2
	ai = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(O)&65535)%64))+-4))) = ai
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[24]))) = i
r:
	goto c
i:
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	b = aa
	goto j
l:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(e)<<5 | 4
	f = k + 16
	if e == 0 {
		c = f
		goto b
	}
	u = e & 7
	if u == 0 {
		y = f
		goto s
	}
	v = u
	l = f
t:
	ac = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(ac)
	w = l + 1
	x = v + -1
	if x != 0 {
		v = x
		l = w
		goto t
	}
	y = w
s:
	if uint32(e) < 8 {
		c = f
		goto b
	}
	n = y
u:
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
	z = n + 8
	if z != f+e {
		n = z
		goto u
	}
	c = f
	goto b
d:
	goto a
n:
	D = 16
	E = 32 - base.I32_clz(int32(uint32(o+65543)>>(uint(D)%32))+-1)
	F = E & 65535 << 2
	ae = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(g+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))<<(uint(D)%32)+-4))) = ae
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[21]))) = g
	goto d
e:
	goto p
o:
	J = 16
	K = 32 - base.I32_clz(int32(uint32(p+65543)>>(uint(J)%32))+-1)
	L = K & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(K)&65535)%64))<<(uint(J)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[21]))) = h
	goto e
f:
	goto r
q:
	Q = 16
	R = 32 - base.I32_clz(int32(uint32(q+65543)>>(uint(Q)%32))+-1)
	S = R & 65535 << 2
	aj = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(i+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(R)&65535)%64))<<(uint(Q)%32)+-4))) = aj
	*(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[21]))) = i
	goto f
}
func Fn1711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, l, n, o, p, k, x, q, y, r, f, z, A, s, t, B int32
	var d, C, u, g, D, v, E, h, c, i, j, F, e, w, G int32
	b = l2 * l1
	l = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l3)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = p | 32
	q = -1
e:
	if q != 0 {
		e = n
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	r = y
c:
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(b) <= uint32(r-f) {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, b)
	a = m.M
	e = A
a:
	if e != b {
		goto g
	}
	if l1 != 0 {
		goto h
	}
	w = 0
i:
	return w
d:
	*(*int64)(unsafe.Add(a, uint32(l3)+4)) = 0
	k = *(*int32)(unsafe.Add(a, uint32(l3)+40))
	*(*int32)(unsafe.Add(a, uint32(l3)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = k
	x = *(*int32)(unsafe.Add(a, uint32(l3)+44))
	*(*int32)(unsafe.Add(a, uint32(l3)+16)) = k + x
	q = 0
	goto e
f:
	s = 0
	if b != 0 {
		goto j
	}
	h = l0
	c = b
	i = f
	j = s
b:
	if c == 0 {
		goto k
	}
	base.MemoryCopy(m, i, h, c)
k:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = F + c
	e = j + c
	goto a
j:
	t = 0
	B = *(*int32)(unsafe.Add(a, uint32(l3)+64))
	if !(t <= B) {
		h = l0
		c = b
		i = f
		j = s
		goto b
	}
	d = t
l:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0+b+d+-1))))
	if C == 10 {
		goto m
	}
	u = d + -1
	if b+u != 0 {
		d = u
		goto l
	}
	h = l0
	c = b
	i = f
	j = 0
	goto b
m:
	g = b + d
	D = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	v = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, l3, l0, g)
	a = m.M
	if uint32(v) < uint32(g) {
		e = v
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	h = g + l0
	c = 0 - d
	i = E
	j = g
	goto b
g:
	G = base.I32_div_u_s(e, l1)
	return G
h:
	w = l2
	goto i
}
func Fn1715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = *(*int32)(unsafe.Add(b, _consts[130]))
	if e != 0 {
		g = e
		goto c
	}
	f = 33729988
	*(*int32)(unsafe.Add(b, _consts[130])) = f
	g = f
c:
	k = *(*int32)(unsafe.Add(b, uint32(g)))
	if k != 0 {
		goto d
	}
	if a&-128 == 57216 {
		goto e
	}
	*(*int32)(unsafe.Add(b, _consts[23])) = 25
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
	*(*int32)(unsafe.Add(b, _consts[23])) = 25
	goto f
}
func Fn1722(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, e, q, i, j, c, r, k, s, l, f, g, d, t, n int32
	var u, o, v, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	j = q - i
	if uint32(e) < uint32(j) {
		c = e
	} else {
		c = j
	}
	if c == 0 {
		f = h
		g = e
	} else {
		if c == 0 {
		} else {
			base.MemoryCopy(m, h, i, c)
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)))
		k = r + c
		*(*int32)(unsafe.Add(a, uint32(b))) = k
		s = *(*int32)(unsafe.Add(a, uint32(b)+4))
		l = s - c
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
		f = k
		g = l
	}
	if uint32(g) < uint32(l2) {
		d = g
	} else {
		d = l2
	}
	if d == 0 {
		o = f
	} else {
		if d == 0 {
		} else {
			base.MemoryCopy(m, f, l1, d)
		}
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		n = t + d
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = u - d
		o = n
	}
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(v)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = p
	return l2
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, c, d, j, k, b, l, f, n, g, e, p, q, h, r, o int32
	i = *(*int32)(unsafe.Add(a, uint32(l3)+60))
	*(*int32)(unsafe.Add(a, uint32(l3)+60)) = i + -1 | i
	c = l2 * l1
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d != j {
		goto b
	}
	l = l0
	f = c
c:
	if l1 != 0 {
		goto d
	}
	n = 0
e:
	if f == 0 {
		goto a
	}
	g = l
	e = f
f:
	p = Fn1132(m, l3)
	a = m.M
	if p != 0 {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	h = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l3, g, e)
	a = m.M
	if h != 0 {
		goto h
	}
g:
	r = base.I32_div_u_s(c-e, l1)
	return r
b:
	k = j - d
	if uint32(k) < uint32(c) {
		goto i
	}
	b = c
j:
	if b == 0 {
		goto k
	}
	base.MemoryCopy(m, l0, d, b)
k:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = d + b
	l = l0 + b
	f = c - b
	goto c
i:
	b = k
	goto j
d:
	n = l2
	goto e
a:
	return n
h:
	o = e - h
	if o != 0 {
		g = g + h
		e = o
		goto f
	}
	goto a
	goto a
}
func Fn1728(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, g, h, i, e, p, j, q, k, f, r, l, n, s int32
	var t, u, c int32
	d = l1
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		k = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = h + -1 | h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&8 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i | 32
	j = -1
e:
	if j == 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	l = d & 255
	if r == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	c = l
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = q
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + p
	j = 0
	goto e
c:
	n = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, n)
	a = m.M
	if t != n {
		c = -1
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = u
	goto a
}
func Fn1737(m *base.Module, l0 int32) int64 {
	a := m.M
	var f, g, h, i, j int64
	var b, q, k float64
	var r, l, n, c, s, t, u, d, v, e, o, p int32
	_ = r
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	g = f + -1
	if 3 < uint64(g) {
		goto a
	}
	switch base.I32_wrap_i64(g) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l0)))
	if 18444492273895866367 < uint64(h) {
		goto e
	}
	i = h
f:
	return i
b:
	return f<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(k)) | -2251799813685248
a:
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = q
	goto b
d:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ge(b, float64(0)) == 0 {
		goto g
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		k = b
		goto b
	}
g:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
h:
	return base.I64_extend_i32_u(p) | -2212217395085312
e:
	i = 9221120237041090560
	goto f
c:
	r = 0
	l = 4
	n = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(s) <= uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = c + n
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(c)>>4)))) = uint8(l)
	d = c
j:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	e = d + v
	j = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = base.F64_lt(b, float64(0))
	if uint64(j) < 4294967296 {
		goto k
	}
	o = 2
l:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	p = d
	goto h
i:
	u = Fn1760(m, n, l)
	a = m.M
	d = u
	goto j
k:
	o = 1
	goto l
}
func Fn1751(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var E, b, F, c, r, j, f, G, s, d, k, H, t, I, u, v int32
	var w, J, g, x, K, L, N, O, l, P, Q, R, e, n, y, S int32
	var T, z, A, o, h, U, B, C, i, V, W int32
	var p, X int64
	var D, q float64
	_, _ = J, Q
	E = m.G0
	b = E - 64
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(l0, float64(1000))))
	F = m.G0
	c = F - 1040
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, _consts[131]))
	if -1 < r {
		e = r
		goto a
	}
	j = 1
	f = Fn1708(m, 33561726)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = j
	if f == G {
		e = j
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if s == 0 {
		e = j
		goto a
	}
	if s != 58 {
		d = f
		goto d
	}
	d = f + 1
d:
	k = Fn1708(m, 33561729)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if H == 47 {
		goto e
	}
	t = 33561493
f:
	if k != 0 {
		goto g
	}
	v = 33561501
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	w = c + 16
	J = Fn1723(m, w, 1024, t, c)
	a = m.M
	g = Fn1130(m, w, 33561703)
	a = m.M
	if g == 0 {
		goto b
	}
	x = 4
	K = Fn1724(m, c+12, 1, x, g)
	a = m.M
	if K != x {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L != 1718180436 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 1
i:
	Q = Fn1149(m, g)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[131]))
	e = R
a:
	m.G0 = c + 1040
	if e == 0 {
		goto j
	}
	n = b + 8
	p = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(p+-67908586878892801) < 18310926899920143615 {
		goto k
	}
	y = 0
	Fn1725(m, p, y, b+40, b+44, y, b+48)
	a = m.M
	X = int64(*(*int32)(unsafe.Add(a, uint32(n)+36)))
	S = Fn1726(m, p+X, n)
	a = m.M
	if -1 < S {
		z = n
		goto l
	}
k:
	T = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 61
	z = T
l:
	if z != 0 {
		goto m
	}
j:
	D = float64(0)
	if l1 == 0 {
		q = D
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 4412501
	q = D
c:
	m.G0 = b + 64
	return q
m:
	if l1 == 0 {
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if A != 0 {
		goto o
	}
	o = 33562119
p:
	h = 0
q:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o+h))))
	if U != 0 {
		h = h + 1
		goto q
	}
	B = h + 0
	C = 31
	if uint32(B) < uint32(C) {
		goto r
	}
	i = C
s:
	if i == 0 {
		goto t
	}
	base.MemoryCopy(m, l1, o, i)
t:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l1+i))) = uint8(V)
n:
	W = *(*int32)(unsafe.Add(a, uint32(b)+44))
	q = base.F64_mul(base.F64_convert_i32_s(W), float64(1000))
	goto c
e:
	t = 33561477
	goto f
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		goto u
	}
	u = 33561501
v:
	v = u
	goto h
u:
	u = k
	goto v
b:
	N = Fn364(m, d, 44)
	a = m.M
	if N != 0 {
		l = 0
		goto w
	}
	O = Fn364(m, d, 47)
	a = m.M
	l = base.B2i32(O == 0)
w:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[131])) = l
	if g == P {
		e = l
		goto a
	}
	goto i
o:
	o = A
	goto p
r:
	i = B
	goto s
}
func Fn1754(m *base.Module, l0 float64, l1 int32) int32 {
	a := m.M
	var w, b, g, j, x, k, l, n, o, p, d, q, e, y, r, s int32
	var z, A, B, C, h, t, c, u, i, v, f, D int32
	var E float64
	w = m.G0
	b = w - 32
	m.G0 = b
	E = Fn1752(m, l0, b)
	a = m.M
	g = base.I32_trunc_sat_f64_s(base.F64_div(E, float64(60000)))
	if g < 0 {
		goto b
	}
	j = 43
c:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
	x = 10272
	*(*uint16)(unsafe.Add(a, uint32(l1)+5)) = uint16(x)
	k = g >> 31
	l = g ^ k - k
	n = 60
	o = base.I32_div_u_s(l, n)
	p = base.I32_rem_u_s(o, int32(100))
	d = 10
	q = base.I32_div_u_s(p, d)
	e = 48
	y = q | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(y)
	r = l - o*n
	s = base.I32_div_u_s(r&255, d)
	z = s | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+3)) = uint8(z)
	A = p - q*d | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+2)) = uint8(A)
	B = r - s*d | e
	*(*uint8)(unsafe.Add(a, uint32(l1)+4)) = uint8(B)
	C = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if C != 0 {
		goto d
	}
	h = 33561747
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if t != 0 {
		goto f
	}
	f = 7
a:
	D = 41
	*(*uint8)(unsafe.Add(a, uint32(l1+f))) = uint8(D)
	m.G0 = b + 32
	return f + 1
b:
	j = 45
	goto c
f:
	c = 7
	u = t
g:
	*(*uint8)(unsafe.Add(a, uint32(l1+c))) = uint8(u)
	i = c + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(h+c+-6))))
	if v == 0 {
		f = i
		goto a
	}
	if uint32(c) < 45 {
		c = i
		u = v
		goto g
	}
	f = i
	goto a
d:
	h = b
	goto e
}
func Fn1759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var af, e, g, ag, ah, ai, q, aj, i, r, b, ak, al, am, C, D int32
	var E, an, ao, j, ap, aq, ar, as, F, k, s, c, at, au, av, G int32
	var H, I, aw, ax, ay, f, h, az, aA, aB, t, aC, l, u, d, aD int32
	var aE, aF, J, K, L, aG, aH, n, aI, aJ, aK, aL, v int32
	var aM, aN, N, w, aO, aP, O, P, x, Q, y, R, S, o, T, U int64
	var V, aQ, aR, aS, W, z, aT, aU, X, Y, A, Z, B, aa, ab, p int64
	var ac, ad, ae, aV int64
	_, _, _, _, _, _ = ah, ap, as, aA, aI, aL
	if uint32(l0) < 8193 {
		goto f
	}
	af = m.G0
	e = af - 32
	m.G0 = e
	g = l0
d:
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if ag != 0 {
		goto g
	}
	Fn1762(m)
	a = m.M
	goto d
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l0+7)>>3))+uint32(_consts[61]))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(F<<1)+uint32(_consts[3]))))
	s = F * 12
	c = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(at) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = c + k
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto i
	}
	G = au
j:
	if uint32(l1) < 196 {
		goto k
	}
	H = G
l:
	if l1 != 0 {
		goto m
	}
	I = -2
n:
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(c)>>4)))) = uint8(I)
	if l1 != 0 {
		v = c
		goto c
	}
	if k == 0 {
		v = c
		goto c
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ax+c, aw, k)
	return c
o:
	return j
p:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	aQ = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(aQ) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[63]))
	as = Fn1732(m, ar, 33561946, e)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 32
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = b + i
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto r
	}
	C = al
s:
	if uint32(l1) < 196 {
		goto t
	}
	D = C
u:
	if l1 != 0 {
		goto v
	}
	E = -2
w:
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(b)>>4)))) = uint8(E)
	if l1 != 0 {
		j = b
		goto a
	}
	if i == 0 {
		j = b
		goto a
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, ao+b, an, i)
	j = b
	goto a
g:
	ah = 0
	aM = *(*int64)(unsafe.Add(a, _consts[64]))
	aN = *(*int64)(unsafe.Add(a, _consts[65]))
	N = aM + aN
	w = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aO = *(*int64)(unsafe.Add(a, _consts[67]))
	if aO < 51 {
		y = w
		goto x
	}
	aP = *(*int64)(unsafe.Add(a, _consts[68]))
	O = aP << 1
	P = 134217728
	if O < P {
		goto y
	}
	x = P
z:
	if w < x {
		goto A
	}
	Q = w
B:
	y = Q
x:
	R = 134217728
	S = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(S) < uint64(R) {
		goto C
	}
	o = 0
D:
	T = 1048576
	if uint64(T) < uint64(o) {
		goto E
	}
	U = T
F:
	if uint64(o) < uint64(y) {
		goto G
	}
	V = y
H:
	if N < V {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, N)
	a = m.M
I:
	if uint32(g) < 8193 {
		goto J
	}
	ai = Fn1782(m, g, l1)
	a = m.M
	j = ai
	goto a
y:
	x = O
	goto z
A:
	Q = x
	goto B
C:
	o = int64(uint64(R-S) >> 2)
	goto D
E:
	U = o
	goto F
G:
	V = U
	goto H
J:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(g+7)>>3))+uint32(_consts[61]))))
	aj = Fn1780(m, q)
	a = m.M
	if aj == 0 {
		goto p
	}
	i = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	r = q * 12
	b = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	ak = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(ak) <= uint32(b) {
		g = i
		goto d
	}
	goto q
r:
	C = l1
	goto s
t:
	D = l1
	goto u
v:
	E = D
	goto w
c:
	return v
h:
	ay = m.G0
	f = ay - 32
	m.G0 = f
	h = k
e:
	az = *(*int32)(unsafe.Add(a, _consts[8]))
	if az != 0 {
		goto K
	}
	Fn1762(m)
	a = m.M
	goto e
i:
	G = l1
	goto j
k:
	H = l1
	goto l
m:
	I = H
	goto n
L:
	v = n
	goto c
M:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aJ
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	aV = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(aV) >> 20)
	aK = *(*int32)(unsafe.Add(a, _consts[63]))
	aL = Fn1732(m, aK, 33561946, f)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = d + l
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 == 250 {
		goto O
	}
	J = aE
P:
	if uint32(l1) < 196 {
		goto Q
	}
	K = J
R:
	if l1 != 0 {
		goto S
	}
	L = -2
T:
	*(*uint8)(unsafe.Add(a, uint32(aF+int32(uint32(d)>>4)))) = uint8(L)
	if l1 != 0 {
		n = d
		goto b
	}
	if l == 0 {
		n = d
		goto b
	}
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	base.MemoryFill(m, aH+d, aG, l)
	n = d
	goto b
K:
	aA = 0
	aR = *(*int64)(unsafe.Add(a, _consts[64]))
	aS = *(*int64)(unsafe.Add(a, _consts[65]))
	W = aR + aS
	z = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aT = *(*int64)(unsafe.Add(a, _consts[67]))
	if aT < 51 {
		B = z
		goto U
	}
	aU = *(*int64)(unsafe.Add(a, _consts[68]))
	X = aU << 1
	Y = 134217728
	if X < Y {
		goto V
	}
	A = Y
W:
	if z < A {
		goto X
	}
	Z = z
Y:
	B = Z
U:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(ab) < uint64(aa) {
		goto Z
	}
	p = 0
aa:
	ac = 1048576
	if uint64(ac) < uint64(p) {
		goto ab
	}
	ad = ac
ac:
	if uint64(p) < uint64(B) {
		goto ad
	}
	ae = B
ae:
	if W < ae {
		goto af
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, W)
	a = m.M
af:
	if uint32(h) < 8193 {
		goto ag
	}
	aB = Fn1782(m, h, l1)
	a = m.M
	n = aB
	goto b
V:
	A = X
	goto W
X:
	Z = A
	goto Y
Z:
	p = int64(uint64(aa-ab) >> 2)
	goto aa
ab:
	ad = p
	goto ac
ad:
	ae = ad
	goto ae
ag:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[61]))))
	aC = Fn1780(m, t)
	a = m.M
	if aC == 0 {
		goto M
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	u = t * 12
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aD = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aD) <= uint32(d) {
		h = l
		goto e
	}
	goto N
O:
	J = l1
	goto P
Q:
	K = l1
	goto R
S:
	L = K
	goto T
}
func Fn1762(m *base.Module) {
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
		s = Fn1711(m, 33561874, 33, j, r)
		a = m.M
		Fn1730(m)
		a = m.M
		Fn1131(m)
		a = m.M
		Fn1108(m, j)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = 0
		*(*int64)(unsafe.Add(a, _consts[132])) = 134217728
		*(*int32)(unsafe.Add(a, _consts[0])) = f << 16
		p = *(*int32)(unsafe.Add(a, _consts[133]))
		d = (p + 8191) & -8192
		*(*int32)(unsafe.Add(a, _consts[8])) = d
		*(*int32)(unsafe.Add(a, _consts[46])) = d
		g = d + 65536
		if 134217729 <= uint32(g) {
			*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(g&-1048576) + 1048576
			t = *(*int32)(unsafe.Add(a, _consts[63]))
			u = m.G0
			k = 16
			e = u - k
			m.G0 = e
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
			v = Fn1717(m, t, 33561908, b)
			a = m.M
			m.G0 = e + k
			Fn1730(m)
			a = m.M
			Fn1131(m)
			a = m.M
			Fn1108(m, 1)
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
				x = Fn1711(m, 33561834, 39, l, w)
				a = m.M
				Fn1730(m)
				a = m.M
				Fn1131(m)
				a = m.M
				Fn1108(m, l)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				q = 0
				i = 16
				c = h << (uint(i) % 32)
				*(*int32)(unsafe.Add(a, _consts[6])) = c
				*(*int32)(unsafe.Add(a, _consts[10])) = c + 8388608
				*(*int32)(unsafe.Add(a, _consts[9])) = c + 12582912
				*(*int32)(unsafe.Add(a, _consts[96])) = c + 12845056
				*(*int32)(unsafe.Add(a, _consts[101])) = c + 13369344
				m.G0 = b + i
				return
			}
		}
	}
}
func Fn1770(m *base.Module, l0 float64, l1 int32) {
	a := m.M
	var h, c, g, i, d, e, b, j, k, l, f int32
	var n float64
	_ = i
	h = *(*int32)(unsafe.Add(a, _consts[134]))
	if h == 0 {
		Fn1773(m, l0, l1)
		a = m.M
		return
	}
	c = base.I32_trunc_sat_f64_s(l0)
	if c != 0 {
		goto b
	}
	if l1 != 4 {
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1&-129 != 67 {
		goto c
	}
	if uint32(c) < uint32(g) {
		goto a
	}
c:
	if c < 1 {
		goto d
	}
	if !(uint32(c) < uint32(g)) {
	}
d:
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[50]))
	e = *(*int32)(unsafe.Add(a, _consts[49]))
	if e != 16 {
		goto e
	}
	b = d << 4
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[135]))) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = l1
	n = *(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(b)+uint32(_consts[51]))) = l0
	*(*int32)(unsafe.Add(a, _consts[50])) = (d + 1) & 15
	Fn1773(m, n, k)
	a = m.M
	return
a:
	return
e:
	l = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = e + 1
	f = (d + e) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = l1
	*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))) = l0
	goto a
}
func Fn1774(m *base.Module) {
	a := m.M
	var H, I, n, o, p, J, h, f, K, i, d, L, N, O, P, b int32
	var g, Q, e, R, S, T, j, q, U, V, r, W, s, X, c, k int32
	var Y, t, u, Z, v, w, aa, ab, x, l, ac, ad, y, z, ae, A int32
	var af, B, ag, ah, ai, C, aj, D, E, ak, al, am, an, F, G int32
	var ao, ap, aq, ar, as int64
	var at float64
	_, _, _, _ = H, ae, aj, al
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	n = 9
	o = int32(uint32(I) >> (uint(n) % 32))
	p = o & 8388600
	J = *(*int32)(unsafe.Add(a, _consts[46]))
	h = int32(uint32(J) >> (uint(n) % 32))
	if uint32(h) <= uint32(p) {
		goto c
	}
	f = p
g:
	K = *(*int32)(unsafe.Add(a, _consts[9]))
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
	N = *(*int32)(unsafe.Add(a, _consts[9]))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+d))))
	if O == L {
		goto b
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = P
	b = d << 9
	g = b + 512
	Q = *(*int32)(unsafe.Add(a, _consts[96]))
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
	z = *(*int32)(unsafe.Add(a, _consts[47]))
	if z < 1 {
		goto k
	}
	ae = 0
	A = z + -1
	*(*int32)(unsafe.Add(a, _consts[47])) = A
	af = *(*int32)(unsafe.Add(a, _consts[48]))
	B = af + A<<3
	ag = *(*int32)(unsafe.Add(a, uint32(B)))
	ah = *(*int32)(unsafe.Add(a, uint32(B)+4))
	Fn1772(m, ag, ah)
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
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(l) < uint32(ac) {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, _consts[10]))
	y = ad + int32(uint32(l)>>5)
	ar = *(*int64)(unsafe.Add(a, uint32(y)))
	as = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if ar&(as^-1)&1 == 0 {
		goto a
	}
l:
	Fn1825(m, l, b, g)
	a = m.M
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+e*12)+8))
	x = ab
	goto e
i:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[101]))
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
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	c = s
	k = X
n:
	if uint32(c) < uint32(k) {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	t = int32(uint32(c) >> 5)
	u = Y + t&134217472 + t&224
	ap = *(*int64)(unsafe.Add(a, uint32(u)))
	aq = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ap&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aq^-1) == 0 {
		v = k
		goto p
	}
o:
	Fn1825(m, c, b, g)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, _consts[8]))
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
	am = *(*int32)(unsafe.Add(a, _consts[9]))
	an = *(*int32)(unsafe.Add(a, _consts[136]))
	*(*uint8)(unsafe.Add(a, uint32(am+d))) = uint8(an)
	goto b
k:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[49]))
	if C == ai {
		goto f
	}
	aj = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = C + -1
	D = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, _consts[50])) = (D + 1) & 15
	E = D << 4
	at = *(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[51])))
	ak = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52])))
	Fn1773(m, at, ak)
	a = m.M
	goto a
	goto f
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, h, s, t, c, i, j, k, e, u, v, b, l, n, f, o int32
	var p, d int32
	var w, q, x, y, r int64
	g = int32(uint32(l0) >> 4)
	h = l1 << 1
	if 23 < uint32(l1+-32) {
		goto b
	}
	if uint32(l3) <= uint32(l2) {
		d = l2
		goto a
	}
	s = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[3]))))
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	c = l2
c:
	i = g + c
	j = 1
	k = int32(uint32(i) >> (uint(j) % 32))
	w = *(*int64)(unsafe.Add(a, uint32(t+k&2147483392+k&224)))
	if base.I32_wrap_i64(int64(uint64(w)>>(uint(base.I64_extend_i32_u(i))%64)))&j == l4 {
		d = c
		goto a
	}
	e = c + int32(uint32(s)>>4)
	if uint32(e) < uint32(l3) {
		c = e
		goto c
	}
	d = e
a:
	return d
b:
	if !(uint32(l2) < uint32(l3)) {
		return l3
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(h)+uint32(_consts[137]))))
	if l4 != 0 {
		goto d
	}
	q = -1
e:
	v = *(*int32)(unsafe.Add(a, _consts[10]))
	b = l2 & -64
	l = l2
f:
	x = *(*int64)(unsafe.Add(a, uint32(u<<3+33716352+int32(uint32(b)>>3))))
	n = int32(uint32(g+b) >> 1)
	y = *(*int64)(unsafe.Add(a, uint32(v+n&2147483392+n&224)))
	r = x & (int64(-1) << (uint(base.I64_extend_i32_u(l)) % 64)) & (y ^ q)
	if r != 0 {
		goto g
	}
	f = b + 64
	if uint32(f) < uint32(l3) {
		b = f
		l = f
		goto f
	}
	return l3
d:
	q = 0
	goto e
g:
	o = base.I32_wrap_i64(base.I64_ctz(r)) + b
	if uint32(o) < uint32(l3) {
		goto h
	}
	p = l3
i:
	d = p
	goto a
h:
	p = o
	goto i
}
func Fn1779(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	e = ae + l1*12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = l0 << (uint(z) % 32)
	b = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))))
	A = int32(uint32(i) >> 4)
	if 23 < uint32(l0+-32) {
		goto e
	}
	if uint32(b) <= uint32(c) {
		l = c
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
	ag = *(*int32)(unsafe.Add(a, _consts[10]))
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
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[3]))))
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
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[3]))))
	al = *(*int32)(unsafe.Add(a, _consts[10]))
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
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[139]))) = V
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4]))) = V
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5]))) = p<<(uint(U)%32) + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if W&1 != 0 {
		aa = z
		goto i
	}
	X = 1
	ao = W | X
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ao)
	ap = 0
	Y = *(*int32)(unsafe.Add(a, _consts[140]))
	q = *(*int32)(unsafe.Add(a, _consts[141]))
	aq = *(*int32)(unsafe.Add(a, _consts[142]))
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
	*(*int32)(unsafe.Add(a, _consts[142])) = w
	ar = 0
	x = Fn386(m, Y, w<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[140])) = x
	if x == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[141]))
	y = as
	Z = x
j:
	*(*int32)(unsafe.Add(a, _consts[141])) = y + 1
	*(*int32)(unsafe.Add(a, uint32(Z+y<<2))) = l1
	aa = X
i:
	return aa
e:
	if !(uint32(c) < uint32(b)) {
		g = b
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[137]))))
	ai = *(*int32)(unsafe.Add(a, _consts[10]))
	f = c & -64
	E = c
n:
	au = *(*int64)(unsafe.Add(a, uint32(ah<<3+33716352+int32(uint32(f)>>3))))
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
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[137]))))
	an = *(*int32)(unsafe.Add(a, _consts[10]))
	h = d & -64
	Q = d
r:
	ax = *(*int64)(unsafe.Add(a, uint32(am<<3+33716352+int32(uint32(h)>>3))))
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
func Fn1784(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, k, e, l, f, g, n, o, p, h, i, q, c, r, s, t int32
	var d, u, v, j, w, x int32
	var y, z int64
	b = l1
	if l0 == 0 {
		goto a
	}
	k = 0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	if e == k {
		goto a
	}
	if uint32(l0) < uint32(e) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	f = int32(uint32(l0) >> 5)
	g = l + f&134217472 + f&224
	y = *(*int64)(unsafe.Add(a, uint32(g)))
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(z^-1) == 0 {
		goto d
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(l0)>>9)))) = uint8(o)
d:
	if b < 1 {
		goto a
	}
	if uint32(b+-196) < 52 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	h = p + int32(uint32(l0)>>4)
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i == b&255 {
		goto a
	}
	if i == 246 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, _consts[96]))
	c = int32(uint32(l0) >> 13)
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+c))))
	switch r + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
b:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(b)
	goto a
f:
	if l0&8191 != 0 {
		goto a
	}
	goto b
e:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	d = t + c*12
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if u&8 == s {
		j = c
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = v
g:
	w = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	x = base.I32_rem_u_s(l0-j<<13, w)
	if x == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1785(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, e, f, q, r, g, s, h, i, t, u, v, j, k int32
	var w, c, x, y, z, d, A, B, l, C, D, E int32
	var F, n, G, H, I int64
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == o {
		goto a
	}
	if l1&15 != 0 {
		goto b
	}
	if uint32(l1) < uint32(b) {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	e = int32(uint32(l1) >> 5)
	f = p + e&134217472 + e&224
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	n = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l1)>>4))) % 64)
	if F&n == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if G&n == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[9]))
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
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	h = int32(uint32(l0) >> 5)
	i = s + h&134217472 + h&224
	H = *(*int64)(unsafe.Add(a, uint32(i)))
	I = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if H&(int64(1)<<(uint(base.I64_extend_i32_u(g))%64))&(I^-1) == 0 {
		goto e
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t+int32(uint32(l0)>>9)))) = uint8(u)
e:
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	j = v + g
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if k == 72 {
		goto a
	}
	if k == 246 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[96]))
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
	z = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn1786(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, k, d, l, n, o, e, p, q, h, r, s, t, u, v int32
	var w, b, x, f, y, z, A, g, B, C, i, D, E, F, G int32
	_ = t
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c == j {
		goto a
	}
	if l1 < 1 {
		b = c
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[96]))
	d = int32(uint32(l1) >> 13)
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k+d))))
	switch l + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
		b = c
	}
b:
	if uint32(l0) < uint32(b) {
		goto a
	}
	if l0 < 1 {
		goto a
	}
	if b == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[96]))
	f = int32(uint32(l0) >> 13)
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x+f))))
	switch y + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
a:
	return
c:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = 250
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(l1)>>4)))) = uint8(v)
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	b = w
	goto b
f:
	if l1&8191 != 0 {
		b = c
		goto b
	}
	goto c
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[101]))
	e = o + d*12
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if p&8 == n {
		h = d
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	h = q
i:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	s = base.I32_rem_u_s(l1-h<<13, r)
	if s == 0 {
		goto c
	}
	b = c
	goto b
d:
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = 254
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(l0)>>4)))) = uint8(G)
	goto a
h:
	if l0&8191 != 0 {
		goto a
	}
	goto d
g:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[101]))
	g = A + f*12
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if B&8 == z {
		i = f
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+8))
	i = C
j:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	E = base.I32_rem_u_s(l0-i<<13, D)
	if E == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn1788(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, g, h, c, n, o, i, d, p, e, q, r, s, t, u, f int32
	var j, b int32
	var v, k, w int64
	l = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	h = g + l0
	c = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if c < 1 {
		b = l
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[10]))
	i = int32(uint32(c) >> 5)
	v = *(*int64)(unsafe.Add(a, uint32(o+i&67108608+i&224)))
	if int64(uint64(v)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		b = n
		goto a
	}
	d = 0
	p = *(*int32)(unsafe.Add(a, _consts[96]))
	e = int32(uint32(c) >> 13)
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+e))))
	switch q + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
		b = d
	}
a:
	return b
b:
	if uint32(f) < 80 {
		b = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+c)+19)))
	if j&224 != 160 {
		b = d
		goto a
	}
	k = base.I64_extend_i32_u(j & 31)
	w = int64(*(*uint32)(unsafe.Add(a, uint32(h))))
	b = base.B2i32(uint64(w) <= uint64(int64(1)<<(uint(k)%64))) & base.B2i32(uint64(int64(20)<<(uint(k)%64)) <= uint64(base.I64_extend_i32_u(f)))
	goto a
d:
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	u = *(*int32)(unsafe.Add(a, uint32(t+e*12)+8))
	f = u << 13
	goto b
c:
	r = *(*int32)(unsafe.Add(a, _consts[101]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(r+e*12))))
	f = s
	goto b
}
func Fn1794(m *base.Module) {
	a := m.M
	var O, e, f, g, c, j, P, d, p, q, k, Q, r, s, t, l int32
	var u, b, R, v, n, w, x, y, z, A, B, C, D, h, o, E int32
	var F, S, G, H, I, T int32
	var J, i, K, L, U, V, N int64
	_ = O
	O = 0
	e = *(*int32)(unsafe.Add(a, _consts[143]))
	f = *(*int32)(unsafe.Add(a, _consts[144]))
	if f != 0 {
		goto d
	}
	g = 1024
e:
	J = base.I64_extend_i32_u(g) * base.I64_extend_i32_u(int32(8))
	if base.I32_wrap_i64(int64(uint64(J)>>32)) != 0 {
		goto f
	}
	c = base.I32_wrap_i64(J)
	j = Fn384(m, c+16, 4)
	a = m.M
	if j != 0 {
		goto g
	}
f:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[23])) = 48
	b = P
a:
	if b == 0 {
		goto h
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = g
	*(*int32)(unsafe.Add(a, _consts[143])) = b
	if e == R {
		goto b
	}
	if f < 1 {
		goto i
	}
	v = g + -1
	n = 0
j:
	i = *(*int64)(unsafe.Add(a, uint32(e+n<<3)))
	if i == 0 {
		goto k
	}
	K = 33
	L = (int64(uint64(i)>>(uint(K)%64)) ^ i) * -49064778989728563
	w = v & base.I32_wrap_i64(int64(uint64(L)>>(uint(K)%64))^L)
	x = b + w<<3
	U = *(*int64)(unsafe.Add(a, uint32(x)))
	if U == 0 {
		B = x
		goto l
	}
	y = w
m:
	z = (y + 1) & v
	A = b + z<<3
	V = *(*int64)(unsafe.Add(a, uint32(A)))
	if V != 0 {
		y = z
		goto m
	}
	B = A
l:
	*(*int64)(unsafe.Add(a, uint32(B))) = i
k:
	C = n + 1
	if C != f {
		n = C
		goto j
	}
i:
	if e == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(e+-8)))
	D = int32(1) << (uint(base.I32_wrap_i64(N)) % 32)
	h = e - D
	o = int32(int64(base.I32_wrap_i64(int64(uint64(N)>>5))) + int64(D))
	if 32768 < uint32(o+4) {
		goto n
	}
	E = 32 - base.I32_clz(o+3)
	F = E & 65535 << 2
	S = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(E)&65535)%64))+-4))) = S
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[24]))) = h
b:
	return
h:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = f << 1
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(c)<<5 | 4
	d = j + 16
	if c == 0 {
		b = d
		goto a
	}
	p = c & 7
	if p == 0 {
		t = d
		goto o
	}
	q = p
	k = d
p:
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(Q)
	r = k + 1
	s = q + -1
	if s != 0 {
		q = s
		k = r
		goto p
	}
	t = r
o:
	if uint32(c) < 8 {
		b = d
		goto a
	}
	l = t
q:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	u = l + 8
	if u != d+c {
		l = u
		goto q
	}
	b = d
	goto a
c:
	goto b
n:
	G = 16
	H = 32 - base.I32_clz(int32(uint32(o+65543)>>(uint(G)%32))+-1)
	I = H & 65535 << 2
	T = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(H)&65535)%64))<<(uint(G)%32)+-4))) = T
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21]))) = h
	goto c
}
func Fn1795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, b, k, l, n, o, p, T, U, g, c, d, e, V, q, h int32
	var r, s, t, u, v, w, x, W, y, z, A, B, C, D, E, F int32
	var G, X, Y, H int32
	var i, I, J, K, L, N, f, O, P, Z, aa, j, Q, R, ab, ac int64
	_, _ = U, X
	S = 0
	b = *(*int32)(unsafe.Add(a, _consts[144]))
	if b == S {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[143]))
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
	T = *(*int32)(unsafe.Add(a, _consts[145]))
	if T<<1 < b {
		y = b
		goto d
	}
	U = 0
	g = *(*int32)(unsafe.Add(a, _consts[143]))
	c = *(*int32)(unsafe.Add(a, _consts[144]))
	if c != 0 {
		goto e
	}
	d = 1024
f:
	e = Fn387(m, d, 8)
	a = m.M
	if e == 0 {
		goto g
	}
	V = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = d
	*(*int32)(unsafe.Add(a, _consts[143])) = e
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
	Fn385(m, g)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, _consts[144]))
	y = W
d:
	z = *(*int32)(unsafe.Add(a, _consts[143]))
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
	Y = *(*int32)(unsafe.Add(a, _consts[145]))
	H = 1
	*(*int32)(unsafe.Add(a, _consts[145])) = Y + H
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
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	d = c << 1
	goto f
}
func Fn1796(m *base.Module, l0 float64, l1 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(x) <= uint32(c) {
		goto b
	}
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[144]))
	if h == g {
		b = g
		goto a
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[143]))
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
	y = *(*int32)(unsafe.Add(a, _consts[10]))
	e = y + int32(uint32(c)>>5)&134217696
	B = *(*int64)(unsafe.Add(a, uint32(e)))
	p = int32(uint32(c) >> 4)
	w = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if B&w == 0 {
		b = 0
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[146]))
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
func Fn1801(m *base.Module) {
	a := m.M
	var z, c, d, A, h, s, B, k, l, e, C, D, E, n, F, G int32
	var o, H, I, J, K, b, t, u, p, i, L, N, O, P, Q, R int32
	var S, q, T, U, V, r, W, X, v, Y, Z, aa, ab, w, ac int32
	var f, ad, x, ae, g, af, ag, y int64
	var j, ah float64
	_, _ = B, H
	z = m.G0
	c = z - 16
	m.G0 = c
	f = *(*int64)(unsafe.Add(a, _consts[102]))
	if uint64(f) < 18444492273895866368 {
		goto b
	}
	if f&4398046511104 == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(f)), float64(2.251799813685248e+15))
	ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
	x = ad
h:
	d = base.I32_wrap_i64(x)
	if uint32(d) < 3 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, _consts[134]))
	if A != 0 {
		goto i
	}
	Fn1773(m, j, d)
	a = m.M
b:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[97]))
	if G == F {
		goto j
	}
	o = 0
k:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[100]))
	J = *(*int32)(unsafe.Add(a, _consts[98]))
	K = *(*int32)(unsafe.Add(a, _consts[99]))
	b = *(*int32)(unsafe.Add(a, uint32(I+(J+-1)&(o+K)<<2)))
	if b < 1 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = int32(uint32(b) >> 5)
	ae = *(*int64)(unsafe.Add(a, uint32(t+u&67108608+u&224)))
	p = int32(uint32(b) >> 4)
	g = int64(1) << (uint(base.I64_extend_i32_u(p)) % 64)
	if ae&g == 0 {
		goto c
	}
	i = t + int32(uint32(b)>>8)&8388604<<3
	af = *(*int64)(unsafe.Add(a, uint32(i)))
	if af&g == 0 {
		goto d
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[146]))
	if N == L {
		goto l
	}
	ag = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if ag&g == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
l:
	y = *(*int64)(unsafe.Add(a, uint32(i)+8))
	if y&g != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = y | g
m:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[8]))
	if R == Q {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, _consts[96]))
	q = int32(uint32(b) >> 13)
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+q))))
	switch T + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	Fn1800(m, b)
	a = m.M
c:
	w = o + 1
	ac = *(*int32)(unsafe.Add(a, _consts[97]))
	if uint32(w) < uint32(ac) {
		o = w
		goto k
	}
j:
	m.G0 = c + 16
	return
g:
	*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_convert_i32_u(base.I32_wrap_i64(f))
	x = int64(uint64(f)>>43) & 255
	goto h
i:
	h = base.I32_trunc_sat_f64_s(j)
	if h != 0 {
		goto p
	}
	if d != 4 {
		goto e
	}
p:
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if d&-129 != 67 {
		goto q
	}
	if uint32(h) < uint32(s) {
		goto e
	}
q:
	if h < 1 {
		goto r
	}
	if !(uint32(h) < uint32(s)) {
	}
r:
	B = 0
	k = *(*int32)(unsafe.Add(a, _consts[50]))
	l = *(*int32)(unsafe.Add(a, _consts[49]))
	if l != 16 {
		goto s
	}
	e = k << 4
	C = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = d
	ah = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = j
	*(*int32)(unsafe.Add(a, _consts[50])) = (k + 1) & 15
	Fn1773(m, ah, D)
	a = m.M
	goto b
e:
	goto b
s:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = l + 1
	n = (k + l) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[135]))) = E
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[52]))) = d
	*(*float64)(unsafe.Add(a, uint32(n)+uint32(_consts[51]))) = j
	goto e
d:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+p))))
	if P == 248 {
		goto c
	}
	goto m
f:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = 248
	*(*uint8)(unsafe.Add(a, uint32(aa+p))) = uint8(ab)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto f
n:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[101]))
	r = V + q*12
	W = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if W&8 == U {
		v = q
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(r)+8))
	v = X
t:
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	Z = base.I32_rem_u_s(b-v<<13, Y)
	if Z == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn1804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, g, h, F, l, n, G, H, o, I, J, p, K, q, r, b int32
	var U, V, L, N, O, s, W, t, X, Y, u, v, c, Z, aa, ab int32
	var w, x, ac, y, ad, ae, z, A, d, af, ag, ah, B, ai, i, P int32
	var aj, C, D, e, ak, al, am, E, Q, R, S int32
	var j, an, k, ao, f, ap float64
	_, _, _ = Y, ae, aj
	if uint32(l2) <= uint32(l1) {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	g = l1
f:
	h = g & 7
	F = g & -8
	l = F + 8
	if uint32(l2) < uint32(l) {
		goto g
	}
	n = l
h:
	G = n - F
	if uint32(G) <= uint32(h) {
		goto i
	}
	H = 3
	o = int32(uint32(g)>>(uint(H)%32)) * 72
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	J = h << (uint(H) % 32)
	p = I + l0 + h
	K = h
	q = I + (l0 + 8) + J
	r = l0 + J
j:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	if uint32(b) < 3 {
		goto a
	}
	if b != 255 {
		goto k
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	L = V + o + r
	N = *(*int32)(unsafe.Add(a, uint32(L+12)))
	O = *(*int32)(unsafe.Add(a, uint32(L+8)))
	if O == U {
		goto b
	}
	j = base.F64_convert_i32_u(O)
	s = 6
	W = *(*int32)(unsafe.Add(a, _consts[134]))
	if W != 0 {
		goto l
	}
	Fn1773(m, j, s)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	k = base.F64_convert_i32_u(N)
	x = 6
	ac = *(*int32)(unsafe.Add(a, _consts[134]))
	if ac != 0 {
		goto m
	}
	Fn1773(m, k, x)
	a = m.M
a:
	Q = 1
	R = 8
	S = K + Q
	if uint32(S) < uint32(G) {
		p = p + Q
		K = S
		q = q + R
		r = r + R
		goto j
	}
i:
	if uint32(l) < uint32(l2) {
		g = n
		goto f
	}
e:
	return
g:
	n = l2
	goto h
k:
	f = *(*float64)(unsafe.Add(a, uint32(q+o)))
	if b&127 != 67 {
		goto n
	}
	if uint32(base.I32_trunc_sat_f64_u(f)) < uint32(T) {
		goto a
	}
n:
	ai = *(*int32)(unsafe.Add(a, _consts[134]))
	if ai != 0 {
		goto o
	}
	Fn1773(m, f, b)
	a = m.M
d:
	goto a
l:
	t = base.I32_trunc_sat_f64_s(j)
	if t != 0 {
		goto p
	}
q:
	goto b
p:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	if t < 1 {
		goto r
	}
	if !(uint32(t) < uint32(X)) {
	}
r:
	Y = 0
	u = *(*int32)(unsafe.Add(a, _consts[50]))
	v = *(*int32)(unsafe.Add(a, _consts[49]))
	if v == 16 {
		c = u << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = s
		an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = j
		*(*int32)(unsafe.Add(a, _consts[50])) = (u + 1) & 15
		Fn1773(m, an, aa)
		a = m.M
		goto b
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = v + 1
	w = (u + v) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[135]))) = ab
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52]))) = s
	*(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[51]))) = j
	goto q
m:
	y = base.I32_trunc_sat_f64_s(k)
	if y != 0 {
		goto s
	}
t:
	goto a
s:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	if y < 1 {
		goto u
	}
	if !(uint32(y) < uint32(ad)) {
	}
u:
	ae = 0
	z = *(*int32)(unsafe.Add(a, _consts[50]))
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	if A == 16 {
		d = z << 4
		af = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = af
		ag = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = x
		ao = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = k
		*(*int32)(unsafe.Add(a, _consts[50])) = (z + 1) & 15
		Fn1773(m, ao, ag)
		a = m.M
		goto a
	}
	ah = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = A + 1
	B = (z + A) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[135]))) = ah
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[52]))) = x
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[51]))) = k
	goto t
o:
	i = base.I32_trunc_sat_f64_s(f)
	if i != 0 {
		goto v
	}
	if b != 4 {
		goto c
	}
v:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if b&-129 != 67 {
		goto w
	}
	if uint32(i) < uint32(P) {
		goto c
	}
w:
	if i < 1 {
		goto x
	}
	if !(uint32(i) < uint32(P)) {
	}
x:
	aj = 0
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	if D != 16 {
		goto y
	}
	e = C << 4
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = b
	ap = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = f
	*(*int32)(unsafe.Add(a, _consts[50])) = (C + 1) & 15
	Fn1773(m, ap, al)
	a = m.M
	goto d
c:
	goto d
y:
	am = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135]))) = am
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52]))) = b
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[51]))) = f
	goto c
}
func Fn1805(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, I, R, q, J, K, S, b, T, j, L, U, r, s, d, V int32
	var W, X, t, Y, u, e, Z, N, O, v, aa, w, ab, ac, x, y int32
	var f, ad, ae, af, z, A, ag, B, ah, ai, C, D, g, aj, ak, al int32
	var E, c, am, k, P, an, F, G, h, ao, ap, aq, H, Q int32
	var l, ar, n, as, o, at, p, au float64
	_, _, _, _, _ = R, U, ac, ai, an
	if uint32(l2) <= uint32(l1) {
		goto h
	}
	i = l0 + l1*20
	I = l2 - l1
i:
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	J = q + i
	K = *(*int32)(unsafe.Add(a, uint32(J+4)))
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(K) < uint32(S) {
		u = q
		goto e
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(J+18))))
	if uint32(b) < 3 {
		u = q
		goto e
	}
	l = base.F64_convert_i32_u(K)
	T = *(*int32)(unsafe.Add(a, _consts[134]))
	if T != 0 {
		goto j
	}
	Fn1773(m, l, b)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	u = Y
e:
	e = u + i
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e+16))))
	if Z&1 == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(e+12)))
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if O == 0 {
		goto b
	}
	n = base.F64_convert_i32_u(O)
	v = 6
	aa = *(*int32)(unsafe.Add(a, _consts[134]))
	if aa != 0 {
		goto l
	}
	Fn1773(m, n, v)
	a = m.M
b:
	if N == 0 {
		goto a
	}
	o = base.F64_convert_i32_u(N)
	A = 6
	ag = *(*int32)(unsafe.Add(a, _consts[134]))
	if ag != 0 {
		goto m
	}
	Fn1773(m, o, A)
	a = m.M
a:
	Q = I + -1
	if Q != 0 {
		i = i + 20
		I = Q
		goto i
	}
h:
	return
j:
	j = base.I32_trunc_sat_f64_s(l)
	if j != 0 {
		goto n
	}
	if b != 4 {
		goto c
	}
n:
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	if b&-129 != 67 {
		goto o
	}
	if uint32(j) < uint32(L) {
		goto c
	}
o:
	if j < 1 {
		goto p
	}
	if !(uint32(j) < uint32(L)) {
	}
p:
	U = 0
	r = *(*int32)(unsafe.Add(a, _consts[50]))
	s = *(*int32)(unsafe.Add(a, _consts[49]))
	if s != 16 {
		goto q
	}
	d = r << 4
	V = 0
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = b
	ar = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = l
	*(*int32)(unsafe.Add(a, _consts[50])) = (r + 1) & 15
	Fn1773(m, ar, W)
	a = m.M
	goto f
c:
	goto f
q:
	X = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = s + 1
	t = (r + s) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[135]))) = X
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[52]))) = b
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[51]))) = l
	goto c
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e+17))))
	if uint32(c) < 3 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(e+8)))
	am = *(*int32)(unsafe.Add(a, _consts[134]))
	if am != 0 {
		goto r
	}
	Fn1773(m, p, c)
	a = m.M
g:
	goto a
l:
	w = base.I32_trunc_sat_f64_s(n)
	if w != 0 {
		goto s
	}
t:
	goto b
s:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	if w < 1 {
		goto u
	}
	if !(uint32(w) < uint32(ab)) {
	}
u:
	ac = 0
	x = *(*int32)(unsafe.Add(a, _consts[50]))
	y = *(*int32)(unsafe.Add(a, _consts[49]))
	if y == 16 {
		f = x << 4
		ad = 0
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = ad
		ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = v
		as = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
		*(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[51]))) = n
		*(*int32)(unsafe.Add(a, _consts[50])) = (x + 1) & 15
		Fn1773(m, as, ae)
		a = m.M
		goto b
	}
	af = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = y + 1
	z = (x + y) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[135]))) = af
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[52]))) = v
	*(*float64)(unsafe.Add(a, uint32(z)+uint32(_consts[51]))) = n
	goto t
m:
	B = base.I32_trunc_sat_f64_s(o)
	if B != 0 {
		goto v
	}
w:
	goto a
v:
	ah = *(*int32)(unsafe.Add(a, _consts[8]))
	if B < 1 {
		goto x
	}
	if !(uint32(B) < uint32(ah)) {
	}
x:
	ai = 0
	C = *(*int32)(unsafe.Add(a, _consts[50]))
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	if D == 16 {
		g = C << 4
		aj = 0
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[135]))) = aj
		ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))) = A
		at = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[51])))
		*(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[51]))) = o
		*(*int32)(unsafe.Add(a, _consts[50])) = (C + 1) & 15
		Fn1773(m, at, ak)
		a = m.M
		goto a
	}
	al = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = D + 1
	E = (C + D) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[135]))) = al
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[52]))) = A
	*(*float64)(unsafe.Add(a, uint32(E)+uint32(_consts[51]))) = o
	goto w
r:
	k = base.I32_trunc_sat_f64_s(p)
	if k != 0 {
		goto y
	}
	if c != 4 {
		goto d
	}
y:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	if c&-129 != 67 {
		goto z
	}
	if uint32(k) < uint32(P) {
		goto d
	}
z:
	if k < 1 {
		goto A
	}
	if !(uint32(k) < uint32(P)) {
	}
A:
	an = 0
	F = *(*int32)(unsafe.Add(a, _consts[50]))
	G = *(*int32)(unsafe.Add(a, _consts[49]))
	if G != 16 {
		goto B
	}
	h = F << 4
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[135]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52]))) = c
	au = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[51])))
	*(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[51]))) = p
	*(*int32)(unsafe.Add(a, _consts[50])) = (F + 1) & 15
	Fn1773(m, au, ap)
	a = m.M
	goto g
d:
	goto g
B:
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[135]))) = aq
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[52]))) = c
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[51]))) = p
	goto d
}
func Fn1812(m *base.Module, l0 int32) {
	a := m.M
	var b, K, B, L, N, O, n, P, f, C, Q, o, p, c, R, S int32
	var T, q, U, V, W, r, X, g, D, Y, s, t, d, Z, aa, ab int32
	var u, E, F, v, ac, h, ad, ae, G, w, af, x, ag, ah, y, z int32
	var e, ai, aj, ak, A, al, H, I int32
	var am, an, i, ao, J int64
	var j, ap, k, aq, l, ar float64
	_, _, _, _, _ = L, Q, U, Y, ah
	if l0 < 1 {
		goto b
	}
	b = l0
h:
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	B = int32(uint32(b) >> 5)
	am = *(*int64)(unsafe.Add(a, uint32(K+B&67108608+B&224)))
	if int64(uint64(am)>>(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&1 == 0 {
		goto b
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*int32)(unsafe.Add(a, uint32(N+b)+4))
	j = base.F64_convert_i32_u(O)
	n = 195
	P = *(*int32)(unsafe.Add(a, _consts[134]))
	if P != 0 {
		goto i
	}
	Fn1773(m, j, n)
	a = m.M
c:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*int32)(unsafe.Add(a, uint32(V+b)+8))
	k = base.F64_convert_i32_u(W)
	r = 195
	X = *(*int32)(unsafe.Add(a, _consts[134]))
	if X != 0 {
		goto j
	}
	Fn1773(m, k, r)
	a = m.M
d:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = E + b
	v = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if v < 1 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, _consts[10]))
	h = ac + int32(uint32(v)>>5)&67108832
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(v)>>4))) % 64)
	if an&i == 0 {
		goto a
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[146]))
	if ae == ad {
		goto k
	}
	ao = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if ao&i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
k:
	J = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if J&i != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = J | i
a:
	G = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if G == 0 {
		H = E
		goto l
	}
	l = base.F64_convert_i32_s(G)
	w = 72
	af = *(*int32)(unsafe.Add(a, _consts[134]))
	if af != 0 {
		goto m
	}
	Fn1773(m, l, w)
	a = m.M
e:
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	H = al
l:
	I = *(*int32)(unsafe.Add(a, uint32(H+b)))
	if 0 < I {
		b = I
		goto h
	}
b:
	return
i:
	f = base.I32_trunc_sat_f64_s(j)
	if f != 0 {
		goto n
	}
f:
	goto c
n:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(f) < uint32(C) {
		goto f
	}
	if f < 1 {
		goto o
	}
	if !(uint32(f) < uint32(C)) {
	}
o:
	Q = 0
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	p = *(*int32)(unsafe.Add(a, _consts[49]))
	if p == 16 {
		c = o << 4
		R = 0
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = R
		S = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = n
		ap = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
		*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = j
		*(*int32)(unsafe.Add(a, _consts[50])) = (o + 1) & 15
		Fn1773(m, ap, S)
		a = m.M
		goto c
	}
	T = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = p + 1
	q = (o + p) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[135]))) = T
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[52]))) = n
	*(*float64)(unsafe.Add(a, uint32(q)+uint32(_consts[51]))) = j
	goto f
j:
	g = base.I32_trunc_sat_f64_s(k)
	if g != 0 {
		goto p
	}
g:
	goto d
p:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(g) < uint32(D) {
		goto g
	}
	if g < 1 {
		goto q
	}
	if !(uint32(g) < uint32(D)) {
	}
q:
	Y = 0
	s = *(*int32)(unsafe.Add(a, _consts[50]))
	t = *(*int32)(unsafe.Add(a, _consts[49]))
	if t == 16 {
		d = s << 4
		Z = 0
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = Z
		aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[52]))) = r
		aq = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51])))
		*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[51]))) = k
		*(*int32)(unsafe.Add(a, _consts[50])) = (s + 1) & 15
		Fn1773(m, aq, aa)
		a = m.M
		goto d
	}
	ab = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = t + 1
	u = (s + t) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[135]))) = ab
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[52]))) = r
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[51]))) = k
	goto g
m:
	x = base.I32_trunc_sat_f64_s(l)
	if x != 0 {
		goto r
	}
s:
	goto e
r:
	ag = *(*int32)(unsafe.Add(a, _consts[8]))
	if x < 1 {
		goto t
	}
	if !(uint32(x) < uint32(ag)) {
	}
t:
	ah = 0
	y = *(*int32)(unsafe.Add(a, _consts[50]))
	z = *(*int32)(unsafe.Add(a, _consts[49]))
	if z == 16 {
		e = y << 4
		ai = 0
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135]))) = ai
		aj = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52]))) = w
		ar = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
		*(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[51]))) = l
		*(*int32)(unsafe.Add(a, _consts[50])) = (y + 1) & 15
		Fn1773(m, ar, aj)
		a = m.M
		goto e
	}
	ak = 0
	*(*int32)(unsafe.Add(a, _consts[49])) = z + 1
	A = (y + z) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[135]))) = ak
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52]))) = w
	*(*float64)(unsafe.Add(a, uint32(A)+uint32(_consts[51]))) = l
	goto s
}
func Fn1813(m *base.Module, l0 int32) {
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
	A = *(*int32)(unsafe.Add(a, _consts[10]))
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
	C = *(*int32)(unsafe.Add(a, _consts[146]))
	if C == B {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if ag&f == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
h:
	y = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if y&f != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = y | f
c:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	if E == D {
		e = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[96]))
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
	U = *(*int32)(unsafe.Add(a, _consts[10]))
	r = int32(uint32(d) >> 5)
	ah = *(*int64)(unsafe.Add(a, uint32(U+r&67108608+r&224)))
	if int64(uint64(ah)>>(uint(base.I64_extend_i32_u(int32(uint32(d)>>4)))%64))&1 == 0 {
		goto e
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(W+d)+4))
	s = 195
	Fn1770(m, base.F64_convert_i32_u(X), s)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+d)+8))
	Fn1770(m, base.F64_convert_i32_u(Z), s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	u = t + d
	l = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if l < 1 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[10]))
	h = aa + int32(uint32(l)>>5)&67108832
	ai = *(*int64)(unsafe.Add(a, uint32(h)))
	i = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(l)>>4))) % 64)
	if ai&i == 0 {
		goto b
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[146]))
	if ac == ab {
		goto l
	}
	aj = *(*int64)(unsafe.Add(a, uint32(h)+16))
	if aj&i == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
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
	Fn1770(m, base.F64_convert_i32_s(v), 72)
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
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = 253
	*(*uint8)(unsafe.Add(a, uint32(P+o))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, _consts[10]))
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
	I = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn1815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, k, e, g, h, i, b, l, c, n, o int32
	var p, d, q, j int64
	if l0 == 0 {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		return f
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	e = k + l0
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(g) < uint32(h) {
		goto b
	}
	i = h
c:
	b = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if b == l0+16 {
		goto a
	}
	if b < 1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	c = l + int32(uint32(b)>>5)&67108832
	p = *(*int64)(unsafe.Add(a, uint32(c)))
	d = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(b)>>4))) % 64)
	if p&d == 0 {
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[146]))
	if o == n {
		goto d
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if q&d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[136])) = 1
d:
	j = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if j&d != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = j | d
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	return b
b:
	i = g
	goto c
}
func Fn1819(m *base.Module, l0 int32) {
	a := m.M
	var l, f, g, n, h, o, i, b, p, c, q, d, r, s, t, j int32
	var e, k int32
	var u int64
	_, _, _ = l, o, r
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	g = f + l0
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	h = *(*int32)(unsafe.Add(a, _consts[54]))
	if n == h {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = h
	o = 0
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	b = *(*int32)(unsafe.Add(a, _consts[55]))
	p = *(*int32)(unsafe.Add(a, _consts[120]))
	if b != p {
		j = f
		e = b
		k = i
		goto b
	}
	if b != 0 {
		goto c
	}
	c = 64
d:
	*(*int32)(unsafe.Add(a, _consts[120])) = c
	q = 0
	d = Fn386(m, i, c<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[119])) = d
	if d == q {
		goto e
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[55]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	j = t
	e = s
	k = d
b:
	*(*int32)(unsafe.Add(a, _consts[55])) = e + 1
	u = *(*int64)(unsafe.Add(a, uint32(j+l0)))
	*(*int64)(unsafe.Add(a, uint32(k+e<<3))) = u
a:
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = b << 1
	goto d
}
func Fn1826(m *base.Module, l0 int32) {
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
	X = *(*int32)(unsafe.Add(a, _consts[96]))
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
	av = *(*int32)(unsafe.Add(a, _consts[8]))
	if uint32(d) < uint32(av) {
		goto k
	}
	aw = *(*int32)(unsafe.Add(a, _consts[10]))
	P = aw + int32(uint32(d)>>5)
	aL = *(*int64)(unsafe.Add(a, uint32(P)))
	aM = *(*int64)(unsafe.Add(a, uint32(P)+16))
	if aL&(aM^-1)&1 == 0 {
		goto c
	}
k:
	ax = 0
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(d)>>4)))))
	switch az + -245 {
	case 0, 1, 4:
		goto d
	default:
	case 5:
		goto l
	}
	Fn1814(m, d)
	a = m.M
d:
	goto c
j:
	at = *(*int32)(unsafe.Add(a, _consts[101]))
	au = *(*int32)(unsafe.Add(a, uint32(at+f*12)+8))
	O = au
	goto f
i:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[101]))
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
	ae = *(*int32)(unsafe.Add(a, _consts[8]))
	b = B
	l = ae
n:
	if uint32(b) < uint32(l) {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[10]))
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
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(b)>>4)))))
	switch ai + -245 {
	case 0, 1, 4:
		goto e
	default:
	case 5:
		goto q
	}
	Fn1814(m, b)
	a = m.M
e:
	as = *(*int32)(unsafe.Add(a, _consts[8]))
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
	aj = *(*int32)(unsafe.Add(a, _consts[96]))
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
	ar = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn1770(m, base.F64_add(base.F64_convert_i32_u(g), float64(2.251799813685248e+15)), 4)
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
	an = *(*int32)(unsafe.Add(a, _consts[101]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+n*12)+8))
	o = ao << 13
	goto g
r:
	al = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn1770(m, base.F64_convert_i32_u(g), s)
	a = m.M
	goto a
l:
	aA = *(*int32)(unsafe.Add(a, _consts[96]))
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
	aI = *(*int32)(unsafe.Add(a, _consts[8]))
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
	Fn1770(m, base.F64_add(base.F64_convert_i32_u(h), float64(2.251799813685248e+15)), 4)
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
	aE = *(*int32)(unsafe.Add(a, _consts[101]))
	aF = *(*int32)(unsafe.Add(a, uint32(aE+t*12)+8))
	u = aF << 13
	goto h
A:
	aC = *(*int32)(unsafe.Add(a, _consts[101]))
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
	Fn1770(m, base.F64_convert_i32_u(h), y)
	a = m.M
	goto b
}
func Fn1828(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, C, h, i, D, E, ai, b, d, aj, ak, al, q, am, F, r int32
	var j, an, ao, G, ap, aq, ar, as, H, I, s, k, at, au, av, J int32
	var aw, c, e, ax, ay, az, t, aA, K, u, l, aB, aC, L, aD, aE int32
	var aF, aG, f, N, O, n, P, aH, v, aI, aJ int32
	var aK, aL, Q, w, aM, aN, R, S, x, T, y, U, V, o, W, X int64
	var Y, aO, aP, aQ, Z, z, aR, aS, aa, ab, A, ac, B, ad, ae, p int64
	var af, ag, ah, aT int64
	_, _, _, _, _, _, _ = ak, ap, as, ay, aD, aG, aJ
	if l0 < l1 {
		goto g
	}
	g = l0
h:
	C = 4
	if C < g {
		goto i
	}
	h = C
j:
	if 16777217 <= g {
		goto k
	}
	i = h << 3
	D = i + 16
	if uint32(D) < 8193 {
		goto l
	}
	E = 72
	ai = m.G0
	b = ai - 32
	m.G0 = b
	d = D
b:
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	if aj != 0 {
		goto m
	}
	Fn1762(m)
	a = m.M
	goto b
g:
	g = l1
	goto h
i:
	h = g
	goto j
k:
	aH = m.G0
	v = aH - 16
	m.G0 = v
	*(*int64)(unsafe.Add(a, uint32(v))) = base.I64_extend_i32_u(h)
	aI = *(*int32)(unsafe.Add(a, _consts[63]))
	aJ = Fn1732(m, aI, 33562071, v)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	n = O + f
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = N
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = h
	P = f + 16
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n))) = l0
	if i == N {
		goto n
	}
	base.MemoryFill(m, O+P, int32(0), i)
n:
	return f
l:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+23)>>3))+uint32(_consts[61]))))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[3]))))
	s = H * 12
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(at) <= uint32(k) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = k + I
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = 72
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(k)>>4)))) = uint8(av)
	f = k
	goto a
p:
	f = G
	goto a
q:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aq
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aO = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aO) >> 20)
	ar = *(*int32)(unsafe.Add(a, _consts[63]))
	as = Fn1732(m, ar, 33561946, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = j + F
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(j)>>4)))) = uint8(E)
	G = j
	goto c
m:
	ak = 0
	aK = *(*int64)(unsafe.Add(a, _consts[64]))
	aL = *(*int64)(unsafe.Add(a, _consts[65]))
	Q = aK + aL
	w = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aM = *(*int64)(unsafe.Add(a, _consts[67]))
	if aM < 51 {
		y = w
		goto s
	}
	aN = *(*int64)(unsafe.Add(a, _consts[68]))
	R = aN << 1
	S = 134217728
	if R < S {
		goto t
	}
	x = S
u:
	if w < x {
		goto v
	}
	T = w
w:
	y = T
s:
	U = 134217728
	V = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(V) < uint64(U) {
		goto x
	}
	o = 0
y:
	W = 1048576
	if uint64(W) < uint64(o) {
		goto z
	}
	X = W
A:
	if uint64(o) < uint64(y) {
		goto B
	}
	Y = y
C:
	if Q < Y {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, Q)
	a = m.M
D:
	if uint32(d) < 8193 {
		goto E
	}
	al = Fn1782(m, d, E)
	a = m.M
	G = al
	goto c
t:
	x = R
	goto u
v:
	T = x
	goto w
x:
	o = int64(uint64(U-V) >> 2)
	goto y
z:
	X = o
	goto A
B:
	Y = X
	goto C
E:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[61]))))
	am = Fn1780(m, q)
	a = m.M
	if am == 0 {
		goto q
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	r = q * 12
	j = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	an = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(an) <= uint32(j) {
		d = F
		goto b
	}
	goto r
o:
	J = 72
	aw = m.G0
	c = aw - 32
	m.G0 = c
	e = I
d:
	ax = *(*int32)(unsafe.Add(a, _consts[8]))
	if ax != 0 {
		goto F
	}
	Fn1762(m)
	a = m.M
	goto d
G:
	f = L
	goto a
H:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[63]))
	aG = Fn1732(m, aF, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto G
f:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = l + K
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(aC+int32(uint32(l)>>4)))) = uint8(J)
	L = l
	goto e
F:
	ay = 0
	aP = *(*int64)(unsafe.Add(a, _consts[64]))
	aQ = *(*int64)(unsafe.Add(a, _consts[65]))
	Z = aP + aQ
	z = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aR = *(*int64)(unsafe.Add(a, _consts[67]))
	if aR < 51 {
		B = z
		goto I
	}
	aS = *(*int64)(unsafe.Add(a, _consts[68]))
	aa = aS << 1
	ab = 134217728
	if aa < ab {
		goto J
	}
	A = ab
K:
	if z < A {
		goto L
	}
	ac = z
M:
	B = ac
I:
	ad = 134217728
	ae = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(ae) < uint64(ad) {
		goto N
	}
	p = 0
O:
	af = 1048576
	if uint64(af) < uint64(p) {
		goto P
	}
	ag = af
Q:
	if uint64(p) < uint64(B) {
		goto R
	}
	ah = B
S:
	if Z < ah {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, Z)
	a = m.M
T:
	if uint32(e) < 8193 {
		goto U
	}
	az = Fn1782(m, e, J)
	a = m.M
	L = az
	goto e
J:
	A = aa
	goto K
L:
	ac = A
	goto M
N:
	p = int64(uint64(ad-ae) >> 2)
	goto O
P:
	ag = p
	goto Q
R:
	ah = ag
	goto S
U:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	aA = Fn1780(m, t)
	a = m.M
	if aA == 0 {
		goto H
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[3]))))
	u = t * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aB = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aB) <= uint32(l) {
		e = K
		goto d
	}
	goto f
	goto f
}
func Fn1829(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, ab, b, d, ac, ad, ae, n, af, A, o, g, ag, ah, B, ai int32
	var aj, ak, al, C, D, p, h, am, an, ao, E, ap, c, e, aq, ar int32
	var as, q, at, F, r, i, au, av, G, aw, ax, ay, az, f, H, aA int32
	var j, aB, s, aC, aD int32
	var aE, aF, I, t, aG, aH, J, K, u, L, v, N, O, k, P, Q int64
	var R, aI, aJ, aK, S, w, aL, aM, T, U, x, V, y, W, X, l int64
	var Y, Z, aa, aN int64
	_, _, _, _, _, _, _ = ad, ai, al, ar, aw, az, aD
	if 16777217 <= uint32(l0) {
		goto g
	}
	if uint32(l0) < 1023 {
		goto h
	}
	z = 72
	ab = m.G0
	b = ab - 32
	m.G0 = b
	d = l0<<3 + 16
b:
	ac = *(*int32)(unsafe.Add(a, _consts[8]))
	if ac != 0 {
		goto i
	}
	Fn1762(m)
	a = m.M
	goto b
g:
	aB = m.G0
	s = aB - 16
	m.G0 = s
	*(*int64)(unsafe.Add(a, uint32(s))) = base.I64_extend_i32_s(l0)
	aC = *(*int32)(unsafe.Add(a, _consts[63]))
	aD = Fn1732(m, aC, 33562071, s)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	H = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	j = aA + f
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	return f
h:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[147]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[3]))))
	p = C * 12
	h = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	am = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	if uint32(am) <= uint32(h) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = h + D
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(h)>>4)))) = uint8(ao)
	f = h
	goto a
k:
	f = B
	goto a
l:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = aj
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aI = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aI) >> 20)
	ak = *(*int32)(unsafe.Add(a, _consts[63]))
	al = Fn1732(m, ak, 33561946, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = g + A
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(g)>>4)))) = uint8(z)
	B = g
	goto c
i:
	ad = 0
	aE = *(*int64)(unsafe.Add(a, _consts[64]))
	aF = *(*int64)(unsafe.Add(a, _consts[65]))
	I = aE + aF
	t = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aG = *(*int64)(unsafe.Add(a, _consts[67]))
	if aG < 51 {
		v = t
		goto n
	}
	aH = *(*int64)(unsafe.Add(a, _consts[68]))
	J = aH << 1
	K = 134217728
	if J < K {
		goto o
	}
	u = K
p:
	if t < u {
		goto q
	}
	L = t
r:
	v = L
n:
	N = 134217728
	O = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(O) < uint64(N) {
		goto s
	}
	k = 0
t:
	P = 1048576
	if uint64(P) < uint64(k) {
		goto u
	}
	Q = P
v:
	if uint64(k) < uint64(v) {
		goto w
	}
	R = v
x:
	if I < R {
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, I)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ae = Fn1782(m, d, z)
	a = m.M
	B = ae
	goto c
o:
	u = J
	goto p
q:
	L = u
	goto r
s:
	k = int64(uint64(N-O) >> 2)
	goto t
u:
	Q = k
	goto v
w:
	R = Q
	goto x
z:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[61]))))
	af = Fn1780(m, n)
	a = m.M
	if af == 0 {
		goto l
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[3]))))
	o = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	ag = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(ag) <= uint32(g) {
		d = A
		goto b
	}
	goto m
j:
	E = 72
	ap = m.G0
	c = ap - 32
	m.G0 = c
	e = D
d:
	aq = *(*int32)(unsafe.Add(a, _consts[8]))
	if aq != 0 {
		goto A
	}
	Fn1762(m)
	a = m.M
	goto d
B:
	f = G
	goto a
C:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aN = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aN) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	az = Fn1732(m, ay, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4]))) = i + F
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(av+int32(uint32(i)>>4)))) = uint8(E)
	G = i
	goto e
A:
	ar = 0
	aJ = *(*int64)(unsafe.Add(a, _consts[64]))
	aK = *(*int64)(unsafe.Add(a, _consts[65]))
	S = aJ + aK
	w = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aL = *(*int64)(unsafe.Add(a, _consts[67]))
	if aL < 51 {
		y = w
		goto D
	}
	aM = *(*int64)(unsafe.Add(a, _consts[68]))
	T = aM << 1
	U = 134217728
	if T < U {
		goto E
	}
	x = U
F:
	if w < x {
		goto G
	}
	V = w
H:
	y = V
D:
	W = 134217728
	X = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(X) < uint64(W) {
		goto I
	}
	l = 0
J:
	Y = 1048576
	if uint64(Y) < uint64(l) {
		goto K
	}
	Z = Y
L:
	if uint64(l) < uint64(y) {
		goto M
	}
	aa = y
N:
	if S < aa {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, S)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	as = Fn1782(m, e, E)
	a = m.M
	G = as
	goto e
E:
	x = T
	goto F
G:
	V = x
	goto H
I:
	l = int64(uint64(W-X) >> 2)
	goto J
K:
	Z = l
	goto L
M:
	aa = Z
	goto N
P:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	at = Fn1780(m, q)
	a = m.M
	if at == 0 {
		goto C
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[3]))))
	r = q * 12
	i = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[4])))
	au = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[5])))
	if uint32(au) <= uint32(i) {
		e = F
		goto d
	}
	goto f
	goto f
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var g, h, i, j, k, c, l int64
	var s, n, o, d, t, u, v, e, w, f, p, q, x, r int32
	_ = s
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = g + -1
	if 3 < uint64(h) {
		goto a
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	i = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(i) {
		goto e
	}
	j = i
f:
	c = j
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	r = x + l0
	*(*int32)(unsafe.Add(a, uint32(r))) = l1 + 1
	if c == 0 {
		goto g
	}
	l = c
h:
	*(*int64)(unsafe.Add(a, uint32(r+l1<<3)+16)) = l
	return
a:
	c = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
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
	q = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(q) | -2212217395085312
	goto b
e:
	j = 9221120237041090560
	goto f
c:
	s = 0
	n = 4
	o = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(t) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d + o
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(n)
	e = d
l:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + w
	k = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(k) < 4294967296 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = e
	goto j
k:
	v = Fn1760(m, o, n)
	a = m.M
	e = v
	goto l
m:
	p = 1
	goto n
g:
	l = -2243003720663040
	goto h
}
func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b float64
	var g, h, i, j, k, c, l int64
	var s, n, o, d, t, u, v, e, w, f, p, q, x, r int32
	_ = s
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = g + -1
	if 3 < uint64(h) {
		goto a
	}
	switch base.I32_wrap_i64(h) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto d
	}
	i = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(i) {
		goto e
	}
	j = i
f:
	c = j
b:
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	r = x + l0
	*(*int32)(unsafe.Add(a, uint32(r))) = l1 + 1
	if c == 0 {
		goto g
	}
	l = c
h:
	*(*int64)(unsafe.Add(a, uint32(r+l1<<3)+16)) = l
	return
a:
	c = g<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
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
	q = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
j:
	c = base.I64_extend_i32_u(q) | -2212217395085312
	goto b
e:
	j = 9221120237041090560
	goto f
c:
	s = 0
	n = 4
	o = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(t) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d + o
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(u+int32(uint32(d)>>4)))) = uint8(n)
	e = d
l:
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + w
	k = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(k) < 4294967296 {
		goto m
	}
	p = 2
n:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = p
	q = e
	goto j
k:
	v = Fn1760(m, o, n)
	a = m.M
	e = v
	goto l
m:
	p = 1
	goto n
g:
	l = -2243003720663040
	goto h
}
func Fn1832(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, c, g, h, i int32
	var e, b, f int64
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(g) <= uint32(l2) {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l2) < uint32(h) {
		goto b
	}
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int64)(unsafe.Add(a, uint32(d+i+l2<<3)))
	if b == 0 {
		f = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int64)(unsafe.Add(a, uint32(l0))) = f
		return
	}
	if !(18444492273895866367 < uint64(b)) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	if b&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(b)), float64(2.251799813685248e+15))
		return
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = int64(uint64(b)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_wrap_i64(b))
	return
}
func Fn1836(m *base.Module, l0 int32, l1 int32) int32 {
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
	am = *(*int32)(unsafe.Add(a, _consts[8]))
	if am != 0 {
		goto h
	}
	Fn1762(m)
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
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[27]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[3]))))
	q = D * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	aw = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(aw) <= uint32(h) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = h + E
	ax = *(*int32)(unsafe.Add(a, _consts[6]))
	ay = 37
	*(*uint8)(unsafe.Add(a, uint32(ax+int32(uint32(h)>>4)))) = uint8(ay)
	b = h
	goto a
n:
	b = C
	goto a
o:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = at
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aT = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aT) >> 20)
	au = *(*int32)(unsafe.Add(a, _consts[63]))
	av = Fn1732(m, au, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 32
	goto n
p:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4]))) = g + B
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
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
	X = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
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
	Fn1781(m, S)
	a = m.M
B:
	if uint32(e) < 8193 {
		goto C
	}
	ao = Fn1782(m, e, A)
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
	ap = Fn1780(m, o)
	a = m.M
	if ap == 0 {
		goto o
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[3]))))
	p = o * 12
	g = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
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
	aA = *(*int32)(unsafe.Add(a, _consts[8]))
	if aA != 0 {
		goto D
	}
	Fn1762(m)
	a = m.M
	goto d
E:
	b = H
	goto a
F:
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aH
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	aY = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(aY) >> 20)
	aI = *(*int32)(unsafe.Add(a, _consts[63]))
	aJ = Fn1732(m, aI, 33561946, d)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = d + 32
	goto E
f:
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4]))) = i + G
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ag = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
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
	Fn1781(m, ab)
	a = m.M
R:
	if uint32(f) < 8193 {
		goto S
	}
	aC = Fn1782(m, f, F)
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
	aD = Fn1780(m, r)
	a = m.M
	if aD == 0 {
		goto F
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1)+uint32(_consts[3]))))
	s = r * 12
	i = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[4])))
	aE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if uint32(aE) <= uint32(i) {
		f = G
		goto d
	}
	goto f
	goto f
}
func Fn1837(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, b, P, d, w, g, h, x, Q, y, z, k, i, R, S, T int32
	var U, e, A, B, j, C, D, l, V, W, X, n, o, p, q, Y int32
	var Z, c, aa, f, r, E, s, ab, ac, ad, t, u, v, ae, af, F int32
	var G, ag, H, I int32
	var J, K, L, ah, N, ai int64
	O = m.G0
	b = O - 32
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(P+l0)))
	w = 4
	if w < d {
		g = d
	} else {
		g = w
	}
	if 16777217 <= d {
		Fn1827(m, base.I64_extend_i32_u(g))
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = g << 3
		x = h + 16
		if uint32(x) < 8193 {
			y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+23)>>3))+uint32(_consts[61]))))
			z = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[3]))))
			k = y * 12
			i = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4])))
			R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[5])))
			if uint32(R) <= uint32(i) {
				U = Fn1760(m, z, 72)
				a = m.M
				e = U
			} else {
				*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[4]))) = i + z
				S = *(*int32)(unsafe.Add(a, _consts[6]))
				T = 72
				*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(i)>>4)))) = uint8(T)
				e = i
			}
		} else {
			Q = Fn1760(m, x, 72)
			a = m.M
			e = Q
		}
		A = 0
		B = *(*int32)(unsafe.Add(a, _consts[0]))
		j = B + e
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = A
		*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
		C = e + 16
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = C
		*(*int32)(unsafe.Add(a, uint32(j))) = d
		if h == A {
		} else {
			base.MemoryFill(m, B+C, int32(0), h)
		}
		D = d << 3
		if D == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, _consts[0]))
			V = *(*int32)(unsafe.Add(a, uint32(l+e)+4))
			base.MemoryCopy(m, l+V, l+l0+16, D)
		}
		if d < 1 {
		} else {
			W = 0
			X = *(*int32)(unsafe.Add(a, _consts[0]))
			n = l0 + 16
			o = W
			p = X
			for {
				J = *(*int64)(unsafe.Add(a, uint32(p+n)))
				if J&-8796093022208 != -1618481116086272 {
					H = p
				} else {
					q = base.I32_wrap_i64(J)
					Y = 0
					Z = m.G0
					c = Z - 32
					m.G0 = c
					aa = *(*int32)(unsafe.Add(a, _consts[0]))
					f = *(*int32)(unsafe.Add(a, uint32(aa+q)))
					r = Fn1828(m, f, f)
					a = m.M
					E = f << 3
					if E == Y {
					} else {
						s = *(*int32)(unsafe.Add(a, _consts[0]))
						ab = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
						base.MemoryCopy(m, s+ab, s+q+16, E)
					}
					if f < 1 {
					} else {
						ac = 0
						ad = *(*int32)(unsafe.Add(a, _consts[0]))
						t = q + 16
						u = ac
						v = ad
						for {
							K = *(*int64)(unsafe.Add(a, uint32(v+t)))
							if K&-8796093022208 != -1618481116086272 {
								F = v
							} else {
								ae = Fn1837(m, base.I32_wrap_i64(K))
								a = m.M
								*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ae)
								L = 72
								*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
								*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
								ah = *(*int64)(unsafe.Add(a, uint32(c)+16))
								*(*int64)(unsafe.Add(a, uint32(c))) = ah
								Fn1834(m, r, u, c)
								a = m.M
								af = *(*int32)(unsafe.Add(a, _consts[0]))
								F = af
							}
							G = u + 1
							if f != G {
								t = t + 8
								u = G
								v = F
								continue
							}
							break
							break
						}
					}
					m.G0 = c + 32
					*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(r)
					N = 72
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
					*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
					ai = *(*int64)(unsafe.Add(a, uint32(b)+16))
					*(*int64)(unsafe.Add(a, uint32(b))) = ai
					Fn1834(m, e, o, b)
					a = m.M
					ag = *(*int32)(unsafe.Add(a, _consts[0]))
					H = ag
				}
				I = o + 1
				if d != I {
					n = n + 8
					o = I
					p = H
					continue
				}
				break
				break
			}
		}
		m.G0 = b + 32
		return e
	}
}
func Fn1838(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, d, h, i int32
	var j float64
	var k, l, e, n, o, p int64
	_ = f
	f = 0
	g = m.G0
	c = 48
	b = g - c
	m.G0 = b
	j = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	l = *(*int64)(unsafe.Add(a, _consts[149]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	d = base.I32_trunc_sat_f64_u(j)
	Fn1834(m, d, 4, b+16)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[108]))
	i = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_s(h - i)
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	Fn1834(m, d, 5, b)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, _consts[148])) = o
	p = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, _consts[149])) = p
	m.G0 = b + c
	return
}
func Fn1839(m *base.Module) {
	a := m.M
	var h, i, b, e, d, j, k, l, n int32
	var o float64
	var f, c, g, p, q int64
	_, _ = h, n
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*float64)(unsafe.Add(a, _consts[149]))
	d = e + base.I32_trunc_sat_f64_u(o)
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(j) < 5 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 4 < uint32(k) {
		goto c
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
a:
	n = 0
	p = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, _consts[148])) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, _consts[149])) = q
	m.G0 = b + 16
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(d)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+l)+32))
	if c == 0 {
		g = 0
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(b))) = g
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		goto a
	}
	if c&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
}
func Fn1844(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, _consts[151]))
	if b != l0 {
	} else {
		c = 0
		*(*int32)(unsafe.Add(a, _consts[152])) = c
	}
	d = *(*int32)(unsafe.Add(a, _consts[153]))
	if d != l0 {
	} else {
		e = 0
		*(*int32)(unsafe.Add(a, _consts[154])) = e
	}
	f = *(*int32)(unsafe.Add(a, _consts[155]))
	if f != l0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, _consts[156])) = g
	}
	h = *(*int32)(unsafe.Add(a, _consts[157]))
	if h != l0 {
	} else {
		i = 0
		*(*int32)(unsafe.Add(a, _consts[158])) = i
	}
	j = *(*int32)(unsafe.Add(a, _consts[159]))
	if j != l0 {
	} else {
		k = 0
		*(*int32)(unsafe.Add(a, _consts[160])) = k
	}
	l = *(*int32)(unsafe.Add(a, _consts[161]))
	if l != l0 {
	} else {
		n = 0
		*(*int32)(unsafe.Add(a, _consts[162])) = n
	}
	o = *(*int32)(unsafe.Add(a, _consts[163]))
	if o != l0 {
	} else {
		p = 0
		*(*int32)(unsafe.Add(a, _consts[164])) = p
	}
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	if q != l0 {
	} else {
		r = 0
		*(*int32)(unsafe.Add(a, _consts[166])) = r
	}
	return
}
func Fn1849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, C, D, E, F int64
	var G float64
	var d, H, l, n, I, o, p, e, f, q, J, K, r, s, t, u int32
	var v, b, c, w, L, N, x, O, P, g, h, i, y, z, A, B int32
	var j int32
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if k&-129 != 67 {
		return 0
	}
	G = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = base.I32_trunc_sat_f64_u(G)
	if l1 == d {
		return 1
	}
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l + d
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if I != l2 {
		j = H
		goto a
	}
	if k == 195 {
		goto c
	}
	if l2 != 0 {
		goto d
	}
	u = 1
e:
	return u
a:
	return j
c:
	v = 4
	b = n + v
	c = l + l1 + v
	if 8 < uint32(l2+-8) {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	D = *(*int64)(unsafe.Add(a, uint32(c)))
	w = -8
	E = *(*int64)(unsafe.Add(a, uint32(b+l2+w)))
	F = *(*int64)(unsafe.Add(a, uint32(c+l2+w)))
	return base.B2i32(C == D) & base.B2i32(E == F)
d:
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = 4
	e = o + l1 + p
	f = o + d + p
	q = l2
g:
	J = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if J != K {
		goto h
	}
	r = 1
	s = q + -1
	if s == 0 {
		t = r
		goto b
	}
	e = e + r
	f = f + 2
	q = s
	goto g
b:
	u = t
	goto e
h:
	t = 0
	goto b
f:
	if l2&-4 == 4 {
		goto i
	}
	if l2 == 0 {
		return 1
	}
	g = b
	h = c
	i = l2 + -1
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	A = base.B2i32(y == z)
	if y != z {
		j = A
		goto a
	}
	B = 1
	if i != 0 {
		g = g + B
		h = h + B
		i = i + -1
		goto j
	}
	j = A
	goto a
i:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	x = -4
	O = *(*int32)(unsafe.Add(a, uint32(b+l2+x)))
	P = *(*int32)(unsafe.Add(a, uint32(c+l2+x)))
	return base.B2i32(L == N) & base.B2i32(O == P)
}
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1851(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, y, aa, b, d, ab, ac, ad, l, ae, z, n, f, af, ag, A int32
	var ah, ai, aj, ak, B, C, o, g, al, am, an, D, ao, c, e, ap int32
	var aq, ar, p, as, E, q, h, at, au, F, av, aw, ax, ay, i, az int32
	var aA, G int32
	var aB, aC, H, r, aD, aE, I, J, s, K, t, L, N, j, O, P int64
	var Q, aF, aG, aH, R, u, aI, aJ, S, T, v, U, w, V, W, k int64
	var X, Y, Z, aK int64
	_, _, _, _, _, _ = ac, ah, ak, aq, av, ay
	x = l2 + 4
	if uint32(x) < 8193 {
		goto g
	}
	y = 195
	aa = m.G0
	b = aa - 32
	m.G0 = b
	d = x
b:
	ab = *(*int32)(unsafe.Add(a, _consts[8]))
	if ab != 0 {
		goto h
	}
	Fn1762(m)
	a = m.M
	goto b
a:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[0]))
	G = aA + i
	*(*int32)(unsafe.Add(a, uint32(G))) = l2
	if l2 == az {
		goto i
	}
	base.MemoryCopy(m, G+4, l1, l2)
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(i)
	return
g:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l2+11)>>3))+uint32(_consts[61]))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[3]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if uint32(al) <= uint32(g) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4]))) = g + C
	am = *(*int32)(unsafe.Add(a, _consts[6]))
	an = 195
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	i = g
	goto a
k:
	i = A
	goto a
l:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ai
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	aF = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = int64(uint64(aF) >> 20)
	aj = *(*int32)(unsafe.Add(a, _consts[63]))
	ak = Fn1732(m, aj, 33561946, b)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 32
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = f + z
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(ag+int32(uint32(f)>>4)))) = uint8(y)
	A = f
	goto c
h:
	ac = 0
	aB = *(*int64)(unsafe.Add(a, _consts[64]))
	aC = *(*int64)(unsafe.Add(a, _consts[65]))
	H = aB + aC
	r = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aD = *(*int64)(unsafe.Add(a, _consts[67]))
	if aD < 51 {
		t = r
		goto n
	}
	aE = *(*int64)(unsafe.Add(a, _consts[68]))
	I = aE << 1
	J = 134217728
	if I < J {
		goto o
	}
	s = J
p:
	if r < s {
		goto q
	}
	K = r
r:
	t = K
n:
	L = 134217728
	N = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(N) < uint64(L) {
		goto s
	}
	j = 0
t:
	O = 1048576
	if uint64(O) < uint64(j) {
		goto u
	}
	P = O
v:
	if uint64(j) < uint64(t) {
		goto w
	}
	Q = t
x:
	if H < Q {
		goto y
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, H)
	a = m.M
y:
	if uint32(d) < 8193 {
		goto z
	}
	ad = Fn1782(m, d, y)
	a = m.M
	A = ad
	goto c
o:
	s = I
	goto p
q:
	K = s
	goto r
s:
	j = int64(uint64(L-N) >> 2)
	goto t
u:
	P = j
	goto v
w:
	Q = P
	goto x
z:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[61]))))
	ae = Fn1780(m, l)
	a = m.M
	if ae == 0 {
		goto l
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[3]))))
	n = l * 12
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4])))
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if uint32(af) <= uint32(f) {
		d = z
		goto b
	}
	goto m
j:
	D = 195
	ao = m.G0
	c = ao - 32
	m.G0 = c
	e = C
d:
	ap = *(*int32)(unsafe.Add(a, _consts[8]))
	if ap != 0 {
		goto A
	}
	Fn1762(m)
	a = m.M
	goto d
B:
	i = F
	goto a
C:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aw
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	aK = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(aK) >> 20)
	ax = *(*int32)(unsafe.Add(a, _consts[63]))
	ay = Fn1732(m, ax, 33561946, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 32
	goto B
f:
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4]))) = h + E
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(au+int32(uint32(h)>>4)))) = uint8(D)
	F = h
	goto e
A:
	aq = 0
	aG = *(*int64)(unsafe.Add(a, _consts[64]))
	aH = *(*int64)(unsafe.Add(a, _consts[65]))
	R = aG + aH
	u = int64(*(*uint32)(unsafe.Add(a, _consts[66])))
	aI = *(*int64)(unsafe.Add(a, _consts[67]))
	if aI < 51 {
		w = u
		goto D
	}
	aJ = *(*int64)(unsafe.Add(a, _consts[68]))
	S = aJ << 1
	T = 134217728
	if S < T {
		goto E
	}
	v = T
F:
	if u < v {
		goto G
	}
	U = u
H:
	w = U
D:
	V = 134217728
	W = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
	if uint64(W) < uint64(V) {
		goto I
	}
	k = 0
J:
	X = 1048576
	if uint64(X) < uint64(k) {
		goto K
	}
	Y = X
L:
	if uint64(k) < uint64(w) {
		goto M
	}
	Z = w
N:
	if R < Z {
		goto O
	}
	*(*int64)(unsafe.Add(a, _consts[64])) = 0
	Fn1781(m, R)
	a = m.M
O:
	if uint32(e) < 8193 {
		goto P
	}
	ar = Fn1782(m, e, D)
	a = m.M
	F = ar
	goto e
E:
	v = S
	goto F
G:
	U = v
	goto H
I:
	k = int64(uint64(V-W) >> 2)
	goto J
K:
	Y = k
	goto L
M:
	Z = Y
	goto N
P:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[61]))))
	as = Fn1780(m, p)
	a = m.M
	if as == 0 {
		goto C
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[3]))))
	q = p * 12
	h = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	at = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if uint32(at) <= uint32(h) {
		e = E
		goto d
	}
	goto f
	goto f
}
func Fn1864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, e, f, g, h, d, i, j, q, r, s, c int32
	var t, u, v, w, k, l, n, o int64
	var x, y, z, A, B, C float64
	p = m.G0
	b = p - 32
	m.G0 = b
	t = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	e = Fn1863(m, b+16, b)
	a = m.M
	if e != 2 {
		c = e
		goto a
	}
	k = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	if k != 2 {
		l = k
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(l0)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(x))
	l = 1
d:
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if n != 2 {
		o = n
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(y))
	o = 1
e:
	f = base.I32_wrap_i64(o)
	g = base.I32_wrap_i64(l)
	if g&-129 != 67 {
		goto b
	}
	if f != 1 {
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_eq(z, float64(0)) != 0 {
		goto f
	}
	c = 0
a:
	m.G0 = b + 32
	return c
c:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(r+j)))
	c = base.B2i32(s == q)
	goto a
b:
	d = 0
	if g != 1 {
		c = d
		goto a
	}
	if f&-129 != 67 {
		c = d
		goto a
	}
	B = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.F64_ne(B, float64(0)) != 0 {
		c = d
		goto a
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(C)
	if i != 0 {
		j = i
		goto c
	}
	c = 1
	goto a
f:
	A = *(*float64)(unsafe.Add(a, uint32(l0)))
	h = base.I32_trunc_sat_f64_u(A)
	if h != 0 {
		j = h
		goto c
	}
	c = 1
	goto a
}
func Fn1865(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, a int32
	var c, d int64
	var h, e, i, f float64
	g = m.G0
	a = g - 16
	m.G0 = a
	c = *(*int64)(unsafe.Add(b, uint32(l0)))
	if 18444492273895866367 < uint64(c) {
		if c&4398046511104 == 0 {
			e = base.F64_convert_i32_u(base.I32_wrap_i64(c))
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+8)) = 4
			*(*float64)(unsafe.Add(b, uint32(a))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
			h = *(*float64)(unsafe.Add(b, uint32(a)))
			e = h
		}
	} else {
		e = base.F64_reinterpret_i64(c)
	}
	d = *(*int64)(unsafe.Add(b, uint32(l1)))
	if 18444492273895866367 < uint64(d) {
		if d&4398046511104 == 0 {
			f = base.F64_convert_i32_u(base.I32_wrap_i64(d))
		} else {
			*(*int64)(unsafe.Add(b, uint32(a)+8)) = 4
			*(*float64)(unsafe.Add(b, uint32(a))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
			i = *(*float64)(unsafe.Add(b, uint32(a)))
			f = i
		}
	} else {
		f = base.F64_reinterpret_i64(d)
	}
	m.G0 = a + 16
	return base.F64_gt(e, f) - base.F64_lt(e, f)
}
func Fn1866(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, d, e, h, c int32
	var f, i, j, k, l, n int64
	var o, p, q, r float64
	g = m.G0
	b = g - 32
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if f != 1 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(i == 1) & base.F64_eq(o, p)
a:
	m.G0 = b + 32
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = base.I32_wrap_i64(f)
	if e&-129 != 67 {
		goto c
	}
	if d&-129 == 67 {
		j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
		l = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b))) = l
		n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
		h = Fn1850(m, b+16, b)
		a = m.M
		c = h
		goto a
	}
c:
	if e != d {
		c = 0
		goto a
	}
	q = *(*float64)(unsafe.Add(a, uint32(l0)))
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(r))
	goto a
}
func Fn1867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, k, b, c, d, l, e, f, n, h, i, j, o int32
	var p, q float64
	var r, s, t, u int64
	g = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if r == 7 {
		goto b
	}
	d = g
c:
	if d == 0 {
		e = g
		goto d
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = l
d:
	if e == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+l3+e<<2&28)))
	if int32(uint32(f)>>16) != e {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + n
	i = f & 65535
	j = i << 3
	s = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = q
e:
	m.G0 = b + 16
	return
b:
	d = base.I32_trunc_sat_f64_u(p)
	goto c
a:
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	Fn525(m, l0, b, l2, l3)
	a = m.M
	o = m.ExcPending
	if o == 0 {
		goto e
	}
	return
}
func Fn1874(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	an = *(*int32)(unsafe.Add(a, _consts[8]))
	if an != 0 {
		goto i
	}
	Fn1762(m)
	a = m.M
	goto e
b:
	if c < 1 {
		goto a
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[8]))
	if aU == aT {
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, _consts[96]))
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
	n = int32(*(*uint16)(unsafe.Add(a, uint32(K<<1)+uint32(_consts[3]))))
	u = K * 12
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4])))
	aA = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if uint32(aA) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[4]))) = e + n
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ax = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = ax
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(a9) >> 20)
	ay = *(*int32)(unsafe.Add(a, _consts[63]))
	az = Fn1732(m, ay, 33561946, g)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto s
u:
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4]))) = d + k
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[6]))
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
	Z = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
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
	Fn1781(m, U)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	ap = Fn1782(m, i, b)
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
	aq = Fn1780(m, s)
	a = m.M
	if aq == 0 {
		goto t
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[3]))))
	t = s * 12
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[4])))
	ar = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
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
	aG = *(*int32)(unsafe.Add(a, _consts[8]))
	if aG != 0 {
		goto O
	}
	Fn1762(m)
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
	aQ = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	be = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(be) >> 20)
	aR = *(*int32)(unsafe.Add(a, _consts[63]))
	aS = Fn1732(m, aR, 33561946, h)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4]))) = f + o
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[6]))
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
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[46])))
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
	Fn1781(m, ad)
	a = m.M
aj:
	if uint32(j) < 8193 {
		goto ak
	}
	aI = Fn1782(m, j, b)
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
	aJ = Fn1780(m, v)
	a = m.M
	if aJ == 0 {
		goto Q
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[3]))))
	w = v * 12
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[4])))
	aK = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[5])))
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
	a3 = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(c)>>4)))) = uint8(b)
	goto a
k:
	if c&8191 != 0 {
		goto a
	}
	goto g
j:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[101]))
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
func Fn1878(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, c, i, j, b, k, d, l, e, f, n, o, p int32
	var q, r, s, t int64
	_ = j
	g = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	switch g {
	case 0:
		goto a
	default:
	case 2:
		goto b
	}
	h = m.G0
	c = h - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33561643
	*(*int32)(unsafe.Add(a, uint32(c))) = 33561770
	i = *(*int32)(unsafe.Add(a, _consts[63]))
	j = Fn1732(m, i, 33561788, c)
	a = m.M
	Fn983(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = Fn1877(m, l0)
	a = m.M
	return p
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+148)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = l2
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = r
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == 0 {
		goto a
	}
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d == k {
		goto a
	}
	if uint32(b) < uint32(d) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	e = int32(uint32(b) >> 5)
	f = l + e&134217472 + e&224
	s = *(*int64)(unsafe.Add(a, uint32(f)))
	t = *(*int64)(unsafe.Add(a, uint32(f)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
c:
	n = *(*int32)(unsafe.Add(a, _consts[9]))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(n+int32(uint32(b)>>9)))) = uint8(o)
	goto a
}
func Fn1879(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, i, c, j, d, e, k, l int32
	var n, o, p, q, r, s int64
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, _consts[167])) = g
	n = *(*int64)(unsafe.Add(a, _consts[149]))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, _consts[149])) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = n
	p = *(*int64)(unsafe.Add(a, _consts[148]))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	*(*int64)(unsafe.Add(a, _consts[148])) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = p
	h = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	*(*int32)(unsafe.Add(a, _consts[150])) = h
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	i = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	if c == i {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	d = int32(uint32(b) >> 5)
	e = j + d&134217472 + d&224
	r = *(*int64)(unsafe.Add(a, uint32(e)))
	s = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if r&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(s^-1) == 0 {
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[9]))
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(k+int32(uint32(b)>>9)))) = uint8(l)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+136)) = 3
	return
}
func Fn1883(m *base.Module, l0 int32) {
	a := m.M
	var j, k, l, b, c, n, o, p, q, r, d, e, s, t, u, f int32
	var g, v, w, x, h, i, y, z int32
	j = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(l0) < uint32(j) {
	} else {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[169]))
		b = l0<<1 + 1024
		c = 3
		n = Fn386(m, l, b<<(uint(c)%32))
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[169])) = n
		o = *(*int32)(unsafe.Add(a, _consts[170]))
		p = Fn386(m, o, b)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[170])) = p
		q = *(*int32)(unsafe.Add(a, _consts[171]))
		r = Fn386(m, q, b<<2)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[171])) = r
		d = *(*int32)(unsafe.Add(a, _consts[168]))
		e = (b - d) << (uint(c) % 32)
		if e == k {
		} else {
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[169]))
			base.MemoryFill(m, t+d<<3, s, e)
		}
		u = 0
		f = *(*int32)(unsafe.Add(a, _consts[168]))
		g = b - f
		if g == u {
		} else {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[170]))
			base.MemoryFill(m, w+f, v, g)
		}
		x = 0
		h = *(*int32)(unsafe.Add(a, _consts[168]))
		i = (b - h) << 2
		if i == x {
		} else {
			y = 0
			z = *(*int32)(unsafe.Add(a, _consts[171]))
			base.MemoryFill(m, z+h<<2, y, i)
		}
		*(*int32)(unsafe.Add(a, _consts[168])) = b
	}
	return
}
func Fn1884(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, B, c, h, C, D, E, F, G, i, j, H, I, J int32
	var k, l, K, L, N, n, o, O, P, Q, p, q, d, R, S, T int32
	var e, U, f, r, s, V, W, X int32
	var b float64
	var t, u, v, w, x, g int64
	_, _ = Q, V
	y = l2
	z = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(l0) < uint32(z) {
		goto d
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[169]))
	c = l0<<1 + 1024
	h = 3
	C = Fn386(m, B, c<<(uint(h)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[169])) = C
	D = *(*int32)(unsafe.Add(a, _consts[170]))
	E = Fn386(m, D, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[170])) = E
	F = *(*int32)(unsafe.Add(a, _consts[171]))
	G = Fn386(m, F, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[171])) = G
	i = *(*int32)(unsafe.Add(a, _consts[168]))
	j = (c - i) << (uint(h) % 32)
	if j == A {
		goto e
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[169]))
	base.MemoryFill(m, I+i<<3, H, j)
e:
	J = 0
	k = *(*int32)(unsafe.Add(a, _consts[168]))
	l = c - k
	if l == J {
		goto f
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[170]))
	base.MemoryFill(m, L+k, K, l)
f:
	N = 0
	n = *(*int32)(unsafe.Add(a, _consts[168]))
	o = (c - n) << 2
	if o == N {
		goto g
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[171]))
	base.MemoryFill(m, P+n<<2, O, o)
g:
	*(*int32)(unsafe.Add(a, _consts[168])) = c
d:
	b = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	u = t + -1
	if 3 < uint64(u) {
		goto a
	}
	switch base.I32_wrap_i64(u) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto h
	}
	v = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(v) {
		goto i
	}
	w = v
j:
	g = w
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(W+l0<<3))) = g
	X = *(*int32)(unsafe.Add(a, _consts[170]))
	*(*uint8)(unsafe.Add(a, uint32(X+l0))) = uint8(y)
	return
a:
	g = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
h:
	if base.F64_ge(b, float64(0)) == 0 {
		goto k
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
k:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
l:
	g = base.I64_extend_i32_u(s) | -2212217395085312
	goto b
i:
	w = 9221120237041090560
	goto j
c:
	Q = 0
	p = 4
	q = int32(*(*uint16)(unsafe.Add(a, _consts[3])))
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	if uint32(R) <= uint32(d) {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = d + q
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(d)>>4)))) = uint8(p)
	e = d
n:
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + U
	x = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(f))) = base.F64_lt(b, float64(0))
	if uint64(x) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	s = e
	goto l
m:
	T = Fn1760(m, q, p)
	a = m.M
	e = T
	goto n
o:
	r = 1
	goto p
}
func Fn1894(m *base.Module, l0 float64, l1 int32) float64 {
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
func Fn1913(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 33729488
	b = l1 & 9223372036854775807
	l = 9223090561878065152
	if b == l {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(l) < uint64(b))
	}
	if e != 0 {
		a = d
	} else {
		c = l3 & 9223372036854775807
		n = 9223090561878065152
		if c == n {
			f = base.B2i32(l2 != 0)
		} else {
			f = base.B2i32(uint64(n) < uint64(c))
		}
		if f != 0 {
			a = d
		} else {
			if base.B2i32(l2|l0|(c|b) == 0) == 0 {
				if l3&l1 < 0 {
					if l1 == l3 {
						h = base.B2i32(uint64(l2) < uint64(l0))
					} else {
						h = base.B2i32(l3 < l1)
					}
					if h == 0 {
						if l0^l2|(l1^l3) == 0 {
							j = 33729496
						} else {
							j = 33729512
						}
						a = j
					} else {
						a = 33729504
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 33729496
						} else {
							i = 33729512
						}
						a = i
					} else {
						a = 33729504
					}
				}
			} else {
				a = 33729496
			}
		}
	}
	o = *(*int64)(unsafe.Add(p, uint32(a)))
	if o&4294967296 == 0 {
		k = -1
	} else {
		k = base.I32_wrap_i64(o)
	}
	return k
}
func Fn1914(m *base.Module, l0 int64, l1 int64, l2 int64, l3 int64) int32 {
	p := m.M
	var d, e, f, g, h, i, j, a, k int32
	var b, l, c, n, o int64
	d = 33729488
	b = l1 & 9223372036854775807
	l = 9223090561878065152
	if b == l {
		e = base.B2i32(l0 != 0)
	} else {
		e = base.B2i32(uint64(l) < uint64(b))
	}
	if e != 0 {
		a = d
	} else {
		c = l3 & 9223372036854775807
		n = 9223090561878065152
		if c == n {
			f = base.B2i32(l2 != 0)
		} else {
			f = base.B2i32(uint64(n) < uint64(c))
		}
		if f != 0 {
			a = d
		} else {
			if base.B2i32(l2|l0|(c|b) == 0) == 0 {
				if l3&l1 < 0 {
					if l1 == l3 {
						h = base.B2i32(uint64(l2) < uint64(l0))
					} else {
						h = base.B2i32(l3 < l1)
					}
					if h == 0 {
						if l0^l2|(l1^l3) == 0 {
							j = 33729496
						} else {
							j = 33729512
						}
						a = j
					} else {
						a = 33729504
					}
				} else {
					if l1 == l3 {
						g = base.B2i32(uint64(l0) < uint64(l2))
					} else {
						g = base.B2i32(l1 < l3)
					}
					if g == 0 {
						if l0^l2|(l1^l3) == 0 {
							i = 33729496
						} else {
							i = 33729512
						}
						a = i
					} else {
						a = 33729504
					}
				}
			} else {
				a = 33729496
			}
		}
	}
	o = *(*int64)(unsafe.Add(p, uint32(a)))
	if o&4294967296 == 0 {
		k = 1
	} else {
		k = base.I32_wrap_i64(o)
	}
	return k
}
func Fn1916(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, g, h, i, j, c int32
	var k, d, l, n, e, f, s, o, t, p, q int64
	r = m.G0
	a = r - 16
	m.G0 = a
	if l1 != 0 {
		g = 31
		h = l1 >> (uint(g) % 32)
		i = l1 ^ h - h
		d = base.I64_extend_i32_u(i)
		l = 0
		j = base.I32_clz(i) ^ g
		c = 112 - j
		if c <= 63 {
			if c == 0 {
				e = d
				f = l
			} else {
				n = base.I64_extend_i32_u(c)
				e = d << (uint(n) % 64)
				f = int64(uint64(d)>>(uint(base.I64_extend_i32_u(0-c))%64)) | l<<(uint(n)%64)
			}
		} else {
			e = 0
			f = d << (uint(base.I64_extend_i32_u(c)) % 64)
		}
		*(*int64)(unsafe.Add(b, uint32(a))) = e
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = f
		s = *(*int64)(unsafe.Add(b, uint32(a)+8))
		if l1 < 0 {
			o = int64(-9223372036854775807 - 1)
		} else {
			o = 0
		}
		t = *(*int64)(unsafe.Add(b, uint32(a)))
		p = t
		q = base.I64_extend_i32_u(j)<<48 + (s ^ 281474976710656) + 4611404543450677248 | o
	} else {
		k = 0
		p = k
		q = k
	}
	*(*int64)(unsafe.Add(b, uint32(l0))) = p
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = q
	m.G0 = a + 16
	return
}
func Fn1921(m *base.Module, l0 int32, l1 float64) {
	c := m.M
	var o, b, i, d int32
	var j, a, k, l, n, g, h, p, q, e, f int64
	o = m.G0
	b = o - 16
	m.G0 = b
	j = base.I64_reinterpret_f64(l1)
	a = j & 9223372036854775807
	if 9214364837600034815 < uint64(a+-4503599627370496) {
		if uint64(a) < 9218868437227405312 {
			if base.B2i32(a == 0) == 0 {
				l = 0
				i = base.I32_wrap_i64(base.I64_clz(a))
				d = i + 49
				if d <= 63 {
					if d == 0 {
						g = a
						h = l
					} else {
						n = base.I64_extend_i32_u(d)
						g = a << (uint(n) % 64)
						h = int64(uint64(a)>>(uint(base.I64_extend_i32_u(0-d))%64)) | l<<(uint(n)%64)
					}
				} else {
					g = 0
					h = a << (uint(base.I64_extend_i32_u(d)) % 64)
				}
				*(*int64)(unsafe.Add(c, uint32(b))) = g
				*(*int64)(unsafe.Add(c, uint32(b)+8)) = h
				p = *(*int64)(unsafe.Add(c, uint32(b)+8))
				q = *(*int64)(unsafe.Add(c, uint32(b)))
				e = base.I64_extend_i32_u(15361-(i+117)&127)<<48 | (p ^ 281474976710656)
				f = q
			} else {
				k = 0
				e = k
				f = k
			}
		} else {
			e = int64(uint64(a)>>4) | 9223090561878065152
			f = a << 60
		}
	} else {
		e = int64(uint64(a)>>4) + 4323455642275676160
		f = a << 60
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = f
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = e | j&int64(-9223372036854775807-1)
	m.G0 = b + 16
	return
}
func Fn1922(m *base.Module, l0 int32, l1 float32) {
	c := m.M
	var q, b, j, a, k, l, d int32
	var n, e, o, p, h, i, r, s, f, g int64
	q = m.G0
	b = q - 16
	m.G0 = b
	j = base.I32_reinterpret_f32(l1)
	a = j & 2147483647
	if 2130706431 < uint32(a+-8388608) {
		if uint32(a) < 2139095040 {
			if a != 0 {
				e = base.I64_extend_i32_u(a)
				o = 0
				k = 63
				l = (base.I32_clz(a) + 56) & k
				d = l + 89
				if d <= k {
					if d == 0 {
						h = e
						i = o
					} else {
						p = base.I64_extend_i32_u(d)
						h = e << (uint(p) % 64)
						i = int64(uint64(e)>>(uint(base.I64_extend_i32_u(0-d))%64)) | o<<(uint(p)%64)
					}
				} else {
					h = 0
					i = e << (uint(base.I64_extend_i32_u(d)) % 64)
				}
				*(*int64)(unsafe.Add(c, uint32(b))) = h
				*(*int64)(unsafe.Add(c, uint32(b)+8)) = i
				r = *(*int64)(unsafe.Add(c, uint32(b)+8))
				s = *(*int64)(unsafe.Add(c, uint32(b)))
				f = r ^ 281474976710656 | base.I64_extend_i32_u(16257-l)<<48
				g = s
			} else {
				n = 0
				f = n
				g = n
			}
		} else {
			f = base.I64_extend_i32_u(a)<<25 | 9223090561878065152
			g = 0
		}
	} else {
		f = base.I64_extend_i32_u(a)<<25 + 4575657221408423936
		g = 0
	}
	*(*int64)(unsafe.Add(c, uint32(l0))) = g
	*(*int64)(unsafe.Add(c, uint32(l0)+8)) = f | base.I64_extend_i32_u(j&-2147483648)<<32
	m.G0 = b + 16
	return
}
