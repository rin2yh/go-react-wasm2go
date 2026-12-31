package p84

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p83"
	"math"
	"unsafe"
)

func Fn38(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, q, r, s, t, u, c, v, w, x, e, y, z, A int32
	var B, C, f, D, E, g, d, F, h, i, j, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, k int64
	var l, n, X, Y, o, Z float64
	p = m.G0
	b = p - 2304
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+192)) < 131073 {
		goto d
	}
	Fn1428(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = C
	Fn36(m, b+2288, l1, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(f+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
f:
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn480(m, b+2288, l1, b+32, b+16, b)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
h:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2304
	return
a:
	return
e:
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	X = *(*float64)(unsafe.Add(a, uint32(c)+3976))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = X
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3984)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	F = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = F
	Fn2476(m, b+2288, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(h)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = Y
	if uint32(base.I32_wrap_i64(h)) < 3 {
		goto i
	}
	Fn3725(m, l1)
	a = m.M
i:
	o = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4])))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = o
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = j
	if i != j {
		goto j
	}
	if base.F64_lt(o, float64(0)) != 0 {
		goto b
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn480(m, b+2288, l1, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn474(m, b+2288, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
g:
	if f == 0 {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	t = Fn3682(m, b+160)
	a = m.M
	if t == 0 {
		goto f
	}
	goto e
b:
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = uint8(e)
	Z = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[3])))
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = Z
	if uint32(e) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
	goto c
j:
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	w = Fn3802(m, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	if w != 1 {
		goto c
	}
	goto b
	goto b
}
func Fn71(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, v, d, w, x, e, y, z int32
	var c, f, A, B, g, C, D, h, E, F, i, j, G, H, k, I int64
	var J, l, K, L, n, N, O, o int64
	var p, q, P, Q float64
	r = m.G0
	a = r - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(s-(a+272)) < 131073 {
		goto d
	}
	Fn1428(m, a+272)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	Fn67(m, a+256, l1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(f+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+256))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
f:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
h:
	m.G0 = a + 2320
	return
a:
	return
e:
	d = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if d < 6 {
		goto b
	}
	P = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(P) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = g
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = D
	h = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = g
	Fn1766(m, a+240, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
i:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = i
	j = 4685023993755860992
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = i
	G = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = H
	Fn1711(m, a+224, a+80, a+64)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if e < 6 {
		goto c
	}
	Q = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Q) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = k
	I = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = J
	l = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = k
	Fn1766(m, a+208, a+48, a+32)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
j:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	N = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = O
	o = 4685025368145395712
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = o
	*(*int64)(unsafe.Add(b, uint32(a))) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = n
	Fn1711(m, l0, a+16, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
g:
	if f == 0 {
		goto f
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	v = Fn3682(m, a+128)
	b = m.M
	if v == 0 {
		goto f
	}
	goto e
b:
	E = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	goto i
c:
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = L
	goto j
}
func Fn86(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, g, d, f, v, w, x, y, h, z, A, B int32
	var C, D, i, E, F, G, H int32
	var e, c, I, J, K, L, j, N, O, P, Q, R, S, T, U, V int64
	var k, l, W, X, Y, Z, n int64
	var o, p, q, aa float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(f)
	if f == u {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn66(m, b+208, b+144, z, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2493(m, b+160, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aa = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn3808(m, b+160, b+32, 87728, 1149488)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2493(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn3696(m, 42, 88960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4680935459767975936
	goto e
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	B = Fn3682(m, b+80)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn87(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, g, d, f, v, w, x, y, h, z, A, B int32
	var C, D, i, E, F, G, H int32
	var e, c, I, J, K, L, j, N, O, P, Q, R, S, T, U, V int64
	var k, l, W, X, Y, Z, n int64
	var o, p, q, aa float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(f)
	if f == u {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn66(m, b+208, b+144, z, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2493(m, b+160, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aa = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn3808(m, b+160, b+32, 87728, 1149560)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2493(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn3696(m, 42, 88960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4680935459767975936
	goto e
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	B = Fn3682(m, b+80)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn88(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, g, d, f, v, w, x, y, h, z, A, B int32
	var C, D, i, E, F, G, H int32
	var e, c, I, J, K, L, j, N, O, P, Q, R, S, T, U, V int64
	var k, l, W, X, Y, Z, n int64
	var o, p, q, aa float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(f)
	if f == u {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn66(m, b+208, b+144, z, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2493(m, b+160, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aa = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn3808(m, b+160, b+32, 87728, 1149632)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2493(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn3696(m, 42, 88960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4680935459767975936
	goto e
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	B = Fn3682(m, b+80)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn89(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, g, d, f, v, w, x, y, h, z, A, B int32
	var C, D, i, E, F, G, H int32
	var e, c, I, J, K, L, j, N, O, P, Q, R, S, T, U, V int64
	var k, l, W, X, Y, Z, n int64
	var o, p, q, aa float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(f)
	if f == u {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn66(m, b+208, b+144, z, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2493(m, b+160, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aa = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn3808(m, b+160, b+32, 87728, 1149704)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2493(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn3696(m, 42, 88960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4680935459767975936
	goto e
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	B = Fn3682(m, b+80)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn90(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, g, d, f, v, w, x, y, h, z, A, B int32
	var C, D, i, E, F, G, H int32
	var e, c, I, J, K, L, j, N, O, P, Q, R, S, T, U, V int64
	var k, l, W, X, Y, Z, n int64
	var o, p, q, aa float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(f)
	if f == u {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn66(m, b+208, b+144, z, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2493(m, b+160, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aa = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn3808(m, b+160, b+32, 87728, 1149776)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2493(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn3696(m, 42, 88960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4680935459767975936
	goto e
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	B = Fn3682(m, b+80)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn91(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, g, d, f, v, w, x, y, h, z, A, B int32
	var C, D, i, E, F, G, H int32
	var e, c, I, J, K, L, j, N, O, P, Q, R, S, T, U, V int64
	var k, l, W, X, Y, Z, n int64
	var o, p, q, aa float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(f)
	if f == u {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn66(m, b+208, b+144, z, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2493(m, b+160, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aa = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn3808(m, b+160, b+32, 87728, 1149848)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2493(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn3696(m, 42, 88960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4680935459767975936
	goto e
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	B = Fn3682(m, b+80)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn92(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, s, t, u, g, d, f, v, w, x, y, h, z, A, B int32
	var C, D, i, E, F, G, H int32
	var e, c, I, J, K, L, j, N, O, P, Q, R, S, T, U, V int64
	var k, l, W, X, Y, Z, n int64
	var o, p, q, aa float64
	r = m.G0
	b = r - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	u = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	d = g + l1
	o = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = o
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = base.I64_extend_i32_u(f)
	if f == u {
		goto d
	}
	if f != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto d
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	h = x + y
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = w + 211
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = L
	Fn66(m, b+208, b+144, z, b+128, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(j+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+208))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto b
	}
e:
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2493(m, b+160, b+64, b+48)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	i = g + D
	T = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	aa = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aa
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn3808(m, b+160, b+32, 87728, 1151648)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	Fn2493(m, b+160, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
i:
	m.G0 = b + 2320
	return
a:
	return
d:
	Fn3696(m, 42, 88960)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4680935459767975936
	goto e
g:
	if j == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	B = Fn3682(m, b+80)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
h:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto i
}
func Fn101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, g, h, w, x, y, z, A, B, C, D, E int32
	var i, j, f, d, F, G, H, I, c, k, J, e, l, K int32
	var n, o, L, N, O, P, Q, R, S, T, U, V, W, X, p, q int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var r float64
	s = m.G0
	b = s - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	Fn909(m, b+224, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l1)
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + l1
	o = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	r = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = r
	if o != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(r) == 0 {
		goto d
	}
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn100(m, l0, l1, b+144, b+128, b+112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	m.G0 = b + 2288
	return
a:
	return
f:
	Fn3696(m, 42, 84208)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn909(m, b+160, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn3808(m, b+192, b+96, 148144, 1416032)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	Fn909(m, b+208, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Fn3808(m, b+160, b+80, 157256, 1416104)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	Fn3808(m, b+176, b+64, 157104, 1416176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if C == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn1560(m, b+160, b+48, 148144, b+32, 1416248, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	E = 3
	i = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[14]))))
	f = i * 12
	d = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15])))
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	if uint32(F) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))) = d + j
	G = *(*int32)(unsafe.Add(a, _consts[17]))
	H = 72
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(d)>>4)))) = uint8(H)
	c = d
h:
	k = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	e = J + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	Fn3770(m, c, 0, b+16)
	a = m.M
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn3770(m, c, 1, b)
	a = m.M
	l = g + c
	*(*int32)(unsafe.Add(a, uint32(l))) = 3
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = -2234207627640832
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(c)
	goto e
g:
	I = Fn3698(m, j, 72)
	a = m.M
	c = I
	goto h
}
func Fn194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, g, l, n, o, c, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B, d, e, f int32
	var C, D, E, F, h, i, G, H, I, J, j, K, L, N, O, P int64
	var Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad float64
	k = m.G0
	b = k - 4368
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+208) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+208)) < 131073 {
		goto b
	}
	Fn1428(m, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(l1)
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	p = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = uint8(p)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = 4681228479616778240
	Fn3725(m, l1)
	a = m.M
	if uint32(g) <= uint32(b+2320) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+2320)) < 131073 {
		goto c
	}
	Fn1428(m, b+2320)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	C = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	D = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	Fn3808(m, b+2304, b+176, 84800, 1416752)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	Fn3808(m, b+2288, b+160, 84816, 1416824)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = h
	i = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	G = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	Fn2465(m, b+2256, b+144, b+128, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Fn908(m, b+2320, l1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2320) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+2320)) < 131073 {
		goto d
	}
	Fn1428(m, b+2320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	Fn909(m, b+2304, l1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[12])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = ac
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	K = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn3808(m, b+2272, b+96, 148144, 1411712)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	Fn914(m, b+192, l1, b+80, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	ad = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ad) != 0) != 0 {
		f = d
		goto g
	}
e:
	f = b
g:
	Y = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
h:
	m.G0 = b + 4368
	return
a:
	return
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto h
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, f, g, n, q, r, o, h, E, F, G, H, c int32
	var I, s, i, t, J, K, L, N, u, v, w, p, j, O, P, Q int32
	var e, k, x, R, S, T int32
	var d, y, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, z, ag int64
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, A int64
	var l float64
	B = m.G0
	b = B - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l1
	l = *(*float64)(unsafe.Add(a, uint32(g)+3784))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3792)))
	y = base.I64_extend_i32_u(n)
	if n != 7 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = l
f:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	Fn3808(m, b+224, b+64, 84400, 1689632)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aq
	Fn2465(m, b+208, b+48, b+32, b+16)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2320
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = l
	if n != 72 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+base.I32_trunc_sat_f64_u(l))+12))
	if K == 0 {
		goto g
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn3808(m, b+240, b+176, 84400, 1396664)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn2465(m, b+208, b+160, b+144, b+128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
e:
	q = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[14]))))
	o = q * 12
	h = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	E = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if uint32(E) <= uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = h + r
	F = *(*int32)(unsafe.Add(a, _consts[17]))
	G = 72
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(h)>>4)))) = uint8(G)
	c = h
i:
	I = 0
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	i = s + c
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = I
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	t = c + 16
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	base.MemoryFill(m, s+t, int32(0), int32(32))
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	Fn3770(m, c, 0, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+c))) = 1
	*(*float64)(unsafe.Add(a, uint32(g)+3784)) = base.F64_convert_i32_u(c)
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(g)+3792)) = uint8(J)
	Fn3725(m, l1)
	a = m.M
	goto b
h:
	H = Fn3698(m, r, 72)
	a = m.M
	c = H
	goto i
g:
	u = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	v = 72
	w = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[14]))))
	p = u * 12
	j = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15])))
	O = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[16])))
	if uint32(O) <= uint32(j) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[15]))) = j + w
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(j)>>4)))) = uint8(v)
	e = j
k:
	k = f + e
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = e + 16
	x = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = af
	Fn3770(m, e, x, b+112)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(e)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	Fn1775(m, b+208, b+96, b+80)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto b
j:
	Q = Fn3698(m, w, v)
	a = m.M
	e = Q
	goto k
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, c, h, v, w, f, x, y, z, A int32
	var g, B, C, j, D, E, k, F, d, l, n, G, o int64
	var H, i, p, I, e, J, K float64
	_ = x
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+96)) < 131073 {
		goto g
	}
	Fn1428(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
g:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	Fn3808(m, b+2144, b+48, 5712, 1538216)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	c = u + l1
	j = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(c)+3728)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+3720)) = H
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto e
	}
	Fn3725(m, l1)
	a = m.M
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3728)))
	i = *(*float64)(unsafe.Add(a, uint32(c)+3720))
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto i
	}
	p = float64(0)
	if base.F64_gt(i, p)|base.F64_lt(i, p) == 1 {
		goto h
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2160
	return
c:
	return
f:
	J = *(*float64)(unsafe.Add(a, uint32(c)+3720))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = J
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3728)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	G = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	Fn3808(m, b+2144, b, 5712, 1538360)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto c
	}
	K = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	o = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*uint8)(unsafe.Add(a, uint32(c)+3728)) = uint8(o)
	*(*float64)(unsafe.Add(a, uint32(c)+3720)) = K
	if uint32(base.I32_wrap_i64(o)) < 3 {
		goto e
	}
	Fn3725(m, l1)
	a = m.M
	goto e
h:
	I = *(*float64)(unsafe.Add(a, uint32(c)+3720))
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3728)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	Fn3808(m, b+2144, b+16, 87488, 1538288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto c
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	d = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	if d != 1 {
		goto j
	}
	if base.F64_eq(e, float64(5)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(31)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(13)) != 0 {
		goto a
	}
	if base.F64_eq(e, float64(27)) != 0 {
		goto b
	}
	if base.F64_eq(e, float64(3)) != 0 {
		goto b
	}
	goto f
i:
	if h&255 == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	v = Fn3682(m, b+32)
	a = m.M
	if v == 0 {
		goto d
	}
	goto h
a:
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3744)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(c)+3736)) = 0
	goto d
b:
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3744)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+3736)) = 4607182418800017408
	goto d
j:
	f = base.I32_trunc_sat_f64_u(e)
	x = base.B2i32(base.I32_wrap_i64(d) != 1)
	if base.I32_wrap_i64(d) != 1 {
		goto k
	}
	if f == 5 {
		goto a
	}
k:
	if base.I32_wrap_i64(d) != 1 {
		goto l
	}
	if f == 31 {
		goto a
	}
l:
	if base.I32_wrap_i64(d) != 1 {
		goto m
	}
	if f == 13 {
		goto a
	}
m:
	if base.I32_wrap_i64(d) != 1 {
		goto n
	}
	if f == 27 {
		goto b
	}
n:
	if base.I32_wrap_i64(d) != 1 {
		goto f
	}
	if f != 3 {
		goto f
	}
	goto b
	goto b
}
func Fn246(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, g, v, w, h, x, y, z, A, B int32
	var c, C, D, E, F, i, G, H, I, J, K, L, j, f, N, O int64
	var P, Q, R, S, T int64
	var U, e, k, l, d, n, V, o, p, q, r float64
	s = m.G0
	b = s - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+176)) < 131073 {
		goto c
	}
	Fn1428(m, b+176)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	g = Fn3788(m, b+112, 166424, 3)
	a = m.M
	if g != 0 {
		goto f
	}
	e = base.F64_convert_i32_u(g)
g:
	k = float64(0)
	if base.F64_gt(e, k)|base.F64_lt(e, k) != 1 {
		d = e
		goto d
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn3808(m, b+160, b+80, 120832, 1544264)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	h = 0
	x = Fn3788(m, b+64, h, h)
	a = m.M
	if x != 0 {
		goto h
	}
	l = float64(1)
i:
	d = l
d:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = d
	n = float64(0)
	if base.F64_gt(d, n)|base.F64_lt(d, n) != 1 {
		goto j
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn3808(m, l0, b+48, 180032, 1544336)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.B2i32(j == 0) == 0 {
		goto k
	}
	o = float64(1)
l:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
j:
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	if 1 < uint64(f+-1) {
		goto m
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto e
	}
b:
	m.G0 = b + 2224
	return
a:
	return
f:
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	Fn3808(m, b+128, b+96, 120832, 1544192)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if base.B2i32(i == 0) != 0 {
		d = float64(0)
		goto d
	}
	U = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = base.F64_convert_i32_u(base.B2i32(i != 7) | base.B2i32(base.I32_trunc_sat_f64_u(U) != 0))
	goto g
h:
	l = float64(0)
	goto i
k:
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	o = base.F64_convert_i32_u(base.B2i32(j == 7) & base.B2i32(base.I32_trunc_sat_f64_u(V) == 0))
	goto l
e:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	Fn3808(m, b+144, b+16, 170160, 1544408)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	B = Fn3788(m, b, 93248, 4)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if B != 0 {
		goto n
	}
	r = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	goto b
m:
	if f == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	z = Fn3682(m, b+32)
	a = m.M
	if z == 0 {
		goto b
	}
	goto e
n:
	r = float64(0)
	goto o
}
func Fn304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, c, d, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B int32
	var e, f, C, D, g, h, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, i int64
	var j float64
	k = m.G0
	b = k - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+224)) < 131073 {
		goto b
	}
	Fn1428(m, b+224)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(l1)
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	c = o + l1
	d = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = uint8(d)
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = uint8(d)
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = f
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = f
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	Fn3808(m, b+160, b+144, 89776, 1391120)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = j
	h = g & 4294967295
	if h != 7 {
		goto c
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if q == 0 {
		goto e
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	Fn1560(m, b+208, b+48, 5336, b+32, 1391192, 1)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto f
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn1560(m, b+160, b+16, 89776, b, 1391480, 1)
	a = m.M
	x = m.ExcPending
	if x == 0 {
		i = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
		*(*int64)(unsafe.Add(a, uint32(l0))) = i
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	Fn3696(m, 42, 84208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3696(m, 42, 84208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 84208)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3696(m, 42, 84208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn3808(m, b+176, b+128, 5336, 1391264)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if t == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn1560(m, b+160, b+112, 5336, b+96, 1391336, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	if h == 0 {
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn1560(m, b+160, b+80, 5336, b+64, 1391408, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var z, b, A, B, e, j, k, i, f, C, D, E, F, c, G, g int32
	var l, n, H, o, I, p, q, J, d, K, L, N, r, O, P, h int32
	var Q, R, s, S, T, U, V, W, X, t, Y, u, Z, aa, ab, ac int32
	var v, w, x, ad, ae, af, ag, ah, ai, aj, ak, al, am, y, an, ao int64
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	var aA, aB, aC, aD float64
	z = m.G0
	b = z - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+192)) < 131073 {
		goto b
	}
	Fn1428(m, b+192)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	j = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[14]))))
	i = j * 12
	f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if uint32(C) <= uint32(f) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = f + k
	D = *(*int32)(unsafe.Add(a, _consts[17]))
	E = 37
	*(*uint8)(unsafe.Add(a, uint32(D+int32(uint32(f)>>4)))) = uint8(E)
	c = f
d:
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(G+c))) = l1
	g = c + 32
	l = 0
e:
	n = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	o = H + g
	*(*uint8)(unsafe.Add(a, uint32(o+-16))) = uint8(n)
	v = 0
	*(*int64)(unsafe.Add(a, uint32(o+-24))) = v
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	p = I + g
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = v
	q = l + 2
	if 2 != q {
		g = g + 32
		l = q
		goto e
	}
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(J+c)+4)) = 2
	d = e + c
	aA = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = aA
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(w)
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto f
	}
	Fn3725(m, c)
	a = m.M
f:
	aB = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aB
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto g
	}
	Fn3725(m, c)
	a = m.M
g:
	K = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	Fn293(m, b+176, K, b+128)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ag
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	r = e + N
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[28]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	aC = *(*float64)(unsafe.Add(a, uint32(r)+uint32(_consts[29])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = aC
	O = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if O == 0 {
		goto h
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn1560(m, b+160, b+112, 87488, b+96, 1158056, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l4)+8)))
	Fn1512(m, b+176, 2)
	a = m.M
	aD = *(*float64)(unsafe.Add(a, uint32(b)+176))
	h = e + base.I32_trunc_sat_f64_u(aD)
	Q = 7
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(Q)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 0
	R = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(R)
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	if s != 0 {
		goto i
	}
	S = Fn3776(m, 146104)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(S)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	an = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	Fn2021(m, b+160, b+80, 1063664, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
j:
	if am == 0 {
		goto k
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = at
	Fn1560(m, b+160, b+48, 146016, b+32, 1158128, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	t = Fn3676(m, W, 6)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + Y
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(u))) = X + 678
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(t)
	if V == 0 {
		goto l
	}
	au = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ax
	Fn1560(m, b+160, b+16, 84320, b, 1158920, 1)
	a = m.M
	Z = m.ExcPending
	if Z == 0 {
		ay = *(*int64)(unsafe.Add(a, uint32(l4)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ay
		az = *(*int64)(unsafe.Add(a, uint32(l4)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = az
		m.G0 = b + 2240
		return
	}
a:
	return
c:
	F = Fn3698(m, k, 37)
	a = m.M
	c = F
	goto d
l:
	Fn3696(m, 42, 84208)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3696(m, 42, 84208)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 84208)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(s)
	goto j
}
func Fn385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, s, t, c, u, v, w, x, y, z int32
	var A, d, B, C, D, E, e, f, F, G, H, I, J, g, K, L int64
	var N, O, h, i, P, Q, R, S, j, k, l int64
	var T, U, n, V, W, X, o, Y, Z, aa float64
	p = m.G0
	b = p - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+192)) < 131073 {
		goto b
	}
	Fn1428(m, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	Fn386(m, b+2240, l1)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c = t + l1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	T = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = T
	U = *(*float64)(unsafe.Add(a, uint32(c)+3448))
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = U
	if d != 1 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
e:
	n = *(*float64)(unsafe.Add(a, uint32(b)+160))
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3456)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+3448)) = base.F64_add(n, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = n
	V = *(*float64)(unsafe.Add(a, uint32(c)+3480))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = V
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3488)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn2467(m, b+2240, b+96, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3472)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	W = *(*float64)(unsafe.Add(a, uint32(c)+3464))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = W
	X = *(*float64)(unsafe.Add(a, uint32(c)+3448))
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3456)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = X
	if g != 1 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
c:
	o = *(*float64)(unsafe.Add(a, uint32(b)+128))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+3456)) = uint8(y)
	*(*float64)(unsafe.Add(a, uint32(c)+3448)) = base.F64_add(o, float64(1))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = o
	Y = *(*float64)(unsafe.Add(a, uint32(c)+3496))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = Y
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3504)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn2467(m, b+2240, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+3496)) = Z
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+3504)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto g
	}
	Fn3725(m, l1)
	a = m.M
g:
	aa = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+3480)) = aa
	k = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+3488)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto h
	}
	Fn3725(m, l1)
	a = m.M
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 2256
	return
a:
	return
d:
	D = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	Fn1515(m, b+160, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	Fn1515(m, b+128, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var k, b, l, n, o, p, f, q, r, g, s, t, u, v int32
	var c, w, d, h, i, x, y, z, A, B, C, D, E, F, G, e int64
	var H, I, J, K, L, N, O, P, Q, R, S, T, U, V, j int64
	var W, X, Y float64
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+352)) < 131073 {
		goto b
	}
	Fn1428(m, b+352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	w = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if o != 7 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(W) != 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	f = p + l1
	X = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = X
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	h = 7
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	x = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	Fn2508(m, b+336, b+112, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	if w != 0 {
		goto e
	}
	Fn3696(m, 42, 84208)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	g = r + l1
	E = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = E
	Y = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Y
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn3808(m, b+304, b+224, 145080, 1578320)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn2508(m, b+336, b+208, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
e:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	Fn1560(m, b+240, b+16, 145080, b, 1578392, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = b + 2400
	return
}
func Fn420(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, h, u, v, w, x, y, z, c, i, j, A, B, C, k int32
	var l, n, D, E, F, G int32
	var e, f, o, p, H, I, J, K, L, q, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab int64
	var d, r, g, s float64
	t = m.G0
	b = t - 4304
	m.G0 = b
	h = 33030144
	if uint32(h) <= uint32(b+208) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+208)) < 131073 {
		goto b
	}
	Fn1428(m, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	if uint32(h) <= uint32(b+2256) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+2256)) < 131073 {
		goto c
	}
	Fn1428(m, b+2256)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = z + l1
	i = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+3728)) = uint8(i)
	f = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3720)) = f
	Fn3725(m, l1)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(c)+3760)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c)+3752)) = f
	Fn3725(m, l1)
	a = m.M
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+3648)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+3640)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+3600)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(c)+3592)) = f
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if A == y {
		goto d
	}
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	p = 4676909048187060224
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = p
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	Fn1778(m, b+192, b+144, b+128, -1554927784)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if J == 1 {
		k = b + 192
		goto e
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = L
	Fn1524(m, b+2256, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = b + 2256
e:
	d = *(*float64)(unsafe.Add(a, uint32(k)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
g:
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(n | 256)
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	Fn1560(m, l0, b+96, 48576, b+80, 1640672, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Fn413(m, b+2256, l1, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn3808(m, b+2256, b, 145080, 1640744)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		aa = *(*int64)(unsafe.Add(a, uint32(b)+2264))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+2256))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ab
		m.G0 = b + 4304
		return
	}
a:
	return
d:
	Fn3696(m, 42, 84208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		l = 0
		goto h
	}
	r = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), r)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto i
	}
	s = g
j:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(s))
h:
	n = l
	goto g
