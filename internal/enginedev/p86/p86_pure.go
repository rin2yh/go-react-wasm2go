package p86

import (
	base "github.com/rin2yh/goreact/internal/enginedev/base"
	_ "github.com/rin2yh/goreact/internal/enginedev/p85"
	"math"
	"unsafe"
)

func Fn60(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, o, p, q, f, g, h, r, s, t, u, v int32
	var c, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, i int64
	var d, j, e, k, U float64
	l = m.G0
	b = l - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+208)) < 131073 {
		goto b
	}
	Fn1437(m, b+208)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn3826(m, b+192, b+112, 147848, 1295720)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if y == 1 {
		f = b + 192
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn1533(m, b+128, b+96)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	f = b + 128
d:
	d = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	h = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if h&8772 == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn3826(m, b+176, b+80, 145080, 1295792)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l3))) = E
g:
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if s != 7 {
		goto h
	}
	U = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(U) == 0 {
		goto c
	}
h:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn3826(m, b+160, b+64, 146928, 1295864)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Fn59(m, b+128, l1, b+48, b+32, b+16)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn3826(m, b+144, b, 148128, 1295936)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		S = *(*int64)(unsafe.Add(a, uint32(b)+152))
		*(*int64)(unsafe.Add(a, uint32(l3)+8)) = S
		T = *(*int64)(unsafe.Add(a, uint32(b)+144))
		*(*int64)(unsafe.Add(a, uint32(l3))) = T
		goto g
	}
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		g = 0
		goto i
	}
	j = float64(4.294967296e+09)
	e = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), j)), d)
	if base.F64_lt(e, float64(0)) != 0 {
		goto j
	}
	k = e
k:
	g = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(k))
i:
	h = g
	goto f
j:
	k = base.F64_add(e, j)
	goto k
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 2256
	return
}
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, h, o, p, q, c, r, s, t, u, v, w, x, y, z int32
	var e, f, g int32
	var i, A, B, C, D, j, k, E, F, G, H, d, l, I, J, K int64
	var L, N, O, P, Q, R, S, T int64
	var U, V float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	h = 33030144
	if uint32(h) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1437(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681148765023764480
	Fn3743(m, l1)
	a = m.M
	if uint32(h) <= uint32(b+2304) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2304)) < 131073 {
		goto c
	}
	Fn1437(m, b+2304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn3826(m, b+2288, b+144, 84560, 1416896)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn3826(m, b+2272, b+128, 84576, 1416968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn2474(m, b+2240, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn93(m, b+2304, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = U
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	I = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn2474(m, b+176, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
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
		goto d
	}
	if f&2147483519 == 67 {
		goto d
	}
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		g = e
		goto f
	}
d:
	g = b
f:
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto g
}
func Fn184(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, h, o, p, q, c, r, s, t, u, v, w, x, y, z int32
	var e, f, g int32
	var i, A, B, C, D, j, k, E, F, G, H, d, l, I, J, K int64
	var L, N, O, P, Q, R, S, T int64
	var U, V float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	h = 33030144
	if uint32(h) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1437(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681148765023764480
	Fn3743(m, l1)
	a = m.M
	if uint32(h) <= uint32(b+2304) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2304)) < 131073 {
		goto c
	}
	Fn1437(m, b+2304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn3826(m, b+2288, b+144, 84560, 1416896)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn3826(m, b+2272, b+128, 84576, 1416968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn2474(m, b+2240, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn899(m, b+2304, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = U
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	I = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn2474(m, b+176, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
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
		goto d
	}
	if f&2147483519 == 67 {
		goto d
	}
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		g = e
		goto f
	}
d:
	g = b
f:
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto g
}
func Fn187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, g, n, o, p, c, q, r, s, t, u, v, w, x, y int32
	var d, e, f int32
	var h, z, A, B, C, i, j, D, E, F, G, k, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U int64
	var V, W float64
	l = m.G0
	b = l - 4336
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+176) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+176)) < 131073 {
		goto b
	}
	Fn1437(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681174603547017216
	Fn3743(m, l1)
	a = m.M
	if uint32(g) <= uint32(b+2288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+2288)) < 131073 {
		goto c
	}
	Fn1437(m, b+2288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn3826(m, b+2272, b+144, 84560, 1416896)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn3826(m, b+2256, b+128, 84576, 1416968)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i
	j = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn2474(m, b+2224, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn899(m, b+2288, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = V
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn1349(m, b+160, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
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
		goto f
	}
d:
	f = b
f:
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
g:
	m.G0 = b + 4336
	return
a:
	return
e:
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto g
}
func Fn188(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, g, n, o, p, c, q, r, s, t, u, v, w, x, y int32
	var d, e, f int32
	var h, z, A, B, C, i, j, D, E, F, G, k, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U int64
	var V, W float64
	l = m.G0
	b = l - 4336
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+176) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+176)) < 131073 {
		goto b
	}
	Fn1437(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681183949395853312
	Fn3743(m, l1)
	a = m.M
	if uint32(g) <= uint32(b+2288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+2288)) < 131073 {
		goto c
	}
	Fn1437(m, b+2288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn3826(m, b+2272, b+144, 84560, 1416896)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn3826(m, b+2256, b+128, 84576, 1416968)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i
	j = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn2474(m, b+2224, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn899(m, b+2288, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = V
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn1349(m, b+160, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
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
		goto f
	}
d:
	f = b
f:
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
g:
	m.G0 = b + 4336
	return
a:
	return
e:
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto g
}
func Fn205(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, h, o, p, q, c, r, s, t, u, v, w, x, y, z int32
	var e, f, g int32
	var i, A, B, C, D, j, k, E, F, G, H, d, l, I, J, K int64
	var L, N, O, P, Q, R, S, T int64
	var U, V float64
	n = m.G0
	b = n - 4352
	m.G0 = b
	h = 33030144
	if uint32(h) <= uint32(b+192) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+192)) < 131073 {
		goto b
	}
	Fn1437(m, b+192)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = q + l1
	r = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(r)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681148765023764480
	Fn3743(m, l1)
	a = m.M
	if uint32(h) <= uint32(b+2304) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+2304)) < 131073 {
		goto c
	}
	Fn1437(m, b+2304)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	A = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	B = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	Fn3826(m, b+2288, b+144, 84560, 1416896)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	Fn3826(m, b+2272, b+128, 84576, 1416968)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = j
	k = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn2474(m, b+2240, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Fn899(m, b+2304, l1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	U = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*float64)(unsafe.Add(a, uint32(b)+2304)) = U
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	I = *(*int64)(unsafe.Add(a, uint32(b)+2304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn2474(m, b+176, b+64, b+48, b+32)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if z == 0 {
		goto e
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
		goto d
	}
	if f&2147483519 == 67 {
		goto d
	}
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.B2i32(f != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		g = e
		goto f
	}
d:
	g = b
f:
	Q = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
g:
	m.G0 = b + 4352
	return
a:
	return
e:
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto g
}
func Fn208(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, g, n, o, p, c, q, r, s, t, u, v, w, x, y int32
	var d, e, f int32
	var h, z, A, B, C, i, j, D, E, F, G, k, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U int64
	var V, W float64
	l = m.G0
	b = l - 4336
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+176) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+176)) < 131073 {
		goto b
	}
	Fn1437(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681174603547017216
	Fn3743(m, l1)
	a = m.M
	if uint32(g) <= uint32(b+2288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+2288)) < 131073 {
		goto c
	}
	Fn1437(m, b+2288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn3826(m, b+2272, b+144, 84560, 1416896)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn3826(m, b+2256, b+128, 84576, 1416968)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i
	j = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn2474(m, b+2224, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn899(m, b+2288, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[8])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = V
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn1349(m, b+160, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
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
		goto f
	}
d:
	f = b
f:
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
g:
	m.G0 = b + 4336
	return
a:
	return
e:
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto g
}
func Fn209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, g, n, o, p, c, q, r, s, t, u, v, w, x, y int32
	var d, e, f int32
	var h, z, A, B, C, i, j, D, E, F, G, k, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U int64
	var V, W float64
	l = m.G0
	b = l - 4336
	m.G0 = b
	g = 33030144
	if uint32(g) <= uint32(b+176) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+176)) < 131073 {
		goto b
	}
	Fn1437(m, b+176)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	c = p + l1
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = 4681183949395853312
	Fn3743(m, l1)
	a = m.M
	if uint32(g) <= uint32(b+2288) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+2288)) < 131073 {
		goto c
	}
	Fn1437(m, b+2288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	z = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	A = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	Fn3826(m, b+2272, b+144, 84560, 1416896)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn3826(m, b+2256, b+128, 84576, 1416968)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = i
	j = 4685860722104598528
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	Fn2474(m, b+2224, b+112, b+96, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	Fn899(m, b+2288, l1)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = V
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = k
	H = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn1349(m, b+160, l1, float64(4), b+64, b+48, b+32)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto e
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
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
		goto f
	}
d:
	f = b
f:
	R = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = S
g:
	m.G0 = b + 4336
	return
a:
	return
e:
	T = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
	goto g
}
func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, I, J, k, l, K, n, o, L, p, q int32
	var N, r, s, t int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae int64
	var af, ag, ah, c, u, g, v, ai, d, w, h, x, e, y, i, z float64
	var f, A, j, B, C float64
	D = m.G0
	b = D - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+224)) < 131073 {
		goto b
	}
	Fn1437(m, b+224)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Fn3826(m, b+208, b+96, 140600, 1164464)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	Fn3826(m, b+192, b+80, 147280, 1164536)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+200))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+192))
	Fn3826(m, b+176, b+64, 147304, 1164608)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if S == 1 {
		c = af
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn1533(m, b+160, b+48)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+160))
	c = ah
c:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto d
	}
	l = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
e:
	if V == 1 {
		d = ag
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	Fn1533(m, b+144, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = ai
f:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto g
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
h:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	Fn1533(m, b+128, b+16)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto i
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
j:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ac == 1 {
		r = l2
		goto k
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	Fn1533(m, b+112, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = b + 112
k:
	f = *(*float64)(unsafe.Add(a, uint32(r)))
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto l
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if (q|(o^-1))&l&t != 0 {
		goto n
	}
	C = float64(1)
o:
	*(*float64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 2272
	return
a:
	return
d:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		k = 0
		goto p
	}
	u = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), u)), c)
	if base.F64_lt(g, float64(0)) != 0 {
		goto q
	}
	v = g
r:
	k = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(v))
p:
	l = k
	goto e
q:
	v = base.F64_add(g, u)
	goto r
g:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto s
	}
	w = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), w)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto t
	}
	x = h
u:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(x))
s:
	o = n
	goto h
t:
	x = base.F64_add(h, w)
	goto u
i:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		p = 0
		goto v
	}
	y = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), y)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto w
	}
	z = i
x:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
v:
	q = p
	goto j
w:
	z = base.F64_add(i, y)
	goto x
l:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto y
	}
	A = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), A)), f)
	if base.F64_lt(j, float64(0)) != 0 {
		goto z
	}
	B = j
A:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(B))
y:
	t = s
	goto m
z:
	B = base.F64_add(j, A)
	goto A
n:
	C = float64(0)
	goto o
}
func Fn274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, f, h, i, g, e, G, H, I, J, c, K, j int32
	var L, k, N, l, O, P, n, Q, o, R, p, d, S, q, T, U int32
	var V int32
	var r, s, t, u, v, w, x, W, y, X, Y, Z, z, A, aa, ab int64
	var ac, ad, B int64
	var ae, C, af float64
	D = m.G0
	b = D - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+240)) < 131073 {
		goto b
	}
	Fn1437(m, b+240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[13]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(G) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = e + i
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = 37
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(e)>>4)))) = uint8(I)
	c = e
d:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K+c))) = l1
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	k = L + c + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(j)
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N+c)+4)) = 1
	l = f + c
	ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = ae
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	n = Fn3694(m, O, 6)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 25
	C = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	u = 4680966246093553664
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn1790(m, b+160, b+112, b+96, b+80, 941876208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 2
	Fn1521(m, b+208, p)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	d = f + base.I32_trunc_sat_f64_u(af)
	S = 518
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
	if q != 0 {
		goto f
	}
	T = Fn3794(m, 91472)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(T)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn2030(m, b+160, b+64, 1055456, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1788(m, b+160, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2288
		return
	}
a:
	return
c:
	J = Fn3716(m, i, 37)
	a = m.M
	c = J
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto g
}
func Fn297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, c, d, o, A, e, i, p, f, B, g int32
	var C, D, j, q, E, F, G, H, I, J, K, L int64
	var h, k, r, l, s, t, n, u float64
	v = m.G0
	b = v - 2160
	m.G0 = b
	if 33030144 <= uint32(b+80) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+80)) < 131073 {
		goto c
	}
	Fn1437(m, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
c:
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	Fn3826(m, b+2144, b+64, 146928, 1391192)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	h = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	c = z + l1
	k = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = k
	r = *(*float64)(unsafe.Add(a, uint32(l2)))
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if q != 1 {
		goto f
	}
	e = base.B2i32(d == 1) & base.F64_eq(r, k)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	l = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(l0))) = l
	s = float64(0)
	if base.F64_gt(l, s)|base.F64_lt(l, s) != 0 {
		goto g
	}
	i = base.I32_wrap_i64(j)
	if i != 7 {
		goto e
	}
	p = base.I32_trunc_sat_f64_u(h)
	if p != 0 {
		goto e
	}
	if p != 0 {
		goto h
	}
	t = float64(0)
i:
	u = t
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
g:
	m.G0 = b + 2160
	return
d:
	return
f:
	o = base.I32_wrap_i64(q)
	if o&-129 != 67 {
		goto k
	}
	if d&127 == 67 {
		E = *(*int64)(unsafe.Add(a, uint32(l2)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
		F = *(*int64)(unsafe.Add(a, uint32(l2)))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
		H = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
		A = Fn3807(m, b+48, b+32)
		a = m.M
		e = A
		goto a
	}
k:
	if o != d {
		e = 0
		goto a
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(r) == base.I32_trunc_sat_f64_u(k))
	goto a
e:
	n = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[19])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))))
	*(*float64)(unsafe.Add(a, uint32(b)+2128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2136)) = j
	if j != 1 {
		goto l
	}
	g = base.B2i32(f == 1) & base.F64_eq(h, n)
b:
	u = base.F64_convert_i32_s(g)
	goto j
h:
	t = float64(1)
	goto i
l:
	if i&-129 != 67 {
		goto m
	}
	if f&127 == 67 {
		I = *(*int64)(unsafe.Add(a, uint32(b)+2136))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+2128))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+2144))
		*(*int64)(unsafe.Add(a, uint32(b))) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+2152))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
		B = Fn3807(m, b+16, b)
		a = m.M
		g = B
		goto b
	}
m:
	if i != f {
		g = 0
		goto b
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(h) == base.I32_trunc_sat_f64_u(n))
	goto b
}
func Fn336(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, d, s, t, e, u, v int32
	var c, w, x, f, y, z, g, A, B, h, i, C, D, j, E, F int64
	var k, G, H, l, I, J, n int64
	var K, L float64
	o = m.G0
	a = o - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+272)) < 131073 {
		goto d
	}
	Fn1437(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn330(m, a+256, l1, a+128)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if d < 6 {
		goto b
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn1775(m, a+240, a+112, a+96)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	i = 4685085016651202560
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	Fn1720(m, a+224, a+80, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if e < 6 {
		goto c
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(L) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn1775(m, a+208, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	I = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	n = 4681306544942350336
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1720(m, l0, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	goto e
c:
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	goto f
}
func Fn337(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, d, r, s, e, t, u int32
	var c, f, g, v, w, x, y, h, i, z, A, j, B, C, k, D int64
	var E, l, F, G, n int64
	var H, I float64
	o = m.G0
	a = o - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+240)) < 131073 {
		goto d
	}
	Fn1437(m, a+240)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if d < 6 {
		goto b
	}
	H = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(H) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	v = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = v
	w = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn1775(m, a+224, a+112, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	i = 4685085566407016448
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	z = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = A
	Fn1720(m, a+208, a+80, a+64)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+216))
	if e < 6 {
		goto c
	}
	I = *(*float64)(unsafe.Add(b, uint32(a)+208))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(I) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = j
	B = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = C
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn1775(m, a+192, a+48, a+32)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
f:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = G
	n = 4672651739164311552
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1720(m, l0, a+16, a)
	b = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = a + 2288
		return
	}
a:
	return
b:
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = y
	goto e
c:
	D = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = E
	goto f
}
func Fn343(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, d, s, t, e, u, v int32
	var c, w, x, f, y, z, g, A, B, h, i, C, D, j, E, F int64
	var k, G, H, l, I, J, n int64
	var K, L float64
	o = m.G0
	a = o - 2320
	m.G0 = a
	if 33030144 <= uint32(a+272) {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+272)) < 131073 {
		goto d
	}
	Fn1437(m, a+272)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	w = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = x
	Fn330(m, a+256, l1, a+128)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(b, uint32(a)+264))
	if d < 6 {
		goto b
	}
	K = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(K) == 0) != 0 {
		goto b
	}
	if d|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	y = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = y
	z = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = z
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = f
	Fn1775(m, a+240, a+112, a+96)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	i = 4685089689575620608
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	C = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = D
	Fn1720(m, a+224, a+80, a+64)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(b, uint32(a)+232))
	if e < 6 {
		goto c
	}
	L = *(*float64)(unsafe.Add(b, uint32(a)+224))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(L) == 0) != 0 {
		goto c
	}
	if e|128 == 195 {
		goto c
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	E = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = F
	k = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	Fn1775(m, a+208, a+48, a+32)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	I = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = J
	n = 4685078694459342848
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = n
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn1720(m, l0, a+16, a)
	b = m.M
	v = m.ExcPending
	if v == 0 {
		m.G0 = a + 2320
		return
	}
a:
	return
b:
	A = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = A
	B = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	goto e
c:
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	goto f
}
func Fn380(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, u, v int32
	var d, e, w, x, y, z, A, B, C, D, E, F, G, H, I, f int64
	var g, J, K, L, N, O, P, Q, R, h int64
	var S, T, i, U, V, W float64
	j = m.G0
	b = j - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+208)) < 131073 {
		goto b
	}
	Fn1437(m, b+208)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	S = *(*float64)(unsafe.Add(a, uint32(c)+504))
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = S
	if e != 1 {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
d:
	T = *(*float64)(unsafe.Add(a, uint32(b)+192))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(p)
	i = base.F64_add(T, float64(1))
	*(*float64)(unsafe.Add(a, uint32(c)+504)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = i
	A = int64(*(*uint8)(unsafe.Add(a, uint32(c)+544)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = A
	U = *(*float64)(unsafe.Add(a, uint32(c)+536))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = U
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	Fn3826(m, b+176, b+128, 91560, 1568312)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	Fn2476(m, b+160, b+112, b+96, b+80)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	V = *(*float64)(unsafe.Add(a, uint32(c)+520))
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = V
	W = *(*float64)(unsafe.Add(a, uint32(c)+504))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = W
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+528)))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = f
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	J = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn2476(m, b+160, b+64, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t != 0 {
		goto e
	}
	Fn3714(m, 42, 85048)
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
	y = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	Fn1524(m, b+192, b+144)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto d
e:
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn1569(m, b+160, b+16, 91560, b, 1568384, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2272
	return
}
func Fn383(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, t, c, d, j, u, v, w, e, k, x, y, f int32
	var h, l, i, n, z float64
	var o, A, B, C, D, E, F, G, H, I, J, p, K, L, N, O int64
	var P, Q, R, S, g int64
	q = m.G0
	b = q - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+112)) < 131073 {
		goto e
	}
	Fn1437(m, b+112)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto h
	}
e:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	c = t + l1
	h = *(*float64)(unsafe.Add(a, uint32(c)+600))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = h
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o != 1 {
		goto i
	}
	if d != 1 {
		goto b
	}
	if base.F64_ne(l, h) != 0 {
		goto b
	}
f:
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	v = Fn3806(m, b+64, 166416, 3)
	a = m.M
	if v != 0 {
		goto j
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	w = Fn3806(m, b+48, 214808, 4)
	a = m.M
	if w == 0 {
		goto g
	}
	I = int64(*(*uint8)(unsafe.Add(a, uint32(c)+640)))
	f = c + 632
	g = I
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	z = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2176
	return
h:
	return
a:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	f = l2
	g = S
	goto c
g:
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	f = c + 600
	g = R
	goto c
b:
	i = *(*float64)(unsafe.Add(a, uint32(c)+616))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = i
	n = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if p != 1 {
		goto k
	}
	if e != 1 {
		goto a
	}
	if base.F64_ne(n, i) != 0 {
		goto a
	}
d:
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	y = Fn3806(m, b, 217160, 13)
	a = m.M
	if y == 0 {
		goto a
	}
	goto g
i:
	j = base.I32_wrap_i64(o)
	if j&-129 != 67 {
		goto l
	}
	if d&127 == 67 {
		goto m
	}
l:
	if j != d {
		goto b
	}
	if base.I32_trunc_sat_f64_u(l) == base.I32_trunc_sat_f64_u(h) {
		goto f
	}
	goto b
m:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	u = Fn3807(m, b+96, b+80)
	a = m.M
	if u == 0 {
		goto b
	}
	goto f
j:
	J = int64(*(*uint8)(unsafe.Add(a, uint32(c)+624)))
	f = c + 616
	g = J
	goto c
k:
	k = base.I32_wrap_i64(p)
	if k&-129 != 67 {
		goto n
	}
	if e&127 == 67 {
		goto o
	}
n:
	if k != e {
		goto a
	}
	if base.I32_trunc_sat_f64_u(n) == base.I32_trunc_sat_f64_u(i) {
		goto d
	}
	goto a
o:
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	x = Fn3807(m, b+32, b+16)
	a = m.M
	if x == 0 {
		goto a
	}
	goto d
	goto d
}
func Fn393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, c, o, p, q, r, s, t, u, v, w, x int32
	var y, z, d, A, B, C, D, E, e, F, f, G, H, I, J, K int64
	var L, N, g, O, P, Q, h int64
	var R, S, i, T, U float64
	j = m.G0
	b = j - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+240)) < 131073 {
		goto b
	}
	Fn1437(m, b+240)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
b:
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	c = n + l1
	d = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3872)))
	R = *(*float64)(unsafe.Add(a, uint32(c)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	A = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn3826(m, b+176, b+144, 91560, 1531160)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if p == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn1569(m, b+208, b+128, 90768, b+112, 1531232, 1)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	S = *(*float64)(unsafe.Add(a, uint32(c)+3880))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = S
	e = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3888)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn3826(m, b+192, b+96, 91560, 1531304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	i = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	T = *(*float64)(unsafe.Add(a, uint32(c)+3880))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = T
	f = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3888)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	Fn379(m, b+160, l1, b+80, b+64)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn1569(m, b+224, b+48, 90960, b+32, 1531736, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	U = *(*float64)(unsafe.Add(a, uint32(c)+3864))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = U
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3872)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	Fn379(m, b+160, l1, b+16, b)
	a = m.M
	v = m.ExcPending
	if v == 0 {
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 2288
		return
	}
a:
	return
d:
	Fn3714(m, 42, 85048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn3714(m, 42, 85048)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, i, j, k, F, G, H, l, n, I, J, o, d, e, c int32
	var p, K, L, q, N, r, O, s, t, u, P, Q, f, R, S, T int32
	var v, w, g, x, y, U, h, V, W, X, Y, Z int32
	var aa, z, A, B, ab, ac, ad, ae, C, D, af, ag, ah int64
	var ai float64
	_, _, _, _, _ = H, J, K, W, Y
	E = m.G0
	b = E - 4240
	m.G0 = b
	i = 33030144
	j = -1
	k = 0
i:
	if j == 1 {
		u = k
		goto c
	}
	if uint32(i) <= uint32(b+96) {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+96)) < 131073 {
		goto d
	}
	Fn1437(m, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
d:
	H = 0
	l = *(*int32)(unsafe.Add(a, _consts[21]))
	n = l + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = n
	I = *(*int32)(unsafe.Add(a, _consts[22]))
	if l < I {
		r = n
		goto e
	}
	J = 0
	o = *(*int32)(unsafe.Add(a, _consts[21]))
	d = *(*int32)(unsafe.Add(a, _consts[22]))
	if o <= d {
		p = d
		goto j
	}
	e = d
k:
	if e != 0 {
		goto l
	}
	c = 8
m:
	if c < o {
		e = c
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = c
	p = c
j:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[23]))
	q = Fn1433(m, L, p*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = q
	if q != 0 {
		goto n
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = b + 4240
	return
o:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = Z + -1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = X + -1
	goto f
a:
	T = int32(m.ExcTag)
	ah = int64(m.ExcVals[0])
	m.ExcPending = 0
	if T == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if u != 0 {
		goto p
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	if uint32(i) <= uint32(b+2192) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(P-(b+2192)) < 131073 {
		goto g
	}
	Fn1437(m, b+2192)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
g:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = z
	f = base.I32_wrap_i64(aa)
	if f < 6 {
		goto b
	}
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ai) == 0) != 0 {
		goto b
	}
	if f|128 == 195 {
		goto b
	}
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = A
	B = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = B
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	Fn1775(m, b+2176, b+56, b+40)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
s:
	C = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = C
	D = 0
	*(*int64)(unsafe.Add(a, uint32(b)+2144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = D
	af = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	Fn1720(m, b+80, b+24, b+8)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto o
e:
	O = *(*int32)(unsafe.Add(a, _consts[23]))
	s = O + r*164 + -164
	t = b + 76
	if t == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	u = 0
	goto c
n:
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	r = N
	goto e
l:
	c = e << 1
	goto m
t:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = ae
	goto s
q:
	v = int32(ah)
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(v+4)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	x = b + 76
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if y == 0 {
		goto h
	}
	if x == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if U == x {
		goto u
	}
	h = 0
v:
	if h != 0 {
		goto w
	}
	Fn21(m, g, w)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
w:
	j = h
	k = w
	goto i
h:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	h = y
	goto v
}
func Fn437(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, g, w, h int32
	var x, y, z, A, B, C, c, i, D, E, F, G, H, I, d, J int64
	var K, L, N, O, P int64
	var e, j, f, k, l float64
	n = m.G0
	b = n - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+176)) < 131073 {
		goto e
	}
	Fn1437(m, b+176)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	Fn3826(m, b+144, b+112, 86568, 1193480)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn3826(m, b+2224, b+96, 155192, 1193552)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	i = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(l1))) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	e = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = e
	if 1 < uint64(c+-1) {
		goto g
	}
	j = float64(0)
	if base.F64_gt(e, j)|base.F64_lt(e, j) == 1 {
		goto f
	}
	d = c
	f = e
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	if 1 < uint64(d+-1) {
		goto h
	}
	k = *(*float64)(unsafe.Add(a, uint32(l0)))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto c
	}
d:
	m.G0 = b + 2240
	return
a:
	return
f:
	F = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn2490(m, b+128, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	u = Fn3806(m, b+48, 46760, 5)
	a = m.M
	d = 2
	f = base.F64_convert_i32_s(u)
	goto b
g:
	if c == 0 {
		d = 0
		f = e
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	s = Fn3700(m, b+80)
	a = m.M
	if s == 0 {
		d = c
		f = e
		goto b
	}
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	g = Fn3806(m, b+16, 100696, 8)
	a = m.M
	if g != 0 {
		h = g
		goto i
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	w = Fn3806(m, b, 100744, 5)
	a = m.M
	h = w
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(h)
	goto d
h:
	if d == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	v = Fn3700(m, b+32)
	a = m.M
	if v == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn505(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var J, b, K, L, N, c, l, n, O, o, p, P, q, r, Q, s int32
	var t, R, S int32
	var u, v, w, T, U, V, W, X, Y, x, g, y int64
	var z, A, B, Z, d, C, h, D, aa, e, E, i, F, ab, f, G float64
	var j, H, I, ac, k float64
	J = m.G0
	b = J - 2256
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(K-(b+208)) < 131073 {
		goto b
	}
	Fn1437(m, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	c = N + l1
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+4064)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	z = *(*float64)(unsafe.Add(a, uint32(c)+4056))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*float64)(unsafe.Add(a, uint32(c)+4072))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = A
	B = *(*float64)(unsafe.Add(a, uint32(c)+4088))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = B
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4080)))
	w = 255
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(l) & w
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = base.I64_extend_i32_u(n) & w
	if v == 1 {
		d = z
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn1533(m, b+144, b+64)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+144))
	d = Z
