package p300

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p299"
	"unsafe"
)

func Fn4217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2651784)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104352, 7)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2651856)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2678352)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102128, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2678424)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2646816)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104712, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2646888)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4263(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2632992)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99800, 20)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2633064)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2627520)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98904, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2627592)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2688504)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 105712, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2688576)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4408(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2658408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102832, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2658480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2668776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107792, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2668848)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2629896)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99304, 13)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2629968)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2671656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108672, 29)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2671728)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4581(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2686560)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103248, 24)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2686632)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2631192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99632, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2631264)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2624136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 97848, 23)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2624208)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4674(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2674896)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 109312, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2674968)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2680296)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101840, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2680368)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4763(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2627088)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98800, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2627160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4764(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2681160)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110368, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2681232)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4810(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2676840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107840, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2676912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4860(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2632776)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100192, 13)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2632848)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4861(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2649840)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104320, 22)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2649912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2628168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 97536, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2628240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4911(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2681808)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110064, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2681880)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2633856)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100624, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2633928)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn4961(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2659056)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103216, 24)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2659128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2656680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102032, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2656752)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2630544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99456, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2630616)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2682240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110040, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2682312)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2657760)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 106168, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2657832)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2649192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104392, 18)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2649264)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2656464)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103096, 20)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2656536)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2634936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98472, 16)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2635008)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2659920)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102472, 24)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2659992)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5258(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2648328)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103536, 26)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2648400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2677920)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108488, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2677992)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5312(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2667912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107648, 12)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2667984)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5357(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2635800)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100944, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2635872)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2683536)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107224, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2683608)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2638824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101552, 22)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2638896)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn5457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2682024)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110136, 11)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2682096)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2669424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108240, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2669496)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2673168)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 109024, 11)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2673240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2636232)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100168, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2636304)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2659704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103016, 25)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2659776)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2628384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99064, 9)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2628456)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6199(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2623920)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 97792, 19)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2623992)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2659272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100248, 10)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2659344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2676192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102624, 19)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2676264)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2657976)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103120, 20)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2658048)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6314(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2628600)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98992, 16)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2628672)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2677488)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 109720, 19)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2677560)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6699(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2639472)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101704, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2639544)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2679000)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108072, 21)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2679072)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2683752)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101768, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2683824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2649624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 105000, 18)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2649696)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2672088)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108800, 14)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2672160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2662944)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103504, 23)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2663016)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6828(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2650272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 105048, 13)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2650344)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6882(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2669208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108184, 26)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2669280)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6883(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2678568)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107864, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2678640)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6932(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2657328)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98512, 12)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2657400)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2654088)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102880, 19)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2654160)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2633208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100032, 17)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2633280)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2649408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102224, 10)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2649480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2648112)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104904, 20)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2648184)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7029(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2685264)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101816, 15)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2685336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2631696)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100104, 12)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2631768)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn7141(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, f, A, B, C int32
	var c, g, D, E, h, i, F, G, H, I, J, K, j, k, L, N int64
	var l, n, O, d, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac int64
	var o, p, ad, e, q, ae float64
	r = m.G0
	b = r - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+336)) < 131073 {
		goto d
	}
	Fn8678(m, b+336)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto b
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(g+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l4)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
f:
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = I
	Fn10157(m, b+320, b+192, 97528, 2640408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102760, 4)
	a = m.M
	if x != 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if y == 0 {
		goto h
	}
	j = 2
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = N
	Fn10004(m, l0, b+48, b+32)
	a = m.M
a:
	m.G0 = b + 2384
	return
b:
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if v == 0 {
		goto i
	}
	h = 2
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	F = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto a
e:
	if g == 0 {
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = E
	u = Fn10003(m, b+208)
	a = m.M
	if u != 0 {
		goto f
	}
	goto c
i:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
g:
	l = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if base.B2i32(l == 0) == 0 {
		goto j
	}
	e = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = e
	q = float64(0)
	if base.F64_gt(e, q)|base.F64_lt(e, q) != 0 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	f = z + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = ae
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = O
	Fn10157(m, b+288, b+160, 6328, 2640480)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9876(m, b+240, b+144, b+128, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = W
l:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if C == 0 {
		goto m
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn10004(m, l0, b+80, b+64)
	a = m.M
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
j:
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	e = base.F64_convert_i32_u(base.B2i32(l == 7) & base.B2i32(base.I32_trunc_sat_f64_u(ad) == 0))
	goto k
m:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto a
}
func Fn9908(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, u, v, w, x int32
	var c, y, z, d, A, B, C, D, E, F, G, H, I, J, e, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag int64
	var f, g, h, i float64
	j = m.G0
	b = j - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(k-(b+320)) < 131073 {
		goto e
	}
	Fn8678(m, b+320)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch n + -11 {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn10157(m, b+272, b+32, 1236608, 6360584)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9881(m, l0, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	m.G0 = b + 2368
	return
a:
	return
g:
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto f
b:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn8949(m, b+304, b+48)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
h:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto f
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn8891(m, b+304, b+144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
j:
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	Fn8778(m, b+240, b+224)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(e+-1) {
		goto k
	}
	h = *(*float64)(unsafe.Add(a, uint32(b)+240))
	i = float64(0)
	if base.F64_gt(h, i)|base.F64_lt(h, i) == 1 {
		goto d
	}
	goto c
i:
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	Fn8778(m, b+256, b+128)
	a = m.M
	d = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(d+-1) {
		goto l
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+256))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) != 1 {
		goto b
	}
m:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = D
	Fn10157(m, b+288, b+96, 1236608, 6354824)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	Fn9881(m, b+304, b+80, b+64)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto g
l:
	if d == 0 {
		goto b
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	o = Fn10003(m, b+112)
	a = m.M
	if o == 0 {
		goto b
	}
	goto m
d:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	Fn10157(m, b+288, b+192, 1236608, 6354896)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	Fn9881(m, b+304, b+176, b+160)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto h
k:
	if e == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	r = Fn10003(m, b+208)
	a = m.M
	if r == 0 {
		goto c
	}
	goto d
	goto d
}