i:
	s = base.F64_add(g, r)
	goto j
}
func Fn426(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, j, D, E, F, G, H, I int32
	var k, l, n, o, d, J, K, L, N, O, P, e, p, q, Q, R int64
	var S, T, U, V, W, f, X, Y int64
	var Z, c, r, h, g, s, t, aa, i, u, v float64
	_ = A
	w = m.G0
	b = w - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+144)) < 131073 {
		goto d
	}
	Fn1428(m, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	z = *(*int32)(unsafe.Add(a, _consts[35]))
	if z != 0 {
		goto h
	}
	A = Fn1843(m)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	n = 4673067354559610880
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	C = 8
	j = Fn3788(m, b+112, 26696, C)
	a = m.M
	Z = *(*float64)(unsafe.Add(a, _consts[36]))
	o = *(*int64)(unsafe.Add(a, _consts[37]))
	if j != 0 {
		goto i
	}
	d = 2
j:
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	if j != 0 {
		goto k
	}
	c = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c
	if 1 < uint64(d+-1) {
		goto m
	}
	r = float64(0)
	if base.F64_gt(c, r)|base.F64_lt(c, r) == 0 {
		g = c
		p = d
		goto n
	}
o:
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, _consts[37]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Fn1760(m, b+2192, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	e = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = h
	if 1 < uint64(e+-1) {
		goto p
	}
	g = h
	p = e
n:
	s = float64(0)
	if base.F64_gt(g, s)|base.F64_lt(g, s) != 1 {
		goto b
	}
	i = g
	f = p
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	if 1 < uint64(f+-1) {
		goto q
	}
	u = *(*float64)(unsafe.Add(a, uint32(l0)))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto c
	}
f:
	m.G0 = b + 2208
	return
a:
	return
i:
	d = o
	goto j
k:
	c = Z
	goto l
b:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	Fn3808(m, l0, b+32, 80, 1176200)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	Fn3808(m, b+2192, b+16, 368, 1176272)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	i = aa
	f = W
	goto e
g:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	F = Fn3682(m, b+48)
	a = m.M
	if F != 0 {
		i = t
		f = q
		goto e
	}
	goto b
p:
	if e == 0 {
		goto b
	}
	t = h
	q = e
	goto g
m:
	if d == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	D = Fn3682(m, b+96)
	a = m.M
	if D != 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = c
	t = c
	q = o
	goto g
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4680836503721476096
	goto f
q:
	if f == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	I = Fn3682(m, b)
	a = m.M
	if I != 0 {
		goto f
	}
	goto c
	goto c
}
func Fn463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, n, o, d, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, e, C, D, E, F, G, H, I, J, K, L, N, O int64
	var f, g, P, Q, R, S, T, U, h, i int64
	var j, V, W, k, X float64
	l = m.G0
	b = l - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+208)) < 131073 {
		goto e
	}
	Fn1428(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	d = 0
	p = Fn3788(m, b+144, d, d)
	a = m.M
	if p != 0 {
		goto h
	}
	e = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	j = *(*float64)(unsafe.Add(a, uint32(l4)))
f:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	Fn3808(m, b+160, b+128, 95904, 1656224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if E != 1 {
		goto i
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(V, float64(3)) != 0 {
		goto j
	}
i:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn3808(m, b+192, b+112, 95904, 1656296)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if H != 1 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(W, float64(1)) != 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	Fn3808(m, b+176, b+96, 155192, 1656368)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	t = Fn3788(m, b+80, 217312, 5)
	a = m.M
	if t == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	Fn3808(m, b+160, b+64, 87728, 1656440)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	v = Fn3788(m, b+48, 100728, 6)
	a = m.M
	if v != 0 {
		goto g
	}
c:
	if 1 < uint64(e+-1) {
		goto k
	}
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
g:
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn3808(m, b+160, b+16, 160648, 1656512)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	Fn462(m, l2, l1, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z != 7 {
		goto f
	}
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(X) != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
d:
	m.G0 = b + 2256
	return
a:
	return
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
j:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
	goto d
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
k:
	if e == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	w = Fn3682(m, b+32)
	a = m.M
	if w != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn485(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, d, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, e, T, U, V, W, f, g, h int64
	var X, i, j, k, l float64
	n = m.G0
	a = n - 2288
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+224)) < 131073 {
		goto d
	}
	Fn1428(m, a+224)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	Fn3808(m, a+192, a+144, 5712, 1309688)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
g:
	r = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if r != 7 {
		goto h
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto e
	}
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	Fn486(m, a+192, a+128)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(d+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto f
	}
c:
	R = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	Fn487(m, a+2272, a+32)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(e+-1) {
		goto j
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
e:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 2288
	return
a:
	return
f:
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	Fn3808(m, a+176, a+96, 146200, 1309760)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	Fn3808(m, a+160, a+80, 146200, 1309832)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	Fn520(m, a+2272, l1, a+64, a+48)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
i:
	if d == 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	t = Fn3682(m, a+112)
	b = m.M
	if t == 0 {
		goto c
	}
	goto f
b:
	V = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	Fn3808(m, a+2272, a, 5712, 1309904)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	goto g
j:
	if e == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	y = Fn3682(m, a+16)
	b = m.M
	if y != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn488(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, d, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, e, T, U, V, W, f, g, h int64
	var X, i, j, k, l float64
	n = m.G0
	a = n - 2288
	m.G0 = a
	if 33030144 <= uint32(a+224) {
		goto d
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+224)) < 131073 {
		goto d
	}
	Fn1428(m, a+224)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = B
	Fn3808(m, a+192, a+144, 5712, 1168352)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = D
g:
	r = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if r != 7 {
		goto h
	}
	X = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto e
	}
h:
	E = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	Fn486(m, a+192, a+128)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+200))
	if 1 < uint64(d+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+192))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto f
	}
c:
	R = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = S
	Fn487(m, a+2272, a+32)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	if 1 < uint64(e+-1) {
		goto j
	}
	k = *(*float64)(unsafe.Add(b, uint32(a)+2272))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto b
	}
e:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(b, uint32(l0))) = h
	m.G0 = a + 2288
	return
a:
	return
f:
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = J
	Fn3808(m, a+176, a+96, 146200, 1170080)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = L
	Fn3808(m, a+160, a+80, 146200, 1170152)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = Q
	Fn537(m, a+2272, l1, a+64, a+48)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto c
i:
	if d == 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	t = Fn3682(m, a+112)
	b = m.M
	if t == 0 {
		goto c
	}
	goto f
b:
	V = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a))) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = W
	Fn3808(m, a+2272, a, 5712, 1170440)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	goto g
j:
	if e == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+2280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+2272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	y = Fn3682(m, a+16)
	b = m.M
	if y != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var S, b, T, U, V, p, q, r, W, s, t, u, X, v, w, x int32
	var Y, y, z, A, Z, B, C, D, aa, E, ab int32
	var h, ac, ad, ae, af, ag, ah, ai, aj, ak, al, F int64
	var c, G, j, H, d, I, k, J, e, K, l, L, f, N, n, O float64
	var g, P, o, Q, R, i float64
	S = m.G0
	b = S - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(T-(b+96)) < 131073 {
		goto c
	}
	Fn1428(m, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
c:
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h == 1 {
		p = l2
		goto d
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn1524(m, b+80, b+64)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	p = b + 80
d:
	c = *(*float64)(unsafe.Add(a, uint32(p)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	if r&63 == 0 {
		goto g
	}
	i = float64(139824)
b:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	E = aa + l1
	ab = 195
	*(*uint8)(unsafe.Add(a, uint32(E)+2992)) = uint8(ab)
	*(*float64)(unsafe.Add(a, uint32(E)+2984)) = i
	Fn3725(m, l1)
	a = m.M
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 2144
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		q = 0
		goto h
	}
	G = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto i
	}
	H = j
j:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
h:
	r = q
	goto f
i:
	H = base.F64_add(j, G)
	goto j
g:
	if h == 1 {
		s = l2
		goto k
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn1524(m, b+80, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	s = b + 80
k:
	d = *(*float64)(unsafe.Add(a, uint32(s)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
m:
	if u&64 == 0 {
		goto n
	}
	i = float64(157888)
	goto b
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		t = 0
		goto o
	}
	I = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), I)), d)
	if base.F64_lt(k, float64(0)) != 0 {
		goto p
	}
	J = k
q:
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
o:
	u = t
	goto m
p:
	J = base.F64_add(k, I)
	goto q
n:
	if h == 1 {
		v = l2
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn1524(m, b+80, b+32)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = b + 80
r:
	e = *(*float64)(unsafe.Add(a, uint32(v)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto s
	}
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
t:
	if x&4194176 == 0 {
		goto u
	}
	i = float64(138440)
	goto b
s:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		w = 0
		goto v
	}
	K = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), K)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto w
	}
	L = l
x:
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(L))
v:
	x = w
	goto t
w:
	L = base.F64_add(l, K)
	goto x
u:
	if h == 1 {
		y = l2
		goto y
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	Fn1524(m, b+80, b+16)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	y = b + 80
y:
	f = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto z
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
A:
	if A&62914560 == 0 {
		goto B
	}
	i = float64(87416)
	goto b
z:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		z = 0
		goto C
	}
	N = float64(4.294967296e+09)
	n = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), N)), f)
	if base.F64_lt(n, float64(0)) != 0 {
		goto D
	}
	O = n
E:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(O))
C:
	A = z
	goto A
D:
	O = base.F64_add(n, N)
	goto E
B:
	if h == 1 {
		B = l2
		goto F
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	Fn1524(m, b+80, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	B = b + 80
F:
	g = *(*float64)(unsafe.Add(a, uint32(B)))
	if base.F64_lt(base.F64_abs(g), float64(9.223372036854776e+18)) == 0 {
		goto G
	}
	D = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(g))
H:
	if D&2080374784 != 0 {
		goto I
	}
	R = float64(157904)
J:
	i = R
	goto b
G:
	if 9218868437227405311 < base.I64_reinterpret_f64(g)&9223372036854775807 {
		C = 0
		goto K
	}
	P = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(g, base.F64_mul(base.F64_trunc(base.F64_mul(g, float64(2.3283064365386963e-10))), P)), g)
	if base.F64_lt(o, float64(0)) != 0 {
		goto L
	}
	Q = o
M:
	C = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(Q))
K:
	D = C
	goto H
L:
	Q = base.F64_add(o, P)
	goto M
I:
	R = float64(157880)
	goto J
}
func Fn521(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, g, r, s, t, u, v, w, x, h, i, e, j int32
	var y, z, d int32
	var c, f, A, B, C, D, E, F, G, H, I, J, K, L, k, N int64
	var O, P, l, Q, n, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+224)) < 131073 {
		goto c
	}
	Fn1428(m, b+224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == c {
		d = l1
		goto b
	}
	if base.I32_wrap_i64(f) == 2 {
		d = l1
		goto b
	}
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	g = 0
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != g) == g {
		d = l1
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3808(m, l0, b+128, 148248, 1168856)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if s != 2 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(X) == 1 {
		goto e
	}
d:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn3808(m, b+208, b+112, 140384, 1168928)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, _consts[21]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, _consts[20]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn3808(m, b+192, b+96, 148256, 1169000)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn1557(m, b+160, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.F64_eq(Y, float64(0)) != 0 {
		d = l1
		goto b
	}
e:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	Fn3808(m, b+160, b+48, 119376, 1169072)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Z = *(*float64)(unsafe.Add(a, uint32(b)+208))
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn3808(m, b+160, b+32, 134256, 1169144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Q
	aa = *(*float64)(unsafe.Add(a, uint32(b)+192))
	h = 2
	Fn1512(m, b+176, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = i + base.I32_trunc_sat_f64_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(l)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aa
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = Z
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	if j != 0 {
		goto f
	}
	y = Fn3776(m, 148272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(y)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn2021(m, b+160, b+16, 1063808, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	d = b + 176
b:
	U = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	m.G0 = b + 2272
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	d = b + 176
	goto b
}
func Fn539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, h, d, e, x, f, g, y, i, j, k, z, A int32
	var l, B, C, D, E, n, F, G int32
	var o, H, I, J, K, p, q, L, c, r, s, N, O, P, Q, R int64
	var S, T, U, V, W, t int64
	var X, Y, Z float64
	u = m.G0
	b = u - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+336)) < 131073 {
		goto b
	}
	Fn1428(m, b+336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l3)))
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if H == 7 {
		goto d
	}
	e = h
e:
	if e == 0 {
		f = h
		goto f
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = x
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[39])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + y
	j = g & 65535
	k = j << 3
	I = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = I
	Y = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Y
g:
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	Fn3808(m, b+304, b+144, 145080, 1426904)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	l = d + l1
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[40]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = L
	Z = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = Z
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	D = Fn3676(m, B, 6)
	a = m.M
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	n = D + E
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(n))) = C + 198
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	r = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	s = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	R = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	Fn508(m, b+176, b+128, l1, b+112, b+96, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if G == 0 {
		goto h
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
i:
	m.G0 = b + 2384
	return
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(X)
	goto e
c:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	Fn1555(m, b+288, b+160, 171672, 1426832)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto g
h:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto i
}
func Fn551(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var r, a, s, t, u, v, w, x, y, z, e, A, f, B, g, C int32
	var c, h, i, j, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, k, l, d, n, S, T, o, U, V, W, X, Y int64
	var p, q, Z float64
	r = m.G0
	a = r - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(s-(a+336)) < 131073 {
		goto b
	}
	Fn1428(m, a+336)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	h = 4679905767128563712
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	i = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	Fn1928(m, a+256, a+192)
	b = m.M
	j = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if 1 < uint64(j+-1) {
		goto f
	}
	p = *(*float64)(unsafe.Add(b, uint32(a)+256))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto c
	}
d:
	O = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn2476(m, a+304, a+96, a+80)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
g:
	k = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if k == 0 {
		goto h
	}
	if k != 7 {
		goto e
	}
	Z = *(*float64)(unsafe.Add(b, uint32(a)+304))
	if base.I32_trunc_sat_f64_u(Z) != 0 {
		goto e
	}
h:
	Fn3696(m, 42, 88960)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	Fn3808(m, a+288, a+160, 84024, 1173392)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = N
	Fn2465(m, a+304, a+144, a+128, a+112)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto g
f:
	if j == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = E
	u = Fn3682(m, a+176)
	b = m.M
	if u == 0 {
		goto d
	}
	goto c
e:
	l = 4684370059215241216
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = l
	d = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	n = 0
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	Fn1802(m, a+240, a+64, a+48)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = T
	e = 0
	A = *(*int32)(unsafe.Add(b, _consts[6]))
	f = Fn3676(m, e, 6)
	b = m.M
	B = *(*int32)(unsafe.Add(b, _consts[1]))
	g = f + B
	*(*int32)(unsafe.Add(b, uint32(g)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(g))) = A + 315
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(f)
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = o
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = Y
	Fn2487(m, l0, a+32, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	m.G0 = a + 2384
	return
}
func Fn639(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, v, j, w, x, y, f, k, z, l, c, A, B int32
	var n, C, D, E, F, G int32
	var d, H, I, J, K, L, N, g, o, O, P, Q, R, S, T, U int64
	var V, W int64
	var X, h, Y, p, e, q, Z, i, r, aa, ab float64
	s = m.G0
	b = s - 2208
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+160)) < 131073 {
		goto b
	}
	Fn1428(m, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
d:
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn3808(m, b+128, b+96, 87488, 1590344)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Y = *(*float64)(unsafe.Add(a, uint32(b)+128))
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	p = base.F64_convert_i32_u(base.B2i32(J == 1) & base.F64_eq(Y, float64(22)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	e = p
e:
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		i = e
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn3808(m, b+128, b+80, 146200, 1590416)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+128))
	i = base.F64_convert_i32_u(base.B2i32(y != 7) | base.B2i32(base.I32_trunc_sat_f64_u(Z) != 0))
f:
	r = float64(0)
	if base.F64_gt(i, r)|base.F64_lt(i, r) != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	k = f + l1
	aa = *(*float64)(unsafe.Add(a, uint32(k)+3192))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k)+3200)))
	N = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	l = 4
	Fn1512(m, b+144, l)
	a = m.M
	ab = *(*float64)(unsafe.Add(a, uint32(b)+144))
	c = f + base.I32_trunc_sat_f64_u(ab)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(z)
	A = 7
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(A)
	B = 1799
	*(*uint16)(unsafe.Add(a, uint32(c)+18)) = uint16(B)
	g = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = g
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	if n != 0 {
		goto h
	}
	C = Fn3776(m, 217576)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(C)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn2021(m, b+128, b+64, 1084256, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
i:
	if N == 0 {
		goto j
	}
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	Fn1560(m, b+128, b+32, 146200, b+16, 1590488, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	Fn3808(m, l0, b, 148128, 1590560)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = b + 2208
		return
	}
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = base.I32_trunc_sat_f64_u(X)
	if j != 0 {
		goto k
	}
	h = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
	if j == 0 {
		e = h
		goto e
	}
	goto d
k:
	h = float64(1)
	goto l
j:
	Fn3696(m, 42, 84208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto i
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var G, b, H, I, g, n, o, l, h, J, K, L, N, c, O, i int32
	var p, q, P, r, Q, s, t, R, e, S, u, T, U, f, V, W int32
	var v, X, Y, Z, w, aa, ab, x, ac, y, ad, ae, af, ag int32
	var d, z, A, B, ah, C, ai, aj, ak, al, am, D, j, an, ao, ap int64
	var E, k, aq, ar, as, at, au, F int64
	var av, aw, ax, ay, az, aA, aB float64
	G = m.G0
	b = G - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(H-(b+240)) < 131073 {
		goto b
	}
	Fn1428(m, b+240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[14]))))
	l = n * 12
	h = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	J = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	if uint32(J) <= uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = h + o
	K = *(*int32)(unsafe.Add(a, _consts[17]))
	L = 37
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(h)>>4)))) = uint8(L)
	c = h
e:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(O+c))) = l1
	i = c + 32
	p = 0
f:
	q = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	r = P + i
	*(*uint8)(unsafe.Add(a, uint32(r+-16))) = uint8(q)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(r+-24))) = z
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Q + i
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(s+-8))) = z
	t = p + 2
	if 2 != t {
		i = i + 32
		p = t
		goto f
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R+c)+4)) = 2
	e = g + c
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = av
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto g
	}
	Fn3725(m, c)
	a = m.M
g:
	aw = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = aw
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto h
	}
	Fn3725(m, c)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	u = g + S
	T = 2
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4607182418800017408
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	f = g + U
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f)+64)))
	if V != 1 {
		goto c
	}
	ax = *(*float64)(unsafe.Add(a, uint32(f)+56))
	if base.F64_ne(ax, float64(0)) != 0 {
		goto c
	}
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ah
	ay = *(*float64)(unsafe.Add(a, uint32(f)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ay
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	v = g + W
	C = int64(*(*uint8)(unsafe.Add(a, uint32(v)+336)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	az = *(*float64)(unsafe.Add(a, uint32(v)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = az
	if C == 0 {
		goto i
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	Fn1560(m, b+160, b+112, 86928, b+96, 1107008, 1)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	Z = *(*int32)(unsafe.Add(a, uint32(g+Y)))
	w = g + Z
	am = int64(*(*uint8)(unsafe.Add(a, uint32(w)+640)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = am
	aA = *(*float64)(unsafe.Add(a, uint32(w)+632))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aA
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, aa, 6)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	y = x + ac
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y))) = ab + 110
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(x)
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	an = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ap
	Fn2465(m, b+160, b+80, b+64, b+48)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
j:
	af = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if af == 0 {
		goto k
	}
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
l:
	m.G0 = b + 2288
	return
a:
	return
d:
	N = Fn3698(m, o, 37)
	a = m.M
	c = N
	goto e
i:
	Fn3696(m, 42, 84208)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aB = *(*float64)(unsafe.Add(a, uint32(f)+88))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aB
	E = int64(*(*uint8)(unsafe.Add(a, uint32(f)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	aq = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	as = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	Fn2465(m, b+160, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	goto j
k:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	goto l
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, d, u, v, e, w, x, y, f, g, h int32
	var c, i, j, z, A, B, C, k, l, D, E, n, F, G, o, H int64
	var I, p, J, K, q, L, N, O, P, Q, R, S, T int64
	var U, V, W float64
	r = m.G0
	b = r - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+288)) < 131073 {
		goto d
	}
	Fn1428(m, b+288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 6 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(U) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	j = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	Fn1766(m, b+272, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	l = 4681369766860947456
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn1711(m, b+256, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if e < 6 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(V) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	o = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn1766(m, b+240, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	q = 4681369766860947456
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn1711(m, b+224, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		h = f
		goto i
	}
e:
	h = b
i:
	Q = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
j:
	m.G0 = b + 2336
	return
a:
	return
b:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	goto f
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	goto g
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto j
}
func Fn706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, R, S, T, l, n, o, U, p, V, q, r, s, W, t int32
	var X, u, v, w, Y, x, Z, y, z, A, aa, B int32
	var g, ab, ac, C, ad, ae, D, af, ag, E, ah, ai, F, G int64
	var c, H, h, I, aj, d, J, i, K, ak, e, L, j, N, al, f float64
	var O, k, P, am float64
	Q = m.G0
	b = Q - 2128
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(R-(b+80)) < 131073 {
		goto b
	}
	Fn1428(m, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
b:
	g = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g == 1 {
		l = l2
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn1524(m, b+64, b+48)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	l = b + 64
g:
	c = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	if o&127 == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	p = U + l1
	aj = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(p)+uint32(_consts[43]))) = aj
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(p)+uint32(_consts[44]))) = uint8(C)
	if uint32(base.I32_wrap_i64(C)) < 3 {
		goto c
	}
	Fn3725(m, l1)
	a = m.M
c:
	if g == 1 {
		q = l2
		goto j
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn1524(m, b+64, b+32)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	q = b + 64
j:
	d = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	if s&4194048 == 0 {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	t = W + l1
	ak = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(t)+uint32(_consts[45]))) = ak
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[46]))) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < 3 {
		goto d
	}
	Fn3725(m, l1)
	a = m.M
d:
	if g == 1 {
		u = l2
		goto m
	}
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn1524(m, b+64, b+16)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	u = b + 64
m:
	e = *(*float64)(unsafe.Add(a, uint32(u)))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	w = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
o:
	if w&62914560 == 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, _consts[1]))
	x = Y + l1
	al = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(x)+uint32(_consts[47]))) = al
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(x)+uint32(_consts[48]))) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < 3 {
		goto e
	}
	Fn3725(m, l1)
	a = m.M
e:
	if g == 1 {
		y = l2
		goto p
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	Fn1524(m, b+64, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	y = b + 64
p:
	f = *(*float64)(unsafe.Add(a, uint32(y)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto q
	}
	A = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
r:
	if A&2080374784 == 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	B = aa + l1
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(B)+uint32(_consts[49]))) = am
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[50]))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < 3 {
		goto f
	}
	Fn3725(m, l1)
	a = m.M
f:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	m.G0 = b + 2128
	return
a:
	return
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto s
	}
	H = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), H)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto t
	}
	I = h
u:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(I))
s:
	o = n
	goto i
t:
	I = base.F64_add(h, H)
	goto u
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		r = 0
		goto v
	}
	J = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), J)), d)
	if base.F64_lt(i, float64(0)) != 0 {
		goto w
	}
	K = i
x:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(K))
v:
	s = r
	goto l
w:
	K = base.F64_add(i, J)
	goto x
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		v = 0
		goto y
	}
	L = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), L)), e)
	if base.F64_lt(j, float64(0)) != 0 {
		goto z
	}
	N = j
A:
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(N))
y:
	w = v
	goto o
z:
	N = base.F64_add(j, L)
	goto A
q:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		z = 0
		goto B
	}
	O = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), O)), f)
	if base.F64_lt(k, float64(0)) != 0 {
		goto C
	}
	P = k
D:
	z = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(P))
B:
	A = z
	goto r
C:
	P = base.F64_add(k, O)
	goto D
}
func Fn744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, y, i, c, z, A, j, k, h, e, B, C int32
	var D, E, d, F, l, f, n, G, H, I, J int32
	var K, L, N, O, o, P, p, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, ac, g, q, ad, ae, af, ag, ah, r int64
	var ai, s, t, aj, ak float64
	u = m.G0
	b = u - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+272)) < 131073 {
		goto c
	}
	Fn1428(m, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	Fn3808(m, b+256, b+176, 137584, 1198232)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	y = Fn3788(m, b+160, 3152, 5)
	a = m.M
	if y == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	c = i + l1
	ai = *(*float64)(unsafe.Add(a, uint32(c)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2560)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn743(m, b+2320, l1, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	if 1 < uint64(p+-1) {
		goto e
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2320))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto f
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
g:
	m.G0 = b + 2336
	return
a:
	return
d:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[14]))))
	h = j * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if uint32(B) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = e + k
	C = *(*int32)(unsafe.Add(a, _consts[17]))
	D = 72
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(e)>>4)))) = uint8(D)
	d = e