d:
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if l&255 == 1 {
		e = A
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	Fn1533(m, b+128, b+48)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aa = *(*float64)(unsafe.Add(a, uint32(b)+128))
	e = aa
g:
	if base.F64_lt(base.F64_abs(e), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(e))
i:
	if n&255 == 1 {
		f = B
		goto j
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn1533(m, b+112, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ab = *(*float64)(unsafe.Add(a, uint32(b)+112))
	f = ab
j:
	if base.F64_lt(base.F64_abs(f), float64(9.223372036854776e+18)) == 0 {
		goto k
	}
	t = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(f))
l:
	I = float64(1)
	R = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))))
	if R != 1 {
		k = I
		goto c
	}
	ac = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	if base.F64_ne(ac, base.F64_convert_i32_s((t|r)&p)) != 0 {
		k = I
		goto c
	}
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	y = 2
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	Fn263(m, b+144, l1, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	k = float64(0)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 2256
	return
a:
	return
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		o = 0
		goto m
	}
	C = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), C)), d)
	if base.F64_lt(h, float64(0)) != 0 {
		goto n
	}
	D = h
o:
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(D))
m:
	p = o
	goto f
n:
	D = base.F64_add(h, C)
	goto o
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(e)&9223372036854775807 {
		q = 0
		goto p
	}
	E = float64(4.294967296e+09)
	i = base.F64_copysign(base.F64_sub(e, base.F64_mul(base.F64_trunc(base.F64_mul(e, float64(2.3283064365386963e-10))), E)), e)
	if base.F64_lt(i, float64(0)) != 0 {
		goto q
	}
	F = i
r:
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(F))
p:
	r = q
	goto i
q:
	F = base.F64_add(i, E)
	goto r
k:
	if 9218868437227405311 < base.I64_reinterpret_f64(f)&9223372036854775807 {
		s = 0
		goto s
	}
	G = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(f, base.F64_mul(base.F64_trunc(base.F64_mul(f, float64(2.3283064365386963e-10))), G)), f)
	if base.F64_lt(j, float64(0)) != 0 {
		goto t
	}
	H = j
u:
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(H))
s:
	t = s
	goto l
t:
	H = base.F64_add(j, G)
	goto u
}
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var l, b, n, o, p, d, q, r, s, t, u, v, w, e, x, f int32
	var y, z, A int32
	var g, B, C, D, E, F, G, h, i, H, I, J, K, j, c, L int64
	var N, O, P, Q, R, S, T, U, k int64
	var V float64
	l = m.G0
	b = l - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(n-(b+240)) < 131073 {
		goto b
	}
	Fn1437(m, b+240)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = g
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	d = p + l1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if q != 7 {
		goto c
	}
	V = *(*float64)(unsafe.Add(a, uint32(d)+120))
	if base.I32_trunc_sat_f64_u(V) == 0 {
		goto d
	}
c:
	B = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = C
	Fn3826(m, b+208, b+128, 201240, 1452392)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	Fn3826(m, b+192, b+112, 201264, 1452464)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(l5)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l5))) = i
	Fn507(m, b+192, l1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn3826(m, b+192, b+96, 91560, 1453472)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	e = Fn3694(m, v, 6)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	f = e + x
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(f))) = w + 421
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(e)
	j = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	L = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn1297(m, b+144, b+80, l1, b+64, b+48, b+32, b+16, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Fn505(m, b+144, l1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
f:
	m.G0 = b + 2288
	return
a:
	return
e:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto f
}
func Fn510(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, b, l, n, o, p, q, r, f, g, d, s, h, t, u, v int32
	var w, x, y, i, z int32
	var e, A, B, C, D, j, E, F, G, c, H, I, J, K, L, N int64
	var O, P, Q, R int64
	var S, T float64
	k = m.G0
	b = k - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l-(b+304)) < 131073 {
		goto b
	}
	Fn1437(m, b+304)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	o = Fn3794(m, 196616)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(o)
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn509(m, b+288, b+160)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if q != 7 {
		goto c
	}
	S = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto d
	}
c:
	C = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	Fn3826(m, b+272, b+144, 145080, 1434392)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	f = 2
	Fn1521(m, b+256, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*float64)(unsafe.Add(a, uint32(b)+256))
	d = g + base.I32_trunc_sat_f64_u(T)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 0
	s = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(s)
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if h != 0 {
		goto e
	}
	t = Fn3794(m, 196664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(t)
	j = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	Fn2030(m, b+240, b+128, 1075544, b+112)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[17]))
	x = Fn3694(m, v, 6)
	a = m.M
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = x + y
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 202
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	Fn511(m, b+176, b+96, l1, b+80, b+64, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
d:
	m.G0 = b + 2352
	return
a:
	return
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(h)
	goto f
}
func Fn598(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, e, c, f, x, y int32
	var g, h, z, A, i, B, C, j, D, E, F, G, H, I, k, l int64
	var n, o, d, p float64
	q = m.G0
	b = q - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+128)) < 131073 {
		goto d
	}
	Fn1437(m, b+128)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto c
	}
d:
	g = 4680691917942423552
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = g
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1988(m, l0, b+80, -199021106)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto c
	}
	z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = A
	Fn3826(m, b+112, b+64, 140544, 1144376)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto c
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if 1 < uint64(i+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+112))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4615739258092021350
g:
	m.G0 = b + 2192
	return
c:
	return
e:
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	e = w + l1
	d = *(*float64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = d
	p = *(*float64)(unsafe.Add(a, uint32(b)+112))
	j = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if j != 1 {
		goto h
	}
	if c != 1 {
		goto b
	}
	if base.F64_eq(p, d) != 0 {
		goto a
	}
b:
	H = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	Fn3826(m, b+2176, b, 134352, 1144448)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	goto g
f:
	if i == 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	v = Fn3700(m, b+48)
	a = m.M
	if v == 0 {
		goto a
	}
	goto e
h:
	f = base.I32_wrap_i64(j)
	if f&-129 != 67 {
		goto i
	}
	if c&127 == 67 {
		goto j
	}
i:
	if f != c {
		goto b
	}
	if base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(d) {
		goto a
	}
	goto b
j:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	x = Fn3807(m, b+32, b+16)
	a = m.M
	if x != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn623(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, d, t, u, v int32
	var c, w, x, y, z, A, B, C, e, f, D, E, g, F, G, H int64
	var I, J, K, L, N, O, h int64
	var P, Q, R float64
	i = m.G0
	b = i - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+224)) < 131073 {
		goto c
	}
	Fn1437(m, b+224)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	Fn595(m, b+208, l1, b+128)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+216))
	if n != 7 {
		goto d
	}
	P = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(P) == 0 {
		goto b
	}
d:
	y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = z
	Fn3826(m, b+192, b+112, 86328, 1439792)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if A != 1 {
		goto b
	}
	Q = *(*float64)(unsafe.Add(a, uint32(b)+192))
	if base.F64_ne(Q, float64(5)) != 0 {
		goto b
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	Fn3826(m, b+176, b+96, 86568, 1439864)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	q = Fn3806(m, b+80, 119904, 4)
	a = m.M
	if q == 0 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn605(m, b+192, l1, b+64)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
g:
	m.G0 = b + 2272
	return
a:
	return
b:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	d = s + l1
	R = *(*float64)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = R
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[31]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	Fn3826(m, b+160, b+48, 94392, 1440512)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn2474(m, b+144, b+32, b+16, b)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto e
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	goto g
}
func Fn631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var z, b, A, B, g, h, C, i, j, D, E, k, F, d, e, f int32
	var l, n, o, G, H, I, J, p, q, K, L, N, O, r, P, Q int64
	var R, S, T, U, V, W int64
	var s, t, u, v, w, x, X, y, c, Y float64
	z = m.G0
	b = z - 2160
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+112)) < 131073 {
		goto d
	}
	Fn1437(m, b+112)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto f
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = l
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	n = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	t = *(*float64)(unsafe.Add(a, uint32(l6)))
	o = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if o != 1 {
		goto g
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(s, t) != 0 {
		goto b
	}
	c = float64(1)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = c
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto e
	}
	if e&2147483519 == 67 {
		goto e
	}
	Y = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(Y) != 0) != 0 {
		f = d
		goto i
	}
e:
	f = b
i:
	T = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
j:
	m.G0 = b + 2160
	return
f:
	return
b:
	u = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	v = *(*float64)(unsafe.Add(a, uint32(l5)))
	q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if q != 1 {
		goto k
	}
	w = float64(0)
	if p != 1 {
		c = w
		goto a
	}
	if base.F64_eq(u, v) != 0 {
		goto c
	}
	c = w
	goto a
g:
	g = base.I32_wrap_i64(n)
	h = base.I32_wrap_i64(o)
	if h&-129 != 67 {
		goto l
	}
	if g&-129 == 67 {
		goto m
	}
l:
	if h != g {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) != base.I32_trunc_sat_f64_u(t) {
		goto b
	}
	c = float64(1)
	goto a
m:
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	C = Fn3807(m, b+80, b+64)
	a = m.M
	if C == 0 {
		goto b
	}
	c = float64(1)
	goto a
c:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	k = E + l1
	X = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(k)+200)) = X
	r = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+208)) = uint8(r)
	y = float64(1)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		c = y
		goto a
	}
	Fn3743(m, l1)
	a = m.M
	c = y
	goto a
k:
	i = base.I32_wrap_i64(p)
	j = base.I32_wrap_i64(q)
	if j&-129 != 67 {
		goto n
	}
	if i&-129 == 67 {
		goto o
	}
n:
	x = float64(0)
	if j != i {
		c = x
		goto a
	}
	if base.I32_trunc_sat_f64_u(u) != base.I32_trunc_sat_f64_u(v) {
		c = x
		goto a
	}
	goto c
o:
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	D = Fn3807(m, b+48, b+32)
	a = m.M
	if D != 0 {
		goto c
	}
	c = float64(0)
	goto a
h:
	V = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto j
}
func Fn663(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, e, c, h, i, f, u, v, j, k, w, x, y int32
	var z, A int32
	var d, B, C, D, E, F, G, l, n, o, H, I, J, K, L, N int64
	var O, p int64
	var g, q, P float64
	r = m.G0
	b = r - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+176)) < 131073 {
		goto b
	}
	Fn1437(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + h
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i)+288)))
	g = *(*float64)(unsafe.Add(a, uint32(i)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(f) & 255
	if 1 < uint32((f+-1)&255) {
		goto f
	}
	q = float64(0)
	if base.F64_gt(g, q)|base.F64_lt(g, q) != 1 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
h:
	m.G0 = b + 2240
	return
a:
	return
e:
	k = e + j
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+288)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(k)+280)) = 4607182418800017408
	D = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn3826(m, b+160, b+80, 84560, 1468736)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn3826(m, b+144, b+64, 84576, 1468808)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = P
	l = 4681005828512153600
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn2479(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v
	goto e
f:
	if f&255 == 0 {
		j = h
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	u = Fn3700(m, b+96)
	a = m.M
	if u != 0 {
		goto d
	}
	goto c
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto h
}
func Fn664(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn1437(m, b+256)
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
	Fn3826(m, b+224, b+128, 94016, 1472120)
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
	Fn2474(m, b+240, b+112, b+96, b+80)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn3826(m, b+160, b+64, 91560, 1472192)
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
	Fn2485(m, b+208, b+48, b+32)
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
	Fn1569(m, b+192, b+16, 91560, b, 1472264, 1)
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
	Fn3714(m, 42, 85048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, i, v, j, w, k, x, l, n, o, g, e, y int32
	var z, A, c, f, p, q, B, C, D, E int32
	var d, h, F, G, H, I, r, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa int64
	var ab float64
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
	Fn1437(m, b+224)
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
	h = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if h == d {
		goto c
	}
	if h != 7 {
		goto d
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto c
	}
d:
	i = 0
	v = *(*int32)(unsafe.Add(a, _consts[17]))
	j = Fn3694(m, i, 6)
	a = m.M
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	k = j + w
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1401
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(j)
	if base.I32_wrap_i64(h) != 72 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	l = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	n = 72
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[13]))))
	g = l * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(y) <= uint32(e) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = e + o
	z = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(z+int32(uint32(e)>>4)))) = uint8(n)
	c = e
g:
	f = x + c
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	p = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c + p
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	Fn3788(m, c, q, b+80)
	a = m.M
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	Fn3788(m, c, 1, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 2
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn1938(m, l0, b+48, b+32, b+p, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
h:
	m.G0 = b + 2272
	return
a:
	return
c:
	Fn3714(m, 42, 87936)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn3826(m, b+192, b+160, 229640, 1694168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	Fn2479(m, l0, b+144, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
f:
	A = Fn3716(m, o, n)
	a = m.M
	c = A
	goto g
}
func Fn671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, w, g, h, f, x, y, i, j, z, A, B, C int32
	var D int32
	var e, c, k, E, F, G, H, I, J, l, n, K, L, N, O, P int64
	var Q, o int64
	var p, R, q, r, d, s float64
	t = m.G0
	b = t - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+144)) < 131073 {
		goto c
	}
	Fn1437(m, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	p = float64(1)
	c = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if c == e {
		d = p
		goto b
	}
	if c != 7 {
		goto g
	}
	R = *(*float64)(unsafe.Add(a, uint32(l4)))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		d = p
		goto b
	}
g:
	k = c & 4294967295
	w = base.B2i32(c&4294967167 == 67)
	q = base.F64_convert_i32_u(base.B2i32(k == 1) | base.B2i32(k == 4) | w)
	if c&4294967167 == 67 {
		d = q
		goto b
	}
	switch base.I32_wrap_i64(c) + -1 {
	case 0, 3:
		d = q
		goto b
	default:
	}
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = g + l1
	f = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1552)))
	r = *(*float64)(unsafe.Add(a, uint32(h)+1544))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = base.I64_extend_i32_u(f) & 255
	if 1 < uint32((f+-1)&255) {
		goto h
	}
	d = r
b:
	s = float64(0)
	if base.F64_gt(d, s)|base.F64_lt(d, s) != 1 {
		goto d
	}
e:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto i
	}
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
j:
	m.G0 = b + 2208
	return
a:
	return
f:
	j = i + l1
	z = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+1552)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(j)+1544)) = 4607182418800017408
	G = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	H = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = H
	Fn3826(m, b+128, b+64, 84560, 1261736)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	Fn3826(m, b+112, b+48, 84576, 1261808)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = l
	n = 4685060002761670656
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	Fn2474(m, b+2192, b+32, b+16, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto e
d:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	i = y
	goto f
h:
	if f&255 == 0 {
		i = g
		goto f
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	x = Fn3700(m, b+80)
	a = m.M
	if x != 0 {
		goto e
	}
	goto d
i:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto j
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, f, h, i, g, e, G, H, I, J, c, K, j int32
	var L, k, N, l, O, P, n, Q, o, R, p, d, S, q, T, U int32
	var V int32
	var r, s, t, u, v, w, x, W, y, X, Y, Z, z, A, aa, ab int64
	var ac, ad, B int64
	var ae, C, af float64
	D = m.G0
	b = D - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(E-(b+240)) < 131073 {
		goto b
	}
	Fn1437(m, b+240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = r
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	h = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	i = int32(*(*uint16)(unsafe.Add(a, uint32(h<<1)+uint32(_consts[13]))))
	g = h * 12
	e = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(G) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = e + i
	H = *(*int32)(unsafe.Add(a, _consts[16]))
	I = 37
	*(*uint8)(unsafe.Add(a, uint32(H+int32(uint32(e)>>4)))) = uint8(I)
	c = e
d:
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K+c))) = l1
	j = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	k = L + c + j
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(j)
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(N+c)+4)) = 1
	l = f + c
	ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(l)+8)) = ae
	s = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(s)
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[17]))
	n = Fn3694(m, O, 6)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[1]))
	o = n + Q
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(o))) = P + 1378
	C = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = C
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	u = 4680966246093553664
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = w
	x = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	Fn1790(m, b+160, b+112, b+96, b+80, 941876208)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	p = 2
	Fn1521(m, b+208, p)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	d = f + base.I32_trunc_sat_f64_u(af)
	S = 518
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(S)
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 4607182418800017408
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = C
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	if q != 0 {
		goto f
	}
	T = Fn3794(m, 204856)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(T)
	y = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = y
	X = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn2030(m, b+160, b+64, 1078928, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
g:
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	A = 4680765585221484544
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn1788(m, b+160, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2288
		return
	}
a:
	return
c:
	J = Fn3716(m, i, 37)
	a = m.M
	c = J
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(q)
	goto g
}
func Fn767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var g, b, h, i, j, k, l, n, o, p, q, r, s, d, e, f int32
	var c, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var W float64
	g = m.G0
	b = g - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(h-(b+240)) < 131073 {
		goto b
	}
	Fn1437(m, b+240)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = u
	Fn3826(m, b+224, b+144, 86568, 1140344)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	k = Fn3806(m, b+128, 136896, 8)
	a = m.M
	if k == 0 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	Fn744(m, b+208, b+112)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if s == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	d = b + 16
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e < 6 {
		goto c
	}
	if e&2147483519 == 67 {
		goto c
	}
	W = *(*float64)(unsafe.Add(a, uint32(d)))
	if base.B2i32(e != 7)|base.B2i32(base.I32_trunc_sat_f64_u(W) != 0) != 0 {
		f = d
		goto g
	}
c:
	f = b
g:
	S = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
h:
	m.G0 = b + 2288
	return
a:
	return
d:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	Fn3826(m, b+192, b+96, 86568, 1140416)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	o = Fn3806(m, b+80, 136944, 7)
	a = m.M
	if o != 0 {
		goto i
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	Fn3826(m, b+176, b+64, 86568, 1140488)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	q = Fn3806(m, b+48, 136960, 5)
	a = m.M
	if q == 0 {
		goto j
	}
i:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3826(m, b+160, b+32, 136912, 1140560)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
k:
	L = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	goto e
j:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 0
	goto k
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	goto h
}
func Fn768(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var n, a, o, p, q, r, s, c, t, u, v, w int32
	var x, y, z, A, d, e, f, B, g, h, i, C, j, k, D, E int64
	var F, G, H, I, J, K, L, N, l int64
	var O, P float64
	n = m.G0
	a = n - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+336)) < 131073 {
		goto b
	}
	Fn1437(m, a+336)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	x = *(*int64)(unsafe.Add(b, _consts[4]))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = x
	y = *(*int64)(unsafe.Add(b, _consts[5]))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = y
	Fn3826(m, a+320, a+160, 84560, 1088792)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	z = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = A
	Fn3826(m, a+304, a+144, 85584, 1088864)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, _consts[1]))
	c = s + l1
	O = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = O
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	e = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = e
	f = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	B = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = B
	Fn2481(m, a+272, a+128, a+112)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = P
	g = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	h = 1
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	i = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	C = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = C
	Fn2481(m, a+240, a+96, a+80)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = j
	k = 4680618250663362560
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	D = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a))) = K
	Fn3653(m, a+176, a+64, a+48, a+32, a+16, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if w == 0 {
		goto c
	}
	L = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = N
d:
	m.G0 = a + 2384
	return
a:
	return
c:
	l = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(b, uint32(l0))) = l
	goto d
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y int32
	var h, i, j, z, A, B, C, e, D, E, F, G, H, c, I, J int64
	var K, L, N, O int64
	var g, k, l, f, n, P, d, o, p float64
	q = m.G0
	b = q - 2160
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+96)) < 131073 {
		goto e
	}
	Fn1437(m, b+96)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto b
	}
e:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(i+-1) {
		goto h
	}
	g = float64(0)
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(k, g)|base.F64_lt(k, g) == 1 {
		goto f
	}
	d = g
	c = 195
a:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	if 1 < uint64(c+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(a, uint32(l2)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
j:
	m.G0 = b + 2160
	return
b:
	return
f:
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
	Fn3826(m, l0, b+64, 84520, 1152440)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = *(*float64)(unsafe.Add(a, uint32(l0)))
	e = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2152)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2144)) = f
	if 1 < uint64(e+-1) {
		goto k
	}
	n = float64(0)
	if base.F64_gt(f, n)|base.F64_lt(f, n) != 1 {
		goto d
	}
	d = f
	c = e
	goto a
h:
	j = 195
	l = float64(0)
	if i == 0 {
		d = l
		c = j
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = A
	t = Fn3700(m, b+80)
	a = m.M
	if t == 0 {
		d = l
		c = j
		goto a
	}
	goto f
d:
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	Fn3826(m, b+2144, b+32, 368, 1152512)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	P = *(*float64)(unsafe.Add(a, uint32(b)+2144))
	d = P
	c = H
	goto a
k:
	if e == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	v = Fn3700(m, b+48)
	a = m.M
	if v != 0 {
		d = f
		c = e
		goto a
	}
	goto d
c:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn777(m, b+2144, l1, b)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	goto j
i:
	if c == 0 {
		goto g
	}
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = J
	x = Fn3700(m, b+16)
	a = m.M
	if x == 0 {
		goto g
	}
	goto c
	goto c
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var z, b, i, j, A, B, C, k, l, D, E, n, e, f, c, o int32
	var F, G, p, H, q, I, r, s, t, J, K, L, N, O, P, Q int32
	var R, S, u, v, g, w, x, T, h, U, V int32
	var d, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, y int64
	_, _, _, _, _ = C, E, F, L, O
	z = m.G0
	b = z - 2256
	m.G0 = b
	i = -1
	j = 0
g:
	if i == 1 {
		t = j
		goto b
	}
	if 33030144 <= uint32(b+208) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+208)) < 131073 {
		goto c
	}
	Fn1437(m, b+208)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
c:
	C = 0
	k = *(*int32)(unsafe.Add(a, _consts[21]))
	l = k + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = l
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	D = *(*int32)(unsafe.Add(a, _consts[22]))
	if k < D {
		q = l
		goto d
	}
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[21]))
	e = *(*int32)(unsafe.Add(a, _consts[22]))
	if n <= e {
		o = e
		goto h
	}
	f = e
i:
	if f != 0 {
		goto j
	}
	c = 8
k:
	if c < n {
		f = c
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = c
	o = c
h:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[23]))
	p = Fn1433(m, G, o*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = p
	if p != 0 {
		goto l
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if V == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
o:
	m.G0 = b + 2256
	return
e:
	goto m
a:
	S = int32(m.ExcTag)
	am = int64(m.ExcVals[0])
	m.ExcPending = 0
	if S == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if t != 0 {
		goto r
	}
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn3826(m, b+192, b+40, 145048, 1154240)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn2485(m, b+144, b+24, b+8)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = N + -1
	goto e
d:
	I = *(*int32)(unsafe.Add(a, _consts[23]))
	r = I + q*164 + -164
	s = b + 124
	if s == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	t = 0
	goto b
l:
	H = *(*int32)(unsafe.Add(a, _consts[21]))
	q = H
	goto d
j:
	c = f << 1
	goto k
s:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, _consts[21])) = P + -1
	ac = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	ad = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	Fn3826(m, b+160, b+104, 5712, 1352456)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	Fn1403(m, b+128, l1, b+88, b+72, b+56)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto e
p:
	u = int32(am)
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	w = b + 124
	x = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if x == 0 {
		goto f
	}
	if w == 0 {
		goto f
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	if T == w {
		goto t
	}
	h = 0
u:
	if h != 0 {
		goto v
	}
	Fn21(m, g, v)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
v:
	i = h
	j = v
	goto g
f:
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = x
	goto u
n:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	goto o
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, c, e, s, t, u, v, w, x, f, g, h int32
	var d, y, z, A, B, C, D, j, k, E, F, G, H, l, I, J int64
	var K, L, N, O, P, Q, R, S, T int64
	var i, n, U, V float64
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
	Fn1437(m, b+240)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	i = *(*float64)(unsafe.Add(a, uint32(c)+3848))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = i
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3856)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = base.I64_extend_i32_u(e) & 255
	if 1 < uint32((e+-1)&255) {
		goto f
	}
	n = float64(0)
	if base.F64_gt(i, n)|base.F64_lt(i, n) == 1 {
		goto d
	}
b:
	U = *(*float64)(unsafe.Add(a, uint32(c)+3832))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = U
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+3840)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn869(m, b+208, l1, b+48, b+32)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if x == 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	f = b + 16
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g < 6 {
		goto e
	}
	if g&2147483519 == 67 {
		goto e
	}
	V = *(*float64)(unsafe.Add(a, uint32(f)))
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		h = f
		goto h
	}
e:
	h = b
h:
	Q = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
i:
	m.G0 = b + 2288
	return
a:
	return
d:
	A = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	Fn3826(m, b+208, b+128, 84560, 1387880)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn3826(m, b+192, b+112, 84576, 1387952)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	k = 4685560830308122624
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	E = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn2474(m, b+160, b+96, b+80, b+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
f:
	if e&255 == 0 {
		goto b
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	s = Fn3700(m, b+144)
	a = m.M
	if s == 0 {
		goto b
	}
	goto d
g:
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto i
}
func Fn879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, p, q, d, r, s, t, e, c, f, g, u, h, v int32
	var w, x, y int32
	var z, A, B, C, D, E, F, G, i, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, j int64
	var k, V, l float64
	n = m.G0
	b = n - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+240)) < 131073 {
		goto b
	}
	Fn1437(m, b+240)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	Fn3826(m, b+224, b+128, 144384, 1352816)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+224))
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = B
	d = *(*int32)(unsafe.Add(a, uint32(b)+232))
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	Fn3826(m, b+208, b+112, 176808, 1352888)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn3826(m, b+192, b+96, 3152, 1352960)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	Fn1521(m, b+176, 2)
	a = m.M
	t = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(b)+176))
	c = e + base.I32_trunc_sat_f64_u(V)
	f = base.B2i32(d == 7) & base.B2i32(base.I32_trunc_sat_f64_u(k) == t)
	if f != 0 {
		goto c
	}
	g = d
d:
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	if f != 0 {
		goto e
	}
	l = k
f:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = l
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(u)
	h = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if h != 0 {
		goto g
	}
	v = Fn3794(m, 177416)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(v)
	i = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	H = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	Fn2030(m, b+144, b+80, 1069352, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
h:
	K = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn2479(m, b+144, b+48, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if y == 0 {
		goto i
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
j:
	m.G0 = b + 2288
	return
a:
	return
c:
	g = -61
	goto d
e:
	l = float64(0)
	goto f
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(h)
	goto h
i:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	goto j
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, g, i, w, x, y, j, k, l, h, d, z, A int32
	var B, c, e, n, o, C, D, E, F int32
	var f, p, G, H, I, J, K, L, N, O, P, Q, q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, r int64
	var s float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn1437(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = g + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	s = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if p != 72 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(s))+12))
	if w == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn3826(m, b+224, b+96, 88560, 1143728)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2474(m, b+192, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
g:
	m.G0 = b + 2304
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn3826(m, b+208, b+160, 88560, 1672496)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn2474(m, b+192, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[13]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if uint32(z) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = d + l
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(k)
	c = d
i:
	e = g + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	P = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn3788(m, c, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1784(m, b+192, b+n, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	B = Fn3716(m, l, k)
	a = m.M
	c = B
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var r, b, s, t, e, c, h, i, f, u, v, j, k, w, x, y int32
	var z, A int32
	var d, B, C, D, E, F, G, l, n, o, H, I, J, K, L, N int64
	var O, p int64
	var g, q, P float64
	r = m.G0
	b = r - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+176)) < 131073 {
		goto b
	}
	Fn1437(m, b+176)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = d
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	c = e + l1
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	i = e + h
	f = int32(*(*uint8)(unsafe.Add(a, uint32(i)+368)))
	g = *(*float64)(unsafe.Add(a, uint32(i)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = base.I64_extend_i32_u(f) & 255
	if 1 < uint32((f+-1)&255) {
		goto f
	}
	q = float64(0)
	if base.F64_gt(g, q)|base.F64_lt(g, q) != 1 {
		goto c
	}
d:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
h:
	m.G0 = b + 2240
	return
a:
	return
e:
	k = e + j
	w = 2
	*(*uint8)(unsafe.Add(a, uint32(k)+368)) = uint8(w)
	*(*int64)(unsafe.Add(a, uint32(k)+360)) = 4607182418800017408
	D = *(*int64)(unsafe.Add(a, _consts[5]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, _consts[4]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	Fn3826(m, b+160, b+80, 84560, 1108160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn3826(m, b+144, b+64, 84576, 1108232)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	P = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = P
	l = 4681005828512153600
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	L = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b))) = L
	Fn2479(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
c:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	j = v
	goto e
f:
	if f&255 == 0 {
		j = h
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	u = Fn3700(m, b+96)
	a = m.M
	if u != 0 {
		goto d
	}
	goto c
g:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto h
}
func Fn948(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn1437(m, b+304)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	h = s + l1
	y = *(*float64)(unsafe.Add(a, uint32(h)+424))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = y
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	k = int64(*(*uint8)(unsafe.Add(a, uint32(h)+432)))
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
	Fn2474(m, b+272, b+160, b+144, b+128)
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
	n = 4680850797372637184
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
	Fn1519(m, b+240, b+64, b+48, b+32, b+16)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = P
	Fn3712(m, b)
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
	u = Fn3700(m, b+112)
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
func Fn956(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, c, p, d, q, r, s, e, t, f int32
	var g, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int64
	var J, K, L, N, O, P, Q, R, S int64
	var T, U, h, V, W float64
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
	Fn1437(m, b+208)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = v
	Fn3826(m, l0, b+112, 99280, 1130696)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	Fn3826(m, b+176, b+96, 99280, 1130768)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if A == 1 {
		c = b + 192
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	Fn1533(m, b+144, b+80)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = b + 144
c:
	T = *(*float64)(unsafe.Add(a, uint32(c)))
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if D == 1 {
		d = b + 176
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	Fn1533(m, b+128, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	d = b + 128
d:
	U = *(*float64)(unsafe.Add(a, uint32(d)))
	h = base.F64_sub(T, U)
	if base.F64_eq(h, float64(0)) != 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = h
f:
	m.G0 = b + 2256
	return
a:
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	Fn3826(m, b+192, b+48, 99296, 1130840)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn3826(m, b+160, b+32, 99296, 1130912)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if N == 1 {
		e = b + 176
		goto g
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Fn1533(m, b+144, b+16)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	e = b + 144
g:
	V = *(*float64)(unsafe.Add(a, uint32(e)))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if Q == 1 {
		f = b + 160
		goto h
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	Fn1533(m, b+128, b)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = b + 128
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	W = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_sub(V, W)
	goto f
}
func Fn1051(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, A, c, i, d, B, C, D, E, F, G, H, I int32
	var J, K, L, N, O, P, Q, R, j, k, S, T, l, n, U, f int32
	var V, e, W int32
	var o, p, q, r, s, X, Y, t, u, v, w, Z, aa, ab, ac, ad int64
	var g, ae, h, af, ag, ah, ai float64
	x = m.G0
	b = x - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+176)) < 131073 {
		goto c
	}
	Fn1437(m, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	c = A + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	o = base.I64_extend_i32_u(i)
	p = o & 255
	g = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	if o&127 != 67 {
		k = i
		q = p
		h = g
		goto e
	}
	d = base.I32_trunc_sat_f64_u(g)
	B = *(*int32)(unsafe.Add(a, _consts[39]))
	if B != d {
		goto f
	}
	C = 0
	*(*int32)(unsafe.Add(a, _consts[40])) = C
f:
	D = *(*int32)(unsafe.Add(a, _consts[41]))
	if D != d {
		goto g
	}
	E = 0
	*(*int32)(unsafe.Add(a, _consts[42])) = E
g:
	F = *(*int32)(unsafe.Add(a, _consts[43]))
	if F != d {
		goto h
	}
	G = 0
	*(*int32)(unsafe.Add(a, _consts[44])) = G
h:
	H = *(*int32)(unsafe.Add(a, _consts[45]))
	if H != d {
		goto i
	}
	I = 0
	*(*int32)(unsafe.Add(a, _consts[46])) = I
i:
	J = *(*int32)(unsafe.Add(a, _consts[47]))
	if J != d {
		goto j
	}
	K = 0
	*(*int32)(unsafe.Add(a, _consts[48])) = K
j:
	L = *(*int32)(unsafe.Add(a, _consts[49]))
	if L != d {
		goto k
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = N
k:
	O = *(*int32)(unsafe.Add(a, _consts[51]))
	if O != d {
		goto l
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[52])) = P
l:
	Q = *(*int32)(unsafe.Add(a, _consts[53]))
	if Q != d {
		goto m
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[54])) = R
m:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))))
	ae = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	k = j
	q = base.I64_extend_i32_u(j) & 255
	h = ae
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = h
	if k&255 != 1 {
		goto n
	}
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(S)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = base.F64_add(h, float64(1))
d:
	l = 7
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	if n == l {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 0
	e = n
b:
	ai = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ai
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = v
	w = base.I64_extend_i32_u(e) & 255
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	Z = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn1049(m, l0, l1, b+48, b+32, b+16, b)
	a = m.M
	W = m.ExcPending
	if W == 0 {
		m.G0 = b + 2224
		return
	}
a:
	return
n:
	r = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	Fn1603(m, b+128, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+128))
	t = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = af
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto d
	}
	Fn3743(m, l1)
	a = m.M
	goto d
o:
	ag = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	if base.I32_trunc_sat_f64_u(ag) != 0 {
		e = l
		goto b
	}
	Fn1048(m, b+128)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+128))
	f = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = uint8(f)
	*(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = ah
	if uint32(f) < 3 {
		e = f
		goto b
	}
	Fn3743(m, l1)
	a = m.M
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))))
	e = V
	goto b
}
func Fn1060(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z int32
	var A, B, f, C, g, D, E, c, h, i, j, k, F, G, H, I int64
	var d, J, K, L, N, l, n, O, P, Q, o, e, p int64
	var R, S, T float64
	q = m.G0
	b = q - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+192)) < 131073 {
		goto b
	}
	Fn1437(m, b+192)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	Fn3826(m, b+160, b+96, 146928, 1320128)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	C = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = C
	g = f & 4294967295
	if g != 7 {
		goto e
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.I32_trunc_sat_f64_u(R) == 0 {
		goto c
	}
e:
	D = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	Fn3826(m, b+144, b+80, 145080, 1320200)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	h = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = h
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l1))) = h
	i = c & 4294967295
	if i != 7 {
		goto f
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto c
	}
f:
	if g == 0 {
		goto g
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	k = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	F = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	Fn1569(m, b+144, b+64, 145080, b+48, 1320272, 1)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	d = i
d:
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	Fn3826(m, b+144, b+32, 148128, 1320344)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	if base.I32_wrap_i64(d) == 0 {
		goto h
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
	n = 7
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn1569(m, b+144, b+16, 148128, b, 1320416, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l1))) = Q
	o = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = o
	e = o & 4294967295
	if e != 7 {
		d = e
		goto d
	}
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(T) != 0 {
		d = e
		goto d
	}
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2240
	return
a:
	return
h:
	Fn3714(m, 42, 85048)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn3714(m, 42, 85048)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, f, w, x, y, l, c, n, z, d, A, g, h int32
	var i int32
	var o, p, B, C, D, E, F, G, q, H, I, J, K, L, N, O int64
	var P, Q, R, S, T int64
	var j, U, e, r, k, s, V float64
	t = m.G0
	b = t - 2224
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+160)) < 131073 {
		goto b
	}
	Fn1437(m, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto c
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = base.I32_wrap_i64(p)
	if f != 33 {
		goto e
	}
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn1906(m, b+112, b+96)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	w = Fn3806(m, b+80, 26712, 6)
	a = m.M
	j = base.F64_convert_i32_s(w)
f:
	if base.F64_eq(j, float64(0)) != 0 {
		e = j
		goto g
	}
	U = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = base.F64_convert_i32_u(base.B2i32(p&4294967295 != 7) | base.B2i32(base.I32_trunc_sat_f64_u(U) != 0))
g:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = e
	r = float64(0)
	if base.F64_gt(e, r)|base.F64_lt(e, r) != 1 {
		goto h
	}
	F = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	Fn3826(m, b+128, b+64, 86176, 1094048)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	l = y + l1
	k = *(*float64)(unsafe.Add(a, uint32(l)+392))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l)+400)))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = base.I64_extend_i32_u(c)
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = k
	s = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if q != 1 {
		goto i
	}
	d = base.B2i32(c == 1) & base.F64_eq(s, k)
a:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(d)
h:
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	g = b + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if h < 6 {
		goto d
	}
	if h&2147483519 == 67 {
		goto d
	}
	V = *(*float64)(unsafe.Add(a, uint32(g)))
	if base.B2i32(h != 7)|base.B2i32(base.I32_trunc_sat_f64_u(V) != 0) != 0 {
		i = g
		goto k
	}
d:
	i = b
k:
	Q = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = R
l:
	m.G0 = b + 2224
	return
c:
	return
e:
	j = base.F64_convert_i32_u(base.B2i32(2 < uint32(f&-5)) & base.B2i32(f&-129 != 67))
	goto f
i:
	n = base.I32_wrap_i64(q)
	if n&-129 != 67 {
		goto m
	}
	if c&127 == 67 {
		H = *(*int64)(unsafe.Add(a, uint32(b)+136))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
		I = *(*int64)(unsafe.Add(a, uint32(b)+128))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
		J = *(*int64)(unsafe.Add(a, uint32(b)+2208))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+2216))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
		z = Fn3807(m, b+48, b+32)
		a = m.M
		d = z
		goto a
	}
m:
	if n != c {
		d = 0
		goto a
	}
	d = base.B2i32(base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(k))
	goto a
j:
	S = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	goto l
}
func Fn1087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var t, b, u, v, g, i, w, x, y, j, k, l, h, d, z, A int32
	var B, c, e, n, o, C, D, E, F int32
	var f, p, G, H, I, J, K, L, N, O, P, Q, q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, ad, r int64
	var s float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn1437(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = g + l1
	p = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	s = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if p != 72 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(s))+12))
	if w == 0 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	Fn3826(m, b+224, b+96, 88560, 1150064)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	Fn2474(m, b+192, b+80, b+64, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if F == 0 {
		goto f
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
g:
	m.G0 = b + 2304
	return
a:
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	Fn3826(m, b+208, b+160, 88560, 1673288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	Fn2474(m, b+192, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
e:
	j = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	k = 72
	l = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[13]))))
	h = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if uint32(z) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = d + l
	A = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(A+int32(uint32(d)>>4)))) = uint8(k)
	c = d
i:
	e = g + c
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	P = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	Fn3788(m, c, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(c)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn1784(m, b+192, b+n, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto c
h:
	B = Fn3716(m, l, k)
	a = m.M
	c = B
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	goto g
}
func Fn1166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, i, e, E, F, j, k, G, l, n, o, H, p int32
	var q, I, J, K int32
	var f, r, s, t, L, N, O, P, Q, R, S, u, T, U, V, W int64
	var X, v int64
	var Y, w, d, x, g, y, Z, c, z, h, A float64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+224)) < 131073 {
		goto b
	}
	Fn1437(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	e = i + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	Y = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Y
	if r == f {
		goto c
	}
	s = 4685086665918644224
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn1787(m, b+192, b+80, b+64, 775144822)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = i + E
	w = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[57])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = w
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(k) & 255
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if O == 1 {
		l = b + 192
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn1533(m, b+112, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = b + 112
d:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if k&255 == 1 {
		c = w
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn1533(m, b+96, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = Z
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(q | o)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	Fn1569(m, b+144, b+16, 170160, b, 1443608, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
k:
	m.G0 = b + 2272
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto l
	}
	x = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto m
	}
	y = g
n:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
l:
	o = n
	goto f
m:
	y = base.F64_add(g, x)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto o
	}
	z = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	A = h
q:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
o:
	q = p
	goto i
p:
	A = base.F64_add(h, z)
	goto q
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto k
}
func Fn1174(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var o, b, p, q, r, c, d, e, s, t, u, v, w int32
	var i, x, y, z, A, j, B, k, l, C, D, f, E, F, G, H int64
	var I, J, K, L, n int64
	var g, h, N float64
	o = m.G0
	b = o - 2272
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(p-(b+192)) < 131073 {
		goto d
	}
	Fn1437(m, b+192)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto b
	}
d:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	c = r + l1
	g = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))))
	h = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = base.I64_extend_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = base.I64_extend_i32_u(d) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+2256)) = g
	if e != 1 {
		goto e
	}
	if d&255 != 1 {
		goto a
	}
	if base.F64_ne(h, g) != 0 {
		goto a
	}
c:
	w = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if w == 0 {
		goto f
	}
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
g:
	m.G0 = b + 2272
	return
b:
	return
a:
	N = *(*float64)(unsafe.Add(a, uint32(c)+2760))
	*(*float64)(unsafe.Add(a, uint32(b)+2240)) = N
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+2768)))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	B = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	Fn3826(m, b+176, b+80, 175872, 1507688)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	C = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = D
	Fn1175(m, b+176, b+64)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	E = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn2479(m, b+128, b+48, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
	goto c
e:
	if e&127 != 67 {
		goto h
	}
	if d&127 == 67 {
		goto i
	}
h:
	if e != d&255 {
		goto a
	}
	if base.I32_trunc_sat_f64_u(h) != base.I32_trunc_sat_f64_u(g) {
		goto a
	}
	goto c
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	s = Fn3807(m, b+112, b+96)
	a = m.M
	if s != 0 {
		goto c
	}
	goto a
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto g
}
func Fn1175(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, c, d, w, f, x, y, g, z, h, A, i, e int32
	var B, C, j, D, E, F int32
	var k, G, H, I, l, J, K, L, n, o, p, N, O, P, q, r int64
	var Q, R, S, T, U, V int64
	var W, X, s, Y float64
	t = m.G0
	b = t - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+224)) < 131073 {
		goto b
	}
	Fn1437(m, b+224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn1521(m, b+192, 2)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(b)+192))
	d = c + base.I32_trunc_sat_f64_u(W)
	I = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(I)
	X = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = X
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(w)
	f = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	if f != 0 {
		goto c
	}
	x = Fn3794(m, 175896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(x)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	Fn2030(m, b+144, b+96, 1068632, b+80)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l1))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	g = 0
	z = *(*int32)(unsafe.Add(a, _consts[17]))
	h = Fn3694(m, g, 6)
	a = m.M
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	i = h + A
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(i))) = z + 861
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 6
	s = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = s
	Fn1521(m, b+176, 2)
	a = m.M
	Y = *(*float64)(unsafe.Add(a, uint32(b)+176))
	e = c + base.I32_trunc_sat_f64_u(Y)
	B = 6
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(B)
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = s
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(C)
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	if j != 0 {
		goto e
	}
	D = Fn3794(m, 176144)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(D)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	N = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	Fn2030(m, b+144, b+64, 1068704, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
f:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = 4685284578011643904
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn1788(m, b+144, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
		V = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(f)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto f
}
func Fn1186(m *base.Module, l0 int32, l1 int32) {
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
	Fn1437(m, b+112)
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
	Fn3826(m, b+96, b+80, 5712, 1432304)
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
	Fn3826(m, b+96, b+64, 86328, 1432376)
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
	Fn3826(m, b+96, b+48, 86328, 1432448)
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
	Fn3826(m, b+96, b+32, 86328, 1432520)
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
	Fn3826(m, b+96, b+16, 86328, 1432592)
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
	Fn3826(m, b+96, b, 5712, 1432664)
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
func Fn1241(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn1437(m, b+224)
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
	i = 4683969287226916864
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	Fn1888(m, b+176, b+128, b+112)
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
	Fn3826(m, b+176, b+32, 137640, 1140632)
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
	k = 4683969836982730752
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	D = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	Fn1888(m, b+176, b+96, b+80)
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
	Fn3826(m, b+192, b+64, 137656, 1140704)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = I
	Fn1533(m, b+176, b+48)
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
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, i, e, E, F, j, k, G, l, n, o, H, p int32
	var q, I, J, K int32
	var f, r, s, t, L, N, O, P, Q, R, S, u, T, U, V, W int64
	var X, v int64
	var Y, w, d, x, g, y, Z, c, z, h, A float64
	B = m.G0
	b = B - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+224)) < 131073 {
		goto b
	}
	Fn1437(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	e = i + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = r
	Y = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = Y
	if r == f {
		goto c
	}
	s = 4685086665918644224
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn1787(m, b+192, b+80, b+64, 775144822)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = i + E
	w = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = w
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = base.I64_extend_i32_u(k) & 255
	O = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if O == 1 {
		l = b + 192
		goto d
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	Fn1533(m, b+112, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = b + 112
d:
	d = *(*float64)(unsafe.Add(a, uint32(l)))
	if base.F64_lt(base.F64_abs(d), float64(9.223372036854776e+18)) == 0 {
		goto e
	}
	o = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(d))
f:
	if k&255 == 1 {
		c = w
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = S
	Fn1533(m, b+96, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*float64)(unsafe.Add(a, uint32(b)+96))
	c = Z
g:
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto h
	}
	q = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
i:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(q | o)
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	V = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	Fn1569(m, b+144, b+16, 170160, b, 1443752, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == 0 {
		goto j
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
k:
	m.G0 = b + 2272
	return
a:
	return
c:
	Fn3714(m, 42, 85048)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if 9218868437227405311 < base.I64_reinterpret_f64(d)&9223372036854775807 {
		n = 0
		goto l
	}
	x = float64(4.294967296e+09)
	g = base.F64_copysign(base.F64_sub(d, base.F64_mul(base.F64_trunc(base.F64_mul(d, float64(2.3283064365386963e-10))), x)), d)
	if base.F64_lt(g, float64(0)) != 0 {
		goto m
	}
	y = g
n:
	n = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(y))
l:
	o = n
	goto f
m:
	y = base.F64_add(g, x)
	goto n
h:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		p = 0
		goto o
	}
	z = float64(4.294967296e+09)
	h = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), z)), c)
	if base.F64_lt(h, float64(0)) != 0 {
		goto p
	}
	A = h
q:
	p = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(A))
o:
	q = p
	goto i
p:
	A = base.F64_add(h, z)
	goto q
j:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto k
}
func Fn1284(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, b, r, s, c, d, t, u, v, e, f, w, x int32
	var g, h, i, j float64
	var k, l, y, z, A, B, C, D, E, F, G, H, n, o, I, J int64
	var K, L, N, O, P, Q, R, S, p int64
	q = m.G0
	b = q - 2224
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+176)) < 131073 {
		goto e
	}
	Fn1437(m, b+176)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto d
	}
e:
	g = *(*float64)(unsafe.Add(a, uint32(l3)))
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	h = *(*float64)(unsafe.Add(a, uint32(l4)))
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if l != 1 {
		goto f
	}
	if k != 1 {
		goto c
	}
	if base.F64_ne(g, h) != 0 {
		goto c
	}
a:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 2224
	return
d:
	return
c:
	C = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	Fn459(m, b+160, l1, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(l4))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	Fn459(m, b+144, l1, b+80)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	i = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*float64)(unsafe.Add(a, uint32(b)+144))
	o = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if o != 1 {
		goto g
	}
	if n != 1 {
		goto b
	}
	if base.F64_ne(j, i) != 0 {
		goto b
	}
	goto a
f:
	c = base.I32_wrap_i64(k)
	d = base.I32_wrap_i64(l)
	if d&-129 != 67 {
		goto h
	}
	if c&-129 == 67 {
		goto i
	}
h:
	if d != c {
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != base.I32_trunc_sat_f64_u(h) {
		goto c
	}
	goto a
i:
	y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = B
	t = Fn3807(m, b+128, b+112)
	a = m.M
	if t != 0 {
		goto a
	}
	goto c
b:
	N = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	Fn2476(m, b+160, b+32, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto d
	}
	goto a
g:
	e = base.I32_wrap_i64(n)
	f = base.I32_wrap_i64(o)
	if f&-129 != 67 {
		goto j
	}
	if e&-129 == 67 {
		goto k
	}
j:
	if f != e {
		goto b
	}
	if base.I32_trunc_sat_f64_u(j) != base.I32_trunc_sat_f64_u(i) {
		goto b
	}
	goto a
k:
	I = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	w = Fn3807(m, b+64, b+48)
	a = m.M
	if w != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1307(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, u, v, w, x, c, d, k, y, e, z, f, l, A, g int32
	var n, B, C, o, D, E, F, G, H, I, p, J, K, L, N int64
	var h, q, i, r, j, s float64
	t = m.G0
	b = t - 2192
	m.G0 = b
	if 33030144 <= uint32(b+128) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+128)) < 131073 {
		goto d
	}
	Fn1437(m, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
d:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	B = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = C
	Fn3826(m, b+112, b+80, 100296, 1563560)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = x + l1
	h = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = h
	q = *(*float64)(unsafe.Add(a, uint32(b)+112))
	o = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if o != 1 {
		goto e
	}
	e = base.B2i32(d == 1) & base.F64_eq(q, h)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	i = base.F64_convert_i32_s(e)
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	r = float64(0)
	if base.F64_gt(i, r)|base.F64_lt(i, r) != 0 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	Fn3826(m, b+96, b+32, 100296, 1563632)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = base.I64_extend_i32_u(f)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = j
	s = *(*float64)(unsafe.Add(a, uint32(b)+96))
	p = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if p != 1 {
		goto g
	}
	g = base.B2i32(f == 1) & base.F64_eq(s, j)
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(g)
f:
	m.G0 = b + 2192
	return
a:
	return
e:
	k = base.I32_wrap_i64(o)
	if k&-129 != 67 {
		goto h
	}
	if d&127 == 67 {
		D = *(*int64)(unsafe.Add(a, uint32(b)+120))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
		E = *(*int64)(unsafe.Add(a, uint32(b)+112))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
		F = *(*int64)(unsafe.Add(a, uint32(b)+2176))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
		G = *(*int64)(unsafe.Add(a, uint32(b)+2184))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
		y = Fn3807(m, b+64, b+48)
		a = m.M
		e = y
		goto b
	}
h:
	if k != d {
		e = 0
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(h))
	goto b
g:
	l = base.I32_wrap_i64(p)
	if l&-129 != 67 {
		goto i
	}
	if f&127 == 67 {
		J = *(*int64)(unsafe.Add(a, uint32(b)+104))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = J
		K = *(*int64)(unsafe.Add(a, uint32(b)+96))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
		L = *(*int64)(unsafe.Add(a, uint32(b)+2176))
		*(*int64)(unsafe.Add(a, uint32(b))) = L
		N = *(*int64)(unsafe.Add(a, uint32(b)+2184))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
		A = Fn3807(m, b+16, b)
		a = m.M
		g = A
		goto c
	}
i:
	if l != f {
		g = 0
		goto c
	}
	g = base.B2i32(base.I32_trunc_sat_f64_u(s) == base.I32_trunc_sat_f64_u(j))
	goto c
}
func Fn1325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t, u int32
	var e, v, w, f, x, y, z, g, A, B, C, c, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, h int64
	var S, T, d, U float64
	_ = p
	i = m.G0
	b = i - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(j-(b+144)) < 131073 {
		goto c
	}
	Fn1437(m, b+144)
	a = m.M
	k = m.ExcPending
	if k != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	Fn3826(m, b+128, b+96, 148144, 1222280)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = f
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l1))) = x
	if base.I32_wrap_i64(f) != 7 {
		goto g
	}
	S = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(S) == 0 {
		goto d
	}
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	Fn3826(m, b+2192, b+80, 154488, 1222352)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	A = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = A
	if base.I32_wrap_i64(g) != 7 {
		goto h
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.I32_trunc_sat_f64_u(T) == 0 {
		goto d
	}
h:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn3826(m, b+2192, b+64, 159728, 1222424)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	D = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = D
	d = *(*float64)(unsafe.Add(a, uint32(b)+128))
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = F
	p = base.B2i32(c != 1)
	if c != 1 {
		goto i
	}
	if base.F64_eq(d, float64(0)) != 0 {
		goto e
	}
i:
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = c
	if c != 1 {
		goto f
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if G != 1 {
		goto f
	}
	U = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(d, U) != 0 {
		goto b
	}
e:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)+136))
	if s == 0 {
		goto k
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	Fn1569(m, b+2192, b+16, 159728, b, 1222496, 1)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 2208
	return
a:
	return
k:
	Fn3714(m, 42, 85048)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = d
	goto j
f:
	H = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = K
	q = Fn3820(m, b+48, b+32)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto e
	}
	goto b
	goto b
}
func Fn1471(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, g, i, j, h, e, E, F, G, H, c, I int32
	var k, J, l, K, n, L, o, p, N, q, f, O, P, r, Q, R int32
	var S, s, t, T, u, U, V int32
	var d, v, w, W, X, Y, Z, aa, x, y, z, ab, ac, ad, ae, af int64
	var ag, ah, ai, aj int64
	var ak, al float64
	A = m.G0
	b = A - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(B-(b+224)) < 131073 {
		goto b
	}
	Fn1437(m, b+224)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	D = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	j = int32(*(*uint16)(unsafe.Add(a, uint32(i<<1)+uint32(_consts[13]))))
	h = i * 12
	e = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if uint32(E) <= uint32(e) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = e + j
	F = *(*int32)(unsafe.Add(a, _consts[16]))
	G = 37
	*(*uint8)(unsafe.Add(a, uint32(F+int32(uint32(e)>>4)))) = uint8(G)
	c = e
d:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(I+c))) = D
	k = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	l = J + c + k
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(k)
	K = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(K+c)+4)) = 1
	n = g + c
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(n)+8)) = ak
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(v)
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto e
	}
	Fn3743(m, c)
	a = m.M
e:
	L = 0
	o = *(*int32)(unsafe.Add(a, _consts[71]))
	p = Fn3694(m, L, 6)
	a = m.M
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	q = p + N
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(q))) = o + 42
	Fn1521(m, l0, 2)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(l0)))
	f = g + base.I32_trunc_sat_f64_u(al)
	O = 6
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(O)
	*(*float64)(unsafe.Add(a, uint32(f)+24)) = base.F64_convert_i32_u(p)
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(P)
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	if r != 0 {
		goto f
	}
	Q = Fn3794(m, 81864)
	a = m.M
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(Q)
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	Fn2030(m, b+160, b+128, 1050336, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
g:
	Z = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, _consts[74]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn1549(m, b+208, b+96)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	s = 0
	t = Fn3694(m, s, 6)
	a = m.M
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	u = t + T
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(u))) = o + 43
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(t)
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	ab = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	Fn1724(m, b+160, b+80, b+64, b+48)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn1886(m, b+160, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	H = Fn3716(m, j, 37)
	a = m.M
	c = H
	goto d
f:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(r)
	goto g
}
func Fn1493(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, I, b, n, f, o, J, K, g, p, q, r, L, N, s, h int32
	var i, c, t, O, P, u, Q, v, R, w, x, d, y, S, T, U int32
	var V, z, W, X, Y, Z, A, B, j, C, D, aa, k, ab, ac, ad int32
	var E, e, ae, af, ag, ah, F, G, ai, aj, ak, al, am, H int64
	_, _, _, _ = N, O, U, W
	l = 0
	I = m.G0
	b = I - 2192
	m.G0 = b
	n = -1
	f = l
	o = l
f:
	if n == 1 {
		d = f
		y = o
		goto b
	}
	if 33030144 <= uint32(b+128) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+128)) < 131073 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = f
	Fn1437(m, b+128)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	g = 0
	p = *(*int32)(unsafe.Add(a, _consts[21]))
	q = p + 1
	*(*int32)(unsafe.Add(a, _consts[21])) = q
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	r = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, _consts[75])) = g
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = g
	L = *(*int32)(unsafe.Add(a, _consts[22]))
	if p < L {
		v = q
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = r
	N = 0
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	h = *(*int32)(unsafe.Add(a, _consts[22]))
	if s <= h {
		t = h
		goto g
	}
	i = h
h:
	if i != 0 {
		goto i
	}
	c = 8
j:
	if c < s {
		i = c
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[22])) = c
	t = c
g:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[23]))
	u = Fn1433(m, P, t*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[23])) = u
	if u != 0 {
		goto k
	}
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
m:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if ad != 2 {
		goto n
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
o:
	m.G0 = b + 2192
	return
a:
	Z = int32(m.ExcTag)
	ak = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto p
	}
	m.ExcPending = 1
q:
	return
b:
	if y != 0 {
		goto r
	}
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = d
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	Fn2485(m, b+88, b+32, b+16)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ah
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 2
	T = *(*int32)(unsafe.Add(a, _consts[21]))
	z = T
