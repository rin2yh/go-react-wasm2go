package p53

import (
	base "github.com/rin2yh/go-react-wasm2go/internal/engine/base"
	_ "github.com/rin2yh/go-react-wasm2go/internal/engine/p52"
	"math"
	"unsafe"
)

func Fn39(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, r, s int32
	var d, t, u, v, w, x, y, z, A, B, C, D, E, c, F, G int64
	var H, I, J, K, L, e int64
	var f, g float64
	h = m.G0
	b = h - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+144)) < 131073 {
		goto c
	}
	Fn935(m, b+144)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	k = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if k == 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	Fn1562(m, b+128, b+96, 4392, b+80, 1265192, 1)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l7)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn1562(m, b+112, b+64, 100040, b+48, 1265264, 1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	Fn595(m, b+112, l1, b+32)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	if 1 < uint64(c+-1) {
		goto f
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+128))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto d
	}
b:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r == 0 {
		goto g
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
h:
	m.G0 = b + 2192
	return
a:
	return
e:
	Fn2532(m, 42, 67560)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn40(m, b+112, l1, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
f:
	if c == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	p = Fn2518(m, b+16)
	a = m.M
	if p == 0 {
		goto b
	}
	goto d
g:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	goto h
}
func Fn40(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var j, a, e, k, l, n, o, p, q, r, s int32
	var f, c, d, t, u, v, w, x, y, g, h, z, A, B, C, i int64
	var D float64
	j = m.G0
	a = j - 4320
	m.G0 = a
	e = 33030144
	if uint32(e) <= uint32(a+160) {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(k-(a+160)) < 131073 {
		goto b
	}
	Fn935(m, a+160)
	b = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+2216)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2208)) = 4611686018427387904
	if uint32(e) <= uint32(a+2272) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+2272)) < 131073 {
		goto c
	}
	Fn935(m, a+2272)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 7
	*(*int64)(unsafe.Add(b, uint32(a)+2264)) = c
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+2256)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2240)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+2248)) = c
	t = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	u = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	v = *(*int64)(unsafe.Add(b, uint32(a)+2208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+2216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = w
	Fn380(m, a+2224, l1, a+112, a+96, a+80, a+64)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = y
	Fn701(m, a+144, l1, a+48)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(a)+152))
	if r != 7 {
		goto d
	}
	D = *(*float64)(unsafe.Add(b, uint32(a)+144))
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto e
	}
d:
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	z = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	C = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = C
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = B
	Fn717(m, a+2272, l1, a+32, a+16, a)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(b, uint32(l0))) = i
	m.G0 = a + 4320
	return
a:
	return
}
func Fn94(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, o, p, q, c, r, s, t, u, v, w, e, x, f int32
	var g, y, z, A int32
	var B, C, h, D, E, F, G, H, d, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, i int64
	var j, V, k float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+192)) < 131073 {
		goto c
	}
	Fn935(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn2643(m, b+176, b+112, 87824, 1464056)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	j = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	V = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = V
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	Fn790(m, b+128, l1, b+96, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = int64(*(*uint32)(unsafe.Add(a, uint32(b)+136)))
	k = *(*float64)(unsafe.Add(a, uint32(b)+128))
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn2643(m, b+160, b+48, 87904, 1464128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if t == 0 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn1562(m, b+144, b+32, 87976, b+16, 1464200, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if d != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(k) != 0 {
		goto d
	}
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn254(m, b+128, l1, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2240
	return
a:
	return
f:
	Fn2532(m, 42, 67560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(d)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = k
	if uint32(base.I32_wrap_i64(d)) < 3 {
		goto b
	}
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e == w {
		goto e
	}
	if uint32(l1) < uint32(e) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	f = int32(uint32(l1) >> 5)
	g = x + f&134217472 + f&224
	T = *(*int64)(unsafe.Add(a, uint32(g)))
	U = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if T&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(U^-1) == 0 {
		goto e
	}
g:
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(l1)>>9)))) = uint8(z)
e:
	goto b
	goto b
}
func Fn104(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, i, j, k, c, l, n, o, p, q, r, s int32
	var d, e, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, f int64
	var K, L, g, N float64
	h = m.G0
	b = h - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+160)) < 131073 {
		goto b
	}
	Fn935(m, b+160)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	K = *(*float64)(unsafe.Add(a, uint32(c)+360))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+368)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = K
	if e != 1 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
d:
	L = *(*float64)(unsafe.Add(a, uint32(b)+144))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+368)) = uint8(n)
	g = base.F64_add(L, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = g
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = x
	N = *(*float64)(unsafe.Add(a, uint32(c)+376))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = N
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn2643(m, b+128, b+80, 69792, 1395656)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn1716(m, b+112, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if q != 0 {
		goto e
	}
	Fn2532(m, 42, 67560)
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
c:
	v = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	Fn1020(m, b+144, b+96)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	goto d
e:
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1562(m, b+112, b+16, 69792, b, 1395728, 1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2224
	return
}
func Fn119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, y, c, z, A, B, C, h, i, j, D, k, l int32
	var n, E int32
	var F, o, G, H, I, p, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, q int64
	var X, Y, Z, d, r, f, s, e, t, g, u float64
	v = m.G0
	b = v - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+176)) < 131073 {
		goto b
	}
	Fn935(m, b+176)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	c = y + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2624)))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = F
	X = *(*float64)(unsafe.Add(a, uint32(c)+2616))
	*(*float64)(unsafe.Add(a, uint32(l2))) = X
	Y = *(*float64)(unsafe.Add(a, uint32(c)+2632))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Y
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2640)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn104(m, b+144, l1, b+96, b+80)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(c)+2648))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = Z
	p = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2656)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn104(m, b+144, l1, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	Fn2643(m, b+144, b+32, 109984, 1423664)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if R == 1 {
		h = b + 160
		goto c
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	Fn1032(m, b+128, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	h = b + 128
c:
	d = *(*float64)(unsafe.Add(a, uint32(h)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	j = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
e:
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if U == 1 {
		k = b + 144
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn1032(m, b+112, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = b + 112
f:
	e = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
h:
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2624)) = uint8(E)
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(c)+2616)) = base.F64_convert_i32_s(n | j)
	m.G0 = b + 2224
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		i = 0
		goto i
	}
	r = float64(4.294967296e+09)
	f = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(f, float64(0)) != 0 {
		goto j
	}
	s = f
k:
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
i:
	j = i
	goto e
j:
	s = base.F64_add(f, r)
	goto k
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		l = 0
		goto l
	}
	t = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), t)), e)
	if base.F64_lt(g, float64(0)) != 0 {
		goto m
	}
	u = g
n:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
l:
	n = l
	goto h
m:
	u = base.F64_add(g, t)
	goto n
}
func Fn123(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, c, s, t, u, v, w, e, x, f, g int32
	var y, z, A int32
	var h, B, C, D, d, E, F, G, H, I, i, J, K, L, j, N int64
	var O, k int64
	var P, l, Q, R, S float64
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
	Fn935(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto b
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn2643(m, b+160, b+80, 87784, 1423304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if D != 1 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_ne(P, float64(22)) != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	l = *(*float64)(unsafe.Add(a, uint32(c)+2664))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2672)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn2643(m, b+128, b+64, 69792, 1423376)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn104(m, b+112, l1, b+48, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(c)+2680))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = Q
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2688)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	J = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn104(m, b+96, l1, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2704)))
	if v != 7 {
		goto a
	}
	R = *(*float64)(unsafe.Add(a, uint32(c)+2696))
	if base.I32_trunc_sat_f64_u(R) != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+2696)) = S
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+2704)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto a
	}
	w = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e == w {
		goto a
	}
	if uint32(l1) < uint32(e) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	f = int32(uint32(l1) >> 5)
	g = x + f&134217472 + f&224
	N = *(*int64)(unsafe.Add(a, uint32(g)))
	O = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if N&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(O^-1) == 0 {
		goto a
	}
e:
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(l1)>>9)))) = uint8(z)
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2224
	return
b:
	return
d:
	Fn124(m, b+160, l1)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, b, R, S, n, v, w, T, x, y, o, f, U, V, W, X int32
	var g, Y, Z, h, z, A, B, aa, C, ab, D, E, p, i, ac, ad int32
	var ae, af, j, ag, ah, k, F, G, H, d, ai, aj, I, ak, al, c int32
	var am, e, q, J, r, an, ao, ap, s, t, u, aq, ar, K, L, as int32
	var at int32
	var au, av, aw, ax, N, O, ay, P, az, aA, aB, aC, l, aD, aE, aF int64
	var aG, aH, aI, aJ int64
	var aK, aL, aM float64
	Q = m.G0
	b = Q - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+224)) < 131073 {
		goto b
	}
	Fn935(m, b+224)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	v = n + l1
	au = int64(*(*uint8)(unsafe.Add(a, uint32(v)+1136)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = au
	aK = *(*float64)(unsafe.Add(a, uint32(v)+1128))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = aK
	w = b + 192
	T = 2
	x = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	o = x * 12
	f = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if uint32(U) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = f + y
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(f)>>4)))) = uint8(W)
	g = f
d:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(g)
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	h = Z + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	z = g + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto e
	}
	B = A
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = B
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aw
	Fn2643(m, b+176, b+112, 72968, 1209968)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	aL = *(*float64)(unsafe.Add(a, uint32(b)+176))
	ax = *(*int64)(unsafe.Add(a, uint32(b)+184))
	C = b + 176
	ab = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[8]))))
	p = D * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	ac = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(ac) <= uint32(i) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = i + E
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	ae = 7
	*(*uint8)(unsafe.Add(a, uint32(ad+int32(uint32(i)>>4)))) = uint8(ae)
	j = i
h:
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_convert_i32_u(j)
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	k = ah + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(ab)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(ag)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	F = j + 16
	G = 2147483647
	if uint32(F) < uint32(G) {
		goto i
	}
	H = G
j:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = H
	aM = *(*float64)(unsafe.Add(a, uint32(b)+176))
	d = n + base.I32_trunc_sat_f64_u(aM)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ax)
	ai = 7
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aL
	aj = 2
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(aj)
	I = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[12])))
	if I != 0 {
		goto k
	}
	ak = 0
	al = m.G0
	c = al - 32
	m.G0 = c
	am = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[13])))
	q = Fn2603(m, e, e)
	a = m.M
	J = e << 3
	if J == ak {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+an, r+98296, J)
l:
	if e < 1 {
		goto m
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[1]))
	s = 98296
	t = ao
	u = ap
n:
	N = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if N&-8796093022208 != -1618481116086272 {
		K = u
		goto o
	}
	aq = Fn2612(m, base.I32_wrap_i64(N))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aq)
	O = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = O
	ay = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ay
	Fn2609(m, q, t, c)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	K = ar
o:
	L = t + 1
	if e != L {
		s = s + 8
		t = L
		u = K
		goto n
	}
m:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(q)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	az = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aB
	Fn1487(m, b+144, b+96, 1063232, b+80)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
p:
	aC = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	aD = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aJ
	Fn2470(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	X = Fn2534(m, y, 7)
	a = m.M
	g = X
	goto d
e:
	B = z
	goto f
g:
	af = Fn2534(m, E, 7)
	a = m.M
	j = af
	goto h
i:
	H = F
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(I)
	goto p
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, d, t, e, f, g int32
	var c, h, i, u, v, w, x, j, k, y, z, A, B, C, D, E int64
	var F, G, H, I, J int64
	var K, L float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+192)) < 131073 {
		goto b
	}
	Fn935(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	h = 4680462120012218368
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	Fn1121(m, b+176, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(K, float64(0)) != 0 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	Fn2643(m, b+160, b+32, 83320, 1106936)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = b + 160
e:
	A = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 0 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	L = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(L) != 0) != 0 {
		g = e
		goto g
	}
c:
	g = b
g:
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
h:
	m.G0 = b + 2240
	return
a:
	return
d:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	k = 4679405489337925632
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn1541(m, b+160, b+64, -199021106)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	Fn2643(m, b+144, b+48, 83320, 1107008)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = b + 144
	goto e
f:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto h
}
func Fn264(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, e, p, q, r int32
	var c, s, t, u, v, w, x, y, z, A, B, C, D, E, F int64
	var d, f, g, h float64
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
	Fn935(m, b+176)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Fn2643(m, b+160, b+96, 73896, 1391552)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	n = Fn2624(m, b+80, 94008, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	d = base.F64_convert_i32_s(n)
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	f = float64(0)
	if base.F64_gt(d, f)|base.F64_lt(d, f) != 0 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	Fn2643(m, b+144, b+64, 73896, 1391624)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	e = Fn2624(m, b+48, 94016, 2)
	a = m.M
	if e != 0 {
		goto d
	}
	h = base.F64_convert_i32_u(e)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
c:
	m.G0 = b + 2224
	return
a:
	return
d:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	Fn2643(m, b+128, b+32, 94816, 1391696)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	Fn2643(m, b+112, b+16, 99352, 1391768)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	r = Fn2624(m, b, 98264, 7)
	a = m.M
	if r != 0 {
		goto f
	}
	g = float64(1)
g:
	h = g
	goto e
f:
	g = float64(0)
	goto g
}
func Fn278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, u, v, w, x, c, y, e, z, f, g, A, B, C int32
	var h, D, i, j, E, F, G, H, I, J, K int32
	var d, L, N, k, O, P, l, Q, R, n, S, o, p, q, T, U int64
	var V, W, X, Y, Z, aa, ab, r int64
	var ac, ad, ae, af float64
	s = m.G0
	b = s - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+192)) < 131073 {
		goto d
	}
	Fn935(m, b+192)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	v = Fn2624(m, b+96, 89896, 7)
	a = m.M
	if v == 0 {
		goto f
	}
	Fn277(m, b+144, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = x + l1
	ac = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(c)+1384)) = ac
	k = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1392)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto b
	}
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	if e == y {
		goto b
	}
	if uint32(l1) < uint32(e) {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	f = int32(uint32(l1) >> 5)
	g = z + f&134217472 + f&224
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	P = *(*int64)(unsafe.Add(a, uint32(g)+16))
	if O&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(P^-1) == 0 {
		goto b
	}
g:
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(l1)>>9)))) = uint8(B)
b:
	ad = *(*float64)(unsafe.Add(a, uint32(l6)))
	*(*float64)(unsafe.Add(a, uint32(c)+1416)) = ad
	l = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+1424)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto c
	}
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	if h == C {
		goto c
	}
	if uint32(l1) < uint32(h) {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[5]))
	i = int32(uint32(l1) >> 5)
	j = D + i&134217472 + i&224
	Q = *(*int64)(unsafe.Add(a, uint32(j)))
	R = *(*int64)(unsafe.Add(a, uint32(j)+16))
	if Q&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(R^-1) == 0 {
		goto c
	}
h:
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(E+int32(uint32(l1)>>9)))) = uint8(F)
c:
	ae = *(*float64)(unsafe.Add(a, uint32(c)+1384))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1392)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn2643(m, b+160, b+80, 95192, 1170440)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(c)+1400))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = af
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1408)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	p = 4681270810814447616
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	T = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Fn1720(m, b+128, b+64, b+48, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto i
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
j:
	m.G0 = b + 2240
	return
a:
	return
f:
	Y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	I = Fn2624(m, b, 89784, 8)
	a = m.M
	if I == 0 {
		goto e
	}
	Fn277(m, b+144, l1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto e
i:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto j
}
func Fn295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, i, x, y, j, k, l, z, A, e, f, g int32
	var B int32
	var d, n, o, C, D, p, E, F, G, q, H, I, J, K, L, N int64
	var O, P, Q, R, S int64
	var T, c, r, h, s, U float64
	t = m.G0
	b = t - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+208)) < 131073 {
		goto b
	}
	Fn935(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	i = w + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	T = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = T
	if n == d {
		goto d
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	p = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	Fn1170(m, b+160, b+96, b+80, 775144822)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if E == 1 {
		j = b + 160
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn1032(m, b+112, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = b + 112
e:
	c = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(l | 2)
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	Fn1562(m, b+176, b+48, 98264, b+32, 1449800, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto h
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	U = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(U) != 0) != 0 {
		g = e
		goto i
	}
c:
	g = b
i:
	P = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
j:
	m.G0 = b + 2256
	return
a:
	return
d:
	Fn2532(m, 42, 67560)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto k
	}
	r = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), r)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto l
	}
	s = h
m:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
k:
	l = k
	goto g
l:
	s = base.F64_add(h, r)
	goto m
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto j
}
func Fn299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, e, r, s, t, u, v, w, x int32
	var f, g, y, h, i, j, k, z, A, B, C, d, D, E, c, F int64
	var G, H, I, J, K, L, N int64
	var O, l float64
	n = m.G0
	b = n - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+256)) < 131073 {
		goto b
	}
	Fn935(m, b+256)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	e = q + l1
	g = int64(*(*uint8)(unsafe.Add(a, uint32(e)+256)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	O = *(*float64)(unsafe.Add(a, uint32(e)+248))
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn2643(m, b+224, b+128, 70472, 1319192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn1713(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn2643(m, b+160, b+64, 69792, 1319264)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+160))
	d = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	if d == 0 {
		goto d
	}
	if d != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto c
	}
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn1724(m, b+208, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if v == 0 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1562(m, b+192, b+16, 69792, b, 1319336, 1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
c:
	m.G0 = b + 2304
	return
a:
	return
e:
	Fn2532(m, 42, 67560)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn302(m *base.Module) {
	a := m.M
	var ac, b, w, x, n, e, ad, ae, af, ag, f, ah, y, ai, z, aj int32
	var A, ak, B, C, o, g, al, am, an, ao, h, ap, aq, i, D, E int32
	var F, G, ar, H, I, p, j, as, at, au, av, k, aw, ax, l, J int32
	var K, L, ay, az, q, aA, aB, c, aC, d, r, N, s, aD, aE, aF int32
	var t, u, v, aG, aH, O, P, aI, aJ, aK, Q, aL, R, aM, S, aN int32
	var aO, aP int32
	var aQ, aR, aS, T, U, aT, V, aU, aV, aW, W, X, Y, Z, aX, aY int64
	var aZ, a0, aa, ab, a1, a2, a3, a4 int64
	var a5, a6 float64
	_ = aK
	ac = m.G0
	b = ac - 224
	m.G0 = b
	w = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	n = w * 12
	e = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	ad = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if uint32(ad) <= uint32(e) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = e + x
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = 37
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(e)>>4)))) = uint8(af)
	f = e
c:
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah+f))) = 0
	y = 0
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	z = ai + f + y
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(y)
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(aj+f)+4)) = 1
	A = b + 208
	ak = 2
	B = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[8]))))
	o = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	al = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if uint32(al) <= uint32(g) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = g + C
	am = *(*int32)(unsafe.Add(a, _consts[11]))
	an = 7
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(g)>>4)))) = uint8(an)
	h = g
e:
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(A))) = base.F64_convert_i32_u(h)
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aq + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ak)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(ap)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	D = h + 16
	E = 2147483647
	if uint32(D) < uint32(E) {
		goto f
	}
	F = E
g:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = F
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aR
	G = b + 176
	ar = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[8]))))
	p = H * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	as = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(as) <= uint32(j) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = j + I
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = 7
	*(*uint8)(unsafe.Add(a, uint32(at+int32(uint32(j)>>4)))) = uint8(au)
	k = j
i:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(k)
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	l = ax + k
	*(*uint16)(unsafe.Add(a, uint32(l)+2)) = uint16(ar)
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(aw)
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 65536
	J = k + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto j
	}
	L = K
k:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = L
	ay = 0
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+176))
	q = az + base.I32_trunc_sat_f64_u(a5)
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(q)+24)) = a6
	aS = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(aS)
	aA = 1
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(aA)
	aB = m.G0
	c = aB - 32
	m.G0 = c
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(aC)+uint32(_consts[15])))
	r = Fn2603(m, d, d)
	a = m.M
	N = d << 3
	if N == ay {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = *(*int32)(unsafe.Add(a, uint32(s+r)+4))
	base.MemoryCopy(m, s+aD, s+66992, N)
l:
	if d < 1 {
		goto m
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	t = 66992
	u = aE
	v = aF
n:
	T = *(*int64)(unsafe.Add(a, uint32(v+t)))
	if T&-8796093022208 != -1618481116086272 {
		O = v
		goto o
	}
	aG = Fn2612(m, base.I32_wrap_i64(T))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(aG)
	U = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	aT = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = aT
	Fn2609(m, r, u, c)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, _consts[1]))
	O = aH
o:
	P = u + 1
	if d != P {
		t = t + 8
		u = P
		v = O
		goto n
	}
m:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(r)
	V = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	aU = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aW
	Fn1487(m, b+144, b+96, 1052208, b+80)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, _consts[16])) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, _consts[17])) = X
	Y = 4679337869372817408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn1170(m, b+144, b+64, b+48, -1057653075)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto a
	}
	aK = 8
	aX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, _consts[18])) = aX
	Q = 0
	aY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, _consts[19])) = aY
	aZ = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = a0
	aL = *(*int32)(unsafe.Add(a, _consts[22]))
	R = Fn2512(m, Q, 6)
	a = m.M
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + aM
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = Q
	*(*int32)(unsafe.Add(a, uint32(S))) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(R)
	aN = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if aN != 0 {
		goto p
	}
	Fn2532(m, 42, 67560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ag = Fn2534(m, x, 37)
	a = m.M
	f = ag
	goto c
d:
	ao = Fn2534(m, C, 7)
	a = m.M
	h = ao
	goto e
f:
	F = D
	goto g
h:
	av = Fn2534(m, I, 7)
	a = m.M
	k = av
	goto i
j:
	L = J
	goto k
a:
	return
p:
	aa = 4679340618151886848
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a4
	Fn1173(m, b+144, b+32, b+16, b, -1855019378)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	m.G0 = b + 224
	return
}
func Fn305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, g, c, d, u, e, f, v, h, i, j, w, x int32
	var y, z int32
	var k, A, B, C, D, l, n, o, p, E, F, G, H, I, J, K int64
	var L, N, O, q int64
	var P, Q float64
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
	Fn935(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if A == 7 {
		goto d
	}
	d = g
e:
	if d == 0 {
		e = g
		goto f
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = u
f:
	if e == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[23])))
	if int32(uint32(f)>>16) != e {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	h = c + v
	i = f & 65535
	j = i << 3
	B = int64(*(*uint8)(unsafe.Add(a, uint32(h+i+j&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	Q = *(*float64)(unsafe.Add(a, uint32(h+j+f&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = Q
g:
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn2643(m, b+144, b+80, 67424, 1075400)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	p = 4679395043977461760
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn2470(m, b+128, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
i:
	m.G0 = b + 2224
	return
a:
	return
d:
	d = base.I32_trunc_sat_f64_u(P)
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn1556(m, b+128, b+96, 67624, 1075328)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	goto i
}
func Fn316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, u, v, w, x, d, e, f int32
	var c, i, j, y, z, A, B, C, k, l, D, E, n, F, G, H int64
	var I, g, J, K, L, N, O, P, Q, R int64
	var o, S, T, U, V, h, W float64
	p = m.G0
	b = p - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+224)) < 131073 {
		goto b
	}
	Fn935(m, b+224)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	i = 4680613302861037568
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn1121(m, b+176, b+128, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	o = float64(0)
	S = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(S, o) != 0 {
		goto e
	}
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn2643(m, b+176, b+32, 85520, 1108304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	T = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = T
	g = C
c:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = h
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if x == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		f = d
		goto g
	}
d:
	f = b
g:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
h:
	m.G0 = b + 2272
	return
a:
	return
e:
	k = 4680614402372665344
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn1121(m, b+176, b+96, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	n = 1
	U = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(U, float64(0)) != 0 {
		h = o
		g = n
		goto c
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn2643(m, b+192, b+64, 85536, 1108376)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn1032(m, b+176, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = base.F64_neg(V)
	g = n
	goto c
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto h
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, L, l, c, n, d, N, O, P, Q, R, S, T, U int32
	var V, W, X, Y, Z, aa, ab, ac, o, p, ad, ae, af, q, ag, r int32
	var s, ah, ai, t, u, v, h, f, aj, ak, al, am, e, an, w, g int32
	var x, y, ao, z, ap, A, B, aq, ar, as, i, at int32
	var C, D, E, F, G, au, av, H, aw, ax, ay, az, I, aA, aB, aC int64
	var aD, aE int64
	var j, aF, k, aG, aH, aI float64
	J = m.G0
	b = J - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+144)) < 131073 {
		goto a
	}
	Fn935(m, b+144)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
a:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2480)))
	C = base.I64_extend_i32_u(n)
	D = C & 255
	j = *(*float64)(unsafe.Add(a, uint32(c)+2472))
	if C&127 != 67 {
		p = n
		E = D
		k = j
		goto g
	}
	d = base.I32_trunc_sat_f64_u(j)
	N = *(*int32)(unsafe.Add(a, _consts[24]))
	if N != d {
		goto h
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[25])) = O
h:
	P = *(*int32)(unsafe.Add(a, _consts[26]))
	if P != d {
		goto i
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[27])) = Q
i:
	R = *(*int32)(unsafe.Add(a, _consts[28]))
	if R != d {
		goto j
	}
	S = 0
	*(*int32)(unsafe.Add(a, _consts[29])) = S
j:
	T = *(*int32)(unsafe.Add(a, _consts[30]))
	if T != d {
		goto k
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[31])) = U
k:
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	if V != d {
		goto l
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[33])) = W
l:
	X = *(*int32)(unsafe.Add(a, _consts[34]))
	if X != d {
		goto m
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[35])) = Y
m:
	Z = *(*int32)(unsafe.Add(a, _consts[36]))
	if Z != d {
		goto n
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[37])) = aa
n:
	ab = *(*int32)(unsafe.Add(a, _consts[38]))
	if ab != d {
		goto o
	}
	ac = 0
	*(*int32)(unsafe.Add(a, _consts[39])) = ac
o:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2480)))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+2472))
	p = o
	E = base.I64_extend_i32_u(o) & 255
	k = aF
g:
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = k
	if p&255 != 1 {
		goto p
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(ad)
	*(*float64)(unsafe.Add(a, uint32(c)+2472)) = base.F64_add(k, float64(1))
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2496)))
	if t != 7 {
		i = t
		goto d
	}
	aH = *(*float64)(unsafe.Add(a, uint32(c)+2488))
	if base.I32_trunc_sat_f64_u(aH) != 0 {
		i = 7
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	h = u * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	aj = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(aj) <= uint32(f) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = f + v
	ak = *(*int32)(unsafe.Add(a, _consts[11]))
	al = 72
	*(*uint8)(unsafe.Add(a, uint32(ak+int32(uint32(f)>>4)))) = uint8(al)
	e = f
r:
	an = 0
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	g = w + e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = an
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	x = e + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, w+x, int32(0), int32(32))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l+e))) = y
	*(*float64)(unsafe.Add(a, uint32(c)+2488)) = base.F64_convert_i32_u(e)
	ao = 72
	*(*uint8)(unsafe.Add(a, uint32(c)+2496)) = uint8(ao)
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == y {
		goto e
	}
	if uint32(l1) < uint32(z) {
		goto s
	}
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	A = int32(uint32(l1) >> 5)
	B = ap + A&134217472 + A&224
	ay = *(*int64)(unsafe.Add(a, uint32(B)))
	az = *(*int64)(unsafe.Add(a, uint32(B)+16))
	if ay&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(az^-1) == 0 {
		goto e
	}
s:
	aq = *(*int32)(unsafe.Add(a, _consts[6]))
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(l1)>>9)))) = uint8(ar)
e:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2496)))
	i = as
d:
	aI = *(*float64)(unsafe.Add(a, uint32(c)+2488))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = aI
	I = base.I64_extend_i32_u(i) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	aD = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	Fn323(m, l0, l1, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at == 0 {
		m.G0 = b + 2192
		return
	}
b:
	return
p:
	F = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	au = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn1035(m, b+96, b+64, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	aG = *(*float64)(unsafe.Add(a, uint32(b)+96))
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*uint8)(unsafe.Add(a, uint32(c)+2480)) = uint8(H)
	*(*float64)(unsafe.Add(a, uint32(c)+2472)) = aG
	if uint32(base.I32_wrap_i64(H)) < 3 {
		goto c
	}
	af = 0
	q = *(*int32)(unsafe.Add(a, _consts[4]))
	if q == af {
		goto f
	}
	if uint32(l1) < uint32(q) {
		goto t
	}
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	r = int32(uint32(l1) >> 5)
	s = ag + r&134217472 + r&224
	aw = *(*int64)(unsafe.Add(a, uint32(s)))
	ax = *(*int64)(unsafe.Add(a, uint32(s)+16))
	if aw&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(ax^-1) == 0 {
		goto f
	}
t:
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(l1)>>9)))) = uint8(ai)
f:
	goto c
q:
	am = Fn2534(m, v, 72)
	a = m.M
	e = am
	goto r
}
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, f, h, e, x, y, c, i, g, z int32
	var A, B, j, C, D, E int32
	var k, F, G, H, I, J, K, L, N, O, l, d, n, o, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, p, q, ag float64
	r = m.G0
	b = r - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+176)) < 131073 {
		goto c
	}
	Fn935(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn1562(m, b+160, b+96, 88784, b+80, 1278872, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	f = w + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2848)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	ad = *(*float64)(unsafe.Add(a, uint32(f)+2840))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ad
	h = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if h != 33 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	e = b + 112
	x = 0
	y = m.G0
	c = y - 48
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(b+64)))
	g = i + base.I32_trunc_sat_f64_u(ae)
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if z == x {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if A != 0 {
		goto h
	}
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = l
a:
	o = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = o
	P = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	j = base.I32_wrap_i64(o)
	if j == 33 {
		goto i
	}
	if j != 6 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
d:
	m.G0 = c + 48
	S = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	C = Fn2624(m, b+48, 7560, 8)
	a = m.M
	q = base.F64_convert_i32_s(C)
k:
	if base.F64_eq(q, float64(0)) != 0 {
		goto l
	}
	U = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
m:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn334(m, l0, l1, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = b + 2224
		return
	}
b:
	return
e:
	Fn2532(m, 42, 67560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if h == 6 {
		goto n
	}
	p = float64(0)
o:
	q = p
	goto k
h:
	B = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d = *(*int64)(unsafe.Add(a, uint32(i+B)))
	if d == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2513(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto d
i:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = R
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	af = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	goto d
n:
	p = float64(1)
	goto o
l:
	W = int64(*(*uint8)(unsafe.Add(a, uint32(f)+3072)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	ag = *(*float64)(unsafe.Add(a, uint32(f)+3064))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = ag
	goto m
}
func Fn348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, i, y, z, j, k, l, n, A, B, e, f int32
	var g, C int32
	var d, o, p, D, E, q, F, G, H, r, I, J, K, L, N, O int64
	var P, Q, R, S, T int64
	var U, c, s, h, t, V float64
	u = m.G0
	b = u - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+208)) < 131073 {
		goto b
	}
	Fn935(m, b+208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	i = x + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	U = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = U
	if o == d {
		goto d
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	D = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	q = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	Fn1170(m, b+160, b+96, b+80, 775144822)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if F == 1 {
		j = b + 160
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn1032(m, b+112, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = b + 112
e:
	c = *(*float64)(unsafe.Add(a, uint32(j)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	n = 1
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(l | n)
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	Fn1562(m, b+176, b+48, 98264, b+32, 1449656, n)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto c
	}
	if f&2147483519 == 67 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		g = e
		goto i
	}
c:
	g = b
i:
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
j:
	m.G0 = b + 2256
	return
a:
	return
d:
	Fn2532(m, 42, 67560)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto k
	}
	s = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), s)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto l
	}
	t = h
m:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(t))
k:
	l = k
	goto g
l:
	t = base.F64_add(h, s)
	goto m
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto j
}
func Fn358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, u int32
	var v, w, x float64
	var d, y, z, A, e, f, g, B, C, h, D, E, F, G, H, I int64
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
	Fn935(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn2643(m, b+160, b+80, 68536, 1078784)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	p = Fn2624(m, b+64, 68600, 7)
	a = m.M
	if p == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	if e == 0 {
		goto d
	}
	f = 4679447270779781120
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1562(m, b+128, b+48, 68536, b+32, 1078856, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = x
	if h == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1562(m, b+96, b+16, 4392, b, 1078928, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
g:
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn2532(m, 42, 67560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2532(m, 42, 67560)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
}
func Fn388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, f, w, x, g, h, i, j, y, z, A int32
	var d, k, l, B, C, n, D, E, F, o, G, H, I, J, K, p int64
	var L, c, q, e, r float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+176)) < 131073 {
		goto b
	}
	Fn935(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	f = v + l1
	k = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	L = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	if k == d {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	n = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn1170(m, b+144, b+64, b+48, 775144822)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if D == 1 {
		g = b + 144
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn1032(m, b+80, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = b + 80
d:
	c = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	j = 1
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(i | j)
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn1562(m, b+112, b+16, 98264, b, 1305008, j)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
h:
	m.G0 = b + 2224
	return
a:
	return
c:
	Fn2532(m, 42, 67560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		h = 0
		goto i
	}
	q = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), q)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto j
	}
	r = e
k:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(r))
i:
	i = h
	goto f
j:
	r = base.F64_add(e, q)
	goto k
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto h
}
func Fn409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, u int32
	var v, w, x float64
	var d, y, z, A, e, f, g, B, C, h, D, E, F, G, H, I int64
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
	Fn935(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	Fn2643(m, b+160, b+80, 68536, 1079000)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	p = Fn2624(m, b+64, 68600, 7)
	a = m.M
	if p == 0 {
		goto c
	}
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	w = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = w
	if e == 0 {
		goto d
	}
	f = 4679448370291408896
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1562(m, b+128, b+48, 68536, b+32, 1079072, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	h = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	x = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = x
	if h == 0 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1562(m, b+96, b+16, 68584, b, 1079144, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
g:
	m.G0 = b + 2240
	return
a:
	return
e:
	Fn2532(m, 42, 67560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2532(m, 42, 67560)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	goto g
}
func Fn438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, e, i, f, B, C, c, k, j, D, E, F int32
	var l, G, H, I, J int32
	var n, K, L, o, d, p, q, N, O, P, Q, R, r, h, S, s int64
	var g, t, T, U, V, u int64
	var W, X, Y, v, w, Z, aa float64
	x = m.G0
	b = x - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+224)) < 131073 {
		goto c
	}
	Fn935(m, b+224)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
c:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	e = A + l1
	W = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = W
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = base.I64_extend_i32_u(i)
	if i != 33 {
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	f = b + 176
	B = 0
	C = m.G0
	c = C - 48
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(b+96)))
	j = k + base.I32_trunc_sat_f64_u(X)
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if D == B {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if E != 0 {
		goto g
	}
f:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
a:
	q = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q
	N = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	l = base.I32_wrap_i64(q)
	if l == 33 {
		goto h
	}
	if l != 6 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665034322607079424
d:
	m.G0 = c + 48
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	G = Fn2624(m, b+80, 7560, 8)
	a = m.M
	w = base.F64_convert_i32_s(G)
j:
	if base.F64_eq(w, float64(0)) != 0 {
		goto k
	}
	Z = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = Z
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	Fn1724(m, b+160, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
l:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto m
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
n:
	m.G0 = b + 2272
	return
b:
	return
e:
	if i == 6 {
		goto o
	}
	v = float64(0)
p:
	w = v
	goto j
g:
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+F)))
	if d == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = p
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2513(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(f))) = 4665051914793123840
	goto d
h:
	O = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 195
	Y = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(Y))
	goto d
o:
	v = float64(1)
	goto p
k:
	aa = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aa
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	Fn1713(m, b+160, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto l
m:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	goto n
}
func Fn454(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, c, q, r, g, s, h, t, u, d, e, f int32
	var v, i, w, x, j, y float64
	var k, z, A, B, C, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R int64
	l = m.G0
	b = l - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+224)) < 131073 {
		goto b
	}
	Fn935(m, b+224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	Fn2643(m, b+192, b+96, 70968, 1090304)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn1724(m, b+176, b+80, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = i
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(g) & 255
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if E == 1 {
		h = b + 176
		goto d
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn1032(m, b+128, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = b + 128
d:
	w = *(*float64)(unsafe.Add(a, uint32(h)))
	if g&255 == 1 {
		j = i
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn1032(m, b+112, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = x
e:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_sub(w, j)
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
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
		goto g
	}
c:
	f = b
g:
	O = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
h:
	m.G0 = b + 2272
	return
a:
	return
f:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	goto h
}
func Fn487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var k, b, l, n, o, p, c, q, r, s, t, e, u, v int32
	var d, w, x, y, f, g, z, A, B, C, D, E, h, i, F, G int64
	var H, I, J, K, j int64
	var L, N, O, P float64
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
	Fn935(m, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn2643(m, b+128, b+112, 91944, 1153016)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if y&4294967167 != 67 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = L
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	N = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = N
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	Fn484(m, b+128, q, b+32, b+16, b)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto e
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
f:
	m.G0 = b + 2224
	return
a:
	return
c:
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn2643(m, b+128, b+96, 92096, 1153448)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+128))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = O
	h = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	e = t + l1
	P = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = P
	i = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	Fn1713(m, b+128, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto d
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto f
}
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, h, t, u, v, e, f, g, w, x int32
	var y, i, j, z float64
	var d, k, A, B, C, l, D, E, F, G, H, I, J, K, L, N int64
	var c, n, o, O, P int64
	p = m.G0
	b = p - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+304)) < 131073 {
		goto b
	}
	Fn935(m, b+304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	h = s + l1
	y = *(*float64)(unsafe.Add(a, uint32(h)+168))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = y
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+176)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn1713(m, b+272, b+160, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if 1 < uint64(l+-1) {
		goto f
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+272))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	n = 4679465412721639424
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = n
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	Fn1015(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn2530(m, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto g
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	e = b + 96
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto e
	}
	if f&2147483519 == 67 {
		goto e
	}
	z = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(z) != 0) != 0 {
		g = e
		goto h
	}
e:
	g = b + 80
h:
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
i:
	m.G0 = b + 2352
	return
f:
	if l == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	u = Fn2518(m, b+112)
	a = m.M
	if u == 0 {
		goto d
	}
	goto c
g:
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	goto i
}
func Fn500(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, f, g, e, d, B, C, D, E, c, F, h, G int32
	var i, H, I, J, j, K, k, L, l, n, N, O, P, Q, R, S int32
	var T, U, o, V, p, W, X int32
	var q, r, s, t, Y, Z, u, v, aa, ab, ac, ad, w, ae, af, ag int64
	var ah, ai, aj, ak, x int64
	var al float64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+208)) < 131073 {
		goto c
	}
	Fn935(m, b+208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	f = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[8]))))
	e = f * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if uint32(B) <= uint32(d) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = d + g
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	D = 37
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(D)
	c = d
e:
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(F+c))) = 0
	h = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	i = G + c + h
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(h)
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(H+c)+4)) = 1
	r = 4679347764977467392
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	Fn1468(m, b+176, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+176))
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	j = c + J
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(j)+8)) = al
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto b
	}
	K = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k == K {
		goto b
	}
	if uint32(c) < uint32(k) {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, _consts[5]))
	l = int32(uint32(c) >> 5)
	n = L + l&134217472 + l&224
	Y = *(*int64)(unsafe.Add(a, uint32(n)))
	Z = *(*int64)(unsafe.Add(a, uint32(n)+16))
	if Y&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(Z^-1) == 0 {
		goto b
	}
f:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(c)>>9)))) = uint8(O)
b:
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = 4679351063512350720
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn1468(m, b+192, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Q != 0 {
		goto g
	}
	Fn2532(m, 42, 67560)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	E = Fn2534(m, g, 37)
	a = m.M
	c = E
	goto e
g:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	Fn1562(m, b+176, b+80, 69064, b+64, 1089224, 1)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[22]))
	o = Fn2512(m, T, 6)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + V
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(p))) = U + 78
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(o)
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn1562(m, b+128, b+48, 70712, b+32, 1089512, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn1562(m, b+128, b+16, 70776, b, 1089584, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2256
	return
}
func Fn504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q int32
	var c, r, s, t, u, e, f, v, w, x, y, g, z, A, h, B int64
	var C, D, E, i int64
	var F float64
	j = m.G0
	b = j - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+208)) < 131073 {
		goto c
	}
	Fn935(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	Fn505(m, b+160, l1, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if d < 6 {
		goto b
	}
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(F) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	f = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1158(m, b+192, b+80, b+64)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	g = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	h = 4681227380105150464
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	Fn1199(m, b+176, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn505(m, b+160, l1, b+16, b)
	a = m.M
	q = m.ExcPending
	if q == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2256
		return
	}
a:
	return
b:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	goto d
}
func Fn560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, b, J, K, k, e, L, N, s, O, t, u, l, f, P, Q int32
	var R, S, g, T, U, h, v, w, x, i, V, W, y, X, Y, c int32
	var Z, d, n, z, o, aa, ab, ac, p, q, r, ad, ae, A, B, af int32
	var ag, ah int32
	var C, D, ai, aj, ak, al, am, E, F, an, G, ao, ap, aq, j, ar int64
	var as, at, au, av, aw, ax, ay, H int64
	var az, aA, aB float64
	I = m.G0
	b = I - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+208)) < 131073 {
		goto b
	}
	Fn935(m, b+208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
b:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	e = k + l1
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))))
	if L != 1 {
		goto c
	}
	az = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
	if base.F64_eq(az, float64(0)) != 0 {
		goto d
	}
c:
	aA = *(*float64)(unsafe.Add(a, uint32(e)+1624))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aA
	D = int64(*(*uint8)(unsafe.Add(a, uint32(e)+1632)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	Fn2643(m, b+160, b+96, 99488, 1359080)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	s = b + 144
	O = 2
	t = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	l = t * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	P = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if uint32(P) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))) = f + u
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	R = 7
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(f)>>4)))) = uint8(R)
	g = f
f:
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(s))) = base.F64_convert_i32_u(g)
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	h = U + g
	*(*uint16)(unsafe.Add(a, uint32(h)+2)) = uint16(O)
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(T)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 65536
	v = g + 16
	w = 2147483647
	if uint32(v) < uint32(w) {
		goto g
	}
	x = w
h:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = x
	al = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	aB = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = k + base.I32_trunc_sat_f64_u(aB)
	V = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = 0
	W = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(W)
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[42])))
	if y != 0 {
		goto i
	}
	X = 0
	Y = m.G0
	c = Y - 32
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[44])))
	n = Fn2603(m, d, d)
	a = m.M
	z = d << 3
	if z == X {
		goto j
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*int32)(unsafe.Add(a, uint32(o+n)+4))
	base.MemoryCopy(m, o+aa, o+109144, z)
j:
	if d < 1 {
		goto k
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	p = 109144
	q = ab
	r = ac
l:
	E = *(*int64)(unsafe.Add(a, uint32(r+p)))
	if E&-8796093022208 != -1618481116086272 {
		A = r
		goto m
	}
	ad = Fn2612(m, base.I32_wrap_i64(E))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ad)
	F = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = F
	an = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = an
	Fn2609(m, n, q, c)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ae
m:
	B = q + 1
	if d != B {
		p = p + 8
		q = B
		r = A
		goto l
	}
k:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(n)
	G = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	ao = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn1487(m, b+144, b+80, 1070864, b+64)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
n:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	at = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	Fn1720(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ah == 0 {
		goto o
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ay
p:
	m.G0 = b + 2256
	return
a:
	return
e:
	S = Fn2534(m, u, 7)
	a = m.M
	g = S
	goto f
g:
	x = v
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(y)
	goto n
o:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto p
}
func Fn577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, k, l, n, B, o, C, p, D, E, q, r, g int32
	var d, F, G, H, I, c, J, s, e, t, K, h, i, j int32
	var L, f, u, N, O, P, Q, R, v, S, T, U, V, W, X, Y int64
	var Z, aa, ab int64
	var ac, w, x, ad float64
	y = m.G0
	b = y - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+176)) < 131073 {
		goto b
	}
	Fn935(m, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
b:
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = l + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(n)+256)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	ac = *(*float64)(unsafe.Add(a, uint32(n)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ac
	B = *(*int32)(unsafe.Add(a, _consts[22]))
	o = Fn2512(m, k, 6)
	a = m.M
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	p = o + C
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 43
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(o)
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn1720(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto c
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(v+-1) {
		goto f
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+128))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto a
	}
d:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto g
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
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
		goto h
	}
e:
	j = b
h:
	Y = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2224
	return
c:
	return
a:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[8]))))
	g = q * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(F) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + r
	G = *(*int32)(unsafe.Add(a, _consts[11]))
	H = 72
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(H)
	c = d
k:
	J = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	e = s + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	t = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, s+t, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(l+c))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(c)
	goto d
f:
	if v == 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	E = Fn2518(m, b+32)
	a = m.M
	if E != 0 {
		goto d
	}
	goto a
j:
	I = Fn2534(m, r, 72)
	a = m.M
	c = I
	goto k
g:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto i
}
func Fn590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, d, e, f int32
	var c, t, u, g, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O int64
	var h, i, P float64
	j = m.G0
	b = j - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+192)) < 131073 {
		goto c
	}
	Fn935(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	Fn2643(m, b+176, b+112, 82168, 1103840)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	v = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	if 1 < uint64(g+-1) {
		goto f
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+176))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) != 1 {
		goto b
	}
d:
	s = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if s == 0 {
		goto g
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	P = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(P) != 0) != 0 {
		f = d
		goto h
	}
e:
	f = b
h:
	K = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
i:
	m.G0 = b + 2240
	return
a:
	return
b:
	y = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	z = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	Fn2643(m, b+144, b+80, 32280, 1103912)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	Fn2643(m, b+128, b+64, 70968, 1103984)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn1724(m, b+160, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto d
f:
	if g == 0 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	o = Fn2518(m, b+96)
	a = m.M
	if o != 0 {
		goto d
	}
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto i
}
func Fn604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, u, f, v, w, g, h, i, x, y, z int32
	var d, j, k, A, B, l, C, D, E, n, F, G, H, I, J, o int64
	var K, c, p, e, q float64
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
	Fn935(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	f = u + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	K = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = K
	if j == d {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	l = 4681489063872561152
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn1170(m, b+144, b+64, b+48, 775144822)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if C == 1 {
		g = b + 144
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	Fn1032(m, b+80, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = b + 80
d:
	c = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	i = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(i | 2)
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn1562(m, b+112, b+16, 98264, b, 1305152, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
h:
	m.G0 = b + 2224
	return
a:
	return
c:
	Fn2532(m, 42, 67560)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		h = 0
		goto i
	}
	p = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), p)), c)
	if base.F64_lt(e, float64(0)) != 0 {
		goto j
	}
	q = e
k:
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(q))
i:
	i = h
	goto f
j:
	q = base.F64_add(e, p)
	goto k
g:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto h
}
func Fn619(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn935(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4647802776376573952
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4647802776376573952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn618(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1015(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn2530(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn2534(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn2512(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn632(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, n, d, Q, R, S, w, T, x, y, o, g, U int32
	var V, W, X, h, Y, Z, i, z, A, B, e, aa, C, ab, ac, c int32
	var ad, f, p, D, q, ae, af, ag, r, s, t, ah, ai, E, F, aj int32
	var j, G, ak, u, H, al, am, k, I, an, ao, J, K, ap, L, aq int64
	var ar, as, at, au int64
	var av, v, aw, ax, l, ay, az, aA float64
	N = m.G0
	b = N - 2208
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+112)) < 131073 {
		goto b
	}
	Fn935(m, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = j
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	av = *(*float64)(unsafe.Add(a, uint32(d)+2376))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = av
	G = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2384)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn2643(m, b+2176, b+64, 69792, 1409984)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	u = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2184)))
	if u != 7 {
		k = u
		l = v
		goto c
	}
	if base.I32_trunc_sat_f64_u(v) != 0 {
		k = u
		l = v
		goto c
	}
	H = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2400)))
	aw = *(*float64)(unsafe.Add(a, uint32(d)+2392))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	al = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn2643(m, b+2160, b+48, 99416, 1410056)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = int64(*(*uint32)(unsafe.Add(a, uint32(b)+2168)))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	k = am
	l = ax
c:
	if base.I32_wrap_i64(k) != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(l) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
e:
	m.G0 = b + 2208
	return
a:
	return
d:
	ay = *(*float64)(unsafe.Add(a, uint32(d)+2408))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ay
	I = int64(*(*uint8)(unsafe.Add(a, uint32(d)+2416)))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	an = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	Fn2643(m, b+2176, b+32, 69528, 1410128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	az = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	ao = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	w = b + 96
	T = 2
	x = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	o = x * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if uint32(U) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = g + y
	V = *(*int32)(unsafe.Add(a, _consts[11]))
	W = 7
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(g)>>4)))) = uint8(W)
	h = g
g:
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(w))) = base.F64_convert_i32_u(h)
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	i = Z + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(Y)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	z = h + 16
	A = 2147483647
	if uint32(z) < uint32(A) {
		goto h
	}
	B = A
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = B
	aA = *(*float64)(unsafe.Add(a, uint32(b)+96))
	e = n + base.I32_trunc_sat_f64_u(aA)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(ao)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(k)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = l
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = az
	aa = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aa)
	C = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if C != 0 {
		goto j
	}
	ab = 0
	ac = m.G0
	c = ac - 32
	m.G0 = c
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(ad)+uint32(_consts[47])))
	p = Fn2603(m, f, f)
	a = m.M
	D = f << 3
	if D == ab {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+ae, q+109968, D)
k:
	if f < 1 {
		goto l
	}
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	r = 109968
	s = af
	t = ag
m:
	J = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if J&-8796093022208 != -1618481116086272 {
		E = t
		goto n
	}
	ah = Fn2612(m, base.I32_wrap_i64(J))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = base.F64_convert_i32_u(ah)
	K = 72
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = K
	ap = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn2609(m, p, s, c)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	E = ai
n:
	F = s + 1
	if f != F {
		r = r + 8
		s = F
		t = E
		goto m
	}
l:
	m.G0 = c + 32
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(p)
	L = 72
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	Fn1487(m, b+2176, b+16, 1071800, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
o:
	at = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto e
f:
	X = Fn2534(m, y, 7)
	a = m.M
	h = X
	goto g
h:
	B = z
	goto i
j:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(C)
	goto o
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var Y, b, Z, aa, l, z, A, n, g, ab, ac, ad, ae, c, af, B int32
	var ag, C, ah, h, ai, aj, ak, o, al, D, am, E, F, an, ao, G int32
	var ap, H, I, p, i, aq, ar, as, at, j, au, av, k, J, K, L int32
	var e, aw, N, ax, ay, d, az, f, q, O, r, aA, aB, aC, s, t int32
	var u, aD, aE, P, Q, aF, aG, aH, aI, aJ, R, aK, S, aL, v, w int32
	var x int32
	var T, aM, aN, U, aO, aP, aQ, V, W, aR, X, aS, aT, aU, aV, aW int64
	var aX, aY, aZ, a0, a1, a2, a3, a4 int64
	var y, a5, a6, a7 float64
	Y = m.G0
	b = Y - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(Z-(b+160)) < 131073 {
		goto c
	}
	Fn935(m, b+160)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
c:
	T = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	z = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[8]))))
	n = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	ab = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if uint32(ab) <= uint32(g) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = g + A
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	ad = 37
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(g)>>4)))) = uint8(ad)
	c = g
f:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(af+c))) = l1
	B = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ag + c + B
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(C)+16)) = uint8(B)
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ah+c)+4)) = 1
	h = l + c
	ai = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn330(m, b+144, ai)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	Fn2643(m, b+112, b+80, 87936, 1279016)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+112))
	U = *(*int64)(unsafe.Add(a, uint32(b)+120))
	o = base.I32_wrap_i64(U)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = y
	if uint32(o) < 3 {
		goto b
	}
	al = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D == al {
		goto b
	}
	if uint32(c) < uint32(D) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	E = int32(uint32(c) >> 5)
	F = am + E&134217472 + E&224
	aO = *(*int64)(unsafe.Add(a, uint32(F)))
	aP = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aO&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aP^-1) == 0 {
		goto b
	}
g:
	an = *(*int32)(unsafe.Add(a, _consts[6]))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(c)>>9)))) = uint8(ao)
b:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = y
	a5 = *(*float64)(unsafe.Add(a, uint32(l4)))
	aQ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	G = b + 128
	ap = 2
	H = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[8]))))
	p = H * 12
	i = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if uint32(aq) <= uint32(i) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9]))) = i + I
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	as = 7
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(i)>>4)))) = uint8(as)
	j = i
i:
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(G))) = base.F64_convert_i32_u(j)
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	k = av + j
	*(*uint16)(unsafe.Add(a, uint32(k)+2)) = uint16(ap)
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(au)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = 65536
	J = j + 16
	K = 2147483647
	if uint32(J) < uint32(K) {
		goto j
	}
	L = K
k:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = L
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = l + base.I32_trunc_sat_f64_u(a6)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(aQ)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = a5
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = y
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(aw)
	N = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[48])))
	if N != 0 {
		goto l
	}
	ax = 0
	ay = m.G0
	d = ay - 32
	m.G0 = d
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(az)+uint32(_consts[49])))
	q = Fn2603(m, f, f)
	a = m.M
	O = f << 3
	if O == ax {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	aA = *(*int32)(unsafe.Add(a, uint32(r+q)+4))
	base.MemoryCopy(m, r+aA, r+101224, O)
m:
	if f < 1 {
		goto n
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	s = 101224
	t = aB
	u = aC
o:
	V = *(*int64)(unsafe.Add(a, uint32(u+s)))
	if V&-8796093022208 != -1618481116086272 {
		P = u
		goto p
	}
	aD = Fn2612(m, base.I32_wrap_i64(V))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(aD)
	W = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	aR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aR
	Fn2609(m, q, t, d)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	P = aE
p:
	Q = t + 1
	if f != Q {
		s = s + 8
		t = Q
		u = P
		goto o
	}
n:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(q)
	X = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	aS = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	Fn1487(m, b+112, b+64, 1066112, b+48)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto a
	}
q:
	aG = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aW
	Fn666(m, b+112, aG, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[22]))
	R = Fn2512(m, aI, 6)
	a = m.M
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	S = R + aK
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(S))) = aJ + 441
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(R)
	aL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aL == 0 {
		goto r
	}
	aX = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a0
	v = b + 16
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if w < 6 {
		goto d
	}
	if w&2147483519 == 67 {
		goto d
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.B2i32(w != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0) != 0 {
		x = v
		goto s
	}
d:
	x = b
s:
	a1 = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a2
t:
	m.G0 = b + 2208
	return
a:
	return
e:
	ae = Fn2534(m, A, 37)
	a = m.M
	c = ae
	goto f
h:
	at = Fn2534(m, I, 7)
	a = m.M
	j = at
	goto i
j:
	L = J
	goto k
l:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(N)
	goto q
r:
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a4
	goto t
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var V, b, W, X, k, x, y, l, f, Y, Z, aa, ab, c, ac, z int32
	var ad, A, ae, n, af, ag, B, ah, C, D, o, g, ai, aj, ak, al int32
	var h, am, an, i, E, F, G, j, ao, H, ap, aq, d, ar, e, p int32
	var I, q, as, at, au, r, s, t, av, aw, J, K, ax, ay, L, az int32
	var N, O, aA, aB, aC, aD, aE, aF, P, aG, Q, aH, u, v, w, aI int32
	var aJ, aK, aL, R, S, aM, T, aN, aO, aP, U, aQ, aR, aS, aT, aU int64
	var aV, aW, aX, aY, aZ, a0, a1, a2, a3 int64
	var a4, a5, a6, a7 float64
	V = m.G0
	b = V - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(W-(b+176)) < 131073 {
		goto c
	}
	Fn935(m, b+176)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	x = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	l = x * 12
	f = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	Y = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	if uint32(Y) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9]))) = f + y
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = 37
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(f)>>4)))) = uint8(aa)
	c = f
f:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ac+c))) = l1
	z = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	A = ad + c + z
	*(*int64)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+16)) = uint8(z)
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(ae+c)+4)) = 1
	n = k + c
	af = *(*int32)(unsafe.Add(a, uint32(n)))
	Fn650(m, b+160, af)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	aJ = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aK
	B = b + 128
	ah = 2
	C = int32(*(*uint8)(unsafe.Add(a, _consts[7])))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[8]))))
	o = C * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	ai = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if uint32(ai) <= uint32(g) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = g + D
	aj = *(*int32)(unsafe.Add(a, _consts[11]))
	ak = 7
	*(*uint8)(unsafe.Add(a, uint32(aj+int32(uint32(g)>>4)))) = uint8(ak)
	h = g
h:
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_convert_i32_u(h)
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	i = an + h
	*(*uint16)(unsafe.Add(a, uint32(i)+2)) = uint16(ah)
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(am)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = 65536
	E = h + 16
	F = 2147483647
	if uint32(E) < uint32(F) {
		goto i
	}
	G = F
j:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = G
	a4 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	j = k + base.I32_trunc_sat_f64_u(a4)
	a5 = *(*float64)(unsafe.Add(a, uint32(b)+144))
	*(*float64)(unsafe.Add(a, uint32(j)+24)) = a5
	aL = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(aL)
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(ao)
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	if H != 0 {
		goto k
	}
	ap = 0
	aq = m.G0
	d = aq - 32
	m.G0 = d
	ar = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[51])))
	p = Fn2603(m, e, e)
	a = m.M
	I = e << 3
	if I == ap {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(q+p)+4))
	base.MemoryCopy(m, q+as, q+100672, I)
l:
	if e < 1 {
		goto m
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[1]))
	r = 100672
	s = at
	t = au
n:
	R = *(*int64)(unsafe.Add(a, uint32(t+r)))
	if R&-8796093022208 != -1618481116086272 {
		J = t
		goto o
	}
	av = Fn2612(m, base.I32_wrap_i64(R))
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(d)+16)) = base.F64_convert_i32_u(av)
	S = 72
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = S
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = S
	aM = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d))) = aM
	Fn2609(m, p, s, d)
	a = m.M
	aw = *(*int32)(unsafe.Add(a, _consts[1]))
	J = aw
o:
	K = s + 1
	if e != K {
		r = r + 8
		s = K
		t = J
		goto n
	}
m:
	m.G0 = d + 32
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(p)
	T = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	aN = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aP
	Fn1487(m, b+96, b+80, 1065536, b+64)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
p:
	a6 = *(*float64)(unsafe.Add(a, uint32(b)+128))
	U = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = a6
	if uint32(base.I32_wrap_i64(U)) < 3 {
		goto b
	}
	ay = 0
	L = *(*int32)(unsafe.Add(a, _consts[4]))
	if L == ay {
		goto b
	}
	if uint32(c) < uint32(L) {
		goto q
	}
	az = *(*int32)(unsafe.Add(a, _consts[5]))
	N = int32(uint32(c) >> 5)
	O = az + N&134217472 + N&224
	aQ = *(*int64)(unsafe.Add(a, uint32(O)))
	aR = *(*int64)(unsafe.Add(a, uint32(O)+16))
	if aQ&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(aR^-1) == 0 {
		goto b
	}
q:
	aA = *(*int32)(unsafe.Add(a, _consts[6]))
	aB = 1
	*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(c)>>9)))) = uint8(aB)
b:
	aC = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aC == 0 {
		goto r
	}
	aS = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aV
	Fn1562(m, b+144, b+48, 87936, b+32, 1271888, 1)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto a
	}
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[22]))
	P = Fn2512(m, aE, 6)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = P + aG
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(Q))) = aF + 486
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(P)
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aH == 0 {
		goto s
	}
	aW = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aZ
	u = b + 16
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if v < 6 {
		goto d
	}
	if v&2147483519 == 67 {
		goto d
	}
	a7 = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.B2i32(v != 7)|base.B2i32(base.I32_trunc_sat_f64_u(a7) != 0) != 0 {
		w = u
		goto t
	}
d:
	w = b
t:
	a0 = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a1
u:
	m.G0 = b + 2224
	return
a:
	return
e:
	ab = Fn2534(m, y, 37)
	a = m.M
	c = ab
	goto f
g:
	al = Fn2534(m, D, 7)
	a = m.M
	h = al
	goto h
i:
	G = E
	goto j
k:
	*(*uint16)(unsafe.Add(a, uint32(j)+6)) = uint16(H)
	goto p
r:
	Fn2532(m, 42, 67560)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a2 = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a3
	goto u
}
func Fn691(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var j, b, k, l, n, o, h, p, q, r, s, d, e, f int32
	var c, g, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q int64
	var i, R float64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+224)) < 131073 {
		goto b
	}
	Fn935(m, b+224)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	Fn330(m, b+208, l1)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	h = o + l1
	i = *(*float64)(unsafe.Add(a, uint32(h)+2840))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2848)))
	if g != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	Fn673(m, b+192, l1, b+64, b+48, b+32)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto d
	}
	if e&2147483519 == 67 {
		goto d
	}
	R = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(R) != 0) != 0 {
		f = d
		goto g
	}
d:
	f = b
g:
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
h:
	m.G0 = b + 2272
	return
a:
	return
c:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn2643(m, b+160, b+144, 87936, 1280744)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn674(m, b+192, l1, b+128, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto e
f:
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto h
}
func Fn700(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, d, p, e, q, r, s, t, u, c int32
	var f, v, w, g, h, x, y, z, A, i, j, B, C, D, E int64
	var F, G, H float64
	k = m.G0
	a = k - 2208
	m.G0 = a
	if 33030144 <= uint32(a+160) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+160)) < 131073 {
		goto c
	}
	Fn935(m, a+160)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 37
	*(*float64)(unsafe.Add(b, uint32(a)+144)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(b, _consts[1]))
	d = o + l1
	f = int64(*(*uint8)(unsafe.Add(b, uint32(d)+672)))
	F = *(*float64)(unsafe.Add(b, uint32(d)+664))
	*(*float64)(unsafe.Add(b, uint32(a)+128)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	v = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = v
	Fn2643(m, a+112, a+64, 72416, 1136384)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = a + 112
	w = *(*int64)(unsafe.Add(b, uint32(a)+120))
	if w != 1 {
		c = e
		goto b
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+112))
	if base.F64_ne(G, float64(0)) != 0 {
		c = e
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	h = 4679405489337925632
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g
	Fn1541(m, a+144, a+48, -199021106)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = y
	Fn2643(m, a+128, a+32, 89272, 1136456)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(a)+136))
	if s != 0 {
		goto d
	}
	H = *(*float64)(unsafe.Add(b, uint32(a)+128))
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = 1
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = 4629700416936869888
	c = a + 144
b:
	D = *(*int64)(unsafe.Add(b, uint32(c)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(b, uint32(c)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = E
	m.G0 = a + 2208
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(b, uint32(a)+128))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+136))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = A
	Fn2643(m, a+80, a+16, 68448, 1136528)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = j
	*(*int64)(unsafe.Add(b, uint32(a))) = j
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn291(m, a+80, l1, a)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+88))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+80))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = C
	c = a + 144
	goto b
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, j, k, c, e, g, x, h, i, y, z, f, d int32
	var o, A, B, p, C, D int32
	var q, E, F, G, H, r, I, J, K, s int64
	var t, l, n, L float64
	u = m.G0
	b = u - 2144
	m.G0 = b
	if 33030144 <= uint32(b+64) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+64)) < 131073 {
		goto b
	}
	Fn935(m, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	j = 1
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	c = k + l1
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	g = k + e
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[52]))))
	if x != j {
		f = j
		d = e
		goto a
	}
	t = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[53])))
	if base.F64_ne(t, float64(2))&base.F64_ne(t, float64(9)) != 0 {
		f = j
		d = e
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	n = *(*float64)(unsafe.Add(a, uint32(g)+2392))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2120)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = base.I64_extend_i32_u(h) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = l
	if i != 1 {
		goto d
	}
	f = base.B2i32(h&255 != 1) | base.F64_ne(n, l)
	d = e
a:
	if f != 0 {
		p = d
		goto e
	}
	o = k + d
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[52]))) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(o)+uint32(_consts[53]))) = 4619567317775286272
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	p = B
e:
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = L
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Fn720(m, b+2128, p, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto f
	}
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
g:
	m.G0 = b + 2144
	return
c:
	return
d:
	if i&127 != 67 {
		goto h
	}
	if h&127 == 67 {
		E = *(*int64)(unsafe.Add(a, uint32(b)+2120))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2112))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+2128))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+2136))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
		y = Fn2625(m, b+32, b+16)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(c)))
		f = base.B2i32(y == 0)
		d = z
		goto a
	}
h:
	if i != h&255 {
		f = 1
		d = e
		goto a
	}
	f = base.B2i32(base.I32_trunc_sat_f64_u(n) != base.I32_trunc_sat_f64_u(l))
	d = e
	goto a
f:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto g
}
func Fn740(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v int32
	var e, w, x, j, y, z, A, c, B, C, l, D, E, F, G, n int64
	var f, H, I, J, g int64
	var k, K, d, L, N, h, O, i float64
	o = m.G0
	b = o - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+144)) < 131073 {
		goto d
	}
	Fn935(m, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn2643(m, b+128, b+64, 87784, 1158344)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 7
	k = float64(0)
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if y != 1 {
		g = j
		i = k
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(K, float64(13)) != 0 {
		g = j
		i = k
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn2643(m, b+80, b+48, 87936, 1158416)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	if base.I32_wrap_i64(c) != 7 {
		f = c
		h = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		f = c
		h = d
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2643(m, b+112, b+32, 87824, 1158488)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	if base.I32_wrap_i64(l) != 7 {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		f = c
		h = d
		goto c
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn2643(m, b+96, b+16, 87936, 1158560)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	N = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = n & 4294967295
	h = N
c:
	if base.I32_wrap_i64(f) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		g = j
		i = k
		goto b
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn2643(m, b+80, b, 94056, 1158632)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = J
	i = O
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2192
	return
a:
	return
}
func Fn741(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v int32
	var e, w, x, j, y, z, A, c, B, C, l, D, E, F, G, n int64
	var f, H, I, J, g int64
	var k, K, d, L, N, h, O, i float64
	o = m.G0
	b = o - 2192
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+144)) < 131073 {
		goto d
	}
	Fn935(m, b+144)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn2643(m, b+128, b+64, 87784, 1158704)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	j = 7
	k = float64(0)
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if y != 1 {
		g = j
		i = k
		goto b
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(K, float64(31)) != 0 {
		g = j
		i = k
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn2643(m, b+80, b+48, 87936, 1158776)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	d = *(*float64)(unsafe.Add(a, uint32(b)+80))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = d
	if base.I32_wrap_i64(c) != 7 {
		f = c
		h = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		f = c
		h = d
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	Fn2643(m, b+112, b+32, 87824, 1158848)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
	if base.I32_wrap_i64(l) != 7 {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		f = c
		h = d
		goto c
	}
e:
	E = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn2643(m, b+96, b+16, 87936, 1158920)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	n = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	N = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = n & 4294967295
	h = N
c:
	if base.I32_wrap_i64(f) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		g = j
		i = k
		goto b
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn2643(m, b+80, b, 94056, 1158992)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+88))
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	g = J
	i = O
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2192
	return
a:
	return
}
func Fn801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o int32
	var p, q, c, r, s, t, u, v, w, x, y, z, A, B, C, D int64
	var d int64
	var e, E, F, G, f float64
	g = m.G0
	b = g - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+96)) < 131073 {
		goto d
	}
	Fn935(m, b+96)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
d:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	Fn2643(m, b+80, b+64, 4488, 1286936)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+80))
	c = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l1))) = e
	if base.I32_wrap_i64(c) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) == 0 {
		goto c
	}
b:
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn2643(m, b+80, b+48, 87784, 1287008)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if t != 1 {
		goto g
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(E, float64(3)) != 0 {
		goto e
	}
g:
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	Fn2643(m, b+80, b+32, 87784, 1287080)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if w != 1 {
		goto h
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_eq(F, float64(5)) != 0 {
		goto e
	}
h:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	Fn2643(m, b+80, b+16, 87784, 1287152)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	if z != 1 {
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(G, float64(27)) != 0 {
		goto f
	}
e:
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
i:
	m.G0 = b + 2144
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto i
f:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	Fn2643(m, b+80, b, 4488, 1287224)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+80))
	d = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l1))) = f
	if base.I32_wrap_i64(d) != 7 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(f) != 0 {
		goto b
	}
	goto c
	goto c
}
func Fn802(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t int32
	var u, v, f, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, g int64
	var h, e, K, i, c, L, N, O, j, d float64
	k = m.G0
	b = k - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+112)) < 131073 {
		goto c
	}
	Fn935(m, b+112)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn2643(m, b+96, b+80, 4488, 1293992)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+96))
	f = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l1))) = h
	if base.I32_wrap_i64(f) != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(h) == 0 {
		d = float64(0)
		goto b
	}
e:
	e = float64(0)
d:
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	Fn2643(m, b+96, b+64, 87784, 1294064)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+104))
	K = *(*float64)(unsafe.Add(a, uint32(b)+96))
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	Fn2643(m, b+96, b+48, 87784, 1294136)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if base.F64_eq(K, float64(4)) != 0 {
		goto f
	}
	i = e
g:
	if y == 1 {
		goto h
	}
	c = e
i:
	B = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if B != 1 {
		goto j
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(L, float64(3)) != 0 {
		d = c
		goto b
	}
j:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	Fn2643(m, b+96, b+32, 87784, 1294208)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if E != 1 {
		goto k
	}
	N = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(N, float64(5)) != 0 {
		d = c
		goto b
	}
k:
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2643(m, b+96, b+16, 87784, 1294280)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if H != 1 {
		goto l
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(O, float64(27)) != 0 {
		d = c
		goto b
	}
l:
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn2643(m, b+96, b, 4488, 1294352)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+96))
	g = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l1))) = j
	if base.I32_wrap_i64(g) != 7 {
		e = c
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		e = c
		goto d
	}
	d = c
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2160
	return
a:
	return
f:
	i = float64(1)
	goto g
h:
	c = i
	goto i
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, H, I, l, n, o, j, g, J, K, L, f, h, p int32
	var N, q, O, k, r, s, P, Q, t, R, S, T int32
	var u, v, w, x, y, z, A, i, B, e, C, D, E, U, c, V int64
	var W, X, Y int64
	var d float64
	F = m.G0
	b = F - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+320)) < 131073 {
		goto c
	}
	Fn935(m, b+320)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	l = 72
	n = int32(*(*uint8)(unsafe.Add(a, _consts[45])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	j = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[10])))
	if uint32(J) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = g + o
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(g)>>4)))) = uint8(l)
	f = g
g:
	h = I + f
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = f + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	u = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	p = b + 144
	d = *(*float64)(unsafe.Add(a, uint32(p)))
	w = *(*int64)(unsafe.Add(a, uint32(p)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto b
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto h
	}
	y = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(y) {
		goto i
	}
	z = y
j:
	i = z
d:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	t = Q + f
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	if i == 0 {
		goto k
	}
	B = i
l:
	*(*int64)(unsafe.Add(a, uint32(t+P)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	C = 4644354707911868416
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(f)
	E = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn798(m, b+304, b+128, b+112, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1015(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn2530(m, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	L = Fn2534(m, o, l)
	a = m.M
	f = L
	goto g
b:
	i = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto d
h:
	if base.F64_ge(d, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
m:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
n:
	i = base.I64_extend_i32_u(s) | -2212217395085312
	goto d
i:
	z = 9221120237041090560
	goto j
e:
	N = 0
	q = Fn2512(m, N, 4)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	k = q + O
	A = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(A) < 4294967296 {
		goto o
	}
	r = 2
p:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	s = q
	goto n
o:
	r = 1
	goto p
k:
	B = -2243003720663040
	goto l
}
func Fn828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, c, d, e, t, u, v, w, f, g, h int32
	var i, x, y, z, j, k, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, l, n, T, U, V, W int64
	var X, Y, Z float64
	o = m.G0
	b = o - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+240)) < 131073 {
		goto c
	}
	Fn935(m, b+240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn2643(m, b+224, b+144, 87784, 1291184)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if z != 1 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(X, float64(6)) != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto g
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	c = b + 128
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		e = c
		goto h
	}
e:
	e = b + 112
h:
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
b:
	m.G0 = b + 2288
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn805(m, b+176, b, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn2643(m, b+208, b+80, 97304, 1291256)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn1713(m, b+176, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	Z = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 0 {
		h = f
		goto j
	}
f:
	h = b
j:
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, c, d, e, t, u, v, w, f, g, h int32
	var i, x, y, z, j, k, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, l, n, T, U, V, W int64
	var X, Y, Z float64
	o = m.G0
	b = o - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+240)) < 131073 {
		goto c
	}
	Fn935(m, b+240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	x = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	Fn2643(m, b+224, b+144, 87784, 1291688)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if z != 1 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(X, float64(6)) != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto g
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	c = b + 128
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto e
	}
	if d&2147483519 == 67 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		e = c
		goto h
	}
e:
	e = b + 112
h:
	C = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
b:
	m.G0 = b + 2288
	return
a:
	return
d:
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn805(m, b+176, b, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = H
	I = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn2643(m, b+208, b+80, 92096, 1291760)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn1713(m, b+176, b+64, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto i
	}
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto f
	}
	if g&2147483519 == 67 {
		goto f
	}
	Z = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0) != 0 {
		h = f
		goto j
	}
f:
	h = b
j:
	V = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn839(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v int32
	var d, w, x, e, f, g, c, h, y, z, A, B, C, D, i, j int64
	var E, F, k int64
	var G float64
	l = m.G0
	a = l - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+240)) < 131073 {
		goto b
	}
	Fn935(m, a+240)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn2643(m, a+224, a+128, 92112, 1196216)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if e == 0 {
		goto d
	}
	if e != 7 {
		goto c
	}
	G = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.I32_trunc_sat_f64_u(G) != 0 {
		goto c
	}
d:
	f = 4678158093396213760
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	q = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	Fn1400(m, a+208, a+112, a+96, a+80)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn1562(m, a+144, a+64, 92112, a+48, 1196288, 1)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	C = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	Fn2643(m, a+144, a+32, 92112, 1196360)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+152))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+144))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = i
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn1738(m, a+144, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		k = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(b, uint32(l0))) = k
		m.G0 = a + 2288
		return
	}
a:
	return
e:
	Fn2532(m, 42, 67560)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn871(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, c, n, o, p, q, r, s, t, u int32
	var v, w, x, y float64
	var d, z, A, B, C, D, e, E, F, G, H, I, f, J, K, L int64
	var N, O, g, P, Q, R, S, T, h int64
	i = m.G0
	b = i - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+336)) < 131073 {
		goto b
	}
	Fn935(m, b+336)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	c = l + l1
	v = *(*float64)(unsafe.Add(a, uint32(c)+680))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = v
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+688)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	Fn1072(m, b+320, b+176)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn1260(m, b+288, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(a, uint32(c)+696))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = w
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+704)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn1072(m, b+272, b+128)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn1260(m, b+288, b+112, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	x = *(*float64)(unsafe.Add(a, uint32(c)+712))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = x
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn1072(m, b+240, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn1260(m, b+288, b+64, b+48)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	y = *(*float64)(unsafe.Add(a, uint32(c)+728))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = y
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+736)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Fn1072(m, b+208, b+32)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1260(m, b+288, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2384
		return
	}
a:
	return
}
func Fn919(m *base.Module, l0 float64) float64 {
	s := m.M
	var r, g, k, l int32
	var a, e int64
	var f, n, o, b, p, h, i, q, j, c, d float64
	r = m.G0
	g = r - 16
	m.G0 = g
	a = base.I64_reinterpret_f64(l0)
	if 4601133429810003968 <= a {
		goto d
	}
	if a != -4616189618054758400 {
		goto e
	}
	d = base.F64_div(l0, float64(0))
a:
	m.G0 = g + 16
	return d
b:
	i = base.F64_div(b, base.F64_add(b, float64(2)))
	q = base.F64_mul(b, base.F64_mul(b, float64(0.5)))
	j = base.F64_mul(i, i)
	c = base.F64_mul(j, j)
	d = base.F64_add(base.F64_mul(h, float64(0.6931471803691238)), base.F64_add(b, base.F64_sub(base.F64_add(base.F64_add(p, base.F64_mul(h, float64(1.9082149292705877e-10))), base.F64_mul(i, base.F64_add(q, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(j, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735))))))), q)))
	goto a
c:
	f = base.F64_add(l0, float64(1))
	e = base.I64_reinterpret_f64(f)
	l = base.I32_wrap_i64(int64(uint64(e)>>32)) + 614242
	if 4847738649376194560 <= uint64(e) {
		o = float64(0)
		goto f
	}
	if 4613551468752928767 < uint64(e) {
		goto g
	}
	n = base.F64_sub(l0, base.F64_add(f, float64(-1)))
h:
	o = base.F64_div(n, f)
f:
	b = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(l&1048575+1072079006)<<32|e&4294967295), float64(-1))
	p = o
	h = base.F64_convert_i32_s(int32(uint32(l)>>20) + -1023)
	goto b
e:
	if uint64(a) < 13830554455654793216 {
		goto i
	}
	d = base.F64_div(base.F64_sub(l0, l0), float64(0))
	goto a
d:
	if 9218868437227405311 < uint64(a) {
		d = l0
		goto a
	}
	goto c
i:
	k = base.I32_wrap_i64(int64(uint64(a) >> 32))
	if 2034237439 < uint32(k<<1) {
		goto j
	}
	if k&2146435072 != 0 {
		d = l0
		goto a
	}
	*(*float32)(unsafe.Add(s, uint32(g)+12)) = base.F32_demote_f64(l0)
	d = l0
	goto a
j:
	if 13822319959671308288 <= uint64(a) {
		goto c
	}
	b = l0
	p = float64(0)
	h = float64(0)
	goto b
g:
	n = base.F64_add(base.F64_sub(l0, f), float64(1))
	goto h
}
func Fn924(m *base.Module, l0 float64) float64 {
	j := m.M
	var s, g, c, e, k int32
	var h int64
	var l, n, d, a, i, b, o, p, t, u, q, r, f float64
	s = m.G0
	g = s - 16
	m.G0 = g
	h = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(h)>>32)) & 2147483647
	if uint32(c) < 1141899264 {
		goto c
	}
	if -1 < h {
		goto d
	}
	l = float64(-1.5707963267948966)
e:
	if base.F64_ne(l0, l0) != 0 {
		goto f
	}
	n = l
g:
	f = n
a:
	m.G0 = g + 16
	return f
c:
	if 1071382527 < uint32(c) {
		goto h
	}
	if uint32(c) < 1044381696 {
		goto i
	}
	a = l0
	e = 0
b:
	i = base.F64_mul(a, a)
	b = base.F64_mul(i, i)
	o = base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-0.036531572744216916)), float64(-0.058335701337905735))), float64(-0.0769187620504483))), float64(-0.11111110405462356))), float64(-0.19999999999876483)))
	p = base.F64_mul(i, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.016285820115365782)), float64(0.049768779946159324))), float64(0.06661073137387531))), float64(0.09090887133436507))), float64(0.14285714272503466))), float64(0.3333333333333293)))
	if uint32(c) <= 1071382527 {
		goto j
	}
	k = e << 3
	t = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[54])))
	u = *(*float64)(unsafe.Add(j, uint32(k)+uint32(_consts[55])))
	q = base.F64_sub(t, base.F64_sub(base.F64_sub(base.F64_mul(a, base.F64_add(o, p)), u), a))
	if -1 < h {
		goto k
	}
	r = base.F64_neg(q)
l:
	f = r
	goto a
d:
	l = float64(1.5707963267948966)
	goto e
f:
	n = l0
	goto g
h:
	d = base.F64_abs(l0)
	if uint32(c) < 1072889856 {
		goto m
	}
	if 1073971200 <= uint32(c) {
		goto n
	}
	a = base.F64_div(base.F64_add(d, float64(-1.5)), base.F64_add(base.F64_mul(d, float64(1.5)), float64(1)))
	e = 2
	goto b
i:
	if 1048575 < uint32(c) {
		f = l0
		goto a
	}
	*(*float32)(unsafe.Add(j, uint32(g)+12)) = base.F32_demote_f64(l0)
	f = l0
	goto a
o:
	a = base.F64_div(base.F64_add(base.F64_add(d, d), float64(-1)), base.F64_add(d, float64(2)))
	e = 0
	goto b
n:
	a = base.F64_div(float64(-1), d)
	e = 3
	goto b
m:
	if uint32(c) < 1072037888 {
		goto o
	}
	a = base.F64_div(base.F64_add(d, float64(-1)), base.F64_add(d, float64(1)))
	e = 1
	goto b
j:
	f = base.F64_sub(a, base.F64_mul(a, base.F64_add(o, p)))
	goto a
k:
	r = q
	goto l
}
func Fn925(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var g, a, h, c, i, j, k, l, e, n, o, p, b, q float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if uint32(d) < 1072693248 {
		goto b
	}
	if d+-1072693248|base.I32_wrap_i64(f) != 0 {
		goto c
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if uint32(d) < 1071644672 {
		goto d
	}
	g = float64(1)
	a = base.F64_mul(base.F64_sub(g, base.F64_abs(l0)), float64(0.5))
	h = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), g))
	c = base.F64_sqrt(a)
	if uint32(d) <= 1072640818 {
		goto e
	}
	i = base.F64_add(c, base.F64_mul(c, h))
	j = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(i, i), float64(-6.123233995736766e-17)))
	if f < 0 {
		goto f
	}
	k = j
g:
	return k
c:
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
a:
	return q
d:
	if uint32(d+-1048576) < 1044381696 {
		q = l0
		goto a
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(l0, base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
e:
	l = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	n = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	o = base.F64_add(base.F64_add(base.F64_sub(l, base.F64_add(e, e)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(n, n)), base.F64_mul(base.F64_add(c, c), h))), l)
	if f < 0 {
		goto h
	}
	p = o
i:
	q = p
	goto a
f:
	k = base.F64_neg(j)
	goto g
h:
	p = base.F64_neg(o)
	goto i
}
func Fn934(m *base.Module, l0 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t int32
	var d, c, e, f, g, h, u, v, w, x, i, j, y, z, A, B int64
	var k, l, C, D, E, F int64
	n = m.G0
	a = n - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+304)) < 131073 {
		goto b
	}
	Fn935(m, a+304)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	e = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	f = 4678164690465980416
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	Fn1405(m, l0, a+176, a+160, a+144)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	h = 4679001418814717952
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	u = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = g
	w = *(*int64)(unsafe.Add(b, _consts[56]))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = w
	x = *(*int64)(unsafe.Add(b, _consts[57]))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	Fn1173(m, a+224, a+128, a+112, a+96, 1512546099)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = 4679002518326345728
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	y = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	A = *(*int64)(unsafe.Add(b, _consts[58]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, _consts[59]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	Fn1173(m, a+224, a+80, a+64, a+48, -1892672149)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	k = 4679003617837973504
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	C = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = l
	E = *(*int64)(unsafe.Add(b, _consts[60]))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, _consts[61]))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn1173(m, a+224, a+32, a+16, a, -1535856657)
	b = m.M
	t = m.ExcPending
	if t == 0 {
		m.G0 = a + 2352
		return
	}
a:
	return
}
func Fn944(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, q, r, s, t, j, u, k, v int32
	var l, n, w, x, c, y, d, e, z, A, B, C, D, E, F, f int64
	var i, G, g, H, h float64
	o = m.G0
	b = o - 4192
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+80)) < 131073 {
		goto d
	}
	Fn935(m, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	i = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n != 1 {
		goto h
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto e
	}
f:
	if 33030144 <= uint32(b+2144) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+2144)) < 131073 {
		goto g
	}
	Fn935(m, b+2144)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[62]))
	j = base.I32_trunc_sat_f64_u(i)
	if uint32(t) <= uint32(j) {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, _consts[65]))
	c = *(*int64)(unsafe.Add(a, uint32(u+j<<3)))
	if c == 0 {
		goto a
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	h = base.F64_reinterpret_i64(c)
	f = 1
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
j:
	m.G0 = b + 4192
	return
b:
	return
e:
	w = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto j
h:
	if base.I32_wrap_i64(n) != 1 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(i) != 0 {
		goto f
	}
	goto e
a:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	z = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	A = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn1720(m, b+2144, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	H = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	h = H
	f = F
	goto c
i:
	if c&4398046511104 == 0 {
		goto k
	}
	k = b + 2128
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(k))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
	y = *(*int64)(unsafe.Add(a, uint32(b)+2136))
	G = *(*float64)(unsafe.Add(a, uint32(b)+2128))
	g = G
	d = y
l:
	if d == 0 {
		goto a
	}
	if d != 7 {
		h = g
		f = d
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		h = g
		f = d
		goto c
	}
	goto a
k:
	g = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	d = int64(uint64(c)>>43) & 255
	goto l
}
func Fn961(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, y, i, e, z, A, c, j, h, B, C int32
	var D, k, E, F, G int32
	var H, I, J, K, l, L, N, O, P, Q, R, n, d, o, p, S int64
	var T, U, V, W, q, f, X, Y, Z, aa, ab, g, ac, ad, ae, af int64
	var ag, ah, r, s float64
	_, _ = w, x
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+304)) < 131073 {
		goto c
	}
	Fn935(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
c:
	w = 0
	H = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = H
	x = 8
	I = *(*int64)(unsafe.Add(a, _consts[68]))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	J = *(*int64)(unsafe.Add(a, _consts[69]))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	K = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = l
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Fn1152(m, b+256, b+160, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if i != 33 {
		goto e
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	e = b + 208
	z = 0
	A = m.G0
	c = A - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	ag = *(*float64)(unsafe.Add(a, uint32(b+128)))
	h = j + base.I32_trunc_sat_f64_u(ag)
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if B == z {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if C != 0 {
		goto g
	}
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
a:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	S = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = S
	k = base.I32_wrap_i64(p)
	if k == 33 {
		goto h
	}
	if k != 6 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665034322607079424
d:
	m.G0 = c + 48
	V = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	E = Fn2624(m, b+112, 64280, 8)
	a = m.M
	s = base.F64_convert_i32_s(E)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	Fn1720(m, b+224, b+96, b+80, b+64, b+48)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn1713(m, l0, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G == 0 {
		m.G0 = b + 2352
		return
	}
b:
	return
e:
	if i == 6 {
		goto k
	}
	r = float64(0)
l:
	s = r
	goto j
g:
	D = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(j+D)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto a
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto a
	}
	if d&4398046511104 != 0 {
		Fn2513(m, c+32, d)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(e))) = 4665051914793123840
	goto d
h:
	T = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = U
	Fn1314(m, c+32, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 195
	ah = *(*float64)(unsafe.Add(a, uint32(c)+32))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ah))
	goto d
k:
	r = float64(1)
	goto l
}
func Fn987(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, n, o, p, q, r, s, t int32
	var c, f, d, u, e, v, w, x, y, z, A, B, C, D, E, F int64
	var G, g int64
	var h float64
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
	Fn935(m, a+240)
	b = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	l = *(*int32)(unsafe.Add(b, _consts[72]))
	if l != 0 {
		h = float64(57624)
		goto d
	}
	n = Fn1360(m)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(n)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+192)) = h
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = d
	u = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = u
	Fn1453(m, a+224, a+128, a+112)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if q != 32 {
		goto e
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	v = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = v
	w = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = e
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = x
	Fn1452(m, a+160, a+32, a+16, a)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	g = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2288
	return
a:
	return
e:
	z = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = A
	Fn2643(m, a+208, a+96, 64192, 1052136)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	Fn1713(m, a+160, a+80, a+64, a+48)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1018(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, g, h, c, i, s, j, k, t, u, l, e, n, d, v int32
	var w, x int32
	var y, f float64
	var z, A, o, B, C, D, E, F, G, H, p, I, J, K, L, N int64
	var O, P, Q, R, S, T, q int64
	_ = w
	r = m.G0
	b = r - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = g + base.I32_trunc_sat_f64_u(y)
	c = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(c)
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	i = Fn1407(m, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if j == 0 {
		goto c
	}
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_s(i)
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	k = Fn1408(m, b+144, b+128, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if k == -1 {
		goto c
	}
	if c == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+j+k<<2)))
	l = -1
	e = u + l
	f = base.F64_convert_i32_s(e)
	if l < e {
		d = e
		goto e
	}
	if base.F64_gt(f, float64(0)) != 0 {
		goto f
	}
	n = 0
g:
	d = n
e:
	if 2147483646 < uint32(d) {
		goto d
	}
	if base.F64_ne(f, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn2609(m, c, d, b+48)
	a = m.M
b:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 240
	return
a:
	return
c:
	if c == 0 {
		goto h
	}
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn2617(m, b+224, c, b+32)
	a = m.M
h:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	w = Fn1031(m, b+16, b, i)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto b
f:
	n = -1
	goto g
d:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	K = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn1157(m, b+224, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, f, g, j, k, h, d, x, y, z, A, c, B, l int32
	var e, n, o, C, D, i, p, E, F, G, H int32
	var I, J, q, r, K, L float64
	var N, O, P, Q, s, R, S, t, u, T, U, V, W, X, Y int64
	v = m.G0
	b = v - 160
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w == 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f&-129 == 67 {
		goto c
	}
	if f < 6 {
		goto c
	}
	I = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(I) == 0) != 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if g&-129 == 67 {
		goto d
	}
	if g < 6 {
		goto d
	}
	J = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(J) == 0) != 0 {
		goto d
	}
	j = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[8]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(x) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = d + k
	y = *(*int32)(unsafe.Add(a, _consts[11]))
	z = 72
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(d)>>4)))) = uint8(z)
	c = d
h:
	B = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	e = l + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4
	n = c + 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(32))
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	o = b + 144
	Fn2617(m, o, c, b+96)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	Fn2617(m, o, c, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 33
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(s+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto e
	}
a:
	m.G0 = b + 160
	return
d:
	Fn2532(m, 42, 7192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2532(m, 42, 7136)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2532(m, 42, 7096)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	A = Fn2534(m, k, 72)
	a = m.M
	c = A
	goto h
e:
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(K) == 57632 {
		goto a
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1170(m, b+144, b+48, b+32, 132808088)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if i&-129 == 67 {
		goto a
	}
	if i < 6 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+144))
	p = 0
	if base.B2i32(i != 7)|base.B2i32(base.I32_trunc_sat_f64_u(L) != p) == p {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1179(m, b+112, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto a
i:
	if s == 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	C = Fn2518(m, b+64)
	a = m.M
	if C == 0 {
		goto a
	}
	goto e
b:
	return
}
func Fn1035(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, k, l, n, o, p int32
	var q, r, s, t, u, v, w, c, d, x, y, z, A, e, f, g int64
	var B, C, D, E, F, G, h, i, H, I, J, K, L, N, O int64
	j = m.G0
	b = j - 224
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if q&4294967167 != 67 {
		goto b
	}
	r = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if r != 1 {
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 != 67 {
		goto d
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
e:
	c = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	Fn2618(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 224
	return
c:
	Fn2532(m, 42, 56632)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	g = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn1158(m, b+160, b+128, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1158(m, b+176, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if o == 5 {
		goto c
	}
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+184)))
	if J == 5 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2635(m, l0, b+64, b+48)
	a = m.M
	goto f
d:
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = w
	Fn1013(m, b+208, b+32)
	a = m.M
	k = m.ExcPending
	if k == 0 {
		goto e
	}
a:
	return
}
func Fn1046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, f, B, k, e, g, d, C, D, E, F, G, H, l, h, n int32
	var o, I, J, p, q, r, b, K, c, s, t, L, N, i, j int32
	var O, u, v, w float64
	var x, y, P, Q, R, S, T, U, V, W, z int64
	_, _ = I, J
	A = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(O))+23)))
	if B == A {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[75])) = 2
e:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	return
d:
	u = *(*float64)(unsafe.Add(a, _consts[73]))
	if base.F64_ne(u, float64(0)) != 0 {
		w = u
		goto f
	}
	k = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	e = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[8]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[10])))
	if uint32(C) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[9]))) = d + e
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	E = -2
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(E)
	if e == 0 {
		l = d
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, G+d, F, e)
	h = d
h:
	*(*int64)(unsafe.Add(a, _consts[76])) = 195
	n = 2147483647
	if uint32(h) < uint32(n) {
		goto i
	}
	o = n
j:
	v = base.F64_convert_i32_u(o)
	*(*float64)(unsafe.Add(a, _consts[73])) = v
	w = v
f:
	I = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = 1
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, _consts[77])) = x
	J = 8
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, _consts[78])) = y
	*(*int64)(unsafe.Add(a, _consts[79])) = x
	*(*int64)(unsafe.Add(a, _consts[80])) = y
	p = base.I32_trunc_sat_f64_u(w)
	q = 2147483647
	if uint32(p) < uint32(q) {
		goto k
	}
	r = q
l:
	b = f + r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	*(*int32)(unsafe.Add(a, uint32(b))) = l3
	if 0 < l5 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = -1
b:
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = -1
n:
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = -1
o:
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -1
p:
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = -1
q:
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = -1
r:
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = -1
s:
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = -1
	s = -1
	i = s
	j = s
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = i
	goto e
a:
	h = l
	goto h
g:
	H = Fn2534(m, e, 0)
	a = m.M
	l = H
	goto a
i:
	o = h
	goto j
k:
	r = p
	goto l
t:
	W = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = W
	t = -1
	if uint32(l5) < 9 {
		i = t
		j = t
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+68))
	N = *(*int32)(unsafe.Add(a, uint32(c)+64))
	i = N
	j = L
	goto c
u:
	V = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = V
	if l5 != 7 {
		goto t
	}
	goto s
v:
	U = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = U
	if 6 < uint32(l5) {
		goto u
	}
	goto r
w:
	T = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = T
	if l5 != 5 {
		goto v
	}
	goto q
x:
	S = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = S
	if 4 < uint32(l5) {
		goto w
	}
	goto p
y:
	R = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = R
	if l5 != 3 {
		goto x
	}
	goto o
z:
	Q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = Q
	if 2 < uint32(l5) {
		goto y
	}
	goto n
m:
	K = *(*int32)(unsafe.Add(a, _consts[81]))
	c = f + K
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = P
	if l5 != 1 {
		goto z
	}
	goto b
	goto b
}
func Fn1049(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, _consts[82]))
	I = n + 1
	J = I * 24
	t = *(*int32)(unsafe.Add(a, _consts[83]))
	if t < J {
		goto h
	}
	a4 = *(*float64)(unsafe.Add(a, _consts[84]))
	X = a4
i:
	a2 = 0
	*(*int32)(unsafe.Add(a, _consts[82])) = I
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
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	if au != 0 {
		goto q
	}
	Fn2536(m)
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
	W = *(*float64)(unsafe.Add(a, _consts[84]))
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
	*(*int64)(unsafe.Add(a, _consts[85])) = 195
	a1 = 0
	*(*float64)(unsafe.Add(a, _consts[84])) = V
	*(*int32)(unsafe.Add(a, _consts[83])) = b
	X = V
	goto i
p:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+7)>>3))+uint32(_consts[86]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[8]))))
	x = O * 12
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aH) <= uint32(f) {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = f + p
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	a9 = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(a9) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	aG = Fn2506(m, aF, 33561962, d)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = d + 32
	goto y
A:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = e + o
	az = *(*int32)(unsafe.Add(a, _consts[11]))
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
	a5 = *(*int64)(unsafe.Add(a, _consts[90]))
	a6 = *(*int64)(unsafe.Add(a, _consts[91]))
	Y = a5 + a6
	C = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	a7 = *(*int64)(unsafe.Add(a, _consts[93]))
	if a7 < 51 {
		E = C
		goto B
	}
	a8 = *(*int64)(unsafe.Add(a, _consts[94]))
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
	ad = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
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
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, Y)
	a = m.M
M:
	if uint32(i) < 8193 {
		goto N
	}
	aw = Fn2556(m, i, 0)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	ax = Fn2554(m, u)
	a = m.M
	if ax == 0 {
		goto z
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	v = u * 12
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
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
	aO = *(*int32)(unsafe.Add(a, _consts[4]))
	if aO != 0 {
		goto O
	}
	Fn2536(m)
	a = m.M
	goto g
P:
	k = A
	goto a
Q:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	be = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(be) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[89]))
	a0 = Fn2506(m, aZ, 33561962, g)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = h + q
	aT = *(*int32)(unsafe.Add(a, _consts[11]))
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
	ba = *(*int64)(unsafe.Add(a, _consts[90]))
	bb = *(*int64)(unsafe.Add(a, _consts[91]))
	ah = ba + bb
	F = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bc = *(*int64)(unsafe.Add(a, _consts[93]))
	if bc < 51 {
		H = F
		goto S
	}
	bd = *(*int64)(unsafe.Add(a, _consts[94]))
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
	am = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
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
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, ah)
	a = m.M
ad:
	if uint32(j) < 8193 {
		goto ae
	}
	aQ = Fn2556(m, j, 0)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[86]))))
	aR = Fn2554(m, y)
	a = m.M
	if aR == 0 {
		goto Q
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	z = y * 12
	h = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aS = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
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
func Fn1057(m *base.Module, l0 int32) {
	a := m.M
	var aw float64
	var k, s, t, u, Q, v, R, b, S, w, ax, c, h, ay, az, aA int32
	var x, aB, l, y, d, aC, aD, aE, aF, aG, z, aH, aI, aJ, aK, T int32
	var n, A, e, aL, aM, aN, aO, aP, f, i, aQ, aR, aS, B, aT, o int32
	var C, g, aU, aV, aW, aX, aY, D, aZ, a0, a1, a2, j, U, E, V int32
	var W, p, F, X, a3, G, H, Y, Z, aa, I, a4, a5, a6, ab, ac int32
	var a7 int32
	var a8, a9, ad, J, ba, bb, ae, af, K, ag, L, ah, ai, q, aj, ak int64
	var al, bc, bd, be, am, N, bf, bg, an, ao, O, ap, P, aq, ar, r int64
	var as, at, au, bh, av int64
	_, _, _, _, _, _, _, _ = az, aH, aK, aR, aZ, a2, a4, a7
	aw = *(*float64)(unsafe.Add(a, _consts[95]))
	if base.F64_ne(aw, float64(0)) != 0 {
		goto d
	}
	k = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = k
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = s + 10932
	u = k
	Q = k
	v = k
g:
	R = int32(*(*int8)(unsafe.Add(a, uint32(t+u))))
	b = int32(int64(R&127<<(uint(v)%32)) | int64(Q))
	S = u + 1
	if R < 0 {
		u = S
		Q = b
		v = v + 7
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[96])) = S
	w = b * 5
	if uint32(w) < 8193 {
		goto h
	}
	ax = m.G0
	c = ax - 32
	m.G0 = c
	h = w
e:
	ay = *(*int32)(unsafe.Add(a, _consts[4]))
	if ay != 0 {
		goto i
	}
	Fn2536(m)
	a = m.M
	goto e
d:
	av = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = av
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	return
a:
	U = 2147483647
	if uint32(j) < uint32(U) {
		goto j
	}
	E = U
k:
	if b < 1 {
		goto l
	}
	V = s + E
	W = 0
	p = W
	F = W
m:
	*(*int32)(unsafe.Add(a, uint32(V+p<<2))) = F
	X = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[96]))
	G = a3
	H = X
	Y = X
n:
	Z = int32(*(*int8)(unsafe.Add(a, uint32(t+G))))
	aa = int32(int64(Z&127<<(uint(H)%32)) | int64(Y))
	I = G + 1
	if Z < 0 {
		G = I
		H = H + 7
		Y = aa
		goto n
	}
	a4 = 0
	*(*int32)(unsafe.Add(a, _consts[96])) = I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(t+I))))
	*(*uint8)(unsafe.Add(a, uint32(V+b<<2+p))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, _consts[96]))
	ab = 1
	*(*int32)(unsafe.Add(a, _consts[96])) = a6 + ab
	ac = p + ab
	if ac != b {
		p = ac
		F = aa + F
		goto m
	}
l:
	*(*int64)(unsafe.Add(a, _consts[97])) = 195
	a7 = 0
	*(*float64)(unsafe.Add(a, _consts[95])) = base.F64_convert_i32_u(E)
	*(*int32)(unsafe.Add(a, _consts[98])) = b
	goto d
h:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(w+7)>>3))+uint32(_consts[86]))))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(T<<1)+uint32(_consts[8]))))
	A = T * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	aL = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if uint32(aL) <= uint32(e) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = e + n
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = 254
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(e)>>4)))) = uint8(aO)
	if n == aM {
		j = e
		goto a
	}
	base.MemoryFill(m, s+e, int32(0), n)
	j = e
	goto a
p:
	j = z
	goto a
q:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	bc = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[89]))
	aK = Fn2506(m, aJ, 33561962, c)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto p
r:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = d + l
	aD = *(*int32)(unsafe.Add(a, _consts[11]))
	aE = -2
	*(*uint8)(unsafe.Add(a, uint32(aD+int32(uint32(d)>>4)))) = uint8(aE)
	if l == 0 {
		z = d
		goto b
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aG+d, aF, l)
	z = d
	goto b
i:
	az = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[90]))
	a9 = *(*int64)(unsafe.Add(a, _consts[91]))
	ad = a8 + a9
	J = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	ba = *(*int64)(unsafe.Add(a, _consts[93]))
	if ba < 51 {
		L = J
		goto s
	}
	bb = *(*int64)(unsafe.Add(a, _consts[94]))
	ae = bb << 1
	af = 134217728
	if ae < af {
		goto t
	}
	K = af
u:
	if J < K {
		goto v
	}
	ag = J
w:
	L = ag
s:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ai) < uint64(ah) {
		goto x
	}
	q = 0
y:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto z
	}
	ak = aj
A:
	if uint64(q) < uint64(L) {
		goto B
	}
	al = L
C:
	if ad < al {
		goto D
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, ad)
	a = m.M
D:
	if uint32(h) < 8193 {
		goto E
	}
	aA = Fn2556(m, h, 0)
	a = m.M
	z = aA
	goto b
t:
	K = ae
	goto u
v:
	ag = K
	goto w
x:
	q = int64(uint64(ah-ai) >> 2)
	goto y
z:
	ak = q
	goto A
B:
	al = ak
	goto C
E:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[86]))))
	aB = Fn2554(m, x)
	a = m.M
	if aB == 0 {
		goto q
	}
	l = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[8]))))
	y = x * 12
	d = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aC = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aC) <= uint32(d) {
		h = l
		goto e
	}
	goto r
o:
	aP = m.G0
	f = aP - 32
	m.G0 = f
	i = n
f:
	aQ = *(*int32)(unsafe.Add(a, _consts[4]))
	if aQ != 0 {
		goto F
	}
	Fn2536(m)
	a = m.M
	goto f
G:
	j = D
	goto a
H:
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = a0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bh = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	a1 = *(*int32)(unsafe.Add(a, _consts[89]))
	a2 = Fn2506(m, a1, 33561962, f)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto G
I:
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9]))) = g + o
	aV = *(*int32)(unsafe.Add(a, _consts[11]))
	aW = -2
	*(*uint8)(unsafe.Add(a, uint32(aV+int32(uint32(g)>>4)))) = uint8(aW)
	if o == 0 {
		D = g
		goto c
	}
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aY+g, aX, o)
	D = g
	goto c
F:
	aR = 0
	bd = *(*int64)(unsafe.Add(a, _consts[90]))
	be = *(*int64)(unsafe.Add(a, _consts[91]))
	am = bd + be
	N = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bf = *(*int64)(unsafe.Add(a, _consts[93]))
	if bf < 51 {
		P = N
		goto J
	}
	bg = *(*int64)(unsafe.Add(a, _consts[94]))
	an = bg << 1
	ao = 134217728
	if an < ao {
		goto K
	}
	O = ao
L:
	if N < O {
		goto M
	}
	ap = N
N:
	P = ap
J:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ar) < uint64(aq) {
		goto O
	}
	r = 0
P:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto Q
	}
	at = as
R:
	if uint64(r) < uint64(P) {
		goto S
	}
	au = P
T:
	if am < au {
		goto U
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, am)
	a = m.M
U:
	if uint32(i) < 8193 {
		goto V
	}
	aS = Fn2556(m, i, 0)
	a = m.M
	D = aS
	goto c
K:
	O = an
	goto L
M:
	ap = O
	goto N
O:
	r = int64(uint64(aq-ar) >> 2)
	goto P
Q:
	at = r
	goto R
S:
	au = at
	goto T
V:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	aT = Fn2554(m, B)
	a = m.M
	if aT == 0 {
		goto H
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(B<<1)+uint32(_consts[8]))))
	C = B * 12
	g = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	aU = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[10])))
	if uint32(aU) <= uint32(g) {
		i = o
		goto f
	}
	goto I
j:
	E = j
	goto k
}
func Fn1070(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, o, c, f, T, p, U, q, V, h, r, s, W, X, t int32
	var u, Y, v, w, Z, aa, ab, x, ac, ad, i, ae, af, ag, j, ah int32
	var ai, y, aj, ak, al, am, d, z, A, B, an, ao, ap, C, D, aq int32
	var E, F, ar, as, at, au int32
	var av, e, aw, g float64
	var G, H, I, J, K, k, L, ax, ay, az, aA, aB, l, N, O, P int64
	var aC, n, aD, aE, Q, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(av)
	f = o + c
	T = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if T != 0 {
		goto e
	}
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+16))
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto b
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto k
	}
	J = I
l:
	k = J
f:
	L = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = L
	W = 2
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(W)
	*(*int64)(unsafe.Add(a, uint32(f))) = k
	if c == 0 {
		goto a
	}
	X = 0
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	if t == X {
		goto a
	}
	u = int32(uint32(c) >> 4)
	if uint32(c) < uint32(t) {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	v = int32(uint32(c) >> 5)
	w = Y + v&134217472 + v&224
	ax = *(*int64)(unsafe.Add(a, uint32(w)))
	ay = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if ax&(int64(1)<<(uint(base.I64_extend_i32_u(u))%64))&(ay^-1) == 0 {
		goto n
	}
m:
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(c)>>9)))) = uint8(aa)
n:
	ab = *(*int32)(unsafe.Add(a, _consts[11]))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ab+u))))
	if x == 32 {
		goto a
	}
	if x == 246 {
		goto a
	}
	ac = 32
	ad = *(*int32)(unsafe.Add(a, _consts[99]))
	i = int32(uint32(c) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+i))))
	switch ae + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
	}
a:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f)+34)))
	if am != 0 {
		goto q
	}
	aw = *(*float64)(unsafe.Add(a, _consts[100]))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	Fn2617(m, b+32, base.I32_trunc_sat_f64_u(aw), b+16)
	a = m.M
q:
	if p == 0 {
		goto e
	}
	d = p
r:
	z = o + d
	A = *(*int32)(unsafe.Add(a, uint32(z)+24))
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 0
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	l = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	B = b + 32
	g = *(*float64)(unsafe.Add(a, uint32(b)))
	N = l + -1
	if 3 < uint64(N) {
		goto c
	}
	switch base.I32_wrap_i64(N) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto s
	}
	O = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(O) {
		goto t
	}
	P = O
u:
	n = P
g:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(ao+d)+16)) = n
	if d == an {
		goto d
	}
	ap = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	if C == ap {
		goto d
	}
	D = int32(uint32(d) >> 4)
	if uint32(d) < uint32(C) {
		goto v
	}
	aq = *(*int32)(unsafe.Add(a, _consts[5]))
	E = int32(uint32(d) >> 5)
	F = aq + E&134217472 + E&224
	aD = *(*int64)(unsafe.Add(a, uint32(F)))
	aE = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if aD&(int64(1)<<(uint(base.I64_extend_i32_u(D))%64))&(aE^-1) == 0 {
		goto w
	}
v:
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	as = 1
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(d)>>9)))) = uint8(as)
w:
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+D))))
	switch au + -246 {
	case 0, 2:
		goto d
	default:
	}
	Fn2557(m, d, 248)
	a = m.M
d:
	Fn2515(m, d)
	a = m.M
	Q = 0
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = Q
	*(*int64)(unsafe.Add(a, uint32(B))) = Q
	if A != 0 {
		d = A
		goto r
	}
e:
	R = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
	m.G0 = b + 48
	return
b:
	k = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
j:
	if base.F64_ge(e, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
y:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto f
k:
	J = 9221120237041090560
	goto l
h:
	U = 0
	q = Fn2512(m, U, 4)
	a = m.M
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	h = q + V
	K = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(e, float64(0))
	if uint64(K) < 4294967296 {
		goto z
	}
	r = 2
A:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto y
z:
	r = 1
	goto A
i:
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(c)>>4)))) = uint8(ac)
	goto a
p:
	if c&8191 != 0 {
		goto a
	}
	goto i
o:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	j = ag + i*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if ah&8 == af {
		y = i
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)+8))
	y = ai
B:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ak = base.I32_rem_u_s(c-y<<13, aj)
	if ak == 0 {
		goto i
	}
	goto a
c:
	n = l<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
s:
	if base.F64_ge(g, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	aC = Fn2634(m, g)
	a = m.M
	n = aC
	goto g
t:
	P = 9221120237041090560
	goto u
}
func Fn1071(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s int32
	var d, t, u, v, w, f, x, y, z, A, B, C int64
	var e, D, E, g, h, i, F, G, j, H, I, c, k, l float64
	n = m.G0
	b = n - 112
	m.G0 = b
	d = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(d) != 1 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	if d != 1 {
		goto d
	}
	g = e
	h = e
e:
	i = base.F64_sub(h, g)
	if base.F64_eq(i, i) != 0 {
		goto f
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
a:
	m.G0 = b + 112
	return
f:
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f != 1 {
		goto g
	}
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = F
h:
	if base.F64_gt(base.F64_abs(j), float64(8.64e+15)) == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 9221120237041090560
	goto a
d:
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn1032(m, b+96, b+48)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	D = *(*float64)(unsafe.Add(a, uint32(b)+96))
	Fn1032(m, b+80, b+32)
	a = m.M
	p = m.ExcPending
	if p == 0 {
		E = *(*float64)(unsafe.Add(a, uint32(b)+80))
		g = E
		h = D
		goto e
	}
b:
	return
g:
	if base.I32_wrap_i64(f) != 1 {
		goto j
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = y
k:
	G = *(*float64)(unsafe.Add(a, uint32(b)+96))
	j = G
	goto h
j:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn1020(m, b+96, b+16)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
	goto k
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r != 1 {
		goto l
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = H
m:
	k = float64(0)
	if base.F64_gt(c, k)|base.F64_lt(c, k) != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
l:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1020(m, b+96, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = I
	goto m
n:
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*float64)(unsafe.Add(a, uint32(l0))) = c
		goto a
	}
	l = base.F64_trunc(c)
	if base.F64_ne(l, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn1094(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var X, b, z, Y, Z, aa, ab, n, e, f, A, B, ac, C, D, o int32
	var i, ad, ae, af, ag, g, E, F, p, q, j, k, l, ah, G, ai int32
	var H, aj, ak, r, s, I, t, u, J, al, K, L, v, N, am, O int32
	var P, an, ao, ap int32
	var aq, ar, as, c, Q, w, R, S, at, au, h, x, T, U, d, V float64
	var W, y float64
	var av, aw, ax, ay, az, aA, aB, aC, aD int64
	X = m.G0
	b = X - 48
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z {
	case 0:
		goto i
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto j
	default:
	}
	if z == 67 {
		goto e
	}
d:
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if av&4294967167 != 67 {
		goto k
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
l:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aB
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ab != 195 {
		goto e
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ar)
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(e+n)))
	A = f << 1
	B = A + 6
	if uint32(B) < 8193 {
		goto m
	}
	ac = Fn2534(m, B, 67)
	a = m.M
	g = ac
f:
	*(*int32)(unsafe.Add(a, uint32(e+g))) = f
	if f == 0 {
		goto g
	}
	E = f & 3
	if uint32(f) < 4 {
		s = 0
		goto n
	}
	F = 0
	p = g
	q = n
o:
	j = e + p
	k = 4
	l = e + q
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(ah)
	G = 6
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+G))) = uint16(ai)
	H = 8
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l+G))))
	*(*uint16)(unsafe.Add(a, uint32(j+H))) = uint16(aj)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ak)
	r = F + k
	if f&-4 != r {
		F = r
		p = p + H
		q = q + k
		goto o
	}
	if E == 0 {
		goto g
	}
	s = r
n:
	I = 4
	t = s + n + e + I
	u = g + s<<1 + e + I
	J = E
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(al)
	K = J + -1
	if K != 0 {
		t = t + 1
		u = u + 2
		J = K
		goto p
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
e:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	v = base.I32_trunc_sat_f64_u(as)
	N = *(*int32)(unsafe.Add(a, uint32(L+v)))
	am = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if am != 1 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	if base.F64_lt(c, base.F64_convert_i32_s(N)) == 0 {
		goto b
	}
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	P = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
r:
	S = base.F64_convert_i32_s(P)
	W = base.F64_add(base.F64_add(S, S), base.F64_convert_i32_u(v))
s:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(W))+4)))
	y = base.F64_convert_i32_u(ap)
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = b + 48
	return
j:
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aq) != 0 {
		goto d
	}
	Fn2532(m, 42, 30512)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn2532(m, 42, 30512)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
k:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn1013(m, b+32, b+16)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto l
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(A+13)>>3))+uint32(_consts[86]))))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C<<1)+uint32(_consts[8]))))
	o = C * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9])))
	ad = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if !(uint32(ad) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[9]))) = i + D
		ae = *(*int32)(unsafe.Add(a, _consts[11]))
		af = 67
		*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(i)>>4)))) = uint8(af)
		g = i
		goto f
	}
	ag = Fn2534(m, D, 67)
	a = m.M
	g = ag
	goto f
b:
	an = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if an != 1 {
		goto t
	}
	at = *(*float64)(unsafe.Add(a, uint32(l2)))
	h = at
u:
	x = float64(0)
	if base.F64_gt(h, x)|base.F64_lt(h, x) != 1 {
		d = x
		goto c
	}
	if base.F64_ne(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto v
	}
	d = h
c:
	V = math.Float64frombits(uint64(0x7ff8000000000000))
	if base.F64_lt(d, float64(0)) != 0 {
		y = V
		goto h
	}
	if base.F64_ge(d, base.F64_convert_i32_s(N)) != 0 {
		y = V
		goto h
	}
	W = base.F64_add(base.F64_add(d, d), base.F64_convert_i32_u(v))
	goto s
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		O = 0
		goto w
	}
	Q = float64(4.294967296e+09)
	w = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), Q)), c)
	if base.F64_lt(w, float64(0)) != 0 {
		goto x
	}
	R = w
y:
	O = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(R))
w:
	P = O
	goto r
x:
	R = base.F64_add(w, Q)
	goto y
t:
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn1020(m, b+32, b)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	au = *(*float64)(unsafe.Add(a, uint32(b)+32))
	h = au
	goto u
v:
	T = float64(0)
	U = base.F64_trunc(h)
	if base.F64_eq(U, T) != 0 {
		d = T
		goto c
	}
	d = U
	goto c
}
func Fn1110(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, v, k, o, p, w, q, f, U, V, W, x, X, y int32
	var l, Y, c, z, Z, r, A, B, s, C, D, aa, ab, ac, d, E int32
	var F int32
	var ad, G, g, h, H, I, i, J, ae, K, L, n, N, t float64
	var e, O, P, af, ag, ah, ai, aj, u, ak, Q, j, al, am, an, R int64
	_ = Z
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = v + base.I32_trunc_sat_f64_u(ad)
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 <= o {
		goto i
	}
	t = math.Float64frombits(uint64(0xfff0000000000000))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 64
	return
i:
	p = S
	G = math.Float64frombits(uint64(0xfff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = G
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) <= uint32(f) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) <= uint32(f) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	if base.I32_wrap_i64(P) != 1 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	y = 32
	l = b + y
	Y = m.G0
	c = Y - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if Q == u {
		goto o
	}
	H = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = H
	if Q != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	z = Fn2638(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	Z = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	i = I
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	R = j
u:
	r = base.I32_wrap_i64(R)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	J = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = J
q:
	m.G0 = c + 32
	ae = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto y
	}
	if base.F64_gt(h, g) != 0 {
		n = h
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	K = float64(1)
	L = base.F64_div(K, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = L
	if base.F64_gt(L, base.F64_div(K, g)) != 0 {
		n = h
		goto f
	}
g:
	n = g
f:
	E = f + 1
	if o != E {
		q = q + 8
		f = E
		g = n
		goto k
	}
	if w&1 != 0 {
		goto z
	}
	N = n
A:
	t = N
	goto d
B:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
y:
	F = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + F
		G = g
		w = F
		goto j
	}
	goto B
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	goto c
l:
	if e&4398046511104 != 0 {
		x = b + 32
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn1020(m, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto n
	}
	return
o:
	H = float64(1)
	goto p
r:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(I))
	goto s
h:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+D)))
	d = base.B2i32(ac == aa)
	goto a
e:
	s = 0
	if r != 1 {
		d = s
		goto a
	}
	if A != 67 {
		d = s
		goto a
	}
	if base.F64_ne(i, float64(0)) != 0 {
		d = s
		goto a
	}
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		D = C
		goto h
	}
	d = 1
	goto a
t:
	R = 1
	goto u
v:
	B = base.I32_trunc_sat_f64_u(i)
	if B != 0 {
		D = B
		goto h
	}
	d = 1
	goto a
w:
	J = float64(0)
	goto x
z:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto A
}
func Fn1111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var S, T, b, v, k, o, p, w, q, f, U, V, W, x, X, y int32
	var l, Y, c, z, Z, r, A, B, s, C, D, aa, ab, ac, d, E int32
	var F int32
	var ad, G, g, h, H, I, i, J, ae, K, L, n, N, t float64
	var e, O, P, af, ag, ah, ai, aj, u, ak, Q, j, al, am, an, R int64
	_ = Z
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = v + base.I32_trunc_sat_f64_u(ad)
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1 <= o {
		goto i
	}
	t = math.Float64frombits(uint64(0x7ff0000000000000))
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 64
	return
i:
	p = S
	G = math.Float64frombits(uint64(0x7ff0000000000000))
	w = 0
j:
	q = v + p<<3
	f = p
	g = G
k:
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(U) <= uint32(f) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(V) <= uint32(f) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int64)(unsafe.Add(a, uint32(q+W)))
	if e == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
c:
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	af = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	if base.I32_wrap_i64(P) != 1 {
		goto m
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
n:
	h = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = h
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ak = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	y = 32
	l = b + y
	Y = m.G0
	c = Y - y
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	Q = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if Q == u {
		goto o
	}
	H = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = H
	if Q != 1 {
		goto q
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)))
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	z = Fn2638(m, c+16, c)
	a = m.M
	if z != 2 {
		d = z
		goto a
	}
	Z = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	i = I
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	R = j
u:
	r = base.I32_wrap_i64(R)
	A = r & -129
	if A != 67 {
		goto e
	}
	if r != 1 {
		goto e
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	J = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = J
q:
	m.G0 = c + 32
	ae = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_ne(ae, float64(0)) != 0 {
		goto y
	}
	if base.F64_lt(h, g) != 0 {
		n = h
		goto f
	}
	if base.F64_ne(h, float64(0)) != 0 {
		goto g
	}
	if base.F64_ne(g, float64(0)) != 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 1
	K = float64(1)
	L = base.F64_div(K, h)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = L
	if base.F64_lt(L, base.F64_div(K, g)) != 0 {
		n = h
		goto f
	}
g:
	n = g
f:
	E = f + 1
	if o != E {
		q = q + 8
		f = E
		g = n
		goto k
	}
	if w&1 != 0 {
		goto z
	}
	N = n
A:
	t = N
	goto d
B:
	t = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
y:
	F = 1
	if base.B2i32(o+-1 == f) == 0 {
		p = f + F
		G = g
		w = F
		goto j
	}
	goto B
b:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	goto c
l:
	if e&4398046511104 != 0 {
		x = b + 32
		*(*int64)(unsafe.Add(a, uint32(x)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(x))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto c
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn1020(m, b+32, b+16)
	a = m.M
	X = m.ExcPending
	if X == 0 {
		goto n
	}
	return
o:
	H = float64(1)
	goto p
r:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(I))
	goto s
h:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+D)))
	d = base.B2i32(ac == aa)
	goto a
e:
	s = 0
	if r != 1 {
		d = s
		goto a
	}
	if A != 67 {
		d = s
		goto a
	}
	if base.F64_ne(i, float64(0)) != 0 {
		d = s
		goto a
	}
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		D = C
		goto h
	}
	d = 1
	goto a
t:
	R = 1
	goto u
v:
	B = base.I32_trunc_sat_f64_u(i)
	if B != 0 {
		D = B
		goto h
	}
	d = 1
	goto a
w:
	J = float64(0)
	goto x
z:
	N = math.Float64frombits(uint64(0x7ff8000000000000))
	goto A
}
func Fn1113(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Y, b, s, t, Z, aa, ab, u, ac, l, g, ad, c, v, ae, n int32
	var w, x, o, y, z, af, ag, ah, d, ai, e, A, aj, p, B, C int32
	var q, D, E, ak, al, am, f int32
	var F, G, r, an, H, ao, I, J, K, L, h, N, ap, O, P, i float64
	var Q float64
	var R, S, aq, ar, as, at, T, au, av, aw, ax, ay, az, aA, U, j int64
	var aB, aC, aD, V, aE, aF, W, k, aG, aH, aI, X int64
	_, _ = ae, aj
	Y = m.G0
	b = Y - 112
	m.G0 = b
	F = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S != 1 {
		goto m
	}
	if R != 1 {
		goto c
	}
	if base.F64_ne(F, G) != 0 {
		goto c
	}
e:
	r = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T != 1 {
		goto n
	}
	if base.F64_eq(r, float64(0)) != 0 {
		H = r
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
d:
	m.G0 = b + 112
	return
c:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ac != 1 {
		goto h
	}
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	l = b + 96
	g = b + 16
	ad = m.G0
	c = ad - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	U = int64(*(*uint32)(unsafe.Add(a, uint32(g)+8)))
	if U == 1 {
		goto o
	}
	K = float64(0)
p:
	*(*float64)(unsafe.Add(a, uint32(l))) = K
	if U != 1 {
		goto q
	}
	L = *(*float64)(unsafe.Add(a, uint32(g)))
	j = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
	aB = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aD
	v = Fn2638(m, c+16, c)
	a = m.M
	if v != 2 {
		d = v
		goto a
	}
	ae = base.B2i32(base.I32_wrap_i64(j) == 2)
	if base.I32_wrap_i64(j) == 2 {
		goto r
	}
	h = L
s:
	if base.I32_wrap_i64(j) == 2 {
		goto t
	}
	V = j
u:
	n = base.I32_wrap_i64(V)
	w = n & -129
	if w != 67 {
		goto i
	}
	if n != 1 {
		goto i
	}
	if base.F64_eq(h, float64(0)) != 0 {
		goto v
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	if d != 0 {
		goto w
	}
	N = float64(1)
x:
	*(*float64)(unsafe.Add(a, uint32(l))) = N
q:
	m.G0 = c + 32
	ap = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(ap, float64(0)) != 0 {
		goto h
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	ai = m.G0
	e = ai - 32
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	W = int64(*(*uint32)(unsafe.Add(a, uint32(b)+8)))
	if W == 1 {
		goto y
	}
	O = float64(0)
z:
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	if W != 1 {
		goto A
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)))
	k = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aI
	A = Fn2638(m, e+16, e)
	a = m.M
	if A != 2 {
		f = A
		goto b
	}
	aj = base.B2i32(base.I32_wrap_i64(k) == 2)
	if base.I32_wrap_i64(k) == 2 {
		goto B
	}
	i = P
C:
	if base.I32_wrap_i64(k) == 2 {
		goto D
	}
	X = k
E:
	p = base.I32_wrap_i64(X)
	B = p & -129
	if B != 67 {
		goto j
	}
	if p != 1 {
		goto j
	}
	if base.F64_eq(i, float64(0)) != 0 {
		goto F
	}
	f = 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if f != 0 {
		goto G
	}
	Q = float64(1)
H:
	*(*float64)(unsafe.Add(a, uint32(l0))) = Q
A:
	m.G0 = e + 32
	goto d
m:
	s = base.I32_wrap_i64(R)
	t = base.I32_wrap_i64(S)
	if t&-129 != 67 {
		goto I
	}
	if s&-129 == 67 {
		goto J
	}
I:
	if t != s {
		goto c
	}
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(G) {
		goto e
	}
	goto c
J:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	Z = Fn2625(m, b+80, b+64)
	a = m.M
	if Z == 0 {
		goto c
	}
	goto e
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aw == 1 {
		u = l2
		goto K
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn1032(m, b+96, b+32)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto L
	}
	u = b + 96
K:
	ao = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	I = float64(1)
	if base.F64_eq(base.F64_div(float64(1), H), base.F64_div(I, ao)) != 0 {
		goto M
	}
	J = float64(0)
N:
	*(*float64)(unsafe.Add(a, uint32(l0))) = J
	goto d
n:
	if base.I32_wrap_i64(T) != 1 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(r) != 0 {
		goto g
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	Fn1032(m, b+96, b+48)
	a = m.M
	aa = m.ExcPending
	if aa == 0 {
		an = *(*float64)(unsafe.Add(a, uint32(b)+96))
		H = an
		goto f
	}
L:
	return
M:
	J = I
	goto N
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
o:
	K = float64(1)
	goto p
r:
	h = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(L))
	goto s
k:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+z)))
	d = base.B2i32(ah == af)
	goto a
i:
	o = 0
	if n != 1 {
		d = o
		goto a
	}
	if w != 67 {
		d = o
		goto a
	}
	if base.F64_ne(h, float64(0)) != 0 {
		d = o
		goto a
	}
	y = base.I32_trunc_sat_f64_u(h)
	if y != 0 {
		z = y
		goto k
	}
	d = 1
	goto a
t:
	V = 1
	goto u
v:
	x = base.I32_trunc_sat_f64_u(h)
	if x != 0 {
		z = x
		goto k
	}
	d = 1
	goto a
w:
	N = float64(0)
	goto x
y:
	O = float64(1)
	goto z
B:
	i = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(P))
	goto C
l:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*int32)(unsafe.Add(a, uint32(al+E)))
	f = base.B2i32(am == ak)
	goto b
j:
	q = 0
	if p != 1 {
		f = q
		goto b
	}
	if B != 67 {
		f = q
		goto b
	}
	if base.F64_ne(i, float64(0)) != 0 {
		f = q
		goto b
	}
	D = base.I32_trunc_sat_f64_u(i)
	if D != 0 {
		E = D
		goto l
	}
	f = 1
	goto b
D:
	X = 1
	goto E
F:
	C = base.I32_trunc_sat_f64_u(i)
	if C != 0 {
		E = C
		goto l
	}
	f = 1
	goto b
G:
	Q = float64(0)
	goto H
}
func Fn1124(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var L, b, u, p, v, w, N, x, h, O, i, j, y, e, z, A int32
	var f, q, P, r, s, Q, B, t, C, g, R, S, T, D, E, U int32
	var F, G, V int32
	var W, k, X, l, c, H, Y, n, o float64
	var Z, aa, ab, I, J, ac, ad, ae, af, d, K, ag, ah int64
	L = m.G0
	b = L - 128
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = u + base.I32_trunc_sat_f64_u(W)
	v = *(*int32)(unsafe.Add(a, uint32(p)))
	if v != -1 {
		t = v
		goto j
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	w = b + 64
	k = float64(0)
	N = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(w)))
	h = x + base.I32_trunc_sat_f64_u(X)
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(x+(O-i)+-4)))
	if j < N {
		c = k
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if -1 < y {
		s = y
		goto e
	}
	ab = *(*int64)(unsafe.Add(a, uint32(w)+8))
	e = base.I32_wrap_i64(ab)
	if 83 <= e {
		goto k
	}
	f = 1
c:
	q = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < q {
		goto l
	}
	if j < i {
		c = k
		goto a
	}
	l = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(f)))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_s(l)
m:
	if r < 0 {
		c = k
		goto a
	}
	s = r
e:
	c = base.F64_convert_i32_u(s)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(c)
n:
	t = B
j:
	H = float64(0)
	if t < 1 {
		o = H
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C|128 != 195 {
		goto o
	}
	g = 0
p:
	if C != 195 {
		goto q
	}
	I = 1
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if R <= g {
		n = math.Float64frombits(uint64(0x7ff8000000000000))
		d = I
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p+4+g))))
	n = base.F64_convert_i32_u(S)
	d = I
h:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	D = Fn2638(m, b+16, b)
	a = m.M
	if D != 2 {
		F = D
		goto i
	}
	if base.I32_wrap_i64(d) == 2 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if d&4294967167 != 67 {
		goto b
	}
	E = base.I32_trunc_sat_f64_u(n)
	if E != 0 {
		goto r
	}
	o = float64(1)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 128
	return
k:
	if !(85 <= uint32(e)) {
		f = 2
		goto c
	}
	if !(87 <= uint32(e)) {
		f = 4
		goto c
	}
	if e == 90 {
		goto s
	}
	z = 8
t:
	if e == 89 {
		goto u
	}
	A = z
v:
	f = A
	goto c
s:
	z = 4
	goto t
u:
	A = 2
	goto v
f:
	P = Fn2521(m, l)
	a = m.M
	r = P
	goto m
l:
	if q*f+i <= j {
		s = q
		goto e
	}
	c = k
	goto a
g:
	Q = Fn2521(m, c)
	a = m.M
	B = Q
	goto n
o:
	Fn2532(m, 42, 31920)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto w
	}
	base.Wasm_trap_unreachable()
	for {
	}
x:
	o = H
	goto d
q:
	J = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = base.F64_convert_i32_u(g)
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn1094(m, b+112, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		af = *(*int64)(unsafe.Add(a, uint32(b)+120))
		Y = *(*float64)(unsafe.Add(a, uint32(b)+112))
		n = Y
		d = af
		goto h
	}
w:
	return
b:
	G = g + 1
	if t != G {
		g = G
		goto p
	}
	goto x
i:
	if F == 0 {
		goto b
	}
	o = float64(1)
	goto d
r:
	U = *(*int32)(unsafe.Add(a, uint32(u+E)))
	F = base.B2i32(U == 0)
	goto i
}
func Fn1149(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, d, o, i int32
	var B, C, D, E, p int64
	var j, b, q, r, s, t, k, h, e, l, c, u, v, w, x, n float64
	var g, y, z, f float64
	A = m.G0
	d = A - 48
	m.G0 = d
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = C
	o = d + 32
	j = *(*float64)(unsafe.Add(a, uint32(d+16)))
	b = base.F64_add(base.F64_floor(base.F64_div(j, float64(3.1556952e+10))), float64(1970))
	q = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(b, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(b, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(b, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(b, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(q, j) == 0 {
		goto g
	}
	h = base.F64_add(b, float64(-1))
b:
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_sub(base.F64_floor(base.F64_div(j, float64(8.64e+07))), base.F64_add(base.F64_floor(base.F64_div(base.F64_add(h, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(h, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(h, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(h, float64(-1901)), float64(100))))))
	e = *(*float64)(unsafe.Add(a, uint32(d)+32))
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = E
	i = d + 32
	p = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(i))) = p
	l = *(*float64)(unsafe.Add(a, uint32(d)))
	c = base.F64_add(base.F64_floor(base.F64_div(l, float64(3.1556952e+10))), float64(1970))
	u = base.F64_mul(base.F64_add(base.F64_floor(base.F64_div(base.F64_add(c, float64(-1601)), float64(400))), base.F64_sub(base.F64_add(base.F64_mul(base.F64_add(c, float64(-1970)), float64(365)), base.F64_floor(base.F64_mul(base.F64_add(c, float64(-1969)), float64(0.25)))), base.F64_floor(base.F64_div(base.F64_add(c, float64(-1901)), float64(100))))), float64(8.64e+07))
	if base.F64_gt(u, l) == 0 {
		goto h
	}
	g = base.F64_add(c, float64(-1))
c:
	y = float64(400)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, y)), y)), float64(0)) != 0 {
		goto i
	}
	z = float64(100)
	if base.F64_eq(base.F64_sub(g, base.F64_mul(base.F64_floor(base.F64_div(g, z)), z)), float64(0)) != 0 {
		goto d
	}
	if base.F64_ne(base.F64_add(g, base.F64_mul(base.F64_floor(base.F64_mul(g, float64(0.25))), float64(-4))), float64(0)) != 0 {
		goto d
	}
i:
	*(*int64)(unsafe.Add(a, uint32(i))) = 4607182418800017408
d:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	if base.F64_lt(e, float64(31)) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
a:
	m.G0 = d + 48
	return
g:
	r = float64(366)
	s = float64(400)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, s)), s)), float64(0)) != 0 {
		k = r
		goto e
	}
	t = float64(100)
	if base.F64_eq(base.F64_sub(b, base.F64_mul(base.F64_floor(base.F64_div(b, t)), t)), float64(0)) != 0 {
		goto k
	}
	if base.F64_eq(base.F64_add(b, base.F64_mul(base.F64_floor(base.F64_mul(b, float64(0.25))), float64(-4))), float64(0)) != 0 {
		k = r
		goto e
	}
k:
	k = float64(365)
e:
	if base.F64_le(base.F64_add(base.F64_mul(k, float64(8.64e+07)), q), j) == 0 {
		h = b
		goto b
	}
	h = base.F64_add(b, float64(1))
	goto b
h:
	v = float64(366)
	w = float64(400)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, w)), w)), float64(0)) != 0 {
		n = v
		goto f
	}
	x = float64(100)
	if base.F64_eq(base.F64_sub(c, base.F64_mul(base.F64_floor(base.F64_div(c, x)), x)), float64(0)) != 0 {
		goto l
	}
	if base.F64_eq(base.F64_add(c, base.F64_mul(base.F64_floor(base.F64_mul(c, float64(0.25))), float64(-4))), float64(0)) != 0 {
		n = v
		goto f
	}
l:
	n = float64(365)
f:
	if base.F64_le(base.F64_add(base.F64_mul(n, float64(8.64e+07)), u), l) == 0 {
		g = c
		goto c
	}
	g = base.F64_add(c, float64(1))
	goto c
j:
	f = *(*float64)(unsafe.Add(a, uint32(d)+32))
	if base.F64_lt(e, base.F64_add(f, float64(59))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(90))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4611686018427387904
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(120))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4613937818241073152
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(151))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4616189618054758400
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(181))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4617315517961601024
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(212))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4618441417868443648
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(243))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4619567317775286272
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(273))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4620693217682128896
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(304))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621256167635550208
		goto a
	}
	if base.F64_lt(e, base.F64_add(f, float64(334))) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4621819117588971520
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4622382067542392832
	goto a
}
func Fn1150(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var af, b, D, ag, ah, E, ai, v, l, F, d, G, H, I, e, w int32
	var J, n, x, K, f, g, y, o, h, L, aj, N, O, z, p, ak int32
	var al, am, an, q, P, Q, R, S, T, U, r, V, ao, s, t, j int32
	var W, X, k, A, Y, Z, B, aa, ab, ac, C int32
	var ad, ap, aq, ar, as, at, au, av, aw int64
	var ax, ay, u, i, c, az, ae float64
	af = m.G0
	b = af - 64
	m.G0 = b
	ad = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D == 195 {
		goto l
	}
	if D != 67 {
		goto m
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	Fn1145(m, b+48, b+16)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto e
	}
n:
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = U + base.I32_trunc_sat_f64_u(ay)
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	if V != -1 {
		C = V
		goto f
	}
	u = float64(0)
	ao = *(*int32)(unsafe.Add(a, uint32(r)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+8))
	t = *(*int32)(unsafe.Add(a, uint32(U+(ao-s)+-4)))
	if t < 0 {
		c = u
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 83 <= j {
		goto o
	}
	k = 1
b:
	A = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if -1 < A {
		goto p
	}
	if t < s {
		c = u
		goto a
	}
	i = base.F64_floor(base.F64_div(base.F64_convert_i32_s(t-s), base.F64_convert_i32_u(k)))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto g
	}
	B = base.I32_trunc_sat_f64_s(i)
q:
	if B < 0 {
		c = u
		goto a
	}
	aa = B
r:
	c = base.F64_convert_i32_u(aa)
a:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(c)
f:
	if C != 0 {
		goto s
	}
	ae = float64(0)
t:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = ae
	m.G0 = b + 64
	return
l:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	E = b + 48
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	ax = *(*float64)(unsafe.Add(a, uint32(b+32)))
	l = base.I32_trunc_sat_f64_u(ax)
	F = v + l
	d = *(*int32)(unsafe.Add(a, uint32(F)))
	if d < 1 {
		f = d
		g = ai
		goto c
	}
	G = 2147483647
	if uint32(l) < uint32(G) {
		goto u
	}
	H = G
v:
	I = H + v
	e = 0
w:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(I+4+e))))
	if uint32(w+-9) < 5 {
		goto d
	}
	if w == 32 {
		goto d
	}
	if w == 160 {
		goto d
	}
	if e < d {
		goto x
	}
	f = d
	g = e
c:
	if g != 0 {
		y = f
		o = g
		goto i
	}
	if f == d {
		T = l
		goto y
	}
	y = f
	o = g
i:
	h = y - o
	L = h + 6
	if uint32(L) < 8193 {
		goto z
	}
	aj = Fn2534(m, L, 195)
	a = m.M
	q = aj
j:
	P = v + q
	if h == 0 {
		goto A
	}
	Q = 4
	base.MemoryCopy(m, P+Q, F+o+Q, h)
A:
	R = 0
	if R < h {
		goto B
	}
	S = R
C:
	*(*int32)(unsafe.Add(a, uint32(P))) = S
	T = q
y:
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(E))) = base.F64_convert_i32_u(T)
	goto n
m:
	Fn2532(m, 42, 80)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto e
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return
u:
	H = l
	goto v
x:
	n = d
D:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(I+3+n))))
	if uint32(x+-9) < 5 {
		goto k
	}
	if x == 160 {
		goto k
	}
	if x != 32 {
		f = n
		g = e
		goto c
	}
k:
	K = n + -1
	if e < K {
		n = K
		goto D
	}
	f = e
	g = e
	goto c
E:
	y = d
	o = d
	goto i
d:
	J = e + 1
	if d != J {
		e = J
		goto w
	}
	goto E
z:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[86]))))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[8]))))
	z = N * 12
	p = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	ak = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if !(uint32(ak) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = p + O
		al = *(*int32)(unsafe.Add(a, _consts[11]))
		am = 195
		*(*uint8)(unsafe.Add(a, uint32(al+int32(uint32(p)>>4)))) = uint8(am)
		q = p
		goto j
	}
	an = Fn2534(m, O, 195)
	a = m.M
	q = an
	goto j
B:
	S = h
	goto C
o:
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
	W = 8
G:
	if j == 89 {
		goto H
	}
	X = W
I:
	k = X
	goto b
F:
	W = 4
	goto G
H:
	X = 2
	goto I
g:
	if base.F64_lt(i, float64(0)) != 0 {
		goto J
	}
	Y = 2147483647
K:
	if base.F64_ne(i, i) != 0 {
		goto L
	}
	Z = Y
M:
	B = Z
	goto q
p:
	if A*k+s <= t {
		aa = A
		goto r
	}
	c = u
	goto a
J:
	Y = -2147483648
	goto K
L:
	Z = 0
	goto M
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto N
	}
	ab = 2147483647
O:
	if base.F64_ne(c, c) != 0 {
		goto P
	}
	ac = ab
Q:
	C = ac
	goto f
N:
	ab = -2147483648
	goto O
P:
	ac = 0
	goto Q
s:
	av = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	az = Fn2632(m, b, 1)
	a = m.M
	ae = az
	goto t
}
func Fn1165(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var D, c, E, d, F, G, h, o, H, p, f, I, J, q, K, r int32
	var L, i, s, j, t, u, v, N, w, x, g, k, O, l, P, Q int32
	var R, S, T, y, z, b int32
	var A, U, n, B, C float64
	var e int64
	D = m.G0
	c = D - 16
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, _consts[102]))
	if E != 0 {
		C = float64(0)
		goto d
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(A))+12))
	b = G
a:
	if b != 0 {
		goto f
	}
	B = float64(1)
g:
	C = B
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = c + 16
	return
e:
	h = 0
	o = *(*int32)(unsafe.Add(a, _consts[103]))
	if o == h {
		b = h
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&28)+uint32(_consts[104])))
	if int32(uint32(H)>>(uint(d)%32))&1 == 0 {
		b = h
		goto a
	}
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*int32)(unsafe.Add(a, uint32(f+o)))
	if I == p {
		b = p
		goto a
	}
	J = 0
	q = *(*int32)(unsafe.Add(a, _consts[105]))
	if q != 0 {
		r = q
		goto h
	}
	Fn1253(m, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, _consts[105]))
	r = K
h:
	L = *(*int32)(unsafe.Add(a, _consts[106]))
	i = base.I32_trunc_sat_f64_u(A)
	s = 2147483647
	if uint32(i) < uint32(s) {
		goto i
	}
	j = s
j:
	t = (int32(uint32(j)>>16) ^ j) * 2146121005
	u = (L + -1) & (int32(uint32(t)>>15) ^ d ^ t)
	v = *(*int32)(unsafe.Add(a, uint32(f+r+u<<2)))
	if v == 0 {
		b = J
		goto a
	}
	N = *(*int32)(unsafe.Add(a, _consts[103]))
	w = v
	x = u
	g = N
k:
	k = f + g + w<<4
	e = *(*int64)(unsafe.Add(a, uint32(k+-8)))
	if 18444492273895866367 < uint64(e) {
		goto l
	}
	n = base.F64_reinterpret_i64(e)
	l = g
b:
	if base.I32_trunc_sat_f64_u(n) != i {
		goto c
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(k+4))))
	if d != P {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	b = Q
	goto a
i:
	j = i
	goto j
m:
	b = R
	goto a
l:
	if e&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		O = *(*int32)(unsafe.Add(a, _consts[103]))
		U = *(*float64)(unsafe.Add(a, uint32(c)))
		n = U
		l = O
		goto b
	}
	n = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	l = g
	goto b
c:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[105]))
	T = *(*int32)(unsafe.Add(a, _consts[106]))
	y = (T + -1) & (x + 1)
	z = *(*int32)(unsafe.Add(a, uint32(f+S+y<<2)))
	if z != 0 {
		w = z
		x = y
		g = l
		goto k
	}
	goto m
f:
	B = float64(0)
	goto g
}
func Fn1192(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, i, j, d, k, B, l, C, D, E, n, o, F, G, p int32
	var e, f, c, q, H, I, r, J, s, K, t, u, v, L, N, w int32
	var x, g, y, z, O, h, P, Q, R, S, T int32
	var U float64
	var V, W, X, Y, Z, aa, ab, ac, ad int64
	_, _, _, _, _ = E, G, H, Q, S
	A = m.G0
	b = A - 96
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		v = j
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&-129 == 67 {
		goto d
	}
	if d < 6 {
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = 0
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(U) == k) == k {
		goto h
	}
d:
	Fn2532(m, 42, 37920)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 96
	return
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = T + -1
	goto b
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[107])) = R + -1
	goto b
a:
	N = int32(m.ExcTag)
	ad = int64(m.ExcVals[0])
	m.ExcPending = 0
	if N == 0 {
		goto l
	}
	m.ExcPending = 1
m:
	return
c:
	if v != 0 {
		goto k
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	Fn1164(m, b+80, b+24, b+8)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto j
h:
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if l < 6 {
		goto n
	}
	if l&-129 != 67 {
		goto o
	}
n:
	Fn2532(m, 42, 37952)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
o:
	if d != 33 {
		goto p
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Fn1181(m, l0, b+56, b+40)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
p:
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[107]))
	o = n + 1
	*(*int32)(unsafe.Add(a, _consts[107])) = o
	F = *(*int32)(unsafe.Add(a, _consts[108]))
	if n < F {
		s = o
		goto e
	}
	G = 0
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	e = *(*int32)(unsafe.Add(a, _consts[108]))
	if p <= e {
		q = e
		goto q
	}
	f = e
r:
	if f != 0 {
		goto s
	}
	c = 8
t:
	if c < p {
		f = c
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[108])) = c
	q = c
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[109]))
	r = Fn931(m, I, q*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[109])) = r
	if r != 0 {
		goto u
	}
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	K = *(*int32)(unsafe.Add(a, _consts[109]))
	t = K + s*164 + -164
	u = b + 76
	if u == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	v = 0
	goto c
u:
	J = *(*int32)(unsafe.Add(a, _consts[107]))
	s = J
	goto e
s:
	c = f << 1
	goto t
v:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	w = int32(ad)
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	g = *(*int32)(unsafe.Add(a, uint32(w)))
	y = b + 76
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z == 0 {
		goto f
	}
	if y == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if O == y {
		goto w
	}
	h = 0
x:
	if h != 0 {
		goto y
	}
	Fn21(m, g, x)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto m
	}
	base.Wasm_trap_unreachable()
	for {
	}
y:
	i = h
	j = x
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
w:
	h = z
	goto x
}
func Fn1201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, k, l, n, o, p, q, r, s, t, u, v, w, x, y, c int64
	var z, A, B, C int64
	var D, b, e, h, i, E, F, G, H, I, J, K, f, L int32
	var N, O, P, d, j float64
	g = 0
	D = m.G0
	b = D - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto b
	}
	if e < 6 {
		goto b
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = base.I32_trunc_sat_f64_u(N)
	i = 0
	if base.B2i32(e == 7)&base.B2i32(h == i) == i {
		goto e
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
c:
	m.G0 = b + 160
	return
e:
	if e != 72 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(E+h)+12))
	if F != 0 {
		goto g
	}
	Fn1443(m, b+128, 72)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	n = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	Fn1152(m, b+144, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
h:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	O = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = t
	d = O
i:
	if base.I32_wrap_i64(c) != 0 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(d) == 0 {
		goto k
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	if 1 < uint64(c+-1) {
		goto l
	}
	j = float64(0)
	f = base.F64_gt(d, j) | base.F64_lt(d, j)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(f)
	goto c
f:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = v
	w = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	x = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	Fn1152(m, b+128, b+112, b+96)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	c = y
	d = P
	goto i
g:
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	r = *(*int64)(unsafe.Add(a, _consts[110]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	s = *(*int64)(unsafe.Add(a, _consts[111]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn1152(m, b+144, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		goto h
	}
a:
	return
k:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	Fn1196(m, l0, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
l:
	if base.B2i32(c == 0) != 0 {
		f = 0
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	K = Fn2518(m, b+16)
	a = m.M
	f = K
	goto d
}
func Fn1210(m *base.Module, l0 int32, l1 int32) int32 {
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
	ad = *(*float64)(unsafe.Add(a, _consts[112]))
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
	ae = *(*float64)(unsafe.Add(a, _consts[112]))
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
	*(*int32)(unsafe.Add(a, _consts[113])) = q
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
func Fn1226(m *base.Module, l0 int32) int32 {
	a := m.M
	var bo, bp, f, c, x, y, W, X, Y, Z, aa, ab, bq, ac, br, ad int32
	var bs, ae, af, ag, z, bt, ah, A, B, bu, bv, bw, C, ai, bx, by int32
	var aj, D, bz, ak, d, bA, al, q, E, g, bB, bC, bD, bE, bF, bG int32
	var bH, k, am, F, bI, bJ, an, ao, bK, bL, bM, ap, aq, ar, bN, bO int32
	var as, at, au, bP, bQ, bR, av, G, bS, aw, e, bT, ax, r, H, h int32
	var bU, bV, bW, bX, bY, bZ, b0, l, ay, I, b1, b2, az, aA, b3, b4 int32
	var b5, aB, aC, aD, aE, b6, b7, J, aF, b8, b, aG, b9, aH, ca, K int32
	var aI, cb, L, N, aJ, i, O, aK, cc, aL, n, aM, aN, aO, aP, aQ int32
	var aR, aS, cd, aT, aU, P, aV, aW, aX, aY, aZ, Q, ce, s, t, a0 int32
	var u, j, a1, R, S, a2, a3, a4, cf, a5, a6, a7, a8, a9, ba, bb int32
	var bc, v, bd, T, be, w int32
	var bf, U, cg, bg, o, bh, bi, bj, p, bk, ch, bl, V, ci, cj, ck float64
	var cl, bm, bn int64
	_, _, _, _, _, _, _, _, _, _, _ = bo, bx, bK, bL, bN, bQ, b3, b4, b6, cb, ce
	bo = 0
	bp = m.G0
	f = bp - 16
	m.G0 = f
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	bf = *(*float64)(unsafe.Add(a, _consts[84]))
	x = c + base.I32_trunc_sat_f64_u(bf)
	y = *(*int32)(unsafe.Add(a, uint32(x+l0*24)+12))
	if y == -1 {
		goto l
	}
	W = y
m:
	X = -1
	Y = x + W*24
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if Z == X {
		w = X
		goto a
	}
	aa = -1
	ab = x + Z*24
	bq = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if bq != aa {
		w = aa
		goto a
	}
	ac = -1
	br = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if 1 < uint32((br+ac)&255) {
		w = ac
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if ad != -1 {
		W = ad
		goto m
	}
	bs = *(*int32)(unsafe.Add(a, _consts[113]))
	U = bf
	ae = y
n:
	af = 24
	ag = c + ae*af
	z = base.I32_trunc_sat_f64_u(U)
	bt = *(*int32)(unsafe.Add(a, uint32(ag+z)+12))
	ah = c + bt*af
	A = ah + z
	B = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bu == 1 {
		goto o
	}
	bv = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if bv < 1 {
		V = U
		J = z
		goto d
	}
	bw = 0
	cg = *(*float64)(unsafe.Add(a, _consts[112]))
	C = c + B<<3
	ai = bw
	bg = cg
p:
	cl = *(*int64)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(bg))))
	bx = 0
	by = *(*int32)(unsafe.Add(a, _consts[113]))
	aj = (by + 1) << 3
	D = *(*int32)(unsafe.Add(a, _consts[114]))
	if aj <= D {
		goto q
	}
	if D != 0 {
		goto r
	}
	o = float64(4096)
s:
	if base.F64_gt(o, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(o, float64(2.147483648e+09)) == 0 {
		goto e
	}
	ak = base.I32_trunc_sat_f64_s(o)
t:
	d = ak
u:
	if d < aj {
		d = d << 1
		goto u
	}
	if uint32(d) < 8193 {
		goto v
	}
	bA = Fn2534(m, d, 0)
	a = m.M
	k = bA
b:
	am = 2147483647
	if uint32(k) < uint32(am) {
		goto w
	}
	F = am
x:
	bh = *(*float64)(unsafe.Add(a, _consts[112]))
	if base.F64_eq(bh, float64(0)) != 0 {
		goto f
	}
	bI = 0
	bJ = *(*int32)(unsafe.Add(a, _consts[113]))
	an = bJ << 3
	if an == bI {
		goto f
	}
	ao = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, ao+F, ao+base.I32_trunc_sat_f64_u(bh), an)
f:
	*(*int64)(unsafe.Add(a, _consts[115])) = 195
	bK = 0
	*(*float64)(unsafe.Add(a, _consts[112])) = base.F64_convert_i32_u(F)
	*(*int32)(unsafe.Add(a, _consts[114])) = d
q:
	bm = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bm
	*(*int64)(unsafe.Add(a, uint32(f))) = bm
	bL = 0
	bM = *(*int32)(unsafe.Add(a, _consts[113]))
	bi = *(*float64)(unsafe.Add(a, _consts[112]))
	ap = bM<<3 + base.I32_trunc_sat_f64_u(bi)
	aq = 2147483647
	if uint32(ap) < uint32(aq) {
		goto y
	}
	ar = aq
z:
	*(*int64)(unsafe.Add(a, uint32(c+ar))) = cl
	bN = 0
	bO = *(*int32)(unsafe.Add(a, _consts[113]))
	as = 1
	*(*int32)(unsafe.Add(a, _consts[113])) = bO + as
	at = ai + as
	bj = *(*float64)(unsafe.Add(a, _consts[84]))
	au = base.I32_trunc_sat_f64_u(bj)
	bP = *(*int32)(unsafe.Add(a, uint32(ah+au)+8))
	if at < bP {
		C = C + 8
		ai = at
		bg = bi
		goto p
	}
	V = bj
	J = au
d:
	aF = *(*int32)(unsafe.Add(a, uint32(ag+J)+16))
	if aF != -1 {
		U = V
		ae = aF
		goto n
	}
	b = bs
A:
	aG = 2
	b9 = 0
	aH = Fn1049(m, aG, b9)
	a = m.M
	ca = *(*int32)(unsafe.Add(a, _consts[113]))
	K = ca - b
	aI = K + b
	if K < aG {
		goto B
	}
	cb = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	ci = *(*float64)(unsafe.Add(a, _consts[112]))
	N = base.I32_trunc_sat_f64_u(ci)
	aJ = L + N
	i = b + 1
C:
	O = i << 3
	aK = aJ + O
	cc = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if i <= b {
		P = O
		goto g
	}
	n = O
	aM = i + -1
D:
	aN = aJ + n
	aO = *(*int32)(unsafe.Add(a, uint32(aN+-8)))
	if aO <= aL {
		P = n
		goto g
	}
	aP = N + n
	aQ = 2147483647
	if uint32(aP) < uint32(aQ) {
		goto E
	}
	aR = aQ
F:
	aS = L + aR
	cd = *(*int32)(unsafe.Add(a, uint32(aN+-4)))
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = cd
	*(*int32)(unsafe.Add(a, uint32(aS))) = aO
	aT = n + -8
	aU = aM + -1
	if b <= aU {
		n = aT
		aM = aU
		goto D
	}
	P = aT
g:
	aV = P + N
	aW = 2147483647
	if uint32(aV) < uint32(aW) {
		goto G
	}
	aX = aW
H:
	aY = L + aX
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(aY))) = aL
	aZ = i + 1
	if aZ < i {
		goto I
	}
	Q = aZ
J:
	if Q < aI {
		i = Q
		goto C
	}
B:
	if K < 1 {
		T = b
		goto K
	}
	ce = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	cj = *(*float64)(unsafe.Add(a, _consts[112]))
	t = base.I32_trunc_sat_f64_u(cj)
	a0 = s + t
	u = s + (t + b<<3)
	j = b
	a1 = b
L:
	R = j << 3
	S = *(*int32)(unsafe.Add(a, uint32(u+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(u)))
	if j <= b {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a0+R+-4)))
	if a3+1 < a2 {
		goto h
	}
	if S <= a3 {
		v = j
		goto i
	}
	a4 = R + -8
	cf = *(*int32)(unsafe.Add(a, uint32(a0+a4)))
	a5 = a4 + t
	a6 = 2147483647
	if uint32(a5) < uint32(a6) {
		goto M
	}
	a7 = a6
N:
	a8 = s + a7
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(a8))) = cf
	v = j
i:
	bd = a1 + 1
	if bd < aI {
		u = u + 8
		j = v
		a1 = bd
		goto L
	}
	T = v
K:
	*(*int32)(unsafe.Add(a, _consts[113])) = T
	ck = *(*float64)(unsafe.Add(a, _consts[84]))
	be = c + aH*24 + base.I32_trunc_sat_f64_u(ck)
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = T - b
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = b
	w = aH
a:
	m.G0 = f + 16
	return w
l:
	b8 = *(*int32)(unsafe.Add(a, _consts[113]))
	b = b8
	goto A
o:
	bQ = 0
	bR = *(*int32)(unsafe.Add(a, _consts[113]))
	av = (bR + 1) << 3
	G = *(*int32)(unsafe.Add(a, _consts[114]))
	if av <= G {
		goto O
	}
	if G != 0 {
		goto P
	}
	p = float64(4096)
Q:
	if base.F64_gt(p, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(p, float64(2.147483648e+09)) == 0 {
		goto j
	}
	aw = base.I32_trunc_sat_f64_s(p)
R:
	e = aw
S:
	if e < av {
		e = e << 1
		goto S
	}
	if uint32(e) < 8193 {
		goto T
	}
	bT = Fn2534(m, e, 0)
	a = m.M
	l = bT
c:
	ay = 2147483647
	if uint32(l) < uint32(ay) {
		goto U
	}
	I = ay
V:
	bk = *(*float64)(unsafe.Add(a, _consts[112]))
	if base.F64_eq(bk, float64(0)) != 0 {
		goto k
	}
	b1 = 0
	b2 = *(*int32)(unsafe.Add(a, _consts[113]))
	az = b2 << 3
	if az == b1 {
		goto k
	}
	aA = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryCopy(m, aA+I, aA+base.I32_trunc_sat_f64_u(bk), az)
k:
	*(*int64)(unsafe.Add(a, _consts[115])) = 195
	b3 = 0
	*(*float64)(unsafe.Add(a, _consts[112])) = base.F64_convert_i32_u(I)
	*(*int32)(unsafe.Add(a, _consts[114])) = e
O:
	bn = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = bn
	*(*int64)(unsafe.Add(a, uint32(f))) = bn
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[113]))
	ch = *(*float64)(unsafe.Add(a, _consts[112]))
	aB = b5<<3 + base.I32_trunc_sat_f64_u(ch)
	aC = 2147483647
	if uint32(aB) < uint32(aC) {
		goto W
	}
	aD = aC
X:
	aE = c + aD
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(aE))) = B
	b6 = 0
	b7 = *(*int32)(unsafe.Add(a, _consts[113]))
	*(*int32)(unsafe.Add(a, _consts[113])) = b7 + 1
	bl = *(*float64)(unsafe.Add(a, _consts[84]))
	V = bl
	J = base.I32_trunc_sat_f64_u(bl)
	goto d
e:
	bz = Fn2521(m, o)
	a = m.M
	ak = bz
	goto t
r:
	o = base.F64_convert_i32_s(D)
	goto s
v:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d+7)>>3))+uint32(_consts[86]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(al<<1)+uint32(_consts[8]))))
	E = al * 12
	g = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9])))
	bB = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[10])))
	if uint32(bB) <= uint32(g) {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[9]))) = g + q
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[11]))
	bE = 254
	*(*uint8)(unsafe.Add(a, uint32(bD+int32(uint32(g)>>4)))) = uint8(bE)
	if q == bC {
		k = g
		goto b
	}
	bF = 0
	bG = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bG+g, bF, q)
	k = g
	goto b
Y:
	bH = Fn2534(m, q, 0)
	a = m.M
	k = bH
	goto b
w:
	F = k
	goto x
y:
	ar = ap
	goto z
j:
	bS = Fn2521(m, p)
	a = m.M
	aw = bS
	goto R
P:
	p = base.F64_convert_i32_s(G)
	goto Q
T:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+7)>>3))+uint32(_consts[86]))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(ax<<1)+uint32(_consts[8]))))
	H = ax * 12
	h = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9])))
	bU = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[10])))
	if uint32(bU) <= uint32(h) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[9]))) = h + r
	bV = 0
	bW = *(*int32)(unsafe.Add(a, _consts[11]))
	bX = 254
	*(*uint8)(unsafe.Add(a, uint32(bW+int32(uint32(h)>>4)))) = uint8(bX)
	if r == bV {
		l = h
		goto c
	}
	bY = 0
	bZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bZ+h, bY, r)
	l = h
	goto c
Z:
	b0 = Fn2534(m, r, 0)
	a = m.M
	l = b0
	goto c
U:
	I = l
	goto V
W:
	aD = aB
	goto X
E:
	aR = aP
	goto F
G:
	aX = aV
	goto H
I:
	Q = 2147483647
	goto J
h:
	a9 = R + t
	ba = 2147483647
	if uint32(a9) < uint32(ba) {
		goto aa
	}
	bb = ba
ab:
	bc = s + bb
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(bc))) = a2
	v = j + 1
	goto i
M:
	a7 = a5
	goto N
aa:
	bb = a9
	goto ab
}
func Fn1239(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, F, b, c, f, G, n, H, I, o, J, g, p, q, r, s int32
	var t, K, u, L, N, O, P, Q, R, S, T, U, V, v, w, x int32
	var d, h, i, j, y, W, z, X, Y, A, Z, k, B, l, e int32
	var aa, ab, ac, ad, ae, af, ag float64
	var C, D int64
	_, _, _, _, _ = E, G, I, N, W
	E = 0
	F = m.G0
	b = F - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[116]))
	f = *(*int32)(unsafe.Add(a, _consts[117]))
	if f <= c {
		e = l0
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, _consts[118]))
	if base.F64_eq(aa, float64(0)) != 0 {
		goto f
	}
	G = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, _consts[119]))
	H = int32(*(*uint16)(unsafe.Add(a, uint32(n+base.I32_trunc_sat_f64_u(ab)+c<<1)+4)))
	g = n
	p = H
g:
	q = p & 65535
	switch q + -42 {
	case 0:
		goto h
	case 1:
		goto i
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20:
		e = l0
		goto a
	case 21:
		goto j
	default:
	}
	if q != 123 {
		e = l0
		goto a
	}
	Fn1240(m, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+32))
	if base.F64_eq(ad, float64(0)) != 0 {
		goto k
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[117]))
	P = *(*int32)(unsafe.Add(a, _consts[116]))
	Q = *(*int32)(unsafe.Add(a, _consts[120]))
	R = *(*int32)(unsafe.Add(a, _consts[121]))
	d = P
	h = O
	i = R
	j = Q
c:
	y = 1
	if h <= d {
		k = y
		goto d
	}
	W = 0
	ae = *(*float64)(unsafe.Add(a, _consts[119]))
	z = g + base.I32_trunc_sat_f64_u(ae)
	af = *(*float64)(unsafe.Add(a, _consts[118]))
	if base.F64_eq(af, float64(0)) != 0 {
		goto l
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z+d<<1)+4)))
	A = X
m:
	if A != 63 {
		k = y
		goto d
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = d + 1
	k = Z
d:
	B = Fn1049(m, 10, k)
	a = m.M
	ag = *(*float64)(unsafe.Add(a, _consts[84]))
	l = g + B*24 + base.I32_trunc_sat_f64_u(ag)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = i
	e = B
a:
	m.G0 = b + 48
	return e
f:
	I = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, _consts[119]))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(o+base.I32_trunc_sat_f64_u(ac)+c)+4)))
	g = o
	p = J
	goto g
e:
	d = w
	h = f
	i = x
	j = -1
	goto c
h:
	V = 0
	v = c + 1
	*(*int32)(unsafe.Add(a, _consts[116])) = v
	w = v
	x = V
	goto e
j:
	t = 1
	K = 0
	u = c + t
	*(*int32)(unsafe.Add(a, _consts[116])) = u
	d = u
	h = f
	i = K
	j = t
	goto c
i:
	r = 1
	s = c + r
	*(*int32)(unsafe.Add(a, _consts[116])) = s
	w = s
	x = r
	goto e
b:
	return 0
k:
	S = 0
	T = int32(*(*uint8)(unsafe.Add(a, _consts[122])))
	if T&144 == S {
		e = l0
		goto a
	}
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = 4673740255675809792
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1205(m, l0, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(z+d)+4)))
	A = Y
	goto m
}
func Fn1248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, q, g, i, f, R, S, T, U, V, W, r, h, s, b, X int32
	var t, Y, j, u, v, Z, e, aa, w, ab, k, x, y, z, ac, A int32
	var B, ad, C, D, ae, af, ag, ah, ai, aj, l, ak, al, am, n, an int32
	var ao, E, ap, aq, ar int32
	var c, d float64
	var F, G, H, I, J, o, K, L, N, O, P, p, as, at, au int64
	Q = l2
	q = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[8]))))
	i = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	R = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if uint32(R) <= uint32(f) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))) = f + g
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	T = -2
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(f)>>4)))) = uint8(T)
	if g == 0 {
		r = f
		goto d
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, V+f, U, g)
	h = f
k:
	s = 2147483647
	if uint32(h) < uint32(s) {
		goto l
	}
	b = s
m:
	c = *(*float64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	G = F + -1
	if 3 < uint64(G) {
		goto b
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	H = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(H) {
		goto o
	}
	I = H
p:
	o = I
e:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Z + b
	*(*int64)(unsafe.Add(a, uint32(e))) = o
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = K + -1
	if 3 < uint64(L) {
		goto c
	}
	switch base.I32_wrap_i64(L) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto q
	}
	N = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(N) {
		goto r
	}
	O = N
s:
	p = O
f:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+33)) = uint8(z)
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	as = *(*int64)(unsafe.Add(a, _consts[123]))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = as
	if h == z {
		goto a
	}
	ac = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	if A == ac {
		goto a
	}
	B = int32(uint32(b) >> 4)
	if uint32(b) < uint32(A) {
		goto t
	}
	ad = *(*int32)(unsafe.Add(a, _consts[5]))
	C = int32(uint32(b) >> 5)
	D = ad + C&67108608 + C&224
	at = *(*int64)(unsafe.Add(a, uint32(D)))
	au = *(*int64)(unsafe.Add(a, uint32(D)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(B))%64))&(au^-1) == 0 {
		goto u
	}
t:
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(ae+int32(uint32(b)>>9)))) = uint8(af)
u:
	ag = *(*int32)(unsafe.Add(a, _consts[11]))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+B))))
	switch ah + -246 {
	case 0, 2:
		goto a
	default:
	}
	ai = 248
	aj = *(*int32)(unsafe.Add(a, _consts[99]))
	l = int32(uint32(b) >> 13)
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+l))))
	switch ak + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
	}
a:
	return b
d:
	h = r
	goto k
j:
	W = Fn2534(m, g, 0)
	a = m.M
	r = W
	goto d
l:
	b = h
	goto m
b:
	o = F<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto e
n:
	if base.F64_ge(c, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
x:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto g
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
y:
	o = base.I64_extend_i32_u(v) | -2212217395085312
	goto e
o:
	I = 9221120237041090560
	goto p
g:
	X = 0
	t = Fn2512(m, X, 4)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	j = t + Y
	J = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(J) < 4294967296 {
		goto z
	}
	u = 2
A:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	v = t
	goto y
z:
	u = 1
	goto A
c:
	p = K<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto f
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto B
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
B:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	y = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
C:
	p = base.I64_extend_i32_u(y) | -2212217395085312
	goto f
r:
	O = 9221120237041090560
	goto s
h:
	aa = 0
	w = Fn2512(m, aa, 4)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	k = w + ab
	P = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(k))) = base.F64_lt(d, float64(0))
	if uint64(P) < 4294967296 {
		goto D
	}
	x = 2
E:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = x
	y = w
	goto C
D:
	x = 1
	goto E
i:
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(ar+int32(uint32(b)>>4)))) = uint8(ai)
	goto a
w:
	if b&8191 != 0 {
		goto a
	}
	goto i
v:
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[101]))
	n = am + l*12
	an = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	if an&8 == al {
		E = l
		goto F
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	E = ao
F:
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	aq = base.I32_rem_u_s(b-E<<13, ap)
	if aq == 0 {
		goto i
	}
	goto a
	goto a
}
func Fn1253(m *base.Module, l0 int32) {
	a := m.M
	var ap, aq, L, h, b, ar, as, i, j, at, c, k, au, av, aw, u int32
	var ax, p, v, d, ay, az, aA, aB, aC, w, aD, aE, aF, aG, N, q int32
	var x, e, aH, aI, aJ, aK, aL, f, l, aM, aN, aO, y, aP, r, z int32
	var g, aQ, aR, aS, aT, aU, A, aV, aW, aX, aY, n, aZ, a0, a1, O int32
	var B, a2, P, Q, R, C, S, a3, a4, a5, a6, T, U, V, a7, D int32
	var a8, a9, W, E, ba, bb, X, Y, F, Z, G, aa, ab, s, ac, ad int64
	var ae, bc, bd, be, af, H, bf, bg, ag, ah, I, ai, J, aj, ak, t int64
	var al, am, an, bh, o, ao int64
	var bi, K float64
	_, _, _, _, _, _, _, _, _ = ap, av, aD, aG, aN, aV, aY, a0, a4
	ap = 0
	aq = m.G0
	L = 16
	h = aq - L
	m.G0 = h
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*int32)(unsafe.Add(a, _consts[103]))
	as = *(*int32)(unsafe.Add(a, uint32(b+ar)))
	i = L
g:
	if i*3 < as<<3+8 {
		i = i << 1
		goto g
	}
	j = i << 2
	if uint32(j) < 8193 {
		goto h
	}
	at = m.G0
	c = at - 32
	m.G0 = c
	k = j
d:
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	if au != 0 {
		goto i
	}
	Fn2536(m)
	a = m.M
	goto d
a:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[105])) = n
	if j == aZ {
		goto j
	}
	base.MemoryFill(m, b+n, int32(0), j)
j:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[106])) = i
	a1 = *(*int32)(unsafe.Add(a, _consts[103]))
	O = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	if O < 1 {
		goto k
	}
	B = 0
l:
	a2 = *(*int32)(unsafe.Add(a, _consts[103]))
	P = b + a2 + B<<4 + 8
	o = *(*int64)(unsafe.Add(a, uint32(P)))
	if 18444492273895866367 < uint64(o) {
		goto m
	}
	K = base.F64_reinterpret_i64(o)
e:
	Q = base.I32_trunc_sat_f64_u(K)
	R = 2147483647
	if uint32(Q) < uint32(R) {
		goto n
	}
	C = R
o:
	S = (int32(uint32(C)>>16) ^ C) * 2146121005
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[105]))
	a6 = *(*int32)(unsafe.Add(a, _consts[106]))
	T = int32(uint32(S)>>15) ^ a3 ^ S
p:
	U = T & (a6 + -1)
	V = b + a5 + U<<2
	a7 = *(*int32)(unsafe.Add(a, uint32(V)))
	if a7 != 0 {
		T = U + 1
		goto p
	}
	D = B + 1
	*(*int32)(unsafe.Add(a, uint32(V))) = D
	if D != O {
		B = D
		goto l
	}
k:
	ao = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
	m.G0 = h + 16
	return
h:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>3))+uint32(_consts[86]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[8]))))
	x = N * 12
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aH) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = e + q
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[11]))
	aK = 254
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(e)>>4)))) = uint8(aK)
	if q == aI {
		n = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), q)
	n = e
	goto a
r:
	n = w
	goto a
s:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	bc = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[89]))
	aG = Fn2506(m, aF, 33561962, c)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9]))) = d + p
	az = *(*int32)(unsafe.Add(a, _consts[11]))
	aA = -2
	*(*uint8)(unsafe.Add(a, uint32(az+int32(uint32(d)>>4)))) = uint8(aA)
	if p == 0 {
		w = d
		goto b
	}
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aC+d, aB, p)
	w = d
	goto b
i:
	av = 0
	a8 = *(*int64)(unsafe.Add(a, _consts[90]))
	a9 = *(*int64)(unsafe.Add(a, _consts[91]))
	W = a8 + a9
	E = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	ba = *(*int64)(unsafe.Add(a, _consts[93]))
	if ba < 51 {
		G = E
		goto u
	}
	bb = *(*int64)(unsafe.Add(a, _consts[94]))
	X = bb << 1
	Y = 134217728
	if X < Y {
		goto v
	}
	F = Y
w:
	if E < F {
		goto x
	}
	Z = E
y:
	G = Z
u:
	aa = 134217728
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ab) < uint64(aa) {
		goto z
	}
	s = 0
A:
	ac = 1048576
	if uint64(ac) < uint64(s) {
		goto B
	}
	ad = ac
C:
	if uint64(s) < uint64(G) {
		goto D
	}
	ae = G
E:
	if W < ae {
		goto F
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, W)
	a = m.M
F:
	if uint32(k) < 8193 {
		goto G
	}
	aw = Fn2556(m, k, 0)
	a = m.M
	w = aw
	goto b
v:
	F = X
	goto w
x:
	Z = F
	goto y
z:
	s = int64(uint64(aa-ab) >> 2)
	goto A
B:
	ad = s
	goto C
D:
	ae = ad
	goto E
G:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[86]))))
	ax = Fn2554(m, u)
	a = m.M
	if ax == 0 {
		goto s
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[8]))))
	v = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[9])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[10])))
	if uint32(ay) <= uint32(d) {
		k = p
		goto d
	}
	goto t
q:
	aL = m.G0
	f = aL - 32
	m.G0 = f
	l = q
f:
	aM = *(*int32)(unsafe.Add(a, _consts[4]))
	if aM != 0 {
		goto H
	}
	Fn2536(m)
	a = m.M
	goto f
I:
	n = A
	goto a
J:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	bh = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[89]))
	aY = Fn2506(m, aX, 33561962, f)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = g + r
	aR = *(*int32)(unsafe.Add(a, _consts[11]))
	aS = -2
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(g)>>4)))) = uint8(aS)
	if r == 0 {
		A = g
		goto c
	}
	aT = 0
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aU+g, aT, r)
	A = g
	goto c
H:
	aN = 0
	bd = *(*int64)(unsafe.Add(a, _consts[90]))
	be = *(*int64)(unsafe.Add(a, _consts[91]))
	af = bd + be
	H = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bf = *(*int64)(unsafe.Add(a, _consts[93]))
	if bf < 51 {
		J = H
		goto L
	}
	bg = *(*int64)(unsafe.Add(a, _consts[94]))
	ag = bg << 1
	ah = 134217728
	if ag < ah {
		goto M
	}
	I = ah
N:
	if H < I {
		goto O
	}
	ai = H
P:
	J = ai
L:
	aj = 134217728
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(ak) < uint64(aj) {
		goto Q
	}
	t = 0
R:
	al = 1048576
	if uint64(al) < uint64(t) {
		goto S
	}
	am = al
T:
	if uint64(t) < uint64(J) {
		goto U
	}
	an = J
V:
	if af < an {
		goto W
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, af)
	a = m.M
W:
	if uint32(l) < 8193 {
		goto X
	}
	aO = Fn2556(m, l, 0)
	a = m.M
	A = aO
	goto c
M:
	I = ag
	goto N
O:
	ai = I
	goto P
Q:
	t = int64(uint64(aj-ak) >> 2)
	goto R
S:
	am = t
	goto T
U:
	an = am
	goto V
X:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[86]))))
	aP = Fn2554(m, y)
	a = m.M
	if aP == 0 {
		goto J
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[8]))))
	z = y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aQ) <= uint32(g) {
		l = r
		goto f
	}
	goto K
m:
	if o&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(h))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
		bi = *(*float64)(unsafe.Add(a, uint32(h)))
		K = bi
		goto e
	}
	K = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	goto e
n:
	C = Q
	goto o
}
func Fn1259(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, i, p, q, r, e, s, f, E, F, G, j, t, k int32
	var H, I, J, u, g, v, l, K, L, N, O, P, w, Q, R int32
	var S, c, n, T, h float64
	var U, o, x, y, V, W, X, d, Y, Z, aa, ab, z, A, ac, ad int64
	var B int64
	C = m.G0
	b = C - 112
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 72 {
		goto e
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = base.I32_trunc_sat_f64_u(S)
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = base.F64_gt(c, float64(-2.147483649e+09)) & base.F64_lt(c, float64(2.147483648e+09))
	if p != 1 {
		goto h
	}
	e = base.I32_trunc_sat_f64_s(c)
i:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	f = s + i
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(E) <= uint32(e) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(F) <= uint32(e) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+4))
	U = *(*int64)(unsafe.Add(a, uint32(s+G+e<<3)))
	if U == 0 {
		goto b
	}
	if p == 0 {
		goto j
	}
	j = base.I32_trunc_sat_f64_s(c)
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	k = t + i
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(H) <= uint32(j) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(I) <= uint32(j) {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int64)(unsafe.Add(a, uint32(t+J+j<<3))) = 0
a:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 112
	return
e:
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(o) != 7 {
		h = n
		d = o
		goto f
	}
	if base.I32_trunc_sat_f64_u(n) == 0 {
		h = n
		d = o
		goto f
	}
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = 4642648265865560064
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1158(m, b+80, b+64, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto c
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+80))
	X = *(*int64)(unsafe.Add(a, uint32(b)+88))
	h = T
	d = X
f:
	w = base.I32_wrap_i64(d)
	if w != 5 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = h
d:
	z = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = A
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	Fn1260(m, b+80, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	goto a
h:
	if base.F64_lt(c, float64(0)) != 0 {
		goto l
	}
	q = 2147483647
m:
	if base.F64_ne(c, c) != 0 {
		goto n
	}
	r = q
o:
	e = r
	goto i
l:
	q = -2147483648
	goto m
n:
	r = 0
	goto o
b:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O == 0 {
		goto a
	}
	goto e
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto p
	}
	u = 2147483647
q:
	if base.F64_ne(c, c) != 0 {
		goto r
	}
	g = u
s:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	l = v + i
	K = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(K) <= uint32(g) {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(L) <= uint32(g) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int64)(unsafe.Add(a, uint32(v+N+g<<3))) = 0
g:
	goto a
p:
	u = -2147483648
	goto q
r:
	g = 0
	goto s
c:
	return
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	if w&-129 == 67 {
		Y = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
		Z = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn1013(m, b+80, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto c
	}
	goto d
	goto d
}
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, o, v, g, w, x, p, h, c float64
	var y, b, z, j, A, i, q, B, k, C, D, E, r, F, G, l int32
	var H int32
	var s, t, u, I, J, f, K, L, N, O, P, Q, R, n, d, S int64
	e = float64(0)
	y = m.G0
	b = y - 128
	m.G0 = b
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z != 6 {
		c = e
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = base.I32_wrap_i64(s)
	if j&-129 == 67 {
		c = e
		goto a
	}
	if j < 6 {
		c = e
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(j == 7)&base.B2i32(base.I32_trunc_sat_f64_u(o) == 0) != 0 {
		c = e
		goto a
	}
	t = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	Fn1170(m, b+112, b+48, b+32, 132808088)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if i&-129 == 67 {
		goto c
	}
	if i < 6 {
		goto c
	}
	v = *(*float64)(unsafe.Add(a, uint32(b)+112))
	q = base.I32_trunc_sat_f64_u(v)
	if base.B2i32(i == 7)&base.B2i32(q == 0) != 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	f = s
	g = o
d:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	K = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	k = base.I32_wrap_i64(f)
	if k == 7 {
		goto e
	}
	if k != 33 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	Fn1162(m, b+96, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+104))
	w = *(*float64)(unsafe.Add(a, uint32(b)+96))
	n = O
	p = w
h:
	if base.I32_wrap_i64(n) == 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = p
i:
	d = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = d
	S = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	if d == 0 {
		c = e
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	l = base.I32_trunc_sat_f64_u(h)
	if l == base.I32_trunc_sat_f64_u(g) {
		c = e
		goto a
	}
	if base.B2i32(d == 7)&base.B2i32(l == 0) != 0 {
		c = e
		goto a
	}
	if d == 1 {
		f = d
		g = h
		goto d
	}
	if base.I32_wrap_i64(d) != i {
		f = d
		g = h
		goto d
	}
	if l != q {
		f = d
		g = h
		goto d
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 128
	return
c:
	Fn2532(m, 42, 5632)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
f:
	Fn1443(m, b+112, k)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto b
	}
	goto i
e:
	x = *(*float64)(unsafe.Add(a, uint32(b)+112))
	r = B + base.I32_trunc_sat_f64_u(x)
	R = int64(*(*uint8)(unsafe.Add(a, uint32(r)+5)))
	F = *(*int32)(unsafe.Add(a, uint32(r)+8))
	n = R
	p = base.F64_convert_i32_s(F)
	goto h
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn1160(m, b+112, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if E != 7 {
		goto f
	}
	goto e
	goto e
}
func Fn1345(m *base.Module) int32 {
	b := m.M
	var o, a, p, q, r, s, t, u, v int32
	var d, e, f, g, h, i, j, w, x, k, l, c, y, z, A, B int64
	var n, C, D, E, F, G int64
	o = m.G0
	a = o - 320
	m.G0 = a
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	p = *(*int32)(unsafe.Add(b, _consts[124]))
	if p != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[124])) = 1
	e = 4678142700233424896
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	f = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	Fn1160(m, a+304, a+160)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	h = 4676301018256900096
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	i = 4678169088512491520
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	w = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = x
	Fn1547(m, a+240, a+144, a+128, a+112, 10)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	k = 4678167989000863744
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	y = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = z
	A = *(*int64)(unsafe.Add(b, _consts[125]))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = A
	B = *(*int64)(unsafe.Add(b, _consts[126]))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = B
	Fn1550(m, a+240, a+96, a+80, a+64, a+48, 3)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4644477853214179328
	t = Fn1346(m)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+176)) = base.F64_convert_i32_u(t)
	n = 7
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	C = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = G
	Fn1547(m, a+240, a+32, a+16, a, 0)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	m.G0 = a + 320
	return 57552
a:
	return 0
}
func Fn1348(m *base.Module) int32 {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, f, g, h, i, x, y, j, k, l, n, z, A, o int64
	var B, C, D, E, F int64
	p = m.G0
	a = p - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	q = *(*int32)(unsafe.Add(b, _consts[127]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[127])) = 1
	d = 4678144899256680448
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn1160(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4676100907140644864
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4678210869954347008
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn1547(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4676102006652272640
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4678211969465974784
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn1547(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4644477853214179328
	u = Fn1349(m)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(u)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn1547(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 57568
a:
	return 0
}
func Fn1357(m *base.Module) int32 {
	a := m.M
	var A, b, g, B, h, i, j, e, d, C, D, E, c, f, k, l int32
	var n, F, G, H, I, J, K, L, o int32
	var p, q, r, s, t, N, u, v, w, x, O, P, y, z, Q, R int64
	var S, T int64
	_ = I
	A = m.G0
	b = A - 272
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[128]))
	if g != 0 {
		o = g
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[8]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	if uint32(C) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = d + j
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = B + c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 281474977169408
	k = c + 16
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto e
	}
	n = l
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = n
	*(*int32)(unsafe.Add(a, _consts[128])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(c)
	p = 4657548847445180416
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = p
	q = 4678293333326430208
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	N = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	Fn1343(m, b+208, b+128, b+112, b+96, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = 4657584031817269248
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = 4678294432838057984
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn1343(m, b+208, b+80, b+64, b+48, 10)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4625196817309499392
	H = *(*int32)(unsafe.Add(a, _consts[130]))
	if H != 0 {
		goto g
	}
	I = Fn1356(m)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = 4678150396814819328
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn1343(m, b+208, b+32, b+16, b, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[128]))
	o = L
b:
	m.G0 = b + 272
	return o
c:
	E = Fn2534(m, j, i)
	a = m.M
	c = E
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1371(m *base.Module) int32 {
	b := m.M
	var p, a, q, r, s, t, u, v, w int32
	var c, d, e, f, g, h, i, x, y, j, k, l, n, z, A, o int64
	var B, C, D, E, F int64
	p = m.G0
	a = p - 304
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	q = *(*int32)(unsafe.Add(b, _consts[131]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(b, _consts[131])) = 1
	d = 4678159192907841536
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	e = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	Fn1160(m, a+288, a+144)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4676382382117355520
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	h = 4678898064721707008
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	x = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = x
	y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = y
	Fn1547(m, a+224, a+128, a+112, a+96, 10)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = 4676384581140611072
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	l = 4678899164233334784
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = l
	n = 6
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = n
	z = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = A
	Fn1547(m, a+224, a+80, a+64, a+48, 10)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = 4644477853214179328
	u = Fn1372(m)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+160)) = base.F64_convert_i32_u(u)
	o = 7
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a))) = F
	Fn1547(m, a+224, a+32, a+16, a, 0)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	m.G0 = a + 304
	return 57672
a:
	return 0
}
func Fn1409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var F, b, G, k, l, H, n, o, p, f, d, I, J, K, c, q int32
	var L, r, s, N, t, O, u, e, P, g, Q, h, R, S, T, v int32
	var i, w, U, V, j, x, W, X, Y int32
	var y, z, Z, A, aa, ab, B, C, ac, ad, ae, af, ag, ah int64
	var ai, D, E, aj, ak float64
	_, _ = O, R
	F = m.G0
	b = F - 128
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G == 0 {
		goto e
	}
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	k = base.I32_wrap_i64(y)
	if k&-129 == 67 {
		goto c
	}
	if k < 5 {
		goto c
	}
	z = y & 4294967295
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = base.I32_trunc_sat_f64_u(ai)
	if base.B2i32(z == 7)&base.B2i32(l == 0) != 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	o = 28
	p = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[8]))))
	f = n * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	I = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	if uint32(I) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = d + p
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(J+int32(uint32(d)>>4)))) = uint8(o)
	c = d
g:
	q = H + c
	L = 0
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(q))) = z<<43 | base.I64_extend_i32_u(l) | -2251799813685248
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r + c
	N = *(*int32)(unsafe.Add(a, uint32(s)+8))
	t = *(*int32)(unsafe.Add(a, _consts[133]))
	if N == t {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t
	O = 0
	u = *(*int32)(unsafe.Add(a, _consts[134]))
	e = *(*int32)(unsafe.Add(a, _consts[135]))
	P = *(*int32)(unsafe.Add(a, _consts[136]))
	if e != P {
		v = r
		i = e
		w = u
		goto i
	}
	if e != 0 {
		goto j
	}
	g = 64
k:
	*(*int32)(unsafe.Add(a, _consts[136])) = g
	Q = 0
	h = Fn931(m, u, g<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[134])) = h
	if h == Q {
		goto l
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[135]))
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	v = T
	i = S
	w = h
i:
	*(*int32)(unsafe.Add(a, _consts[135])) = i + 1
	Z = *(*int64)(unsafe.Add(a, uint32(v+c)))
	*(*int64)(unsafe.Add(a, uint32(w+i<<3))) = Z
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 28
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(A+-1) {
		goto m
	}
	D = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto d
	}
a:
	m.G0 = b + 128
	return
c:
	Fn2532(m, 42, 39040)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2532(m, 42, 39000)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = Fn2534(m, p, o)
	a = m.M
	c = K
	goto g
l:
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = e << 1
	goto k
d:
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) == 57720 {
		goto a
	}
	B = 4644477853214179328
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	Fn1170(m, b+112, b+48, b+32, 132808088)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if j&-129 == 67 {
		goto a
	}
	if j < 6 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+112))
	x = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ak) != x) == x {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1179(m, b+80, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto b
	}
	goto a
m:
	if A == 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	U = Fn2518(m, b+64)
	a = m.M
	if U == 0 {
		goto a
	}
	goto d
b:
	return
}
func Fn1439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, h, q, i, r, s, t, u, v, w, x int32
	var y, z, A, B, c, g, j, k, d float64
	var e, C, D, E, F, f, l, G, n, o, H, I int64
	p = m.G0
	b = p - 128
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 1 {
		goto d
	}
	if h != 35 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	y = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = *(*int64)(unsafe.Add(a, uint32(q+base.I32_trunc_sat_f64_u(y))))
	if 18444492273895866367 < uint64(e) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
b:
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = D
d:
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 0 {
		goto g
	}
	d = float64(10)
a:
	f = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	l = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	u = Fn2636(m, b+48, b+32)
	a = m.M
	if u == -1 {
		goto h
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = n
	o = 4630263366890291200
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	v = Fn2636(m, b+16, b)
	a = m.M
	if v != 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		Fn2631(m, l0, z, base.I32_trunc_sat_f64_s(d))
		a = m.M
		m.G0 = b + 128
		return
	}
h:
	Fn2532(m, 45, 2696)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2532(m, 42, 2632)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if e&4398046511104 != 0 {
		i = b + 112
		*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(i))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto b
g:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s != 1 {
		goto i
	}
	A = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = A
j:
	g = float64(0)
	if base.F64_gt(c, g)|base.F64_lt(c, g) != 1 {
		d = g
		goto a
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto k
	}
	d = c
	goto a
i:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	Fn1020(m, b+112, b+64)
	a = m.M
	t = m.ExcPending
	if t == 0 {
		B = *(*float64)(unsafe.Add(a, uint32(b)+112))
		c = B
		goto j
	}
c:
	return
k:
	j = float64(0)
	k = base.F64_trunc(c)
	if base.F64_eq(k, j) != 0 {
		d = j
		goto a
	}
	d = k
	goto a
}
func Fn1489(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, i, j, h, f, u, v, w, x, d, y, k, g, l, n int32
	var z, A, o, B, C int32
	var p, D, E, e, c, q, F, r, G, s, H int64
	var I float64
	t = m.G0
	b = t - 272
	m.G0 = b
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	i = int32(*(*uint8)(unsafe.Add(a, _consts[129])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[8]))))
	h = i * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	if uint32(u) <= uint32(f) {
		x = Fn2534(m, j, 72)
		a = m.M
		d = x
	} else {
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = f + j
		v = *(*int32)(unsafe.Add(a, _consts[11]))
		w = 72
		*(*uint8)(unsafe.Add(a, uint32(v+int32(uint32(f)>>4)))) = uint8(w)
		d = f
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	g = k + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 8
	l = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, k+l, int32(0), int32(64))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn2609(m, d, 0, b+128)
	a = m.M
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	n = 1
	Fn2609(m, d, n, b+112)
	a = m.M
	q = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	Fn2609(m, d, 2, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	Fn2609(m, d, 3, b+80)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	Fn2609(m, d, 4, b+64)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	Fn2609(m, d, 5, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	Fn2609(m, d, 6, b+32)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(n) < uint32(z+-11) {
	} else {
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		I = *(*float64)(unsafe.Add(a, uint32(l1)))
		o = A + base.I32_trunc_sat_f64_u(I)
		B = *(*int32)(unsafe.Add(a, uint32(o)+20))
		*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(B)
		r = 1
		*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
		G = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
		Fn2609(m, d, 1, b+16)
		a = m.M
		C = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_s(C)
		s = 72
		*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
		H = *(*int64)(unsafe.Add(a, uint32(b)+256))
		*(*int64)(unsafe.Add(a, uint32(b))) = H
		Fn2609(m, d, 7, b)
		a = m.M
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 272
	return
}
func Fn1535(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, H, f, e, b, j, s, I, J, K, t, L, u, g, v, k int32
	var w, l, c, d, N, O, x, P, Q, y, R, n, S, T, U, o int32
	var p, h, i, V, W, X, Y, Z, z, A, aa, B, C, ab, ac, ad int32
	var D, ae, af, q, ag, ah, ai, r, aj, ak, E, al, am, an int32
	var ao float64
	var ap, aq, ar, as, F int64
	_ = J
	G = 0
	H = m.G0
	f = H - 16
	m.G0 = f
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(ao)
	j = e + b
	s = int32(*(*uint16)(unsafe.Add(a, uint32(j)+6)))
	if s == G {
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if I&16 == 0 {
		goto d
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int32)(unsafe.Add(a, _consts[137])) = K + 1
d:
	t = 0
	L = *(*int32)(unsafe.Add(a, _consts[138]))
	u = *(*int32)(unsafe.Add(a, uint32(e+L+s*24)+8))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = aq
	v = Fn1540(m, f)
	a = m.M
	if g == t {
		goto b
	}
	if g == 1 {
		p = t
		goto e
	}
	k = u
	w = 0
	l = v
f:
	c = e + l
	d = e + k
	N = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	O = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c+4))) = O
	x = 16
	P = int32(*(*uint8)(unsafe.Add(a, uint32(d+x))))
	*(*uint8)(unsafe.Add(a, uint32(c+x))) = uint8(P)
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(d+17))))
	*(*uint8)(unsafe.Add(a, uint32(c+18))) = uint8(Q)
	y = 20
	R = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(c+y))) = R
	n = 24
	S = *(*int32)(unsafe.Add(a, uint32(d+n)))
	*(*int32)(unsafe.Add(a, uint32(c+n))) = S
	T = int32(*(*uint8)(unsafe.Add(a, uint32(d+28))))
	*(*uint8)(unsafe.Add(a, uint32(c+36))) = uint8(T)
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d+29))))
	*(*uint8)(unsafe.Add(a, uint32(c+38))) = uint8(U)
	o = w + 2
	if g&65534 != o {
		k = k + n
		w = o
		l = l + 40
		goto f
	}
	if g&1 == 0 {
		goto b
	}
	p = o
e:
	h = e + v + p*20
	i = e + u + 8 + p*12
	V = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = V
	W = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = W
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(i)+9)))
	*(*uint8)(unsafe.Add(a, uint32(h)+18)) = uint8(Y)
b:
	if b == 0 {
		goto a
	}
	Z = 0
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	if z == Z {
		goto a
	}
	A = int32(uint32(b) >> 4)
	if uint32(b) < uint32(z) {
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	B = int32(uint32(b) >> 5)
	C = aa + B&134217472 + B&224
	ar = *(*int64)(unsafe.Add(a, uint32(C)))
	as = *(*int64)(unsafe.Add(a, uint32(C)+16))
	if ar&(int64(1)<<(uint(base.I64_extend_i32_u(A))%64))&(as^-1) == 0 {
		goto h
	}
g:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(b)>>9)))) = uint8(ac)
h:
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(ad+A))))
	if D == 7 {
		goto a
	}
	if D == 246 {
		goto a
	}
	ae = 7
	af = *(*int32)(unsafe.Add(a, _consts[99]))
	q = int32(uint32(b) >> 13)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+q))))
	switch ag + -1 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
a:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = f + 16
	return
c:
	an = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(an+int32(uint32(b)>>4)))) = uint8(ae)
	goto a
j:
	if b&8191 != 0 {
		goto a
	}
	goto c
i:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[101]))
	r = ai + q*12
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aj&8 == ah {
		E = q
		goto k
	}
	ak = *(*int32)(unsafe.Add(a, uint32(r)+8))
	E = ak
k:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	am = base.I32_rem_u_s(b-E<<13, al)
	if am == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn1538(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, c, b, B, C, l, D, E, e, F, n, G, o, H, g, p int32
	var h, q, r, s, I, t, u, f, i, J, j, K, L, N, O, v int32
	var w, x, y int32
	var P, Q, d int64
	var z, R, k float64
	_ = L
	A = m.G0
	c = A - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != 7 {
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
b:
	m.G0 = c + 16
	return
d:
	if !(5 < b) {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(l1)))
	if b != 72 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	x = B + base.I32_trunc_sat_f64_u(z) + 12
f:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
		*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(y)
		goto b
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
e:
	C = 0
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	if l == C {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&28)+uint32(_consts[104])))
	if int32(uint32(D)>>(uint(b)%32))&1 == 0 {
		goto a
	}
	E = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(e+l)))
	if F == E {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[105]))
	if n != 0 {
		o = n
		goto g
	}
	Fn1253(m, c)
	a = m.M
	G = *(*int32)(unsafe.Add(a, _consts[105]))
	o = G
g:
	H = *(*int32)(unsafe.Add(a, _consts[106]))
	g = base.I32_trunc_sat_f64_u(z)
	p = 2147483647
	if uint32(g) < uint32(p) {
		goto h
	}
	h = p
i:
	q = (int32(uint32(h)>>16) ^ h) * 2146121005
	r = (H + -1) & (int32(uint32(q)>>15) ^ b ^ q)
	s = *(*int32)(unsafe.Add(a, uint32(e+o+r<<2)))
	if s == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[103]))
	t = s
	u = r
	f = I
j:
	i = e + f + t<<4
	d = *(*int64)(unsafe.Add(a, uint32(i+-8)))
	if 18444492273895866367 < uint64(d) {
		goto k
	}
	k = base.F64_reinterpret_i64(d)
	j = f
c:
	if base.I32_trunc_sat_f64_u(k) != g {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i+4))))
	if b == K {
		x = i
		goto f
	}
l:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[105]))
	O = *(*int32)(unsafe.Add(a, _consts[106]))
	v = (O + -1) & (u + 1)
	w = *(*int32)(unsafe.Add(a, uint32(e+N+v<<2)))
	if w != 0 {
		t = w
		u = v
		f = j
		goto j
	}
	goto a
h:
	h = g
	goto i
k:
	if d&4398046511104 != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(c))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		J = *(*int32)(unsafe.Add(a, _consts[103]))
		R = *(*float64)(unsafe.Add(a, uint32(c)))
		k = R
		j = J
		goto c
	}
	k = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	j = f
	goto c
}
func Fn1558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, w, x, k, y, b, l, z, A, B, C, D, n, d, o int32
	var E, F, G, H, p, g, e, I, J, K, q, r, L, N, O, P int32
	var Q, s, h, R, S, aa, T, i, t, ab, U, u, V, W, f, X int32
	var Y, j, Z int32
	var ac float64
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	v = c + l1
	w = *(*int32)(unsafe.Add(a, uint32(v)+64))
	if w != 0 {
		Z = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if x == 5 {
		j = 0
		goto b
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l0)))
	k = base.I32_trunc_sat_f64_u(ac)
	y = 2147483647
	if uint32(k) < uint32(y) {
		goto d
	}
	b = y
e:
	l = *(*int32)(unsafe.Add(a, uint32(c+k)))
	if x != 67 {
		goto f
	}
	z = 1
	A = l << (uint(z) % 32)
	if z <= A {
		goto g
	}
	f = 374761393
a:
	X = (int32(uint32(f)>>15) ^ f) * -2048144777
	Y = (int32(uint32(X)>>13) ^ X) * -1028477379
	j = int32(uint32(Y)>>16) ^ Y
b:
	*(*int32)(unsafe.Add(a, uint32(v)+64)) = j
	Z = j
c:
	return Z
d:
	b = k
	goto e
f:
	s = b + l
	if l < 4 {
		i = b
		t = 374761393
		goto h
	}
	h = b
	R = 374761393
i:
	S = h + 4
	aa = *(*int32)(unsafe.Add(a, uint32(c+4+h)))
	T = base.I32_rotl(aa*-1028477379+R, int32(17)) * 668265263
	if h+8 <= s {
		h = S
		R = T
		goto i
	}
	i = S
	t = T
h:
	if s == i {
		u = t
		goto j
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+i)+4))
	U = -1
	u = base.I32_rotl(ab&int32(int64(U<<(uint((s-i)<<3)%32))^int64(U))*-1028477379+t, int32(17)) * 668265263
j:
	V = (int32(uint32(u)>>15) ^ u) * -2048144777
	W = (int32(uint32(V)>>13) ^ V) * -1028477379
	j = int32(uint32(W)>>16) ^ W
	goto b
g:
	B = b + A
	C = 0
	D = C
	n = C
	d = b + 2
	o = 374761393
k:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+d+2))))
	F = int32(int64(E&255<<(uint(n)%32)) | int64(D))
	G = n + 8
	if G != 32 {
		p = F
		g = G
		e = o
		goto l
	}
	H = 0
	p = H
	g = H
	e = base.I32_rotl(F*-1028477379+o, int32(17)) * 668265263
l:
	I = int32(uint32(E) >> 8)
	if I == 0 {
		q = p
		r = g
		goto m
	}
	J = int32(int64(I<<(uint(g)%32)) | int64(p))
	K = g + 8
	if K == 32 {
		goto n
	}
	q = J
	r = K
m:
	if B <= d {
		goto o
	}
	O = q
	P = r
	Q = e
p:
	D = O
	n = P
	d = d + 2
	o = Q
	goto k
o:
	if r == 0 {
		f = e
		goto a
	}
	f = base.I32_rotl(q*-1028477379+e, int32(17)) * 668265263
	goto a
n:
	L = base.I32_rotl(J*-1028477379+e, int32(17)) * 668265263
	N = 0
	if d < B {
		O = N
		P = N
		Q = L
		goto p
	}
	f = L
	goto a
}
func Fn1567(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, c, t, f, u, d, g, v, w, h, i, j, k int32
	var x, y, z int32
	var l, n, A, B, e, C, D, E, F, G, o, H, I, J, K, L int64
	var N, O, P int64
	var Q, p, R float64
	q = m.G0
	b = q - 192
	m.G0 = b
	l = 4674180060326920192
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	Fn1195(m, b+176, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(e) != 6 {
		goto d
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn1713(m, b+144, b+32, b+16, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+144))
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	c = base.I32_wrap_i64(o)
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(p) == 0 {
		goto f
	}
e:
	if c&-129 == 67 {
		goto b
	}
	if c <= 5 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
c:
	m.G0 = b + 192
	return
a:
	return
g:
	Fn2532(m, 42, 30992)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2532(m, 42, 30920)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t != 9 {
		goto g
	}
	f = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = u + base.I32_trunc_sat_f64_u(R)
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if v == f {
		goto h
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	Fn1224(m, l0, b+96, b+80, 0, g)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
h:
	if g&33 == 0 {
		k = f
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i = 0
	if i < h {
		goto j
	}
	j = i
k:
	k = j
i:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1045(m, l0, b+64, b+48, 0, k)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	j = h
	goto k
}
func Fn1568(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, j, k, u, v, f, w, x, y, z, A, B, l, C, D, n int64
	var d, o, p, q, E, F int64
	var G, b, H, g, r, I, e, J, c, s, K, t, h, L, N, O int32
	var P, Q, R, S, T int32
	var U, V, W, X, Y, Z float64
	i = 0
	G = m.G0
	b = G - 160
	m.G0 = b
	j = 4625196817309499392
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Fn1195(m, b+144, b+80, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	g = base.I32_trunc_sat_f64_u(U)
	f = int64(*(*uint32)(unsafe.Add(a, uint32(b)+152)))
	if f != 0 {
		goto e
	}
	if g != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678156993884585984
c:
	m.G0 = b + 160
	return
a:
	return
i:
	Fn2532(m, 42, 56736)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2532(m, 42, 56688)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	r = base.I32_wrap_i64(f)
	if r&-129 == 67 {
		goto d
	}
	if r < 6 {
		goto d
	}
	if base.B2i32(f == 7)&base.B2i32(g == 0) != 0 {
		goto d
	}
	if f != 6 {
		goto f
	}
	if g != 57656 {
		goto f
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	Fn1538(m, b+96, b+48)
	a = m.M
	V = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4678156993884585984
		goto c
	}
f:
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, _consts[125]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, _consts[126]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	Fn1152(m, b+128, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if l == 0 {
		goto j
	}
	if l != 7 {
		goto g
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto g
	}
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 6
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4678156993884585984
	goto c
g:
	C = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	e = b + 96
	J = m.G0
	c = J - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == 6 {
		goto k
	}
	if s != 33 {
		goto l
	}
	K = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(b)))
	h = t + base.I32_trunc_sat_f64_u(X)
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if L == K {
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if N != 0 {
		goto n
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = n
b:
	p = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(c))) = q
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	Fn1252(m, e, c)
	a = m.M
h:
	m.G0 = c + 48
	Z = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_eq(Z, float64(0)) != 0 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto c
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*float64)(unsafe.Add(a, uint32(b)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(Y))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[139]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto h
l:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto h
n:
	O = *(*int32)(unsafe.Add(a, uint32(h)+4))
	d = *(*int64)(unsafe.Add(a, uint32(t+O)))
	if d == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = o
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = 1
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		Fn2513(m, c+32, d)
		a = m.M
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
}
func Fn1569(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, c, e, B, d, f, g, C int64
	var D, h, E, F, G, i, j, H, I, J, K, L, N, O int64
	var k, P, l float64
	n = m.G0
	b = n - 224
	m.G0 = b
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if s&4294967167 != 67 {
		goto c
	}
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn2621(m, b+208, b+16, b)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 224
	return
b:
	Fn2532(m, 42, 56632)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if base.I32_wrap_i64(c) != 58 {
		l = k
		d = c
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	e = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	Fn2622(m, b+208, b+128)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	P = *(*float64)(unsafe.Add(a, uint32(b)+208))
	l = P
	d = B
e:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	g = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	E = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	Fn1158(m, b+208, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	i = 4674111890605998080
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn1158(m, b+160, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if q == 5 {
		goto b
	}
	J = int64(*(*uint32)(unsafe.Add(a, uint32(b)+168)))
	if J == 5 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn2635(m, l0, b+48, b+32)
	a = m.M
	goto d
a:
	return
}
func Fn1616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, v, P, Q, l, n, h, aH, c, i, aI, aJ, aK, w, aL, o int32
	var x, d, aM, aN, aO, aP, aQ, y, aR, aS, aT, aU, R, p, z, e int32
	var aV, aW, aX, aY, aZ, f, j, a0, a1, a2, A, a3, q, B, g, a4 int32
	var a5, a6, a7, a8, C, a9, ba, bb, bc, k, S, r, D, E, s, bd int32
	var T, U, V, W, be, F, bf, X, Y, Z, aa, bg, bh, G, H, bi int32
	var ab, ac, ad, ae, bj, bk, af, ag, ah, ai, aj, ak, al, bl, am, an int32
	var ao int32
	var bm, bn, ap, I, bo, bp, aq, ar, J, as, K, at, au, t, av, aw int64
	var ax, bq, br, bs, ay, L, bt, bu, az, aA, N, aB, O, aC, aD, u int64
	var aE, aF, aG, bv int64
	_, _, _, _, _, _ = aJ, aR, aU, a1, a9, bc
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	v = b + l0
	P = *(*int32)(unsafe.Add(a, uint32(v)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = 32
h:
	n = l << 1
	if l < l1<<1 {
		l = n
		goto h
	}
	h = l + -1
	if P != 0 {
		af = P
		goto d
	}
	if uint32(n) < 8193 {
		goto i
	}
	aH = m.G0
	c = aH - 32
	m.G0 = c
	i = n
e:
	aI = *(*int32)(unsafe.Add(a, _consts[4]))
	if aI != 0 {
		goto j
	}
	Fn2536(m)
	a = m.M
	goto e
d:
	ag = b + af
	ah = l2 & h
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(ag+ah<<1))))
	if ai != 0 {
		goto k
	}
	return 0
a:
	S = 2147483647
	if uint32(k) < uint32(S) {
		goto l
	}
	r = S
m:
	if l1 < 1 {
		goto f
	}
	D = b + r
	E = b + Q + 8
	if l1 == 1 {
		H = 0
		goto n
	}
	s = 0
o:
	bd = *(*int32)(unsafe.Add(a, uint32(E+s*12)))
	T = bd
p:
	U = T & h
	V = 1
	W = D + U<<(uint(V)%32)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if be != 0 {
		T = U + V
		goto p
	}
	F = s | 1
	*(*uint16)(unsafe.Add(a, uint32(W))) = uint16(F)
	bf = *(*int32)(unsafe.Add(a, uint32(E+F*12)))
	X = bf
q:
	Y = X & h
	Z = 1
	aa = D + Y<<(uint(Z)%32)
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(aa))))
	if bg != 0 {
		X = Y + Z
		goto q
	}
	bh = F + 1
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(bh)
	G = s + 2
	if G != l1&2147483646 {
		s = G
		goto o
	}
	if l1&1 == 0 {
		goto f
	}
	H = G
n:
	bi = *(*int32)(unsafe.Add(a, uint32(E+H*12)))
	ab = bi
r:
	ac = ab & h
	ad = 1
	ae = D + ac<<(uint(ad)%32)
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(ae))))
	if bj != 0 {
		ab = ac + ad
		goto r
	}
	bk = H + 1
	*(*uint16)(unsafe.Add(a, uint32(ae))) = uint16(bk)
f:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = r
	af = r
	goto d
i:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n)>>3))+uint32(_consts[86]))))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[8]))))
	z = R * 12
	e = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[10])))
	if uint32(aV) <= uint32(e) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[9]))) = e + p
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	aY = 254
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(e)>>4)))) = uint8(aY)
	if p == aW {
		k = e
		goto a
	}
	base.MemoryFill(m, b+e, int32(0), p)
	k = e
	goto a
t:
	k = y
	goto a
u:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	bq = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bq) >> 20)
	aT = *(*int32)(unsafe.Add(a, _consts[89]))
	aU = Fn2506(m, aT, 33561962, c)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = d + o
	aN = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = -2
	*(*uint8)(unsafe.Add(a, uint32(aN+int32(uint32(d)>>4)))) = uint8(aO)
	if o == 0 {
		y = d
		goto b
	}
	aP = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aQ+d, aP, o)
	y = d
	goto b
j:
	aJ = 0
	bm = *(*int64)(unsafe.Add(a, _consts[90]))
	bn = *(*int64)(unsafe.Add(a, _consts[91]))
	ap = bm + bn
	I = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bo = *(*int64)(unsafe.Add(a, _consts[93]))
	if bo < 51 {
		K = I
		goto w
	}
	bp = *(*int64)(unsafe.Add(a, _consts[94]))
	aq = bp << 1
	ar = 134217728
	if aq < ar {
		goto x
	}
	J = ar
y:
	if I < J {
		goto z
	}
	as = I
A:
	K = as
w:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(au) < uint64(at) {
		goto B
	}
	t = 0
C:
	av = 1048576
	if uint64(av) < uint64(t) {
		goto D
	}
	aw = av
E:
	if uint64(t) < uint64(K) {
		goto F
	}
	ax = K
G:
	if ap < ax {
		goto H
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, ap)
	a = m.M
H:
	if uint32(i) < 8193 {
		goto I
	}
	aK = Fn2556(m, i, 0)
	a = m.M
	y = aK
	goto b
x:
	J = aq
	goto y
z:
	as = J
	goto A
B:
	t = int64(uint64(at-au) >> 2)
	goto C
D:
	aw = t
	goto E
F:
	ax = aw
	goto G
I:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	aL = Fn2554(m, w)
	a = m.M
	if aL == 0 {
		goto u
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aM = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aM) <= uint32(d) {
		i = o
		goto e
	}
	goto v
s:
	aZ = m.G0
	f = aZ - 32
	m.G0 = f
	j = p
g:
	a0 = *(*int32)(unsafe.Add(a, _consts[4]))
	if a0 != 0 {
		goto J
	}
	Fn2536(m)
	a = m.M
	goto g
K:
	k = C
	goto a
L:
	a9 = 0
	ba = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = ba
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	bv = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bv) >> 20)
	bb = *(*int32)(unsafe.Add(a, _consts[89]))
	bc = Fn2506(m, bb, 33561962, f)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto K
M:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9]))) = g + q
	a5 = *(*int32)(unsafe.Add(a, _consts[11]))
	a6 = -2
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(g)>>4)))) = uint8(a6)
	if q == 0 {
		C = g
		goto c
	}
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, a8+g, a7, q)
	C = g
	goto c
J:
	a1 = 0
	br = *(*int64)(unsafe.Add(a, _consts[90]))
	bs = *(*int64)(unsafe.Add(a, _consts[91]))
	ay = br + bs
	L = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bt = *(*int64)(unsafe.Add(a, _consts[93]))
	if bt < 51 {
		O = L
		goto N
	}
	bu = *(*int64)(unsafe.Add(a, _consts[94]))
	az = bu << 1
	aA = 134217728
	if az < aA {
		goto O
	}
	N = aA
P:
	if L < N {
		goto Q
	}
	aB = L
R:
	O = aB
N:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aD) < uint64(aC) {
		goto S
	}
	u = 0
T:
	aE = 1048576
	if uint64(aE) < uint64(u) {
		goto U
	}
	aF = aE
V:
	if uint64(u) < uint64(O) {
		goto W
	}
	aG = O
X:
	if ay < aG {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, ay)
	a = m.M
Y:
	if uint32(j) < 8193 {
		goto Z
	}
	a2 = Fn2556(m, j, 0)
	a = m.M
	C = a2
	goto c
O:
	N = az
	goto P
Q:
	aB = N
	goto R
S:
	u = int64(uint64(aC-aD) >> 2)
	goto T
U:
	aF = u
	goto V
W:
	aG = aF
	goto X
Z:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[86]))))
	a3 = Fn2554(m, A)
	a = m.M
	if a3 == 0 {
		goto L
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[8]))))
	B = A * 12
	g = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	if uint32(a4) <= uint32(g) {
		j = q
		goto g
	}
	goto M
l:
	r = k
	goto m
k:
	aj = ah
	ak = ai
aa:
	al = ak & 65535
	bl = *(*int32)(unsafe.Add(a, uint32(b+Q+-4+al*12)))
	if bl == l2 {
		goto ab
	}
	am = 1
	an = (aj + am) & h
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(ag+an<<(uint(am)%32)))))
	if ao != 0 {
		aj = an
		ak = ao
		goto aa
	}
	return 0
ab:
	return al
}
func Fn1623(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, c, i, r, s, j, t, u, v, w, x, k, y, z, A int64
	var B, b, C, D, l, n, f, E, o, d, F, G, H, p, I, J int32
	var e, K, q float64
	g = 0
	B = m.G0
	b = B - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = g
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 72 {
		goto d
	}
	q = base.F64_convert_i32_s(l2)
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = q
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	Fn1152(m, l0, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
f:
	m.G0 = b + 144
	return
d:
	e = base.F64_convert_i32_s(l2)
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(K)
	f = l + n
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(e, base.F64_convert_i32_u(E)) == D {
		q = e
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(n)
	if -1 < l2 {
		d = l2
		goto g
	}
	if base.F64_gt(e, float64(0)) != 0 {
		goto h
	}
	o = 0
i:
	d = o
g:
	if 2147483646 < uint32(d) {
		goto c
	}
	if base.F64_ne(e, base.F64_convert_i32_u(d)) != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(F) <= uint32(d) {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(d) < uint32(G) {
		goto k
	}
j:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
a:
	r = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
l:
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
h:
	o = -1
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = e
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	v = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn1152(m, b+112, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	goto l
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+4))
	c = *(*int64)(unsafe.Add(a, uint32(l+H+d<<3)))
	if c == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+104)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
		goto a
	}
	if c&4398046511104 != 0 {
		p = b + 96
		*(*int64)(unsafe.Add(a, uint32(p)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(p))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto a
b:
	return
}
func Fn1652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, f, d, B, p, g, h, i, C, D, E, e int32
	var j, q, r, F, k, l, s, t, G, H, I, J int32
	var u, v, K, L, N, c, w, n, o, O, P, Q, R, S, T int64
	var U float64
	x = m.G0
	b = x - 160
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y != 11 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z != 0 {
		goto d
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l3))) = u
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 6 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = f + base.I32_trunc_sat_f64_u(U)
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	g = B
	h = p
	i = p
f:
	if h != i {
		goto g
	}
	e = g
	j = h
h:
	q = f + j
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r <= e {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(q)+4))
	k = e
	l = f + (F + e<<3)
j:
	c = *(*int64)(unsafe.Add(a, uint32(l)))
	if c != -1 {
		goto k
	}
	s = k + 1
	if r != s {
		k = s
		l = l + 8
		goto j
	}
i:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 160
	return
e:
	Fn2532(m, 42, 36280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2532(m, 42, 36224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(i)
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	C = Fn1600(m, b+96, b+80, g)
	a = m.M
	D = m.ExcPending
	if D == 0 {
		E = *(*int32)(unsafe.Add(a, uint32(d)))
		e = C
		j = E
		goto h
	}
a:
	return
k:
	if 18444492273895866367 < uint64(c) {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
b:
	n = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = o
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn2470(m, b+112, b+64, b+48, b+32, b+16, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	g = k + 1
	h = H
	i = j
	goto f
l:
	if c&4398046511104 != 0 {
		t = b + 112
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var n, a2, a3, X, Y, o, a4, a5, p, Z, b, q, r, aa, ab, c int32
	var s, a6, a7, ac, ad, t, a8, a9, u, ae, d, v, w, af, ag, i int32
	var ah, x, ba, j, y, z, ai, aj, A, bb, bc, ak, al, B, bd, be int32
	var C, am, e, D, E, an, ao, k, ap, F, aq, ar, G, bf, bg, as int32
	var at, H, bh, bi, I, au, f, J, K, av, aw, L, ax, N, bj, bk int32
	var ay, az, O, bl, bm, P, aA, g, Q, R, aB, aC, aD, bn, bo int32
	var bp, S, aE, aF, aG, aH, bq, T, aI, aJ, aK, aL, br, bs, U, aM int64
	var aN, aO, aP, aQ, aR, bt, V, aS, aT, aU, aV, l, bu, W, aW, aX int64
	var aY, aZ, h, bv, a0, bw, a1 int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if n == a2 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 1
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	c = a3
j:
	switch c + -43 {
	case 0, 2:
		goto k
	default:
	}
	j = c
	y = 0
	z = c + -58
c:
	if uint32(z) < 4294967286 {
		goto a
	}
	if 9 < uint32(j+-48) {
		h = 0
		goto b
	}
	ai = j
	aj = 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if A == bb {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A + 1
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k = bc
n:
	ap = -48
	F = ai + aj*10 + ap
	aq = k + ap
	if 9 < uint32(aq) {
		goto o
	}
	if F < 214748364 {
		ai = k
		aj = F
		goto l
	}
o:
	aQ = base.I64_extend_i32_s(F)
	if 9 < uint32(aq) {
		h = aQ
		goto b
	}
	ar = k
	aR = aQ
p:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if G == bf {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G + 1
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	L = bg
r:
	l = base.I64_extend_i32_u(ar) + aR*10 + -48
	ax = L + -48
	if 9 < uint32(ax) {
		goto s
	}
	if l < 92233720368547758 {
		ar = L
		aR = l
		goto p
	}
s:
	if 9 < uint32(ax) {
		h = l
		goto b
	}
t:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if N == bj {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = N + 1
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	aD = bk
v:
	if uint32(aD+-48) < 10 {
		goto t
	}
	h = l
b:
	bv = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bv < 0 {
		goto w
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bn + -1
w:
	if y != 0 {
		goto x
	}
	a0 = h
y:
	a1 = a0
z:
	return a1
i:
	bp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	S = bp + base.I64_extend_i32_s(X-Y)
	aE = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aE == 0 {
		goto A
	}
	if aE <= S {
		p = X
		Z = Y
		goto B
	}
A:
	o = Fn1687(m, l0)
	a = m.M
	if -1 < o {
		goto C
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	p = a4
	Z = a5
B:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = S + base.I64_extend_i32_s(Z-p)
	ab = -1
D:
	c = ab
	goto j
C:
	aF = S + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aG = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aG == 0 {
		r = q
		goto d
	}
	aH = aG - aF
	if base.I64_extend_i32_s(q-b) <= aH {
		r = q
		goto d
	}
	r = b + base.I32_wrap_i64(aH)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = r
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aF + base.I64_extend_i32_s(aa-b)
	if uint32(aa) < uint32(b) {
		goto E
	}
	*(*uint8)(unsafe.Add(a, uint32(b+-1))) = uint8(o)
E:
	ab = o
	goto D
a:
	bw = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if bw < 0 {
		a1 = int64(-9223372036854775807 - 1)
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bo + -1
	return int64(-9223372036854775807 - 1)
k:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if s == a6 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s + 1
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	i = a7
G:
	ah = base.B2i32(c == 45)
	x = i + -58
	if l1 == 0 {
		j = i
		y = ah
		z = x
		goto c
	}
	if 4294967285 < uint32(x) {
		j = i
		y = ah
		z = x
		goto c
	}
	br = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if br < 0 {
		goto a
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ba + -1
	goto a
F:
	bq = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	T = bq + base.I64_extend_i32_s(ac-ad)
	aI = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aI == 0 {
		goto H
	}
	if aI <= T {
		u = ac
		ae = ad
		goto I
	}
H:
	t = Fn1687(m, l0)
	a = m.M
	if -1 < t {
		goto J
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	u = a8
	ae = a9
I:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = u
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = T + base.I64_extend_i32_s(ae-u)
	ag = -1
K:
	i = ag
	goto G
J:
	aJ = T + 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aK = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aK == 0 {
		w = v
		goto e
	}
	aL = aK - aJ
	if base.I64_extend_i32_s(v-d) <= aL {
		w = v
		goto e
	}
	w = d + base.I32_wrap_i64(aL)
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = w
	af = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aJ + base.I64_extend_i32_s(af-d)
	if uint32(af) < uint32(d) {
		goto L
	}
	*(*uint8)(unsafe.Add(a, uint32(d+-1))) = uint8(t)
L:
	ag = t
	goto K
m:
	bs = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	U = bs + base.I64_extend_i32_s(ak-al)
	aM = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aM == 0 {
		goto M
	}
	if aM <= U {
		C = ak
		am = al
		goto N
	}
M:
	B = Fn1687(m, l0)
	a = m.M
	if -1 < B {
		goto O
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	C = bd
	am = be
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = C
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = U + base.I64_extend_i32_s(am-C)
	ao = -1
P:
	k = ao
	goto n
O:
	aN = U + 1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aO == 0 {
		E = D
		goto f
	}
	aP = aO - aN
	if base.I64_extend_i32_s(D-e) <= aP {
		E = D
		goto f
	}
	E = e + base.I32_wrap_i64(aP)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = E
	an = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aN + base.I64_extend_i32_s(an-e)
	if uint32(an) < uint32(e) {
		goto Q
	}
	*(*uint8)(unsafe.Add(a, uint32(e+-1))) = uint8(B)
Q:
	ao = B
	goto P
q:
	bt = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	V = bt + base.I64_extend_i32_s(as-at)
	aS = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aS == 0 {
		goto R
	}
	if aS <= V {
		I = as
		au = at
		goto S
	}
R:
	H = Fn1687(m, l0)
	a = m.M
	if -1 < H {
		goto T
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = bh
	au = bi
S:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = I
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = V + base.I64_extend_i32_s(au-I)
	aw = -1
U:
	L = aw
	goto r
T:
	aT = V + 1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aU = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aU == 0 {
		K = J
		goto g
	}
	aV = aU - aT
	if base.I64_extend_i32_s(J-f) <= aV {
		K = J
		goto g
	}
	K = f + base.I32_wrap_i64(aV)
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = K
	av = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aT + base.I64_extend_i32_s(av-f)
	if uint32(av) < uint32(f) {
		goto V
	}
	*(*uint8)(unsafe.Add(a, uint32(f+-1))) = uint8(H)
V:
	aw = H
	goto U
u:
	bu = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	az = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	W = bu + base.I64_extend_i32_s(ay-az)
	aW = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aW == 0 {
		goto W
	}
	if aW <= W {
		P = ay
		aA = az
		goto X
	}
W:
	O = Fn1687(m, l0)
	a = m.M
	if -1 < O {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	P = bl
	aA = bm
X:
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = W + base.I64_extend_i32_s(aA-P)
	aC = -1
Z:
	aD = aC
	goto v
Y:
	aX = W + 1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aY = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	if aY == 0 {
		R = Q
		goto h
	}
	aZ = aY - aX
	if base.I64_extend_i32_s(Q-g) <= aZ {
		R = Q
		goto h
	}
	R = g + base.I32_wrap_i64(aZ)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = R
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = aX + base.I64_extend_i32_s(aB-g)
	if uint32(aB) < uint32(g) {
		goto aa
	}
	*(*uint8)(unsafe.Add(a, uint32(g+-1))) = uint8(O)
aa:
	aC = O
	goto Z
x:
	a0 = 0 - h
	goto y
}
func Fn1728(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, e, f, p, q, r, d, s, t int32
	var g, u, v, w, x, y, z, A, B, c, C, D, E, F, G, H int64
	var I float64
	_ = t
	h = m.G0
	b = h - 2272
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+176)) < 131073 {
		goto b
	}
	Fn935(m, b+176)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn2643(m, b+160, b+128, 119776, 1483208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if l == 6 {
		goto d
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	Fn1712(m, b+144, b+112, b+96, b+80)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 2272
	return
a:
	return
e:
	r = m.G0
	d = r - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561786
	s = *(*int32)(unsafe.Add(a, _consts[89]))
	t = Fn2506(m, s, 33561804, d)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	I = *(*float64)(unsafe.Add(a, uint32(b)+160))
	e = base.I32_trunc_sat_f64_u(I)
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	if 1843 <= uint32(f) {
		goto e
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	p = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[140])))
	m.T0[p].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+144, base.I64_extend_i32_u(e)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1730(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var G, b, H, I, r, J, g, l, f, s, K, t, u, n, h, L int32
	var N, O, P, e, v, o, w, x, p, i, d, y, z, A, q, B int32
	var C, D, Q, R, S, T, E, F, U, V, W, j, X, Y int32
	var k, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, c, aj, ak, al, am int64
	var an, ao float64
	_ = Y
	G = m.G0
	b = G - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+192)) < 131073 {
		goto b
	}
	Fn935(m, b+192)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if r == 195 {
		goto g
	}
	if r != 67 {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn1143(m, l0, b+128)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	m.G0 = b + 2304
	return
a:
	return
i:
	W = m.G0
	j = W - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(j))) = 33561786
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	Y = Fn2506(m, X, 33561804, j)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	Fn2643(m, b+176, b+112, 119800, 1483352)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if R == 6 {
		goto j
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	Fn1723(m, b+160, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
d:
	al = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto c
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(b+144)))
	l = base.I32_trunc_sat_f64_u(an)
	f = *(*int32)(unsafe.Add(a, uint32(g+l)))
	s = f + 6
	if uint32(s) < 8193 {
		goto k
	}
	K = Fn2534(m, s, 195)
	a = m.M
	e = K
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(g+e))) = f
	if f < 1 {
		goto l
	}
	v = 2147483647
	if uint32(l) < uint32(v) {
		goto m
	}
	o = v
n:
	w = 2147483647
	if uint32(e) < uint32(w) {
		goto o
	}
	x = w
p:
	p = o
	i = x
q:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(g+4+p))))
	if 90 < uint32(d) {
		goto r
	}
	if 64 < uint32(d) {
		goto s
	}
	y = d
t:
	q = y
f:
	*(*uint8)(unsafe.Add(a, uint32(g+i)+4)) = uint8(q)
	B = i + 1
	if B < i {
		goto u
	}
	C = B
v:
	D = p + 1
	if D < o+f {
		p = D
		i = C
		goto q
	}
l:
	goto c
k:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+13)>>3))+uint32(_consts[86]))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[8]))))
	n = t * 12
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10])))
	if !(uint32(L) <= uint32(h)) {
		*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9]))) = h + u
		N = *(*int32)(unsafe.Add(a, _consts[11]))
		O = 195
		*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(h)>>4)))) = uint8(O)
		e = h
		goto e
	}
	P = Fn2534(m, u, 195)
	a = m.M
	e = P
	goto e
m:
	o = l
	goto n
o:
	x = e
	goto p
r:
	if uint32(d) < 192 {
		q = d
		goto f
	}
	if d != 215 {
		goto w
	}
	z = d
x:
	if uint32(d) < 223 {
		goto y
	}
	A = d
z:
	q = A
	goto f
s:
	y = d + 32
	goto t
w:
	z = d + 32
	goto x
y:
	A = z
	goto z
u:
	C = 2147483647
	goto v
j:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(b)+176))
	E = base.I32_trunc_sat_f64_u(ao)
	F = *(*int32)(unsafe.Add(a, uint32(T+E)))
	if 1843 <= uint32(F) {
		goto i
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	U = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[140])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(E), b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn1734(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var N, b, O, P, v, Q, R, q, i, w, d, x, y, z, e, r int32
	var A, j, s, B, f, g, t, k, h, C, S, D, E, u, l, T int32
	var U, V, W, n, F, G, H, I, J, X, Y, Z, aa, K, L, ab int32
	var ac, ad, o, ae, af int32
	var p, ag, ah, ai, aj, ak, al, am, an, ao, ap, c, aq, ar, as, at int64
	var au, av float64
	_ = af
	N = m.G0
	b = N - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(O-(b+192)) < 131073 {
		goto d
	}
	Fn935(m, b+192)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
d:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v == 195 {
		goto j
	}
	if v != 67 {
		goto k
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ah
	Fn1145(m, l0, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
e:
	m.G0 = b + 2304
	return
a:
	return
l:
	ad = m.G0
	o = ad - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(o))) = 33561786
	ae = *(*int32)(unsafe.Add(a, _consts[89]))
	af = Fn2506(m, ae, 33561804, o)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn2643(m, b+176, b+112, 119848, 1483640)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if Y == 6 {
		goto m
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	Fn1723(m, b+160, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
f:
	as = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto e
j:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	au = *(*float64)(unsafe.Add(a, uint32(b+144)))
	i = base.I32_trunc_sat_f64_u(au)
	w = q + i
	d = *(*int32)(unsafe.Add(a, uint32(w)))
	if d < 1 {
		f = d
		g = R
		goto b
	}
	x = 2147483647
	if uint32(i) < uint32(x) {
		goto n
	}
	y = x
o:
	z = y + q
	e = 0
p:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z+4+e))))
	if uint32(r+-9) < 5 {
		goto c
	}
	if r == 32 {
		goto c
	}
	if r == 160 {
		goto c
	}
	if e < d {
		goto q
	}
	f = d
	g = e
b:
	if g != 0 {
		t = f
		k = g
		goto g
	}
	if f == d {
		J = i
		goto r
	}
	t = f
	k = g
g:
	h = t - k
	C = h + 6
	if uint32(C) < 8193 {
		goto s
	}
	S = Fn2534(m, C, 195)
	a = m.M
	n = S
h:
	F = q + n
	if h == 0 {
		goto t
	}
	G = 4
	base.MemoryCopy(m, F+G, w+k+G, h)
t:
	H = 0
	if H < h {
		goto u
	}
	I = H
v:
	*(*int32)(unsafe.Add(a, uint32(F))) = I
	J = n
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(J)
	goto e
n:
	y = i
	goto o
q:
	j = d
w:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z+3+j))))
	if uint32(s+-9) < 5 {
		goto i
	}
	if s == 160 {
		goto i
	}
	if s != 32 {
		f = j
		g = e
		goto b
	}
i:
	B = j + -1
	if e < B {
		j = B
		goto w
	}
	f = e
	g = e
	goto b
x:
	t = d
	k = d
	goto g
c:
	A = e + 1
	if d != A {
		e = A
		goto p
	}
	goto x
s:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[86]))))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[8]))))
	u = D * 12
	l = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9])))
	T = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[10])))
	if !(uint32(T) <= uint32(l)) {
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[9]))) = l + E
		U = *(*int32)(unsafe.Add(a, _consts[11]))
		V = 195
		*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(l)>>4)))) = uint8(V)
		n = l
		goto h
	}
	W = Fn2534(m, E, 195)
	a = m.M
	n = W
	goto h
u:
	I = h
	goto v
m:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	av = *(*float64)(unsafe.Add(a, uint32(b)+176))
	K = base.I32_trunc_sat_f64_u(av)
	L = *(*int32)(unsafe.Add(a, uint32(aa+K)))
	if 1843 <= uint32(L) {
		goto l
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	ab = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[140])))
	m.T0[ab].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(K), b+64, b+48, b+32, b+16, b)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn1743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, t, I, g, J, e, i, p, h, u, K, v, w int32
	var q, j, L, N, O, P, f, x, r, y, z, k, s, d, l, A int32
	var B, C, Q, R, S, T, D, E, U, V, W, n, X, Y int32
	var o, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, c int64
	var an, ao, ap, aq int64
	var ar, as float64
	_ = Y
	F = m.G0
	b = F - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+192)) < 131073 {
		goto c
	}
	Fn935(m, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if t == 195 {
		goto h
	}
	if t != 67 {
		goto i
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	Fn1144(m, l0, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
d:
	m.G0 = b + 2304
	return
a:
	return
j:
	W = m.G0
	n = W - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 33561424
	*(*int32)(unsafe.Add(a, uint32(n))) = 33561786
	X = *(*int32)(unsafe.Add(a, _consts[89]))
	Y = Fn2506(m, X, 33561804, n)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	Fn2643(m, b+176, b+112, 119936, 1484288)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+184))
	if R == 6 {
		goto k
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	Fn1723(m, b+160, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
e:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aq
	goto d
h:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	g = b + 144
	J = m.G0
	e = J - 32
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ar = *(*float64)(unsafe.Add(a, uint32(g)))
	p = base.I32_trunc_sat_f64_u(ar)
	h = *(*int32)(unsafe.Add(a, uint32(i+p)))
	u = h + 6
	if uint32(u) < 8193 {
		goto l
	}
	K = Fn2534(m, u, 195)
	a = m.M
	f = K
f:
	*(*int32)(unsafe.Add(a, uint32(i+f))) = h
	if h < 1 {
		goto m
	}
	x = 2147483647
	if uint32(p) < uint32(x) {
		goto n
	}
	r = x
o:
	y = 2147483647
	if uint32(f) < uint32(y) {
		goto p
	}
	z = y
q:
	k = z
	s = r
r:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i+4+s))))
	if uint32(d) < 97 {
		l = d
		goto b
	}
	if uint32(d) <= 122 {
		goto s
	}
	if uint32(d) < 224 {
		goto t
	}
	switch d + -247 {
	case 0:
		l = d
		goto b
	default:
	case 8:
		goto u
	}
s:
	l = d + -32
b:
	*(*uint8)(unsafe.Add(a, uint32(i+k)+4)) = uint8(l)
	A = k + 1
	if A < k {
		goto v
	}
	B = A
w:
	C = s + 1
	if C < r+h {
		k = B
		s = C
		goto r
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(f)
g:
	m.G0 = e + 32
	goto d
l:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+13)>>3))+uint32(_consts[86]))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[8]))))
	q = v * 12
	j = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9])))
	L = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if !(uint32(L) <= uint32(j)) {
		*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[9]))) = j + w
		N = *(*int32)(unsafe.Add(a, _consts[11]))
		O = 195
		*(*uint8)(unsafe.Add(a, uint32(N+int32(uint32(j)>>4)))) = uint8(O)
		f = j
		goto f
	}
	P = Fn2534(m, w, 195)
	a = m.M
	f = P
	goto f
n:
	r = p
	goto o
p:
	z = f
	goto q
t:
	if d == 223 {
		goto x
	}
	if d != 181 {
		l = d
		goto b
	}
x:
	af = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = ag
	Fn1126(m, l0, e+16, 1)
	a = m.M
	goto g
u:
	ad = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ae
	Fn1126(m, l0, e, 1)
	a = m.M
	goto g
v:
	B = 2147483647
	goto w
k:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(b)+176))
	D = base.I32_trunc_sat_f64_u(as)
	E = *(*int32)(unsafe.Add(a, uint32(T+D)))
	if 1843 <= uint32(E) {
		goto j
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = c
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	U = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[140])))
	m.T0[U].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+160, base.I64_extend_i32_u(D), b+64, b+48, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var L, b, N, O, n, P, g, o, p, Q, q, R, h, r, s, S int32
	var t, T, i, u, v, U, V int32
	var c, d, e float64
	var w, x, y, z, A, j, B, C, D, E, F, k, G, H, I, J int64
	var K, l, f, W, X, Y, Z int64
	L = m.G0
	b = L - 96
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N != 33 {
		goto k
	}
	c = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto a
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto l
	}
	y = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(y) {
		goto m
	}
	z = y
n:
	j = z
d:
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	C = B + -1
	if 3 < uint64(C) {
		goto b
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto o
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto p
	}
	E = D
q:
	k = E
e:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	e = *(*float64)(unsafe.Add(a, uint32(l5)))
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	H = G + -1
	if 3 < uint64(H) {
		goto c
	}
	switch base.I32_wrap_i64(H) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto r
	}
	I = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(I) {
		goto s
	}
	J = I
t:
	l = J
f:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	Fn1749(m, l0, b+32, b+16, b, 3, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto g
	}
	m.G0 = b + 96
	return
k:
	Fn2532(m, 42, 0)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto g
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
l:
	if base.F64_ge(c, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto a
	}
u:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto h
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto h
	}
	p = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
v:
	j = base.I64_extend_i32_u(p) | -2212217395085312
	goto d
m:
	z = 9221120237041090560
	goto n
h:
	O = 0
	n = Fn2512(m, O, 4)
	a = m.M
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	g = n + P
	A = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = base.F64_lt(c, float64(0))
	if uint64(A) < 4294967296 {
		goto w
	}
	o = 2
x:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o
	p = n
	goto v
w:
	o = 1
	goto x
b:
	k = B<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto e
o:
	if base.F64_ge(d, float64(0)) == 0 {
		goto y
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto b
	}
y:
	if base.F64_ge(d, float64(2.251799813685248e+15)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.251804108652544e+15)) == 0 {
		goto i
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(d, float64(-2.251799813685248e+15)))
z:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto e
p:
	E = 9221120237041090560
	goto q
i:
	Q = 0
	q = Fn2512(m, Q, 4)
	a = m.M
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	h = q + R
	F = base.I64_trunc_sat_f64_u(base.F64_abs(d))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(h))) = base.F64_lt(d, float64(0))
	if uint64(F) < 4294967296 {
		goto A
	}
	r = 2
B:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = r
	s = q
	goto z
A:
	r = 1
	goto B
c:
	l = G<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
r:
	if base.F64_ge(e, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto c
	}
C:
	if base.F64_ge(e, float64(2.251799813685248e+15)) == 0 {
		goto j
	}
	if base.F64_lt(e, float64(2.251804108652544e+15)) == 0 {
		goto j
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(e, float64(-2.251799813685248e+15)))
D:
	l = base.I64_extend_i32_u(v) | -2212217395085312
	goto f
s:
	J = 9221120237041090560
	goto t
j:
	S = 0
	t = Fn2512(m, S, 4)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	i = t + T
	K = base.I64_trunc_sat_f64_u(base.F64_abs(e))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(e, float64(0))
	if uint64(K) < 4294967296 {
		goto E
	}
	u = 2
F:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = u
	v = t
	goto D
E:
	u = 1
	goto F
g:
	return
}
func Fn2477(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var ad, b, i, s, t, j, c, k, u, v, w, l, x, y, z, A int32
	var n, ae, d, B, e, C, f, g, D, E, F, o, G, H, p, q int32
	var I, J, K, af, L, h, r, N, O, ag, P, Q, R, ah, ai int32
	var aj float64
	var ak, S, T, U, V, W, X, Y, Z, aa, ab, al, am, an, ao, ap int64
	var aq, ac, ar, as, at, au, av, aw int64
	ad = m.G0
	b = ad - 96
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = *(*float64)(unsafe.Add(a, uint32(l4)))
	s = i + base.I32_trunc_sat_f64_u(aj)
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	j = i + t
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c < 1 {
		goto a
	}
	k = j
	u = c
e:
	ak = *(*int64)(unsafe.Add(a, uint32(k)))
	if ak == 0 {
		goto f
	}
	v = u + -1
	if v == 0 {
		goto a
	}
	k = k + 8
	u = v
	goto e
b:
	m.G0 = b + 96
	return
a:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	Fn1749(m, l0, b+80, b+64, b+48, c, j)
	a = m.M
	ai = m.ExcPending
	if ai != 0 {
		goto c
	}
	goto b
f:
	w = 1
	if w < c {
		goto g
	}
	l = w
h:
	x = 3
	y = l & x
	z = 0
	A = c << (uint(x) % 32)
	n = Fn929(m, A+16, 4)
	a = m.M
	if n == z {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = base.I64_extend_i32_u(A)<<5 | 4
	d = n + 16
j:
	if c < 4 {
		G = z
		goto k
	}
	B = 0
	e = B
	C = B
l:
	f = d + e
	g = j + e
	S = *(*int64)(unsafe.Add(a, uint32(g)))
	if S == 0 {
		goto m
	}
	T = S
n:
	*(*int64)(unsafe.Add(a, uint32(f))) = T
	D = 8
	U = *(*int64)(unsafe.Add(a, uint32(g+D)))
	if U == 0 {
		goto o
	}
	V = U
p:
	*(*int64)(unsafe.Add(a, uint32(f+D))) = V
	E = 16
	W = *(*int64)(unsafe.Add(a, uint32(g+E)))
	if W == 0 {
		goto q
	}
	X = W
r:
	*(*int64)(unsafe.Add(a, uint32(f+E))) = X
	F = 24
	Y = *(*int64)(unsafe.Add(a, uint32(g+F)))
	if Y == 0 {
		goto s
	}
	Z = Y
t:
	*(*int64)(unsafe.Add(a, uint32(f+F))) = Z
	o = C + 4
	if l&2147483644 != o {
		e = e + 32
		C = o
		goto l
	}
	if y == 0 {
		goto u
	}
	G = o
k:
	H = G << 3
	p = d + H
	q = i + (t + H)
	I = y
v:
	aa = *(*int64)(unsafe.Add(a, uint32(q)))
	if aa == 0 {
		goto w
	}
	ab = aa
x:
	*(*int64)(unsafe.Add(a, uint32(p))) = ab
	J = 8
	K = I + -1
	if K != 0 {
		p = p + J
		q = q + J
		I = K
		goto v
	}
u:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn1749(m, l0, b+32, b+16, b, c, d)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto c
	}
	if d == 0 {
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(d+-8)))
	L = int32(1) << (uint(base.I32_wrap_i64(ac)) % 32)
	h = d - L
	r = int32(int64(base.I32_wrap_i64(int64(uint64(ac)>>5))) + int64(L))
	if 32768 < uint32(r+4) {
		goto y
	}
	N = 32 - base.I32_clz(r+3)
	O = N & 65535 << 2
	ag = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(N)&65535)%64))+-4))) = ag
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[141]))) = h
z:
	goto b
g:
	l = c
	goto h
i:
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = 48
	d = ae
	goto j
m:
	T = -2251799813685248
	goto n
o:
	V = -2251799813685248
	goto p
q:
	X = -2251799813685248
	goto r
s:
	Z = -2251799813685248
	goto t
w:
	ab = -2251799813685248
	goto x
c:
	return
d:
	goto z
y:
	P = 16
	Q = 32 - base.I32_clz(int32(uint32(r+65543)>>(uint(P)%32))+-1)
	R = Q & 65535 << 2
	ah = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143])))
	*(*int32)(unsafe.Add(a, uint32(h+base.I32_wrap_i64(int64(1)<<(uint(base.I64_extend_i32_u(Q)&65535)%64))<<(uint(P)%32)+-4))) = ah
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[143]))) = h
	goto d
}
func Fn2541(m *base.Module, l0 int32) int32 {
	a := m.M
	var ee, n, bq, br, ef, eg, H, eh, bs, bt, I, aD, ei, bu, bv, bw int32
	var bx, by, ej, ek, bz, bA, aE, el, o, bB, em, aF, p, bC, b, J int32
	var K, bD, aG, bE, aH, aI, aJ, bF, L, bG, N, c, aK, bH, aL, bI int32
	var bJ, bK, bL, bM, bN, aM, bO, O, q, bP, bQ, bR, bS, bT, bU, aN int32
	var bV, bW, P, l, k, bX, bY, bZ, en, aO, r, eo, ep, b0, eq, er int32
	var b1, b2, b3, b4, b5, es, et, Q, eu, b6, b7, R, aP, ev, b8, b9 int32
	var ca, cb, cc, ew, ex, cd, ce, aQ, ey, s, cf, ez, aR, t, cg, d int32
	var S, T, ch, aS, ci, aT, aU, aV, cj, U, ck, V, e, aW, cl, aX int32
	var cm, cn, co, cp, cq, cr, aY, cs, W, u, ct, cu, cv, cw, cx, cy int32
	var aZ, cz, cA, X, Y, Z, eA, cB, eB, eC, eD, eE, aa, cC, cD, eF int32
	var eG, ab, eH, cE, cF, ac, a0, eI, cG, cH, cI, cJ, cK, eJ, eK, cL int32
	var cM, a1, eL, v, cN, eM, a2, w, cO, f, ad, ae, cP, a3, cQ, a4 int32
	var a5, a6, cR, af, cS, ag, g, a7, cT, a8, cU, cV, cW, cX, cY, cZ int32
	var a9, c0, ah, x, c1, c2, c3, c4, c5, c6, ba, c7, c8, ai, y, c9 int32
	var da, db, eN, eO, aj, eP, dc, dd, ak, bb, eQ, de, df, dg, dh, di int32
	var eR, eS, dj, dk, bc, eT, z, dl, eU, bd, A, dm, h, al, am, dn int32
	var be, do, bf, bg, bh, dp, an, dq, ao, i, bi, dr, bj, ds, dt, du int32
	var dv, dw, dx, bk, dy, ap, B, dz, dA, dB, dC, dD, dE, bl, dF, dG int32
	var aq, C, eV, dH, D, bm, eW, E, dI, ar, eX, dJ, eY, eZ, dK, bn int32
	var e0 int32
	var as, e1, e2, e3, e4, e5, dL, e6, e7, e8, at, e9, fa, fb, fc, fd int64
	var dM, fe, ff, F, fg, dN, G, dO, bo, dP, dQ, fh, dR, dS, dT, dU int64
	var dV, dW, dX, dY, dZ, j, fi, au, d0, fj, av, d1, fk, aw, d2, fl int64
	var ax, d3, fm, ay, d4, fn, az, d5, fo, aA, d6, fp, d7, fq, d8, d9 int64
	var ea, aB, fr, fs, ft, fu, fv, eb, fw, fx, aC, fy, fz, fA, fB, fC int64
	var ec, fD, fE, bp, fF, ed, fG int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ef, ei, es, ev, eA, eB, eC, eF, eI, eN, eQ, eX, e0
	ee = m.G0
	n = ee - 16
	m.G0 = n
	if l0 != 1 {
		goto S
	}
	bq = 0
	br = *(*int32)(unsafe.Add(a, _consts[144]))
	if br == bq {
		P = bq
		goto a
	}
	ef = 0
	eg = *(*int32)(unsafe.Add(a, _consts[145]))
	H = int32(uint32(eg) >> 6)
	eh = *(*int32)(unsafe.Add(a, _consts[87]))
	bs = int32(uint32(eh) >> 19)
	if uint32(bs) < uint32(H) {
		goto k
	}
	bt = bs - H + 1
	I = H<<3 + 33778688
	aD = 0 - H<<6
T:
	as = *(*int64)(unsafe.Add(a, uint32(I)))
	if as == 0 {
		goto U
	}
	ei = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = br + -1
	*(*int64)(unsafe.Add(a, uint32(I))) = (as + -1) & as
	bu = base.I32_wrap_i64(base.I64_ctz(as)) - aD
	*(*int32)(unsafe.Add(a, _consts[145])) = bu + 1
	l = bu
e:
	if uint32(l0) < 2 {
		Z = l
		goto l
	}
	if l != 0 {
		Z = l
		goto l
	}
	k = 2
V:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))))
	if bX == 0 {
		goto W
	}
	bY = bX
X:
	bZ = bY + -1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))) = uint8(bZ)
	en = *(*int32)(unsafe.Add(a, uint32(k<<5+33844272+bZ&255<<2)))
	aO = 0
Y:
	r = en + aO
	eo = 0
	ep = *(*int32)(unsafe.Add(a, _consts[99]))
	*(*uint8)(unsafe.Add(a, uint32(r+ep))) = uint8(eo)
	b0 = int32(uint32(r)>>3) & 536870904
	e8 = *(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(b0)+uint32(_consts[147]))) = int64(1)<<(uint(base.I64_extend_i32_u(r))%64) | e8
	eq = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, _consts[144])) = eq + 1
	er = *(*int32)(unsafe.Add(a, _consts[145]))
	if uint32(er) <= uint32(r) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[145])) = r
Z:
	b1 = aO + 1
	if k != b1 {
		aO = b1
		goto Y
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[146]))))
	if b2 != 0 {
		bY = b2
		goto X
	}
W:
	b3 = k + 1
	if b3 != 17 {
		k = b3
		goto V
	}
	if l0 != 1 {
		goto aa
	}
	b4 = 0
	b5 = *(*int32)(unsafe.Add(a, _consts[144]))
	if b5 == b4 {
		X = b4
		goto b
	}
	es = 0
	et = *(*int32)(unsafe.Add(a, _consts[145]))
	Q = int32(uint32(et) >> 6)
	eu = *(*int32)(unsafe.Add(a, _consts[87]))
	b6 = int32(uint32(eu) >> 19)
	if uint32(b6) < uint32(Q) {
		goto m
	}
	b7 = b6 - Q + 1
	R = Q<<3 + 33778688
	aP = 0 - Q<<6
ab:
	at = *(*int64)(unsafe.Add(a, uint32(R)))
	if at == 0 {
		goto ac
	}
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = b5 + -1
	*(*int64)(unsafe.Add(a, uint32(R))) = (at + -1) & at
	b8 = base.I32_wrap_i64(base.I64_ctz(at)) - aP
	*(*int32)(unsafe.Add(a, _consts[145])) = b8 + 1
	Y = b8
f:
	Z = Y
l:
	F = base.I64_extend_i32_u(l0) << 13
	if Z != 0 {
		ar = Z
		goto g
	}
	eA = 0
	cB = 1
	fg = *(*int64)(unsafe.Add(a, _consts[148]))
	dN = fg + F
	G = *(*int64)(unsafe.Add(a, _consts[94]))
	dO = 134217728
	if uint64(dO) < uint64(G) {
		goto ad
	}
	bo = dO
ae:
	dP = 268435456
	if uint64(bo) < uint64(dP) {
		goto af
	}
	dQ = dP
ag:
	if dQ < dN {
		aa = cB
		goto h
	}
	eB = 0
	fh = *(*int64)(unsafe.Add(a, _consts[149]))
	dR = *(*int64)(unsafe.Add(a, _consts[150]))
	dS = *(*int64)(unsafe.Add(a, _consts[151]))
	dT = *(*int64)(unsafe.Add(a, _consts[152]))
	dU = *(*int64)(unsafe.Add(a, _consts[153]))
	dV = *(*int64)(unsafe.Add(a, _consts[154]))
	dW = *(*int64)(unsafe.Add(a, _consts[155]))
	dX = *(*int64)(unsafe.Add(a, _consts[156]))
	dY = *(*int64)(unsafe.Add(a, _consts[157]))
	if uint64(dY) < uint64(G) {
		goto ah
	}
	dZ = G
ai:
	eC = 0
	j = *(*int64)(unsafe.Add(a, _consts[158]))
	fi = *(*int64)(unsafe.Add(a, _consts[159]))
	if j-fi < 8 {
		goto aj
	}
	au = G
ak:
	if uint64(dX) < uint64(au) {
		goto al
	}
	d0 = au
am:
	fj = *(*int64)(unsafe.Add(a, _consts[160]))
	if j-fj < 8 {
		goto an
	}
	av = au
ao:
	if uint64(dW) < uint64(av) {
		goto ap
	}
	d1 = av
aq:
	fk = *(*int64)(unsafe.Add(a, _consts[161]))
	if j-fk < 8 {
		goto ar
	}
	aw = av
as:
	if uint64(dV) < uint64(aw) {
		goto at
	}
	d2 = aw
au:
	fl = *(*int64)(unsafe.Add(a, _consts[162]))
	if j-fl < 8 {
		goto av
	}
	ax = aw
aw:
	if uint64(dU) < uint64(ax) {
		goto ax
	}
	d3 = ax
ay:
	fm = *(*int64)(unsafe.Add(a, _consts[163]))
	if j-fm < 8 {
		goto az
	}
	ay = ax
aA:
	if uint64(dT) < uint64(ay) {
		goto aB
	}
	d4 = ay
aC:
	fn = *(*int64)(unsafe.Add(a, _consts[164]))
	if j-fn < 8 {
		goto aD
	}
	az = ay
aE:
	if uint64(dS) < uint64(az) {
		goto aF
	}
	d5 = az
aG:
	fo = *(*int64)(unsafe.Add(a, _consts[165]))
	if j-fo < 8 {
		goto aH
	}
	aA = az
aI:
	if uint64(dR) < uint64(aA) {
		goto aJ
	}
	d6 = aA
aK:
	fp = *(*int64)(unsafe.Add(a, _consts[166]))
	if j-fp < 8 {
		goto aL
	}
	d7 = aA
aM:
	fq = *(*int64)(unsafe.Add(a, _consts[93]))
	d8 = d7 << (uint(base.I64_extend_i32_u(base.B2i32(25 < fq))) % 64)
	d9 = 268435456
	if uint64(d8) < uint64(d9) {
		goto aN
	}
	ea = d9
aO:
	if ea < fh {
		aa = cB
		goto h
	}
	eD = 0
	eE = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint32(eE) < 1073741825 {
		aa = eD
		goto h
	}
	aa = base.B2i32(67108864 < dN)
h:
	if aa == 0 {
		goto aP
	}
	Fn2542(m, 0)
	a = m.M
	if l0 != 1 {
		goto aQ
	}
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[144]))
	if cD == cC {
		ai = cC
		goto c
	}
	eF = 0
	eG = *(*int32)(unsafe.Add(a, _consts[145]))
	ab = int32(uint32(eG) >> 6)
	eH = *(*int32)(unsafe.Add(a, _consts[87]))
	cE = int32(uint32(eH) >> 19)
	if uint32(cE) < uint32(ab) {
		goto n
	}
	cF = cE - ab + 1
	ac = ab<<3 + 33778688
	a0 = 0 - ab<<6
aR:
	aB = *(*int64)(unsafe.Add(a, uint32(ac)))
	if aB == 0 {
		goto aS
	}
	eI = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = cD + -1
	*(*int64)(unsafe.Add(a, uint32(ac))) = (aB + -1) & aB
	cG = base.I32_wrap_i64(base.I64_ctz(aB)) - a0
	*(*int32)(unsafe.Add(a, _consts[145])) = cG + 1
	y = cG
i:
	if y != 0 {
		ar = y
		goto g
	}
aP:
	c9 = *(*int32)(unsafe.Add(a, _consts[87]))
	if uint64(F+base.I64_extend_i32_u(c9)) < 134217729 {
		D = c9
		goto aT
	}
	Fn2542(m, 0)
	a = m.M
	if l0 != 1 {
		goto aU
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[144]))
	if db == da {
		aq = da
		goto d
	}
	eN = 0
	eO = *(*int32)(unsafe.Add(a, _consts[145]))
	aj = int32(uint32(eO) >> 6)
	eP = *(*int32)(unsafe.Add(a, _consts[87]))
	dc = int32(uint32(eP) >> 19)
	if uint32(dc) < uint32(aj) {
		goto o
	}
	dd = dc - aj + 1
	ak = aj<<3 + 33778688
	bb = 0 - aj<<6
aV:
	aC = *(*int64)(unsafe.Add(a, uint32(ak)))
	if aC == 0 {
		goto aW
	}
	eQ = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = db + -1
	*(*int64)(unsafe.Add(a, uint32(ak))) = (aC + -1) & aC
	de = base.I32_wrap_i64(base.I64_ctz(aC)) - bb
	*(*int32)(unsafe.Add(a, _consts[145])) = de + 1
	C = de
j:
	if C != 0 {
		ar = C
		goto g
	}
	eV = 0
	dH = *(*int32)(unsafe.Add(a, _consts[87]))
	if 134217728 < uint64(F+base.I64_extend_i32_u(dH)) {
		dJ = eV
		goto aX
	}
	D = dH
aT:
	bm = *(*int32)(unsafe.Add(a, _consts[167]))
	if uint32(bm) <= uint32(D) {
		E = D
		goto p
	}
	eW = *(*int32)(unsafe.Add(a, _consts[168]))
	if uint32(D+l0<<13) <= uint32(eW) {
		E = D
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[87])) = bm
	E = bm
p:
	bp = F + base.I64_extend_i32_u(E)
	fF = *(*int64)(unsafe.Add(a, _consts[169]))
	if uint64(bp) <= uint64(fF) {
		goto aY
	}
	ed = bp&70368743129088 + 1048576
	if 134217729 <= uint64(bp) {
		goto aZ
	}
	*(*int64)(unsafe.Add(a, _consts[169])) = ed
aY:
	dI = 13
	*(*int32)(unsafe.Add(a, _consts[87])) = E + l0<<(uint(dI)%32)
	ar = int32(uint32(E) >> (uint(dI) % 32))
g:
	eX = 0
	fG = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, _consts[148])) = fG + F
	dJ = ar
aX:
	m.G0 = n + 16
	return dJ
a:
	l = P
	goto e
S:
	if 16 < uint32(l0) {
		goto q
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))))
	if bx == 0 {
		goto q
	}
	by = bx + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))) = uint8(by)
	ej = *(*int32)(unsafe.Add(a, uint32(l0<<5+by&255<<2)+uint32(_consts[170])))
	P = ej
	goto a
k:
	bw = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = bw
	l = bw
	goto e
U:
	bv = bt + -1
	if bv != 0 {
		bt = bv
		I = I + 8
		aD = aD + -64
		goto T
	}
	goto k
q:
	ek = 0
	bz = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(bz) < uint32(l0) {
		P = ek
		goto a
	}
	bA = 0
	aE = *(*int32)(unsafe.Add(a, _consts[171]))
	el = *(*int32)(unsafe.Add(a, _consts[4]))
	o = int32(uint32(el) >> 13)
	if uint32(o) < uint32(aE) {
		goto a0
	}
	bB = o
a1:
	em = *(*int32)(unsafe.Add(a, _consts[87]))
	aF = int32(uint32(em) >> 13)
	if uint32(aE) < uint32(aF) {
		goto a2
	}
	p = o
a3:
	if uint32(aF) <= uint32(p) {
		L = bA
		goto r
	}
	bC = 0
	b = p
	J = bC
	K = bC
a4:
	bD = b & 63
	if bD|J != 0 {
		goto s
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3))+uint32(_consts[147])))
	if e1 != 0 {
		goto s
	}
	aH = b | 63
	aI = 0
	aJ = K
t:
	bF = aH + 1
	if uint32(bF) < uint32(aF) {
		b = bF
		J = aI
		K = aJ
		goto a4
	}
	L = 0
r:
	if L != 0 {
		bO = bA
		O = L
		goto a5
	}
	if uint32(p) <= uint32(o) {
		goto u
	}
	bG = 0
	N = bG
	c = o
	aK = bG
a6:
	bH = c & 63
	if bH|N != 0 {
		goto a7
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3))+uint32(_consts[147])))
	if e3 == 0 {
		goto a8
	}
a7:
	e4 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(c)>>3)&536870904)+uint32(_consts[147])))
	if int64(uint64(e4)>>(uint(base.I64_extend_i32_u(bH))%64))&1 == 0 {
		bJ = c
		goto v
	}
	if N != 0 {
		goto a9
	}
	aL = c
ba:
	bI = N + 1
	if bI != l0 {
		bK = bI
		bL = c
		bM = aL
		goto w
	}
	aM = aL
bb:
	bO = base.B2i32(aM == 0)
	O = aM
a5:
	if bO != 0 {
		P = 0
		goto a
	}
	if l0 == 0 {
		goto bc
	}
	q = O
	bP = l0 & -2
bd:
	bQ = 3
	bR = 536870904
	bS = int32(uint32(q)>>(uint(bQ)%32)) & bR
	e5 = *(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[147])))
	dL = -2
	*(*int64)(unsafe.Add(a, uint32(bS)+uint32(_consts[147]))) = e5 & base.I64_rotl(dL, base.I64_extend_i32_u(q))
	bT = q + 1
	bU = int32(uint32(bT)>>(uint(bQ)%32)) & bR
	e6 = *(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(bU)+uint32(_consts[147]))) = e6 & base.I64_rotl(dL, base.I64_extend_i32_u(bT))
	aN = q + 2
	bV = bP + -2
	if bV != 0 {
		q = aN
		bP = bV
		goto bd
	}
	if l0&1 == 0 {
		goto be
	}
	bW = int32(uint32(aN)>>3) & 536870904
	e7 = *(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(bW)+uint32(_consts[147]))) = e7 & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aN))
be:
	*(*int32)(unsafe.Add(a, _consts[144])) = bz - l0
bc:
	*(*int32)(unsafe.Add(a, _consts[171])) = O + l0
	l = O
	goto e
a0:
	bB = aE
	goto a1
a2:
	p = bB
	goto a3
s:
	e2 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(b)>>3)&536870904)+uint32(_consts[147])))
	if base.B2i32(int64(uint64(e2)>>(uint(base.I64_extend_i32_u(bD))%64))&1 == 0) != 0 {
		aH = b
		aI = 0
		aJ = K
		goto t
	}
	if J != 0 {
		goto bf
	}
	aG = b
bg:
	bE = J + 1
	if bE == l0 {
		L = aG
		goto r
	}
	aH = b
	aI = bE
	aJ = aG
	goto t
bf:
	aG = K
	goto bg
u:
	aM = 0
	goto bb
w:
	bN = bL + 1
	if uint32(bN) < uint32(p) {
		N = bK
		c = bN
		aK = bM
		goto a6
	}
	goto u
v:
	bK = 0
	bL = bJ
	bM = aK
	goto w
a8:
	bJ = c | 63
	goto v
a9:
	aL = aK
	goto ba
b:
	Y = X
	goto f
aa:
	if 16 < uint32(l0) {
		goto x
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))))
	if cb == 0 {
		goto x
	}
	cc = cb + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))) = uint8(cc)
	ew = *(*int32)(unsafe.Add(a, uint32(l0<<5+cc&255<<2)+uint32(_consts[170])))
	X = ew
	goto b
m:
	ca = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = ca
	Y = ca
	goto f
ac:
	b9 = b7 + -1
	if b9 != 0 {
		b7 = b9
		R = R + 8
		aP = aP + -64
		goto ab
	}
	goto m
x:
	ex = 0
	cd = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(cd) < uint32(l0) {
		X = ex
		goto b
	}
	ce = 0
	aQ = *(*int32)(unsafe.Add(a, _consts[171]))
	ey = *(*int32)(unsafe.Add(a, _consts[4]))
	s = int32(uint32(ey) >> 13)
	if uint32(s) < uint32(aQ) {
		goto bh
	}
	cf = s
bi:
	ez = *(*int32)(unsafe.Add(a, _consts[87]))
	aR = int32(uint32(ez) >> 13)
	if uint32(aQ) < uint32(aR) {
		goto bj
	}
	t = s
bk:
	if uint32(aR) <= uint32(t) {
		U = ce
		goto y
	}
	cg = 0
	d = t
	S = cg
	T = cg
bl:
	ch = d & 63
	if ch|S != 0 {
		goto z
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3))+uint32(_consts[147])))
	if e9 != 0 {
		goto z
	}
	aT = d | 63
	aU = 0
	aV = T
A:
	cj = aT + 1
	if uint32(cj) < uint32(aR) {
		d = cj
		S = aU
		T = aV
		goto bl
	}
	U = 0
y:
	if U != 0 {
		cs = ce
		W = U
		goto bm
	}
	if uint32(t) <= uint32(s) {
		goto B
	}
	ck = 0
	V = ck
	e = s
	aW = ck
bn:
	cl = e & 63
	if cl|V != 0 {
		goto bo
	}
	fb = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3))+uint32(_consts[147])))
	if fb == 0 {
		goto bp
	}
bo:
	fc = *(*int64)(unsafe.Add(a, uint32(int32(uint32(e)>>3)&536870904)+uint32(_consts[147])))
	if int64(uint64(fc)>>(uint(base.I64_extend_i32_u(cl))%64))&1 == 0 {
		cn = e
		goto C
	}
	if V != 0 {
		goto bq
	}
	aX = e
br:
	cm = V + 1
	if cm != l0 {
		co = cm
		cp = e
		cq = aX
		goto D
	}
	aY = aX
bs:
	cs = base.B2i32(aY == 0)
	W = aY
bm:
	if cs != 0 {
		X = 0
		goto b
	}
	if l0 == 0 {
		goto bt
	}
	u = W
	ct = l0 & -2
bu:
	cu = 3
	cv = 536870904
	cw = int32(uint32(u)>>(uint(cu)%32)) & cv
	fd = *(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[147])))
	dM = -2
	*(*int64)(unsafe.Add(a, uint32(cw)+uint32(_consts[147]))) = fd & base.I64_rotl(dM, base.I64_extend_i32_u(u))
	cx = u + 1
	cy = int32(uint32(cx)>>(uint(cu)%32)) & cv
	fe = *(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(cy)+uint32(_consts[147]))) = fe & base.I64_rotl(dM, base.I64_extend_i32_u(cx))
	aZ = u + 2
	cz = ct + -2
	if cz != 0 {
		u = aZ
		ct = cz
		goto bu
	}
	if l0&1 == 0 {
		goto bv
	}
	cA = int32(uint32(aZ)>>3) & 536870904
	ff = *(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(cA)+uint32(_consts[147]))) = ff & base.I64_rotl(int64(-2), base.I64_extend_i32_u(aZ))
bv:
	*(*int32)(unsafe.Add(a, _consts[144])) = cd - l0
bt:
	*(*int32)(unsafe.Add(a, _consts[171])) = W + l0
	Y = W
	goto f
bh:
	cf = aQ
	goto bi
bj:
	t = cf
	goto bk
z:
	fa = *(*int64)(unsafe.Add(a, uint32(int32(uint32(d)>>3)&536870904)+uint32(_consts[147])))
	if base.B2i32(int64(uint64(fa)>>(uint(base.I64_extend_i32_u(ch))%64))&1 == 0) != 0 {
		aT = d
		aU = 0
		aV = T
		goto A
	}
	if S != 0 {
		goto bw
	}
	aS = d
bx:
	ci = S + 1
	if ci == l0 {
		U = aS
		goto y
	}
	aT = d
	aU = ci
	aV = aS
	goto A
bw:
	aS = T
	goto bx
B:
	aY = 0
	goto bs
D:
	cr = cp + 1
	if uint32(cr) < uint32(t) {
		V = co
		e = cr
		aW = cq
		goto bn
	}
	goto B
C:
	co = 0
	cp = cn
	cq = aW
	goto D
bp:
	cn = e | 63
	goto C
bq:
	aX = aW
	goto br
aZ:
	*(*int64)(unsafe.Add(a, uint32(n))) = ed
	eY = *(*int32)(unsafe.Add(a, _consts[89]))
	eZ = m.G0
	dK = 16
	bn = eZ - dK
	m.G0 = bn
	*(*int32)(unsafe.Add(a, uint32(bn)+12)) = n
	e0 = Fn2491(m, eY, 33561924, n)
	a = m.M
	m.G0 = bn + dK
	Fn2504(m)
	a = m.M
	Fn1685(m)
	a = m.M
	Fn1662(m, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	bo = G
	goto ae
af:
	dQ = bo
	goto ag
ah:
	dZ = dY
	goto ai
aj:
	au = dZ
	goto ak
al:
	d0 = dX
	goto am
an:
	av = d0
	goto ao
ap:
	d1 = dW
	goto aq
ar:
	aw = d1
	goto as
at:
	d2 = dV
	goto au
av:
	ax = d2
	goto aw
ax:
	d3 = dU
	goto ay
az:
	ay = d3
	goto aA
aB:
	d4 = dT
	goto aC
aD:
	az = d4
	goto aE
aF:
	d5 = dS
	goto aG
aH:
	aA = d5
	goto aI
aJ:
	d6 = dR
	goto aK
aL:
	d7 = d6
	goto aM
aN:
	ea = d8
	goto aO
c:
	y = ai
	goto i
aQ:
	if 16 < uint32(l0) {
		goto E
	}
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))))
	if cJ == 0 {
		goto E
	}
	cK = cJ + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))) = uint8(cK)
	eJ = *(*int32)(unsafe.Add(a, uint32(l0<<5+cK&255<<2)+uint32(_consts[170])))
	ai = eJ
	goto c
n:
	cI = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = cI
	y = cI
	goto i
aS:
	cH = cF + -1
	if cH != 0 {
		cF = cH
		ac = ac + 8
		a0 = a0 + -64
		goto aR
	}
	goto n
E:
	eK = 0
	cL = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(cL) < uint32(l0) {
		ai = eK
		goto c
	}
	cM = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[171]))
	eL = *(*int32)(unsafe.Add(a, _consts[4]))
	v = int32(uint32(eL) >> 13)
	if uint32(v) < uint32(a1) {
		goto by
	}
	cN = v
bz:
	eM = *(*int32)(unsafe.Add(a, _consts[87]))
	a2 = int32(uint32(eM) >> 13)
	if uint32(a1) < uint32(a2) {
		goto bA
	}
	w = v
bB:
	if uint32(a2) <= uint32(w) {
		af = cM
		goto F
	}
	cO = 0
	f = w
	ad = cO
	ae = cO
bC:
	cP = f & 63
	if cP|ad != 0 {
		goto G
	}
	fr = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3))+uint32(_consts[147])))
	if fr != 0 {
		goto G
	}
	a4 = f | 63
	a5 = 0
	a6 = ae
H:
	cR = a4 + 1
	if uint32(cR) < uint32(a2) {
		f = cR
		ad = a5
		ae = a6
		goto bC
	}
	af = 0
F:
	if af != 0 {
		c0 = cM
		ah = af
		goto bD
	}
	if uint32(w) <= uint32(v) {
		goto I
	}
	cS = 0
	ag = cS
	g = v
	a7 = cS
bE:
	cT = g & 63
	if cT|ag != 0 {
		goto bF
	}
	ft = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3))+uint32(_consts[147])))
	if ft == 0 {
		goto bG
	}
bF:
	fu = *(*int64)(unsafe.Add(a, uint32(int32(uint32(g)>>3)&536870904)+uint32(_consts[147])))
	if int64(uint64(fu)>>(uint(base.I64_extend_i32_u(cT))%64))&1 == 0 {
		cV = g
		goto J
	}
	if ag != 0 {
		goto bH
	}
	a8 = g
bI:
	cU = ag + 1
	if cU != l0 {
		cW = cU
		cX = g
		cY = a8
		goto K
	}
	a9 = a8
bJ:
	c0 = base.B2i32(a9 == 0)
	ah = a9
bD:
	if c0 != 0 {
		ai = 0
		goto c
	}
	if l0 == 0 {
		goto bK
	}
	x = ah
	c1 = l0 & -2
bL:
	c2 = 3
	c3 = 536870904
	c4 = int32(uint32(x)>>(uint(c2)%32)) & c3
	fv = *(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[147])))
	eb = -2
	*(*int64)(unsafe.Add(a, uint32(c4)+uint32(_consts[147]))) = fv & base.I64_rotl(eb, base.I64_extend_i32_u(x))
	c5 = x + 1
	c6 = int32(uint32(c5)>>(uint(c2)%32)) & c3
	fw = *(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(c6)+uint32(_consts[147]))) = fw & base.I64_rotl(eb, base.I64_extend_i32_u(c5))
	ba = x + 2
	c7 = c1 + -2
	if c7 != 0 {
		x = ba
		c1 = c7
		goto bL
	}
	if l0&1 == 0 {
		goto bM
	}
	c8 = int32(uint32(ba)>>3) & 536870904
	fx = *(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(c8)+uint32(_consts[147]))) = fx & base.I64_rotl(int64(-2), base.I64_extend_i32_u(ba))
bM:
	*(*int32)(unsafe.Add(a, _consts[144])) = cL - l0
bK:
	*(*int32)(unsafe.Add(a, _consts[171])) = ah + l0
	y = ah
	goto i
by:
	cN = a1
	goto bz
bA:
	w = cN
	goto bB
G:
	fs = *(*int64)(unsafe.Add(a, uint32(int32(uint32(f)>>3)&536870904)+uint32(_consts[147])))
	if base.B2i32(int64(uint64(fs)>>(uint(base.I64_extend_i32_u(cP))%64))&1 == 0) != 0 {
		a4 = f
		a5 = 0
		a6 = ae
		goto H
	}
	if ad != 0 {
		goto bN
	}
	a3 = f
bO:
	cQ = ad + 1
	if cQ == l0 {
		af = a3
		goto F
	}
	a4 = f
	a5 = cQ
	a6 = a3
	goto H
bN:
	a3 = ae
	goto bO
I:
	a9 = 0
	goto bJ
K:
	cZ = cX + 1
	if uint32(cZ) < uint32(w) {
		ag = cW
		g = cZ
		a7 = cY
		goto bE
	}
	goto I
J:
	cW = 0
	cX = cV
	cY = a7
	goto K
bG:
	cV = g | 63
	goto J
bH:
	a8 = a7
	goto bI
d:
	C = aq
	goto j
aU:
	if 16 < uint32(l0) {
		goto L
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))))
	if dh == 0 {
		goto L
	}
	di = dh + -1
	*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[146]))) = uint8(di)
	eR = *(*int32)(unsafe.Add(a, uint32(l0<<5+di&255<<2)+uint32(_consts[170])))
	aq = eR
	goto d
o:
	dg = 0
	*(*int32)(unsafe.Add(a, _consts[144])) = dg
	C = dg
	goto j
aW:
	df = dd + -1
	if df != 0 {
		dd = df
		ak = ak + 8
		bb = bb + -64
		goto aV
	}
	goto o
L:
	eS = 0
	dj = *(*int32)(unsafe.Add(a, _consts[144]))
	if uint32(dj) < uint32(l0) {
		aq = eS
		goto d
	}
	dk = 0
	bc = *(*int32)(unsafe.Add(a, _consts[171]))
	eT = *(*int32)(unsafe.Add(a, _consts[4]))
	z = int32(uint32(eT) >> 13)
	if uint32(z) < uint32(bc) {
		goto bP
	}
	dl = z
bQ:
	eU = *(*int32)(unsafe.Add(a, _consts[87]))
	bd = int32(uint32(eU) >> 13)
	if uint32(bc) < uint32(bd) {
		goto bR
	}
	A = z
bS:
	if uint32(bd) <= uint32(A) {
		an = dk
		goto M
	}
	dm = 0
	h = A
	al = dm
	am = dm
bT:
	dn = h & 63
	if dn|al != 0 {
		goto N
	}
	fy = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3))+uint32(_consts[147])))
	if fy != 0 {
		goto N
	}
	bf = h | 63
	bg = 0
	bh = am
O:
	dp = bf + 1
	if uint32(dp) < uint32(bd) {
		h = dp
		al = bg
		am = bh
		goto bT
	}
	an = 0
M:
	if an != 0 {
		dy = dk
		ap = an
		goto bU
	}
	if uint32(A) <= uint32(z) {
		goto P
	}
	dq = 0
	ao = dq
	i = z
	bi = dq
bV:
	dr = i & 63
	if dr|ao != 0 {
		goto bW
	}
	fA = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3))+uint32(_consts[147])))
	if fA == 0 {
		goto bX
	}
bW:
	fB = *(*int64)(unsafe.Add(a, uint32(int32(uint32(i)>>3)&536870904)+uint32(_consts[147])))
	if int64(uint64(fB)>>(uint(base.I64_extend_i32_u(dr))%64))&1 == 0 {
		dt = i
		goto Q
	}
	if ao != 0 {
		goto bY
	}
	bj = i
bZ:
	ds = ao + 1
	if ds != l0 {
		du = ds
		dv = i
		dw = bj
		goto R
	}
	bk = bj
b0:
	dy = base.B2i32(bk == 0)
	ap = bk
bU:
	if dy != 0 {
		aq = 0
		goto d
	}
	if l0 == 0 {
		goto b1
	}
	B = ap
	dz = l0 & -2
b2:
	dA = 3
	dB = 536870904
	dC = int32(uint32(B)>>(uint(dA)%32)) & dB
	fC = *(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[147])))
	ec = -2
	*(*int64)(unsafe.Add(a, uint32(dC)+uint32(_consts[147]))) = fC & base.I64_rotl(ec, base.I64_extend_i32_u(B))
	dD = B + 1
	dE = int32(uint32(dD)>>(uint(dA)%32)) & dB
	fD = *(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(dE)+uint32(_consts[147]))) = fD & base.I64_rotl(ec, base.I64_extend_i32_u(dD))
	bl = B + 2
	dF = dz + -2
	if dF != 0 {
		B = bl
		dz = dF
		goto b2
	}
	if l0&1 == 0 {
		goto b3
	}
	dG = int32(uint32(bl)>>3) & 536870904
	fE = *(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[147])))
	*(*int64)(unsafe.Add(a, uint32(dG)+uint32(_consts[147]))) = fE & base.I64_rotl(int64(-2), base.I64_extend_i32_u(bl))
b3:
	*(*int32)(unsafe.Add(a, _consts[144])) = dj - l0
b1:
	*(*int32)(unsafe.Add(a, _consts[171])) = ap + l0
	C = ap
	goto j
bP:
	dl = bc
	goto bQ
bR:
	A = dl
	goto bS
N:
	fz = *(*int64)(unsafe.Add(a, uint32(int32(uint32(h)>>3)&536870904)+uint32(_consts[147])))
	if base.B2i32(int64(uint64(fz)>>(uint(base.I64_extend_i32_u(dn))%64))&1 == 0) != 0 {
		bf = h
		bg = 0
		bh = am
		goto O
	}
	if al != 0 {
		goto b4
	}
	be = h
b5:
	do = al + 1
	if do == l0 {
		an = be
		goto M
	}
	bf = h
	bg = do
	bh = be
	goto O
b4:
	be = am
	goto b5
P:
	bk = 0
	goto b0
R:
	dx = dv + 1
	if uint32(dx) < uint32(A) {
		ao = du
		i = dx
		bi = dw
		goto bV
	}
	goto P
Q:
	du = 0
	dv = dt
	dw = bi
	goto R
bX:
	dt = i | 63
	goto Q
bY:
	bj = bi
	goto bZ
}
func Fn2578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, l, n, o, T, U, V, W, X, p, q, r, Y, Z, aa, ab int32
	var s, t, ac, h, ad, ae, af, ag, ah, u, ai, v, aj, i, w, x int32
	var y, c, ak, z, al, am, j, an, ao, ap, aq, ar, A, B, C, d int32
	var e, as, D, E, F, at, au, f, av, G, H, I, aw, ax, b int32
	var ay, J, az, aA, K, aB, aC, g, L, aD, N, O, P, k, aE, Q int64
	var aF, aG, R, aH int64
	_ = ak
	switch l1 + -5 {
	case 0, 1, 4, 6, 7, 10, 23, 24, 25, 26, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86:
		goto i
	case 2:
		goto j
	default:
		b = 0
	case 27:
		goto k
	case 67:
		goto l
	}
a:
	return b
i:
	f = 1
	if l0 < f {
		b = f
		goto a
	}
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	G = int32(uint32(l0) >> 5)
	H = av + G&67108608 + G&224
	aG = *(*int64)(unsafe.Add(a, uint32(H)))
	I = int32(uint32(l0) >> 4)
	R = int64(1) << (uint(base.I64_extend_i32_u(I)) % 64)
	if aG&R == 0 {
		b = f
		goto a
	}
	aH = *(*int64)(unsafe.Add(a, uint32(H)+8))
	if aH&R == 0 {
		b = f
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, _consts[11]))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+I))))
	b = base.B2i32(ax != l1&255)
	goto a
k:
	e = 1
	if l0 < e {
		b = e
		goto a
	}
	as = *(*int32)(unsafe.Add(a, _consts[5]))
	D = int32(uint32(l0) >> 5)
	E = as + D&67108608 + D&224
	aE = *(*int64)(unsafe.Add(a, uint32(E)))
	F = int32(uint32(l0) >> 4)
	Q = int64(1) << (uint(base.I64_extend_i32_u(F)) % 64)
	if aE&Q == 0 {
		b = e
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(E)+8))
	if aF&Q == 0 {
		b = e
		goto a
	}
	at = *(*int32)(unsafe.Add(a, _consts[11]))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+F))))
	return base.B2i32(au != 32)
l:
	if l0 < 1 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	p = int32(uint32(l0) >> 5)
	q = X + p&67108608 + p&224
	aA = *(*int64)(unsafe.Add(a, uint32(q)))
	r = int32(uint32(l0) >> 4)
	K = int64(1) << (uint(base.I64_extend_i32_u(r)) % 64)
	if aA&K == 0 {
		goto b
	}
	aB = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if aB&K == 0 {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[11]))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+r))))
	if aa == 72 {
		b = Y
		goto a
	}
b:
	if 1 <= l0 {
		goto m
	}
	d = 0
c:
	return d
j:
	if l0 < 1 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	l = int32(uint32(l0) >> 5)
	n = S + l&67108608 + l&224
	ay = *(*int64)(unsafe.Add(a, uint32(n)))
	o = int32(uint32(l0) >> 4)
	J = int64(1) << (uint(base.I64_extend_i32_u(o)) % 64)
	if ay&J == 0 {
		goto d
	}
	az = *(*int64)(unsafe.Add(a, uint32(n)+8))
	if az&J == 0 {
		goto d
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+o))))
	if V == 7 {
		b = T
		goto a
	}
d:
	W = Fn2564(m, l0)
	a = m.M
	return W
m:
	ab = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	t = int32(uint32(l0) >> 5)
	aC = *(*int64)(unsafe.Add(a, uint32(s+t&67108608+t&224)))
	if int64(uint64(aC)>>(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&1 == 0 {
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, _consts[99]))
	h = int32(uint32(l0) >> 13)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+h))))
	switch ad + -1 {
	case 0:
		goto o
	case 1:
		goto p
	default:
		u = ab
	}
q:
	g = base.I64_extend_i32_u(u)
e:
	if 16 <= g {
		goto r
	}
	d = 0
	goto c
f:
	d = C
	goto c
n:
	ai = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(v) <= uint32(l0) {
		C = ai
		goto f
	}
	g = base.I64_extend_i32_u(v) - base.I64_extend_i32_u(l0)
	goto e
p:
	ag = *(*int32)(unsafe.Add(a, _consts[101]))
	ah = *(*int32)(unsafe.Add(a, uint32(ag+h*12)+8))
	u = ah << 13
	goto q
o:
	ae = *(*int32)(unsafe.Add(a, _consts[101]))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(ae+h*12))))
	g = base.I64_extend_i32_u(af)
	goto e
r:
	aj = *(*int32)(unsafe.Add(a, _consts[1]))
	i = aj + l0
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	x = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(w) < uint32(x) {
		goto s
	}
	y = x
t:
	L = base.I64_extend_i32_u(y) << 3
	c = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if c != l0+16 {
		goto u
	}
	d = base.B2i32(uint64(L+16) <= uint64(g))
	goto c
s:
	y = w
	goto t
u:
	ak = base.B2i32(c < 1)
	if c < 1 {
		goto g
	}
	z = int32(uint32(c) >> 5)
	aD = *(*int64)(unsafe.Add(a, uint32(s+z&67108608+z&224)))
	if int64(uint64(aD)>>(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&1 == 0 {
		goto g
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[99]))
	j = int32(uint32(c) >> 13)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+j))))
	switch an + -1 {
	case 0:
		goto v
	case 1:
		goto w
	default:
		A = al
	}
x:
	k = base.I64_extend_i32_u(A)
h:
	C = base.B2i32(L <= k)
	goto f
g:
	N = -1
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	if uint32(B) <= uint32(c) {
		goto y
	}
	O = base.I64_extend_i32_u(B) - base.I64_extend_i32_s(c)
z:
	if c < 1 {
		goto A
	}
	P = O
B:
	k = P
	goto h
w:
	aq = *(*int32)(unsafe.Add(a, _consts[101]))
	ar = *(*int32)(unsafe.Add(a, uint32(aq+j*12)+8))
	A = ar << 13
	goto x
v:
	ao = *(*int32)(unsafe.Add(a, _consts[101]))
	ap = int32(*(*uint16)(unsafe.Add(a, uint32(ao+j*12))))
	k = base.I64_extend_i32_u(ap)
	goto h
y:
	O = N
	goto z
A:
	P = N
	goto B
}
func Fn2617(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var N, g, d, O, P, Q, c, R, o, p, e, S, T, U, h, V int32
	var i, q, r, s, t, u, W, j, X, v, w, Y, Z, x, aa, y int32
	var z, ab, ac, ad, A, B, ae, k, af, ag, ah, l, ai, aj, C, ak int32
	var al, am, an, D, ao, E, F, ap, aq int32
	var b float64
	var n, G, H, I, J, f, K, ar, L, as, at, au, av, aw int64
	_ = R
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	g = N + l1
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	O = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(O) <= uint32(d) {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = P
i:
	b = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = n + -1
	if 3 < uint64(G) {
		goto c
	}
	switch base.I32_wrap_i64(G) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto j
	}
	H = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(H) {
		goto k
	}
	I = H
l:
	f = I
e:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	t = d + 1
	*(*int32)(unsafe.Add(a, uint32(s+l1))) = t
	u = d << 3
	if f == 0 {
		goto m
	}
	K = f
n:
	*(*int64)(unsafe.Add(a, uint32(s+c+u))) = K
	if uint32(base.I32_wrap_i64(n)) < 3 {
		goto b
	}
	if c == l1+16 {
		goto o
	}
	W = 0
	j = *(*int32)(unsafe.Add(a, _consts[4]))
	if j == W {
		goto a
	}
	if c&15 != 0 {
		goto d
	}
	if uint32(c) < uint32(j) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	v = int32(uint32(c) >> 5)
	w = X + v&134217472 + v&224
	ar = *(*int64)(unsafe.Add(a, uint32(w)))
	L = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(c)>>4))) % 64)
	if ar&L == 0 {
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if as&L != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(c+u)>>9)))) = uint8(Z)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(t)
	return
h:
	Q = Fn2608(m, l1, d+1)
	a = m.M
	c = Q
	goto i
c:
	f = n<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto e
j:
	if base.F64_ge(b, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto c
	}
p:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto f
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto f
	}
	r = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
q:
	f = base.I64_extend_i32_u(r) | -2212217395085312
	goto e
k:
	I = 9221120237041090560
	goto l
f:
	R = 0
	o = 4
	p = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(S) <= uint32(e) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = e + p
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(e)>>4)))) = uint8(o)
	h = e
s:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + V
	J = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = J
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(b, float64(0))
	if uint64(J) < 4294967296 {
		goto t
	}
	q = 2
u:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = q
	r = h
	goto q
r:
	U = Fn2534(m, p, o)
	a = m.M
	h = U
	goto s
t:
	q = 1
	goto u
m:
	K = -2243003720663040
	goto n
o:
	an = 0
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	if D == an {
		goto b
	}
	if uint32(l1) < uint32(D) {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	E = int32(uint32(l1) >> 5)
	F = ao + E&134217472 + E&224
	av = *(*int64)(unsafe.Add(a, uint32(F)))
	aw = *(*int64)(unsafe.Add(a, uint32(F)+16))
	if av&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l1)>>4)))%64))&(aw^-1) == 0 {
		goto b
	}
v:
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	aq = 1
	*(*uint8)(unsafe.Add(a, uint32(ap+int32(uint32(l1)>>9)))) = uint8(aq)
	goto b
a:
	goto b
d:
	if l1 == 0 {
		goto a
	}
	x = int32(uint32(l1) >> 4)
	if uint32(l1) < uint32(j) {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	y = int32(uint32(l1) >> 5)
	z = aa + y&134217472 + y&224
	at = *(*int64)(unsafe.Add(a, uint32(z)))
	au = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if at&(int64(1)<<(uint(base.I64_extend_i32_u(x))%64))&(au^-1) == 0 {
		goto x
	}
w:
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(ab+int32(uint32(l1)>>9)))) = uint8(ac)
x:
	ad = *(*int32)(unsafe.Add(a, _consts[11]))
	A = ad + x
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if B == 72 {
		goto a
	}
	if B == 246 {
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, _consts[99]))
	k = int32(uint32(l1) >> 13)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+k))))
	switch af + -1 {
	case 0:
		goto y
	case 1:
		goto z
	default:
		goto a
	}
g:
	am = 72
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(am)
	goto a
z:
	if l1&8191 != 0 {
		goto a
	}
	goto g
y:
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[101]))
	l = ah + k*12
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l)+2)))
	if ai&8 == ag {
		C = k
		goto A
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l)+8))
	C = aj
A:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	al = base.I32_rem_u_s(l1-C<<13, ak)
	if al == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn2622(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ax, t, c, K, u, ay, v, az, b, L, j, N, aA, f, h, aB int32
	var aC, aD, w, aE, k, x, d, aF, aG, aH, O, P, Q, aI, aJ, l int32
	var aK, aL, aM, aN, R, S, y, n, aO, aP, aQ, g, i, aR, aS, aT int32
	var z, aU, o, A, e, aV, aW, aX, T, U, V, aY, aZ, p, a0, a1 int32
	var a2, a3, q, a4, B, W, a5, a6, a7, a8, X, Y, a9, Z, aa, ba int32
	var bb, bc, ab, ac, bd, C, be, bf, bg, D, bh, bi, ad, bj, bk, bl int32
	var bm, bn int32
	var bo float64
	var bp, bq, ae, E, br, bs, af, ag, F, ah, G, ai, aj, r, ak, al int64
	var am, bt, bu, bv, an, H, bw, bx, ao, ap, I, aq, J, ar, as, s int64
	var at, au, av, by, bz, bA, aw int64
	_, _, _, _, _, _ = aC, aK, aN, aS, a0, a3
	ax = m.G0
	t = ax - 16
	m.G0 = t
	bo = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bo)
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = c
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	u = K + c
	ay = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(K+ay)+8))
	az = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if az != 0 {
		goto a
	}
	if v != 0 {
		goto h
	}
	b = 195
i:
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	j = L << (uint(v) % 32)
	N = int32(int64(j) + int64(int32(4)))
	if uint32(N) < 8193 {
		goto j
	}
	aA = m.G0
	f = aA - 32
	m.G0 = f
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	if aB != 0 {
		goto k
	}
	Fn2536(m)
	a = m.M
	goto e
a:
	if v != 0 {
		goto l
	}
	aw = 195
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	bm = *(*int32)(unsafe.Add(a, _consts[1]))
	bn = *(*int32)(unsafe.Add(a, uint32(bm+c)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(bn)
	m.G0 = t + 16
	return
h:
	b = 67
	goto i
d:
	a4 = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	W = B + q
	*(*int32)(unsafe.Add(a, uint32(W))) = L
	if j == a4 {
		goto n
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(B+c)+4))
	base.MemoryCopy(m, W+4, B+a5+12, j)
n:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(a7+c)+8)) = q
	if c == a6 {
		goto a
	}
	a8 = 0
	X = *(*int32)(unsafe.Add(a, _consts[4]))
	if X == a8 {
		goto a
	}
	Y = int32(uint32(c) >> 4)
	if uint32(c) < uint32(X) {
		goto o
	}
	a9 = *(*int32)(unsafe.Add(a, _consts[5]))
	Z = int32(uint32(c) >> 5)
	aa = a9 + Z&134217472 + Z&224
	bz = *(*int64)(unsafe.Add(a, uint32(aa)))
	bA = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	if bz&(int64(1)<<(uint(base.I64_extend_i32_u(Y))%64))&(bA^-1) == 0 {
		goto p
	}
o:
	ba = *(*int32)(unsafe.Add(a, _consts[6]))
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(c)>>9)))) = uint8(bb)
p:
	bc = *(*int32)(unsafe.Add(a, _consts[11]))
	ab = bc + Y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	if ac == 58 {
		goto a
	}
	if ac == 246 {
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, _consts[99]))
	C = int32(uint32(c) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+C))))
	switch be + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
		goto a
	}
j:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(int32(int64(j)+int64(int32(11))))>>3))+uint32(_consts[86]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[8]))))
	y = R * 12
	n = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9])))
	aO = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[10])))
	if uint32(aO) <= uint32(n) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[9]))) = n + S
	aP = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aP+int32(uint32(n)>>4)))) = uint8(b)
	q = n
	goto d
t:
	q = l
	goto d
u:
	aK = 0
	aL = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aL
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	bt = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bt) >> 20)
	aM = *(*int32)(unsafe.Add(a, _consts[89]))
	aN = Fn2506(m, aM, 33561962, f)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = f + 32
	goto t
v:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9]))) = d + k
	aG = 0
	aH = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == 250 {
		goto w
	}
	O = aG
x:
	if uint32(b) < 196 {
		goto y
	}
	P = O
z:
	if b != 0 {
		goto A
	}
	Q = -2
B:
	*(*uint8)(unsafe.Add(a, uint32(aH+int32(uint32(d)>>4)))) = uint8(Q)
	if b != 0 {
		l = d
		goto b
	}
	if k == 0 {
		l = d
		goto b
	}
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aJ+d, aI, k)
	l = d
	goto b
k:
	aC = 0
	bp = *(*int64)(unsafe.Add(a, _consts[90]))
	bq = *(*int64)(unsafe.Add(a, _consts[91]))
	ae = bp + bq
	E = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	br = *(*int64)(unsafe.Add(a, _consts[93]))
	if br < 51 {
		G = E
		goto C
	}
	bs = *(*int64)(unsafe.Add(a, _consts[94]))
	af = bs << 1
	ag = 134217728
	if af < ag {
		goto D
	}
	F = ag
E:
	if E < F {
		goto F
	}
	ah = E
G:
	G = ah
C:
	ai = 134217728
	aj = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(aj) < uint64(ai) {
		goto H
	}
	r = 0
I:
	ak = 1048576
	if uint64(ak) < uint64(r) {
		goto J
	}
	al = ak
K:
	if uint64(r) < uint64(G) {
		goto L
	}
	am = G
M:
	if ae < am {
		goto N
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, ae)
	a = m.M
N:
	if uint32(h) < 8193 {
		goto O
	}
	aD = Fn2556(m, h, b)
	a = m.M
	l = aD
	goto b
D:
	F = af
	goto E
F:
	ah = F
	goto G
H:
	r = int64(uint64(ai-aj) >> 2)
	goto I
J:
	al = r
	goto K
L:
	am = al
	goto M
O:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[86]))))
	aE = Fn2554(m, w)
	a = m.M
	if aE == 0 {
		goto u
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[8]))))
	x = w * 12
	d = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[9])))
	aF = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[10])))
	if uint32(aF) <= uint32(d) {
		h = k
		goto e
	}
	goto v
w:
	O = b
	goto x
y:
	P = b
	goto z
A:
	Q = P
	goto B
s:
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	i = S
f:
	aR = *(*int32)(unsafe.Add(a, _consts[4]))
	if aR != 0 {
		goto P
	}
	Fn2536(m)
	a = m.M
	goto f
Q:
	q = p
	goto d
R:
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[87]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = a1
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	by = *(*int64)(unsafe.Add(a, _consts[88]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(by) >> 20)
	a2 = *(*int32)(unsafe.Add(a, _consts[89]))
	a3 = Fn2506(m, a2, 33561962, g)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9]))) = e + o
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == 250 {
		goto T
	}
	T = aW
U:
	if uint32(b) < 196 {
		goto V
	}
	U = T
W:
	if b != 0 {
		goto X
	}
	V = -2
Y:
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(e)>>4)))) = uint8(V)
	if b != 0 {
		p = e
		goto c
	}
	if o == 0 {
		p = e
		goto c
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aZ+e, aY, o)
	p = e
	goto c
P:
	aS = 0
	bu = *(*int64)(unsafe.Add(a, _consts[90]))
	bv = *(*int64)(unsafe.Add(a, _consts[91]))
	an = bu + bv
	H = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	bw = *(*int64)(unsafe.Add(a, _consts[93]))
	if bw < 51 {
		J = H
		goto Z
	}
	bx = *(*int64)(unsafe.Add(a, _consts[94]))
	ao = bx << 1
	ap = 134217728
	if ao < ap {
		goto aa
	}
	I = ap
ab:
	if H < I {
		goto ac
	}
	aq = H
ad:
	J = aq
Z:
	ar = 134217728
	as = int64(*(*uint32)(unsafe.Add(a, _consts[87])))
	if uint64(as) < uint64(ar) {
		goto ae
	}
	s = 0
af:
	at = 1048576
	if uint64(at) < uint64(s) {
		goto ag
	}
	au = at
ah:
	if uint64(s) < uint64(J) {
		goto ai
	}
	av = J
aj:
	if an < av {
		goto ak
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = 0
	Fn2555(m, an)
	a = m.M
ak:
	if uint32(i) < 8193 {
		goto al
	}
	aT = Fn2556(m, i, b)
	a = m.M
	p = aT
	goto c
aa:
	I = ao
	goto ab
ac:
	aq = I
	goto ad
ae:
	s = int64(uint64(ar-as) >> 2)
	goto af
ag:
	au = s
	goto ah
ai:
	av = au
	goto aj
al:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[86]))))
	aU = Fn2554(m, z)
	a = m.M
	if aU == 0 {
		goto R
	}
	o = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[8]))))
	A = z * 12
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[9])))
	aV = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[10])))
	if uint32(aV) <= uint32(e) {
		i = o
		goto f
	}
	goto S
T:
	T = b
	goto U
V:
	U = b
	goto W
X:
	V = U
	goto Y
g:
	bl = 58
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(bl)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	bf = 0
	bg = *(*int32)(unsafe.Add(a, _consts[101]))
	D = bg + C*12
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	if bh&8 == bf {
		ad = C
		goto am
	}
	bi = *(*int32)(unsafe.Add(a, uint32(D)+8))
	ad = bi
am:
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	bk = base.I32_rem_u_s(c-ad<<13, bj)
	if bk == 0 {
		goto g
	}
	goto a
l:
	aw = 67
	goto m
}
func Fn2645(m *base.Module, l0 int32) {
	a := m.M
	var f, g, j, d, k, l, n, b, e, o, c, p, q int32
	var h, i int64
	_ = j
	f = 32
	g = int32(*(*uint16)(unsafe.Add(a, _consts[172])))
	j = 24
	d = *(*int32)(unsafe.Add(a, _consts[173]))
	k = *(*int32)(unsafe.Add(a, _consts[174]))
	if uint32(k) <= uint32(d) {
		n = Fn2534(m, g, f)
		a = m.M
		b = n
	} else {
		*(*int32)(unsafe.Add(a, _consts[173])) = d + g
		l = *(*int32)(unsafe.Add(a, _consts[11]))
		*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(d)>>4)))) = uint8(f)
		b = d
	}
	e = 0
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = b + o
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(e)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	i = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(c))) = i
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(b+p)+33)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 32
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(b)
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(b+q)+34)) = uint8(e)
	return
}
func Fn2647(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, i, c, b, j, y, k, l, z, n, o, A, B, C, p, D int32
	var E, d, F, G, H, e, I, J, q, K, L, N, O, P, Q, r int32
	var s, R, t, u, S, T, U, v, w, V, f, W, X, Y, g, Z int32
	var aa, x, ab, ac, ad int32
	var ae, af, ag, ah int64
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + l0
	if l2 != 0 {
		goto e
	}
	c = 12
f:
	b = *(*int32)(unsafe.Add(a, uint32(i+c)))
	if b != 0 {
		goto g
	}
	if l2 != 0 {
		goto h
	}
	j = 8
i:
	*(*int32)(unsafe.Add(a, uint32(i+j))) = l1
b:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+l0+c))) = l1
	if l0 == O {
		goto a
	}
	Q = 0
	r = *(*int32)(unsafe.Add(a, _consts[4]))
	if r == Q {
		goto a
	}
	s = int32(uint32(l0) >> 4)
	if uint32(l0) < uint32(r) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	t = int32(uint32(l0) >> 5)
	u = R + t&134217472 + t&224
	ag = *(*int64)(unsafe.Add(a, uint32(u)))
	ah = *(*int64)(unsafe.Add(a, uint32(u)+16))
	if ag&(int64(1)<<(uint(base.I64_extend_i32_u(s))%64))&(ah^-1) == 0 {
		goto k
	}
j:
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(l0)>>9)))) = uint8(T)
k:
	U = *(*int32)(unsafe.Add(a, _consts[11]))
	v = U + s
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if w == 32 {
		goto a
	}
	if w == 246 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, _consts[99]))
	f = int32(uint32(l0) >> 13)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+f))))
	switch W + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	return
g:
	*(*int32)(unsafe.Add(a, uint32(h+b)+24)) = l1
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k == y {
		goto b
	}
	l = int32(uint32(b) >> 4)
	if uint32(b) < uint32(k) {
		goto n
	}
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	n = int32(uint32(b) >> 5)
	o = z + n&134217472 + n&224
	ae = *(*int64)(unsafe.Add(a, uint32(o)))
	af = *(*int64)(unsafe.Add(a, uint32(o)+16))
	if ae&(int64(1)<<(uint(base.I64_extend_i32_u(l))%64))&(af^-1) == 0 {
		goto o
	}
n:
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(b)>>9)))) = uint8(B)
o:
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	p = C + l
	D = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	switch D + -246 {
	case 0, 2:
		goto b
	default:
	}
	E = *(*int32)(unsafe.Add(a, _consts[99]))
	d = int32(uint32(b) >> 13)
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E+d))))
	switch F + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
		goto b
	}
e:
	c = 20
	goto f
h:
	j = 16
	goto i
c:
	N = 248
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(N)
	goto b
q:
	if b&8191 != 0 {
		goto b
	}
	goto c
p:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[101]))
	e = H + d*12
	I = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if I&8 == G {
		q = d
		goto r
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+8))
	q = J
r:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	L = base.I32_rem_u_s(b-q<<13, K)
	if L == 0 {
		goto c
	}
	goto b
d:
	ad = 32
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(ad)
	goto a
m:
	if l0&8191 != 0 {
		goto a
	}
	goto d
l:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[101]))
	g = Y + f*12
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if Z&8 == X {
		x = f
		goto s
	}
	aa = *(*int32)(unsafe.Add(a, uint32(g)+8))
	x = aa
s:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	ac = base.I32_rem_u_s(l0-x<<13, ab)
	if ac == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn2648(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aI, c, aJ, aK, b, aL, aM, H, d, aN, I, aO, J, K, aP, L int32
	var N, aQ, aR, aS, O, aT, aU, q, aV, aW, aX, r, aY, aZ, P, a0 int32
	var a1, a2, a3, e, Q, a4, a5, a6, n, j, R, h, S, k, T, i int32
	var s, o, l, a7, U, a8, a9, ba, t, u, v, V, w, bb, W, X int32
	var bc, Y, Z, aa, ab, bd, be, bf, x, ac, ad, ae, f, bg, af, ag int32
	var bh, ah, ai, bi, bj, bk, aj, bl, bm, y, bn, bo, bp, z, bq, br int32
	var ak, bs, bt, bu, bv, bw, bx, al, am, by, an, ao, bz, bA, bB, ap int32
	var aq, bC, A, bD, bE, bF, B, bG, bH, ar, bI, bJ, bK, C, as, at int32
	var au, g, bL, av, aw, bM, ax, ay, bN, bO, bP, az, bQ, bR, D, bS int32
	var bT, bU, E, bV, bW, aA, bX, bY, bZ, b0, b1, b2, aB, aC, b3, aD int32
	var aE, b4, b5, b6, aF, aG, b7, F, b8, b9, ca, G, cb, cc, aH, cd int32
	var ce, cf, cg, p, ch, ci int32
	var cj, ck, cl, cm, cn, co, cp, cq, cr, cs, ct, cu, cv, cw, cx, cy int64
	var cz, cA int64
	var cB float64
	_, _, _, _ = a3, a4, bd, ci
	aI = m.G0
	c = aI - 48
	m.G0 = c
	cj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if cj != 32 {
		goto m
	}
	aJ = 0
	aK = *(*int32)(unsafe.Add(a, _consts[1]))
	cB = *(*float64)(unsafe.Add(a, uint32(l0)))
	b = base.I32_trunc_sat_f64_u(cB)
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(aK+b)+34)) = uint8(aL)
	aM = *(*int32)(unsafe.Add(a, _consts[1]))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(aM+b)+32)))
	if H == aJ {
		goto n
	}
	ck = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ck
	cl = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cl
	d = Fn2646(m, l1, c+32, base.B2i32(H == 2))
	a = m.M
	aN = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	cm = *(*int64)(unsafe.Add(a, uint32(I+b)))
	*(*int64)(unsafe.Add(a, uint32(d+I)+16)) = cm
	if d == aN {
		goto c
	}
	aO = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	if J == aO {
		goto c
	}
	K = int32(uint32(d) >> 4)
	if uint32(d) < uint32(J) {
		goto o
	}
	aP = *(*int32)(unsafe.Add(a, _consts[5]))
	L = int32(uint32(d) >> 5)
	N = aP + L&134217472 + L&224
	cn = *(*int64)(unsafe.Add(a, uint32(N)))
	co = *(*int64)(unsafe.Add(a, uint32(N)+16))
	if cn&(int64(1)<<(uint(base.I64_extend_i32_u(K))%64))&(co^-1) == 0 {
		goto p
	}
o:
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	aR = 1
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(d)>>9)))) = uint8(aR)
p:
	aS = *(*int32)(unsafe.Add(a, _consts[11]))
	O = aS + K
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	switch aT + -246 {
	case 0, 2:
		goto c
	default:
	}
	aU = *(*int32)(unsafe.Add(a, _consts[99]))
	q = int32(uint32(d) >> 13)
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(aU+q))))
	switch aV + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
c:
	if d == 0 {
		goto f
	}
	a3 = 0
	e = *(*int32)(unsafe.Add(a, _consts[175]))
	Q = *(*int32)(unsafe.Add(a, _consts[176]))
	if e == Q {
		goto s
	}
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[177]))
	a6 = *(*int32)(unsafe.Add(a, _consts[178]))
	Y = e
	Z = Q
	aa = a5
	ab = a6
t:
	*(*int32)(unsafe.Add(a, uint32(ab+(Z+-1)&(Y+aa)<<2))) = d
	bd = 0
	be = *(*int32)(unsafe.Add(a, _consts[175]))
	*(*int32)(unsafe.Add(a, _consts[175])) = be + 1
f:
	m.G0 = c + 48
	return
m:
	cg = m.G0
	p = cg - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 33561608
	*(*int32)(unsafe.Add(a, uint32(p))) = 33561786
	ch = *(*int32)(unsafe.Add(a, _consts[89]))
	ci = Fn2506(m, ch, 33561804, p)
	a = m.M
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	cp = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = cp
	cq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cq
	bf = 0
	x = Fn2646(m, l1, c+16, bf)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = ac + b
	ae = 12
	f = *(*int32)(unsafe.Add(a, uint32(ad+ae)))
	if f != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ad+8))) = x
d:
	bv = 0
	bw = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(bw+b+ae))) = x
	if b == bv {
		goto b
	}
	bx = 0
	al = *(*int32)(unsafe.Add(a, _consts[4]))
	if al == bx {
		goto b
	}
	am = int32(uint32(b) >> 4)
	if uint32(b) < uint32(al) {
		goto v
	}
	by = *(*int32)(unsafe.Add(a, _consts[5]))
	an = int32(uint32(b) >> 5)
	ao = by + an&134217472 + an&224
	ct = *(*int64)(unsafe.Add(a, uint32(ao)))
	cu = *(*int64)(unsafe.Add(a, uint32(ao)+16))
	if ct&(int64(1)<<(uint(base.I64_extend_i32_u(am))%64))&(cu^-1) == 0 {
		goto w
	}
v:
	bz = *(*int32)(unsafe.Add(a, _consts[6]))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(b)>>9)))) = uint8(bA)
w:
	bB = *(*int32)(unsafe.Add(a, _consts[11]))
	ap = bB + am
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if aq == 32 {
		goto b
	}
	if aq == 246 {
		goto b
	}
	bC = *(*int32)(unsafe.Add(a, _consts[99]))
	A = int32(uint32(b) >> 13)
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC+A))))
	switch bD + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
b:
	cv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cv
	cw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = cw
	C = Fn2646(m, l1, c, 1)
	a = m.M
	as = *(*int32)(unsafe.Add(a, _consts[1]))
	at = as + b
	au = 20
	g = *(*int32)(unsafe.Add(a, uint32(at+au)))
	if g != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(at+16))) = C
e:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(b1+b+au))) = C
	if b == b0 {
		goto a
	}
	b2 = 0
	aB = *(*int32)(unsafe.Add(a, _consts[4]))
	if aB == b2 {
		goto a
	}
	aC = int32(uint32(b) >> 4)
	if uint32(b) < uint32(aB) {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = int32(uint32(b) >> 5)
	aE = b3 + aD&134217472 + aD&224
	cz = *(*int64)(unsafe.Add(a, uint32(aE)))
	cA = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	if cz&(int64(1)<<(uint(base.I64_extend_i32_u(aC))%64))&(cA^-1) == 0 {
		goto B
	}
A:
	b4 = *(*int32)(unsafe.Add(a, _consts[6]))
	b5 = 1
	*(*uint8)(unsafe.Add(a, uint32(b4+int32(uint32(b)>>9)))) = uint8(b5)
B:
	b6 = *(*int32)(unsafe.Add(a, _consts[11]))
	aF = b6 + aC
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	if aG == 32 {
		goto a
	}
	if aG == 246 {
		goto a
	}
	b7 = *(*int32)(unsafe.Add(a, _consts[99]))
	F = int32(uint32(b) >> 13)
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(b7+F))))
	switch b8 + -1 {
	case 0:
		goto C
	case 1:
		goto D
	default:
	}
a:
	goto f
g:
	a2 = 248
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(a2)
	goto c
r:
	if d&8191 != 0 {
		goto c
	}
	goto g
q:
	aW = 0
	aX = *(*int32)(unsafe.Add(a, _consts[101]))
	r = aX + q*12
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	if aY&8 == aW {
		P = q
		goto E
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	P = aZ
E:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	a1 = base.I32_rem_u_s(d-P<<13, a0)
	if a1 == 0 {
		goto g
	}
	goto c
F:
	Fn1334(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if e != 0 {
		goto G
	}
	n = 64
H:
	j = Fn928(m, n<<2)
	a = m.M
	if j == 0 {
		goto F
	}
	R = 0
	h = *(*int32)(unsafe.Add(a, _consts[178]))
	if e == R {
		goto h
	}
	S = e & 3
	k = e + -1
	T = *(*int32)(unsafe.Add(a, _consts[177]))
	if uint32(e) < 4 {
		u = R
		goto I
	}
	i = j
	s = 0
J:
	o = T + s
	l = 2
	a7 = *(*int32)(unsafe.Add(a, uint32(h+o&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i))) = a7
	U = 4
	a8 = *(*int32)(unsafe.Add(a, uint32(h+(o+1)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+U))) = a8
	a9 = *(*int32)(unsafe.Add(a, uint32(h+(o+l)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+8))) = a9
	ba = *(*int32)(unsafe.Add(a, uint32(h+(o+3)&k<<(uint(l)%32))))
	*(*int32)(unsafe.Add(a, uint32(i+12))) = ba
	t = s + U
	if e&-4 != t {
		i = i + 16
		s = t
		goto J
	}
	if S == 0 {
		goto h
	}
	u = t
I:
	v = u + T
	V = S
	w = j + u<<2
K:
	bb = *(*int32)(unsafe.Add(a, uint32(h+v&k<<2)))
	*(*int32)(unsafe.Add(a, uint32(w))) = bb
	W = V + -1
	if W != 0 {
		v = v + 1
		V = W
		w = w + 4
		goto K
	}
h:
	Fn930(m, h)
	a = m.M
	X = 0
	*(*int32)(unsafe.Add(a, _consts[176])) = n
	*(*int32)(unsafe.Add(a, _consts[178])) = j
	*(*int32)(unsafe.Add(a, _consts[177])) = X
	bc = *(*int32)(unsafe.Add(a, _consts[175]))
	Y = bc
	Z = n
	aa = X
	ab = j
	goto t
G:
	n = e << 1
	goto H
u:
	*(*int32)(unsafe.Add(a, uint32(ac+f)+24)) = x
	bg = 0
	af = *(*int32)(unsafe.Add(a, _consts[4]))
	if af == bg {
		goto d
	}
	ag = int32(uint32(f) >> 4)
	if uint32(f) < uint32(af) {
		goto L
	}
	bh = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = int32(uint32(f) >> 5)
	ai = bh + ah&134217472 + ah&224
	cr = *(*int64)(unsafe.Add(a, uint32(ai)))
	cs = *(*int64)(unsafe.Add(a, uint32(ai)+16))
	if cr&(int64(1)<<(uint(base.I64_extend_i32_u(ag))%64))&(cs^-1) == 0 {
		goto M
	}
L:
	bi = *(*int32)(unsafe.Add(a, _consts[6]))
	bj = 1
	*(*uint8)(unsafe.Add(a, uint32(bi+int32(uint32(f)>>9)))) = uint8(bj)
M:
	bk = *(*int32)(unsafe.Add(a, _consts[11]))
	aj = bk + ag
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch bl + -246 {
	case 0, 2:
		goto d
	default:
	}
	bm = *(*int32)(unsafe.Add(a, _consts[99]))
	y = int32(uint32(f) >> 13)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+y))))
	switch bn + -1 {
	case 0:
		goto N
	case 1:
		goto O
	default:
		goto d
	}
i:
	bu = 248
	*(*uint8)(unsafe.Add(a, uint32(aj))) = uint8(bu)
	goto d
O:
	if f&8191 != 0 {
		goto d
	}
	goto i
N:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[101]))
	z = bp + y*12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if bq&8 == bo {
		ak = y
		goto P
	}
	br = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ak = br
P:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bt = base.I32_rem_u_s(f-ak<<13, bs)
	if bt == 0 {
		goto i
	}
	goto d
j:
	bK = 32
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(bK)
	goto b
y:
	if b&8191 != 0 {
		goto b
	}
	goto j
x:
	bE = 0
	bF = *(*int32)(unsafe.Add(a, _consts[101]))
	B = bF + A*12
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	if bG&8 == bE {
		ar = A
		goto Q
	}
	bH = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ar = bH
Q:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	bJ = base.I32_rem_u_s(b-ar<<13, bI)
	if bJ == 0 {
		goto j
	}
	goto b
z:
	*(*int32)(unsafe.Add(a, uint32(as+g)+24)) = C
	bL = 0
	av = *(*int32)(unsafe.Add(a, _consts[4]))
	if av == bL {
		goto e
	}
	aw = int32(uint32(g) >> 4)
	if uint32(g) < uint32(av) {
		goto R
	}
	bM = *(*int32)(unsafe.Add(a, _consts[5]))
	ax = int32(uint32(g) >> 5)
	ay = bM + ax&134217472 + ax&224
	cx = *(*int64)(unsafe.Add(a, uint32(ay)))
	cy = *(*int64)(unsafe.Add(a, uint32(ay)+16))
	if cx&(int64(1)<<(uint(base.I64_extend_i32_u(aw))%64))&(cy^-1) == 0 {
		goto S
	}
R:
	bN = *(*int32)(unsafe.Add(a, _consts[6]))
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(bN+int32(uint32(g)>>9)))) = uint8(bO)
S:
	bP = *(*int32)(unsafe.Add(a, _consts[11]))
	az = bP + aw
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	switch bQ + -246 {
	case 0, 2:
		goto e
	default:
	}
	bR = *(*int32)(unsafe.Add(a, _consts[99]))
	D = int32(uint32(g) >> 13)
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR+D))))
	switch bS + -1 {
	case 0:
		goto T
	case 1:
		goto U
	default:
		goto e
	}
k:
	bZ = 248
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bZ)
	goto e
U:
	if g&8191 != 0 {
		goto e
	}
	goto k
T:
	bT = 0
	bU = *(*int32)(unsafe.Add(a, _consts[101]))
	E = bU + D*12
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(E)+2)))
	if bV&8 == bT {
		aA = D
		goto V
	}
	bW = *(*int32)(unsafe.Add(a, uint32(E)+8))
	aA = bW
V:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	bY = base.I32_rem_u_s(g-aA<<13, bX)
	if bY == 0 {
		goto k
	}
	goto e
l:
	cf = 32
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(cf)
	goto a
D:
	if b&8191 != 0 {
		goto a
	}
	goto l
C:
	b9 = 0
	ca = *(*int32)(unsafe.Add(a, _consts[101]))
	G = ca + F*12
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if cb&8 == b9 {
		aH = F
		goto W
	}
	cc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aH = cc
W:
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	ce = base.I32_rem_u_s(b-aH<<13, cd)
	if ce == 0 {
		goto l
	}
	goto a
	goto a
}
func Fn2653(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, i, b, j, c, k, d, e, l, n, o, p int32
	var q, r, s, t, u, v int64
	_ = o
	f = 0
	g = m.G0
	m.G0 = g - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = 1
	h = *(*int32)(unsafe.Add(a, _consts[179]))
	*(*int32)(unsafe.Add(a, _consts[179])) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = h
	q = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = q
	r = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = r
	i = *(*int32)(unsafe.Add(a, _consts[182]))
	*(*int32)(unsafe.Add(a, uint32(l0)+156)) = i
	b = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if b == f {
		goto a
	}
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c == j {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[5]))
	d = int32(uint32(b) >> 5)
	e = k + d&134217472 + d&224
	s = *(*int64)(unsafe.Add(a, uint32(e)))
	t = *(*int64)(unsafe.Add(a, uint32(e)+16))
	if s&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(b)>>4)))%64))&(t^-1) == 0 {
		goto a
	}
b:
	l = *(*int32)(unsafe.Add(a, _consts[6]))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l+int32(uint32(b)>>9)))) = uint8(n)
a:
	o = 0
	u = *(*int64)(unsafe.Add(a, uint32(l0)+88))
	*(*int64)(unsafe.Add(a, _consts[181])) = u
	v = *(*int64)(unsafe.Add(a, uint32(l0)+80))
	*(*int64)(unsafe.Add(a, _consts[180])) = v
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	*(*int32)(unsafe.Add(a, _consts[182])) = p
	Fn2535(m, 33561638)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2662(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, l, I, n, J, K, L, g, N, O, o, P, Q, R, S, p int32
	var T, U, V, W, X, h, d, Y, q, r, e, Z, aa, ab, i, ac int32
	var j, s, t, ad, ae, af, f, ag, ah, ai, c, u, aj, ak, al, am int32
	var an, v, w, ao, ap, aq, x, y, ar, as, at, z, A, au, av, aw int32
	var ax, ay, B, az int32
	var b float64
	var C, D, E, F, G, k int64
	_, _, _, _, _, _ = I, L, O, Y, ad, aw
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[183]))
	if l == H {
		goto d
	}
	I = 0
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[183])) = n
	J = *(*int32)(unsafe.Add(a, _consts[188]))
	K = *(*int32)(unsafe.Add(a, uint32(J+n<<2)))
	d = K
e:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	C = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	D = C + -1
	if 3 < uint64(D) {
		goto a
	}
	switch base.I32_wrap_i64(D) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	E = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(E) {
		goto g
	}
	F = E
h:
	k = F
b:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(ae+d<<3))) = k
	af = *(*int32)(unsafe.Add(a, _consts[187]))
	f = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(af+d<<2))) = f
	if f < 1 {
		goto i
	}
	ag = *(*int32)(unsafe.Add(a, _consts[62]))
	if uint32(f) < uint32(ag) {
		goto j
	}
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[65]))
	c = f<<1 + 1024
	u = 3
	aj = Fn931(m, ai, c<<(uint(u)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[65])) = aj
	ak = *(*int32)(unsafe.Add(a, _consts[190]))
	al = Fn931(m, ak, c)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[190])) = al
	am = *(*int32)(unsafe.Add(a, _consts[191]))
	an = Fn931(m, am, c<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[191])) = an
	v = *(*int32)(unsafe.Add(a, _consts[62]))
	w = (c - v) << (uint(u) % 32)
	if w == ah {
		goto k
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[65]))
	base.MemoryFill(m, ap+v<<3, ao, w)
k:
	aq = 0
	x = *(*int32)(unsafe.Add(a, _consts[62]))
	y = c - x
	if y == aq {
		goto l
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[190]))
	base.MemoryFill(m, as+x, ar, y)
l:
	at = 0
	z = *(*int32)(unsafe.Add(a, _consts[62]))
	A = (c - z) << 2
	if A == at {
		goto m
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[191]))
	base.MemoryFill(m, av+z<<2, au, A)
m:
	*(*int32)(unsafe.Add(a, _consts[62])) = c
j:
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[191]))
	ay = *(*int32)(unsafe.Add(a, _consts[189]))
	B = ax + ay<<2
	az = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = az + 1
i:
	return d
d:
	L = 0
	g = *(*int32)(unsafe.Add(a, _consts[184]))
	N = *(*int32)(unsafe.Add(a, _consts[185]))
	if g != N {
		h = g
		goto n
	}
	O = 0
	o = g<<1 + 256
	*(*int32)(unsafe.Add(a, _consts[185])) = o
	P = *(*int32)(unsafe.Add(a, _consts[186]))
	Q = Fn931(m, P, o<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[186])) = Q
	R = *(*int32)(unsafe.Add(a, _consts[187]))
	S = *(*int32)(unsafe.Add(a, _consts[185]))
	p = 2
	T = Fn931(m, R, S<<(uint(p)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[187])) = T
	U = *(*int32)(unsafe.Add(a, _consts[188]))
	V = *(*int32)(unsafe.Add(a, _consts[185]))
	W = Fn931(m, U, V<<(uint(p)%32))
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[188])) = W
	X = *(*int32)(unsafe.Add(a, _consts[184]))
	h = X
n:
	*(*int32)(unsafe.Add(a, _consts[184])) = h + 1
	d = h
	goto e
a:
	k = C<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto o
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
o:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
p:
	k = base.I64_extend_i32_u(t) | -2212217395085312
	goto b
g:
	F = 9221120237041090560
	goto h
c:
	Y = 0
	q = 4
	r = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	e = *(*int32)(unsafe.Add(a, _consts[9]))
	Z = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(Z) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = e + r
	aa = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(aa+int32(uint32(e)>>4)))) = uint8(q)
	i = e
r:
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	j = i + ac
	G = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(b, float64(0))
	if uint64(G) < 4294967296 {
		goto s
	}
	s = 2
t:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = s
	t = i
	goto p
q:
	ab = Fn2534(m, r, q)
	a = m.M
	i = ab
	goto r
s:
	s = 1
	goto t
}
func Fn2664(m *base.Module, l0 int32) {
	a := m.M
	var E, l, F, n, G, H, c, I, J, o, e, K, L, N, O, P int32
	var f, g, Q, p, q, d, R, S, T, h, U, i, r, s, V, W int32
	var t, j, X, Y, u, v, Z, w, x, y, aa, ab int32
	var b float64
	var z, A, B, C, D, k int64
	_, _, _, _, _, _, _ = F, I, L, Q, V, Y, aa
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[192]))
	if l == E {
		goto d
	}
	F = 0
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[192])) = n
	G = *(*int32)(unsafe.Add(a, _consts[195]))
	H = *(*int32)(unsafe.Add(a, uint32(G+n<<2)))
	g = H
e:
	b = *(*float64)(unsafe.Add(a, uint32(l0)))
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	A = z + -1
	if 3 < uint64(A) {
		goto a
	}
	switch base.I32_wrap_i64(A) {
	default:
	case 1, 2:
		goto a
	case 3:
		goto f
	}
	B = base.I64_reinterpret_f64(b)
	if 18444492273895866367 < uint64(B) {
		goto g
	}
	C = B
h:
	k = C
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(W+g<<3))) = k
	t = *(*int32)(unsafe.Add(a, _consts[196]))
	j = *(*int32)(unsafe.Add(a, _consts[197]))
	X = *(*int32)(unsafe.Add(a, _consts[198]))
	if j != X {
		w = t
		x = j
		goto i
	}
	Y = 0
	u = j<<1 + 64
	*(*int32)(unsafe.Add(a, _consts[198])) = u
	v = Fn931(m, t, u<<4)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[196])) = v
	Z = *(*int32)(unsafe.Add(a, _consts[197]))
	w = v
	x = Z
i:
	y = w + x<<4
	*(*int64)(unsafe.Add(a, uint32(y))) = 15
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, _consts[197])) = ab + 1
	*(*float64)(unsafe.Add(a, uint32(y)+8)) = base.F64_convert_i32_u(g)
	return
d:
	c = *(*int32)(unsafe.Add(a, _consts[193]))
	if c&(c+-1) != 0 {
		f = c
		goto j
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[194]))
	o = 1
	if c != 0 {
		goto k
	}
	e = o
l:
	K = Fn931(m, J, e<<3)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[194])) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[195]))
	O = Fn931(m, N, e<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[195])) = O
	P = *(*int32)(unsafe.Add(a, _consts[193]))
	f = P
j:
	*(*int32)(unsafe.Add(a, _consts[193])) = f + 1
	g = f
	goto e
k:
	e = c << (uint(o) % 32)
	goto l
a:
	k = z<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(b)) | -2251799813685248
	goto b
f:
	if base.F64_ge(b, float64(0)) == 0 {
		goto m
	}
	if base.F64_lt(b, float64(4.294967296e+09)) != 0 {
		goto a
	}
m:
	if base.F64_ge(b, float64(2.251799813685248e+15)) == 0 {
		goto c
	}
	if base.F64_lt(b, float64(2.251804108652544e+15)) == 0 {
		goto c
	}
	s = base.I32_trunc_sat_f64_u(base.F64_add(b, float64(-2.251799813685248e+15)))
n:
	k = base.I64_extend_i32_u(s) | -2212217395085312
	goto b
g:
	C = 9221120237041090560
	goto h
c:
	Q = 0
	p = 4
	q = int32(*(*uint16)(unsafe.Add(a, _consts[8])))
	d = *(*int32)(unsafe.Add(a, _consts[9]))
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	if uint32(R) <= uint32(d) {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = d + q
	S = *(*int32)(unsafe.Add(a, _consts[11]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(d)>>4)))) = uint8(p)
	h = d
p:
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + U
	D = base.I64_trunc_sat_f64_u(base.F64_abs(b))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(i))) = base.F64_lt(b, float64(0))
	if uint64(D) < 4294967296 {
		goto q
	}
	r = 2
r:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = r
	s = h
	goto n
o:
	T = Fn2534(m, q, p)
	a = m.M
	h = T
	goto p
q:
	r = 1
	goto r
}
func Fn2679(m *base.Module, l0 float64, l1 float64) float64 {
	var b, i, a, v, w, x, y, z, A, B, C, D, E, F, j, k int64
	var l, n, G, H, o, p, c, q, I, r, J int64
	var K, d, s, L, M, N, e, O, P, Q, R, t, f, g, S, T int32
	var u, U, V, h int32
	var W, X float64
	b = base.I64_reinterpret_f64(l1)
	i = b << 1
	if i == 0 {
		goto a
	}
	if base.F64_ne(l1, l1) != 0 {
		goto a
	}
	a = base.I64_reinterpret_f64(l0)
	K = 2047
	d = base.I32_wrap_i64(int64(uint64(a)>>52)) & K
	if d != K {
		goto f
	}
a:
	W = base.F64_mul(l0, l1)
	return base.F64_div(W, W)
f:
	v = a << 1
	if uint64(i) < uint64(v) {
		goto g
	}
	if v == i {
		goto h
	}
	X = l0
i:
	return X
g:
	s = base.I32_wrap_i64(int64(uint64(b)>>52)) & 2047
	if d != 0 {
		goto j
	}
	L = 0
	w = a << 12
	if w < 0 {
		e = L
		goto k
	}
	x = w
	M = L
l:
	N = M + -1
	y = x << 1
	if -1 < y {
		x = y
		M = N
		goto l
	}
	e = N
k:
	z = a << (uint(base.I64_extend_i32_u(1-e)) % 64)
	if s != 0 {
		B = z
		O = e
		goto b
	}
	C = z
	P = e
m:
	D = b << 12
	if 0 <= D {
		goto n
	}
	t = 0
o:
	j = b << (uint(base.I64_extend_i32_u(1-t)) % 64)
	k = C
	f = P
	g = t
p:
	if f <= g {
		o = k
		u = f
		goto c
	}
	l = k
	S = f
q:
	n = l - j
	if n <= -1 {
		G = l
		goto d
	}
	if n != 0 {
		G = n
		goto d
	}
	return base.F64_mul(l0, float64(0))
h:
	X = base.F64_mul(l0, float64(0))
	goto i
b:
	j = b&4503599627370495 | 4503599627370496
	k = B
	f = O
	g = s
	goto p
j:
	A = a&4503599627370495 | 4503599627370496
	if s == 0 {
		C = A
		P = d
		goto m
	}
	B = A
	O = d
	goto b
n:
	E = D
	Q = 0
r:
	R = Q + -1
	F = E << 1
	if -1 < F {
		E = F
		Q = R
		goto r
	}
	t = R
	goto o
c:
	p = o - j
	if p <= -1 {
		c = o
		goto e
	}
	if p != 0 {
		c = p
		goto e
	}
	return base.F64_mul(l0, float64(0))
s:
	o = H
	u = g
	goto c
d:
	H = G << 1
	T = S + -1
	if g < T {
		l = H
		S = T
		goto q
	}
	goto s
e:
	if 4503599627370495 < uint64(c) {
		r = c
		h = u
		goto t
	}
	q = c
	U = u
u:
	V = U + -1
	I = q << 1
	if uint64(q) < 2251799813685248 {
		q = I
		U = V
		goto u
	}
	r = I
	h = V
t:
	if h <= 0 {
		goto v
	}
	J = r + -4503599627370496 | base.I64_extend_i32_u(h)<<52
w:
	return base.F64_reinterpret_i64(J | a&int64(-9223372036854775807-1))
v:
	J = int64(uint64(r) >> (uint(base.I64_extend_i32_u(1-h)) % 64))
	goto w
}