i:
	F = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + d
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4
	n = d + 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	base.MemoryFill(m, l+n, int32(0), int32(32))
	*(*int32)(unsafe.Add(a, uint32(i+d))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = base.F64_convert_i32_u(d)
	aj = *(*float64)(unsafe.Add(a, uint32(c)+2552))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aj
	S = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2560)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	Fn736(m, b+224, b+112)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn1219(m, b+208, l1, b+96, b+80, b+64, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(c)+2568))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ak
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2576)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn515(m, b+208, l1, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto b
e:
	if p == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	A = Fn3682(m, b+128)
	a = m.M
	if A == 0 {
		goto b
	}
	goto d
h:
	E = Fn3698(m, k, 72)
	a = m.M
	d = E
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var H, b, I, J, f, n, o, i, g, K, L, N, O, d, P, p int32
	var Q, q, R, e, j, r, s, h, t, S, T, k, u, U, v, V int32
	var W, w, X, Y, Z, x, aa, y, ab int32
	var c, z, A, ac, ad, ae, af, B, ag, C, ah, D, ai, aj, ak, al int64
	var am, an, ao, E int64
	var F, l, G, ap, aq float64
	H = m.G0
	b = H - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(I-(b+208)) < 131073 {
		goto d
	}
	Fn1428(m, b+208)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	n = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(n<<1)+uint32(_consts[14]))))
	i = n * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	K = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if uint32(K) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15]))) = g + o
	L = *(*int32)(unsafe.Add(a, _consts[17]))
	N = 37
	*(*uint8)(unsafe.Add(a, uint32(L+int32(uint32(g)>>4)))) = uint8(N)
	d = g
g:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+d))) = l1
	p = 0
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Q + d + p
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(p)
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(R+d)+4)) = 1
	e = f + d
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = F
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(z)
	j = base.I32_wrap_i64(z)
	if uint32(j) < 3 {
		goto h
	}
	Fn3725(m, d)
	a = m.M
h:
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	s = f + r
	l = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = l
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	G = *(*float64)(unsafe.Add(a, uint32(l2)))
	if h != 1 {
		goto i
	}
	if A != 1 {
		goto a
	}
	if base.F64_ne(l, G) != 0 {
		goto a
	}
c:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2272
	return
b:
	return
f:
	O = Fn3698(m, o, 37)
	a = m.M
	d = O
	goto g
e:
	u = f + k
	*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[53]))) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(u)+uint32(_consts[52]))) = F
	if uint32(j) < 3 {
		goto j
	}
	Fn3725(m, k)
	a = m.M
j:
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	v = f + U
	ap = *(*float64)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ap
	B = int64(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn3808(m, b+176, b+80, 85080, 1232504)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	w = f + W
	aq = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aq
	C = int64(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[55]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn3808(m, b+144, b+64, 84640, 1232576)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto b
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	x = Fn3676(m, Y, 6)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	y = x + aa
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = Z + 1093
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(x)
	D = 6
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	Fn2470(m, b+2256, b+48, b+32, b+16, b)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto b
	}
	goto c
a:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	k = T
	goto e
i:
	t = base.I32_wrap_i64(A)
	if h&127 != 67 {
		goto k
	}
	if t&-129 == 67 {
		goto l
	}
k:
	if h != t {
		k = r
		goto e
	}
	if base.I32_trunc_sat_f64_u(l) != base.I32_trunc_sat_f64_u(G) {
		goto a
	}
	goto c
l:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	S = Fn3789(m, b+112, b+96)
	a = m.M
	if S != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, h, i, v, w, x, y, d, z int32
	var e, f, g int32
	var c, A, B, C, D, E, F, j, k, G, H, I, J, K, L, N int64
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, l, n, ae float64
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
	Fn1428(m, b+240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn3808(m, b+224, b+144, 134864, 1138184)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if s != 0 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(ad) != 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn3808(m, b+208, b+112, 134888, 1138256)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn3808(m, b+192, b+96, 134904, 1138328)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+208))
	j = *(*int64)(unsafe.Add(a, uint32(b)+200))
	n = *(*float64)(unsafe.Add(a, uint32(b)+192))
	k = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if k != 1 {
		goto g
	}
	if j != 1 {
		goto b
	}
	if base.F64_ne(l, n) != 0 {
		goto b
	}
e:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn3808(m, b+160, b+48, 134920, 1138400)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	d = b + 176
i:
	T = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = T
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = U
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if z == 0 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	e = b + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if f < 6 {
		goto f
	}
	if f&2147483519 == 67 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ae) != 0) != 0 {
		g = e
		goto k
	}
f:
	g = b
k:
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
l:
	m.G0 = b + 2288
	return
a:
	return
b:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn3808(m, b+160, b+32, 134888, 1138472)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto h
d:
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn3808(m, b+208, b+128, 134864, 1138544)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	d = b + 208
	goto i
g:
	h = base.I32_wrap_i64(j)
	i = base.I32_wrap_i64(k)
	if i&-129 != 67 {
		goto m
	}
	if h&-129 == 67 {
		goto n
	}
m:
	if i != h {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(n) {
		goto e
	}
	goto b
n:
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	v = Fn3789(m, b+80, b+64)
	a = m.M
	if v == 0 {
		goto b
	}
	goto e
j:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto l
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, y, c, d, e, z, A, B, C, D, E, f int32
	var g, h int32
	var j, k, l, F, G, H, I, J, K, i, L, N, O, P, Q, n int64
	var R, S, T, o, U, p, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag int64
	var ah, ai, q, r, aj, ak, s, t, al float64
	u = m.G0
	b = u - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+192)) < 131073 {
		goto e
	}
	Fn1428(m, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
e:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	x = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if x != 7 {
		goto b
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ah) != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto k
	}
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	c = b + 128
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d < 6 {
		goto f
	}
	if d&2147483519 == 67 {
		goto f
	}
	ai = *(*float64)(unsafe.Add(a, uint32(c)))
	if base.B2i32(d != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ai) != 0) != 0 {
		e = c
		goto l
	}
f:
	e = b + 112
l:
	H = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
d:
	m.G0 = b + 2240
	return
a:
	return
b:
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = K
	Fn3808(m, b+176, b+96, 5712, 1197080)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = i
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = L
	if 1 < uint64(i+-1) {
		goto m
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+176))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto g
	}
c:
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto n
	}
	s = *(*float64)(unsafe.Add(a, uint32(l3)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto h
	}
i:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
o:
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 0 {
		goto p
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto j
	}
	if g&2147483519 == 67 {
		goto j
	}
	al = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != 0) != 0 {
		h = f
		goto q
	}
j:
	h = b
q:
	ad = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto d
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn3808(m, b+144, b+64, 87488, 1196936)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	R = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	if n != 1 {
		goto r
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(aj, float64(5)) != 0 {
		goto c
	}
r:
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn3808(m, b+144, b+48, 87488, 1197008)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	if o != 1 {
		goto b
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(ak, float64(27)) != 0 {
		goto b
	}
	goto c
m:
	if i == 0 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	A = Fn3682(m, b+80)
	a = m.M
	if A == 0 {
		goto c
	}
	goto g
h:
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	goto o
n:
	if p == 0 {
		goto i
	}
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	D = Fn3682(m, b+32)
	a = m.M
	if D == 0 {
		goto i
	}
	goto h
p:
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto d
}
func Fn1055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, d, o, p, q, r, s, t, u int32
	var c, e, v, w, f, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y int64
	var Z, aa, ab, g int64
	var ac, h, i float64
	j = m.G0
	b = j - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+320)) < 131073 {
		goto b
	}
	Fn1428(m, b+320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	d = n + l1
	e = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = e
	ac = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	if e != 6 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	Fn1928(m, b+256, b+144)
	a = m.M
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(f+-1) {
		goto g
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+256))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto c
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn1948(m, b+240, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
i:
	m.G0 = b + 2368
	return
a:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = K
	Fn3808(m, b+272, b+224, 26592, 1669904)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn2470(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto e
c:
	z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	Fn3808(m, b+288, b+112, 26592, 1102832)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn2470(m, b+240, b+96, b+80, b+64, b+48)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto e
g:
	if f == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	o = Fn3682(m, b+128)
	a = m.M
	if o == 0 {
		goto d
	}
	goto c
h:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(l0))) = g
	goto i
}
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, b, L, N, O, s, t, P, u, v, w, Q, c, i, R, S int32
	var T, l, n, j, U, V, W, x, y, f, g int32
	var z, X, Y, Z, aa, ab, A, ac, ad, ae, af, ag, ah, B, ai, aj int64
	var ak, al, am, an int64
	var ao, ap, d, C, o, D, E, h, F, p, G, e, k, aq, ar, H float64
	var q, as, I, r, J, at float64
	_, _ = R, U
	K = m.G0
	b = K - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(L-(b+112)) < 131073 {
		goto c
	}
	Fn1428(m, b+112)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if X != 1 {
		goto i
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = ao
j:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
l:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	Fn1524(m, b+96, b+64)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+96))
	h = base.F64_neg(E)
	if base.F64_lt(base.F64_abs(E), float64(9.223372036854776e+18)) == 0 {
		goto m
	}
	v = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(h))
n:
	A = 1
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = A
	w = v & t
	e = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(l2))) = e
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = Q + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	R = base.B2i32(i != 1)
	if i != 1 {
		goto o
	}
	if base.F64_eq(k, float64(0)) != 0 {
		H = k
		B = A
		goto d
	}
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(i)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = k
	if i != 1 {
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac != 1 {
		goto e
	}
	aq = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(k, aq) == 0 {
		goto f
	}
p:
	l = c + 1152
	n = c + 1144
	q = *(*float64)(unsafe.Add(a, uint32(c)+1144))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1152)))
	U = base.B2i32(j != 1)
	if j != 1 {
		goto q
	}
	if base.F64_eq(q, float64(0)) != 0 {
		f = l
		g = n
		goto b
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = q
	if j != 1 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ai != 1 {
		goto g
	}
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(q, as) != 0 {
		goto h
	}
	f = l
	g = n
b:
	an = int64(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	at = *(*float64)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = at
r:
	m.G0 = b + 2176
	return
a:
	return
i:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn1524(m, b+2160, b+80)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	d = ap
	goto j
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		s = 0
		goto s
	}
	C = float64(4.294967296e+09)
	o = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(o, float64(0)) != 0 {
		goto t
	}
	D = o
u:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
s:
	t = s
	goto l
t:
	D = base.F64_add(o, C)
	goto u
m:
	if 9218868437227405311 < base.I64_reinterpret_f64(h)&9223372036854775807 {
		u = 0
		goto v
	}
	F = float64(4.294967296e+09)
	p = base.F64_copysign(base.F64_sub(h, base.F64_mul(base.F64_trunc(base.F64_mul(h, float64(2.3283064365386963e-10))), F)), h)
	if base.F64_lt(p, float64(0)) != 0 {
		goto w
	}
	G = p
x:
	u = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(G))
v:
	v = u
	goto n
w:
	G = base.F64_add(p, F)
	goto x
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*float64)(unsafe.Add(a, uint32(l0))) = H
	goto r
f:
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1136)))
	ar = *(*float64)(unsafe.Add(a, uint32(c)+1128))
	H = ar
	B = ah
	goto d
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	S = Fn3802(m, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	if S == -1 {
		goto p
	}
	goto f
h:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		y = w
		goto y
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		x = 0
		goto z
	}
	I = float64(4.294967296e+09)
	r = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), I)), e)
	if base.F64_lt(r, float64(0)) != 0 {
		goto A
	}
	J = r
B:
	x = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(J))
z:
	y = x
y:
	if y&134217727 == 0 {
		goto C
	}
	f = c + 1168
	g = c + 1160
	goto b
g:
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	V = Fn3802(m, b+16, b)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	if V != -1 {
		f = l
		g = n
		goto b
	}
	goto h
A:
	J = base.F64_add(r, I)
	goto B
C:
	f = c + 1184
	g = c + 1176
	goto b
}
func Fn1113(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, D, d, e, h, E, F, i int32
	var G int32
	var j, k, H, I, f, J, K, L, N, l, n, o, O, P, Q, R int64
	var S, p, q, r, g, s, t, u, c float64
	v = m.G0
	b = v - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+160)) < 131073 {
		goto e
	}
	Fn1428(m, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
e:
	j = 4680771632535437312
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	Fn1979(m, b+144, b+96, -199021106)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	Fn3808(m, b+128, b+80, 140544, 1162736)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto b
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(f+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto f
	}
d:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(l1)
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	i = F + l1
	G = 7
	*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[56]))) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[57]))) = 0
	u = float64(0)
h:
	Fn3725(m, l1)
	a = m.M
	c = u
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2224
	return
b:
	return
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	Fn3808(m, b+2208, b+48, 87728, 1162808)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	C = Fn3788(m, b+32, 147336, 8)
	a = m.M
	if C == 0 {
		goto d
	}
	r = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	d = D + l1
	g = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[57])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = g
	s = *(*float64)(unsafe.Add(a, uint32(b)+128))
	o = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if o != 1 {
		goto i
	}
	if e != 1 {
		goto a
	}
	if base.F64_ne(s, g) != 0 {
		goto a
	}
	c = float64(0)
	goto c
g:
	if f == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	A = Fn3682(m, b+64)
	a = m.M
	if A == 0 {
		goto d
	}
	goto f
a:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[57]))) = S
	t = float64(1)
	if uint32(base.I32_wrap_i64(f)) <= 2 {
		c = t
		goto c
	}
	u = t
	goto h
i:
	h = base.I32_wrap_i64(o)
	if h&-129 != 67 {
		goto j
	}
	if e&127 == 67 {
		goto k
	}
j:
	if h != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(g) {
		goto a
	}
	c = float64(0)
	goto c
k:
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	E = Fn3789(m, b+16, b)
	a = m.M
	if E == 0 {
		goto a
	}
	c = float64(0)
	goto c
}
func Fn1128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var E, b, F, G, i, k, l, j, f, H, I, J, K, c, L, g int32
	var n, o, N, p, O, q, r, P, e, Q, s, R, S, t, h, T int32
	var u, v, U, w, V, x, W, y, X, Y, Z, aa, ab int32
	var d, z, A, B, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an int64
	var ao, ap, aq, ar, as, at, C int64
	var au, av, D float64
	E = m.G0
	b = E - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+208)) < 131073 {
		goto b
	}
	Fn1428(m, b+208)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	k = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[14]))))
	j = k * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	H = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[16])))
	if uint32(H) <= uint32(f) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = f + l
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	J = 37
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(f)>>4)))) = uint8(J)
	c = f
e:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(L+c))) = l1
	g = c + 32
	n = 0
f:
	o = 0
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	p = N + g
	*(*uint8)(unsafe.Add(a, uint32(p+-16))) = uint8(o)
	z = 0
	*(*int64)(unsafe.Add(a, uint32(p+-24))) = z
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	q = O + g
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(q+-8))) = z
	r = n + 2
	if 2 != r {
		g = g + 32
		n = r
		goto f
	}
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(P+c)+4)) = 2
	e = i + c
	au = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = au
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto g
	}
	Fn3725(m, c)
	a = m.M
g:
	av = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = av
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(B)
	if uint32(base.I32_wrap_i64(B)) < 3 {
		goto h
	}
	Fn3725(m, c)
	a = m.M
h:
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	s = i + Q
	R = 2
	*(*uint8)(unsafe.Add(a, uint32(s)+16)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = 4607182418800017408
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	t = i + S
	D = *(*float64)(unsafe.Add(a, uint32(t)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	h = int32(*(*uint8)(unsafe.Add(a, uint32(t)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = base.I64_extend_i32_u(h)
	if h == 0 {
		goto c
	}
	if h != 7 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(D) == 0 {
		goto c
	}
i:
	T = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	v = Fn3676(m, T, 6)
	a = m.M
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + U
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(w))) = u + 105
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(v)
	V = 0
	x = Fn3676(m, V, 6)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	y = x + W
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(y))) = u + 107
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	if h != 32 {
		goto j
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn1900(m, b+128, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if aa == 0 {
		goto l
	}
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
m:
	m.G0 = b + 2256
	return
a:
	return
d:
	K = Fn3698(m, l, 37)
	a = m.M
	c = K
	goto e
c:
	Fn3696(m, 42, 88960)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aj
	Fn3808(m, b+144, b+112, 47120, 1670408)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn2470(m, b+128, b+96, b+80, b+64, b+48)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	goto k
l:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	goto m
}
func Fn1177(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, d, y, z, A, B, C, D, E, F, G, H, I, J, e, f int64
	var K, L, N, O, P, Q, g, h int64
	var i, R, S, j, T float64
	k = m.G0
	b = k - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+192)) < 131073 {
		goto d
	}
	Fn1428(m, b+192)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l3)))
e:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	Fn3808(m, b+144, b+128, 95904, 1588112)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if A != 1 {
		goto h
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.F64_eq(R, float64(8)) != 0 {
		goto i
	}
h:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn3808(m, b+176, b+112, 95904, 1588184)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if D != 1 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_ne(S, float64(1)) != 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn3808(m, b+160, b+96, 155192, 1588256)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	r = Fn3788(m, b+80, 217312, 5)
	a = m.M
	if r == 0 {
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	Fn3808(m, b+144, b+64, 87728, 1588328)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	t = Fn3788(m, b+48, 100728, 6)
	a = m.M
	if t != 0 {
		goto f
	}
c:
	if 1 < uint64(d+-1) {
		goto j
	}
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto b
	}
f:
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	Fn3808(m, b+144, b+16, 160648, 1588400)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	Fn462(m, l2, l1, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
g:
	m.G0 = b + 2240
	return
a:
	return
i:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto g
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto g
j:
	if d == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	u = Fn3682(m, b+32)
	a = m.M
	if u != 0 {
		goto f
	}
	goto b
	goto b
}
func Fn1184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, A, d, B, l, n, o, p, q, r, C, D, E int32
	var F, G, H, I, J int32
	var K, h, L, N, f, g, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, s int64
	var ac, i, ad, c, t, j, u, e, v, k, w, ae float64
	x = m.G0
	b = x - 4288
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+144)) < 131073 {
		goto b
	}
	Fn1428(m, b+144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if K != 1 {
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.F64_ne(ac, float64(0)) != 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	d = A + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = h
	i = *(*float64)(unsafe.Add(a, uint32(d)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = i
	if h == 1 {
		c = i
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn1524(m, b+2224, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	c = ad
e:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto f
	}
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
g:
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(o)
	p = n << (uint(o) % 32)
	e = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(d)+1096)) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		r = p
		goto h
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto i
	}
	v = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), v)), e)
	if base.F64_lt(k, float64(0)) != 0 {
		goto j
	}
	w = k
k:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(w))
i:
	r = q
h:
	if r&62914560 != 0 {
		goto l
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(C)
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = 4706261610602168320
l:
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = h
	*(*float64)(unsafe.Add(a, uint32(l3))) = i
c:
	if 33030144 <= uint32(b+2240) {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+2240)) < 131073 {
		goto d
	}
	Fn1428(m, b+2240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
d:
	f = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = f
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = f
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn906(m, b+2192, l1, b+112, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn471(m, b+2192, l1, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l2))) = V
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 7 {
		goto m
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ae) == 0 {
		goto n
	}
m:
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	Fn284(m, b+2240, b+32, b+16)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	Fn302(m, b+2240, l1, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
n:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 4288
	return
a:
	return
f:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		l = 0
		goto o
	}
	t = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), t)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto p
	}
	u = j
q:
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(u))
o:
	n = l
	goto g
p:
	u = base.F64_add(j, t)
	goto q
j:
	w = base.F64_add(k, v)
	goto k
}
func Fn1203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, b, z, A, B, d, C, n, o, p, q, r, s, D, E, F int32
	var G, H, I, J, K int32
	var f, i, L, N, g, h, O, P, Q, R, S, T, U, V, W, X int64
	var Y, Z, aa, ab, t int64
	var j, ac, c, u, k, v, e, w, l, x, ad float64
	y = m.G0
	b = y - 4320
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+176)) < 131073 {
		goto b
	}
	Fn1428(m, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	d = B + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+1104)))
	*(*int64)(unsafe.Add(a, uint32(b)+2280)) = i
	j = *(*float64)(unsafe.Add(a, uint32(d)+1096))
	*(*float64)(unsafe.Add(a, uint32(b)+2272)) = j
	if i == 1 {
		c = j
		goto d
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	Fn1524(m, b+2256, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+2256))
	c = ac
d:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
f:
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(p)
	q = o << (uint(p) % 32)
	e = base.F64_convert_i32_s(q)
	*(*float64)(unsafe.Add(a, uint32(d)+1096)) = e
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) != 0 {
		s = q
		goto g
	}
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		r = 0
		goto h
	}
	w = float64(4.294967296e+09)
	l = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), w)), e)
	if base.F64_lt(l, float64(0)) != 0 {
		goto i
	}
	x = l
j:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
h:
	s = r
g:
	if s&62914560 != 0 {
		goto k
	}
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1104)) = uint8(D)
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = 4706261610602168320
k:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = j
	if 33030144 <= uint32(b+2272) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+2272)) < 131073 {
		goto c
	}
	Fn1428(m, b+2272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = g
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	Fn906(m, b+2224, l1, b+112, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	Fn471(m, b+144, l1, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if I != 7 {
		goto l
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+144))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto m
	}
l:
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l4)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn300(m, b+2272, l1, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto n
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
o:
	m.G0 = b + 4320
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		n = 0
		goto p
	}
	u = float64(4.294967296e+09)
	k = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(k, float64(0)) != 0 {
		goto q
	}
	v = k
r:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
p:
	o = n
	goto f
q:
	v = base.F64_add(k, u)
	goto r
i:
	x = base.F64_add(l, w)
	goto j
n:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	goto o
}
func Fn1217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, g, q, r, s, t, u, v, w, d, e, f int32
	var c, h, x, y, i, z, A, B, C, D, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af int64
	var ag, j, k, ah float64
	l = m.G0
	b = l - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+320)) < 131073 {
		goto b
	}
	Fn1428(m, b+320)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	g = p + l1
	h = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	ag = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ag
	if h != 6 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	Fn1928(m, b+224, b+144)
	a = m.M
	i = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(i+-1) {
		goto g
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
d:
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	Fn2476(m, b+272, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
h:
	W = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
i:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(ah) != 0) != 0 {
		f = d
		goto k
	}
e:
	f = b
k:
	ac = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
l:
	m.G0 = b + 2368
	return
a:
	return
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	Fn3808(m, b+240, b+208, 84024, 1681640)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn2465(m, b+288, b+192, b+176, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto i
c:
	B = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	Fn3808(m, b+256, b+112, 84024, 1258784)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn2465(m, b+272, b+96, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
g:
	if i == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	q = Fn3682(m, b+128)
	a = m.M
	if q == 0 {
		goto d
	}
	goto c
j:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = af
	goto l
}
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, c, r, s, t, u, i, v, w, x, y, f int32
	var g, h int32
	var j, d, k, z, A, B, C, D, E, F, G, e, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, l, af float64
	n = m.G0
	b = n - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+352)) < 131073 {
		goto b
	}
	Fn1428(m, b+352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(l1)
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))))
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	ad = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ad
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	Fn2465(m, b+336, b+208, b+192, b+176)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	Fn3808(m, b+320, b+160, 100296, 1420136)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn2482(m, b+272, b+144, b+128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if u == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = 0
c:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto d
	}
	if g&2147483519 == 67 {
		goto d
	}
	af = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(af) != 0) != 0 {
		h = f
		goto g
	}
d:
	h = b
g:
	Y = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