s:
	W = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = d
	*(*int32)(unsafe.Add(a, _consts[21])) = z + -1
	X = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if X != 1 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2188)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	Fn3712(m, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto l
d:
	R = *(*int32)(unsafe.Add(a, _consts[23]))
	w = R + v*164 + -164
	x = b + 52
	if x == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	d = r
	y = 0
	goto b
k:
	Q = *(*int32)(unsafe.Add(a, _consts[21]))
	v = Q
	goto d
i:
	c = i << 1
	goto j
t:
	base.Wasm_trap_unreachable()
	for {
	}
r:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[21]))
	F = *(*int64)(unsafe.Add(a, _consts[34]))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	G = *(*int64)(unsafe.Add(a, _consts[35]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	z = V
	goto s
p:
	A = int32(ak)
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(A+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	C = b + 52
	D = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if D == 0 {
		goto e
	}
	if C == 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == C {
		goto u
	}
	k = 0
v:
	if k != 0 {
		ab = *(*int32)(unsafe.Add(a, uint32(b)+2188))
		n = k
		f = ab
		o = B
		goto f
	}
	Fn21(m, j, B)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto q
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	k = D
	goto v
n:
	H = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	goto o
}
func Fn1516(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, e, n, o, f, g, p, q, h, i, r, s, j, k, t, u int64
	var v, w, x, y, z int64
	var A, b, c, B, l, C, D, E, F int32
	var G float64
	d = 0
	A = m.G0
	b = A - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	c = base.I32_wrap_i64(e)
	if c&-129 != 67 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
a:
	m.G0 = b + 160
	return
d:
	switch c {
	case 0:
		goto e
	default:
	case 5:
		goto f
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = base.I32_trunc_sat_f64_u(G)
	if e&4294967295 != 7 {
		goto c
	}
	if l != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4648066659167240192
	goto a
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4647925921678884864
	goto a
f:
	Fn3714(m, 42, 488)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
c:
	switch c + -1 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	if c == 36 {
		goto i
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	Fn1775(m, b+128, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if v&4294967167 != 67 {
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto a
g:
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	i = 4621819117588971520
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = i
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	Fn1877(m, l0, b+96, b+80)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto a
h:
	f = 2
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	g = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	C = Fn3821(m, b+64, b+48)
	a = m.M
	switch C {
	case 0, 2:
		goto k
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4648137027911417856
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4648207396655595520
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(l)
	goto a
j:
	y = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	Fn1516(m, l0, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn1563(m *base.Module, l0 int32) int32 {
	a := m.M
	var aJ, b, c, D, d, E, ab, ac, l, f, F, G, H, ad, ae, s int32
	var t, u, v, I, aK, g, n, aL, aM, aN, J, aO, w, K, h, aP int32
	var aQ, aR, aS, aT, L, aU, aV, aW, aX, af, x, N, i, aY, aZ, a0 int32
	var a1, a2, j, o, a3, a4, a5, O, a6, y, P, k, a7, a8, a9, ba int32
	var bb, Q, bc, bd, be, bf, p, ag, q, ah, ai, z, R, S, T, A int32
	var aj, ak, al, bg, bh, am, U, r, an, ao, ap, bi, aq, bj, bk int32
	var bl, e, bm, bn, bo float64
	var bp, bq, ar, V, br, bs, as, at, W, au, X, av, aw, B, ax, ay int64
	var az, bt, bu, bv, aA, Y, bw, bx, aB, aC, Z, aD, aa, aE, aF, C int64
	var aG, aH, aI, by int64
	_, _, _, _, _, _ = aM, aU, aX, a4, bc, bf
	aJ = 0
	b = *(*int32)(unsafe.Add(a, _consts[1]))
	bl = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = b + base.I32_trunc_sat_f64_u(bl)
	D = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if 5 <= uint32(d) {
		goto h
	}
	s = aJ
	t = 162
	u = 80
	v = 0
b:
	I = s + u
	if uint32(I) < 8193 {
		goto i
	}
	aK = m.G0
	g = aK - 32
	m.G0 = g
	n = I
e:
	aL = *(*int32)(unsafe.Add(a, _consts[76]))
	if aL != 0 {
		goto j
	}
	Fn3718(m)
	a = m.M
	goto e
h:
	E = 2
k:
	ab = 1
	ac = E + ab
	if ac < E {
		goto l
	}
	l = ac
m:
	if ab<<(uint(l)%32) < d {
		E = l
		goto k
	}
	f = l & 31
	F = int32(20) << (uint(f) % 32)
	G = base.B2i32(3 < uint32(f))
	H = l | -96
	if 4 <= uint32(f) {
		goto n
	}
	s = 0
	t = H
	u = F
	v = G
	goto b
l:
	l = 2147483647
	goto m
n:
	if 15 < uint32(f) {
		goto o
	}
	e = base.F64_convert_i32_u(int32(5) << (uint(f) % 32))
p:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto q
	}
	if base.F64_lt(e, float64(2.147483648e+09)) != 0 {
		s = base.I32_trunc_sat_f64_s(e)
		t = H
		u = F
		v = G
		goto b
	}
q:
	if base.F64_lt(e, float64(0)) != 0 {
		goto r
	}
	ad = 2147483647
s:
	if base.F64_ne(e, e) != 0 {
		goto t
	}
	ae = ad
u:
	s = ae
	t = H
	u = F
	v = G
	goto b
o:
	e = base.F64_convert_i32_s(int32(10) << (uint(f) % 32))
	goto p
r:
	ad = -2147483648
	goto s
t:
	ae = 0
	goto u
a:
	ag = 2147483647
	if uint32(p) < uint32(ag) {
		goto v
	}
	q = ag
w:
	ah = b + q
	*(*uint8)(unsafe.Add(a, uint32(ah)+19)) = uint8(t)
	if d == 0 {
		goto f
	}
	if d == 1 {
		r = 0
		goto x
	}
	ai = 0
	z = ai
	R = ai
	S = 8
	T = q
y:
	A = b + T
	aj = 8
	ak = b + (S + (D + z&-8))
	bm = *(*float64)(unsafe.Add(a, uint32(ak)))
	*(*float64)(unsafe.Add(a, uint32(A+aj))) = bm
	al = b + (z + (D + R&-64))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(A+17))) = uint8(bg)
	bn = *(*float64)(unsafe.Add(a, uint32(ak+aj)))
	*(*float64)(unsafe.Add(a, uint32(A+28))) = bn
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(al+1))))
	*(*uint8)(unsafe.Add(a, uint32(A+37))) = uint8(bh)
	am = 16
	U = z + 2
	if d&65534 != U {
		z = U
		R = R + am
		S = S + am
		T = T + 40
		goto y
	}
	if d&1 == 0 {
		goto f
	}
	r = U
x:
	an = ah + r*20
	ao = b + D
	ap = r << 3
	bo = *(*float64)(unsafe.Add(a, uint32(ao+8+ap+r&2147483640)))
	*(*float64)(unsafe.Add(a, uint32(an)+8)) = bo
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(ao+r+ap&-64))))
	*(*uint8)(unsafe.Add(a, uint32(an)+17)) = uint8(bi)
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	aq = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(aq)
	if v == aq {
		goto z
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bk = bj | 40
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(bk)
z:
	return q
i:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(I+7)>>3))+uint32(_consts[77]))))
	x = int32(*(*uint16)(unsafe.Add(a, uint32(af<<1)+uint32(_consts[13]))))
	N = af * 12
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14])))
	aY = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[15])))
	if uint32(aY) <= uint32(i) {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[14]))) = i + x
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, _consts[16]))
	a1 = 254
	*(*uint8)(unsafe.Add(a, uint32(a0+int32(uint32(i)>>4)))) = uint8(a1)
	if x == aZ {
		p = i
		goto a
	}
	base.MemoryFill(m, b+i, int32(0), x)
	p = i
	goto a
B:
	p = L
	goto a
C:
	aU = 0
	aV = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = aV
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	bt = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bt) >> 20)
	aW = *(*int32)(unsafe.Add(a, _consts[80]))
	aX = Fn3688(m, aW, 33562026, g)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = g + 32
	goto B
D:
	*(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14]))) = h + w
	aQ = *(*int32)(unsafe.Add(a, _consts[16]))
	aR = -2
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(h)>>4)))) = uint8(aR)
	if w == 0 {
		L = h
		goto c
	}
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, aT+h, aS, w)
	L = h
	goto c
j:
	aM = 0
	bp = *(*int64)(unsafe.Add(a, _consts[81]))
	bq = *(*int64)(unsafe.Add(a, _consts[82]))
	ar = bp + bq
	V = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	br = *(*int64)(unsafe.Add(a, _consts[84]))
	if br < 51 {
		X = V
		goto E
	}
	bs = *(*int64)(unsafe.Add(a, _consts[85]))
	as = bs << 1
	at = 134217728
	if as < at {
		goto F
	}
	W = at
G:
	if V < W {
		goto H
	}
	au = V
I:
	X = au
E:
	av = 134217728
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(aw) < uint64(av) {
		goto J
	}
	B = 0
K:
	ax = 1048576
	if uint64(ax) < uint64(B) {
		goto L
	}
	ay = ax
M:
	if uint64(B) < uint64(X) {
		goto N
	}
	az = X
O:
	if ar < az {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, ar)
	a = m.M
P:
	if uint32(n) < 8193 {
		goto Q
	}
	aN = Fn3738(m, n, 0)
	a = m.M
	L = aN
	goto c
F:
	W = as
	goto G
H:
	au = W
	goto I
J:
	B = int64(uint64(av-aw) >> 2)
	goto K
L:
	ay = B
	goto M
N:
	az = ay
	goto O
Q:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[77]))))
	aO = Fn3736(m, J)
	a = m.M
	if aO == 0 {
		goto C
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[13]))))
	K = J * 12
	h = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[14])))
	aP = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[15])))
	if uint32(aP) <= uint32(h) {
		n = w
		goto e
	}
	goto D
A:
	a2 = m.G0
	j = a2 - 32
	m.G0 = j
	o = x
g:
	a3 = *(*int32)(unsafe.Add(a, _consts[76]))
	if a3 != 0 {
		goto R
	}
	Fn3718(m)
	a = m.M
	goto g
S:
	p = Q
	goto a
T:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(j+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(j))) = o
	by = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = int64(uint64(by) >> 20)
	be = *(*int32)(unsafe.Add(a, _consts[80]))
	bf = Fn3688(m, be, 33562026, j)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = j + 32
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14]))) = k + y
	a8 = *(*int32)(unsafe.Add(a, _consts[16]))
	a9 = -2
	*(*uint8)(unsafe.Add(a, uint32(a8+int32(uint32(k)>>4)))) = uint8(a9)
	if y == 0 {
		Q = k
		goto d
	}
	ba = 0
	bb = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bb+k, ba, y)
	Q = k
	goto d
R:
	a4 = 0
	bu = *(*int64)(unsafe.Add(a, _consts[81]))
	bv = *(*int64)(unsafe.Add(a, _consts[82]))
	aA = bu + bv
	Y = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bw = *(*int64)(unsafe.Add(a, _consts[84]))
	if bw < 51 {
		aa = Y
		goto V
	}
	bx = *(*int64)(unsafe.Add(a, _consts[85]))
	aB = bx << 1
	aC = 134217728
	if aB < aC {
		goto W
	}
	Z = aC
X:
	if Y < Z {
		goto Y
	}
	aD = Y
Z:
	aa = aD
V:
	aE = 134217728
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(aF) < uint64(aE) {
		goto aa
	}
	C = 0
ab:
	aG = 1048576
	if uint64(aG) < uint64(C) {
		goto ac
	}
	aH = aG
ad:
	if uint64(C) < uint64(aa) {
		goto ae
	}
	aI = aa
af:
	if aA < aI {
		goto ag
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, aA)
	a = m.M
ag:
	if uint32(o) < 8193 {
		goto ah
	}
	a5 = Fn3738(m, o, 0)
	a = m.M
	Q = a5
	goto d
W:
	Z = aB
	goto X
Y:
	aD = Z
	goto Z
aa:
	C = int64(uint64(aE-aF) >> 2)
	goto ab
ac:
	aH = C
	goto ad
ae:
	aI = aH
	goto af
ah:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[77]))))
	a6 = Fn3736(m, O)
	a = m.M
	if a6 == 0 {
		goto T
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(O<<1)+uint32(_consts[13]))))
	P = O * 12
	k = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	a7 = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[15])))
	if uint32(a7) <= uint32(k) {
		o = y
		goto g
	}
	goto U
v:
	q = p
	goto w
}
func Fn1606(m *base.Module, l0 int32) {
	a := m.M
	var k, D, b, d, l, E, F, n, o, G, p, q, H, e, f, r int32
	var I, J, K, L, s, t, N, O, u, v, P, w, x, Q, g, R int32
	var S, T, U, V, i, W, X, y, Y, Z, aa, ab int32
	var z, ac, ad, j, ae, af, ag, ah, ai, aj, ak, al, am, an, c, A int64
	var B, h, ao, ap, aq, ar, C int64
	var as, at, au float64
	_, _, _, _ = E, J, N, T
	k = 0
	z = 0
	D = m.G0
	b = D - 176
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = z
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, _consts[86]))
	if l == k {
		e = k
		goto c
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[87]))
	n = *(*int32)(unsafe.Add(a, _consts[88]))
	o = *(*int32)(unsafe.Add(a, uint32(F+n<<2)))
	G = *(*int32)(unsafe.Add(a, _consts[89]))
	p = -1
	*(*int32)(unsafe.Add(a, _consts[88])) = (G + p) & (n + 1)
	q = l + p
	*(*int32)(unsafe.Add(a, _consts[86])) = q
	if q != 0 {
		e = o
		goto c
	}
	H = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = H
	e = o
c:
	if e == 0 {
		goto f
	}
	f = e
g:
	r = d + f
	I = int32(*(*uint8)(unsafe.Add(a, uint32(r)+32)))
	if I != 11 {
		goto h
	}
	J = 0
	ac = *(*int64)(unsafe.Add(a, _consts[90]))
	ad = *(*int64)(unsafe.Add(a, uint32(r)+40))
	*(*int64)(unsafe.Add(a, _consts[90])) = ad
	Fn3699(m, f)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, _consts[90])) = ac
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[86]))
	if t == s {
		g = s
		goto d
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[87]))
	u = *(*int32)(unsafe.Add(a, _consts[88]))
	v = *(*int32)(unsafe.Add(a, uint32(O+u<<2)))
	P = *(*int32)(unsafe.Add(a, _consts[89]))
	w = -1
	*(*int32)(unsafe.Add(a, _consts[88])) = (P + w) & (u + 1)
	x = t + w
	*(*int32)(unsafe.Add(a, _consts[86])) = x
	if x != 0 {
		g = v
		goto d
	}
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[88])) = Q
	g = v
d:
	if g != 0 {
		f = g
		goto g
	}
f:
	R = 0
	as = *(*float64)(unsafe.Add(a, _consts[91]))
	S = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(as))))
	if S == R {
		goto j
	}
k:
	j = int64(*(*uint32)(unsafe.Add(a, _consts[92])))
	T = base.B2i32(j != 6)
	if j != 6 {
		goto l
	}
	ae = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ae
	af = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	Fn1939(m, b+144, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
m:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = al
	if j != 6 {
		goto b
	}
	at = *(*float64)(unsafe.Add(a, uint32(b)+160))
	i = d + base.I32_trunc_sat_f64_u(at)
	W = int32(*(*uint8)(unsafe.Add(a, uint32(i)+34)))
	if W&255 != 0 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+32)))
	if X&255 != 2 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, _consts[92]))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = am
	an = *(*int64)(unsafe.Add(a, _consts[94]))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	c = *(*int64)(unsafe.Add(a, uint32(i)))
	if 18444492273895866367 < uint64(c) {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
e:
	A = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	ao = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ap
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	aq = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ar
	Fn2479(m, b+112, b+48, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
b:
	au = *(*float64)(unsafe.Add(a, _consts[91]))
	Z = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(au))))
	if Z != 0 {
		goto k
	}
j:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[95]))
	*(*int32)(unsafe.Add(a, _consts[95])) = ab + 1
	*(*int32)(unsafe.Add(a, _consts[96])) = aa
	C = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(l0))) = C
	m.G0 = b + 176
	return
h:
	Fn2064(m, b+160, f)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		goto i
	}
a:
	return
l:
	ag = *(*int64)(unsafe.Add(a, _consts[91]))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, _consts[93]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn1935(m, b+112, b+80)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	goto m
n:
	if c&4398046511104 != 0 {
		y = b + 112
		*(*int64)(unsafe.Add(a, uint32(y)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto e
}
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, x, S, y, aS, e, f, b, l, T, U, j, V, g, h float64
	var n float64
	var W, X, o, Y, z, Z, aa, ab, A, B, ac, aT, ad, C, aU, ae int32
	var af, p, ag, ah, D, q, E, aV, ai, r, F, aj, ak, al, s, am int32
	var an, ao, ap, G, t, u, aq, ar, H, as, at, v, au, av, aw, ax int32
	var ay, az, aA, aW, aB, aC int32
	var k, I, i, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, J, K int64
	var L, N, aO, aP, O, P, w, Q, aQ, R, aR int64
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto b
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto b
	}
	o = base.I32_trunc_sat_f64_s(c)
n:
	if o < 10 {
		x = float64(1)
		goto o
	}
	Y = o
	z = 1
p:
	Z = z + 1
	d = base.F64_trunc(base.F64_div(base.F64_convert_i32_u(Y), float64(10)))
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto c
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto c
	}
	A = base.I32_trunc_sat_f64_s(d)
q:
	if Z < z {
		goto r
	}
	B = Z
s:
	if 9 < A {
		Y = A
		z = B
		goto p
	}
	x = base.F64_convert_i32_s(B)
o:
	S = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_lt(S, x) != 0 {
		goto t
	}
	y = S
u:
	aS = *(*float64)(unsafe.Add(a, uint32(l0)))
	ac = base.I32_trunc_sat_f64_u(aS)
	aT = 0
	ad = *(*int32)(unsafe.Add(a, _consts[1]))
	C = ad + ac
	aU = *(*int32)(unsafe.Add(a, uint32(C)))
	e = base.F64_add(base.F64_convert_i32_u(ac), base.F64_convert_i32_s(aU))
	if base.F64_gt(e, float64(-2.147483649e+09)) == aT {
		goto d
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto d
	}
	p = base.I32_trunc_sat_f64_s(e)
v:
	f = base.F64_add(y, base.F64_convert_i32_s(p))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto e
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto e
	}
	D = base.I32_trunc_sat_f64_s(f)
w:
	if D <= p {
		goto x
	}
	q = o
	E = D
y:
	b = base.F64_convert_i32_s(q)
	if q < 1 {
		goto z
	}
	aV = base.I32_rem_u_s(q, int32(10))
	V = base.F64_convert_i32_u(aV)
A:
	g = base.F64_add(V, float64(48))
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto f
	}
	aw = base.I32_trunc_sat_f64_s(g)
B:
	*(*uint8)(unsafe.Add(a, uint32(ad+3+E))) = uint8(aw)
	h = base.F64_trunc(base.F64_div(b, float64(10)))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto g
	}
	az = base.I32_trunc_sat_f64_s(h)
C:
	aA = E + -1
	if p < aA {
		q = az
		E = aA
		goto y
	}
x:
	aW = *(*int32)(unsafe.Add(a, uint32(C)))
	n = base.F64_add(y, base.F64_convert_i32_s(aW))
	if base.F64_gt(n, float64(-1)) == 0 {
		goto h
	}
	if base.F64_lt(n, float64(4.294967296e+09)) == 0 {
		goto h
	}
	aC = base.I32_trunc_sat_f64_u(n)
D:
	*(*int32)(unsafe.Add(a, uint32(C))) = aC
	return 1
b:
	if base.F64_lt(c, float64(0)) != 0 {
		goto E
	}
	W = 2147483647
F:
	if base.F64_ne(c, c) != 0 {
		goto G
	}
	X = W
H:
	o = X
	goto n
E:
	W = -2147483648
	goto F
G:
	X = 0
	goto H
c:
	if base.F64_lt(d, float64(0)) != 0 {
		goto I
	}
	aa = 2147483647
J:
	if base.F64_ne(d, d) != 0 {
		goto K
	}
	ab = aa
L:
	A = ab
	goto q
I:
	aa = -2147483648
	goto J
K:
	ab = 0
	goto L
r:
	B = 2147483647
	goto s
t:
	y = x
	goto u
d:
	if base.F64_lt(e, float64(0)) != 0 {
		goto M
	}
	ae = 2147483647
N:
	if base.F64_ne(e, e) != 0 {
		goto O
	}
	af = ae
P:
	p = af
	goto v
M:
	ae = -2147483648
	goto N
O:
	af = 0
	goto P
e:
	if base.F64_lt(f, float64(0)) != 0 {
		goto Q
	}
	ag = 2147483647
R:
	if base.F64_ne(f, f) != 0 {
		goto S
	}
	ah = ag
T:
	D = ah
	goto w
Q:
	ag = -2147483648
	goto R
S:
	ah = 0
	goto T
z:
	l = float64(10)
	k = base.I64_reinterpret_f64(l)
	I = k << 1
	if I == 0 {
		goto i
	}
	if base.F64_ne(l, l) != 0 {
		goto i
	}
	i = base.I64_reinterpret_f64(b)
	ai = 2047
	r = base.I32_wrap_i64(int64(uint64(i)>>52)) & ai
	if r != ai {
		goto U
	}
i:
	T = base.F64_mul(b, l)
	j = base.F64_div(T, T)
a:
	V = j
	goto A
U:
	aD = i << 1
	if uint64(I) < uint64(aD) {
		goto V
	}
	if aD == I {
		goto W
	}
	U = b
X:
	j = U
	goto a
V:
	F = base.I32_wrap_i64(int64(uint64(k)>>52)) & 2047
	if r != 0 {
		goto Y
	}
	aj = 0
	aE = i << 12
	if aE < 0 {
		s = aj
		goto Z
	}
	aF = aE
	ak = aj
aa:
	al = ak + -1
	aG = aF << 1
	if -1 < aG {
		aF = aG
		ak = al
		goto aa
	}
	s = al
Z:
	aH = i << (uint(base.I64_extend_i32_u(1-s)) % 64)
	if F != 0 {
		aJ = aH
		am = s
		goto j
	}
	aK = aH
	an = s
ab:
	aL = k << 12
	if 0 <= aL {
		goto ac
	}
	G = 0
ad:
	J = k << (uint(base.I64_extend_i32_u(1-G)) % 64)
	K = aK
	t = an
	u = G
ae:
	if t <= u {
		O = K
		H = t
		goto k
	}
	L = K
	aq = t
af:
	N = L - J
	if N <= -1 {
		aO = L
		goto l
	}
	if N != 0 {
		aO = N
		goto l
	}
	j = base.F64_mul(b, float64(0))
	goto a
W:
	U = base.F64_mul(b, float64(0))
	goto X
j:
	J = k&4503599627370495 | 4503599627370496
	K = aJ
	t = am
	u = F
	goto ae
Y:
	aI = i&4503599627370495 | 4503599627370496
	if F == 0 {
		aK = aI
		an = r
		goto ab
	}
	aJ = aI
	am = r
	goto j
ac:
	aM = aL
	ao = 0
ag:
	ap = ao + -1
	aN = aM << 1
	if -1 < aN {
		aM = aN
		ao = ap
		goto ag
	}
	G = ap
	goto ad
k:
	P = O - J
	if P <= -1 {
		w = O
		goto m
	}
	if P != 0 {
		w = P
		goto m
	}
	j = base.F64_mul(b, float64(0))
	goto a
ah:
	O = aP
	H = u
	goto k
l:
	aP = aO << 1
	ar = aq + -1
	if u < ar {
		L = aP
		aq = ar
		goto af
	}
	goto ah
m:
	if 4503599627370495 < uint64(w) {
		R = w
		v = H
		goto ai
	}
	Q = w
	as = H
aj:
	at = as + -1
	aQ = Q << 1
	if uint64(Q) < 2251799813685248 {
		Q = aQ
		as = at
		goto aj
	}
	R = aQ
	v = at
ai:
	if v <= 0 {
		goto ak
	}
	aR = R + -4503599627370496 | base.I64_extend_i32_u(v)<<52
al:
	j = base.F64_reinterpret_i64(aR | i&int64(-9223372036854775807-1))
	goto a
ak:
	aR = int64(uint64(R) >> (uint(base.I64_extend_i32_u(1-v)) % 64))
	goto al
f:
	if base.F64_lt(g, float64(0)) != 0 {
		goto am
	}
	au = 2147483647
an:
	if base.F64_ne(g, g) != 0 {
		goto ao
	}
	av = au
ap:
	aw = av
	goto B
am:
	au = -2147483648
	goto an
ao:
	av = 0
	goto ap
g:
	if base.F64_lt(h, float64(0)) != 0 {
		goto aq
	}
	ax = 2147483647
ar:
	if base.F64_ne(h, h) != 0 {
		goto as
	}
	ay = ax
at:
	az = ay
	goto C
aq:
	ax = -2147483648
	goto ar
as:
	ay = 0
	goto at
h:
	if base.F64_gt(n, float64(0)) != 0 {
		goto au
	}
	aB = 0
av:
	aC = aB
	goto D
au:
	aB = -1
	goto av
}
func Fn1710(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, w, S, T, U, V, n, d, e, x, y, W, z, A, o int32
	var g, X, Y, Z, aa, f, B, C, p, q, h, i, j, ab, D, ac int32
	var E, ad, ae, r, s, F, t, u, G, af, H, ag, I, k, J, l int32
	var v, ah, ai, aj, K, ak, al, L int32
	var am, an, ao float64
	var ap, aq, ar, as, at, au, av, aw, ax, c, N, O, P, ay, Q, az int64
	var aA, aB, aC, aD, aE, aF, aG, aH int64
	R = m.G0
	b = R - 128
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto e
	}
d:
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ap&4294967167 != 67 {
		goto j
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
k:
	au = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = av
	V = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != 195 {
		goto e
	}
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(an)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	W = Fn3716(m, y, 67)
	a = m.M
	f = W
f:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto g
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	h = d + p
	i = 4
	j = d + q
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j+i))))
	*(*uint16)(unsafe.Add(a, uint32(h+i))) = uint16(ab)
	D = 6
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(j+5))))
	*(*uint16)(unsafe.Add(a, uint32(h+D))) = uint16(ac)
	E = 8
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	*(*uint16)(unsafe.Add(a, uint32(h+E))) = uint16(ad)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(j+7))))
	*(*uint16)(unsafe.Add(a, uint32(h+10))) = uint16(ae)
	r = C + i
	if e&-4 != r {
		C = r
		p = p + E
		q = q + i
		goto n
	}
	if B == 0 {
		goto g
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(af)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	ag = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	k = I + base.I32_trunc_sat_f64_u(ao)
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	if J < 1 {
		goto p
	}
	l = ag
	v = I
q:
	ah = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(ah) <= uint32(l) {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if uint32(ai) <= uint32(l) {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = *(*int64)(unsafe.Add(a, uint32(v+aj)))
	if c == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(c) {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
c:
	O = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	ay = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ay
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	if Q&4294967167 == 67 {
		goto s
	}
	az = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	Fn1516(m, b+96, b+48)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
s:
	aB = *(*int64)(unsafe.Add(a, uint32(b)+120))
	if aB&4294967167 == 67 {
		goto t
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	Fn1516(m, b+112, b+32)
	a = m.M
	al = m.ExcPending
	if al != 0 {
		goto a
	}
t:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	Fn1719(m, l0, b+16, b)
	a = m.M
	L = l + 1
	if J != L {
		l = L
		v = v + 8
		goto q
	}
p:
	m.G0 = b + 128
	return
i:
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(am) != 0 {
		goto d
	}
	Fn3714(m, 42, 50384)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3714(m, 42, 50384)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
j:
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn1516(m, b+112, b+64)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[77]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[13]))))
	o = z * 12
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	X = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if !(uint32(X) <= uint32(g)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = g + A
		Y = *(*int32)(unsafe.Add(a, _consts[16]))
		Z = 67
		*(*uint8)(unsafe.Add(a, uint32(Y+int32(uint32(g)>>4)))) = uint8(Z)
		f = g
		goto f
	}
	aa = Fn3716(m, A, 67)
	a = m.M
	f = aa
	goto f
b:
	N = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	goto c
r:
	if c&4398046511104 != 0 {
		K = b + 112
		*(*int64)(unsafe.Add(a, uint32(K)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(K))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto c
}
func Fn1712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, b, w, R, S, T, U, n, d, e, x, y, V, z, A, o int32
	var i, W, X, Y, Z, f, B, C, p, q, j, k, l, aa, D, ab int32
	var E, ac, ad, r, s, F, t, u, G, ae, H, af, ag, v, ah, I int32
	var ai, aj, J, K, g, ak int32
	var al, am, an, ao, ap, h, L, N, c, O float64
	var aq, ar, as, at, au, av, aw, P, ax, ay, az, aA, aB, aC, aD, aE int64
	var aF, aG int64
	Q = m.G0
	b = Q - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto d
	}
c:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aq&4294967167 != 67 {
		goto j
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
k:
	av = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aw
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U != 195 {
		goto d
	}
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(am)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	V = Fn3716(m, y, 67)
	a = m.M
	f = V
e:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto f
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	j = d + p
	k = 4
	l = d + q
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(aa)
	D = 6
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+D))) = uint16(ab)
	E = 8
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint16)(unsafe.Add(a, uint32(j+E))) = uint16(ac)
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ad)
	r = C + k
	if e&-4 != r {
		C = r
		p = p + E
		q = q + k
		goto n
	}
	if B == 0 {
		goto f
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ae)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
d:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if af != 0 {
		goto p
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(l3))) = P
p:
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	Fn1583(m, b+80, b+48)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aA
	v = 0
	ah = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(ah+base.I32_trunc_sat_f64_u(an))))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ai != 1 {
		goto q
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = ao
r:
	L = float64(0)
	if base.F64_gt(h, L)|base.F64_lt(h, L) != 1 {
		g = v
		goto b
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = h
		goto s
	}
	N = base.F64_trunc(h)
	if base.F64_eq(N, float64(0)) != 0 {
		g = v
		goto b
	}
	c = N
s:
	if base.F64_le(c, float64(0)) != 0 {
		g = v
		goto b
	}
	if base.F64_ge(c, base.F64_convert_i32_s(I)) != 0 {
		g = I
		goto b
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_s(c)
b:
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	ak = Fn1700(m, b+16, b, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if ak != -1 {
		goto t
	}
	O = float64(0)
u:
	*(*float64)(unsafe.Add(a, uint32(l0))) = O
	m.G0 = b + 96
	return
i:
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(al) != 0 {
		goto c
	}
	Fn3714(m, 42, 51888)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3714(m, 42, 51888)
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
j:
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = au
	Fn1516(m, b+80, b+64)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[77]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[13]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	W = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if !(uint32(W) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = i + A
		X = *(*int32)(unsafe.Add(a, _consts[16]))
		Y = 67
		*(*uint8)(unsafe.Add(a, uint32(X+int32(uint32(i)>>4)))) = uint8(Y)
		f = i
		goto e
	}
	Z = Fn3716(m, A, 67)
	a = m.M
	f = Z
	goto e
q:
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aC
	Fn1524(m, b+80, b+32)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = ap
	goto r
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto v
	}
	J = 2147483647
w:
	if base.F64_ne(c, c) != 0 {
		goto x
	}
	K = J
y:
	g = K
	goto b
v:
	J = -2147483648
	goto w
x:
	K = 0
	goto y
t:
	O = float64(1)
	goto u
}
func Fn1713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var O, b, w, P, Q, R, S, n, d, e, x, y, T, z, A, o int32
	var i, U, V, W, X, f, B, C, p, q, j, k, l, Y, D, Z int32
	var E, aa, ab, r, s, F, t, u, G, ac, H, ad, ae, v, af, I int32
	var ag, ah, J, K, g, ai int32
	var aj, ak, al, am, an, h, L, N, c float64
	var ao, ap, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD int64
	var aE, aF, aG, aH int64
	O = m.G0
	b = O - 96
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch w {
	case 0:
		goto h
	case 1, 2, 3, 4, 5, 6:
		goto c
	case 7:
		goto i
	default:
	}
	if w == 67 {
		goto d
	}
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao&4294967167 != 67 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aq
k:
	at = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l1))) = au
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S != 195 {
		goto d
	}
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = base.I32_trunc_sat_f64_u(ak)
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d+n)))
	x = e << 1
	y = x + 6
	if uint32(y) < 8193 {
		goto l
	}
	T = Fn3716(m, y, 67)
	a = m.M
	f = T
e:
	*(*int32)(unsafe.Add(a, uint32(d+f))) = e
	if e == 0 {
		goto f
	}
	B = e & 3
	if uint32(e) < 4 {
		s = 0
		goto m
	}
	C = 0
	p = f
	q = n
n:
	j = d + p
	k = 4
	l = d + q
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l+k))))
	*(*uint16)(unsafe.Add(a, uint32(j+k))) = uint16(Y)
	D = 6
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l+5))))
	*(*uint16)(unsafe.Add(a, uint32(j+D))) = uint16(Z)
	E = 8
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l+D))))
	*(*uint16)(unsafe.Add(a, uint32(j+E))) = uint16(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l+7))))
	*(*uint16)(unsafe.Add(a, uint32(j+10))) = uint16(ab)
	r = C + k
	if e&-4 != r {
		C = r
		p = p + E
		q = q + k
		goto n
	}
	if B == 0 {
		goto f
	}
	s = r
m:
	F = 4
	t = s + n + d + F
	u = f + s<<1 + d + F
	G = B
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(ac)
	H = G + -1
	if H != 0 {
		t = t + 1
		u = u + 2
		G = H
		goto o
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(f)
d:
	ad = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ad != 0 {
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l3))) = 0
p:
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if av&4294967167 != 67 {
		goto q
	}
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ax
r:
	aA = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l2))) = aB
	v = 0
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	I = *(*int32)(unsafe.Add(a, uint32(af+base.I32_trunc_sat_f64_u(al))))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ag != 1 {
		goto s
	}
	am = *(*float64)(unsafe.Add(a, uint32(l3)))
	h = am
t:
	L = float64(0)
	if base.F64_gt(h, L)|base.F64_lt(h, L) != 1 {
		g = v
		goto a
	}
	if base.F64_eq(base.F64_abs(h), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		c = h
		goto u
	}
	N = base.F64_trunc(h)
	if base.F64_eq(N, float64(0)) != 0 {
		g = v
		goto a
	}
	c = N
u:
	if base.F64_le(c, float64(0)) != 0 {
		g = v
		goto a
	}
	if base.F64_ge(c, base.F64_convert_i32_s(I)) != 0 {
		g = I
		goto a
	}
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto g
	}
	g = base.I32_trunc_sat_f64_s(c)
a:
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aH
	ai = Fn1700(m, b+16, b, g)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(ai)
	m.G0 = b + 96
	return
i:
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(aj) != 0 {
		goto c
	}
	Fn3714(m, 42, 6264)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3714(m, 42, 6264)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
j:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = as
	Fn1516(m, b+80, b+64)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	goto k
l:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+13)>>3))+uint32(_consts[77]))))
	A = int32(*(*uint16)(unsafe.Add(a, uint32(z<<1)+uint32(_consts[13]))))
	o = z * 12
	i = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	U = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[15])))
	if !(uint32(U) <= uint32(i)) {
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14]))) = i + A
		V = *(*int32)(unsafe.Add(a, _consts[16]))
		W = 67
		*(*uint8)(unsafe.Add(a, uint32(V+int32(uint32(i)>>4)))) = uint8(W)
		f = i
		goto e
	}
	X = Fn3716(m, A, 67)
	a = m.M
	f = X
	goto e
q:
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	Fn1516(m, b+80, b+48)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto b
	}
	goto r
s:
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	Fn1524(m, b+80, b+32)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto b
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+80))
	h = an
	goto t
g:
	if base.F64_lt(c, float64(0)) != 0 {
		goto v
	}
	J = 2147483647
w:
	if base.F64_ne(c, c) != 0 {
		goto x
	}
	K = J
y:
	g = K
	goto a
v:
	J = -2147483648
	goto w
x:
	K = 0
	goto y
}
func Fn1751(m *base.Module, l0 int32) {
	a := m.M
	var O, i, j, w, P, e, c, x, t, n, b, q, Q, R, o, y int32
	var k, S, T, z, U, V, A, W, X, B, p, C, f, g, l, D int32
	var r, u, Y, E, Z int32
	var aa, ab, F, d, G, s, H, h, I, v, J float64
	var K, L, N int64
	_ = Z
	O = m.G0
	i = O - 32
	m.G0 = i
	j = *(*int32)(unsafe.Add(a, _consts[97]))
	if 1 <= j {
		goto c
	}
	J = float64(0)
	E = 0
d:
	*(*int64)(unsafe.Add(a, _consts[98])) = 2
	Z = 0
	*(*float64)(unsafe.Add(a, _consts[99])) = J
	*(*int32)(unsafe.Add(a, _consts[100])) = E
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	m.G0 = i + 32
	return
c:
	w = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	aa = *(*float64)(unsafe.Add(a, _consts[101]))
	e = P + base.I32_trunc_sat_f64_u(aa)
	ab = *(*float64)(unsafe.Add(a, _consts[102]))
	F = float64(0)
	d = F
	c = w
	x = w
	G = F
e:
	t = x
	s = G
f:
	n = t << 1
	b = t + 3
g:
	q = base.F64_eq(ab, float64(0))
	if q != 0 {
		goto h
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+4))))
	o = Q
i:
	if o != 92 {
		goto j
	}
	y = b + 2
	if b+-1 < j {
		n = n + 4
		b = y
		goto g
	}
	v = d
	r = c
	u = y
b:
	if r < 32767 {
		J = v
		E = r
		goto d
	}
	K = 195
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = K
	L = 4673150917443321856
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = L
	*(*int64)(unsafe.Add(a, uint32(i))) = L
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = K
	Fn1728(m, u, i)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto k
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if base.F64_eq(s, float64(0)) != 0 {
		goto l
	}
	if o == 93 {
		goto m
	}
	H = s
n:
	I = H
o:
	D = b + -2
	if D < j {
		t = D
		s = I
		goto f
	}
	v = d
	r = c
	u = b
	goto b
h:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+1))))
	o = R
	goto i
l:
	if o == 91 {
		I = float64(1)
		goto o
	}
	if o != 40 {
		goto p
	}
	k = b + -2
	if j <= k {
		goto q
	}
	if q != 0 {
		goto r
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+6))))
	z = S
s:
	if z == 63 {
		goto t
	}
q:
	h = d
	f = c + 1
	g = k
	l = b
a:
	if g < j {
		d = h
		c = f
		x = g
		G = s
		goto e
	}
	v = h
	r = f
	u = l
	goto b
m:
	H = float64(0)
	goto n
p:
	h = d
	f = c
	g = b + -2
	l = b
	goto a
t:
	if j <= b+-1 {
		h = d
		f = c
		g = k
		l = b
		goto a
	}
	if q != 0 {
		goto u
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+8))))
	A = U
v:
	if A != 60 {
		h = d
		f = c
		g = k
		l = b
		goto a
	}
	if j <= b {
		C = b
		goto w
	}
	if q != 0 {
		goto x
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(e+n+10))))
	B = W
y:
	p = B & 65535
	if p == 33 {
		h = d
		f = c
		g = k
		l = p
		goto a
	}
	if p == 61 {
		h = d
		f = c
		g = k
		l = p
		goto a
	}
	C = p
w:
	h = float64(1)
	f = c + 1
	g = k
	l = C
	goto a
r:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+2))))
	z = T
	goto s
u:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+3))))
	A = V
	goto v
x:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(e+b+4))))
	B = X
	goto y
k:
	return
}
func Fn1814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, e, l, C, n, D, E, F, o, G, p, q, H, I, f int64
	var r, s, J, K, L, N int64
	var O, b, d, t, u, i, g, P, Q, R, S, c, T, v, U, w int32
	var V, h, W, x, X, Y, y, Z, aa, ab, z, A, ac, B, ad, ae int32
	var af, ag, ah float64
	j = 0
	O = m.G0
	b = O - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[13]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if uint32(P) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = g + u
	Q = *(*int32)(unsafe.Add(a, _consts[16]))
	R = 37
	*(*uint8)(unsafe.Add(a, uint32(Q+int32(uint32(g)>>4)))) = uint8(R)
	c = g
c:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(T+c))) = l1
	v = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	w = U + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(V+c)+4)) = 1
	h = d + c
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = af
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn3743(m, c)
	a = m.M
d:
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	x = d + W
	ag = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	C = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = C
	Fn2485(m, b+304, b+160, b+144)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	y = d + Y
	ah = *(*float64)(unsafe.Add(a, uint32(y)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	n = int64(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	Fn1815(m, b+272, b+128, b+112)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = 4506554564870144
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[105]))
	z = 6
	A = Fn3694(m, aa, z)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A + ac
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + z
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(A)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Fn3791(m, 1049248, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[104]))) = 1
	p = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn1769(m, b+224, b+80, b+64)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697257297565450240
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	J = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn3659(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	m.G0 = b + 320
	return
b:
	S = Fn3716(m, u, 37)
	a = m.M
	c = S
	goto c
a:
	return
}
func Fn1817(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, e, l, B, n, C, D, E, o, F, p, q, G, H, f int64
	var r, s, I, J, K, L int64
	var N, b, d, t, u, i, g, O, P, Q, R, c, S, v, T, w int32
	var U, h, V, x, W, X, y, Y, Z, aa, z, ab, A, ac, ad int32
	var ae, af, ag float64
	j = 0
	N = m.G0
	b = N - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	t = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[13]))))
	i = t * 12
	g = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	O = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[15])))
	if uint32(O) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14]))) = g + u
	P = *(*int32)(unsafe.Add(a, _consts[16]))
	Q = 37
	*(*uint8)(unsafe.Add(a, uint32(P+int32(uint32(g)>>4)))) = uint8(Q)
	c = g
c:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(S+c))) = l1
	v = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	w = T + c + v
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+16)) = uint8(v)
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(U+c)+4)) = 1
	h = d + c
	ae = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ae
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn3743(m, c)
	a = m.M
d:
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	x = d + V
	af = *(*float64)(unsafe.Add(a, uint32(x)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = af
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	l = int64(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	B = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	Fn2485(m, b+304, b+160, b+144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	y = d + X
	ag = *(*float64)(unsafe.Add(a, uint32(y)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ag
	n = int64(*(*uint8)(unsafe.Add(a, uint32(y)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	C = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn1815(m, b+272, b+128, b+112)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[106]))) = 2
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = 4506692003823616
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[105]))
	z = Fn3694(m, Z, 6)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, _consts[1]))
	A = z + ab
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(A))) = aa + 8
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(z)
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	Fn3791(m, 1049280, 0, b+96)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[107]))) = 1
	p = 4676708937070804992
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	G = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	Fn1769(m, b+224, b+80, b+64)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	r = 4697257435004403712
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	I = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = L
	Fn3659(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	m.G0 = b + 320
	return
b:
	R = Fn3716(m, u, 37)
	a = m.M
	c = R
	goto c
a:
	return
}
func Fn1819(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[108]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[13]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[108])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4677951385210191872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1821(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1821(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1822(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn1796(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4635329916471083008
	J = *(*int32)(unsafe.Add(a, _consts[110]))
	if J != 0 {
		goto g
	}
	K = Fn1818(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4679800214012297216
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1821(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[108]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn3716(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1844(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[111]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[13]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[111])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4677962380326469632
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1821(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1821(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1822(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn1796(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4635329916471083008
	J = *(*int32)(unsafe.Add(a, _consts[112]))
	if J != 0 {
		goto g
	}
	K = Fn1843(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4679806811082063872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1821(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[111]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn3716(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1846(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[113]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[13]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[113])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4677956882768330752
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1821(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1821(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1822(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn1796(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4635329916471083008
	J = *(*int32)(unsafe.Add(a, _consts[114]))
	if J != 0 {
		goto g
	}
	K = Fn1845(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4679807360837877760
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1821(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[113]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn3716(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1855(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[115]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[13]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[115])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4677960181303214080
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1821(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1821(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1822(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn1796(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4635329916471083008
	J = *(*int32)(unsafe.Add(a, _consts[116]))
	if J != 0 {
		goto g
	}
	K = Fn1854(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4679810109616947200
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1821(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[115]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn3716(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1857(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[117]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[13]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[117])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4677954683745075200
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1821(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1821(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1822(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn1796(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4635329916471083008
	J = *(*int32)(unsafe.Add(a, _consts[118]))
	if J != 0 {
		goto g
	}
	K = Fn1856(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4679810659372761088
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1821(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[117]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn3716(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1859(m *base.Module) int32 {
	a := m.M
	var z, b, i, A, j, k, l, g, d, B, C, D, c, h, n, o int32
	var p, E, F, G, H, I, J, K, L, N, O, q int32
	var r, s, t, e, P, u, f, v, Q, R, w, S, T, U, x, y int64
	var V, W, X, Y int64
	_ = K
	z = m.G0
	b = z - 320
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, _consts[119]))
	if i != 0 {
		q = i
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	j = 7
	k = int32(*(*uint8)(unsafe.Add(a, _consts[109])))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[13]))))
	g = k * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14])))
	B = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[15])))
	if uint32(B) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[14]))) = d + l
	C = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(C+int32(uint32(d)>>4)))) = uint8(j)
	c = d
d:
	h = A + c
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(h))) = 281474976972800
	n = c + 16
	o = 2147483647
	if uint32(n) < uint32(o) {
		goto e
	}
	p = o
f:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = p
	*(*int32)(unsafe.Add(a, _consts[119])) = c
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(c)
	r = 4645181540655955968
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = r
	s = 4678704550675218432
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = s
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = t
	e = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = e
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	Fn1821(m, b+256, b+160, b+144, b+128, 10)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	u = 4645603753121021952
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1821(m, b+256, b+112, b+96, b+80, 10)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = Fn1822(m)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	w = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = w
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	Fn1796(m, b+256, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 195
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 4635329916471083008
	J = *(*int32)(unsafe.Add(a, _consts[120]))
	if J != 0 {
		goto g
	}
	K = Fn1858(m)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
g:
	x = 6
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4679811209128574976
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	Fn1821(m, b+256, b+32, b+16, b, 10)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, _consts[119]))
	q = O
b:
	m.G0 = b + 320
	return q
c:
	D = Fn3716(m, l, j)
	a = m.M
	c = D
	goto d
e:
	p = n
	goto f
a:
	return 0
}
func Fn1877(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	u = Fn3819(m, b+48, b+32)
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
	v = Fn3819(m, b+16, b)
	a = m.M
	if v != 1 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		Fn3813(m, l0, z, base.I32_trunc_sat_f64_s(d))
		a = m.M
		m.G0 = b + 128
		return
	}
h:
	Fn3714(m, 45, 648)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3714(m, 42, 584)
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
	Fn1524(m, b+112, b+64)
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
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, k, l, f, n, h, s, t, u, o, v, w, x, y int32
	var z int32
	var g, i, A, B, d float64
	var j, e, C, D, E, F, G, H, I, J, K, L, N, O, P, Q int64
	var R, S, T, c, p int64
	q = m.G0
	b = q - 144
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if r != 1 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k + -67 {
	case 0:
		goto d
	case 1, 2, 3, 4:
		goto i
	case 5:
		goto j
	default:
	}
	if k == 195 {
		goto d
	}
i:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	Fn1769(m, b+128, b+16, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	T = *(*int64)(unsafe.Add(a, uint32(b)+136))
	B = *(*float64)(unsafe.Add(a, uint32(b)+128))
	d = B
	c = T
b:
	if c == 0 {
		goto k
	}
	if c != 7 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(d) != 0 {
		goto e
	}
k:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
l:
	m.G0 = b + 144
	return
d:
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn1689(m, b+128, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto c
h:
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = O
	Fn1769(m, b+128, b+112, b+96)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto c
j:
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(g, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(g, float64(4.294967296e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_u(g)
m:
	if 2147483646 < uint32(f) {
		goto g
	}
	if base.F64_ne(g, base.F64_convert_i32_u(f)) != 0 {
		goto g
	}
	i = float64(0)
	j = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = n + base.I32_trunc_sat_f64_u(A)
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(s) <= uint32(f) {
		d = i
		c = j
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(t) <= uint32(f) {
		d = i
		c = j
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(h)+4))
	e = *(*int64)(unsafe.Add(a, uint32(n+u+f<<3)))
	if e == 0 {
		d = i
		c = j
		goto b
	}
	if 18444492273895866367 < uint64(e) {
		goto n
	}
	d = base.F64_reinterpret_i64(e)
	c = 1
	goto b
f:
	if base.F64_gt(g, float64(0)) != 0 {
		goto o
	}
	l = 0
p:
	f = l
	goto m
o:
	l = -1
	goto p
g:
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	Fn1769(m, b+128, b+48, b+32)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto c
n:
	if e&4398046511104 != 0 {
		o = b + 128
		*(*int64)(unsafe.Add(a, uint32(o)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(o))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto c
	}
	d = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	c = int64(uint64(e)>>43) & 255
	goto b
a:
	return
q:
	Fn3714(m, 42, 26424)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.I32_wrap_i64(c) != 6 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	goto l
}
func Fn1925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, e, t, u, v, w, x, y, k, l, z, A, n, o, B int64
	var C, D int64
	var E, b, h, F, G, H, I, J, K int32
	var L, p, N, O, c, i, q, r, d, s, j float64
	f = 0
	E = m.G0
	b = E - 192
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if g == f {
		goto c
	}
	if g != 7 {
		goto e
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(L) == 0 {
		goto c
	}
e:
	h = base.I32_wrap_i64(g)
	if uint32(h+-1) < 2 {
		goto d
	}
	if h == 195 {
		goto d
	}
	if h != 67 {
		goto f
	}
d:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn1919(m, b+112, b+96, b+80, b+64)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
g:
	k = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = l
	Fn1770(m, b+176, b+48)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+176))
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if H != 1 {
		goto h
	}
	N = *(*float64)(unsafe.Add(a, uint32(l2)))
	c = N
i:
	i = float64(0)
	if base.F64_gt(c, i)|base.F64_lt(c, i) != 1 {
		d = i
		goto b
	}
	if base.F64_ne(base.F64_abs(c), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	d = c
b:
	if base.F64_lt(d, float64(0)) != 0 {
		goto k
	}
	s = math.Float64frombits(uint64(0x8000000000000000))
l:
	j = base.F64_add(d, s)
	if base.F64_lt(j, float64(0)) != 0 {
		goto m
	}
	if base.F64_ge(j, p) == 0 {
		goto n
	}
m:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
o:
	m.G0 = b + 192
	return
c:
	Fn3714(m, 42, 4816)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = y
	goto g
a:
	return
h:
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	Fn1524(m, b+176, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+176))
	c = O
	goto i
j:
	q = float64(0)
	r = base.F64_trunc(c)
	if base.F64_eq(r, q) != 0 {
		d = q
		goto b
	}
	d = r
	goto b
n:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = j
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	B = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	D = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	Fn1772(m, l0, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
k:
	s = p
	goto l
}
func Fn1928(m *base.Module, l0 int32) {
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
	ar = *(*int32)(unsafe.Add(a, _consts[121]))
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
	au = *(*int32)(unsafe.Add(a, _consts[76]))
	if au != 0 {
		goto i
	}
	Fn3718(m)
	a = m.M
	goto d
a:
	aZ = 0
	*(*int32)(unsafe.Add(a, _consts[122])) = n
	if j == aZ {
		goto j
	}
	base.MemoryFill(m, b+n, int32(0), j)
j:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[123])) = i
	a1 = *(*int32)(unsafe.Add(a, _consts[121]))
	O = *(*int32)(unsafe.Add(a, uint32(b+a1)))
	if O < 1 {
		goto k
	}
	B = 0
l:
	a2 = *(*int32)(unsafe.Add(a, _consts[121]))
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
	a5 = *(*int32)(unsafe.Add(a, _consts[122]))
	a6 = *(*int32)(unsafe.Add(a, _consts[123]))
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
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j)>>3))+uint32(_consts[77]))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[13]))))
	x = N * 12
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	aH = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	if uint32(aH) <= uint32(e) {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = e + q
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[16]))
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
	aE = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(c+16))) = aE
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	bc = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = int64(uint64(bc) >> 20)
	aF = *(*int32)(unsafe.Add(a, _consts[80]))
	aG = Fn3688(m, aF, 33562026, c)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 32
	goto r
t:
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = d + p
	az = *(*int32)(unsafe.Add(a, _consts[16]))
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
	a8 = *(*int64)(unsafe.Add(a, _consts[81]))
	a9 = *(*int64)(unsafe.Add(a, _consts[82]))
	W = a8 + a9
	E = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	ba = *(*int64)(unsafe.Add(a, _consts[84]))
	if ba < 51 {
		G = E
		goto u
	}
	bb = *(*int64)(unsafe.Add(a, _consts[85]))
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
	ab = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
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
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, W)
	a = m.M
F:
	if uint32(k) < 8193 {
		goto G
	}
	aw = Fn3738(m, k, 0)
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
	u = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[77]))))
	ax = Fn3736(m, u)
	a = m.M
	if ax == 0 {
		goto s
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(u<<1)+uint32(_consts[13]))))
	v = u * 12
	d = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	ay = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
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
	aM = *(*int32)(unsafe.Add(a, _consts[76]))
	if aM != 0 {
		goto H
	}
	Fn3718(m)
	a = m.M
	goto f
I:
	n = A
	goto a
J:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	bh = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bh) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	aY = Fn3688(m, aX, 33562026, f)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = f + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14]))) = g + r
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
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
	bd = *(*int64)(unsafe.Add(a, _consts[81]))
	be = *(*int64)(unsafe.Add(a, _consts[82]))
	af = bd + be
	H = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bf = *(*int64)(unsafe.Add(a, _consts[84]))
	if bf < 51 {
		J = H
		goto L
	}
	bg = *(*int64)(unsafe.Add(a, _consts[85]))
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
	ak = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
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
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, af)
	a = m.M
W:
	if uint32(l) < 8193 {
		goto X
	}
	aO = Fn3738(m, l, 0)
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
	y = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(l+7)>>3))+uint32(_consts[77]))))
	aP = Fn3736(m, y)
	a = m.M
	if aP == 0 {
		goto J
	}
	r = int32(*(*uint16)(unsafe.Add(a, uint32(y<<1)+uint32(_consts[13]))))
	z = y * 12
	g = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	aQ = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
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
func Fn1985(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, o, p, q, r, s, t, u, v, w, x, y, e, f, z int64
	var A, g, B, C, D, E, F, G, h, H, I int64
	var J, b, K, L, N, O, P, Q int32
	var i, j, k, l, c float64
	d = 0
	J = m.G0
	b = J - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	n = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if n&4294967167 != 67 {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = p
f:
	s = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if u&4294967167 != 67 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
h:
	e = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = e
	Fn1701(m, b+144, b+80, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(g+-1) {
		goto i
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+144))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) != 1 {
		goto c
	}
	c = float64(-1)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 208
	return
e:
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	Fn1516(m, b+160, b+112)
	a = m.M
	K = m.ExcPending
	if K == 0 {
		goto f
	}
b:
	return
g:
	x = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	Fn1516(m, b+160, b+96)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto h
c:
	D = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	Fn1701(m, b+128, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+136))
	if 1 < uint64(h+-1) {
		goto j
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+128))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) != 1 {
		goto d
	}
	c = float64(1)
	goto a
i:
	if g == 0 {
		goto c
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	O = Fn3700(m, b+48)
	a = m.M
	if O == 0 {
		goto c
	}
	c = float64(-1)
	goto a
d:
	c = float64(0)
	goto a
j:
	if h == 0 {
		goto d
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b))) = I
	Q = Fn3700(m, b)
	a = m.M
	if Q == 0 {
		goto d
	}
	c = float64(1)
	goto a
}
func Fn1996(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, g, x, y, c, i, z, A, d, j, B, C, k, D int32
	var E, F, G, e, l, H, I, f, n, J, K, o, L int32
	var p, N, O int64
	var q, r, P, Q, s, t, R, h, u float64
	_, _, _, _, _, _ = x, z, D, F, H, L
	v = m.G0
	b = v - 16
	m.G0 = b
	if 127 < l1 {
		goto h
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(p+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	r = float64(0)
	g = base.F64_gt(q, r) | base.F64_lt(q, r) ^ 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(base.B2i32(l1 == 36) | base.B2i32(l1 == 95) | base.B2i32(uint32(l1|32+-97) < 26) | base.B2i32(uint32(l1+-48) < 10)&g)
b:
	m.G0 = b + 16
	return
h:
	P = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_eq(P, float64(0)) != 0 {
		goto j
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[124]))
	c = *(*int32)(unsafe.Add(a, _consts[125]))
	i = Fn2179(m, 32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	if i < 1 {
		goto c
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*float64)(unsafe.Add(a, _consts[126]))
	d = A + (base.I32_trunc_sat_f64_u(Q) + c<<3)
	j = c
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if l1 < B {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if C < l1 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
c:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = y
	*(*int32)(unsafe.Add(a, _consts[125])) = c
	goto b
i:
	if base.B2i32(p == 0) != 0 {
		g = 1
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	w = Fn3700(m, b)
	a = m.M
	g = base.B2i32(w == 0)
	goto a
j:
	E = base.B2i32(l1&2147483646 == 8204)
	if E == 0 {
		goto l
	}
	if l1&2147483646 == 8204 {
		goto m
	}
	s = float64(0)
n:
	u = s
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = u
	goto b
d:
	k = j + 1
	if k < i+c {
		d = d + 8
		j = k
		goto k
	}
	goto c
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[124]))
	e = *(*int32)(unsafe.Add(a, _consts[125]))
	t = float64(0)
	l = Fn2179(m, 31)
	a = m.M
	if l < 1 {
		h = t
		goto e
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, _consts[126]))
	f = I + (base.I32_trunc_sat_f64_u(R) + e<<3)
	n = e
p:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	if l1 < J {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if K < l1 {
		goto f
	}
	h = float64(1)
e:
	L = 0
	*(*int32)(unsafe.Add(a, _consts[124])) = G
	*(*int32)(unsafe.Add(a, _consts[125])) = e
	u = h
	goto o
m:
	s = float64(1)
	goto n
g:
	h = t
	goto e
f:
	o = n + 1
	if o < l+e {
		f = f + 8
		n = o
		goto p
	}
	goto g
	goto g
}
func Fn2000(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn3803(m, b+208, b+16, b)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
d:
	m.G0 = b + 224
	return
b:
	Fn3714(m, 42, 65128)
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
	Fn3804(m, b+208, b+128)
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
	g = 4663679724281659392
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
	Fn1775(m, b+208, b+112, b+96)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	i = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn1775(m, b+160, b+80, b+64)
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
	Fn3818(m, l0, b+48, b+32)
	a = m.M
	goto d
a:
	return
}
func Fn2068(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, E, F, G int64
	var H, b, o, p, I, J, K, q, L, N, r, s, f, t, u, v int32
	var O, w, g, x, h, i, P, Q, y, z, A, R, c, j, B, C int32
	var D, S, T int32
	var U, V, d, W, e float64
	k = 0
	H = m.G0
	b = H - 48
	m.G0 = b
	l = 1
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	n = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	U = *(*float64)(unsafe.Add(a, uint32(l0)))
	E = *(*int64)(unsafe.Add(a, uint32(l0)))
	F = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	o = Fn3821(m, b+16, b)
	a = m.M
	if o != 2 {
		q = o
		goto d
	}
	if n == 2 {
		goto b
	}
	if n&4294967167 != 67 {
		goto b
	}
	p = base.I32_trunc_sat_f64_u(U)
	if p != 0 {
		goto h
	}
	d = float64(0)
e:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto f
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto f
	}
	f = base.I32_trunc_sat_f64_s(d)
i:
	if 1 <= f {
		goto j
	}
	D = 0
k:
	m.G0 = b + 48
	return D
b:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	V = *(*float64)(unsafe.Add(a, uint32(l0)))
	N = *(*int32)(unsafe.Add(a, uint32(L+base.I32_trunc_sat_f64_u(V))))
	d = base.F64_convert_i32_s(N)
	goto e
d:
	if q != 0 {
		d = float64(0)
		goto e
	}
	goto b
h:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	K = *(*int32)(unsafe.Add(a, uint32(J+p)))
	q = base.B2i32(K == I)
	goto d
f:
	if base.F64_lt(d, float64(0)) != 0 {
		goto l
	}
	r = 2147483647
m:
	if base.F64_ne(d, d) != 0 {
		goto n
	}
	s = r
o:
	f = s
	goto i
l:
	r = -2147483648
	goto m
n:
	s = 0
	goto o
p:
	Fn3714(m, 44, 26960)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn3714(m, 44, 26960)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+8)))
	W = *(*float64)(unsafe.Add(a, uint32(l0)))
	t = base.I32_trunc_sat_f64_u(W)
	u = 2147483647
	if uint32(t) < uint32(u) {
		goto r
	}
	v = u