h:
	m.G0 = b + 2400
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	ae = *(*float64)(unsafe.Add(a, uint32(b)+272))
	i = base.I32_trunc_sat_f64_u(ae)
	if i != 0 {
		goto i
	}
	l = float64(1)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = l
	if i != 0 {
		goto c
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	Fn2476(m, b+240, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	Fn3808(m, b+304, b+80, 100296, 1420208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	Fn2485(m, b+240, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
i:
	l = float64(0)
	goto j
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto h
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, d, u, v, e, w, x, y, f, g, h int32
	var c, i, j, z, A, B, C, k, l, D, E, n, F, G, o, H int64
	var I, p, J, K, q, L, N, O, P, Q, R, S, T int64
	var U, V, W float64
	r = m.G0
	b = r - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+288)) < 131073 {
		goto d
	}
	Fn1428(m, b+288)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if d < 6 {
		goto b
	}
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(U) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	j = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	Fn1766(m, b+272, b+144, b+128)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = k
	l = 4681369766860947456
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	D = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	Fn1711(m, b+256, b+112, b+96)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if e < 6 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(V) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	o = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	Fn1766(m, b+240, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
g:
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	J = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	q = 4681369766860947456
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn1711(m, b+224, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	W = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		h = f
		goto i
	}
e:
	h = b
i:
	Q = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
j:
	m.G0 = b + 2336
	return
a:
	return
b:
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = C
	goto f
c:
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = I
	goto g
h:
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto j
}
func Fn1293(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y int32
	var c, f, i, z, A, d, j, B, C, D, k, E, F, e, l, G int64
	var H, I int64
	var J, n, o, g, p, q, h float64
	r = m.G0
	b = r - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+192)) < 131073 {
		goto d
	}
	Fn1428(m, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == c {
		goto h
	}
	if f != 7 {
		goto e
	}
	J = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(J) != 0 {
		goto e
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4685969573755748352
i:
	m.G0 = b + 2240
	return
a:
	return
e:
	if base.I32_wrap_i64(f) != 2 {
		goto j
	}
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(i+-1) {
		goto k
	}
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) != 1 {
		goto b
	}
	g = float64(195872)
f:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	j = 4685969848633655296
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	B = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	Fn1711(m, b+176, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
l:
	H = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto i
j:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn3808(m, b+160, b+96, 119376, 1423016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(k+-1) {
		goto m
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+160))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) != 1 {
		goto c
	}
	h = float64(195872)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	l = 4685969848633655296
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	Fn1711(m, b+176, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto l
b:
	g = float64(3016)
	goto f
k:
	if i == 0 {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	u = Fn3682(m, b+32)
	a = m.M
	if u == 0 {
		goto b
	}
	g = float64(195872)
	goto f
c:
	h = float64(3016)
	goto g
m:
	if k == 0 {
		goto c
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	x = Fn3682(m, b+80)
	a = m.M
	if x == 0 {
		goto c
	}
	h = float64(195872)
	goto g
}
func Fn1385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, s, t, f, u, v, w, x, y, z int32
	var c, A, B, g, C, D, E, F, G, H, I, d, J, K, L, N int64
	var O, P, h, Q, R, S, T, i int64
	var j, U, k, l, n, o, e float64
	p = m.G0
	b = p - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+272)) < 131073 {
		goto d
	}
	Fn1428(m, b+272)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn3808(m, b+256, b+144, 158656, 1575800)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = g
	*(*float64)(unsafe.Add(a, uint32(l2))) = j
	if base.I32_wrap_i64(g) != 7 {
		goto g
	}
	if base.I32_trunc_sat_f64_u(j) == 0 {
		goto e
	}
g:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	f = t + l1
f:
	C = int64(*(*uint8)(unsafe.Add(a, uint32(f)+2592)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = C
	U = *(*float64)(unsafe.Add(a, uint32(f)+2584))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = U
	D = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = E
	Fn3808(m, b+240, b+128, 86248, 1575872)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn3808(m, b+224, b+112, 91784, 1575944)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = I
	Fn3808(m, b+208, b+96, 183896, 1576016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Fn2470(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(h+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+192))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
	e = float64(1)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 2320
	return
a:
	return
e:
	e = float64(0)
	goto c
b:
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn3808(m, b+160, b, 5336, 1576088)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l2))) = o
	if base.I32_wrap_i64(i) != 7 {
		goto f
	}
	if base.I32_trunc_sat_f64_u(o) != 0 {
		goto f
	}
	goto e
h:
	n = float64(1)
	if h == 0 {
		e = n
		goto c
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	y = Fn3682(m, b+16)
	a = m.M
	if y == 0 {
		e = n
		goto c
	}
	goto b
	goto b
}
func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, c, w, x int32
	var y, z, A, B, C, d, D, E, F, e, f, G, H, I, J, K int64
	var L, g, h, N, O, P, Q, R, S, i, j, T, U, V, W, k int64
	var X, l float64
	n = m.G0
	b = n - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+288)) < 131073 {
		goto b
	}
	Fn1428(m, b+288)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	Fn235(m, b+272, l1, b+192, b+176)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = C
	d = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(l3))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	Fn1258(m, b+272, l1, b+160)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	Fn3808(m, b+272, b+144, 146200, 1158992)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	f = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	Fn310(m, b+256, l1, b+128, b+112, b+96)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l3))) = L
	g = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	Fn294(m, b+256, l1, b+80, b+64, b+48)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l2))) = S
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 7 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = 4607182418800017408
d:
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	j = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = j
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	Fn284(m, b+256, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn302(m, b+256, l1, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2336
	return
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 2
	X = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = base.I32_trunc_sat_f64_u(X)
	if c != 0 {
		goto f
	}
	l = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = l
	if c == 0 {
		goto e
	}
	goto d
f:
	l = float64(1)
	goto g
}
func Fn1442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, B, C, D, g, E, F, G, f int32
	var h, H, i, j, k, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, V, W, l, X, Y int64
	var n, c, o, Z, p, q, d, r, s, e, t, u, v, w float64
	x = m.G0
	b = x - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+192)) < 131073 {
		goto b
	}
	Fn1428(m, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = H & 4294967167
	if i == 67 {
		goto d
	}
	if i == 67 {
		goto e
	}
	n = float64(0)
f:
	c = n
g:
	o = float64(0)
	if base.F64_gt(c, o)|base.F64_lt(c, o) != 1 {
		d = c
		goto h
	}
	N = *(*int64)(unsafe.Add(a, _consts[62]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, _consts[63]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	Fn1760(m, l0, b+80, b+64)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l0)))
	if base.I32_trunc_sat_f64_u(Z) != 1 {
		goto i
	}
	p = float64(0)
j:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if D == 2 {
		goto k
	}
	q = float64(1)
l:
	d = q
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	r = float64(0)
	if base.F64_gt(d, r)|base.F64_lt(d, r) != 1 {
		goto m
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != 33 {
		goto n
	}
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	Fn1897(m, b+144, b+48)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	E = Fn3788(m, b+32, 81240, 8)
	a = m.M
	e = base.F64_convert_i32_s(E)
o:
	t = float64(0)
	if base.F64_gt(e, t)|base.F64_lt(e, t) != 0 {
		w = e
		goto p
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = W
	Fn1439(m, b+2240, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(l+-1) {
		goto q
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	v = float64(0)
	f = base.F64_gt(u, v) | base.F64_lt(u, v) ^ 1
c:
	w = base.F64_convert_i32_u(f)
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
m:
	m.G0 = b + 2256
	return
a:
	return
d:
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn2472(m, b+176, b+128, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	B = Fn3788(m, b+96, 81048, 1)
	a = m.M
	c = base.F64_convert_i32_s(B)
	goto g
e:
	n = float64(1)
	goto f
i:
	p = float64(1)
	goto j
k:
	q = p
	goto l
n:
	if g == 6 {
		goto r
	}
	s = float64(0)
s:
	e = s
	goto o
r:
	s = float64(1)
	goto s
q:
	if base.B2i32(l == 0) != 0 {
		f = 1
		goto c
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	G = Fn3682(m, b)
	a = m.M
	f = base.B2i32(G == 0)
	goto c
}
func Fn1445(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, r, e, f, s, t, u, v, w, x, y, z, A, g int32
	var B, C, D, E, F, G int32
	var h, i, c, d, H, I, J float64
	var j, k, K, L, N, O, P, Q, R, S, l, T, U, V, n, o int64
	_, _, _ = v, y, z
	p = m.G0
	b = p - 4240
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(q-(b+144)) < 131073 {
		goto e
	}
	Fn1428(m, b+144)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	h = *(*float64)(unsafe.Add(a, uint32(l2)))
	j = *(*int64)(unsafe.Add(a, _consts[64]))
	i = *(*float64)(unsafe.Add(a, _consts[65]))
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k != 1 {
		goto i
	}
	if j != 1 {
		goto b
	}
	if base.F64_eq(h, i) != 0 {
		goto c
	}
b:
	P = *(*int64)(unsafe.Add(a, _consts[66]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn2482(m, b+2192, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	u = *(*int32)(unsafe.Add(a, uint32(b)+2200))
	if u != 0 {
		d = c
		goto d
	}
	if base.I32_trunc_sat_f64_u(c) != 0 {
		d = c
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = b + 4240
	return
a:
	return
d:
	v = base.B2i32(33030144 <= uint32(b+2192))
	if 33030144 <= uint32(b+2192) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+2192)) < 131073 {
		goto f
	}
	Fn1428(m, b+2192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	y = 8
	*(*float64)(unsafe.Add(a, _consts[68])) = d
	z = 0
	*(*int64)(unsafe.Add(a, _consts[69])) = 6
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	g = A + l1
	H = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = H
	l = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	T = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	Fn1760(m, b+2192, b+32, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	I = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	if 33030144 <= uint32(b+2192) {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+2192)) < 131073 {
		goto g
	}
	Fn1428(m, b+2192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
g:
	*(*float64)(unsafe.Add(a, _consts[72])) = I
	*(*int64)(unsafe.Add(a, _consts[73])) = 6
	J = *(*float64)(unsafe.Add(a, _consts[74]))
	if 33030144 <= uint32(b+2192) {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+2192)) < 131073 {
		goto h
	}
	Fn1428(m, b+2192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
h:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(J), int32(2))
	a = m.M
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn1436(m, l0, b)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
c:
	d = float64(0)
	goto d
i:
	e = base.I32_wrap_i64(j)
	f = base.I32_wrap_i64(k)
	if f&-129 != 67 {
		goto k
	}
	if e&-129 == 67 {
		goto l
	}
k:
	if f != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(i) {
		goto b
	}
	goto c
l:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, _consts[65]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	O = *(*int64)(unsafe.Add(a, _consts[64]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	s = Fn3789(m, b+96, b+80)
	a = m.M
	if s != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, r, s, t, u, v, w, x, y, z, c int32
	var A, d, B, C, D int32
	var e, f, E, F, G, H, I, J, K, L, g, N, O, P, Q, R int64
	var S, T, U, V, W, h, i int64
	var j, k, X, Y, Z float64
	_ = u
	l = m.G0
	b = l - 4288
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+192)) < 131073 {
		goto b
	}
	Fn1428(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	if f != 5 {
		goto i
	}
	E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	Fn1879(m, l0, b+16, b)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	m.G0 = b + 4288
	return
a:
	return
i:
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	Fn1442(m, b+2240, b+144, b+128)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if 1 < uint64(g+-1) {
		goto j
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto d
	}
e:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	V = *(*int64)(unsafe.Add(a, _consts[70]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, _consts[71]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn1760(m, b+176, b+64, b+48)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	X = *(*float64)(unsafe.Add(a, uint32(b)+176))
	u = base.B2i32(33030144 <= uint32(b+2240))
	if 33030144 <= uint32(b+2240) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+2240)) < 131073 {
		goto f
	}
	Fn1428(m, b+2240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	*(*float64)(unsafe.Add(a, _consts[68])) = X
	*(*int64)(unsafe.Add(a, _consts[69])) = 6
	Y = *(*float64)(unsafe.Add(a, uint32(l3)))
	if 33030144 <= uint32(b+2240) {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+2240)) < 131073 {
		goto g
	}
	Fn1428(m, b+2240)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = z + base.I32_trunc_sat_f64_u(Y)
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, _consts[75])) = A
	if f == 195 {
		goto k
	}
	d = 5
l:
	*(*int32)(unsafe.Add(a, _consts[73])) = d
	*(*float64)(unsafe.Add(a, _consts[72])) = base.F64_convert_i32_u(c + 4)
	Z = *(*float64)(unsafe.Add(a, _consts[76]))
	if 33030144 <= uint32(b+2240) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+2240)) < 131073 {
		goto h
	}
	Fn1428(m, b+2240)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
h:
	m.Host.Op(m, base.I32_trunc_sat_f64_u(Z), int32(2))
	a = m.M
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	i = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	Fn1436(m, l0, b+32)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto c
d:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	Fn1443(m, l0, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
j:
	if g == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	r = Fn3682(m, b+112)
	a = m.M
	if r == 0 {
		goto e
	}
	goto d
k:
	d = 4
	goto l
}
func Fn1523(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var d, e, c, s, t, u, v, i, j, k, l, f, w, x, y, z int64
	var n, A, B, o, C, D, E, F, G, H int64
	var I, a, g, J, K, L, N, O, P, Q, R, S int32
	var T, h, U, V, p, q, r float64
	d = 0
	I = m.G0
	a = I - 288
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	e = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if e == d {
		goto b
	}
	if e != 7 {
		goto e
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto b
	}
e:
	g = base.I32_wrap_i64(e)
	if uint32(g+-1) < 2 {
		goto c
	}
	if g == 195 {
		goto c
	}
	if g != 67 {
		goto f
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	s = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = s
	t = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	Fn1910(m, a+240, a+160, a+144, a+128)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
g:
	i = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	k = 4641803840935428096
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = k
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	Fn1766(m, a+256, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+264))
	if base.I32_wrap_i64(f) != 1 {
		goto d
	}
	h = *(*float64)(unsafe.Add(b, uint32(a)+256))
	*(*float64)(unsafe.Add(b, uint32(a)+240)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = f
	if f != 1 {
		goto h
	}
	p = h
	q = h
i:
	r = base.F64_sub(q, p)
	if base.F64_eq(r, r) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(b, uint32(l0))) = 0
j:
	m.G0 = a + 288
	return
k:
	Fn3696(m, 42, 55368)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 4816)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = u
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = v
	goto g
a:
	return
d:
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	A = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = B
	o = 4677840334535786496
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = n
	Fn1760(m, a+208, a+48, a+32)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if P != 6 {
		goto k
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = F
	Fn2476(m, a+192, a+16, a)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(l0))) = H
	goto j
h:
	w = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = w
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = x
	Fn1524(m, a+272, a+80)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = z
	U = *(*float64)(unsafe.Add(b, uint32(a)+272))
	Fn1524(m, a+256, a+64)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(b, uint32(a)+256))
	p = V
	q = U
	goto i
}
func Fn1560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var aQ, b, aR, aS, aT, d, c, e, n, J, s, K, L, N, O, aU int32
	var P, Q, aV, R, S, aW, aX, aY, T, aZ, a0, t, a1, a2, a3, u int32
	var a4, a5, U, a6, a7, a8, a9, v, w, ba, bb, V, bc, h, bd, W int32
	var X, be, Y, Z, aa, bf, bg, bh, bi, ab, bj, ac, ad, bk, bl, bm int32
	var ae, af, bn, x, bo, bp, bq, y, br, bs, ag, bt, bu, f, ah, ai int32
	var i, aj, ak, al, z, am, g, A, an, ao, ap, aq, ar, B, j, C int32
	var as, at, au, av, D, o, k, aw, ax, ay, E, F, az, aA, aB, aC int32
	var aD, G, p, aE, aF, bv, aG, q, H, bw, aH, I, aI, aJ, l, aK int32
	var aL, r, aM, aN, bx int32
	var by, bz, bA, bB float64
	var aO, bC, bD, bE, bF, aP, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	var bQ, bR int64
	aQ = m.G0
	b = aQ - 80
	m.G0 = b
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aR == 7 {
		goto i
	}
	aS = *(*int32)(unsafe.Add(a, _consts[1]))
	f = aS
c:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = base.F64_convert_i32_s(l2)
	ah = *(*int32)(unsafe.Add(a, uint32(f+l4)+64))
	if ah != 0 {
		aN = ah
		goto j
	}
	bK = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bL
	ai = b + 48
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	aj = i + l4
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+64))
	if ak != 0 {
		aM = ak
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if al == 5 {
		r = 0
		goto e
	}
	bB = *(*float64)(unsafe.Add(a, uint32(ai)))
	z = base.I32_trunc_sat_f64_u(bB)
	am = 2147483647
	if uint32(z) < uint32(am) {
		goto l
	}
	g = am
m:
	A = *(*int32)(unsafe.Add(a, uint32(i+z)))
	if al != 67 {
		goto n
	}
	an = 1
	ao = A << (uint(an) % 32)
	if an <= ao {
		goto o
	}
	l = 374761393
d:
	aK = (int32(uint32(l)>>15) ^ l) * -2048144777
	aL = (int32(uint32(aK)>>13) ^ aK) * -1028477379
	r = int32(uint32(aL)>>16) ^ aL
e:
	*(*int32)(unsafe.Add(a, uint32(aj)+64)) = r
	aM = r
k:
	aN = aM
j:
	bM = *(*int64)(unsafe.Add(a, uint32(l1)))
	bN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bN
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bM
	bP = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	bQ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bR
	Fn1801(m, l0, b+32, b+16, b, aN, l4, l5)
	a = m.M
	bx = m.ExcPending
	if bx != 0 {
		goto p
	}
f:
	m.G0 = b + 80
	return
i:
	aT = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	by = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(by)
	if c == aT {
		f = d
		goto c
	}
	e = d + c
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if n == 0 {
		f = d
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	s = *(*int32)(unsafe.Add(a, uint32(d+l4+n<<2&28)))
	if int32(uint32(s)>>16) != n {
		goto q
	}
	K = d + J
	L = s & 65535
	N = 3
	O = L << (uint(N) % 32)
	bz = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(K+O+s&65528+8))) = bz
	aO = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(K+L+O&524224))) = uint8(aO)
	if uint32(base.I32_wrap_i64(aO)) < uint32(N) {
		goto b
	}
	aU = 0
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	if P == aU {
		goto b
	}
	Q = int32(uint32(c) >> 4)
	if uint32(c) < uint32(P) {
		goto r
	}
	aV = *(*int32)(unsafe.Add(a, _consts[78]))
	R = int32(uint32(c) >> 5)
	S = aV + R&134217472 + R&224
	bC = *(*int64)(unsafe.Add(a, uint32(S)))
	bD = *(*int64)(unsafe.Add(a, uint32(S)+16))
	if bC&(int64(1)<<(uint(base.I64_extend_i32_u(Q))%64))&(bD^-1) == 0 {
		goto s
	}
r:
	aW = *(*int32)(unsafe.Add(a, _consts[79]))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(c)>>9)))) = uint8(aX)
s:
	aY = *(*int32)(unsafe.Add(a, _consts[17]))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(aY+Q))))
	if T == 7 {
		goto b
	}
	if T == 246 {
		goto b
	}
	aZ = 7
	a0 = *(*int32)(unsafe.Add(a, _consts[80]))
	t = int32(uint32(c) >> 13)
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(a0+t))))
	switch a1 + -1 {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
b:
	bE = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bF
	goto f
q:
	a9 = *(*int32)(unsafe.Add(a, _consts[81]))
	v = l4 + 20
v:
	w = d + v
	ba = *(*int32)(unsafe.Add(a, uint32(w+12)))
	if ba != n {
		goto w
	}
	bb = *(*int32)(unsafe.Add(a, uint32(w+20)))
	if bb == a9 {
		goto x
	}
w:
	V = v + 12
	if l4+44 <= V {
		f = d
		goto c
	}
	v = V
	goto v
g:
	a8 = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(c)>>4)))) = uint8(aZ)
	goto b
u:
	if c&8191 != 0 {
		goto b
	}
	goto g
t:
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[82]))
	u = a3 + t*12
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if a4&8 == a2 {
		U = t
		goto y
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	U = a5
y:
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	a7 = base.I32_rem_u_s(c-U<<13, a6)
	if a7 == 0 {
		goto g
	}
	goto b
x:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bc != 0 {
		f = d
		goto c
	}
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if uint32(bd&65535) <= uint32(h) {
		f = d
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	X = 0
	be = int32(*(*uint8)(unsafe.Add(a, uint32(d+W)+4)))
	if base.B2i32(W == X)|int32(uint32(be&16)>>4) == X {
		f = d
		goto c
	}
	Y = d + J
	Z = 3
	aa = h << (uint(Z) % 32)
	bA = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(Y+aa+h&65528+8))) = bA
	aP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(Y+h+aa&524224))) = uint8(aP)
	bf = h + 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(w+16)))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(bg)
	if uint32(base.I32_wrap_i64(aP)) < uint32(Z) {
		goto a
	}
	bh = 7
	if c == 0 {
		goto a
	}
	bi = 0
	ab = *(*int32)(unsafe.Add(a, _consts[77]))
	if ab == bi {
		goto a
	}
	if uint32(c) < uint32(ab) {
		goto z
	}
	bj = *(*int32)(unsafe.Add(a, _consts[78]))
	ac = int32(uint32(c) >> 5)
	ad = bj + ac&134217472 + ac&224
	bG = *(*int64)(unsafe.Add(a, uint32(ad)))
	bH = *(*int64)(unsafe.Add(a, uint32(ad)+16))
	if bG&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(c)>>4)))%64))&(bH^-1) == 0 {
		goto A
	}
z:
	bk = *(*int32)(unsafe.Add(a, _consts[79]))
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(c)>>9)))) = uint8(bl)
A:
	bm = *(*int32)(unsafe.Add(a, _consts[17]))
	ae = bm + int32(uint32(c)>>4)
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if af == 7 {
		goto a
	}
	if af == 246 {
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, _consts[80]))
	x = int32(uint32(c) >> 13)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+x))))
	switch bo + -1 {
	case 0:
		goto B
	case 1:
		goto C
	default:
	}
a:
	bI = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = bJ
	goto f
h:
	*(*uint8)(unsafe.Add(a, uint32(ae))) = uint8(bh)
	goto a
C:
	if c&8191 != 0 {
		goto a
	}
	goto h
B:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[82]))
	y = bq + x*12
	br = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	if br&8 == bp {
		ag = x
		goto D
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	ag = bs
D:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	bu = base.I32_rem_u_s(c-ag<<13, bt)
	if bu == 0 {
		goto h
	}
	goto a
l:
	g = z
	goto m
n:
	G = g + A
	if A < 4 {
		q = g
		H = 374761393
		goto E
	}
	p = g
	aE = 374761393
F:
	aF = p + 4
	bv = *(*int32)(unsafe.Add(a, uint32(i+4+p)))
	aG = base.I32_rotl(bv*-1028477379+aE, int32(17)) * 668265263
	if p+8 <= G {
		p = aF
		aE = aG
		goto F
	}
	q = aF
	H = aG
E:
	if G == q {
		I = H
		goto G
	}
	bw = *(*int32)(unsafe.Add(a, uint32(i+q)+4))
	aH = -1
	I = base.I32_rotl(bw&int32(int64(aH<<(uint((G-q)<<3)%32))^int64(aH))*-1028477379+H, int32(17)) * 668265263
G:
	aI = (int32(uint32(I)>>15) ^ I) * -2048144777
	aJ = (int32(uint32(aI)>>13) ^ aI) * -1028477379
	r = int32(uint32(aJ)>>16) ^ aJ
	goto e
o:
	ap = g + ao
	aq = 0
	ar = aq
	B = aq
	j = g + 2
	C = 374761393
H:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(i+j+2))))
	at = int32(int64(as&255<<(uint(B)%32)) | int64(ar))
	au = B + 8
	if au != 32 {
		D = at
		o = au
		k = C
		goto I
	}
	av = 0
	D = av
	o = av
	k = base.I32_rotl(at*-1028477379+C, int32(17)) * 668265263
I:
	aw = int32(uint32(as) >> 8)
	if aw == 0 {
		E = D
		F = o
		goto J
	}
	ax = int32(int64(aw<<(uint(o)%32)) | int64(D))
	ay = o + 8
	if ay == 32 {
		goto K
	}
	E = ax
	F = ay
J:
	if ap <= j {
		goto L
	}
	aB = E
	aC = F
	aD = k
M:
	ar = aB
	B = aC
	j = j + 2
	C = aD
	goto H
L:
	if F == 0 {
		l = k
		goto d
	}
	l = base.I32_rotl(E*-1028477379+k, int32(17)) * 668265263
	goto d
K:
	az = base.I32_rotl(ax*-1028477379+k, int32(17)) * 668265263
	aA = 0
	if j < ap {
		aB = aA
		aC = aA
		aD = az
		goto M
	}
	l = az
	goto d
p:
	return
}
func Fn1591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var O, b, f, e, l, g, n, P, h, o, Q, R, S, p, T, q int32
	var r, s, t, u, v, w, U, x, y, z, A, B, V, C, D, E int32
	var F, i int32
	var W, c, G, j, H, d float64
	var X, Y, I, J, Z, aa, ab, ac, K, ad, ae, af, k, ag, L, ah int64
	var ai, N int64
	O = m.G0
	b = O - 224
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = f + base.I32_trunc_sat_f64_u(W)
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(f+l)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Fn3781(m, b+208, l, b+128)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if n != 0 {
		goto d
	}
	I = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Z = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn2160(m, b+208, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	i = g
b:
	m.G0 = b + 224
	return i
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = h * 3
	if g<<2+4 <= o {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if Q == 0 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn2159(m, b+208, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
f:
	K = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	p = *(*int32)(unsafe.Add(a, uint32(f+S)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_s(h << (uint(base.B2i32(o < p<<3)) % 32))
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn2160(m, b+192, b+48, b+32)
	a = m.M
	T = m.ExcPending
	if T == 0 {
		i = p + -1
		goto b
	}
a:
	return 0
e:
	k = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_s(g)
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_s(l2)
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	q = h + -1
	c = *(*float64)(unsafe.Add(a, uint32(b+208)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
h:
	t = f + n
	u = s & q
	v = 2
	w = t + u<<(uint(v)%32)
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if uint32(U+1) < uint32(v) {
		C = w
		goto i
	}
	x = u
j:
	y = 1
	z = (x + y) & q
	A = 2
	B = t + z<<(uint(A)%32)
	V = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(A) <= uint32(V+y) {
		x = z
		goto j
	}
	C = B
i:
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ai
	N = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = L
	Fn3800(m, b+208, b+96, b+80)
	a = m.M
	d = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_s(d)
k:
	*(*int32)(unsafe.Add(a, uint32(C))) = F
	i = g
	goto b
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto l
	}
	G = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), G)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto m
	}
	H = j
n:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
l:
	s = r
	goto h
m:
	H = base.F64_add(j, G)
	goto n
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto o
	}
	D = 2147483647
p:
	if base.F64_ne(d, d) != 0 {
		goto q
	}
	E = D
r:
	F = E
	goto k
o:
	D = -2147483648
	goto p
q:
	E = 0
	goto r
}
func Fn1649(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var bd, b, p, V, h, be, e, W, bf, y, X, Y, z, Z, aa, bg int32
	var bh, bi, f, ab, c, ac, ad, ae, A, q, bj, bk, bl, i, g, af int32
	var B, C, ag, D, ah, ai, aj, r, E, bm, ak, al, am, an, ao, F int32
	var ap, bn, aq, G, H, ar, I, as, at, au, s, J, bo, av, aw, ax int32
	var ay, az, aA, aB, d, bp, k, K, aC, bq, aD, aE, aF, aG, aH, t int32
	var aI, u, br, aJ, aK, bs, bt, bu, bv, L, aL, l, aM, N, aN, j int32
	var bw, O, aO, bx, aP, aQ, P, v, by, bz, bA, bB, w, bC, bD, aR int32
	var aS, Q, R, aT, S, aU, aV, aW, x, T, bE, aX, aY, aZ, a0, a1 int32
	var a2, a3 int32
	var bF, bG, a4, n, bH, bI, bJ, a5, a6, bK, a7, bL int64
	var a8, a9, o, ba, bM, U, bN, bb, bO, bP, bQ, bR, bc float64
	_ = bf
	bd = m.G0
	b = bd - 128
	m.G0 = b
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bG
	p = b + 80
	V = 32
	h = b + V
	be = m.G0
	e = be - V
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	a4 = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	if a4 == 1 {
		goto f
	}
	a8 = float64(0)
g:
	*(*float64)(unsafe.Add(a, uint32(p))) = a8
	if a4 != 1 {
		goto h
	}
	a9 = *(*float64)(unsafe.Add(a, uint32(h)))
	n = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = n
	bH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bJ
	W = Fn3803(m, e+16, e)
	a = m.M
	if W != 2 {
		f = W
		goto a
	}
	bf = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto i
	}
	o = a9
j:
	if base.I32_wrap_i64(n) == 2 {
		goto k
	}
	a5 = n
l:
	y = base.I32_wrap_i64(a5)
	X = y & -129
	if X != 67 {
		goto b
	}
	if y != 1 {
		goto b
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto m
	}
	f = 0
a:
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 2
	if f != 0 {
		goto n
	}
	ba = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(p))) = ba