s:
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	w = v + O + 4
	g = 0
	x = f
	h = w
	i = w
t:
	if G != 67 {
		goto u
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e = base.F64_convert_i32_u(P)
v:
	if base.F64_gt(e, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(e, float64(2.147483648e+09)) == 0 {
		goto g
	}
	A = base.I32_trunc_sat_f64_s(e)
w:
	switch A + -100 {
	case 0:
		goto x
	default:
	case 3:
		c = 1
		goto a
	case 5:
		goto y
	case 9:
		goto z
	case 15:
		goto A
	case 17:
		goto B
	case 18:
		goto C
	case 21:
		goto D
	}
	Fn3714(m, 44, 26960)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto c
	}
	base.Wasm_trap_unreachable()
	for {
	}
r:
	v = t
	goto s
E:
	C = 144
	if j&C == C {
		goto p
	}
	D = j
	goto k
u:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	e = base.F64_convert_i32_u(Q)
	goto v
g:
	if base.F64_lt(e, float64(0)) != 0 {
		goto F
	}
	y = 2147483647
G:
	if base.F64_ne(e, e) != 0 {
		goto H
	}
	z = y
I:
	A = z
	goto w
F:
	y = -2147483648
	goto G
H:
	z = 0
	goto I
a:
	if c&g != 0 {
		goto q
	}
	j = c | g
	B = x + -1
	if B != 0 {
		g = j
		x = B
		h = h + 2
		i = i + 1
		goto t
	}
	goto E
y:
	c = 2
	goto a
C:
	c = 128
	goto a
x:
	c = 64
	goto a
D:
	c = 32
	goto a
B:
	c = 16
	goto a
A:
	c = 8
	goto a
z:
	c = 4
	goto a
c:
	return 0
}
func Fn2085(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var av, b, K, aw, ax, ay, az, c, s, d, L, N, O, aA, e, h int32
	var aB, aC, aD, t, aE, P, u, j, aF, aG, Q, aH, aI, aJ, aK, R int32
	var S, v, k, aL, aM, aN, T, aO, f, i, aP, aQ, aR, w, aS, U int32
	var x, l, aT, aU, V, aV, aW, aX, aY, g, W, X, y, z, n, o int32
	var p, aZ, Y, a0, Z, a1, a2, A, B, aa, C, D, ab, a3, ac, a4 int32
	var a5, a6 float64
	var a7, a8, a9, ba, bb, bc, bd, be, bf, ad, E, bg, bh, ae, af, F int64
	var ag, G, ah, ai, q, aj, ak, al, bi, bj, bk, am, H, bl, bm, an int64
	var ao, I, ap, J, aq, ar, r, as, at, au, bn, bo, bp, bq, br int64
	_, _, _, _, _, _ = aC, aH, aK, aQ, aV, aY
	av = m.G0
	b = av - 64
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto l
	default:
	}
	if K == 67 {
		goto b
	}
d:
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a7&4294967167 != 67 {
		goto m
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a8
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a9
n:
	bc = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bc
	bd = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bd
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a6 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a6)
	d = *(*int32)(unsafe.Add(a, uint32(c+s)))
	L = d << 1
	N = L + 6
	if uint32(N) < 8193 {
		goto o
	}
	O = 67
	aA = m.G0
	e = aA - 32
	m.G0 = e
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	if aB != 0 {
		goto p
	}
	Fn3718(m)
	a = m.M
	goto e
b:
	bo = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bq
	br = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = br
	Fn1579(m, l0, b+16, b)
	a = m.M
	a4 = m.ExcPending
	if a4 != 0 {
		goto a
	}
	m.G0 = b + 64
	return
l:
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a5) != 0 {
		goto d
	}
	Fn3714(m, 42, 53984)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3714(m, 42, 53984)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
m:
	ba = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ba
	bb = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bb
	Fn1516(m, b+48, b+32)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto f
	}
	W = d & 3
	if uint32(d) < 4 {
		B = 0
		goto q
	}
	X = 0
	y = g
	z = s
r:
	n = c + y
	o = 4
	p = c + z
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(aZ)
	Y = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+Y))) = uint16(a0)
	Z = 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+Y))))
	*(*uint16)(unsafe.Add(a, uint32(n+Z))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(a2)
	A = X + o
	if d&-4 != A {
		X = A
		y = y + Z
		z = z + o
		goto r
	}
	if W == 0 {
		goto f
	}
	B = A
q:
	aa = 4
	C = B + s + c + aa
	D = g + B<<1 + c + aa
	ab = W
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a3)
	ac = ab + -1
	if ac != 0 {
		C = C + 1
		D = D + 2
		ab = ac
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
	goto b
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+13)>>3))+uint32(_consts[77]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[13]))))
	v = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	if uint32(aL) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = k + S
	aM = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = 67
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	g = k
	goto c
u:
	g = Q
	goto c
v:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bi = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bi) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	aK = Fn3688(m, aJ, 33562026, e)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = j + P
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(j)>>4)))) = uint8(O)
	Q = j
	goto g
p:
	aC = 0
	be = *(*int64)(unsafe.Add(a, _consts[81]))
	bf = *(*int64)(unsafe.Add(a, _consts[82]))
	ad = be + bf
	E = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bg = *(*int64)(unsafe.Add(a, _consts[84]))
	if bg < 51 {
		G = E
		goto x
	}
	bh = *(*int64)(unsafe.Add(a, _consts[85]))
	ae = bh << 1
	af = 134217728
	if ae < af {
		goto y
	}
	F = af
z:
	if E < F {
		goto A
	}
	ag = E
B:
	G = ag
x:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(ai) < uint64(ah) {
		goto C
	}
	q = 0
D:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto E
	}
	ak = aj
F:
	if uint64(q) < uint64(G) {
		goto G
	}
	al = G
H:
	if ad < al {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, ad)
	a = m.M
I:
	if uint32(h) < 8193 {
		goto J
	}
	aD = Fn3738(m, h, O)
	a = m.M
	Q = aD
	goto g
y:
	F = ae
	goto z
A:
	ag = F
	goto B
C:
	q = int64(uint64(ah-ai) >> 2)
	goto D
E:
	ak = q
	goto F
G:
	al = ak
	goto H
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[77]))))
	aE = Fn3736(m, t)
	a = m.M
	if aE == 0 {
		goto v
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[13]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if uint32(aF) <= uint32(j) {
		h = P
		goto e
	}
	goto w
t:
	T = 67
	aO = m.G0
	f = aO - 32
	m.G0 = f
	i = S
h:
	aP = *(*int32)(unsafe.Add(a, _consts[76]))
	if aP != 0 {
		goto K
	}
	Fn3718(m)
	a = m.M
	goto h
L:
	g = V
	goto c
M:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bn = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bn) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	aY = Fn3688(m, aX, 33562026, f)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto L
j:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = l + U
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(T)
	V = l
	goto i
K:
	aQ = 0
	bj = *(*int64)(unsafe.Add(a, _consts[81]))
	bk = *(*int64)(unsafe.Add(a, _consts[82]))
	am = bj + bk
	H = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bl = *(*int64)(unsafe.Add(a, _consts[84]))
	if bl < 51 {
		J = H
		goto N
	}
	bm = *(*int64)(unsafe.Add(a, _consts[85]))
	an = bm << 1
	ao = 134217728
	if an < ao {
		goto O
	}
	I = ao
P:
	if H < I {
		goto Q
	}
	ap = H
R:
	J = ap
N:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(ar) < uint64(aq) {
		goto S
	}
	r = 0
T:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto U
	}
	at = as
V:
	if uint64(r) < uint64(J) {
		goto W
	}
	au = J
X:
	if am < au {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, am)
	a = m.M
Y:
	if uint32(i) < 8193 {
		goto Z
	}
	aR = Fn3738(m, i, T)
	a = m.M
	V = aR
	goto i
O:
	I = an
	goto P
Q:
	ap = I
	goto R
S:
	r = int64(uint64(aq-ar) >> 2)
	goto T
U:
	at = r
	goto V
W:
	au = at
	goto X
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[77]))))
	aS = Fn3736(m, w)
	a = m.M
	if aS == 0 {
		goto M
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[13]))))
	x = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	if uint32(aT) <= uint32(l) {
		i = U
		goto h
	}
	goto j
	goto j
}
func Fn2086(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, K, aw, ax, ay, az, c, s, d, L, N, O, aA, e, h int32
	var aB, aC, aD, t, aE, P, u, j, aF, aG, Q, aH, aI, aJ, aK, R int32
	var S, v, k, aL, aM, aN, T, aO, f, i, aP, aQ, aR, w, aS, U int32
	var x, l, aT, aU, V, aV, aW, aX, aY, g, W, X, y, z, n, o int32
	var p, aZ, Y, a0, Z, a1, a2, A, B, aa, C, D, ab, a3, ac int32
	var a4, a5 float64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, ad, E, bf, bg, ae, af, F int64
	var ag, G, ah, ai, q, aj, ak, al, bh, bi, bj, am, H, bk, bl, an int64
	var ao, I, ap, J, aq, ar, r, as, at, au, bm, bn, bo int64
	_, _, _, _, _, _ = aC, aH, aK, aQ, aV, aY
	av = m.G0
	b = av - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto l
	default:
	}
	if K == 67 {
		goto a
	}
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6&4294967167 != 67 {
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
n:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bc
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a5)
	d = *(*int32)(unsafe.Add(a, uint32(c+s)))
	L = d << 1
	N = L + 6
	if uint32(N) < 8193 {
		goto o
	}
	O = 67
	aA = m.G0
	e = aA - 32
	m.G0 = e
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	if aB != 0 {
		goto p
	}
	Fn3718(m)
	a = m.M
	goto e
a:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn1697(m, l0, b, 0)
	a = m.M
	m.G0 = b + 48
	return
l:
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto d
	}
	Fn3714(m, 42, 19824)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3714(m, 42, 19824)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn1516(m, b+32, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto f
	}
	W = d & 3
	if uint32(d) < 4 {
		B = 0
		goto q
	}
	X = 0
	y = g
	z = s
r:
	n = c + y
	o = 4
	p = c + z
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(aZ)
	Y = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+Y))) = uint16(a0)
	Z = 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+Y))))
	*(*uint16)(unsafe.Add(a, uint32(n+Z))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(a2)
	A = X + o
	if d&-4 != A {
		X = A
		y = y + Z
		z = z + o
		goto r
	}
	if W == 0 {
		goto f
	}
	B = A
q:
	aa = 4
	C = B + s + c + aa
	D = g + B<<1 + c + aa
	ab = W
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a3)
	ac = ab + -1
	if ac != 0 {
		C = C + 1
		D = D + 2
		ab = ac
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
	goto a
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+13)>>3))+uint32(_consts[77]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[13]))))
	v = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	if uint32(aL) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = k + S
	aM = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = 67
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	g = k
	goto c
u:
	g = Q
	goto c
v:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bh = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bh) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	aK = Fn3688(m, aJ, 33562026, e)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = j + P
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(j)>>4)))) = uint8(O)
	Q = j
	goto g
p:
	aC = 0
	bd = *(*int64)(unsafe.Add(a, _consts[81]))
	be = *(*int64)(unsafe.Add(a, _consts[82]))
	ad = bd + be
	E = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bf = *(*int64)(unsafe.Add(a, _consts[84]))
	if bf < 51 {
		G = E
		goto x
	}
	bg = *(*int64)(unsafe.Add(a, _consts[85]))
	ae = bg << 1
	af = 134217728
	if ae < af {
		goto y
	}
	F = af
z:
	if E < F {
		goto A
	}
	ag = E
B:
	G = ag
x:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(ai) < uint64(ah) {
		goto C
	}
	q = 0
D:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto E
	}
	ak = aj
F:
	if uint64(q) < uint64(G) {
		goto G
	}
	al = G
H:
	if ad < al {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, ad)
	a = m.M
I:
	if uint32(h) < 8193 {
		goto J
	}
	aD = Fn3738(m, h, O)
	a = m.M
	Q = aD
	goto g
y:
	F = ae
	goto z
A:
	ag = F
	goto B
C:
	q = int64(uint64(ah-ai) >> 2)
	goto D
E:
	ak = q
	goto F
G:
	al = ak
	goto H
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[77]))))
	aE = Fn3736(m, t)
	a = m.M
	if aE == 0 {
		goto v
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[13]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if uint32(aF) <= uint32(j) {
		h = P
		goto e
	}
	goto w
t:
	T = 67
	aO = m.G0
	f = aO - 32
	m.G0 = f
	i = S
h:
	aP = *(*int32)(unsafe.Add(a, _consts[76]))
	if aP != 0 {
		goto K
	}
	Fn3718(m)
	a = m.M
	goto h
L:
	g = V
	goto c
M:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bm = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bm) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	aY = Fn3688(m, aX, 33562026, f)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto L
j:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = l + U
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(T)
	V = l
	goto i
K:
	aQ = 0
	bi = *(*int64)(unsafe.Add(a, _consts[81]))
	bj = *(*int64)(unsafe.Add(a, _consts[82]))
	am = bi + bj
	H = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bk = *(*int64)(unsafe.Add(a, _consts[84]))
	if bk < 51 {
		J = H
		goto N
	}
	bl = *(*int64)(unsafe.Add(a, _consts[85]))
	an = bl << 1
	ao = 134217728
	if an < ao {
		goto O
	}
	I = ao
P:
	if H < I {
		goto Q
	}
	ap = H
R:
	J = ap
N:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(ar) < uint64(aq) {
		goto S
	}
	r = 0
T:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto U
	}
	at = as
V:
	if uint64(r) < uint64(J) {
		goto W
	}
	au = J
X:
	if am < au {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, am)
	a = m.M
Y:
	if uint32(i) < 8193 {
		goto Z
	}
	aR = Fn3738(m, i, T)
	a = m.M
	V = aR
	goto i
O:
	I = an
	goto P
Q:
	ap = I
	goto R
S:
	r = int64(uint64(aq-ar) >> 2)
	goto T
U:
	at = r
	goto V
W:
	au = at
	goto X
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[77]))))
	aS = Fn3736(m, w)
	a = m.M
	if aS == 0 {
		goto M
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[13]))))
	x = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	if uint32(aT) <= uint32(l) {
		i = U
		goto h
	}
	goto j
	goto j
}
func Fn2134(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, w, x, j, y, z, A, B, C, k, l, c, n, D, E, o int64
	var F, G, H, I, J int64
	var K, b, L, N, e, p, O, P, q, Q, r, s, t, f, u, d int32
	var g, R, S, T, v, U, V int32
	var W, X, h float64
	i = 0
	K = m.G0
	b = K - 160
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L != 12 {
		goto e
	}
	N = 0
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(W))+8))
	if p == N {
		goto c
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	O = Fn2111(m, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(O)
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	q = Fn2112(m, b+64, b+48, b+32)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	if q == -1 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+p+q<<2)))
	if r != 0 {
		goto f
	}
c:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
g:
	m.G0 = b + 160
	return
e:
	Fn3714(m, 42, 6840)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 72
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(X))+4))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_s(s)
	t = -1
	f = r + t
	h = base.F64_convert_i32_s(f)
	if t < f {
		d = f
		goto h
	}
	if base.F64_gt(h, float64(0)) != 0 {
		goto i
	}
	u = 0
j:
	d = u
h:
	if 2147483646 < uint32(d) {
		goto d
	}
	if base.F64_ne(h, base.F64_convert_i32_u(d)) != 0 {
		goto d
	}
	g = e + s
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(R) <= uint32(d) {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(d) < uint32(S) {
		goto l
	}
k:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = l
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
m:
	I = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	goto g
a:
	return
i:
	u = -1
	goto j
d:
	*(*float64)(unsafe.Add(a, uint32(b)+96)) = h
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	H = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b))) = H
	Fn1769(m, b+128, b+16, b)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto m
l:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+T+d<<3)))
	if c == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+120)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		v = b + 112
		*(*int64)(unsafe.Add(a, uint32(v)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(v))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
}
func Fn2138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, k, l, f, n, o, p, q, r, c, s, t, u, v, w int64
	var x, y, z, A, B, C, D, E, F int64
	var G, b, H, I, J, K, g, h, L, N, i, O, P, Q, R, S int32
	var T, U, V, W, X int32
	var j, Y float64
	d = 0
	G = m.G0
	b = G - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	H = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if H != 12 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I != 6 {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if e != 1 {
		goto g
	}
	if base.F64_eq(j, float64(0)) != 0 {
		goto c
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 12 {
		goto h
	}
	K = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(Y))+8))
	if h == K {
		goto d
	}
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	L = Fn2111(m, b+176)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	f = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_s(L)
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = n
	o = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	i = Fn2112(m, b+160, b+144, b+128)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	if i == -1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(g+h+i<<2)))
	if P != 0 {
		goto i
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	s = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn2474(m, b+208, b+112, b+96, b+80)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if R != 12 {
		goto j
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	Fn1601(m, b+224, b+64, b+48, b+32)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
i:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	Fn2134(m, l0, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	m.G0 = b + 240
	return
j:
	Fn3714(m, 42, 26840)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn3714(m, 42, 25320)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3714(m, 42, 58048)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn3714(m, 42, 57984)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = 0
	goto b
g:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		goto b
	}
	goto c
a:
	return
}
func Fn2156(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, C, l, c, n, D, E, o, p, q, F, G, H, r, s int64
	var I, J, K, L int64
	var N, b, O, t, P, f, g, Q, R, S, u, v, w, x, h, d int32
	var T, U, V, e, i, y, z, A, W, X, Y int32
	var Z, B float64
	j = 0
	N = m.G0
	b = N - 224
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = j
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if l2 != O {
		goto c
	}
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	t = base.I32_trunc_sat_f64_u(Z)
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(t)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	C = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = C
	Fn1553(m, b+128, b+96)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + t
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(Q) < 3 {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if 2 < uint32(R) {
		goto e
	}
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = l
b:
	D = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	v = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	w = 7
	x = int32(*(*uint16)(unsafe.Add(a, uint32(v<<1)+uint32(_consts[13]))))
	h = v * 12
	d = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[15])))
	if uint32(T) <= uint32(d) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14]))) = d + x
	U = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(U+int32(uint32(d)>>4)))) = uint8(w)
	e = d
g:
	i = f + e
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(i))) = 281474976841728
	y = e + 16
	z = 2147483647
	if uint32(y) < uint32(z) {
		goto h
	}
	A = z
i:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = A
	B = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = B
	o = 4659149736375222272
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = o
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	Fn1790(m, b+176, b+80, b+64, b+48, 344506837)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	r = 4662782522793394176
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	I = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	Fn1790(m, b+176, b+32, b+16, b, 931225541)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 224
	return
c:
	Fn3714(m, 42, 54728)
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
e:
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c = *(*int64)(unsafe.Add(a, uint32(f+S)+16))
	if c == 0 {
		n = 0
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		u = b + 208
		*(*int64)(unsafe.Add(a, uint32(u)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(u))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
f:
	V = Fn3716(m, x, w)
	a = m.M
	e = V
	goto g
h:
	A = y
	goto i
}
func Fn2227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var av, b, K, aw, ax, ay, az, c, s, d, L, N, O, aA, e, h int32
	var aB, aC, aD, t, aE, P, u, j, aF, aG, Q, aH, aI, aJ, aK, R int32
	var S, v, k, aL, aM, aN, T, aO, f, i, aP, aQ, aR, w, aS, U int32
	var x, l, aT, aU, V, aV, aW, aX, aY, g, W, X, y, z, n, o int32
	var p, aZ, Y, a0, Z, a1, a2, A, B, aa, C, D, ab, a3, ac int32
	var a4, a5 float64
	var a6, a7, a8, a9, ba, bb, bc, bd, be, ad, E, bf, bg, ae, af, F int64
	var ag, G, ah, ai, q, aj, ak, al, bh, bi, bj, am, H, bk, bl, an int64
	var ao, I, ap, J, aq, ar, r, as, at, au, bm, bn, bo int64
	_, _, _, _, _, _ = aC, aH, aK, aQ, aV, aY
	av = m.G0
	b = av - 48
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch K {
	case 0:
		goto k
	case 1, 2, 3, 4, 5, 6:
		goto d
	case 7:
		goto l
	default:
	}
	if K == 67 {
		goto a
	}
d:
	a6 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if a6&4294967167 != 67 {
		goto m
	}
	a7 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a7
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = a8
n:
	bb = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bb
	bc = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bc
	az = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if az != 195 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	a5 = *(*float64)(unsafe.Add(a, uint32(l1)))
	s = base.I32_trunc_sat_f64_u(a5)
	d = *(*int32)(unsafe.Add(a, uint32(c+s)))
	L = d << 1
	N = L + 6
	if uint32(N) < 8193 {
		goto o
	}
	O = 67
	aA = m.G0
	e = aA - 32
	m.G0 = e
	h = N
e:
	aB = *(*int32)(unsafe.Add(a, _consts[76]))
	if aB != 0 {
		goto p
	}
	Fn3718(m)
	a = m.M
	goto e
a:
	bn = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bo
	Fn1697(m, l0, b, 1)
	a = m.M
	m.G0 = b + 48
	return
l:
	a4 = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(a4) != 0 {
		goto d
	}
	Fn3714(m, 42, 25192)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn3714(m, 42, 25192)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
m:
	a9 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = a9
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ba
	Fn1516(m, b+32, b+16)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto b
	}
	goto n
c:
	*(*int32)(unsafe.Add(a, uint32(c+g))) = d
	if d == 0 {
		goto f
	}
	W = d & 3
	if uint32(d) < 4 {
		B = 0
		goto q
	}
	X = 0
	y = g
	z = s
r:
	n = c + y
	o = 4
	p = c + z
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(p+o))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(aZ)
	Y = 6
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(n+Y))) = uint16(a0)
	Z = 8
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(p+Y))))
	*(*uint16)(unsafe.Add(a, uint32(n+Z))) = uint16(a1)
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(n+10))) = uint16(a2)
	A = X + o
	if d&-4 != A {
		X = A
		y = y + Z
		z = z + o
		goto r
	}
	if W == 0 {
		goto f
	}
	B = A
q:
	aa = 4
	C = B + s + c + aa
	D = g + B<<1 + c + aa
	ab = W
s:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(a3)
	ac = ab + -1
	if ac != 0 {
		C = C + 1
		D = D + 2
		ab = ac
		goto s
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = 67
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(g)
	goto a
o:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(L+13)>>3))+uint32(_consts[77]))))
	S = int32(*(*uint16)(unsafe.Add(a, uint32(R<<1)+uint32(_consts[13]))))
	v = R * 12
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14])))
	aL = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[15])))
	if uint32(aL) <= uint32(k) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))) = k + S
	aM = *(*int32)(unsafe.Add(a, _consts[16]))
	aN = 67
	*(*uint8)(unsafe.Add(a, uint32(aM+int32(uint32(k)>>4)))) = uint8(aN)
	g = k
	goto c
u:
	g = Q
	goto c
v:
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = aI
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	bh = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bh) >> 20)
	aJ = *(*int32)(unsafe.Add(a, _consts[80]))
	aK = Fn3688(m, aJ, 33562026, e)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	m.G0 = e + 32
	goto u
w:
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14]))) = j + P
	aG = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aG+int32(uint32(j)>>4)))) = uint8(O)
	Q = j
	goto g
p:
	aC = 0
	bd = *(*int64)(unsafe.Add(a, _consts[81]))
	be = *(*int64)(unsafe.Add(a, _consts[82]))
	ad = bd + be
	E = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bf = *(*int64)(unsafe.Add(a, _consts[84]))
	if bf < 51 {
		G = E
		goto x
	}
	bg = *(*int64)(unsafe.Add(a, _consts[85]))
	ae = bg << 1
	af = 134217728
	if ae < af {
		goto y
	}
	F = af
z:
	if E < F {
		goto A
	}
	ag = E
B:
	G = ag
x:
	ah = 134217728
	ai = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(ai) < uint64(ah) {
		goto C
	}
	q = 0
D:
	aj = 1048576
	if uint64(aj) < uint64(q) {
		goto E
	}
	ak = aj
F:
	if uint64(q) < uint64(G) {
		goto G
	}
	al = G
H:
	if ad < al {
		goto I
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, ad)
	a = m.M
I:
	if uint32(h) < 8193 {
		goto J
	}
	aD = Fn3738(m, h, O)
	a = m.M
	Q = aD
	goto g
y:
	F = ae
	goto z
A:
	ag = F
	goto B
C:
	q = int64(uint64(ah-ai) >> 2)
	goto D
E:
	ak = q
	goto F
G:
	al = ak
	goto H
J:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(h+7)>>3))+uint32(_consts[77]))))
	aE = Fn3736(m, t)
	a = m.M
	if aE == 0 {
		goto v
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t<<1)+uint32(_consts[13]))))
	u = t * 12
	j = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[14])))
	aF = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[15])))
	if uint32(aF) <= uint32(j) {
		h = P
		goto e
	}
	goto w
t:
	T = 67
	aO = m.G0
	f = aO - 32
	m.G0 = f
	i = S
h:
	aP = *(*int32)(unsafe.Add(a, _consts[76]))
	if aP != 0 {
		goto K
	}
	Fn3718(m)
	a = m.M
	goto h
L:
	g = V
	goto c
M:
	aV = 0
	aW = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aW
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bm = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bm) >> 20)
	aX = *(*int32)(unsafe.Add(a, _consts[80]))
	aY = Fn3688(m, aX, 33562026, f)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = f + 32
	goto L
j:
	*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14]))) = l + U
	aU = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aU+int32(uint32(l)>>4)))) = uint8(T)
	V = l
	goto i
K:
	aQ = 0
	bi = *(*int64)(unsafe.Add(a, _consts[81]))
	bj = *(*int64)(unsafe.Add(a, _consts[82]))
	am = bi + bj
	H = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bk = *(*int64)(unsafe.Add(a, _consts[84]))
	if bk < 51 {
		J = H
		goto N
	}
	bl = *(*int64)(unsafe.Add(a, _consts[85]))
	an = bl << 1
	ao = 134217728
	if an < ao {
		goto O
	}
	I = ao
P:
	if H < I {
		goto Q
	}
	ap = H
R:
	J = ap
N:
	aq = 134217728
	ar = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(ar) < uint64(aq) {
		goto S
	}
	r = 0
T:
	as = 1048576
	if uint64(as) < uint64(r) {
		goto U
	}
	at = as
V:
	if uint64(r) < uint64(J) {
		goto W
	}
	au = J
X:
	if am < au {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, am)
	a = m.M
Y:
	if uint32(i) < 8193 {
		goto Z
	}
	aR = Fn3738(m, i, T)
	a = m.M
	V = aR
	goto i
O:
	I = an
	goto P
Q:
	ap = I
	goto R
S:
	r = int64(uint64(aq-ar) >> 2)
	goto T
U:
	at = r
	goto V
W:
	au = at
	goto X
Z:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[77]))))
	aS = Fn3736(m, w)
	a = m.M
	if aS == 0 {
		goto M
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[13]))))
	x = w * 12
	l = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[14])))
	aT = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15])))
	if uint32(aT) <= uint32(l) {
		i = U
		goto h
	}
	goto j
	goto j
}
func Fn2281(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, d, e, y int32
	var f, z, A, g, B, C, D, E, F, G, h, i, H, I, c, J int64
	var j, K, L, N, O, k int64
	var l, n, o, p, q float64
	r = m.G0
	b = r - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+112)) < 131073 {
		goto d
	}
	Fn1437(m, b+112)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = A
	Fn2274(m, b+2160, b+96)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto b
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if 1 < uint64(g+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto e
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
h:
	o = *(*float64)(unsafe.Add(a, uint32(l0)))
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if base.I32_wrap_i64(i) != 0 {
		goto i
	}
	if base.I32_trunc_sat_f64_u(o) == 0 {
		goto a
	}
i:
	H = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = I
	Fn3826(m, b+2160, b+32, 401632, 1711232)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	J = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	p = *(*float64)(unsafe.Add(a, uint32(l0)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	q = *(*float64)(unsafe.Add(a, uint32(l2)))
	if c != 1 {
		goto j
	}
	if j != 1 {
		goto a
	}
	if base.F64_ne(p, q) != 0 {
		goto a
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = o
k:
	m.G0 = b + 2176
	return
b:
	return
e:
	D = *(*int64)(unsafe.Add(a, _consts[128]))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = D
	E = *(*int64)(unsafe.Add(a, _consts[129]))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = G
	Fn2234(m, l0, b+64, b+48)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	goto h
g:
	if g == 0 {
		goto f
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	v = Fn3700(m, b+80)
	a = m.M
	if v == 0 {
		goto f
	}
	goto e
a:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	goto k
j:
	d = base.I32_wrap_i64(j)
	e = base.I32_wrap_i64(c)
	if e&-129 != 67 {
		goto l
	}
	if d&-129 == 67 {
		goto m
	}
l:
	if e != d {
		goto a
	}
	if base.I32_trunc_sat_f64_u(p) == base.I32_trunc_sat_f64_u(q) {
		goto c
	}
	goto a
m:
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	y = Fn3807(m, b+16, b)
	a = m.M
	if y == 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2282(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, e, s, t, u, v int32
	var d, w, x, y, z, f, g, A, B, C, D, h, i, E, F, j int64
	var c, k, l, G, H, I, J int64
	var K, L float64
	n = m.G0
	a = n - 2352
	m.G0 = a
	if 33030144 <= uint32(a+304) {
		goto c
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+304)) < 131073 {
		goto c
	}
	Fn1437(m, a+304)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	w = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = w
	x = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = x
	y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	Fn2281(m, l0, a+160, a+144)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if r != 0 {
		goto d
	}
	K = *(*float64)(unsafe.Add(b, uint32(l0)))
	if base.I32_trunc_sat_f64_u(K) != 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e < 6 {
		goto b
	}
	L = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(L) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	g = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = g
	A = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = f
	Fn1775(m, a+288, a+128, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
e:
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = h
	i = 4690666000234840064
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = h
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = F
	Fn1720(m, a+272, a+96, a+80)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	j = 6
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = c
	k = 7
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	l = 4679810659372761088
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	G = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = H
	Fn1528(m, a+224, a+64, a+48, a+32, a+16)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = J
	Fn3712(m, a)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
d:
	m.G0 = a + 2352
	return
b:
	C = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = D
	goto e
}
func Fn2322(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, A, B, C, D, E, F, G, H, d, I, J, e, K int64
	var L, f, g, h, i, N, O int64
	var j, k float64
	l = m.G0
	a = l - 2288
	m.G0 = a
	if 33030144 <= uint32(a+240) {
		goto c
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+240)) < 131073 {
		goto c
	}
	Fn1437(m, a+240)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = y
	z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = z
	A = *(*int64)(unsafe.Add(b, _consts[130]))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = A
	B = *(*int64)(unsafe.Add(b, _consts[131]))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = B
	Fn2282(m, a+208, a+144, a+128)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = D
	Fn3826(m, a+192, a+112, 401648, 1716128)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = F
	Fn2294(m, a+224, a+96)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = H
	Fn3826(m, a+208, a+80, 371008, 1716200)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if 1 < uint64(d+-1) {
		goto d
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+208))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) != 1 {
		goto b
	}
e:
	K = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = L
	Fn3826(m, a+160, a+48, 371008, 1716560)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = f
	g = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn2381(m, a+160, a+32)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+168))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	i = *(*int64)(unsafe.Add(b, uint32(a)+160))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = h
	Fn2265(m, a+176, a+16)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+184))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+176))
	*(*int64)(unsafe.Add(b, uint32(a))) = O
	Fn2280(m, l0, a)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	m.G0 = a + 2288
	return
a:
	return
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(b, uint32(l0))) = e
	goto f
d:
	if d == 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = J
	t = Fn3700(m, a+64)
	b = m.M
	if t != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn2399(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, d, s, e, t, f, u int32
	var c, g, v, w, x, y, z, h, i, A, B, C, D, j, k, E int64
	var F, G, H, l, I, J, K int64
	var L, N, O float64
	n = m.G0
	b = n - 2272
	m.G0 = b
	if 33030144 <= uint32(b+208) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+208)) < 131073 {
		goto d
	}
	Fn1437(m, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+2256)) = 4621819117588971520
	g = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2264)) = g
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if v != g {
		goto f
	}
	L = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_lt(L, float64(10)) != 0 {
		goto e
	}
g:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e < 6 {
		goto b
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(O) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	k = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = k
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn1775(m, b+192, b+80, b+64)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
h:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = 0
	f = b + 128
i:
	l = 195
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1720(m, l0, b+16, b)
	a = m.M
	u = m.ExcPending
	if u == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d < 6 {
		goto c
	}
	N = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(d == 7)&base.B2i32(base.I32_trunc_sat_f64_u(N) == 0) != 0 {
		goto c
	}
	if d|128 == 195 {
		goto c
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = 4663679724281659392
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	Fn1775(m, b+192, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
j:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = 4658850669212467200
	f = b + 160
	goto i
f:
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+2264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = z
	q = Fn3820(m, b+112, b+96)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	if q != -1 {
		goto g
	}
	goto e
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	goto j
b:
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	goto h
}
func Fn2476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, k, l, n, g, o, h, d, p, q, r, e, s int32
	var f, i, t, u, v, w, x, y, z, A, B, C, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	var U, c float64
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
	Fn1437(m, b+192)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	i = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if n != 1 {
		goto g
	}
	g = base.I32_wrap_i64(i)
	if g == 72 {
		goto h
	}
	if g != 0 {
		goto i
	}
	Fn3714(m, 42, 497288)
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
j:
	Fn3714(m, 42, 497288)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = T
	m.G0 = b + 2240
	return
g:
	if i == 0 {
		goto j
	}
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1774(m, b+160, b+144, b+128, b+112)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	e = b + 160
	goto b
i:
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn1774(m, b+176, b+32, b+16, b)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	e = b + 176
	goto b
h:
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(c, float64(-1)) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(4.294967296e+09)) == 0 {
		goto d
	}
	d = base.I32_trunc_sat_f64_u(c)
k:
	if 2147483646 < uint32(d) {
		goto e
	}
	if base.F64_ne(c, base.F64_convert_i32_u(d)) != 0 {
		goto e
	}
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	Fn3791(m, base.I32_trunc_sat_f64_u(U), d, b+48)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
f:
	D = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	e = b + 176
	goto b
d:
	if base.F64_gt(c, float64(0)) != 0 {
		goto l
	}
	h = 0
m:
	d = h
	goto k
l:
	h = -1
	goto m
e:
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	Fn1774(m, b+160, b+96, b+80, b+64)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn3168(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.M
	var d, a, e, f, g int32
	var c, h, i, j, k, l, n, o, p, q, r int64
	d = m.G0
	a = d - 432
	m.G0 = a
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	e = *(*int32)(unsafe.Add(b, _consts[1]))
	f = *(*int32)(unsafe.Add(b, uint32(e+base.I32_wrap_i64(l1))+4))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	h = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	i = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	j = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = j
	k = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = k
	l = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = l
	n = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = n
	o = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	p = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = p
	q = *(*int64)(unsafe.Add(b, uint32(l6)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q
	r = *(*int64)(unsafe.Add(b, uint32(l6)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = c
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
	Fn643(m, l0, f, a+240, a+224, a+208, a+192, a+176, a+160, a+144, a+128, a+112, a+96, a+80, a+64, a+48, a+32, a+16, a)
	b = m.M
	g = m.ExcPending
	if g != 0 {
		return
	}
	m.G0 = a + 432
	return
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, c, h, D, i, j, k, l, E, n, o, p, q, r, F, s int32
	var t, G, u, H, v, w, x, I, y, J, d, z, K, g int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, A int64
	var b, B, ab, ac, e, f, ad, ae, af, ag int64
	var ah float64
	C = m.G0
	c = C - 16
	m.G0 = c
	switch l1 + -9 {
	case 0:
		h = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = h + 4
		D = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
	case 1:
		i = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = i + 4
		L = int64(*(*int32)(unsafe.Add(a, uint32(i))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
	case 2:
		j = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = j + 4
		N = int64(*(*uint32)(unsafe.Add(a, uint32(j))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = N
	case 3:
		E = *(*int32)(unsafe.Add(a, uint32(l2)))
		n = (E + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = n + 8
		Q = *(*int64)(unsafe.Add(a, uint32(n)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	case 4:
		k = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = k + 4
		O = int64(*(*int32)(unsafe.Add(a, uint32(k))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
	case 5:
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = l + 4
		P = int64(*(*uint32)(unsafe.Add(a, uint32(l))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = P
	case 6:
		o = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = o + 4
		R = int64(*(*int16)(unsafe.Add(a, uint32(o))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = R
	case 7:
		p = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = p + 4
		S = int64(*(*uint16)(unsafe.Add(a, uint32(p))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = S
	case 8:
		q = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = q + 4
		T = int64(*(*int8)(unsafe.Add(a, uint32(q))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = T
	case 9:
		r = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = r + 4
		U = int64(*(*uint8)(unsafe.Add(a, uint32(r))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = U
	case 10:
		F = *(*int32)(unsafe.Add(a, uint32(l2)))
		s = (F + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = s + 8
		V = *(*int64)(unsafe.Add(a, uint32(s)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = V
	case 11:
		t = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = t + 4
		W = int64(*(*uint32)(unsafe.Add(a, uint32(t))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = W
	case 12:
		G = *(*int32)(unsafe.Add(a, uint32(l2)))
		u = (G + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = u + 8
		X = *(*int64)(unsafe.Add(a, uint32(u)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = X
	case 13:
		H = *(*int32)(unsafe.Add(a, uint32(l2)))
		v = (H + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = v + 8
		Y = *(*int64)(unsafe.Add(a, uint32(v)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	case 14:
		w = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = w + 4
		Z = int64(*(*int32)(unsafe.Add(a, uint32(w))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	case 15:
		x = *(*int32)(unsafe.Add(a, uint32(l2)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = x + 4
		aa = int64(*(*uint32)(unsafe.Add(a, uint32(x))))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	case 16:
		I = *(*int32)(unsafe.Add(a, uint32(l2)))
		y = (I + 7) & -8
		*(*int32)(unsafe.Add(a, uint32(l2))) = y + 8
		ah = *(*float64)(unsafe.Add(a, uint32(y)))
		J = m.G0
		d = J - 16
		m.G0 = d
		A = base.I64_reinterpret_f64(ah)
		b = A & 9223372036854775807
		if 9214364837600034815 < uint64(b+-4503599627370496) {
			if uint64(b) < 9218868437227405312 {
				if base.B2i32(b == 0) == 0 {
					z = base.I32_wrap_i64(base.I64_clz(b))
					Fn3885(m, d, b, 0, z+49)
					a = m.M
					ab = *(*int64)(unsafe.Add(a, uint32(d)+8))
					ac = *(*int64)(unsafe.Add(a, uint32(d)))
					e = base.I64_extend_i32_u(15361-(z+117)&127)<<48 | (ab ^ 281474976710656)
					f = ac
				} else {
					B = 0
					e = B
					f = B
				}
			} else {
				e = int64(uint64(b)>>4) | 9223090561878065152
				f = b << 60
			}
		} else {
			e = int64(uint64(b)>>4) + 4323455642275676160
			f = b << 60
		}
		*(*int64)(unsafe.Add(a, uint32(c))) = f
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = e | A&int64(-9223372036854775807-1)
		m.G0 = d + 16
		ad = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
		ae = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	case 17:
		K = *(*int32)(unsafe.Add(a, uint32(l2)))
		g = (K + 15) & -16
		*(*int32)(unsafe.Add(a, uint32(l2))) = g + 16
		af = *(*int64)(unsafe.Add(a, uint32(g)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = af
		ag = *(*int64)(unsafe.Add(a, uint32(g)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	default:
	}
	m.G0 = c + 16
	return
}
func Fn3709(m *base.Module, l0 float64, l1 int32) float64 {
	a := m.M
	var aT, b, aU, aV, aW, d, ae, D, v, aX, af, l, E, aY, ag, aZ int32
	var ah, ai, aj, a0, w, ak, a1, a2, a3, a4, F, a5, a6, a7, n, G int32
	var al, a8, a9, am, ba, bb, e, an, H, x, bc, ao, o, I, bd, ap int32
	var be, aq, ar, as, bf, y, at, bg, bh, bi, bj, J, bk, bl, bm, p int32
	var K, au, bn, bo, av, bp, bq, br, f, aw, L, z, bs, ax, q, N int32
	var bt, ay, bu, az, aA, aB, bv, A, aC, bw, bx, by, bz, O, bA, bB int32
	var bC, r, P, aD, bD, bE, aE, bF, bG, g, aF, Q, B, bH, aG, s int32
	var R, bI, aH, bJ, aI, aJ, aK, bK, C, aL, bL, bM, bN, bO, S, bP int32
	var bQ, bR, t, T, aM, bS, bT, aN, bU, bV, j, bW, bX, bY, bZ, k int32
	var b0, b1, b2 int32
	var b3, b4, b5, b6, aO, U, V, u, aP, W, X, c, h, Y, Z, aQ float64
	var aR, aS, i float64
	var aa, b7, ab, b8, ac, b9, ad, ca int64
	_, _, _, _, _, _, _, _, _ = a0, a6, bf, bl, bq, bv, bB, bK, bQ
	aT = m.G0
	b = aT - 64
	m.G0 = b
	if 9218868437227405311 < base.I64_reinterpret_f64(l0)&9223372036854775807 {
		i = float64(0)
		goto a
	}
	if l1 == 0 {
		goto o
	}
	b3 = Fn3708(m, l0, 0)
	a = m.M
	i = b3
a:
	m.G0 = b + 64
	return i
o:
	aU = 0
	b4 = *(*float64)(unsafe.Add(a, _consts[132]))
	if base.F64_ge(l0, b4) == aU {
		goto p
	}
	aV = 0
	b5 = *(*float64)(unsafe.Add(a, _consts[134]))
	if base.F64_lt(l0, b5) != aV {
		b6 = *(*float64)(unsafe.Add(a, _consts[135]))
		i = b6
		goto a
	}
p:
	aO = float64(3.6e+06)
	U = base.F64_mul(base.F64_floor(base.F64_div(l0, aO)), aO)
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(U, float64(-5.76e+07)), float64(1000))))
	V = float64(0)
	aW = m.G0
	d = aW - 1040
	m.G0 = d
	ae = *(*int32)(unsafe.Add(a, _consts[133]))
	if -1 < ae {
		n = ae
		goto b
	}
	D = 1
	v = Fn3664(m, 33561806)
	a = m.M
	aX = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = D
	if v == aX {
		n = D
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if af == 0 {
		n = D
		goto b
	}
	if af != 58 {
		l = v
		goto q
	}
	l = v + 1
q:
	E = Fn3664(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aY == 47 {
		goto r
	}
	ag = 33561573
s:
	if E != 0 {
		goto t
	}
	ai = 33561581
u:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = ai
	aj = d + 16
	a0 = Fn3679(m, aj, 1024, ag, d)
	a = m.M
	w = Fn2445(m, aj, 33561783)
	a = m.M
	if w == 0 {
		goto f
	}
	ak = 4
	a1 = Fn3680(m, d+12, 1, ak, w)
	a = m.M
	if a1 != ak {
		goto f
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 != 1718180436 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
v:
	a6 = Fn2464(m, w)
	a = m.M
	a7 = *(*int32)(unsafe.Add(a, _consts[133]))
	n = a7
b:
	m.G0 = d + 1040
	if n == 0 {
		u = V
		goto j
	}
	G = b + 8
	aa = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(aa+-67908586878892801) < 18310926899920143615 {
		goto w
	}
	al = 0
	Fn3681(m, aa, al, b+40, b+44, al, b+48)
	a = m.M
	b7 = int64(*(*int32)(unsafe.Add(a, uint32(G)+36)))
	a8 = Fn3682(m, aa+b7, G)
	a = m.M
	if -1 < a8 {
		am = G
		goto x
	}
w:
	a9 = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = 61
	am = a9
x:
	if am == 0 {
		u = float64(0)
		goto j
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	u = base.F64_mul(base.F64_convert_i32_s(ba), float64(1000))
j:
	aP = base.F64_add(U, float64(3.6e+06))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(aP, float64(5.76e+07)), float64(1000))))
	bb = m.G0
	e = bb - 1040
	m.G0 = e
	an = *(*int32)(unsafe.Add(a, _consts[133]))
	if -1 < an {
		p = an
		goto c
	}
	H = 1
	x = Fn3664(m, 33561806)
	a = m.M
	bc = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = H
	if x == bc {
		p = H
		goto c
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ao == 0 {
		p = H
		goto c
	}
	if ao != 58 {
		o = x
		goto y
	}
	o = x + 1
y:
	I = Fn3664(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if bd == 47 {
		goto z
	}
	ap = 33561573
A:
	if I != 0 {
		goto B
	}
	ar = 33561581
C:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(e))) = ar
	as = e + 16
	bf = Fn3679(m, as, 1024, ap, e)
	a = m.M
	y = Fn2445(m, as, 33561783)
	a = m.M
	if y == 0 {
		goto g
	}
	at = 4
	bg = Fn3680(m, e+12, 1, at, y)
	a = m.M
	if bg != at {
		goto g
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if bh != 1718180436 {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
D:
	bl = Fn2464(m, y)
	a = m.M
	bm = *(*int32)(unsafe.Add(a, _consts[133]))
	p = bm
c:
	m.G0 = e + 1040
	if p == 0 {
		W = V
		goto k
	}
	K = b + 8
	ab = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ab+-67908586878892801) < 18310926899920143615 {
		goto E
	}
	au = 0
	Fn3681(m, ab, au, b+40, b+44, au, b+48)
	a = m.M
	b8 = int64(*(*int32)(unsafe.Add(a, uint32(K)+36)))
	bn = Fn3682(m, ab+b8, K)
	a = m.M
	if -1 < bn {
		av = K
		goto F
	}
E:
	bo = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = 61
	av = bo
F:
	if av == 0 {
		W = V
		goto k
	}
	bp = *(*int32)(unsafe.Add(a, uint32(b)+44))
	W = base.F64_mul(base.F64_convert_i32_s(bp), float64(1000))
k:
	if base.F64_ne(u, W) != 0 {
		goto G
	}
	bq = 0
	*(*float64)(unsafe.Add(a, _consts[134])) = aP
	*(*float64)(unsafe.Add(a, _consts[132])) = U
	*(*float64)(unsafe.Add(a, _consts[135])) = u
	i = u
	goto a
r:
	ag = 33561557
	goto s
t:
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if aZ != 0 {
		goto H
	}
	ah = 33561581
I:
	ai = ah
	goto u
H:
	ah = E
	goto I
f:
	a3 = Fn1411(m, l, 44)
	a = m.M
	if a3 != 0 {
		F = 0
		goto J
	}
	a4 = Fn1411(m, l, 47)
	a = m.M
	F = base.B2i32(a4 == 0)
J:
	a5 = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = F
	if w == a5 {
		n = F
		goto b
	}
	goto v
z:
	ap = 33561557
	goto A
B:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if be != 0 {
		goto K
	}
	aq = 33561581
L:
	ar = aq
	goto C
K:
	aq = I
	goto L
g:
	bi = Fn1411(m, o, 44)
	a = m.M
	if bi != 0 {
		J = 0
		goto M
	}
	bj = Fn1411(m, o, 47)
	a = m.M
	J = base.B2i32(bj == 0)
M:
	bk = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = J
	if y == bk {
		p = J
		goto c
	}
	goto D
G:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(-5.76e+07)), float64(1000))))
	X = float64(0)
	br = m.G0
	f = br - 1040
	m.G0 = f
	aw = *(*int32)(unsafe.Add(a, _consts[133]))
	if -1 < aw {
		r = aw
		goto d
	}
	L = 1
	z = Fn3664(m, 33561806)
	a = m.M
	bs = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = L
	if z == bs {
		r = L
		goto d
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if ax == 0 {
		r = L
		goto d
	}
	if ax != 58 {
		q = z
		goto N
	}
	q = z + 1
N:
	N = Fn3664(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if bt == 47 {
		goto O
	}
	ay = 33561573
P:
	if N != 0 {
		goto Q
	}
	aA = 33561581
R:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = aA
	aB = f + 16
	bv = Fn3679(m, aB, 1024, ay, f)
	a = m.M
	A = Fn2445(m, aB, 33561783)
	a = m.M
	if A == 0 {
		goto h
	}
	aC = 4
	bw = Fn3680(m, f+12, 1, aC, A)
	a = m.M
	if bw != aC {
		goto h
	}
	bx = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bx != 1718180436 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
S:
	bB = Fn2464(m, A)
	a = m.M
	bC = *(*int32)(unsafe.Add(a, _consts[133]))
	r = bC
d:
	m.G0 = f + 1040
	if r == 0 {
		c = X
		goto l
	}
	P = b + 8
	ac = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ac+-67908586878892801) < 18310926899920143615 {
		goto T
	}
	aD = 0
	Fn3681(m, ac, aD, b+40, b+44, aD, b+48)
	a = m.M
	b9 = int64(*(*int32)(unsafe.Add(a, uint32(P)+36)))
	bD = Fn3682(m, ac+b9, P)
	a = m.M
	if -1 < bD {
		aE = P
		goto U
	}
T:
	bE = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = 61
	aE = bE
U:
	if aE == 0 {
		c = float64(0)
		goto l
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+44))
	c = base.F64_mul(base.F64_convert_i32_s(bF), float64(1000))
l:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_add(l0, float64(5.76e+07)), float64(1000))))
	bG = m.G0
	g = bG - 1040
	m.G0 = g
	aF = *(*int32)(unsafe.Add(a, _consts[133]))
	if -1 < aF {
		t = aF
		goto e
	}
	Q = 1
	B = Fn3664(m, 33561806)
	a = m.M
	bH = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = Q
	if B == bH {
		t = Q
		goto e
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aG == 0 {
		t = Q
		goto e
	}
	if aG != 58 {
		s = B
		goto V
	}
	s = B + 1
V:
	R = Fn3664(m, 33561809)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if bI == 47 {
		goto W
	}
	aH = 33561573
X:
	if R != 0 {
		goto Y
	}
	aJ = 33561581
Z:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(g))) = aJ
	aK = g + 16
	bK = Fn3679(m, aK, 1024, aH, g)
	a = m.M
	C = Fn2445(m, aK, 33561783)
	a = m.M
	if C == 0 {
		goto i
	}
	aL = 4
	bL = Fn3680(m, g+12, 1, aL, C)
	a = m.M
	if bL != aL {
		goto i
	}
	bM = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bM != 1718180436 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[133])) = 1
aa:
	bQ = Fn2464(m, C)
	a = m.M
	bR = *(*int32)(unsafe.Add(a, _consts[133]))
	t = bR
e:
	m.G0 = g + 1040
	if t == 0 {
		h = X
		goto m
	}
	T = b + 8
	ad = *(*int64)(unsafe.Add(a, uint32(b+56)))
	if uint64(ad+-67908586878892801) < 18310926899920143615 {
		goto ab
	}
	aM = 0
	Fn3681(m, ad, aM, b+40, b+44, aM, b+48)
	a = m.M
	ca = int64(*(*int32)(unsafe.Add(a, uint32(T)+36)))
	bS = Fn3682(m, ad+ca, T)
	a = m.M
	if -1 < bS {
		aN = T
		goto ac
	}
ab:
	bT = 0
	*(*int32)(unsafe.Add(a, _consts[136])) = 61
	aN = bT
ac:
	if aN == 0 {
		h = X
		goto m
	}
	bU = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h = base.F64_mul(base.F64_convert_i32_s(bU), float64(1000))
m:
	if base.F64_eq(c, h) != 0 {
		i = c
		goto a
	}
	bV = m.G0
	j = bV - 64
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, c), float64(1000))))
	bW = Fn3706(m)
	a = m.M
	if bW == 0 {
		goto ad
	}
	bX = Fn3683(m, j+56, j+8)
	a = m.M
	if bX != 0 {
		goto ae
	}
ad:
	Y = float64(0)
af:
	m.G0 = j + 64
	bZ = m.G0
	k = bZ - 64
	m.G0 = k
	*(*int64)(unsafe.Add(a, uint32(k)+56)) = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_div(base.F64_sub(l0, h), float64(1000))))
	b0 = Fn3706(m)
	a = m.M
	if b0 == 0 {
		goto ag
	}
	b1 = Fn3683(m, k+56, k+8)
	a = m.M
	if b1 != 0 {
		goto ah
	}
ag:
	Z = float64(0)
ai:
	m.G0 = k + 64
	if base.F64_ne(Y, c) != 0 {
		goto n
	}
	if base.F64_ne(Z, h) != 0 {
		goto n
	}
	if base.F64_gt(c, h) != 0 {
		goto aj
	}
	aQ = h
ak:
	i = aQ
	goto a
O:
	ay = 33561557
	goto P
Q:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if bu != 0 {
		goto al
	}
	az = 33561581
am:
	aA = az
	goto R
al:
	az = N
	goto am
h:
	by = Fn1411(m, q, 44)
	a = m.M
	if by != 0 {
		O = 0
		goto an
	}
	bz = Fn1411(m, q, 47)
	a = m.M
	O = base.B2i32(bz == 0)
an:
	bA = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = O
	if A == bA {
		r = O
		goto d
	}
	goto S
W:
	aH = 33561557
	goto X
Y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bJ != 0 {
		goto ao
	}
	aI = 33561581
ap:
	aJ = aI
	goto Z
ao:
	aI = R
	goto ap
i:
	bN = Fn1411(m, s, 44)
	a = m.M
	if bN != 0 {
		S = 0
		goto aq
	}
	bO = Fn1411(m, s, 47)
	a = m.M
	S = base.B2i32(bO == 0)
aq:
	bP = 0
	*(*int32)(unsafe.Add(a, _consts[133])) = S
	if C == bP {
		t = S
		goto e
	}
	goto aa
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(j)+44))
	Y = base.F64_mul(base.F64_convert_i32_s(bY), float64(1000))
	goto af
ah:
	b2 = *(*int32)(unsafe.Add(a, uint32(k)+44))
	Z = base.F64_mul(base.F64_convert_i32_s(b2), float64(1000))
	goto ai
n:
	if base.F64_eq(Y, c) != 0 {
		goto ar
	}
	aR = h
as:
	if base.F64_eq(Z, h) != 0 {
		goto at
	}
	aS = c
au:
	i = aS
	goto a
aj:
	aQ = c
	goto ak
ar:
	aR = c
	goto as
at:
	aS = aR
	goto au
}
func Fn3764(m *base.Module, l0 int32) {
	a := m.M
	var Q, ah, b, ai, c, aj, p, R, ak, al, am, an, ao, z, ap, aq int32
	var ar, A, as, at, S, au, av, aw, ax, ay, h, az, aA, aB, B, aC int32
	var aD, aE, C, aF, aG, T, aH, aI, aJ, aK, U, D, E, V, W, g int32
	var d, aL, q, aM, aN, e, f, i, aO, r, X, aP, F, G, k, aQ int32
	var aR, aS, H, aT, aU, aV, s, Y, I, j, aW, t, Z, aX, J, K int32
	var l, aY, aZ, a0, L, aa, a1, ab, u, a2, N, a3, O, a4, ac, P int32
	var a5, v, a6, ad, a7, w, a8, ae, n, a9, af, o, ba, ag int64
	var x, bb, y, bc float64
	_, _, _ = aP, aX, a1
	Q = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(ai+l0)))
	if c == Q {
		goto a
	}
	if c < 1 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, _consts[137]))
	p = aj + int32(uint32(c)>>5)&67108832
	a5 = *(*int64)(unsafe.Add(a, uint32(p)))
	R = int32(uint32(c) >> 4)
	v = int64(1) << (uint(base.I64_extend_i32_u(R)) % 64)
	if a5&v == 0 {
		goto f
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[138]))
	if al == ak {
		goto k
	}
	a6 = *(*int64)(unsafe.Add(a, uint32(p)+16))
	if a6&v == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = 1
k:
	ad = *(*int64)(unsafe.Add(a, uint32(p)+8))
	if ad&v != 0 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = ad | v
f:
	am = 0
	an = *(*int32)(unsafe.Add(a, _consts[76]))
	if an == am {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, _consts[140]))
	z = int32(uint32(c) >> 13)
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+z))))
	switch ap + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
c:
	ay = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(ay+c)+4))
	if h == c+16 {
		goto a
	}
	if h < 1 {
		goto a
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[76]))
	if aA == az {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, _consts[140]))
	B = int32(uint32(h) >> 13)
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+B))))
	switch aC + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	U = 0
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	if c == U {
		e = Q
		f = U
		goto b
	}
	E = D + c
	V = *(*int32)(unsafe.Add(a, uint32(E)))
	W = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if uint32(V) < uint32(W) {
		goto p
	}
	g = W
q:
	d = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if d == c+16 {
		e = g
		f = d
		goto b
	}
	if d < 1 {
		e = g
		f = d
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, _consts[137]))
	q = aL + int32(uint32(d)>>5)&67108832
	a7 = *(*int64)(unsafe.Add(a, uint32(q)))
	w = int64(1) << (uint(base.I64_extend_i32_u(int32(uint32(d)>>4))) % 64)
	if a7&w == 0 {
		e = g
		f = d
		goto b
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[138]))
	if aN == aM {
		goto r
	}
	a8 = *(*int64)(unsafe.Add(a, uint32(q)+16))
	if a8&w == 0 {
		e = g
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[139])) = 1
r:
	ae = *(*int64)(unsafe.Add(a, uint32(q)+8))
	if ae&w != 0 {
		e = g
		f = d
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = ae | w
	e = g
	f = d
b:
	n = *(*int64)(unsafe.Add(a, uint32(D+f)))
	if uint64(n) < 18444492273895866368 {
		goto d
	}
	if n&4398046511104 == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(n)), float64(2.251799813685248e+15))
	a9 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	af = a9
t:
	i = base.I32_wrap_i64(af)
	if uint32(i) < 3 {
		goto d
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)))
	aO = *(*int32)(unsafe.Add(a, _consts[141]))
	if aO != 0 {
		goto u
	}
	Fn3729(m, x, i)
	a = m.M
d:
	aT = *(*int32)(unsafe.Add(a, _consts[138]))
	if aT != 0 {
		goto v
	}
	s = 1
w:
	if uint32(e) <= uint32(s) {
		goto x
	}
	Y = s
	I = f + s<<3 + D + 8
y:
	o = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(o) < 18444492273895866368 {
		goto e
	}
	if o&4398046511104 == 0 {
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(o)), float64(2.251799813685248e+15))
	ba = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ag = ba