h:
	m.G0 = e + 32
	bM = *(*float64)(unsafe.Add(a, uint32(b)+80))
	if base.F64_ne(bM, float64(0)) != 0 {
		bc = float64(46312)
		goto p
	}
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = 1
	bN = Fn3691(m, U, ab)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	ad = 195
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<(uint(ab)%32))+uint32(_consts[14]))))
	A = ac * 12
	q = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	bj = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	if uint32(bj) <= uint32(q) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))) = q + ae
	bk = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(bk+int32(uint32(q)>>4)))) = uint8(ad)
	i = q
r:
	g = c + i
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	bb = base.F64_add(U, bN)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bb
	a6 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a6
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a6
	bK = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bK
	Fn1629(m, b+80, b+16)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(g)))
	bO = *(*float64)(unsafe.Add(a, uint32(b)+80))
	B = base.I32_trunc_sat_f64_u(bO)
	C = *(*int32)(unsafe.Add(a, uint32(c+B)))
	if C < 1 {
		goto s
	}
	ag = 2147483647
	if uint32(B) < uint32(ag) {
		goto t
	}
	D = ag
u:
	ah = af + i
	ai = 2147483647
	if uint32(ah) < uint32(ai) {
		goto v
	}
	aj = ai
w:
	r = aj
	E = D
x:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+E))))
	*(*uint8)(unsafe.Add(a, uint32(c+r)+4)) = uint8(bm)
	ak = r + 1
	if ak < r {
		goto y
	}
	al = ak
z:
	am = E + 1
	if am < C+D {
		r = al
		E = am
		goto x
	}
s:
	an = C + af
	ao = 0
	if ao < an {
		goto A
	}
	F = ao
B:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = F + ap
	bn = 32
	*(*uint8)(unsafe.Add(a, uint32(g+F)+4)) = uint8(bn)
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = bb
	a7 = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a7
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a7
	bL = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = bL
	Fn1654(m, b+80, b)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	bP = *(*float64)(unsafe.Add(a, uint32(b)+80))
	G = base.I32_trunc_sat_f64_u(bP)
	H = *(*int32)(unsafe.Add(a, uint32(c+G)))
	if H < ap {
		goto C
	}
	ar = 2147483647
	if uint32(G) < uint32(ar) {
		goto D
	}
	I = ar
E:
	as = aq + i
	at = 2147483647
	if uint32(as) < uint32(at) {
		goto F
	}
	au = at
G:
	s = au
	J = I
H:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+J))))
	*(*uint8)(unsafe.Add(a, uint32(c+s)+4)) = uint8(bo)
	av = s + 1
	if av < s {
		goto I
	}
	aw = av
J:
	ax = J + 1
	if ax < H+I {
		s = aw
		J = ax
		goto H
	}
C:
	ay = H + aq
	az = 0
	if az < ay {
		goto K
	}
	aA = az
L:
	*(*int32)(unsafe.Add(a, uint32(g))) = aA
	aB = b + 64
	d = b + 80
	bp = m.G0
	k = bp - 32
	m.G0 = k
	bQ = Fn3690(m, U, k)
	a = m.M
	K = base.I32_trunc_sat_f64_s(base.F64_div(bQ, float64(60000)))
	if K < 0 {
		goto M
	}
	aC = 43
N:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aC)
	bq = 10272
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(bq)
	aD = K >> 31
	aE = K ^ aD - aD
	aF = 60
	aG = base.I32_div_u_s(aE, aF)
	aH = base.I32_rem_u_s(aG, int32(100))
	t = 10
	aI = base.I32_div_u_s(aH, t)
	u = 48
	br = aI | u
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(br)
	aJ = aE - aG*aF
	aK = base.I32_div_u_s(aJ&255, t)
	bs = aK | u
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bs)
	bt = aH - aI*t | u
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bt)
	bu = aJ - aK*t | u
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(bu)
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if bv != 0 {
		goto O
	}
	L = 33561827
P:
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if aL != 0 {
		goto Q
	}
	j = 7
c:
	bw = 41
	*(*uint8)(unsafe.Add(a, uint32(d+j))) = uint8(bw)
	m.G0 = k + 32
	O = j + 1
	aO = j + 5
	if uint32(aO) < 8193 {
		goto R
	}
	bx = Fn3698(m, aO, 195)
	a = m.M
	w = bx
d:
	bC = 0
	bD = *(*int32)(unsafe.Add(a, _consts[1]))
	aR = bD + w
	*(*int32)(unsafe.Add(a, uint32(aR))) = O
	if O == bC {
		goto S
	}
	base.MemoryCopy(m, aR+4, d, O)
S:
	*(*int64)(unsafe.Add(a, uint32(aB)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(aB))) = base.F64_convert_i32_u(w)
	aS = *(*int32)(unsafe.Add(a, uint32(g)))
	bR = *(*float64)(unsafe.Add(a, uint32(b)+64))
	Q = base.I32_trunc_sat_f64_u(bR)
	R = *(*int32)(unsafe.Add(a, uint32(c+Q)))
	if R < 1 {
		goto T
	}
	aT = 2147483647
	if uint32(Q) < uint32(aT) {
		goto U
	}
	S = aT
V:
	aU = aS + i
	aV = 2147483647
	if uint32(aU) < uint32(aV) {
		goto W
	}
	aW = aV
X:
	x = aW
	T = S
Y:
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(c+4+T))))
	*(*uint8)(unsafe.Add(a, uint32(c+x)+4)) = uint8(bE)
	aX = x + 1
	if aX < x {
		goto Z
	}
	aY = aX
aa:
	aZ = T + 1
	if aZ < R+S {
		x = aY
		T = aZ
		goto Y
	}
T:
	a0 = R + aS
	a1 = 0
	if a1 < a0 {
		goto ab
	}
	a2 = a1
ac:
	*(*int32)(unsafe.Add(a, uint32(g))) = a2
	bc = base.F64_convert_i32_u(i)
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = bc
	m.G0 = b + 128
	return
f:
	a8 = float64(1)
	goto g
i:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(a9))
	goto j
e:
	bg = 0
	bh = *(*int32)(unsafe.Add(a, _consts[1]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+aa)))
	f = base.B2i32(bi == bg)
	goto a
b:
	z = 0
	if y != 1 {
		f = z
		goto a
	}
	if X != 67 {
		f = z
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		f = z
		goto a
	}
	Z = base.I32_trunc_sat_f64_u(o)
	if Z != 0 {
		aa = Z
		goto e
	}
	f = 1
	goto a
k:
	a5 = 1
	goto l
m:
	Y = base.I32_trunc_sat_f64_u(o)
	if Y != 0 {
		aa = Y
		goto e
	}
	f = 1
	goto a
n:
	ba = float64(0)
	goto o
q:
	bl = Fn3698(m, ae, ad)
	a = m.M
	i = bl
	goto r
t:
	D = B
	goto u
v:
	aj = ah
	goto w
y:
	al = 2147483647
	goto z
A:
	F = an
	goto B
D:
	I = G
	goto E
F:
	au = as
	goto G
I:
	aw = 2147483647
	goto J
K:
	aA = ay
	goto L
M:
	aC = 45
	goto N
Q:
	l = 7
	aM = aL
ad:
	*(*uint8)(unsafe.Add(a, uint32(d+l))) = uint8(aM)
	N = l + 1
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(L+l+-6))))
	if aN == 0 {
		j = N
		goto c
	}
	if uint32(l) < 45 {
		l = N
		aM = aN
		goto ad
	}
	j = N
	goto c
O:
	L = k
	goto P
R:
	a3 = 12
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+a3)>>3))+uint32(_consts[84]))))
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP<<1)+uint32(_consts[14]))))
	P = aP * a3
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	by = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[16])))
	if !(uint32(by) <= uint32(v)) {
		*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15]))) = v + aQ
		bz = *(*int32)(unsafe.Add(a, _consts[17]))
		bA = 195
		*(*uint8)(unsafe.Add(a, uint32(bz+int32(uint32(v)>>4)))) = uint8(bA)
		w = v
		goto d
	}
	bB = Fn3698(m, aQ, 195)
	a = m.M
	w = bB
	goto d
U:
	S = Q
	goto V
W:
	aW = aU
	goto X
Z:
	aY = 2147483647
	goto aa
ab:
	a2 = a0
	goto ac
}
func Fn1650(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var aO, b, aP, O, P, f, Q, R, aQ, g, k, aR, aS, aT, w, aU int32
	var S, x, p, aV, aW, T, aX, aY, aZ, a0, U, V, y, q, a1, a2 int32
	var a3, W, a4, h, l, a5, a6, a7, z, a8, X, A, r, a9, ba, Y int32
	var bb, bc, bd, be, s, Z, aa, ab, B, ac, bf, ad, ae, C, af, ag int32
	var ah, ai, bg, t, i, bh, c, aj, bi, D, ak, al, E, am, an, bj int32
	var bk, bl, d, bm int32
	var bn, bo, bp, bq, br, ao, bs, bt, bu, ap, F, bv, bw, aq, ar, G int64
	var as, H, at, au, u, av, aw, ax, bx, by, bz, ay, I, bA, bB, az int64
	var aA, J, aB, K, aC, aD, v, aE, aF, aG, bC, aH, bD, bE, bF, bG int64
	var bH, L, bI, aI, n, bJ, bK, bL, aJ, bM, bN int64
	var bO, N, j, e, aK, aL, aM, o, aN, bP float64
	_, _, _, _, _, _, _ = aS, aX, a0, a6, bb, be, bi
	aO = m.G0
	b = aO - 176
	m.G0 = b
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bn&4294967167 != 67 {
		goto n
	}
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = bp
o:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ao
	bs = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = bs
	if base.I32_wrap_i64(ao) != 67 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 67
	bO = *(*float64)(unsafe.Add(a, uint32(b)+160))
	O = base.I32_trunc_sat_f64_u(bO)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(O)
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*int32)(unsafe.Add(a, uint32(P+O)))
	Q = f + 4
	if uint32(Q) < 8193 {
		goto p
	}
	R = 195
	aQ = m.G0
	g = aQ - 32
	m.G0 = g
	k = Q
e:
	aR = *(*int32)(unsafe.Add(a, _consts[77]))
	if aR != 0 {
		goto q
	}
	Fn3700(m)
	a = m.M
	goto e
n:
	bq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	Fn1507(m, b+144, b+80)
	a = m.M
	aP = m.ExcPending
	if aP == 0 {
		goto o
	}
b:
	return
d:
	bG = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bH
	Fn1656(m, b+96, b+32)
	a = m.M
	bg = m.ExcPending
	if bg != 0 {
		goto b
	}
	aK = *(*float64)(unsafe.Add(a, uint32(b)+96))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = aK
	L = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	bI = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bI
	t = b + 96
	i = b + 16
	bh = m.G0
	c = bh - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	aI = int64(*(*uint32)(unsafe.Add(a, uint32(i)+8)))
	if aI == L {
		goto r
	}
	aL = float64(0)
s:
	*(*float64)(unsafe.Add(a, uint32(t))) = aL
	if aI != 1 {
		goto t
	}
	aM = *(*float64)(unsafe.Add(a, uint32(i)))
	n = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	bJ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c))) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bL
	aj = Fn3803(m, c+16, c)
	a = m.M
	if aj != 2 {
		d = aj
		goto a
	}
	bi = base.B2i32(base.I32_wrap_i64(n) == 2)
	if base.I32_wrap_i64(n) == 2 {
		goto u
	}
	o = aM
v:
	if base.I32_wrap_i64(n) == 2 {
		goto w
	}
	aJ = n
x:
	D = base.I32_wrap_i64(aJ)
	ak = D & -129
	if ak != 67 {
		goto f
	}
	if D != 1 {
		goto f
	}
	if base.F64_eq(o, float64(0)) != 0 {
		goto y
	}
	d = 0
a:
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = 2
	if d != 0 {
		goto z
	}
	aN = float64(1)
A:
	*(*float64)(unsafe.Add(a, uint32(t))) = aN
t:
	m.G0 = c + 32
	bP = *(*float64)(unsafe.Add(a, uint32(b)+96))
	if base.F64_ne(bP, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = aK
g:
	m.G0 = b + 176
	return
c:
	Z = P + s
	aa = 0
	if aa < f {
		goto C
	}
	ab = aa
D:
	*(*int32)(unsafe.Add(a, uint32(Z))) = ab
	if f < 1 {
		goto E
	}
	B = Z + 4
	ac = f
	N = float64(0)
F:
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = N
	aH = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aH
	bD = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	bF = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bF
	Fn1655(m, b+128, b+64, b+48)
	a = m.M
	bf = m.ExcPending
	if bf != 0 {
		goto b
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_gt(j, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto h
	}
	C = base.I32_trunc_sat_f64_s(j)
G:
	if 255 < C {
		goto H
	}
	e = base.F64_convert_i32_s(C)
I:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ah = base.I32_trunc_sat_f64_s(e)
J:
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(ah)
	ai = ac + -1
	if ai != 0 {
		B = B + 1
		ac = ai
		N = base.F64_add(N, float64(1))
		goto F
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
E:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 195
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(s)
	goto d
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(f+11)>>3))+uint32(_consts[84]))))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(U<<1)+uint32(_consts[14]))))
	y = U * 12
	q = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	a1 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[16])))
	if uint32(a1) <= uint32(q) {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15]))) = q + V
	a2 = *(*int32)(unsafe.Add(a, _consts[17]))
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(q)>>4)))) = uint8(a3)
	s = q
	goto c
L:
	s = T
	goto c
M:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(g))) = k
	bx = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bx) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[87]))
	a0 = Fn3670(m, aZ, 33562026, g)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = g + 32
	goto L
N:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))) = p + S
	aW = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(p)>>4)))) = uint8(R)
	T = p
	goto j
q:
	aS = 0
	bt = *(*int64)(unsafe.Add(a, _consts[88]))
	bu = *(*int64)(unsafe.Add(a, _consts[89]))
	ap = bt + bu
	F = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bv = *(*int64)(unsafe.Add(a, _consts[91]))
	if bv < 51 {
		H = F
		goto O
	}
	bw = *(*int64)(unsafe.Add(a, _consts[92]))
	aq = bw << 1
	ar = 134217728
	if aq < ar {
		goto P
	}
	G = ar
Q:
	if F < G {
		goto R
	}
	as = F
S:
	H = as
O:
	at = 134217728
	au = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(au) < uint64(at) {
		goto T
	}
	u = 0
U:
	av = 1048576
	if uint64(av) < uint64(u) {
		goto V
	}
	aw = av
W:
	if uint64(u) < uint64(H) {
		goto X
	}
	ax = H
Y:
	if ap < ax {
		goto Z
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn3719(m, ap)
	a = m.M
Z:
	if uint32(k) < 8193 {
		goto aa
	}
	aT = Fn3720(m, k, R)
	a = m.M
	T = aT
	goto j
P:
	G = aq
	goto Q
R:
	as = G
	goto S
T:
	u = int64(uint64(at-au) >> 2)
	goto U
V:
	aw = u
	goto W
X:
	ax = aw
	goto Y
aa:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[84]))))
	aU = Fn3718(m, w)
	a = m.M
	if aU == 0 {
		goto M
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[14]))))
	x = w * 12
	p = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	aV = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[16])))
	if uint32(aV) <= uint32(p) {
		k = S
		goto e
	}
	goto N
K:
	W = 195
	a4 = m.G0
	h = a4 - 32
	m.G0 = h
	l = V
k:
	a5 = *(*int32)(unsafe.Add(a, _consts[77]))
	if a5 != 0 {
		goto ab
	}
	Fn3700(m)
	a = m.M
	goto k
ac:
	s = Y
	goto c
ad:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bc
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	bC = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bC) >> 20)
	bd = *(*int32)(unsafe.Add(a, _consts[87]))
	be = Fn3670(m, bd, 33562026, h)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = h + 32
	goto ac
ae:
	*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15]))) = r + X
	ba = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(r)>>4)))) = uint8(W)
	Y = r
	goto l
ab:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[88]))
	bz = *(*int64)(unsafe.Add(a, _consts[89]))
	ay = by + bz
	I = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bA = *(*int64)(unsafe.Add(a, _consts[91]))
	if bA < 51 {
		K = I
		goto af
	}
	bB = *(*int64)(unsafe.Add(a, _consts[92]))
	az = bB << 1
	aA = 134217728
	if az < aA {
		goto ag
	}
	J = aA
ah:
	if I < J {
		goto ai
	}
	aB = I
aj:
	K = aB
af:
	aC = 134217728
	aD = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(aD) < uint64(aC) {
		goto ak
	}
	v = 0
al:
	aE = 1048576
	if uint64(aE) < uint64(v) {
		goto am
	}
	aF = aE
an:
	if uint64(v) < uint64(K) {
		goto ao
	}
	aG = K
ap:
	if ay < aG {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn3719(m, ay)
	a = m.M
aq:
	if uint32(l) < 8193 {
		goto ar
	}
	a7 = Fn3720(m, l, W)
	a = m.M
	Y = a7
	goto l
ag:
	J = az
	goto ah
ai:
	aB = J
	goto aj
ak:
	v = int64(uint64(aC-aD) >> 2)
	goto al
am:
	aF = v
	goto an
ao:
	aG = aF
	goto ap
ar:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[84]))))
	a8 = Fn3718(m, z)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[14]))))
	A = z * 12
	r = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[15])))
	a9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[16])))
	if uint32(a9) <= uint32(r) {
		l = X
		goto k
	}
	goto ae
C:
	ab = f
	goto D
h:
	if base.F64_lt(j, float64(0)) != 0 {
		goto as
	}
	ad = 2147483647
at:
	if base.F64_ne(j, j) != 0 {
		goto au
	}
	ae = ad
av:
	C = ae
	goto G
as:
	ad = -2147483648
	goto at
au:
	ae = 0
	goto av
i:
	if base.F64_lt(e, float64(0)) != 0 {
		goto aw
	}
	af = 2147483647
ax:
	if base.F64_ne(e, e) != 0 {
		goto ay
	}
	ag = af
az:
	ah = ag
	goto J
H:
	e = float64(32)
	goto I
aw:
	af = -2147483648
	goto ax
ay:
	ag = 0
	goto az
r:
	aL = float64(1)
	goto s
u:
	o = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(aM))
	goto v
m:
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*int32)(unsafe.Add(a, uint32(bk+an)))
	d = base.B2i32(bl == bj)
	goto a
f:
	E = 0
	if D != 1 {
		d = E
		goto a
	}
	if ak != 67 {
		d = E
		goto a
	}
	if base.F64_ne(o, float64(0)) != 0 {
		d = E
		goto a
	}
	am = base.I32_trunc_sat_f64_u(o)
	if am != 0 {
		an = am
		goto m
	}
	d = 1
	goto a
w:
	aJ = 1
	goto x
y:
	al = base.I32_trunc_sat_f64_u(o)
	if al != 0 {
		an = al
		goto m
	}
	d = 1
	goto a
z:
	aN = float64(0)
	goto A
B:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = bN
	Fn1657(m, l0, b)
	a = m.M
	bm = m.ExcPending
	if bm != 0 {
		goto b
	}
	goto g
	goto g
}
func Fn1707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aV, b, ad, aW, aX, aY, aZ, F, f, g, ae, af, a0, ag, ah, G int32
	var p, a1, a2, a3, a4, h, ai, aj, H, I, q, r, s, a5, ak, a6 int32
	var al, a7, a8, J, K, am, L, N, an, a9, ao, ba, bb, O, t, ap int32
	var P, bc, bd, aq, ar, e, be, Q, i, j, as, at, bf, au, av, R int32
	var u, bg, bh, bi, bj, k, aw, ax, S, T, v, w, x, bk, ay, bl int32
	var az, bm, bn, U, V, aA, W, X, aB, bo, aC, Y, aD, bp, aE, y int32
	var bq, z, A, aF, n, aG, aH, o, Z, br, aa, ab, bs, aI, ac, aJ int32
	var aK, aL, aM, aN, aO, aP, B, bt, bu, aQ int32
	var bv, bw, bx, by, bz, l, aR, aS, c, bA, bB, C, bC, D, d, aT float64
	var E float64
	var bD, bE, bF, bG, bH, bI, bJ, aU, bK, bL, bM, bN, bO, bP, bQ, bR int64
	var bS int64
	aV = m.G0
	b = aV - 80
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch ad {
	case 0:
		goto p
	case 1, 2, 3, 4, 5, 6:
		goto f
	case 7:
		goto q
	default:
	}
	if ad == 67 {
		goto g
	}
f:
	bD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bD&4294967167 != 67 {
		goto r
	}
	bE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bF
s:
	bI = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bJ
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aZ != 195 {
		goto g
	}
	bw = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = base.I32_trunc_sat_f64_u(bw)
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(f+F)))
	ae = g << 1
	af = ae + 6
	if uint32(af) < 8193 {
		goto t
	}
	a0 = Fn3698(m, af, 67)
	a = m.M
	h = a0
h:
	*(*int32)(unsafe.Add(a, uint32(f+h))) = g
	if g == 0 {
		goto i
	}
	ai = g & 3
	if uint32(g) < 4 {
		K = 0
		goto u
	}
	aj = 0
	H = h
	I = F
v:
	q = f + H
	r = 4
	s = f + I
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(s+r))))
	*(*uint16)(unsafe.Add(a, uint32(q+r))) = uint16(a5)
	ak = 6
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(s+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+ak))) = uint16(a6)
	al = 8
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(s+ak))))
	*(*uint16)(unsafe.Add(a, uint32(q+al))) = uint16(a7)
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(s+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(a8)
	J = aj + r
	if g&-4 != J {
		aj = J
		H = H + al
		I = I + r
		goto v
	}
	if ai == 0 {
		goto i
	}
	K = J
u:
	am = 4
	L = K + F + f + am
	N = h + K<<1 + f + am
	an = ai
w:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(a9)
	ao = an + -1
	if ao != 0 {
		L = L + 1
		N = N + 2
		an = ao
		goto w
	}
i:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(h)
g:
	ba = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ba != 0 {
		goto x
	}
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aU
	*(*int64)(unsafe.Add(a, uint32(l3))) = aU
x:
	bK = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bL
	Fn1574(m, b+64, b+32)
	a = m.M
	bb = m.ExcPending
	if bb != 0 {
		goto a
	}
	bM = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l2))) = bN
	O = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	ap = base.I32_trunc_sat_f64_u(bx)
	P = *(*int32)(unsafe.Add(a, uint32(t+ap)))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if bc != 1 {
		goto y
	}
	by = *(*float64)(unsafe.Add(a, uint32(l3)))
	l = by
z:
	aR = float64(0)
	if base.F64_gt(l, aR)|base.F64_lt(l, aR) != 1 {
		e = O
		goto b
	}
	if base.F64_eq(base.F64_abs(l), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = l
		goto A
	}
	aS = base.F64_trunc(l)
	if base.F64_eq(aS, float64(0)) != 0 {
		e = O
		goto b
	}
	c = aS
A:
	if base.F64_le(c, float64(0)) != 0 {
		e = O
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(P)) != 0 {
		e = P
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto j
	}
	e = base.I32_trunc_sat_f64_s(c)
b:
	be = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if be != 195 {
		goto B
	}
	bA = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = base.I32_trunc_sat_f64_u(bA)
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i+Q)))
	as = j << 1
	at = as + 6
	if uint32(at) < 8193 {
		goto C
	}
	bf = Fn3698(m, at, 67)
	a = m.M
	k = bf
k:
	*(*int32)(unsafe.Add(a, uint32(i+k))) = j
	if j == 0 {
		goto l
	}
	aw = j & 3
	if uint32(j) < 4 {
		V = 0
		goto D
	}
	ax = 0
	S = k
	T = Q
E:
	v = i + S
	w = 4
	x = i + T
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(x+w))))
	*(*uint16)(unsafe.Add(a, uint32(v+w))) = uint16(bk)
	ay = 6
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(x+5))))
	*(*uint16)(unsafe.Add(a, uint32(v+ay))) = uint16(bl)
	az = 8
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(x+ay))))
	*(*uint16)(unsafe.Add(a, uint32(v+az))) = uint16(bm)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(x+7))))
	*(*uint16)(unsafe.Add(a, uint32(v+10))) = uint16(bn)
	U = ax + w
	if j&-4 != U {
		ax = U
		S = S + az
		T = T + w
		goto E
	}
	if aw == 0 {
		goto l
	}
	V = U
D:
	aA = 4
	W = V + Q + i + aA
	X = k + V<<1 + i + aA
	aB = aw
F:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(bo)
	aC = aB + -1
	if aC != 0 {
		W = W + 1
		X = X + 2
		aB = aC
		goto F
	}
l:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l2))) = base.F64_convert_i32_u(k)
B:
	bB = *(*float64)(unsafe.Add(a, uint32(l2)))
	Y = base.I32_trunc_sat_f64_u(bB)
	aD = *(*int32)(unsafe.Add(a, uint32(t+Y)))
	if aD != -1 {
		ac = aD
		goto G
	}
	bQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bQ
	bR = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bR
	C = float64(0)
	bp = 0
	aE = *(*int32)(unsafe.Add(a, _consts[1]))
	bC = *(*float64)(unsafe.Add(a, uint32(b)))
	y = aE + base.I32_trunc_sat_f64_u(bC)
	bq = *(*int32)(unsafe.Add(a, uint32(y)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+8))
	A = *(*int32)(unsafe.Add(a, uint32(aE+(bq-z)+-4)))
	if A < bp {
		d = C
		goto c
	}
	aF = *(*int32)(unsafe.Add(a, uint32(y)))
	if -1 < aF {
		ab = aF
		goto m
	}
	bS = *(*int64)(unsafe.Add(a, uint32(b)+8))
	n = base.I32_wrap_i64(bS)
	if 83 <= n {
		goto H
	}
	o = 1
d:
	Z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if -1 < Z {
		goto I
	}
	if A < z {
		d = C
		goto c
	}
	D = base.F64_floor(base.F64_div(base.F64_convert_i32_s(A-z), base.F64_convert_i32_u(o)))
	if base.F64_gt(D, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(D, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aa = base.I32_trunc_sat_f64_s(D)
J:
	if aa < 0 {
		d = C
		goto c
	}
	ab = aa
m:
	d = base.F64_convert_i32_u(ab)
c:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto o
	}
	aI = base.I32_trunc_sat_f64_s(d)
K:
	ac = aI
G:
	aT = float64(0)
	if P-e < ac {
		E = aT
		goto e
	}
	aJ = 1
	aK = ac << (uint(aJ) % 32)
	if aJ <= aK {
		goto L
	}
	E = float64(1)
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 80
	return
q:
	bv = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bv) != 0 {
		goto f
	}
	Fn3696(m, 42, 25464)
	a = m.M
	aX = m.ExcPending
	if aX != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn3696(m, 42, 25464)
	a = m.M
	aW = m.ExcPending
	if aW != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
r:
	bG = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bH
	Fn1507(m, b+64, b+48)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto a
	}
	goto s
t:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(ae+13)>>3))+uint32(_consts[84]))))
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[14]))))
	G = ag * 12
	p = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15])))
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[16])))
	if !(uint32(a1) <= uint32(p)) {
		*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[15]))) = p + ah
		a2 = *(*int32)(unsafe.Add(a, _consts[17]))
		a3 = 67
		*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(p)>>4)))) = uint8(a3)
		h = p
		goto h
	}
	a4 = Fn3698(m, ah, 67)
	a = m.M
	h = a4
	goto h
y:
	bO = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bO
	bP = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bP
	Fn1515(m, b+64, b+16)
	a = m.M
	bd = m.ExcPending
	if bd != 0 {
		goto a
	}
	bz = *(*float64)(unsafe.Add(a, uint32(b)+64))
	l = bz
	goto z
j:
	if base.F64_lt(c, float64(0)) != 0 {
		goto M
	}
	aq = 2147483647
N:
	if base.F64_ne(c, c) != 0 {
		goto O
	}
	ar = aq
P:
	e = ar
	goto b
M:
	aq = -2147483648
	goto N
O:
	ar = 0
	goto P
C:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(as+13)>>3))+uint32(_consts[84]))))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(au<<1)+uint32(_consts[14]))))
	R = au * 12
	u = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15])))
	bg = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[16])))
	if !(uint32(bg) <= uint32(u)) {
		*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[15]))) = u + av
		bh = *(*int32)(unsafe.Add(a, _consts[17]))
		bi = 67
		*(*uint8)(unsafe.Add(a, uint32(bh+int32(uint32(u)>>4)))) = uint8(bi)
		k = u
		goto k
	}
	bj = Fn3698(m, av, 67)
	a = m.M
	k = bj
	goto k
H:
	if !(85 <= uint32(n)) {
		o = 2
		goto d
	}
	if !(87 <= uint32(n)) {
		o = 4
		goto d
	}
	if n == 90 {
		goto Q
	}
	aG = 8
R:
	if n == 89 {
		goto S
	}
	aH = aG
T:
	o = aH
	goto d
Q:
	aG = 4
	goto R
S:
	aH = 2
	goto T
n:
	br = Fn3685(m, D)
	a = m.M
	aa = br
	goto J
I:
	if Z*o+z <= A {
		ab = Z
		goto m
	}
	d = C
	goto c
o:
	bs = Fn3685(m, d)
	a = m.M
	aI = bs
	goto K
L:
	aL = e<<1 + ap
	aM = 2147483647
	if uint32(aL) < uint32(aM) {
		goto U
	}
	aN = aM
V:
	aO = 2147483647
	if uint32(Y) < uint32(aO) {
		goto W
	}
	aP = aO
X:
	B = 0
Y:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(aN+t+4+B))))
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(aP+t+4+B))))
	if bt != bu {
		E = aT
		goto e
	}
	aQ = B + 2
	if aQ < aK {
		B = aQ
		goto Y
	}
	E = float64(1)
	goto e
U:
	aN = aL
	goto V
W:
	aP = Y
	goto X
}
func Fn1757(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, g, h, l, n, o, p, q, r, s, t, u, i, j, v, w int64
	var k, x, y, z, A, B, C, D, d, e, E, F, G, H, I, J int64
	var K, L int64
	var N, a, f, O, P, Q, R, S int32
	var T float64
	c = 0
	N = m.G0
	a = N - 336
	m.G0 = a
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if f&-129 == 67 {
		goto b
	}
	if f < 6 {
		goto b
	}
	T = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(T) == 0) != 0 {
		goto b
	}
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = g
	h = 4676906849163804672
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	l = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = g
	Fn1803(m, a+304, a+176, a+160)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if o&4294967167 != 67 {
		goto d
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
e:
	t = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = t
	u = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = u
	i = 4676909048187060224
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = j
	Fn1803(m, a+240, a+128, a+112)
	b = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = k
	x = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = x
	if k&4294967167 != 67 {
		goto f
	}
	y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = z
c:
	C = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	d = 4676911247210315776
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = e
	E = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = F
	Fn1710(m, a+304, a+80, a+64)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = H
	Fn1710(m, a+272, a+48, a+32)
	b = m.M
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = L
	Fn1710(m, l0, a+16, a)
	b = m.M
	m.G0 = a + 336
	return
b:
	Fn3696(m, 42, 48504)
	b = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	r = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = r
	s = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	Fn1507(m, a+240, a+144)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto e
f:
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = B
	Fn1507(m, a+240, a+96)
	b = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn1761(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, d, G, H, q, h, r, I, i, j, s, t, g, n, u int32
	var v, o, w, x, y, p, J, K int32
	var L, N, k, e, c, z, O, f, A, B, l float64
	var C, D, P, Q, E, R, S int64
	F = m.G0
	b = F - 96
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 72 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(G+base.I32_trunc_sat_f64_u(L))))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(H)
a:
	m.G0 = b + 96
	return
i:
	if 11 < uint32(d+-80) {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = q + base.I32_trunc_sat_f64_u(N)
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if r != -1 {
		p = r
		goto d
	}
	k = float64(0)
	I = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+8))
	j = *(*int32)(unsafe.Add(a, uint32(q+(I-i)+-4)))
	if j < 0 {
		c = k
		goto b
	}
	if 83 <= uint32(d) {
		goto k
	}
	g = 1
c:
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if -1 < n {
		goto l
	}
	if j < i {
		c = k
		goto b
	}
	e = base.F64_floor(base.F64_div(base.F64_convert_i32_s(j-i), base.F64_convert_i32_u(g)))
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	o = base.I32_trunc_sat_f64_s(e)
m:
	if o < 0 {
		c = k
		goto b
	}
	w = o
n:
	c = base.F64_convert_i32_u(w)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto f
	}
	p = base.I32_trunc_sat_f64_s(c)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(p)
	goto a
j:
	C = 4644900065679245312
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = 195
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	Fn1760(m, b+80, b+32, b+16)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto g
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+80))
	E = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = z
	if base.I32_wrap_i64(E) == 1 {
		f = z
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn1515(m, b+80, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto g
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+80))
	f = O
o:
	A = float64(0)
	if base.F64_gt(f, A)|base.F64_lt(f, A) != 1 {
		goto h
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		l = f
		goto p
	}
	B = base.F64_trunc(f)
	if base.F64_eq(B, float64(0)) != 0 {
		goto h
	}
	l = B
p:
	if base.F64_le(l, float64(0)) == 0 {
		goto q
	}
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
k:
	if !(85 <= uint32(d)) {
		g = 2
		goto c
	}
	if !(87 <= uint32(d)) {
		g = 4
		goto c
	}
	if d == 90 {
		goto r
	}
	s = 8
s:
	if d == 89 {
		goto t
	}
	t = s
u:
	g = t
	goto c
r:
	s = 4
	goto s
t:
	t = 2
	goto u
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto v
	}
	u = 2147483647
w:
	if base.F64_ne(e, e) != 0 {
		goto x
	}
	v = u
y:
	o = v
	goto m
l:
	if n*g+i <= j {
		w = n
		goto n
	}
	c = k
	goto b
v:
	u = -2147483648
	goto w
x:
	v = 0
	goto y
f:
	if base.F64_lt(c, float64(0)) != 0 {
		goto z
	}
	x = 2147483647
A:
	if base.F64_ne(c, c) != 0 {
		goto B
	}
	y = x
C:
	p = y
	goto d
z:
	x = -2147483648
	goto A
B:
	y = 0
	goto C
g:
	return
q:
	if base.F64_gt(l, float64(9.007199254740991e+15)) != 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4845873199050653695
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	goto a
}
func Fn1796(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, af, ag, z, A, ah, ai, B, aj, ak, al, am, an, ao int64
	var ap, b, C, d, c, D, aq, ar, i, E, F, G, H, p, q, I int32
	var as, J, at, au, K, L, N, r, av, O, aw, ax, s, P, ay, Q int32
	var az, aA, R, aB, aC, j, S, t, u, T, U, aD, V, aE, aF, W int32
	var X, Y, aG, aH, aI, aJ, Z, aa, ab, f, ac, k, v, w, x, ad int32
	var ae, aK, aL, y int32
	var l, aM, g, h, n, e, aN float64
	o = 0
	ap = m.G0
	b = ap - 128
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = o
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	Fn1928(m, b+112, b+64)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if z == o {
		e = l
		goto a
	}
	aM = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = base.I32_trunc_sat_f64_u(aM)
	if z != 7 {
		goto g
	}
	if C == 0 {
		e = l
		goto a
	}
g:
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	c = d + C
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if D != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)))
	i = aq
i:
	E = i + -1
	if E < 0 {
		n = l
		R = D
		goto j
	}
	F = 12
	G = c + F
	H = i
	g = l
	p = i*F + d + -4
	q = E
k:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if I != 0 {
		goto l
	}
	as = *(*int32)(unsafe.Add(a, uint32(G)))
	J = d + as + q*20
	L = J
	N = J + 18
m:
	r = H + -1
	A = int64(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	av = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(av)
	if A == 5 {
		h = g
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	O = Fn1677(m, b+48)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto c
	}
	if base.F64_le(g, base.F64_convert_i32_s(O)) == 0 {
		h = g
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, _consts[93]))
	s = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if s != 0 {
		goto n
	}
	P = G
o:
	ay = *(*int32)(unsafe.Add(a, uint32(P)))
	if s != 0 {
		goto p
	}
	Q = 20
q:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(d+ay+Q*r+16))))
	if az&2 != 0 {
		h = g
		goto b
	}
	h = base.F64_convert_i32_s(O + 1)
b:
	if 0 < r {
		H = r
		g = h
		p = p + -12
		q = q + -1
		goto k
	}
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	n = h
	R = aA
j:
	if R&65535 != 0 {
		goto r
	}
	aB = *(*int32)(unsafe.Add(a, uint32(c)))
	j = aB
s:
	S = j + -1
	if S < 0 {
		e = n
		goto a
	}
	t = j*12 + d + -4
	u = S
	T = j
t:
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if U != 0 {
		goto u
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = d + aD + u*20
	X = V
	Y = V + 18
v:
	B = int64(*(*uint8)(unsafe.Add(a, uint32(Y))))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	aG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = base.F64_convert_i32_s(aG)
	if B == 5 {
		goto d
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	aH = Fn1677(m, b+32)
	a = m.M
	aI = m.ExcPending
	if aI != 0 {
		goto c
	}
	if base.F64_le(n, base.F64_convert_i32_s(aH)) == 0 {
		goto d
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	Fn1774(m, b+80, b+16, b)
	a = m.M
	aJ = m.ExcPending
	if aJ != 0 {
		goto c
	}
d:
	Z = -1
	aa = T + Z
	if 0 < aa {
		t = t + -12
		u = u + Z
		T = aa
		goto t
	}
	e = n
a:
	aN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto e
	}
	f = base.I32_trunc_sat_f64_u(e)
w:
	ac = base.I32_trunc_sat_f64_u(aN)
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	v = k + ac
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(w) <= uint32(f) {
		y = k
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if uint32(x) <= uint32(f) {
		y = k
		goto f
	}
	if uint32(w) < uint32(x) {
		goto x
	}
	ad = x
y:
	ae = (ad - f) << 3
	if ae == 0 {
		goto z
	}
	aK = *(*int32)(unsafe.Add(a, uint32(v)+4))
	base.MemoryFill(m, k+aK+f<<3, int32(0), ae)
z:
	aL = *(*int32)(unsafe.Add(a, _consts[1]))
	y = aL
f:
	*(*int32)(unsafe.Add(a, uint32(y+ac))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 128
	return
h:
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	i = ar
	goto i
l:
	at = *(*int32)(unsafe.Add(a, _consts[93]))
	au = *(*int32)(unsafe.Add(a, uint32(d+at+I*24)+8))
	K = p + au
	L = K
	N = K + 9
	goto m
c:
	return
n:
	P = d + ax + s*24 + 8
	goto o
p:
	Q = 12
	goto q
r:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = aC
	goto s
u:
	aE = *(*int32)(unsafe.Add(a, _consts[93]))
	aF = *(*int32)(unsafe.Add(a, uint32(d+aE+U*24)+8))
	W = t + aF
	X = W
	Y = W + 9
	goto v
e:
	if base.F64_gt(e, float64(0)) != 0 {
		goto A
	}
	ab = 0
B:
	f = ab
	goto w
A:
	ab = -1
	goto B
x:
	ad = w
	goto y
}
func Fn1829(m *base.Module) int32 {
	a := m.M
	var E, b, g, F, h, i, j, e, d, G, H, I, c, f, k, l int32
	var n, J, K, L, N, O, P, Q, R, o int32
	var p, q, r, s, t, S, u, v, w, x, T, U, y, z, A, B int64
	var V, W, C, D, X, Y, Z, aa int64
	_ = O
	E = m.G0
	b = E - 352
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, _consts[94]))
	if g != 0 {
		o = g
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	i = 7
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[14]))))
	e = h * 12
	d = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	G = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	if uint32(G) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = d + j
	H = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(d)>>4)))) = uint8(i)
	c = d
d:
	f = F + c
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
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(c)
	p = 4658604378607845376
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	q = 4679891473477402624
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = q
	r = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	Fn1812(m, b+288, b+176, b+160, b+144, 10)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = 4677890912070664192
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	w = 4692281457693949952
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = w
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn1812(m, b+288, b+128, b+112, b+96, 10)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 4658639562979934208
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = 4679892023233216512
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	B = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn1812(m, b+288, b+80, b+64, b+48, 10)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4635329916471083008
	N = *(*int32)(unsafe.Add(a, _consts[95]))
	if N != 0 {
		goto g
	}
	O = Fn1828(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
g:
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = 4679804612058808320
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	X = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	Fn1812(m, b+288, b+32, b+16, b, 10)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[94]))
	o = R
b:
	m.G0 = b + 352
	return o
c:
	I = Fn3698(m, j, i)
	a = m.M
	c = I
	goto d
e:
	n = k
	goto f
a:
	return 0
}
func Fn1937(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, f, c, o, p, q, r, s, t, u, h, i, v, w, x, d int64
	var y, z, j, A, B, k, C, D, E, F, l, n, G, H int64
	var I, b, g, J, K, L, N, O, P, Q, R, S, T, U, V, W int32
	var X int32
	var Y, Z, aa float64
	e = 0
	I = m.G0
	b = I - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if f == e {
		goto d
	}
	if f != 7 {
		goto f
	}
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(Y) == 0 {
		goto d
	}
f:
	g = base.I32_wrap_i64(f)
	if uint32(g+-1) < 2 {
		goto e
	}
	if g == 195 {
		goto e
	}
	if g != 67 {
		goto g
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	o = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = r
	Fn1910(m, b+240, b+176, b+160, b+144)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
h:
	u = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = u
	h = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	if base.I32_wrap_i64(h) != 72 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	Z = *(*float64)(unsafe.Add(a, uint32(b)+272))
	L = *(*int32)(unsafe.Add(a, uint32(K+base.I32_trunc_sat_f64_u(Z))+12))
	if L != 0 {
		goto c
	}
	Fn1881(m, b+224, 72)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = Fn1831(m)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(O)
	i = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	Q = Fn3803(m, b+128, b+112)
	a = m.M
	switch Q {
	case 0, 2:
		goto c
	default:
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	y = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	Fn1661(m, l0, b+16, b)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
b:
	m.G0 = b + 320
	return
d:
	Fn3696(m, 42, 4816)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	goto h
a:
	return
c:
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	A = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	k = 4676960725233565696
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn1760(m, b+256, b+96, b+80)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if T != 6 {
		goto i
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn2476(m, b+304, b+48, b+32)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
i:
	V = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if V != 0 {
		goto j
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+272))
	if base.I32_trunc_sat_f64_u(aa) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4676812291163815936
		goto b
	}
j:
	G = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn1714(m, l0, b+64)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, k, P, l, Q, r, n, h, s, t, R, c, g, S, T int32
	var u, v, w, o, i, U, V, W, X, d, Y, x, j, y, Z, aa int32
	var ab, ac int32
	var ad, ae, p, z, A, B, C, D, E, f, F, af float64
	var G, H, I, ag, ah, ai, aj, ak, al, J, am, an, ao, ap, K, q int64
	var L, aq, N, e, ar, as, at, au, av, aw, ax, ay, az, aA int64
	O = m.G0
	b = O - 288
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto b
	}
	if k < 6 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 6 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn1778(m, b+272, b+160, b+144, 1083501751)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	r = b + 240
	n = b + 128
	h = b + 112
	s = 1
	t = 0
	J = 0
	R = m.G0
	c = R - 96
	m.G0 = c
	g = Fn3767(m, t, 6)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = an
	Fn3773(m, g, t, c+48)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	Fn3773(m, g, s, c+32)
	a = m.M
	K = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	Fn3773(m, g, 2, c+16)
	a = m.M
	q = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch S + -53 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		f = float64(0)
	}
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	u = base.I32_trunc_sat_f64_s(f)
j:
	if u&1 != 0 {
		goto k
	}
	F = base.F64_convert_i32_s(s)
l:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = F
	L = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn3773(m, g, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(g)
	m.G0 = c + 96
	af = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4679910714930888704
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[14]))))
	o = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if uint32(U) <= uint32(i) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = i + w
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
	d = i
n:
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	j = x + d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 7
	y = d + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(56))
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn3773(m, d, 0, b+96)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn3773(m, d, 1, b+80)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn3773(m, d, 2, b+64)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn3773(m, d, 3, b+48)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn3773(m, d, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3773(m, d, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn3773(m, d, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 288
	return
c:
	Fn3696(m, 42, 55168)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn2118(m, b+272, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn3696(m, 42, 55120)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 55080)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if base.I32_trunc_sat_f64_u(p) == 75264 {
		goto o
	}
	D = float64(0)
p:
	if q == 6 {
		goto q
	}
	E = float64(0)
r:
	f = E
	goto d
i:
	if base.I32_trunc_sat_f64_u(p) == 75368 {
		goto s
	}
	B = float64(0)
t:
	if q == 6 {
		goto u
	}
	C = float64(0)
v:
	f = C
	goto d
h:
	if base.I32_trunc_sat_f64_u(p) == 75352 {
		goto w
	}
	z = float64(0)
x:
	if q == 6 {
		goto y
	}
	A = float64(0)
z:
	f = A
	goto d
w:
	z = float64(1)
	goto x
y:
	A = z
	goto z
s:
	B = float64(1)
	goto t
u:
	C = B
	goto v
o:
	D = float64(1)
	goto p
q:
	E = D
	goto r
e:
	T = Fn3685(m, f)
	a = m.M
	u = T
	goto j
k:
	F = float64(4)
	goto l
m:
	X = Fn3698(m, w, 72)
	a = m.M
	d = X
	goto n
}
func Fn1952(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var O, b, k, P, l, Q, r, n, h, s, t, R, c, g, S, T int32
	var u, v, w, o, i, U, V, W, X, d, Y, x, j, y, Z, aa int32
	var ab, ac int32
	var ad, ae, p, z, A, B, C, D, E, f, F, af float64
	var G, H, I, ag, ah, ai, aj, ak, al, J, am, an, ao, ap, K, q int64
	var L, aq, N, e, ar, as, at, au, av, aw, ax, ay, az, aA int64
	O = m.G0
	b = O - 288
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto b
	}
	if k < 6 {
		goto b
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0) != 0 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P != 6 {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = G
	if l&-129 == 67 {
		goto c
	}
	if l < 6 {
		goto c
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ae) == 0) != 0 {
		goto c
	}
	H = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = H
	I = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = I
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = H
	Fn1778(m, b+272, b+160, b+144, 1083501751)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	r = b + 240
	n = b + 128
	h = b + 112
	s = 1
	t = 0
	J = 0
	R = m.G0
	c = R - 96
	m.G0 = c
	g = Fn3767(m, t, 6)
	a = m.M
	am = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = an
	Fn3773(m, g, t, c+48)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ap
	Fn3773(m, g, s, c+32)
	a = m.M
	K = 2
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = K
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = K
	Fn3773(m, g, 2, c+16)
	a = m.M
	q = int64(*(*uint32)(unsafe.Add(a, uint32(h)+8)))
	p = *(*float64)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	switch S + -53 {
	case 0:
		goto g
	case 1:
		goto h
	case 2:
		goto i
	default:
		f = float64(0)
	}
d:
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	u = base.I32_trunc_sat_f64_s(f)
j:
	if u&1 != 0 {
		goto k
	}
	F = base.F64_convert_i32_s(s)
l:
	*(*float64)(unsafe.Add(a, uint32(c)+80)) = F
	L = 1
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = L
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	aq = *(*int64)(unsafe.Add(a, uint32(c)+80))
	*(*int64)(unsafe.Add(a, uint32(c))) = aq
	Fn3773(m, g, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(r)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(r))) = base.F64_convert_i32_u(g)
	m.G0 = c + 96
	af = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4679911264686702592
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 0
	v = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[14]))))
	o = v * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if uint32(U) <= uint32(i) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15]))) = i + w
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	W = 72
	*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
	d = i
n:
	Y = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	j = x + d
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = Y
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 7
	y = d + 16
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	base.MemoryFill(m, x+y, int32(0), int32(56))
	N = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	Fn3773(m, d, 0, b+96)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	Fn3773(m, d, 1, b+80)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn3773(m, d, 2, b+64)
	a = m.M
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	Fn3773(m, d, 3, b+48)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ay
	Fn3773(m, d, 4, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn3773(m, d, 5, b+16)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	Fn3773(m, d, 6, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 51
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(d)
	m.G0 = b + 288
	return
c:
	Fn3696(m, 42, 55168)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aA
	Fn2118(m, b+272, b+176)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	Fn3696(m, 42, 55120)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn3696(m, 42, 55080)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	if base.I32_trunc_sat_f64_u(p) == 75264 {
		goto o
	}
	D = float64(0)
p:
	if q == 6 {
		goto q
	}
	E = float64(0)
r:
	f = E
	goto d
i:
	if base.I32_trunc_sat_f64_u(p) == 75368 {
		goto s
	}
	B = float64(0)
t:
	if q == 6 {
		goto u
	}
	C = float64(0)
v:
	f = C
	goto d
h:
	if base.I32_trunc_sat_f64_u(p) == 75352 {
		goto w
	}
	z = float64(0)
x:
	if q == 6 {
		goto y
	}
	A = float64(0)
z:
	f = A
	goto d
w:
	z = float64(1)
	goto x
y:
	A = z
	goto z
s:
	B = float64(1)
	goto t
u:
	C = B
	goto v
o:
	D = float64(1)
	goto p
q:
	E = D
	goto r
e:
	T = Fn3685(m, f)
	a = m.M
	u = T
	goto j
k:
	F = float64(4)
	goto l
m:
	X = Fn3698(m, w, 72)
	a = m.M
	d = X
	goto n
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, c, u, f, v, w, x, y, g, z, d, h, A, B, i int32
	var j, k, l, C, D, E, F int32
	var e, n, G, H, I, J, K, L, N, O, P, Q, o, R, S, p int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var q, af, ag, ah, ai, r, s float64
	t = m.G0
	b = t - 240
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 == 67 {
		goto c
	}
	if c < 6 {
		goto c
	}
	n = e & 4294967295
	q = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(n == 7)&base.B2i32(base.I32_trunc_sat_f64_u(q) == 0) != 0 {
		goto c
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G&4294967167 == 67 {
		goto e
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if H&4294967167 != 67 {
		goto f
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(l2))) = O
e:
	if c != 9 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = q
	if n != 9 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn1928(m, b+224, b+128)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = base.I32_trunc_sat_f64_u(af)
	if f == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v+f))))
	if w != 0 {
		goto a
	}
h:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = o
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	p = 4676641866861510656
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn1803(m, b+208, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if y != 6 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(ag) != 79640 {
		goto a
	}
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = z + base.I32_trunc_sat_f64_u(ah)
	h = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if A == g {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	Fn1738(m, l0, b+48, b+32, 1, h)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
d:
	m.G0 = b + 240
	return
c:
	Fn3696(m, 42, 46584)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	Fn1507(m, b+224, b+144)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		goto g
	}
b:
	return
a:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	Fn1567(m, b+160, b+80, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	ai = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if base.I32_trunc_sat_f64_u(ai) != 0 {
		goto j
	}
	r = float64(0)
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if E == 7 {
		goto l
	}
	s = float64(1)
m:
	*(*float64)(unsafe.Add(a, uint32(l0))) = s
	goto d
i:
	if h&33 == 0 {
		l = g
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	j = 0
	if j < i {
		goto o
	}
	k = j
p:
	l = k
n:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn1604(m, l0, b+16, b, 1, l)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto b
	}
	goto d
o:
	k = i
	goto p
j:
	r = float64(1)
	goto k
l:
	s = r
	goto m
}
func Fn2093(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, L, N, u, O, P, Q, R, S, v, T, U, V, W, X, w int64
	var Y, Z, aa, g, x, y, ab, ac, ad, ae int64
	var af, b, h, c, p, z, A, B, q, i, ag, ah, ai, d, j, C int32
	var aj, ak, D, E, F, r, k, al, am, an, e, l, G, ao, H, I int32
	var J, s, n, ap, aq, ar, f, o, K, as, at int32
	var au, av, aw float64
	t = 0
	af = m.G0
	b = af - 336
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = t
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	c = h + l1
	au = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = au
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = base.I64_extend_i32_u(p)
	switch p + -67 {
	case 0:
		goto c
	case 1, 2, 3, 4:
		goto d
	case 5:
		goto e
	default:
	}
	if p == 195 {
		goto f
	}
d:
	Fn3696(m, 42, 47728)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	av = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = av
	aw = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aw
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	x = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	y = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn3641(m, l0, b+48, b+32, b+16, b)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	m.G0 = b + 336
	return
f:
	H = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	I = 72
	J = int32(*(*uint16)(unsafe.Add(a, uint32(H<<1)+uint32(_consts[14]))))
	s = H * 12
	n = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	ap = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[16])))
	if uint32(ap) <= uint32(n) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15]))) = n + J
	aq = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(aq+int32(uint32(n)>>4)))) = uint8(I)
	f = n
h:
	o = h + f
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = f + 16
	K = 0
	*(*int32)(unsafe.Add(a, uint32(o))) = K
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	Fn3770(m, f, K, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(f)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	Fn1709(m, b+304, b+176, b+160)
	a = m.M
	as = m.ExcPending
	if as != 0 {
		goto a
	}
	goto b
c:
	D = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	E = 72
	F = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[14]))))
	r = D * 12
	k = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15])))
	al = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[16])))
	if uint32(al) <= uint32(k) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))) = k + F
	am = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(am+int32(uint32(k)>>4)))) = uint8(E)
	e = k
j:
	l = h + e
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e + 16
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = G
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn3770(m, e, G, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(e)
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	Fn1701(m, b+304, b+80, b+64)
	a = m.M
	ao = m.ExcPending
	if ao != 0 {
		goto a
	}
	goto b
e:
	z = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	A = 72
	B = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[14]))))
	q = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15])))
	ag = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[16])))
	if uint32(ag) <= uint32(i) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[15]))) = i + B
	ah = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(ah+int32(uint32(i)>>4)))) = uint8(A)
	d = i
l:
	j = h + d
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = d + 16
	C = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	Fn3770(m, d, C, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(d)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn1759(m, b+304, b+128, b+112)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto b
k:
	ai = Fn3698(m, B, A)
	a = m.M
	d = ai
	goto l
a:
	return
i:
	an = Fn3698(m, F, E)
	a = m.M
	e = an
	goto j
g:
	ar = Fn3698(m, J, I)
	a = m.M
	f = ar
	goto h
}
func Fn2101(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, f, c, E, l, n, F, o, p, G, H, I, q, J int32
	var K, g, L, N, O, h, P, Q, r, R, S, T, U, i, s, V int32
	var W, t, X, Y, d, u, Z, aa, v, w, ab, x, y, ac, ad, ae int32
	var z, af, ag, j, ah, ai, aj, k, ak, al, A, am, an, ao, ap, aq int32
	var ar, as, at float64
	var au, av, e, aw, ax, ay, az, aA, aB, B, aC, aD, aE, aF, aG, aH int64
	var aI, aJ, aK int64
	C = m.G0
	b = C - 144
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 30 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if f&-129 == 67 {
		goto d
	}
	if f < 5 {
		goto d
	}
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ar) == 0) != 0 {
		goto d
	}
	as = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(as)
	if c == 0 {
		goto b
	}
	E = 0
	l = *(*int32)(unsafe.Add(a, _consts[77]))
	if l == E {
		goto b
	}
	n = int32(uint32(c) >> 4)
	if uint32(c) < uint32(l) {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, _consts[78]))
	o = int32(uint32(c) >> 5)
	p = F + o&134217472 + o&224
	au = *(*int64)(unsafe.Add(a, uint32(p)))
	av = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if au&(int64(1)<<(uint(base.I64_extend_i32_u(n))%64))&(av^-1) == 0 {
		goto j
	}
i:
	G = *(*int32)(unsafe.Add(a, _consts[79]))
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(G+int32(uint32(c)>>9)))) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, _consts[17]))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(I+n))))
	if q == 30 {
		goto b
	}
	if q == 246 {
		goto b
	}
	J = 30
	K = *(*int32)(unsafe.Add(a, _consts[80]))
	g = int32(uint32(c) >> 13)
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+g))))
	switch L + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1592(m, b+128, b+96, b+80, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(at))+8))
	if s != 0 {
		goto m
	}
	d = -1
e:
	u = i + c
	Z = *(*int32)(unsafe.Add(a, uint32(u)+20))
	if Z <= d {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = d
n:
	if c == 0 {
		goto a
	}
	aa = 0
	v = *(*int32)(unsafe.Add(a, _consts[77]))
	if v == aa {
		goto a
	}
	w = int32(uint32(c) >> 4)
	if uint32(c) < uint32(v) {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, _consts[78]))
	x = int32(uint32(c) >> 5)
	y = ab + x&134217472 + x&224
	aH = *(*int64)(unsafe.Add(a, uint32(y)))
	aI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	if aH&(int64(1)<<(uint(base.I64_extend_i32_u(w))%64))&(aI^-1) == 0 {
		goto p
	}
o:
	ac = *(*int32)(unsafe.Add(a, _consts[79]))
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(ac+int32(uint32(c)>>9)))) = uint8(ad)
p:
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ae+w))))
	if z == 30 {
		goto a
	}
	if z == 246 {
		goto a
	}
	af = 30
	ag = *(*int32)(unsafe.Add(a, _consts[80]))
	j = int32(uint32(c) >> 13)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag+j))))
	switch ah + -1 {
	case 0:
		goto q
	case 1:
		goto r
	default:
	}
a:
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aK
	m.G0 = b + 144
	return
d:
	Fn3696(m, 42, 52992)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3696(m, 42, 52936)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(c)>>4)))) = uint8(J)
	goto b
l:
	if c&8191 != 0 {
		goto b
	}
	goto f
k:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[82]))
	h = O + g*12
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	if P&8 == N {
		r = g
		goto s
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	r = Q
s:
	R = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	S = base.I32_rem_u_s(c-r<<13, R)
	if S == 0 {
		goto f
	}
	goto b
c:
	return
m:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	V = Fn2102(m, b+48)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto c
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(V)
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	t = Fn2103(m, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto c
	}
	if t == -1 {
		d = -1
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(i+s+t<<2)))
	d = Y + -1
	goto e
g:
	ao = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(ao+int32(uint32(c)>>4)))) = uint8(af)
	goto a
r:
	if c&8191 != 0 {
		goto a
	}
	goto g
q:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[82]))
	k = aj + j*12
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	if ak&8 == ai {
		A = j
		goto t
	}
	al = *(*int32)(unsafe.Add(a, uint32(k)+8))
	A = al
t:
	am = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	an = base.I32_rem_u_s(c-A<<13, am)
	if an == 0 {
		goto g
	}
	goto a
	goto a
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var G, b, c, d, H, l, n, I, J, K, L, N, O, o, p, q int32
	var r, s, P, Q, t, u, v, w, R, e, x, y, S, z, h, i int32
	var j, A, k int32
	var T, U, f, V, g, W float64
	var X, Y, B, Z, aa, ab, ac, ad, C, ae, af, ag, ah, D, E, ai int64
	var aj, ak, al, F int64
	G = m.G0
	b = G - 160
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	d = c + base.I32_trunc_sat_f64_u(T)
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	l = c + H
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	I = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	J = Fn2102(m, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	B = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(J)
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	L = Fn2103(m, b+96, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c+I+L<<2))) = -1
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if C == 1 {
		o = l3
		goto f
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	Fn1524(m, b+144, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	o = b + 144
f:
	U = *(*float64)(unsafe.Add(a, uint32(o)))
	f = base.F64_add(base.F64_mul(U, float64(8)), base.F64_convert_i32_s(n))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto c
	}
	r = base.I32_trunc_sat_f64_s(f)
g:
	*(*int64)(unsafe.Add(a, uint32(c+r))) = -1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if s == 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+s)+4))
	if C == 1 {
		t = l3
		goto i
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn1524(m, b+144, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	t = b + 144
i:
	V = *(*float64)(unsafe.Add(a, uint32(t)))
	g = base.F64_add(base.F64_mul(V, float64(8)), base.F64_convert_i32_s(P))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto d
	}
	w = base.I32_trunc_sat_f64_s(g)
j:
	*(*int64)(unsafe.Add(a, uint32(c+w))) = -2251799813685248
h:
	R = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = R + 1
	e = *(*int32)(unsafe.Add(a, uint32(d)+20))
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(e)
	E = int64(*(*uint32)(unsafe.Add(a, uint32(l3)+8)))
	W = *(*float64)(unsafe.Add(a, uint32(l3)))
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	x = Fn3803(m, b+16, b)
	a = m.M
	if x != 2 {
		z = x
		goto k
	}
	if E == 2 {
		goto b
	}
	if E&4294967167 != 67 {
		goto b
	}
	if e != 0 {
		goto b
	}
	y = base.I32_trunc_sat_f64_u(W)
	if y == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+y)))
	z = base.B2i32(S == 0)
k:
	if z == 0 {
		goto b
	}
l:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if h <= e {
		k = e
		goto e
	}
	i = e
	j = c + (n + e<<3)
m:
	al = *(*int64)(unsafe.Add(a, uint32(j)))
	if al != -1 {
		k = i
		goto e
	}
	A = i + 1
	if h != A {
		i = A
		j = j + 8
		goto m
	}
	k = h
e:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = k
b:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	m.G0 = b + 160
	return
a:
	return
c:
	if base.F64_lt(f, float64(0)) != 0 {
		goto n
	}
	p = 2147483647
o:
	if base.F64_ne(f, f) != 0 {
		goto p
	}
	q = p
q:
	r = q
	goto g
n:
	p = -2147483648
	goto o
p:
	q = 0
	goto q
d:
	if base.F64_lt(g, float64(0)) != 0 {
		goto r
	}
	u = 2147483647
s:
	if base.F64_ne(g, g) != 0 {
		goto t
	}
	v = u
u:
	w = v
	goto j
r:
	u = -2147483648
	goto s
t:
	v = 0
	goto u
}
func Fn2167(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var ai, bw, bx, aj, F, by, bz, ak, al, G, am, H, an, ao, s, ap int64
	var aq, ar, bA, bB, bC, as, I, bD, bE, at, au, J, av, K, aw, ax int64
	var t, ay, az, aA, bF, bG, bH, aB, L, bI, bJ, aC, aD, N, aE, O int64
	var aF, aG, u, aH, aI, aJ, bK, bL, bM, aK, P, bN, bO, aL, aM, Q int64
	var aN, R, aO, aP, v, aQ, aR, aS, bP int64
	var S, T, c, bQ, aT, d, aU, e float64
	var aV, aW, b, U, aX, aY, aZ, a0, f, a1, a2, g, bR, w, V, bS int32
	var a3, x, a4, a5, bT, h, n, bU, bV, bW, W, bX, a6, X, y, bY int32
	var bZ, a7, b0, b1, b2, b3, a8, a9, b4, i, o, b5, b6, b7, Y, b8 int32
	var ba, Z, z, b9, ca, bb, cb, cc, cd, ce, bc, bd, aa, A, cf, cg int32
	var ch, be, ci, j, p, cj, ck, cl, ab, cm, bf, ac, B, cn, co, bg int32
	var cp, cq, cr, cs, k, ad, bh, bi, C, ae, ct, bj, bk, bl, bm, bn int32
	var bo, bp, af, D, cu, cv, cw, bq, cx, l, q, cy, cz, cA, ag, cB int32
	var br, ah, E, cC, cD, bs, cE, cF, cG, cH, r, bt, bu, bv int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = bR, bV, b0, b3, b6, cb, ce, ck, cp, cs, cz, cE, cH
	ai = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	S = *(*float64)(unsafe.Add(a, uint32(l3)))
	T = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = base.F64_sub(S, T)
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto c
	}
	b = base.I32_trunc_sat_f64_s(c)
p:
	bQ = *(*float64)(unsafe.Add(a, uint32(l1)))
	U = base.I32_trunc_sat_f64_u(bQ)
	aX = 2147483647
	if uint32(U) < uint32(aX) {
		goto q
	}
	aY = aX
r:
	aT = base.F64_convert_i32_u(aY)
	d = base.F64_add(base.F64_add(S, S), aT)
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto d
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto d
	}
	f = base.I32_trunc_sat_f64_s(d)
s:
	aU = base.F64_add(T, T)
	e = base.F64_add(aU, aT)
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto e
	}
	g = base.I32_trunc_sat_f64_s(e)
t:
	bR = base.B2i32(f <= g)
	if f <= g {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	V = g
u:
	bS = int32(*(*uint16)(unsafe.Add(a, uint32(w+4+V))))
	if 255 < uint32(bS) {
		goto v
	}
	a3 = V + 2
	if f <= a3 {
		goto f
	}
	V = a3
	goto u
c:
	if base.F64_lt(c, float64(0)) != 0 {
		goto w
	}
	aV = 2147483647
x:
	if base.F64_ne(c, c) != 0 {
		goto y
	}
	aW = aV
z:
	b = aW
	goto p
w:
	aV = -2147483648
	goto x
y:
	aW = 0
	goto z
d:
	if base.F64_lt(d, float64(0)) != 0 {
		goto A
	}
	aZ = 2147483647
B:
	if base.F64_ne(d, d) != 0 {
		goto C
	}
	a0 = aZ
D:
	f = a0
	goto s
q:
	aY = U
	goto r
A:
	aZ = -2147483648
	goto B
C:
	a0 = 0
	goto D
e:
	if base.F64_lt(e, float64(0)) != 0 {
		goto E
	}
	a1 = 2147483647
F:
	if base.F64_ne(e, e) != 0 {
		goto G
	}
	a2 = a1
H:
	g = a2
	goto t
E:
	a1 = -2147483648
	goto F
G:
	a2 = 0
	goto H
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(r)
	if b < 1 {
		goto g
	}
	if x == 0 {
		goto g
	}
	bt = 4
	base.MemoryCopy(m, w+r+bt, w+base.I32_trunc_sat_f64_u(base.F64_add(aU, base.F64_convert_i32_u(U+bt))), x)
g:
	bu = 0
	if bu < b {
		goto I
	}
	bv = bu
J:
	*(*int32)(unsafe.Add(a, uint32(w+r))) = bv
	return
K:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[84]))))
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<1)+uint32(_consts[14]))))
	af = bo * 12
	D = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15])))
	cu = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[16])))
	if uint32(cu) <= uint32(D) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[15]))) = D + bp
	cv = *(*int32)(unsafe.Add(a, _consts[17]))
	cw = 67
	*(*uint8)(unsafe.Add(a, uint32(cv+int32(uint32(D)>>4)))) = uint8(cw)
	r = D
	goto a
f:
	a8 = b + 6
	if uint32(a8) < 8193 {
		goto M
	}
	a9 = 195
	b4 = m.G0
	i = b4 - 32
	m.G0 = i
	o = a8
h:
	b5 = *(*int32)(unsafe.Add(a, _consts[77]))
	if b5 != 0 {
		goto N
	}
	Fn3700(m)
	a = m.M
	goto h
v:
	x = b << 1
	a4 = x + 6
	if uint32(a4) < 8193 {
		goto K
	}
	a5 = 67
	bT = m.G0
	h = bT - 32
	m.G0 = h
	n = a4
i:
	bU = *(*int32)(unsafe.Add(a, _consts[77]))
	if bU != 0 {
		goto O
	}
	Fn3700(m)
	a = m.M
	goto i
P:
	r = a7
	goto a
Q:
	b0 = 0
	b1 = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = b1
	*(*int32)(unsafe.Add(a, uint32(h))) = n
	bA = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(bA) >> 20)
	b2 = *(*int32)(unsafe.Add(a, _consts[87]))
	b3 = Fn3670(m, b2, 33562026, h)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = h + 32
	goto P
R:
	*(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15]))) = y + a6
	bZ = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(bZ+int32(uint32(y)>>4)))) = uint8(a5)
	a7 = y
	goto j
O:
	bV = 0
	bw = *(*int64)(unsafe.Add(a, _consts[88]))
	bx = *(*int64)(unsafe.Add(a, _consts[89]))
	aj = bw + bx
	F = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	by = *(*int64)(unsafe.Add(a, _consts[91]))
	if by < 51 {
		H = F
		goto S
	}
	bz = *(*int64)(unsafe.Add(a, _consts[92]))
	ak = bz << 1
	al = 134217728
	if ak < al {
		goto T
	}
	G = al
U:
	if F < G {
		goto V
	}
	am = F
W:
	H = am
S:
	an = 134217728
	ao = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(ao) < uint64(an) {
		goto X
	}
	s = 0
Y:
	ap = 1048576
	if uint64(ap) < uint64(s) {
		goto Z
	}
	aq = ap
aa:
	if uint64(s) < uint64(H) {
		goto ab
	}
	ar = H
ac:
	if aj < ar {
		goto ad
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn3719(m, aj)
	a = m.M
ad:
	if uint32(n) < 8193 {
		goto ae
	}
	bW = Fn3720(m, n, a5)
	a = m.M
	a7 = bW
	goto j
T:
	G = ak
	goto U
V:
	am = G
	goto W
X:
	s = int64(uint64(an-ao) >> 2)
	goto Y
Z:
	aq = s
	goto aa
ab:
	ar = aq
	goto ac
ae:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[84]))))
	bX = Fn3718(m, W)
	a = m.M
	if bX == 0 {
		goto Q
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(W<<1)+uint32(_consts[14]))))
	X = W * 12
	y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[15])))
	bY = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[16])))
	if uint32(bY) <= uint32(y) {
		n = a6
		goto i
	}
	goto R
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(k)
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	if f <= g {
		goto af
	}
	bh = 2147483647
	if uint32(k) < uint32(bh) {
		goto ag
	}
	bi = bh
ah:
	C = bi
	ae = g
ai:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(ad+4+ae))))
	*(*uint8)(unsafe.Add(a, uint32(ad+C)+4)) = uint8(ct)
	bj = C + 1
	if bj < C {
		goto aj
	}
	bk = bj
ak:
	bl = ae + 2
	if bl < f {
		C = bk
		ae = bl
		goto ai
	}
af:
	bm = 0
	if bm < b {
		goto al
	}
	bn = bm
am:
	*(*int32)(unsafe.Add(a, uint32(ad+k))) = bn
	return
M:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(b+13)>>3))+uint32(_consts[84]))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(bc<<1)+uint32(_consts[14]))))
	aa = bc * 12
	A = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15])))
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[16])))
	if uint32(cf) <= uint32(A) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[15]))) = A + bd
	cg = *(*int32)(unsafe.Add(a, _consts[17]))
	ch = 195
	*(*uint8)(unsafe.Add(a, uint32(cg+int32(uint32(A)>>4)))) = uint8(ch)
	k = A
	goto b
ao:
	k = bb
	goto b
ap:
	cb = 0
	cc = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(i+16))) = cc
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	bF = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = int64(uint64(bF) >> 20)
	cd = *(*int32)(unsafe.Add(a, _consts[87]))
	ce = Fn3670(m, cd, 33562026, i)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = i + 32
	goto ao
aq:
	*(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15]))) = z + ba
	ca = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(ca+int32(uint32(z)>>4)))) = uint8(a9)
	bb = z
	goto k
N:
	b6 = 0
	bB = *(*int64)(unsafe.Add(a, _consts[88]))
	bC = *(*int64)(unsafe.Add(a, _consts[89]))
	as = bB + bC
	I = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bD = *(*int64)(unsafe.Add(a, _consts[91]))
	if bD < 51 {
		K = I
		goto ar
	}
	bE = *(*int64)(unsafe.Add(a, _consts[92]))
	at = bE << 1
	au = 134217728
	if at < au {
		goto as
	}
	J = au
at:
	if I < J {
		goto au
	}
	av = I
av:
	K = av
ar:
	aw = 134217728
	ax = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(ax) < uint64(aw) {
		goto aw
	}
	t = 0
ax:
	ay = 1048576
	if uint64(ay) < uint64(t) {
		goto ay
	}
	az = ay
az:
	if uint64(t) < uint64(K) {
		goto aA
	}
	aA = K
aB:
	if as < aA {
		goto aC
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn3719(m, as)
	a = m.M
aC:
	if uint32(o) < 8193 {
		goto aD
	}
	b7 = Fn3720(m, o, a9)
	a = m.M
	bb = b7
	goto k
as:
	J = at
	goto at
au:
	av = J
	goto av
aw:
	t = int64(uint64(aw-ax) >> 2)
	goto ax
ay:
	az = t
	goto az
aA:
	aA = az
	goto aB
aD:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[84]))))
	b8 = Fn3718(m, Y)
	a = m.M
	if b8 == 0 {
		goto ap
	}
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(Y<<1)+uint32(_consts[14]))))
	Z = Y * 12
	z = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[15])))
	b9 = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[16])))
	if uint32(b9) <= uint32(z) {
		o = ba
		goto h
	}
	goto aq
an:
	be = 195
	ci = m.G0
	j = ci - 32
	m.G0 = j
	p = bd
l:
	cj = *(*int32)(unsafe.Add(a, _consts[77]))
	if cj != 0 {
		goto aE
	}
	Fn3700(m)
	a = m.M
	goto l
aF:
	k = bg
	goto b
aG:
	cp = 0
	cq = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = cq
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	bK = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(bK) >> 20)
	cr = *(*int32)(unsafe.Add(a, _consts[87]))
	cs = Fn3670(m, cr, 33562026, j)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = j + 32
	goto aF
aH:
	*(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15]))) = B + bf
	co = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(co+int32(uint32(B)>>4)))) = uint8(be)
	bg = B
	goto m
aE:
	ck = 0
	bG = *(*int64)(unsafe.Add(a, _consts[88]))
	bH = *(*int64)(unsafe.Add(a, _consts[89]))
	aB = bG + bH
	L = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bI = *(*int64)(unsafe.Add(a, _consts[91]))
	if bI < 51 {
		O = L
		goto aI
	}
	bJ = *(*int64)(unsafe.Add(a, _consts[92]))
	aC = bJ << 1
	aD = 134217728
	if aC < aD {
		goto aJ
	}
	N = aD
aK:
	if L < N {
		goto aL
	}
	aE = L
aM:
	O = aE
aI:
	aF = 134217728
	aG = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(aG) < uint64(aF) {
		goto aN
	}
	u = 0
aO:
	aH = 1048576
	if uint64(aH) < uint64(u) {
		goto aP
	}
	aI = aH
aQ:
	if uint64(u) < uint64(O) {
		goto aR
	}
	aJ = O
aS:
	if aB < aJ {
		goto aT
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn3719(m, aB)
	a = m.M
aT:
	if uint32(p) < 8193 {
		goto aU
	}
	cl = Fn3720(m, p, be)
	a = m.M
	bg = cl
	goto m
aJ:
	N = aC
	goto aK
aL:
	aE = N
	goto aM
aN:
	u = int64(uint64(aF-aG) >> 2)
	goto aO
aP:
	aI = u
	goto aQ
aR:
	aJ = aI
	goto aS
aU:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[84]))))
	cm = Fn3718(m, ab)
	a = m.M
	if cm == 0 {
		goto aG
	}
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(ab<<1)+uint32(_consts[14]))))
	ac = ab * 12
	B = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[15])))
	cn = *(*int32)(unsafe.Add(a, uint32(ac)+uint32(_consts[16])))
	if uint32(cn) <= uint32(B) {
		p = bf
		goto l
	}
	goto aH
ag:
	bi = k
	goto ah
aj:
	bk = 2147483647
	goto ak
al:
	bn = b
	goto am
L:
	bq = 67
	cx = m.G0
	l = cx - 32
	m.G0 = l
	q = bp
n:
	cy = *(*int32)(unsafe.Add(a, _consts[77]))
	if cy != 0 {
		goto aV
	}
	Fn3700(m)
	a = m.M
	goto n
aW:
	r = bs
	goto a