A:
	j = base.I32_wrap_i64(ag)
	if uint32(j) < 3 {
		goto e
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)))
	aW = *(*int32)(unsafe.Add(a, _consts[141]))
	if aW != 0 {
		goto B
	}
	Fn3729(m, y, j)
	a = m.M
e:
	aa = Y + 3
	if uint32(aa) < uint32(e) {
		Y = aa
		I = I + 24
		goto y
	}
x:
	a1 = 0
	ab = *(*int32)(unsafe.Add(a, _consts[142]))
	u = *(*int32)(unsafe.Add(a, _consts[143]))
	a2 = *(*int32)(unsafe.Add(a, _consts[144]))
	if u != a2 {
		ac = ab
		P = u
		goto C
	}
	if u != 0 {
		goto D
	}
	N = 64
E:
	*(*int32)(unsafe.Add(a, _consts[144])) = N
	a3 = 0
	O = Fn1433(m, ab, N<<2)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[142])) = O
	if O == a3 {
		goto F
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[143]))
	ac = O
	P = a4
C:
	*(*int32)(unsafe.Add(a, _consts[143])) = P + 1
	*(*int32)(unsafe.Add(a, uint32(ac+P<<2))) = l0
	m.G0 = b + 16
	return
i:
	aw = *(*int32)(unsafe.Add(a, _consts[16]))
	ax = 246
	*(*uint8)(unsafe.Add(a, uint32(aw+R))) = uint8(ax)
	goto c
m:
	if c&8191 != 0 {
		goto c
	}
	goto i
l:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[145]))
	A = ar + z*12
	as = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if as&8 == aq {
		S = z
		goto G
	}
	at = *(*int32)(unsafe.Add(a, uint32(A)+8))
	S = at
G:
	au = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	av = base.I32_rem_u_s(c-S<<13, au)
	if av == 0 {
		goto i
	}
	goto c
j:
	aJ = *(*int32)(unsafe.Add(a, _consts[16]))
	aK = 246
	*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(h)>>4)))) = uint8(aK)
	goto a
o:
	if h&8191 != 0 {
		goto a
	}
	goto j
n:
	aD = 0
	aE = *(*int32)(unsafe.Add(a, _consts[145]))
	C = aE + B*12
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	if aF&8 == aD {
		T = B
		goto H
	}
	aG = *(*int32)(unsafe.Add(a, uint32(C)+8))
	T = aG
H:
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	aI = base.I32_rem_u_s(h-T<<13, aH)
	if aI == 0 {
		goto j
	}
	goto a
p:
	g = V
	goto q
s:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(n))
	af = int64(uint64(n)>>43) & 255
	goto t
u:
	r = base.I32_trunc_sat_f64_s(x)
	if r != 0 {
		goto I
	}
	if i != 4 {
		goto g
	}
I:
	X = *(*int32)(unsafe.Add(a, _consts[76]))
	if i&-129 != 67 {
		goto J
	}
	if uint32(r) < uint32(X) {
		goto g
	}
J:
	if r < 1 {
		goto K
	}
	if !(uint32(r) < uint32(X)) {
	}
K:
	aP = 0
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	G = *(*int32)(unsafe.Add(a, _consts[147]))
	if G != 16 {
		goto L
	}
	k = F << 4
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[148]))) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[149]))) = i
	bb = *(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[150])))
	*(*float64)(unsafe.Add(a, uint32(k)+uint32(_consts[150]))) = x
	*(*int32)(unsafe.Add(a, _consts[146])) = (F + 1) & 15
	Fn3729(m, bb, aR)
	a = m.M
	goto d
g:
	goto d
L:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = G + 1
	H = (F + G) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[148]))) = aS
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[149]))) = i
	*(*float64)(unsafe.Add(a, uint32(H)+uint32(_consts[150]))) = x
	goto g
v:
	aU = *(*int32)(unsafe.Add(a, _consts[1]))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+l0)+4))
	s = aV
	goto w
z:
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_convert_i32_u(base.I32_wrap_i64(o))
	ag = int64(uint64(o)>>43) & 255
	goto A
B:
	t = base.I32_trunc_sat_f64_s(y)
	if t != 0 {
		goto M
	}
	if j != 4 {
		goto h
	}
M:
	Z = *(*int32)(unsafe.Add(a, _consts[76]))
	if j&-129 != 67 {
		goto N
	}
	if uint32(t) < uint32(Z) {
		goto h
	}
N:
	if t < 1 {
		goto O
	}
	if !(uint32(t) < uint32(Z)) {
	}
O:
	aX = 0
	J = *(*int32)(unsafe.Add(a, _consts[146]))
	K = *(*int32)(unsafe.Add(a, _consts[147]))
	if K != 16 {
		goto P
	}
	l = J << 4
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[148]))) = aY
	aZ = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))) = j
	bc = *(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[150])))
	*(*float64)(unsafe.Add(a, uint32(l)+uint32(_consts[150]))) = y
	*(*int32)(unsafe.Add(a, _consts[146])) = (J + 1) & 15
	Fn3729(m, bc, aZ)
	a = m.M
	goto e
h:
	goto e
P:
	a0 = 0
	*(*int32)(unsafe.Add(a, _consts[147])) = K + 1
	L = (J + K) & 15 << 4
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[148]))) = a0
	*(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[149]))) = j
	*(*float64)(unsafe.Add(a, uint32(L)+uint32(_consts[150]))) = y
	goto h
F:
	base.Wasm_trap_unreachable()
	for {
	}
D:
	N = u << 1
	goto E
}
func Fn3790(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aJ, w, n, aK, U, V, o, h, W, aL, d, i, aM, aN, aO, x int32
	var aP, X, y, p, aQ, aR, Y, aS, aT, aU, aV, Z, aa, z, q, aW int32
	var aX, aY, ab, aZ, e, j, a0, a1, a2, A, a3, ac, B, r, a4, a5 int32
	var ad, a6, a7, a8, a9, b, ba, C, D, k, bb, bc, bd, E, be, bf int32
	var bg, bh, bi, s, ae, f, af, bj, bk, c, bl, l, bm, F, bn, bo int32
	var bp, G, bq, br, ag, bs, bt, bu, bv, bw, bx, g, by, H, bz, bA int32
	var bB, I, bC, bD, ah, bE, bF, bG, bH, bI, ai, aj, ak, bJ, al, bK int32
	var am, an, bL, bM, bN, J, bO, bP int32
	var K, L, ao, ap, aq, t, N, bQ, bR, ar, O, bS, bT, as, at, P int64
	var au, Q, av, aw, u, ax, ay, az, bU, bV, bW, aA, R, bX, bY, aB int64
	var aC, S, aD, T, aE, aF, v, aG, aH, aI, bZ, b0, b1 int64
	_, _, _, _, _, _, _, _ = aN, aS, aV, a1, a6, a9, bu, bP
	aJ = *(*int32)(unsafe.Add(a, _consts[1]))
	w = aJ + l0
	n = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if !(uint32(n) < uint32(l1)) {
		aK = *(*int32)(unsafe.Add(a, uint32(w)+4))
		return aK
	}
	K = base.I64_extend_i32_u(l1)
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	L = base.I64_extend_i32_u(n)
m:
	ao = int64(uint64(L) >> 1)
	ap = 4
	if uint64(ap) < uint64(ao) {
		goto n
	}
	aq = ap
o:
	t = aq + L
	if uint64(t) < uint64(K) {
		L = t
		goto m
	}
	if uint64(t) < 16777217 {
		N = t
		goto p
	}
	if 16777217 <= uint32(l1) {
		goto q
	}
	N = K
p:
	if uint32(U) < uint32(n) {
		goto r
	}
	V = n
s:
	o = base.I32_wrap_i64(N)
	h = o << 3
	if uint64(N) < 1025 {
		goto t
	}
	W = 250
	aL = m.G0
	d = aL - 32
	m.G0 = d
	i = h
d:
	aM = *(*int32)(unsafe.Add(a, _consts[76]))
	if aM != 0 {
		goto u
	}
	Fn3718(m)
	a = m.M
	goto d
n:
	aq = ao
	goto o
q:
	bN = m.G0
	J = bN - 16
	m.G0 = J
	*(*int64)(unsafe.Add(a, uint32(J))) = K
	bO = *(*int32)(unsafe.Add(a, _consts[80]))
	bP = Fn3688(m, bO, 33562151, J)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	V = U
	goto s
c:
	ba = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C+l0)+4))
	k = V << 3
	if k == ba {
		goto v
	}
	base.MemoryCopy(m, C+b, C+D, k)
v:
	bb = *(*int32)(unsafe.Add(a, _consts[76]))
	if uint32(b) <= uint32(bb+-1) {
		f = h
		goto w
	}
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[140]))
	E = int32(uint32(b) >> 13)
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+E))))
	switch be + -1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
		s = bc
	}
e:
	if uint32(h) < uint32(s) {
		goto z
	}
	ae = h
A:
	f = ae
w:
	if uint32(f) <= uint32(k) {
		goto f
	}
	af = f - k
	if af == 0 {
		goto f
	}
	bj = 0
	bk = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, bk+b+k, bj, af)
f:
	if D == l0+16 {
		goto B
	}
	c = D
C:
	bl = 0
	l = *(*int32)(unsafe.Add(a, _consts[76]))
	if l == bl {
		goto a
	}
	if b < 1 {
		g = l
		goto b
	}
	bm = *(*int32)(unsafe.Add(a, _consts[140]))
	F = int32(uint32(b) >> 13)
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(bm+F))))
	switch bn + -1 {
	case 0:
		goto D
	case 1:
		goto E
	default:
		g = l
	}
b:
	if uint32(c) < uint32(g) {
		goto a
	}
	if c < 1 {
		goto a
	}
	if g == 0 {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, _consts[140]))
	H = int32(uint32(c) >> 13)
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(by+H))))
	switch bz + -1 {
	case 0:
		goto F
	case 1:
		goto G
	default:
	}
a:
	bI = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = bI + l0
	if uint32(f) < 134217736 {
		goto H
	}
	aj = o
I:
	if uint32(h) < uint32(f) {
		goto J
	}
	ak = o
K:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = ak
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = b
	bJ = 0
	al = *(*int32)(unsafe.Add(a, _consts[76]))
	if al == bJ {
		goto g
	}
	if uint32(l0) < uint32(al) {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, _consts[137]))
	am = int32(uint32(l0) >> 5)
	an = bK + am&134217472 + am&224
	b0 = *(*int64)(unsafe.Add(a, uint32(an)))
	b1 = *(*int64)(unsafe.Add(a, uint32(an)+16))
	if b0&(int64(1)<<(uint(base.I64_extend_i32_u(int32(uint32(l0)>>4)))%64))&(b1^-1) == 0 {
		goto g
	}
L:
	bL = *(*int32)(unsafe.Add(a, _consts[151]))
	bM = 1
	*(*uint8)(unsafe.Add(a, uint32(bL+int32(uint32(l0)>>9)))) = uint8(bM)
g:
	return b
t:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[77]))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(Z<<1)+uint32(_consts[13]))))
	z = Z * 12
	q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14])))
	aW = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[15])))
	if uint32(aW) <= uint32(q) {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[14]))) = q + aa
	aX = *(*int32)(unsafe.Add(a, _consts[16]))
	aY = 250
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(q)>>4)))) = uint8(aY)
	b = q
	goto c
N:
	b = Y
	goto c
O:
	aS = 0
	aT = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aT
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	bU = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bU) >> 20)
	aU = *(*int32)(unsafe.Add(a, _consts[80]))
	aV = Fn3688(m, aU, 33562026, d)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14]))) = p + X
	aR = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(aR+int32(uint32(p)>>4)))) = uint8(W)
	Y = p
	goto h
u:
	aN = 0
	bQ = *(*int64)(unsafe.Add(a, _consts[81]))
	bR = *(*int64)(unsafe.Add(a, _consts[82]))
	ar = bQ + bR
	O = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bS = *(*int64)(unsafe.Add(a, _consts[84]))
	if bS < 51 {
		Q = O
		goto Q
	}
	bT = *(*int64)(unsafe.Add(a, _consts[85]))
	as = bT << 1
	at = 134217728
	if as < at {
		goto R
	}
	P = at
S:
	if O < P {
		goto T
	}
	au = O
U:
	Q = au
Q:
	av = 134217728
	aw = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(aw) < uint64(av) {
		goto V
	}
	u = 0
W:
	ax = 1048576
	if uint64(ax) < uint64(u) {
		goto X
	}
	ay = ax
Y:
	if uint64(u) < uint64(Q) {
		goto Z
	}
	az = Q
aa:
	if ar < az {
		goto ab
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, ar)
	a = m.M
ab:
	if uint32(i) < 8193 {
		goto ac
	}
	aO = Fn3738(m, i, W)
	a = m.M
	Y = aO
	goto h
R:
	P = as
	goto S
T:
	au = P
	goto U
V:
	u = int64(uint64(av-aw) >> 2)
	goto W
X:
	ay = u
	goto Y
Z:
	az = ay
	goto aa
ac:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[77]))))
	aP = Fn3736(m, x)
	a = m.M
	if aP == 0 {
		goto O
	}
	X = int32(*(*uint16)(unsafe.Add(a, uint32(x<<1)+uint32(_consts[13]))))
	y = x * 12
	p = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[14])))
	aQ = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[15])))
	if uint32(aQ) <= uint32(p) {
		i = X
		goto d
	}
	goto P
M:
	ab = 250
	aZ = m.G0
	e = aZ - 32
	m.G0 = e
	j = aa
i:
	a0 = *(*int32)(unsafe.Add(a, _consts[76]))
	if a0 != 0 {
		goto ad
	}
	Fn3718(m)
	a = m.M
	goto i
ae:
	b = ad
	goto c
af:
	a6 = 0
	a7 = *(*int32)(unsafe.Add(a, _consts[78]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a7
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	bZ = *(*int64)(unsafe.Add(a, _consts[79]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bZ) >> 20)
	a8 = *(*int32)(unsafe.Add(a, _consts[80]))
	a9 = Fn3688(m, a8, 33562026, e)
	a = m.M
	Fn2099(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = e + 32
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14]))) = r + ac
	a5 = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(a5+int32(uint32(r)>>4)))) = uint8(ab)
	ad = r
	goto j
ad:
	a1 = 0
	bV = *(*int64)(unsafe.Add(a, _consts[81]))
	bW = *(*int64)(unsafe.Add(a, _consts[82]))
	aA = bV + bW
	R = int64(*(*uint32)(unsafe.Add(a, _consts[83])))
	bX = *(*int64)(unsafe.Add(a, _consts[84]))
	if bX < 51 {
		T = R
		goto ah
	}
	bY = *(*int64)(unsafe.Add(a, _consts[85]))
	aB = bY << 1
	aC = 134217728
	if aB < aC {
		goto ai
	}
	S = aC
aj:
	if R < S {
		goto ak
	}
	aD = R
al:
	T = aD
ah:
	aE = 134217728
	aF = int64(*(*uint32)(unsafe.Add(a, _consts[78])))
	if uint64(aF) < uint64(aE) {
		goto am
	}
	v = 0
an:
	aG = 1048576
	if uint64(aG) < uint64(v) {
		goto ao
	}
	aH = aG
ap:
	if uint64(v) < uint64(T) {
		goto aq
	}
	aI = T
ar:
	if aA < aI {
		goto as
	}
	*(*int64)(unsafe.Add(a, _consts[81])) = 0
	Fn3737(m, aA)
	a = m.M
as:
	if uint32(j) < 8193 {
		goto at
	}
	a2 = Fn3738(m, j, ab)
	a = m.M
	ad = a2
	goto j
ai:
	S = aB
	goto aj
ak:
	aD = S
	goto al
am:
	v = int64(uint64(aE-aF) >> 2)
	goto an
ao:
	aH = v
	goto ap
aq:
	aI = aH
	goto ar
at:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[77]))))
	a3 = Fn3736(m, A)
	a = m.M
	if a3 == 0 {
		goto af
	}
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[13]))))
	B = A * 12
	r = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[14])))
	a4 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[15])))
	if uint32(a4) <= uint32(r) {
		j = ac
		goto i
	}
	goto ag
y:
	bh = *(*int32)(unsafe.Add(a, _consts[145]))
	bi = *(*int32)(unsafe.Add(a, uint32(bh+E*12)+8))
	s = bi << 13
	goto e
x:
	bf = *(*int32)(unsafe.Add(a, _consts[145]))
	bg = int32(*(*uint16)(unsafe.Add(a, uint32(bf+E*12))))
	s = bg
	goto e
z:
	ae = s
	goto A
B:
	c = 0
	goto C
k:
	bu = 0
	bv = *(*int32)(unsafe.Add(a, _consts[16]))
	bw = 250
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(b)>>4)))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, _consts[76]))
	g = bx
	goto b
E:
	if b&8191 != 0 {
		g = l
		goto b
	}
	goto k
D:
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[145]))
	G = bp + F*12
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(G)+2)))
	if bq&8 == bo {
		ag = F
		goto au
	}
	br = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ag = br
au:
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	bt = base.I32_rem_u_s(b-ag<<13, bs)
	if bt == 0 {
		goto k
	}
	g = l
	goto b
l:
	bG = *(*int32)(unsafe.Add(a, _consts[16]))
	bH = 254
	*(*uint8)(unsafe.Add(a, uint32(bG+int32(uint32(c)>>4)))) = uint8(bH)
	goto a
G:
	if c&8191 != 0 {
		goto a
	}
	goto l
F:
	bA = 0
	bB = *(*int32)(unsafe.Add(a, _consts[145]))
	I = bB + H*12
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	if bC&8 == bA {
		ah = H
		goto av
	}
	bD = *(*int32)(unsafe.Add(a, uint32(I)+8))
	ah = bD
av:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	bF = base.I32_rem_u_s(c-ah<<13, bE)
	if bF == 0 {
		goto l
	}
	goto a
H:
	aj = int32(uint32(f) >> 3)
	goto I
J:
	ak = aj
	goto K
}
func Fn3829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, I, d, J, K, L, N, O, P, q, b, g, Q, r, s, h int32
	var R, S, T, i, t, j, u, v, w, k, e, U, l, V, W, X int32
	var x, y, Y, z, A, Z, aa, ab, B, ac, ad, n, ae, af, ag, o int32
	var ah, ai, C, aj, ak, al int32
	var am, D, E, F, G, H, p, an, ao, ap int64
	var c float64
	_, _ = I, Q
	f = int32(*(*uint16)(unsafe.Add(a, _consts[152])))
	I = 24
	d = *(*int32)(unsafe.Add(a, _consts[153]))
	J = *(*int32)(unsafe.Add(a, _consts[154]))
	if uint32(J) <= uint32(d) {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[153])) = d + f
	K = *(*int32)(unsafe.Add(a, _consts[16]))
	L = -2
	*(*uint8)(unsafe.Add(a, uint32(K+int32(uint32(d)>>4)))) = uint8(L)
	if f == 0 {
		q = d
		goto c
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, O+d, N, f)
	b = d
h:
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+116)))
	*(*int64)(unsafe.Add(a, uint32(b+g))) = am
	c = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	E = D + -1
	if 3 < uint64(E) {
		goto b
	}
	switch base.I32_wrap_i64(E) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto i
	}
	F = base.I64_reinterpret_f64(c)
	if 18444492273895866367 < uint64(F) {
		goto j
	}
	G = F
k:
	k = g
	p = G
d:
	e = k + b
	U = 11
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l2
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = -2251799813685248
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = p
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*uint8)(unsafe.Add(a, uint32(V+b)+33)) = uint8(l)
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	an = *(*int64)(unsafe.Add(a, _consts[90]))
	*(*int64)(unsafe.Add(a, uint32(W+b)+40)) = an
	if b == l {
		goto a
	}
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[76]))
	if x == X {
		goto a
	}
	y = int32(uint32(b) >> 4)
	if uint32(b) < uint32(x) {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, _consts[137]))
	z = int32(uint32(b) >> 5)
	A = Y + z&134217472 + z&224
	ao = *(*int64)(unsafe.Add(a, uint32(A)))
	ap = *(*int64)(unsafe.Add(a, uint32(A)+16))
	if ao&(int64(1)<<(uint(base.I64_extend_i32_u(y))%64))&(ap^-1) == 0 {
		goto m
	}
l:
	Z = *(*int32)(unsafe.Add(a, _consts[151]))
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(Z+int32(uint32(b)>>9)))) = uint8(aa)
m:
	ab = *(*int32)(unsafe.Add(a, _consts[16]))
	B = ab + y
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	switch ac + -246 {
	case 0, 2:
		goto a
	default:
	}
	ad = *(*int32)(unsafe.Add(a, _consts[140]))
	n = int32(uint32(b) >> 13)
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+n))))
	switch ae + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	return b
c:
	b = q
	goto h
g:
	P = Fn3716(m, f, 0)
	a = m.M
	q = P
	goto c
b:
	k = g
	p = D<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(c)) | -2251799813685248
	goto d
i:
	if base.F64_ge(c, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(c, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	if base.F64_ge(c, float64(2.251799813685248e+15)) == 0 {
		goto e
	}
	if base.F64_lt(c, float64(2.251804108652544e+15)) == 0 {
		goto e
	}
	v = base.I32_trunc_sat_f64_u(base.F64_add(c, float64(-2.251799813685248e+15)))
	w = g
q:
	k = w
	p = base.I64_extend_i32_u(v) | -2212217395085312
	goto d
j:
	G = 9221120237041090560
	goto k
e:
	Q = 0
	r = 4
	s = int32(*(*uint16)(unsafe.Add(a, _consts[13])))
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	R = *(*int32)(unsafe.Add(a, _consts[15]))
	if uint32(R) <= uint32(h) {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[14])) = h + s
	S = *(*int32)(unsafe.Add(a, _consts[16]))
	*(*uint8)(unsafe.Add(a, uint32(S+int32(uint32(h)>>4)))) = uint8(r)
	i = h
s:
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	j = i + t
	H = base.I64_trunc_sat_f64_u(base.F64_abs(c))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = H
	*(*int32)(unsafe.Add(a, uint32(j))) = base.F64_lt(c, float64(0))
	if uint64(H) < 4294967296 {
		goto t
	}
	u = 2
u:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = u
	v = i
	w = t
	goto q
r:
	T = Fn3716(m, s, r)
	a = m.M
	i = T
	goto s
t:
	u = 1
	goto u
f:
	al = 248
	*(*uint8)(unsafe.Add(a, uint32(B))) = uint8(al)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto f
n:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[145]))
	o = ag + n*12
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	if ah&8 == af {
		C = n
		goto v
	}
	ai = *(*int32)(unsafe.Add(a, uint32(o)+8))
	C = ai
v:
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	ak = base.I32_rem_u_s(b-C<<13, aj)
	if ak == 0 {
		goto f
	}
	goto a
	goto a
}
func Fn3860(m *base.Module, l0 float64) float64 {
	h := m.M
	var b, n, i, j int64
	var o, a, p, d, q, r, s, e, f, k, x, t, u, y, z, A float64
	var c, v, l float64
	var g, w int32
	b = base.I64_reinterpret_f64(l0)
	if 854320534781951 < uint64(b+-4606619468846596096) {
		goto c
	}
	if b != 4607182418800017408 {
		goto d
	}
	return float64(0)
b:
	j = i + -4604367669032910848
	g = base.I32_wrap_i64(int64(uint64(j)>>45)) & 127 << 4
	x = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[155])))
	w = 20
	t = base.F64_convert_i32_s(base.I32_wrap_i64(int64(uint64(j)>>52)) << (uint(w) % 32) >> (uint(w) % 32))
	u = base.F64_add(x, base.F64_mul(t, float64(0.6931471805598903)))
	y = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[156])))
	z = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[157])))
	A = *(*float64)(unsafe.Add(h, uint32(g)+uint32(_consts[158])))
	c = base.F64_mul(y, base.F64_sub(base.F64_sub(base.F64_reinterpret_i64(i-j&-4503599627370496), z), A))
	v = base.F64_add(u, c)
	l = base.F64_mul(c, c)
	return base.F64_add(v, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(t, float64(5.497923018708371e-14)), base.F64_add(c, base.F64_sub(u, v))), base.F64_mul(l, float64(-0.5000000000000001))), base.F64_mul(base.F64_mul(c, l), base.F64_add(base.F64_add(base.F64_mul(c, float64(-0.2499999999622955)), float64(0.33333333331825593)), base.F64_mul(l, base.F64_add(base.F64_mul(c, float64(-0.16667054827627667)), float64(0.20000304511814496)))))))
a:
	return k
d:
	a = base.F64_add(l0, float64(-1))
	p = base.F64_mul(a, float64(1.34217728e+08))
	d = base.F64_sub(base.F64_add(a, p), p)
	q = float64(-0.5)
	r = base.F64_mul(base.F64_mul(d, d), q)
	s = base.F64_add(a, r)
	e = base.F64_mul(a, a)
	f = base.F64_mul(a, e)
	k = base.F64_add(s, base.F64_add(base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.24999999999998432)), float64(0.3333333333333352)), base.F64_mul(e, float64(0.19999999999320328))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(0.14285715076560868)), float64(-0.16666666669929706)), base.F64_mul(e, float64(-0.12499997863982555))), base.F64_mul(f, base.F64_add(base.F64_add(base.F64_add(base.F64_mul(a, float64(-0.10000486757818193)), float64(0.11110712032936046)), base.F64_mul(e, float64(0.09181994006195467))), base.F64_mul(f, float64(-0.08328363062289341)))))))), base.F64_add(base.F64_add(r, base.F64_sub(a, s)), base.F64_mul(base.F64_add(a, d), base.F64_mul(base.F64_sub(a, d), q)))))
	goto a
c:
	if 9232379236109516800 <= uint64(b+-9218868437227405312) {
		i = b
		goto b
	}
	if base.F64_ne(l0, float64(0)) == 0 {
		return math.Float64frombits(uint64(0xfff0000000000000))
	}
	if b == 9218868437227405312 {
		return l0
	}
	o = math.Float64frombits(uint64(0x7ff8000000000000))
	if b < 0 {
		k = o
		goto a
	}
	n = 9218868437227405312
	if b&n == n {
		k = o
		goto a
	}
	i = base.I64_reinterpret_f64(base.F64_mul(l0, float64(4.503599627370496e+15))) + -234187180623265792
	goto b
}