aX:
	cE = 0
	cF = *(*int32)(unsafe.Add(a, _consts[85]))
	*(*int32)(unsafe.Add(a, uint32(l+16))) = cF
	*(*int32)(unsafe.Add(a, uint32(l))) = q
	bP = *(*int64)(unsafe.Add(a, _consts[86]))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = int64(uint64(bP) >> 20)
	cG = *(*int32)(unsafe.Add(a, _consts[87]))
	cH = Fn3670(m, cG, 33562026, l)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = l + 32
	goto aW
aY:
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15]))) = E + br
	cD = *(*int32)(unsafe.Add(a, _consts[17]))
	*(*uint8)(unsafe.Add(a, uint32(cD+int32(uint32(E)>>4)))) = uint8(bq)
	bs = E
	goto o
aV:
	cz = 0
	bL = *(*int64)(unsafe.Add(a, _consts[88]))
	bM = *(*int64)(unsafe.Add(a, _consts[89]))
	aK = bL + bM
	P = int64(*(*uint32)(unsafe.Add(a, _consts[90])))
	bN = *(*int64)(unsafe.Add(a, _consts[91]))
	if bN < 51 {
		R = P
		goto aZ
	}
	bO = *(*int64)(unsafe.Add(a, _consts[92]))
	aL = bO << 1
	aM = 134217728
	if aL < aM {
		goto a0
	}
	Q = aM
a1:
	if P < Q {
		goto a2
	}
	aN = P
a3:
	R = aN
aZ:
	aO = 134217728
	aP = int64(*(*uint32)(unsafe.Add(a, _consts[85])))
	if uint64(aP) < uint64(aO) {
		goto a4
	}
	v = 0
a5:
	aQ = 1048576
	if uint64(aQ) < uint64(v) {
		goto a6
	}
	aR = aQ
a7:
	if uint64(v) < uint64(R) {
		goto a8
	}
	aS = R
a9:
	if aK < aS {
		goto ba
	}
	*(*int64)(unsafe.Add(a, _consts[88])) = 0
	Fn3719(m, aK)
	a = m.M
ba:
	if uint32(q) < 8193 {
		goto bb
	}
	cA = Fn3720(m, q, bq)
	a = m.M
	bs = cA
	goto o
a0:
	Q = aL
	goto a1
a2:
	aN = Q
	goto a3
a4:
	v = int64(uint64(aO-aP) >> 2)
	goto a5
a6:
	aR = v
	goto a7
a8:
	aS = aR
	goto a9
bb:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[84]))))
	cB = Fn3718(m, ag)
	a = m.M
	if cB == 0 {
		goto aX
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(ag<<1)+uint32(_consts[14]))))
	ah = ag * 12
	E = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[15])))
	cC = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[16])))
	if uint32(cC) <= uint32(E) {
		q = br
		goto n
	}
	goto aY
I:
	bv = b
	goto J
}
func Fn2176(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, G, H, q, c, r, I, J, s, d, t, u, v, i, K, L int64
	var N, O, w, P, Q int64
	var R, b, x, y, l, j, S, T, U, V, f, W, z, k, A, B int32
	var n, e, g, X, Y, C, Z, h, aa, ab, D, ac, ad, o int32
	var ae, E, F float64
	p = 0
	R = m.G0
	b = R - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	x = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	y = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[14]))))
	l = x * 12
	j = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15])))
	S = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16])))
	if uint32(S) <= uint32(j) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[15]))) = j + y
	T = *(*int32)(unsafe.Add(a, _consts[17]))
	U = 72
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(j)>>4)))) = uint8(U)
	f = j
e:
	W = 0
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	k = z + f
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = W
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 4
	A = f + 16
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	base.MemoryFill(m, z+A, int32(0), int32(32))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(f)
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	B = 0
	Fn3773(m, f, B, b+80)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	e = n + base.I32_trunc_sat_f64_u(ae)
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if g == B {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if X != 0 {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	h = g
a:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	if uint32(h) < 3 {
		goto h
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 2 < uint32(aa) {
		goto i
	}
h:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
b:
	u = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = v
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = u
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn3641(m, b+112, b+64, b+48, b+32, b+16)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(w+-1) {
		goto k
	}
	E = *(*float64)(unsafe.Add(a, uint32(b)+112))
	F = float64(0)
	o = base.F64_gt(E, F) | base.F64_lt(E, F)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(o)
	m.G0 = b + 192
	return
d:
	V = Fn3698(m, y, 72)
	a = m.M
	f = V
	goto e
g:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	c = *(*int64)(unsafe.Add(a, uint32(n+Y)))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
		h = g
		goto a
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		h = g
		goto a
	}
	if c&4398046511104 != 0 {
		C = b + 128
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		Z = *(*int32)(unsafe.Add(a, uint32(e)))
		h = Z
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	h = g
	goto a
i:
	ab = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(n+ab)+16))
	if d == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = t
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
		goto b
	}
	if !(18444492273895866367 < uint64(d)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
		goto b
	}
	if d&4398046511104 != 0 {
		D = b + 128
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto b
j:
	return
k:
	if base.B2i32(w == 0) != 0 {
		o = 0
		goto c
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	ad = Fn3682(m, b)
	a = m.M
	o = ad
	goto c
}
func Fn2214(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, u, v, k, w, x, y, l, z, A, B, C, c, n, D, E int64
	var e, F, G, H, I, J, K, L, N int64
	var O, b, P, Q, R, S, o, p, h, f, T, U, V, W, d, X int32
	var q, g, r, Y, s, i, Z, aa, ab, t, ac, ad, ae, af int32
	var ag, ah, ai, aj, ak float64
	j = 0
	O = m.G0
	b = O - 256
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if P != 11 {
		goto d
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	Fn1572(m, b+240, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ag))
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	Fn1571(m, b+240, b+128)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ah))
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn2175(m, b+240, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 11
	ai = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(ai))
	o = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(o<<1)+uint32(_consts[14]))))
	h = o * 12
	f = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[16])))
	if uint32(T) <= uint32(f) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15]))) = f + p
	U = *(*int32)(unsafe.Add(a, _consts[17]))
	V = 72
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(f)>>4)))) = uint8(V)
	d = f
f:
	X = 0
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	g = q + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	r = d + 16
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	base.MemoryFill(m, q+r, int32(0), int32(32))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(d)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn1573(m, b+240, b+96, b+80)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_eq(aj, float64(0)) != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	i = s + d
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
h:
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	if Z == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if aa == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	c = *(*int64)(unsafe.Add(a, uint32(s+ab)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	if C != 11 {
		goto j
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	F = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	Fn1592(m, b+224, b+64, b+48, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	Fn1573(m, b+240, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+240))
	if base.F64_ne(ak, float64(0)) != 0 {
		goto h
	}
g:
	m.G0 = b + 256
	return
d:
	Fn3696(m, 42, 58216)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	W = Fn3698(m, p, 72)
	a = m.M
	d = W
	goto f
j:
	Fn3696(m, 42, 49120)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = n
	goto c
i:
	if c&4398046511104 != 0 {
		t = b + 240
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn2293(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, A, B, C, D, d, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, e, f, S, T, U, V, g, h, W, X int64
	var i, j float64
	k = m.G0
	a = k - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto c
	}
	l = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(l-(a+336)) < 131073 {
		goto c
	}
	Fn1428(m, a+336)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = z
	Fn3808(m, a+304, a+192, 401504, 1714544)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = B
	Fn2285(m, a+320, a+176)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	Fn3808(m, a+240, a+160, 370864, 1714616)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	E = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = E
	if 1 < uint64(d+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(a)+304))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto b
	}
d:
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	Fn3808(m, a+240, a+96, 370840, 1714760)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn3808(m, a+272, a+80, 370944, 1714832)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = e
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = V
	Fn2289(m, a+256, a+64, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a))) = h
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = g
	W = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = X
	Fn2472(m, l0, a+16, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = a + 2384
	return
a:
	return
b:
	H = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = I
	Fn3808(m, a+288, a+128, 370864, 1714688)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = K
	Fn2372(m, l0, a+112)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto f
e:
	if d == 0 {
		goto d
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	r = Fn3682(m, a+144)
	b = m.M
	if r == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn2322(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, e, f, c, s, g, t, u, v int32
	var w, x, y, z int32
	var h, i, A, B, d, C, D, E, F, G, j, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V int64
	var W, X float64
	_, _ = p, q
	k = m.G0
	b = k - 4384
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+256)) < 131073 {
		goto b
	}
	Fn1428(m, b+256)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	h = 4692241875275350016
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	Fn2273(m, b+2336, b+176, b+160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	p = 0
	C = *(*int64)(unsafe.Add(a, _consts[97]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	q = 8
	D = *(*int64)(unsafe.Add(a, _consts[98]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = D
	E = *(*int64)(unsafe.Add(a, _consts[99]))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, _consts[100]))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	W = *(*float64)(unsafe.Add(a, uint32(b)+2336))
	G = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	Fn2465(m, l0, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = 2
	Fn1512(m, b+240, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(b)+240))
	c = f + base.I32_trunc_sat_f64_u(X)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(G)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(s)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = W
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	if g != 0 {
		goto d
	}
	t = Fn3776(m, 494952)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(t)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	Fn2021(m, b+2336, b+96, 1702880, b+80)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
e:
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2304)) = 4692246135882907648
	K = int64(*(*uint32)(unsafe.Add(a, uint32(b)+248)))
	if 33030144 <= uint32(b+2336) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+2336)) < 131073 {
		goto c
	}
	Fn1428(m, b+2336)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	if K != 0 {
		goto f
	}
	Fn3696(m, 42, 363600)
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
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto e
f:
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Fn1560(m, b+2320, b+64, 401488, b+48, 1711736, 1)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, _consts[102]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, _consts[103]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	T = *(*int64)(unsafe.Add(a, uint32(l0)))
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	Fn2227(m, b+2320, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	m.G0 = b + 4384
	return
}
func Fn2483(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn1428(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1707(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	y = Fn3670(m, x, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn3808(m, b+288, b+128, 497432, 1723912)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn2464(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1668(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 2647 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[104])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+288)) < 131073 {
		goto b
	}
	Fn1428(m, b+288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn2009(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn3808(m, b+272, b+144, 57376, 1724416)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn2469(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn2022(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 2647 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[104])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2497(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn1428(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1627(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	y = Fn3670(m, x, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn3808(m, b+288, b+128, 57424, 1725208)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn2464(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1585(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 2647 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[104])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, j, k, f, l, n, o, p, q, r, g, h, s, t, u int32
	var d, v, w int32
	var e, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, c, U, V, W, X, Y, Z, aa, ab int64
	var ac float64
	_ = w
	i = m.G0
	b = i - 2368
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+288)) < 131073 {
		goto b
	}
	Fn1428(m, b+288)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f == 195 {
		goto e
	}
	if f != 67 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn2216(m, l0, b+192, b+176, b+160)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	m.G0 = b + 2368
	return
a:
	return
g:
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	v = *(*int32)(unsafe.Add(a, _consts[87]))
	w = Fn3670(m, v, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn3808(m, b+272, b+144, 497512, 1725424)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if p == 6 {
		goto h
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	Fn2469(m, b+256, b+128, b+112, b+96, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	goto c
e:
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	Fn1582(m, l0, b+240, b+224, b+208)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto c
h:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = base.I32_trunc_sat_f64_u(ac)
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	if 2647 <= uint32(h) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = c
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	s = *(*int32)(unsafe.Add(a, uint32(h<<2)+uint32(_consts[104])))
	m.T0[s].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+256, base.I64_extend_i32_u(g)|8589934592, b+64, b+48, b+32, b+16, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2504(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, h, o, p, q, r, s, t, i, j, u, v, w int32
	var d, x, y int32
	var e, f, z, A, B, C, g, D, E, F, G, H, I, J, K, L int64
	var N, O, P, c, Q, R, S, T, U, V int64
	var W float64
	_ = y
	k = m.G0
	b = k - 2400
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn1428(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = e
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h == 195 {
		goto e
	}
	if h != 67 {
		goto f
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	Fn1702(m, l0, b+176, b+160, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	m.G0 = b + 2400
	return
a:
	return
g:
	w = m.G0
	d = w - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33561488
	*(*int32)(unsafe.Add(a, uint32(d))) = 33561850
	x = *(*int32)(unsafe.Add(a, _consts[87]))
	y = Fn3670(m, x, 33561868, d)
	a = m.M
	Fn2090(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = I
	Fn3808(m, b+288, b+128, 497544, 1725712)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if r == 6 {
		goto h
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = P
	Fn2464(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto c
e:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = g
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	Fn1664(m, l0, b+224, b+208, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto c
h:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+288))
	i = base.I32_trunc_sat_f64_u(W)
	j = *(*int32)(unsafe.Add(a, uint32(t+i)))
	if 2647 <= uint32(j) {
		goto g
	}
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2376)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	u = *(*int32)(unsafe.Add(a, uint32(j<<2)+uint32(_consts[104])))
	m.T0[u].(func(*base.Module, int32, int64, int32, int32, int32, int32, int32))(m, b+240, base.I64_extend_i32_u(i)|4294967296, b+64, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn3714(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, o, b, g, c, p, q, r, X, s, e, t, u, v, h, w int32
	var Y, x, y, z, A, B, C, D, E, Z, j, F, G, f, i, aa int32
	var ab, ac, ad, k, H, I, l, ae, af, J, n, ag, d, K, ah, ai int32
	var L, aj, ak, N, al, am, O, P, an, ao int32
	var Q, ap, R, S, aq, T, U, V, ar, as int64
	W = 0
	o = *(*int32)(unsafe.Add(a, _consts[82]))
	b = o + l0*12
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))))
	p = c << 3
	q = 1
	if uint32(q) < uint32(p) {
		goto d
	}
	r = q
e:
	X = *(*int32)(unsafe.Add(a, _consts[78]))
	Q = int64(*(*uint16)(unsafe.Add(a, uint32(b))))
	s = W
	e = X + l0<<8
	t = r
f:
	ap = *(*int64)(unsafe.Add(a, uint32(e)))
	u = e + 16
	R = *(*int64)(unsafe.Add(a, uint32(u)))
	v = e + 8
	S = *(*int64)(unsafe.Add(a, uint32(v)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_popcnt(R&S)*Q + aq
	T = 0
	*(*int64)(unsafe.Add(a, uint32(v))) = T
	if l1 != 0 {
		goto g
	}
	U = T
h:
	V = ap & (S | U)
	*(*int64)(unsafe.Add(a, uint32(e))) = V
	*(*int64)(unsafe.Add(a, uint32(u))) = 0
	h = s + base.I32_wrap_i64(base.I64_popcnt(V))
	w = t + -1
	if w != 0 {
		s = h
		e = e + 32
		t = w
		goto f
	}
	if h != 0 {
		goto i
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if Y&4 == 0 {
		goto b
	}
	x = g << 2
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[106])))
	if y == 0 {
		goto b
	}
	z = y + -1
	if z != l0 {
		goto j
	}
	E = x + 34236768
k:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(E))) = Z
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
b:
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(j)
	F = 3
	G = c & F
	if uint32((c+-1)&255) < uint32(F) {
		H = j
		goto l
	}
	f = 0
m:
	i = 0
	aa = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(aa+l0+f))) = uint8(i)
	ab = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(ab+l0+f+1))) = uint8(i)
	ac = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(ac+l0+f+2))) = uint8(i)
	ad = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(ad+l0+f+3))) = uint8(i)
	k = f + 4
	if c&252 != k {
		f = k
		goto m
	}
	if G == 0 {
		goto n
	}
	H = k
l:
	I = G
	l = H + l0
o:
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(af+l))) = uint8(ae)
	J = I + -1
	if J != 0 {
		I = J
		l = l + 1
		goto o
	}
n:
	if 15 <= uint32((c+-2)&255) {
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))))
	if 7 < uint32(n) {
		goto c
	}
	ag = n + 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(c<<5+n<<2)+uint32(_consts[108]))) = l0
	return
d:
	r = p
	goto e
g:
	U = R ^ -1
	goto h
a:
	return
i:
	al = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(al)
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = as + base.I64_extend_i32_u(h)*Q
	am = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[109]))))
	if uint32(am) <= uint32(h) {
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if O&4 != 0 {
		goto a
	}
	P = g << 2
	an = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	ao = O | 4
	*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[106]))) = l0 + 1
	goto a
j:
	A = z
p:
	B = o + A*12
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if C == 0 {
		goto b
	}
	D = C + -1
	if D != l0 {
		A = D
		goto p
	}
	E = B + 8
	goto k
c:
	d = l0
	K = c
q:
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[80]))
	*(*uint8)(unsafe.Add(a, uint32(ai+d))) = uint8(ah)
	L = int32(uint32(d)>>3) & 536870904
	ar = *(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[110])))
	*(*int64)(unsafe.Add(a, uint32(L)+uint32(_consts[110]))) = int64(1)<<(uint(base.I64_extend_i32_u(d))%64) | ar
	aj = *(*int32)(unsafe.Add(a, _consts[111]))
	*(*int32)(unsafe.Add(a, _consts[111])) = aj + 1
	ak = *(*int32)(unsafe.Add(a, _consts[112]))
	if uint32(ak) <= uint32(d) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[112])) = d
r:
	N = K + -1
	if N != 0 {
		d = d + 1
		K = N
		goto q
	}
	goto a
	goto a
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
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
	ae = *(*int32)(unsafe.Add(a, _consts[82]))
	e = ae + l1*12
	c = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	j = l0 << (uint(z) % 32)
	b = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[113]))))
	A = int32(uint32(i) >> 4)
	if 23 < uint32(l0+-32) {
		goto e
	}
	if uint32(b) <= uint32(c) {
		l = c
		goto a
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
	ag = *(*int32)(unsafe.Add(a, _consts[78]))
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
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[14]))))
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
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[14]))))
	al = *(*int32)(unsafe.Add(a, _consts[78]))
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
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114]))) = V
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15]))) = V
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(p)
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16]))) = p<<(uint(U)%32) + i
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if W&1 != 0 {
		aa = z
		goto i
	}
	X = 1
	ao = W | X
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(ao)
	ap = 0
	Y = *(*int32)(unsafe.Add(a, _consts[115]))
	q = *(*int32)(unsafe.Add(a, _consts[116]))
	aq = *(*int32)(unsafe.Add(a, _consts[117]))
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
	*(*int32)(unsafe.Add(a, _consts[117])) = w
	ar = 0
	x = Fn1424(m, Y, w<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[115])) = x
	if x == ar {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, _consts[116]))
	y = as
	Z = x
j:
	*(*int32)(unsafe.Add(a, _consts[116])) = y + 1
	*(*int32)(unsafe.Add(a, uint32(Z+y<<2))) = l1
	aa = X
i:
	return aa
e:
	if !(uint32(c) < uint32(b)) {
		g = b
		goto c
	}
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))))
	ai = *(*int32)(unsafe.Add(a, _consts[78]))
	f = c & -64
	E = c
n:
	au = *(*int64)(unsafe.Add(a, uint32(ah<<3+34152064+int32(uint32(f)>>3))))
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
	am = int32(*(*uint16)(unsafe.Add(a, uint32(L)+uint32(_consts[118]))))
	an = *(*int32)(unsafe.Add(a, _consts[78]))
	h = d & -64
	Q = d
r:
	ax = *(*int64)(unsafe.Add(a, uint32(am<<3+34152064+int32(uint32(h)>>3))))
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
func Fn3793(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.M
	var S, b, T, c, j, p, U, z, i, q, r, V, k, s, A, f int32
	var t, l, B, W, C, D, X, Y, Z, E, F, G, d, g, e, H int32
	var I, aa, J, u, ab, K, v, L, ac, ad, N, w, x, ae, O, y int32
	var af, n, P int32
	var h float64
	var o, Q, R int64
	S = m.G0
	b = S - 48
	m.G0 = b
	if base.F64_lt(l1, float64(0)) != 0 {
		goto d
	}
	h = l1
	c = l0
e:
	if base.F64_lt(h, float64(9.007199254740992e+15)) == 0 {
		goto b
	}
	if base.F64_ne(h, base.F64_trunc(h)) != 0 {
		goto b
	}
	o = base.I64_trunc_sat_f64_u(h)
	j = 0
	p = 1
f:
	Q = 10
	R = base.I64_div_u_s(o, Q)
	U = base.I32_wrap_i64(o-R*Q) | 48
	*(*uint8)(unsafe.Add(a, uint32(b+16+j))) = uint8(U)
	z = 1
	i = j + z
	if 9 < uint64(o) {
		o = R
		j = i
		p = p + z
		goto f
	}
	if i&3 == 0 {
		s = c
		A = i
		goto g
	}
	q = 0
	r = b + 15
h:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(r+i))))
	*(*uint8)(unsafe.Add(a, uint32(c+q))) = uint8(V)
	k = q + 1
	if p&3 != k {
		q = k
		r = r + -1
		goto h
	}
	s = c + k
	A = i - k
g:
	if uint32(j) < 3 {
		G = s
		goto i
	}
	f = s
	t = A
j:
	l = b + 12 + t
	B = 3
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l+B))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	C = 1
	D = 2
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint8)(unsafe.Add(a, uint32(f+C))) = uint8(X)
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+C))))
	*(*uint8)(unsafe.Add(a, uint32(f+D))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(f+B))) = uint8(Z)
	E = f + 4
	F = t + -4
	if F != 0 {
		f = E
		t = F
		goto j
	}
	G = E
i:
	P = G - l0
k:
	m.G0 = b + 48
	return P
d:
	T = 45
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(T)
	h = base.F64_neg(l1)
	c = l0 + 1
	goto e
b:
	d = Fn3792(m, h, b+16, b+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = g + 1
	if 20 < g {
		goto c
	}
	if e < d {
		goto c
	}
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, c, b+16, d)
l:
	H = e - d
	if H == 0 {
		goto m
	}
	base.MemoryFill(m, c+d, int32(48), H)
m:
	n = c + e
a:
	P = n - l0
	goto k
c:
	if 20 < uint32(g) {
		goto n
	}
	if e == 0 {
		goto o
	}
	base.MemoryCopy(m, c, b+16, e)
o:
	I = c + e
	aa = 46
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(aa)
	J = I + 1
	u = d - e
	if u == 0 {
		goto p
	}
	base.MemoryCopy(m, J, b+16+e, u)
p:
	n = J + u
	goto a
n:
	if uint32(g) < 4294967290 {
		goto q
	}
	ab = 11824
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ab)
	K = c + 2
	v = g ^ -1
	if v == 0 {
		goto r
	}
	base.MemoryFill(m, K, int32(48), v)
r:
	L = K + v
	if d == 0 {
		goto s
	}
	base.MemoryCopy(m, L, b+16, d)
s:
	n = L + d
	goto a
q:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ac)
	if 2 <= d {
		goto t
	}
	x = c + 1
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ae = m.G0
	O = 16
	y = ae - O
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = b
	af = Fn3672(m, x, 33561778, b)
	a = m.M
	m.G0 = y + O
	n = x + af
	goto a
t:
	ad = 46
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(ad)
	N = c + 2
	w = d + -1
	if w == 0 {
		goto v
	}
	base.MemoryCopy(m, N, b+16|1, w)
v:
	x = N + w
	goto u
}
func Fn3848(m *base.Module, l0 float64) float64 {
	i := m.M
	var w, g, x int32
	var h int64
	var j, b, k, l, n, c, a, e, f, o, p, q, r, s, t, u float64
	var v, d float64
	w = m.G0
	g = w - 16
	m.G0 = g
	h = int64(uint64(base.I64_reinterpret_f64(l0))>>32) & 2147483647
	if 1072243195 < uint64(h) {
		if 2146435071 < uint64(h) {
			d = base.F64_sub(l0, l0)
		} else {
			x = Fn3838(m, l0, g)
			i = m.M
			c = *(*float64)(unsafe.Add(i, uint32(g)))
			a = base.F64_mul(c, c)
			e = base.F64_mul(a, a)
			f = *(*float64)(unsafe.Add(i, uint32(g)+8))
			switch x & 3 {
			default:
				o = float64(1)
				p = base.F64_mul(a, float64(0.5))
				q = base.F64_sub(o, p)
				d = base.F64_add(q, base.F64_add(base.F64_sub(base.F64_sub(o, q), p), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f))))
			case 1:
				r = base.F64_mul(c, a)
				d = base.F64_neg(base.F64_sub(c, base.F64_add(base.F64_mul(r, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(r, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f))))
			case 2:
				s = float64(1)
				t = base.F64_mul(a, float64(0.5))
				u = base.F64_sub(s, t)
				d = base.F64_neg(base.F64_add(u, base.F64_add(base.F64_sub(base.F64_sub(s, u), t), base.F64_sub(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(e, e), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(c, f)))))
			case 3:
				v = base.F64_mul(c, a)
				d = base.F64_sub(c, base.F64_add(base.F64_mul(v, float64(0.16666666666666632)), base.F64_sub(base.F64_mul(a, base.F64_sub(base.F64_mul(f, float64(0.5)), base.F64_mul(v, base.F64_add(base.F64_mul(base.F64_mul(a, e), base.F64_add(base.F64_mul(a, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), f)))
			}
		}
	} else {
		if uint64(h) < 1044816030 {
			d = float64(1)
		} else {
			j = float64(1)
			b = base.F64_mul(l0, l0)
			k = base.F64_mul(b, float64(0.5))
			l = base.F64_sub(j, k)
			n = base.F64_mul(b, b)
			d = base.F64_add(l, base.F64_add(base.F64_sub(base.F64_sub(j, l), k), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(n, n), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, math.Float64frombits(uint64(0x8000000000000000))))))
		}
	}
	m.G0 = g + 16
	return d
}
