package p297

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p296"
	"math"
	"unsafe"
)

func Fn20(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn21(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn67(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn68(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2678784)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107888, 15)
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
	Fn10157(m, b+288, b+160, 6328, 2678856)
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
func Fn112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2675760)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107368, 28)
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
	Fn10157(m, b+288, b+160, 6328, 2675832)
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
func Fn162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn396(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var u, a, v, w, x, y, z, A, B, C, D, E, F, G int32
	var d, i, j, H, I, J, K, k, l, L, N, e, f, O, P, n int64
	var o, Q, R, p, S, T, U, V, q, c, W, X, Y, Z, aa, ab int64
	var ac, r int64
	var g, h, s, t float64
	u = m.G0
	a = u - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+432)) < 131073 {
		goto d
	}
	Fn8678(m, a+432)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	i = 4684092157651320832
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = d
	H = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = I
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = i
	Fn9900(m, a+416, a+240, a+224)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = J
	K = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = K
	Fn10157(m, a+400, a+208, 592104, 4541712)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	k = -4616189618054758400
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = k
	l = 1
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = l
	L = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = N
	Fn9940(m, a+320, a+192, a+176)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if e == 0 {
		goto f
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+320))
	if e != 7 {
		f = e
		h = g
		goto e
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		f = e
		h = g
		goto e
	}
f:
	f = 7
	h = float64(0)
e:
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = f
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = h
	O = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = P
	Fn10157(m, a+320, a+160, 105456, 4541784)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	o = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = n
	Q = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	Fn9881(m, a+288, a+144, a+128)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(p+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+288))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto b
	}
c:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	m.G0 = a + 2480
	return
a:
	return
b:
	U = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	Fn10157(m, a+368, a+96, 592120, 4541856)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(b, _consts[2]))
	F = Fn10113(m, E+7701, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(F)
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = c
	W = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	Fn4515(m, a+320, a+80, l1, a+64, a+48, a+32, a+16, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto c
g:
	if p == 0 {
		goto c
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = T
	C = Fn10003(m, a+112)
	b = m.M
	if C == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn532(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, l, c, e, A, f, i, B, n, o, p, C, q int32
	var g, D, h, j, E, r, s, t, F, G, H, u, I, J int32
	var d, K, L, N, O, P, Q, R, S, T, U, k, V, v, W, X int64
	var w, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq float64
	x = m.G0
	b = x - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(y-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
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
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	am = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 7 {
		goto e
	}
	e = l
f:
	if e == 0 {
		f = l
		goto g
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = A
g:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[3])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + B
	o = i & 65535
	p = o << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	an = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = an
h:
	P = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	q = 0
	ao = *(*float64)(unsafe.Add(a, uint32(l2)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if R == 7 {
		goto i
	}
	g = q
j:
	if g == 0 {
		h = q
		goto k
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = D
k:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[4])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + E
	s = j & 65535
	t = s << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	ap = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ap
l:
	k = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = k
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = V
	if base.I32_wrap_i64(k) != 4 {
		goto m
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	w = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	Fn9070(m, b+208, 1, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
n:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9870(m, b+192, b+64, b+48, b+32)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto o
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn10004(m, l0, b+16, b)
	a = m.M
p:
	m.G0 = b + 2304
	return
a:
	return
e:
	e = base.I32_trunc_sat_f64_u(am)
	goto f
c:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9162(m, b+176, b+144, 455704, 4164144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto h
i:
	g = base.I32_trunc_sat_f64_u(ao)
	goto j
d:
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn9162(m, b+176, b+128, 130592, 4164216)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto l
m:
	if k == 1 {
		u = b + 224
		goto q
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn9067(m, b+176, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = b + 176
q:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	aq = *(*float64)(unsafe.Add(a, uint32(u)))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(aq, float64(-1))
	goto n
o:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto p
}
func Fn1244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, j, c, d, C, e, h, D, k, l, n, E, F int32
	var G, H, o, f, I, g, i, J, p, q, r, K, L, N int32
	var s, O, P, Q, R, S, T, t, u, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae, af, ag, ah, v, w, x, y, ai, aj, ak, al, am int64
	var an int64
	var ao, ap, aq, ar float64
	z = m.G0
	b = z - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(A-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)))
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Q == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[5])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + D
	l = h & 65535
	n = l << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	ap = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ap
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = t
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	Fn9870(m, b+256, b+160, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if G == 0 {
		goto j
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	Fn9166(m, b+240, b+112, 133880, b+96, 2961096, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ad
	o = 0
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto k
	}
	f = o
l:
	if f == 0 {
		g = o
		goto m
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = I
m:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[6])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + J
	q = i & 65535
	r = q << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	ar = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ar
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = x
	y = 4687638082650898432
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	ak = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	am = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2320
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ao)
	goto g
c:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = T
	Fn9162(m, b+208, b+176, 244376, 2961024)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = base.I32_trunc_sat_f64_u(aq)
	goto l
d:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn9162(m, b+208, b+80, 244400, 2961168)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn1545(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, b, w, x, f, d, c, y, g, z, A, B, h, C, i, D int32
	var E, F, G, H, I int32
	var j, k, l, n, J, K, L, N, O, P, Q, R, S, T, U, V int64
	var o, p, q, e, r, s, W, X, Y, Z, aa, ab, ac, t, ad, ae int64
	var af, ag, u int64
	var ah, ai, aj, ak, al float64
	v = m.G0
	b = v - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	d = Fn10114(m, l1, 2)
	a = m.M
	c = f + d
	ah = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ah
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto c
	}
	Fn10056(m, d)
	a = m.M
c:
	ai = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ai
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto d
	}
	Fn10056(m, d)
	a = m.M
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	g = f + y
	aj = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[7])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aj
	n = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[8]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	J = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	Fn10157(m, b+304, b+208, 127168, 5627472)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn9876(m, b+288, b+192, b+176, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	h = f + B
	T = int64(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = T
	ak = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ak
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Fn10157(m, b+272, b+128, 721928, 5627544)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = o
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	D = Fn10113(m, i+6352, d)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = q
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = e
	r = 4691882197534113792
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = r
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(D)
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9933(m, b+224, b+112, b+96, b+80, b+64, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	Fn10157(m, b+224, b+32, 721928, 5627904)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = al
	G = Fn10113(m, i+6354, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(G)
	if base.I32_wrap_i64(t) != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9166(m, b+288, b+16, 244040, b, 5628696, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	u = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = b + 2384
	return
}
func Fn2102(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, e, x, g, y, z, A, B, h, C, D, i, E int32
	var F, G int32
	var c, H, I, J, K, L, f, j, d, k, l, N, O, P, Q, n int64
	var o, R, S, T, U, V, W, X, Y, p, Z, aa, ab, ac, ad, ae int64
	var af, q, r, ag, ah, ai int64
	var aj, ak, al, s, t float64
	u = m.G0
	a = u - 2368
	m.G0 = a
	if 33030144 <= uint32(a+320) {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+320)) < 131073 {
		goto c
	}
	Fn8678(m, a+320)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	e = base.I32_wrap_i64(H)
	if uint32(e+-80) < 12 {
		d = c
		goto b
	}
	if e == 72 {
		d = 0
		goto b
	}
	if e == 195 {
		d = 0
		goto b
	}
	I = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = J
	Fn9115(m, a+304, a+176)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = L
	Fn10116(m, a+160)
	b = m.M
	aj = *(*float64)(unsafe.Add(b, uint32(a)+304))
	g = base.I32_trunc_sat_f64_u(aj)
	f = *(*int64)(unsafe.Add(b, uint32(a)+312))
	j = f & 4294967295
	if j != 0 {
		goto d
	}
	if g != 0 {
		goto d
	}
	d = f
b:
	k = 1
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = k
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = l
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = k
	Fn9878(m, a+272, a+112, a+96)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Q
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	o = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = o
	R = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	S = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	Fn9878(m, a+208, a+80, a+64)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	p = d
e:
	if p != 0 {
		goto f
	}
	if h == 0 {
		goto g
	}
f:
	Fn10117(m)
	b = m.M
	Z = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
	Fn9116(m, a+208, a+48)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
g:
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	i = D + l1
	ab = int64(*(*uint8)(unsafe.Add(b, uint32(i)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ab
	ak = *(*float64)(unsafe.Add(b, uint32(i)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = ak
	E = *(*int32)(unsafe.Add(b, uint32(a)+296))
	if E != 1 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = ad
i:
	q = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = q
	r = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = r
	ag = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ah
	*(*int64)(unsafe.Add(b, uint32(a))) = r
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = q
	Fn9879(m, a+208, a+16, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+216))
	al = *(*float64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	if base.F64_eq(al, float64(-1)) != 0 {
		goto j
	}
	s = float64(0)
k:
	if ai == 1 {
		goto l
	}
	t = float64(0)
m:
	*(*float64)(unsafe.Add(b, uint32(l0))) = t
	m.G0 = a + 2368
	return
a:
	return
d:
	T = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = U
	Fn9207(m, a+272, a+144)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Y
	Fn9207(m, a+208, a+128)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	h = base.B2i32(j == 0) | base.B2i32(g != 0)
	p = f
	goto e
h:
	ae = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	Fn9062(m, a+208, a+32)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto i
j:
	s = float64(1)
	goto k
l:
	t = s
	goto m
}
func Fn2259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, h, e, d, i, j, B, C, D, k, E, F, G int32
	var H, I, J int32
	var K, L, N, O float64
	var l, P, f, n, c, o, p, q, Q, R, r, s, S, t, u, g int64
	var v, w, x, T, U, V, W, X, Y int64
	y = m.G0
	b = y - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn10114(m, l1, 2)
	a = m.M
	d = h + e
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	j = h + i
	K = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(i)
	l = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = l
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Fn10157(m, b+336, b+192, 129072, 2726304)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	n = 4681760093488807936
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	c = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	o = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	p = 4681747998860902400
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	q = 4681474770221400064
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn9924(m, b+320, b+176, b+160, b+144, b+128, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+320))
	r = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = L
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	k = h + D
	N = *(*float64)(unsafe.Add(a, uint32(k)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = N
	s = int64(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn10157(m, b+320, b+80, 129072, 2726376)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = u
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	v = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = t
	Fn9870(m, b+320, b+64, b+48, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	O = *(*float64)(unsafe.Add(a, uint32(b)+320))
	x = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(x)
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = O
	if uint32(base.I32_wrap_i64(x)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = Fn10113(m, H+443, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(I)
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if J == G {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = W
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2432
	return
a:
	return
e:
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Y
	goto f
}
func Fn2321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, t, u, v, w, x, y, z, A, B, d, C, D int32
	var E, F int32
	var c, e, G, H, I, J, K, L, N, O, f, g, h, i, P, Q int64
	var j, R, S, T, k, l, U, V, W, X, Y, Z, aa, ab, ac, ad int64
	var ae, af, n int64
	var o, p, ag float64
	q = m.G0
	b = q - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(r-(b+384)) < 131073 {
		goto c
	}
	Fn8678(m, b+384)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(e+-1) {
		goto e
	}
	o = *(*float64)(unsafe.Add(a, uint32(l3)))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto d
	}
b:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	d = B + l1
	ag = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ag
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn10157(m, b+336, b+128, 376, 3637464)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn8763(m, b+288, b+112)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	l = 4687670243366010880
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = k
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9218(m, b+320, b+96, b+80, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	Fn9876(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
f:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 2432
	return
a:
	return
d:
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	Fn10157(m, b+368, b+224, 97528, 3637248)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = L
	v = Fn10129(m, b+208, 98296, 11)
	a = m.M
	if v == 0 {
		goto b
	}
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	Fn10157(m, b+352, b+192, 98312, 3637320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	g = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	x = Fn10129(m, b+176, 102648, 10)
	a = m.M
	if x == 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if y == 0 {
		goto g
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = h
	i = 4681986043128315904
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Fn9166(m, b+352, b+160, 98312, b+144, 3637392, 1)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto f
e:
	if e == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	t = Fn10003(m, b+240)
	a = m.M
	if t == 0 {
		goto b
	}
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2447(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var n, a, o, p, q, r, s, t, i, u, v, w, x, y, z int32
	var c, A, B, C, D, E, F, G, H, I, J, K, L, N, O, P int64
	var Q, R, S, T, U, d, V, W, X, Y, Z, e, aa, ab, ac, ad int64
	var j, k, f, l, ae, af int64
	var ag, g, ah, h float64
	n = m.G0
	a = n - 2432
	m.G0 = a
	if 33030144 <= uint32(a+368) {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(o-(a+368)) < 131073 {
		goto b
	}
	Fn8678(m, a+368)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = c
	A = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = A
	B = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = B
	Fn10157(m, a+352, a+144, 183536, 6019296)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = D
	Fn10157(m, a+336, a+128, 593888, 6019368)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if E&4294967167 != 67 {
		goto e
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+2416)) = G
f:
	J = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = K
	t = *(*int32)(unsafe.Add(b, _consts[1]))
	i = t + l1
	L = int64(*(*uint8)(unsafe.Add(b, uint32(i)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = L
	ag = *(*float64)(unsafe.Add(b, uint32(i)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+304)) = ag
	N = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	Fn10157(m, a+288, a+96, 183536, 6019440)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Q
	Fn10157(m, a+272, a+80, 593888, 6019512)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	Fn9900(m, a+2416, a+64, a+48)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	if d == 0 {
		goto g
	}
	g = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	if d != 7 {
		e = d
		h = g
		goto c
	}
	if base.I32_trunc_sat_f64_u(g) != 0 {
		e = d
		h = g
		goto c
	}
g:
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	Fn10157(m, a+256, a+32, 183536, 6019584)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Fn10157(m, a+2416, a+16, 593888, 6019656)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	ah = *(*float64)(unsafe.Add(b, uint32(a)+2416))
	e = Z
	h = ah
c:
	*(*float64)(unsafe.Add(b, uint32(a)+2416)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+2424)) = e
	if e&4294967167 != 67 {
		goto h
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ab
d:
	j = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = f
	l = 0
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = l
	ae = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = af
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = 4676634170280116224
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = l
	Fn10143(m, l0, 5, a+160)
	b = m.M
	m.G0 = a + 2432
	return
a:
	return
e:
	H = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = I
	Fn9072(m, a+2416, a+112)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto f
h:
	ac = *(*int64)(unsafe.Add(b, uint32(a)+2424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+2416))
	*(*int64)(unsafe.Add(b, uint32(a))) = ad
	Fn9072(m, a+240, a)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2582(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, H, o, d, c, I, g, j, J, p, q, r, s int32
	var K, L, N, h, k, O, t, u, v, w, P, Q int32
	var x, y, e, z, i, A, R, S, T, U, B, C, f, D, l, V int64
	var W, X, Y, Z, aa, ab int64
	var n, ac, ad float64
	E = m.G0
	b = E - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(F-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	x = 4680779329116831744
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = x
	y = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = y
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	z = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	n = *(*float64)(unsafe.Add(a, uint32(l1)))
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	Fn9127(m, b+256, b+144, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	if base.I32_wrap_i64(i) == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = n
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	if i == 7 {
		goto h
	}
	c = o
i:
	if c == 0 {
		g = o
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	g = I
j:
	if g == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[11])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	J = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	p = d + J
	q = j & 65535
	r = 3
	s = q << (uint(r) % 32)
	ac = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(p+s+j&65528)+8)) = ac
	*(*uint8)(unsafe.Add(a, uint32(p+q+s&524224))) = uint8(A)
	if uint32(base.I32_wrap_i64(A)) < uint32(r) {
		goto e
	}
	Fn10056(m, c)
	a = m.M
e:
	B = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = B
	C = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = C
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	D = 7
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	Fn9121(m, b+2336, b+64, b+48, b+32)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	V = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = n
	if c != 0 {
		goto k
	}
	h = 0
l:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[12])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+c)+12))
	t = d + O
	u = k & 65535
	v = 3
	w = u << (uint(v) % 32)
	ad = *(*float64)(unsafe.Add(a, uint32(b)+256))
	*(*float64)(unsafe.Add(a, uint32(t+w+k&65528)+8)) = ad
	*(*uint8)(unsafe.Add(a, uint32(t+u+w&524224))) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < uint32(v) {
		goto b
	}
	Fn10056(m, c)
	a = m.M
b:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 2352
	return
a:
	return
g:
	Fn10017(m, 42, 96824)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	c = base.I32_trunc_sat_f64_u(n)
	goto i
d:
	R = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	Fn9166(m, b+2336, b+96, 440760, b+80, 5776728, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto e
k:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+c)+6)))
	h = N
	goto l
f:
	W = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9166(m, b+2336, b+16, 726568, b, 5776800, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2642(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var w, a, x, y, d, c, z, A, B, C, e, D, E, F, G, H int32
	var I, J, K, L, N int32
	var f, O float64
	var g, P, h, i, Q, R, S, T, j, k, l, U, V, W, n, o int64
	var p, X, Y, Z, q, r, s, aa, ab, ac, t, u, v, ad, ae, af int64
	var ag int64
	w = m.G0
	a = w - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto b
	}
	x = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(x-(a+448)) < 131073 {
		goto b
	}
	Fn8678(m, a+448)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(b, _consts[2]))
	c = Fn10114(m, l1, 1)
	b = m.M
	z = Fn10113(m, d+8191, c)
	b = m.M
	f = base.F64_convert_i32_u(z)
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = f
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	P = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn10157(m, a+416, a+240, 376, 6124848)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(b, _consts[1]))
	e = c + C
	D = 6
	*(*uint8)(unsafe.Add(b, uint32(e)+16)) = uint8(D)
	*(*float64)(unsafe.Add(b, uint32(e)+8)) = f
	Fn10056(m, c)
	b = m.M
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = h
	i = 4645322278144311296
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	Q = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = T
	Fn9136(m, a+384, a+224, a+208, a+192, B)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = Fn10113(m, d+8192, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+352)) = base.F64_convert_i32_u(F)
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	k = 4694122864792567808
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = k
	l = 6
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = l
	U = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = W
	Fn9430(m, a+384, a+176, a+160, a+144)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = Fn10113(m, d+8193, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(H)
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = n
	o = 4694123070950998016
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = o
	p = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = p
	X = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Z
	Fn9430(m, a+384, a+128, a+112, a+96)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = Fn10113(m, d+8194, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(J)
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = q
	r = 4695947573058338816
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = s
	aa = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	Fn9430(m, a+384, a+80, a+64, a+48)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = Fn10113(m, d+8196, c)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+256)) = base.F64_convert_i32_u(L)
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = t
	u = 4691573784522522624
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = u
	v = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = v
	ad = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = af
	Fn9430(m, a+384, a+32, a+16, a)
	b = m.M
	N = m.ExcPending
	if N == 0 {
		ag = int64(*(*uint8)(unsafe.Add(b, uint32(e)+16)))
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ag
		O = *(*float64)(unsafe.Add(b, uint32(e)+8))
		*(*float64)(unsafe.Add(b, uint32(l0))) = O
		m.G0 = a + 2496
		return
	}
a:
	return
}
func Fn2775(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, j, c, d, B, e, h, C, k, l, n, D, E int32
	var F, o, f, G, g, i, H, p, q, r, I, J, K, L int32
	var s, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, t, u, v, w, aj, ak, al, am, an int64
	var ao, x int64
	var ap, aq, ar, as float64
	y = m.G0
	b = y - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if N == 7 {
		goto e
	}
	d = j
f:
	if d == 0 {
		e = j
		goto g
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
g:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[13])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + C
	l = h & 65535
	n = l << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = O
	aq = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aq
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	Fn10157(m, b+208, b+144, 111736, 3938136)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9870(m, b+192, b+128, b+112, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto i
	}
	f = o
j:
	if f == 0 {
		g = o
		goto k
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = G
k:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[14])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + H
	q = i & 65535
	r = q << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	as = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = as
l:
	af = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ai
	Fn10157(m, b+192, b+64, 127936, 3938280)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	w = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	aj = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = al
	Fn9876(m, b+192, b+48, b+32, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto m
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
n:
	m.G0 = b + 2288
	return
a:
	return
e:
	d = base.I32_trunc_sat_f64_u(ap)
	goto f
c:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn9162(m, b+192, b+160, 443768, 3938064)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto h
i:
	f = base.I32_trunc_sat_f64_u(ar)
	goto j
d:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9162(m, b+192, b+80, 443768, 3938208)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto l
m:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto n
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, h, d, e, f, B, i, C, D, E, F, G, H int32
	var I, J, c, j, k, K, L, N, O int32
	var P, Q, l, R, S, T, n, o, U, V, W, X, Y, Z, aa, ab int64
	var p, g, ac, q, r, s, t, u, v, ad, w, x int64
	var ae, af, ag, ah float64
	y = m.G0
	b = y - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	h = 2
	d = Fn10114(m, l1, h)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = Q
	Fn9120(m, b+304, h)
	a = m.M
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	ae = *(*float64)(unsafe.Add(a, uint32(b)+304))
	f = e + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(h)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(B)
	i = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	if i != 0 {
		goto c
	}
	C = Fn10115(m, 215768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(C)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn9394(m, b+288, b+176, 2193000, b+160)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9304(m, b+288, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn10113(m, G+1188, d)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(H)
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I == F {
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ab
	Fn9166(m, b+320, b+96, 6328, b+80, 2941368, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	c = e + d
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(j)
	k = e + j
	p = int64(*(*uint8)(unsafe.Add(a, uint32(k)+336)))
	af = *(*float64)(unsafe.Add(a, uint32(k)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = p
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = g
	ac = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9881(m, b+240, b+64, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ag
	if uint32(base.I32_wrap_i64(q)) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
f:
	L = Fn10115(m, 215960)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(L)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	s = 4680774931070320640
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	v = 7
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn8869(m, b+240, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+240))
	w = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(w)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ah
	if uint32(base.I32_wrap_i64(w)) < 3 {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2384
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(i)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3509(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var B, b, C, D, d, e, E, F, G, H, I, l, h, J, K, L int32
	var N, O, n, P, Q, o, p, c, q, r, R, S, T int32
	var f, s, t, u, U, v, w, V, W, X, x, y, Y, z, Z, aa int64
	var ab, g, ac, i, A, ad, ae, af int64
	var ag, ah, ai, aj, ak, j, al, k, am float64
	B = m.G0
	b = B - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(C-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	ag = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ag
	s = 4683465985779302400
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn9900(m, b+256, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if v == 0 {
		goto c
	}
	if v != 7 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto c
	}
e:
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+7469, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(G)
	w = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	V = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Fn9892(m, b+224, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 37
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(d+I)))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(l)
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = y
	h = d + l
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h)+352)))
	ai = *(*float64)(unsafe.Add(a, uint32(h)+344))
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	Fn3499(m, b+224, K, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+232))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+224))
	ak = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ak
	z = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = z
	Z = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn10157(m, b+208, b+48, 214592, 4624584)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	Fn10157(m, b+160, b+32, 128032, 4624656)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if g == 0 {
		goto f
	}
	j = *(*float64)(unsafe.Add(a, uint32(b)+160))
	if g != 7 {
		i = g
		k = j
		goto d
	}
	if base.I32_trunc_sat_f64_u(j) != 0 {
		i = g
		k = j
		goto d
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(n)
	P = *(*int32)(unsafe.Add(a, uint32(d+n)))
	Q = *(*int32)(unsafe.Add(a, uint32(d+P)))
	o = d + Q
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[16]))))
	al = *(*float64)(unsafe.Add(a, uint32(o)+uint32(_consts[17])))
	i = ac
	k = al
d:
	p = 5
	Fn9120(m, l0, p)
	a = m.M
	am = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(am)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(Y)
	q = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(i)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4686656218767294464
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 4693384474015039488
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = k
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(p)
	r = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	if r != 0 {
		goto g
	}
	R = Fn10115(m, 616312)
	a = m.M
	A = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = base.F64_convert_i32_u(R)
	ad = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	Fn9394(m, b+160, b+16, 2372784, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
h:
	m.G0 = b + 2336
	return
a:
	return
c:
	Fn10017(m, 42, 97192)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(r)
	goto h
}
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, j, k, g, d, x, y, z, A, c, l, B int32
	var e, C, D, E, F, G, H, I, n, J, K, L int32
	var o, p, N, O, P, Q, R, S, T, U, V, W, q, r, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, s, ah, h, i, f, ai, aj, ak int64
	var al, am, an, ao, ap int64
	var aq float64
	t = m.G0
	b = t - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = 2
	j = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[20]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if uint32(x) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = d + k
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	z = 72
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(d)>>4)))) = uint8(z)
	c = d
d:
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	e = B + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	p = 4683465985779302400
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	Fn9900(m, b+432, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn10157(m, b+416, b+240, 453800, 4043328)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn9881(m, b+336, b+224, b+208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	Fn10112(m, c, 0, b+192)
	a = m.M
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 4683467635046744064
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	Fn9900(m, b+400, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn10157(m, b+384, b+144, 453800, 4043400)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9881(m, b+304, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn10112(m, c, 1, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	n = I + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+208)))
	aq = *(*float64)(unsafe.Add(a, uint32(n)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn10157(m, b+368, b+80, 453560, 4043472)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn9870(m, b+368, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2512
	return
a:
	return
c:
	A = Fn10019(m, k, 72)
	a = m.M
	c = A
	goto d
e:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto f
}
func Fn4021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, b, w, x, k, c, e, i, f, y, g, j, z, l, n, o int32
	var A, B, p, C, D, E, h, F, q, G, H, I, J int32
	var d, K, L, N, O, P, r, Q, R, S, T, U, V, W, X, s int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, t int64
	var u, al, am, an, ao float64
	v = m.G0
	b = v - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+320)) < 131073 {
		goto b
	}
	Fn8678(m, b+320)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = c + l1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if i == k {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = base.I64_extend_i32_u(i)
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = u
	if i == 7 {
		goto e
	}
	f = 0
f:
	if f == 0 {
		g = k
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = y
g:
	if g == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[24])))
	if int32(uint32(j)>>16) != g {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	l = c + z
	n = j & 65535
	o = n << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = K
	al = *(*float64)(unsafe.Add(a, uint32(l+o+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = al
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = P
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	p = c + B
	am = *(*float64)(unsafe.Add(a, uint32(p)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = am
	r = int64(*(*uint8)(unsafe.Add(a, uint32(p)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	Fn10157(m, b+256, b+160, 235568, 3006600)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	Fn4020(m, b+240, D, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(l5)))
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	Fn9120(m, b+224, 2)
	a = m.M
	ao = *(*float64)(unsafe.Add(a, uint32(b)+224))
	h = c + base.I32_trunc_sat_f64_u(ao)
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(X)
	*(*float64)(unsafe.Add(a, uint32(h)+24)) = an
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(F)
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	if q != 0 {
		goto i
	}
	G = Fn10115(m, 264152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(G)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9394(m, b+192, b+96, 2210856, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
j:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn9933(m, b+192, b+64, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		t = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
		*(*int64)(unsafe.Add(a, uint32(l0))) = t
		m.G0 = b + 2368
		return
	}
a:
	return
d:
	Fn10017(m, 43, 262008)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn9162(m, b+272, b+176, 245448, 2210784)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto j
}
func Fn4023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var v, b, w, x, j, d, e, h, f, y, g, i, z, k, l, n int32
	var A, B, o, C, D, E, p, F, G, H, I, J int32
	var c, K, L, N, O, P, q, Q, r, s, t, R, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var u, al, am, an float64
	v = m.G0
	b = v - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(w-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	j = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = d + l1
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if h == j {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = base.I64_extend_i32_u(h)
	u = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = u
	if h == 7 {
		goto e
	}
	f = 0
f:
	if f == 0 {
		g = j
		goto g
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(d+f)+6)))
	g = y
g:
	if g == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+g<<2&28)+uint32(_consts[26])))
	if int32(uint32(i)>>16) != g {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+f)+12))
	k = d + z
	l = i & 65535
	n = l << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = K
	al = *(*float64)(unsafe.Add(a, uint32(k+n+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = al
h:
	O = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = P
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	o = d + B
	am = *(*float64)(unsafe.Add(a, uint32(o)+136))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = am
	q = int64(*(*uint8)(unsafe.Add(a, uint32(o)+144)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn10157(m, b+288, b+176, 238208, 3007680)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(r) != 4 {
		goto i
	}
	s = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	Fn9070(m, b+272, 1, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn4020(m, b+256, F, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	Fn9876(m, b+208, b+64, b+48, b+32, b+16)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	Fn10015(m, b)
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
d:
	Fn10017(m, 43, 262008)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	f = base.I32_trunc_sat_f64_u(u)
	goto f
c:
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	Fn9162(m, b+304, b+192, 245448, 2211144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto h
i:
	if r == 1 {
		p = l2
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = U
	Fn9067(m, b+224, b+160)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = b + 224
k:
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 1
	an = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_add(an, float64(-1))
	goto j
}
func Fn4074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, z, c, A, e, B, f, h, C, j, k, l, D int32
	var E, i, F, G, H, I, n, o, J int32
	var d, K, L, N, O, p, q, P, Q, r, R, S, T, s, t, U int64
	var V, W, X, Y, Z, aa, ab, ac, ad, ae, af, u, g, ag, ah, ai int64
	var v int64
	var aj, ak, al, am float64
	w = m.G0
	b = w - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	z = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	A = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if A != 0 {
		goto e
	}
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if K == 7 {
		goto f
	}
	e = 0
g:
	if e == 0 {
		f = z
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = B
h:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[27])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	j = c + C
	k = h & 65535
	l = k << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(j+k+l&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	ak = *(*float64)(unsafe.Add(a, uint32(j+l+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ak
d:
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = p
	Fn10157(m, b+320, b+192, 245768, 2975280)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(l4))) = Q
e:
	i = c + l1
	r = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	al = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = r
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	Fn10157(m, b+304, b+176, 376, 2975352)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	Fn8763(m, b+256, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4687683712383451136
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Fn9218(m, b+288, b+144, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	Fn9876(m, b+272, b+96, b+80, b+64, b+48)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(n)
	o = c + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+128)))
	am = *(*float64)(unsafe.Add(a, uint32(o)+120))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = am
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2400
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(aj)
	goto g
c:
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = O
	Fn9162(m, b+272, b+208, 245536, 2975208)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn4185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, j, c, d, F, e, h, G, k, l, n, H, I int32
	var J, o, f, K, g, i, L, p, q, r, N, O, P, Q, R int32
	var s, S, T, U, V, t, u, v, W, X, Y, Z, aa, ab, w, x int64
	var y, ac, ad, ae, af, ag, ah, ai, aj, ak, z int64
	var al, am, A, B, an, ao float64
	C = m.G0
	b = C - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(D-(b+192)) < 131073 {
		goto c
	}
	Fn8678(m, b+192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if S == 7 {
		goto h
	}
	d = j
i:
	if d == 0 {
		e = j
		goto j
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
j:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[28])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + G
	l = h & 65535
	n = l << 3
	T = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = T
	am = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = am
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	Fn10157(m, b+160, b+112, 441520, 4005240)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+168))
	if 1 < uint64(v+-1) {
		goto l
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+160))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 2240
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(al)
	goto i
d:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	Fn9162(m, b+144, b+128, 441472, 4005168)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto k
m:
	Fn10017(m, 42, 96824)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = 0
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto n
	}
	f = o
o:
	if f == 0 {
		g = o
		goto p
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = K
p:
	if g == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[29])))
	if int32(uint32(i)>>16) != g {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + L
	q = i & 65535
	r = q << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	ao = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = ao
g:
	w = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	Fn10157(m, b+144, b+64, 441624, 4005384)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = y
	ac = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	if base.I32_wrap_i64(y) == 0 {
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn9166(m, b+176, b+48, 441648, b+32, 4005456, 1)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9166(m, b+144, b+16, 222320, b, 4005528, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
l:
	if v == 0 {
		goto b
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	J = Fn10003(m, b+96)
	a = m.M
	if J == 0 {
		goto b
	}
	goto e
n:
	f = base.I32_trunc_sat_f64_u(an)
	goto o
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	Fn9162(m, b+144, b+80, 441472, 4005312)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn4649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, j, k, g, d, x, y, z, A, c, l, B int32
	var e, C, D, E, F, G, H, I, n, J, K, L int32
	var o, p, N, O, P, Q, R, S, T, U, V, W, q, r, X, Y int64
	var Z, aa, ab, ac, ad, ae, af, ag, s, ah, h, i, f, ai, aj, ak int64
	var al, am, an, ao, ap int64
	var aq float64
	t = m.G0
	b = t - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+464)) < 131073 {
		goto b
	}
	Fn8678(m, b+464)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	w = 2
	j = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j<<1)+uint32(_consts[20]))))
	g = j * 12
	d = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21])))
	x = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	if uint32(x) <= uint32(d) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = d + k
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	z = 72
	*(*uint8)(unsafe.Add(a, uint32(y+int32(uint32(d)>>4)))) = uint8(z)
	c = d
d:
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	e = B + c
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	p = 4683474781872324608
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = p
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	Fn9900(m, b+432, b+272, b+256)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = Q
	Fn10157(m, b+416, b+240, 453800, 4044048)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = U
	Fn9881(m, b+336, b+224, b+208)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = W
	Fn10112(m, c, 0, b+192)
	a = m.M
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	r = 4683747185878106112
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = r
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	Fn9900(m, b+400, b+176, b+160)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	Fn10157(m, b+384, b+144, 453800, 4044120)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ae
	Fn9881(m, b+304, b+128, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ag
	Fn10112(m, c, 1, b+96)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = base.F64_convert_i32_u(l1)
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	n = I + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(n)+208)))
	aq = *(*float64)(unsafe.Add(a, uint32(n)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(c)
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	ah = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	Fn10157(m, b+368, b+80, 453560, 4044192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = h
	ai = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn9870(m, b+368, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto e
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn10004(m, l0, b+16, b)
	a = m.M
f:
	m.G0 = b + 2512
	return
a:
	return
c:
	A = Fn10019(m, k, 72)
	a = m.M
	c = A
	goto d
e:
	ao = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	goto f
}
func Fn4733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, o, c, d, I, e, j, J, p, q, r, K, L int32
	var N, s, f, O, g, k, P, t, u, v, Q, R, w, h, S, i int32
	var l, T, x, y, z, U, V, W int32
	var X, Y, A, B, Z, aa, ab float64
	var ac, ad, ae, af, n, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, C, D, as, at, E int64
	F = m.G0
	b = F - 2224
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ac == 7 {
		goto i
	}
	d = o
j:
	if d == 0 {
		e = o
		goto k
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = I
k:
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != e {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	p = c + J
	q = j & 65535
	r = q << 3
	ad = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = ad
	Y = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = Y
l:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ag
	if 1 < uint64(n+-1) {
		goto m
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+128))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) != 1 {
		goto b
	}
e:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2224
	return
a:
	return
i:
	d = base.I32_trunc_sat_f64_u(X)
	goto j
d:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	Fn9162(m, b+2208, b+96, 433320, 3728472)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto l
n:
	Fn10017(m, 42, 96824)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2192)) = 4607182418800017408
	s = 0
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto o
	}
	f = s
p:
	if f == 0 {
		g = s
		goto q
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = O
q:
	if g == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[31])))
	if int32(uint32(k)>>16) != g {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	t = c + P
	u = k & 65535
	v = u << 3
	*(*int64)(unsafe.Add(a, uint32(t+v+k&65528)+8)) = 4607182418800017408
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))) = uint8(Q)
r:
	w = 0
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto s
	}
	h = w
t:
	if h == 0 {
		i = w
		goto u
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = S
u:
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[32])))
	if int32(uint32(l)>>16) != i {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	x = c + T
	y = l & 65535
	z = y << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(x+y+z&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	ab = *(*float64)(unsafe.Add(a, uint32(x+z+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = ab
h:
	C = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+2208)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn9881(m, b+112, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
m:
	if n == 0 {
		goto b
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	L = Fn10003(m, b+80)
	a = m.M
	if L != 0 {
		goto e
	}
	goto b
o:
	f = base.I32_trunc_sat_f64_u(Z)
	goto p
f:
	ak = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = an
	Fn9166(m, b+2208, b+64, 433320, b+48, 3728544, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto r
s:
	h = base.I32_trunc_sat_f64_u(aa)
	goto t
g:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn9162(m, b+112, b+32, 434616, 3728616)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn4803(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, s, t, u, v, w, x, y, z, A, B, C, D, h, d int32
	var i, E, F, e int32
	var c, G, H, I, J, K, L, N, O, P, Q, R, S, T, U, j int64
	var k, l, n, o, V, W, X, Y, Z, aa, ab, ac int64
	var f, p, g, q float64
	r = m.G0
	b = r - 2336
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(s-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = H
	Fn10157(m, b+256, b+192, 139696, 5224632)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	v = Fn10129(m, b+176, 102208, 10)
	a = m.M
	if v == 0 {
		f = float64(0)
		goto d
	}
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn10157(m, l0, b+160, 183536, 5224704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn10157(m, b+240, b+144, 97528, 5224776)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	Fn10157(m, b+224, b+128, 139696, 5224848)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	z = Fn10129(m, b+112, 48096, 6)
	a = m.M
	f = base.F64_convert_i32_s(z)
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	p = float64(0)
	if base.F64_gt(f, p)|base.F64_lt(f, p) != 1 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn10157(m, b+2320, b+96, 183536, 5224920)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn10157(m, b+2320, b+80, 97528, 5224992)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = l
	Fn10157(m, b+208, b+64, 607976, 5225064)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	h = D + l1
	g = *(*float64)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[34]))))
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = base.I64_extend_i32_u(d)
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = g
	q = *(*float64)(unsafe.Add(a, uint32(b)+208))
	o = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if o != 1 {
		goto f
	}
	e = base.B2i32(d == 1) & base.F64_eq(q, g)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_s(e)
e:
	m.G0 = b + 2336
	return
a:
	return
f:
	i = base.I32_wrap_i64(o)
	if i&-129 != 67 {
		goto g
	}
	if d&127 == 67 {
		V = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
		W = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
		X = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b))) = X
		Y = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
		E = Fn10130(m, b+16, b)
		a = m.M
		e = E
		goto b
	}
g:
	if i != d {
		e = 0
		goto b
	}
	if d == 4 {
		Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
		aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
		ab = *(*int64)(unsafe.Add(a, uint32(b)+2320))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
		ac = *(*int64)(unsafe.Add(a, uint32(b)+2328))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
		F = Fn10146(m, b+48, b+32)
		a = m.M
		e = base.B2i32(F == 0)
		goto b
	}
	e = base.B2i32(base.I32_trunc_sat_f64_u(q) == base.I32_trunc_sat_f64_u(g))
	goto b
}
func Fn4818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var F, b, G, H, c, d, I, J, K, l, f, L, g, j, N, n int32
	var o, p, O, q, h, P, i, k, Q, r, s, t, R, S int32
	var e, u, T, v, w, x, U, y, V, W, z, X, Y, Z, aa, ab int64
	var A, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, B, C, D, an, E, ao float64
	F = m.G0
	b = F - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(G-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = c + l1
	al = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	u = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	Fn9907(m, b+160, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = am
	v = 4634978072750194688
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	x = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	U = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	Fn9906(m, b+144, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+152))
	if 1 < uint64(y+-1) {
		goto h
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+144))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto c
	}
d:
	A = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	E = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = E
	q = 0
	if A == 7 {
		goto i
	}
	h = q
j:
	if h == 0 {
		i = q
		goto k
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = P
k:
	if i == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[35])))
	if int32(uint32(k)>>16) != i {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	r = c + Q
	s = k & 65535
	t = s << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	ao = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ao
f:
	af = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9881(m, l0, b+16, b)
	a = m.M
	S = m.ExcPending
	if S == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
c:
	z = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	D = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = D
	l = 0
	if z == 7 {
		goto m
	}
	f = l
n:
	if f == 0 {
		g = l
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = L
o:
	if g == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[36])))
	if int32(uint32(j)>>16) != g {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	n = c + N
	o = j & 65535
	p = o << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	an = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = an
p:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	goto l
h:
	if y == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	K = Fn10003(m, b+64)
	a = m.M
	if K == 0 {
		goto d
	}
	goto c
m:
	f = base.I32_trunc_sat_f64_u(D)
	goto n
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	Fn9162(m, b+160, b+48, 305688, 3531624)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
i:
	h = base.I32_trunc_sat_f64_u(E)
	goto j
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	Fn9162(m, b+160, b+32, 306640, 3531696)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn4918(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var y, a, z, A, B, C, D, E, e, F, G, H, I, J, K, L int32
	var N int32
	var O, P, f, g, c, h, i, j, k, Q, R, S, T, l, n, U int64
	var V, W, X, o, d, p, q, r, s, Y, Z, t, u, aa, ab int64
	var v, ac, w, x float64
	y = m.G0
	a = y - 2512
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto c
	}
	z = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(z-(a+432)) < 131073 {
		goto c
	}
	Fn8678(m, a+432)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	B = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if B == 72 {
		goto g
	}
	O = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = P
	Fn9872(m, a+2496, a+240)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	v = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	f = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	if f == 1 {
		goto h
	}
	if base.I32_wrap_i64(f) != 1 {
		goto d
	}
	if base.I32_trunc_sat_f64_u(v) == 0 {
		goto b
	}
d:
	S = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = T
	Fn9872(m, a+2496, a+224)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+2496))
	l = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+2488)) = l
	*(*float64)(unsafe.Add(b, uint32(a)+2480)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+2496)) = 4607182418800017408
	n = 1
	*(*int64)(unsafe.Add(b, uint32(a)+2504)) = n
	if l == n {
		x = w
		goto e
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+2488))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+2480))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+2496))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+2504))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = X
	I = Fn10149(m, a+208, a+192)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I == 1 {
		goto f
	}
i:
	t = 1
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = t
	u = 0
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = u
	aa = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = ab
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = t
	Fn9878(m, l0, a+176, a+160)
	b = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = a + 2512
		return
	}
a:
	return
f:
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	p = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = p
	q = 4686834889406808064
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = q
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = d
	s = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = d
	Fn9118(m, a+336, a+144, a+128, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	Fn10015(m, a+80)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if base.F64_gt(x, float64(1)) == 0 {
		goto i
	}
	goto f
b:
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = g
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = h
	i = 4686833789895180288
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = i
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	k = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = c
	Fn9118(m, a+416, a+64, a+48, a+32, a+16)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a))) = R
	Fn10015(m, a)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	D = 0
	E = *(*int32)(unsafe.Add(b, _consts[1]))
	ac = *(*float64)(unsafe.Add(b, uint32(l1)))
	e = *(*int32)(unsafe.Add(b, uint32(E+base.I32_trunc_sat_f64_u(ac))))
	if e == D {
		goto b
	}
	x = base.F64_convert_i32_u(e)
	goto e
h:
	if base.F64_ne(v, float64(0)) != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5004(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, f, g, x, y, z, i, c, j, A, B, k, d int32
	var l, C, D, E int32
	var e, F, G, H, I, J, K, L, N, n, o, p, q, O, P, r int64
	var Q, R, S, T, U, s, V, W, X, h, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, ah, t, ai, aj float64
	u = m.G0
	b = u - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = f + l1
	F = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = F
	ae = *(*float64)(unsafe.Add(a, uint32(g)+1592))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = ae
	G = int64(*(*uint8)(unsafe.Add(a, uint32(g)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = G
	af = *(*float64)(unsafe.Add(a, uint32(g)+1608))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = af
	Fn9120(m, b+384, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	H = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	Fn9876(m, b+368, b+208, b+192, b+176, b+160)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	o = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	Fn3499(m, b+352, l1, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = p
	q = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	ag = *(*float64)(unsafe.Add(a, uint32(b)+352))
	O = *(*int64)(unsafe.Add(a, uint32(b)+360))
	Fn3499(m, b+352, l1, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+352))
	P = *(*int64)(unsafe.Add(a, uint32(b)+360))
	i = 2
	Fn9120(m, b+352, i)
	a = m.M
	t = *(*float64)(unsafe.Add(a, uint32(b)+352))
	c = f + base.I32_trunc_sat_f64_u(t)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(P)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = ah
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37])))
	if j != 0 {
		goto c
	}
	A = Fn10115(m, 688400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(A)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn9394(m, b+256, b+112, 2447016, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	ai = *(*float64)(unsafe.Add(a, uint32(l2)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	U = *(*int64)(unsafe.Add(a, uint32(b)+360))
	k = 2
	Fn9120(m, b+336, k)
	a = m.M
	aj = *(*float64)(unsafe.Add(a, uint32(b)+336))
	d = f + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(U)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(T)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = ai
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = t
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(k)
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	if l != 0 {
		goto e
	}
	C = Fn10115(m, 688432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(C)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn9394(m, b+256, b+80, 2447088, b+64)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
f:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	Y = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(j)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(l)
	goto f
}
func Fn5304(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var s, a, t, u, v, w, x, y, z, f, e, A, B, C, D int32
	var c, g, E, F, G, H, I, J, h, d, i, j, k, K, L, N int64
	var O, P, Q, l, n, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac int64
	var ad, o, p, q, r float64
	s = m.G0
	a = s - 2384
	m.G0 = a
	if 33030144 <= uint32(a+336) {
		goto d
	}
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(t-(a+336)) < 131073 {
		goto d
	}
	Fn8678(m, a+336)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = c
	g = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	if g == c {
		goto e
	}
	if g != 7 {
		goto g
	}
	ad = *(*float64)(unsafe.Add(b, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto e
	}
g:
	E = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = F
	Fn10157(m, a+304, a+192, 248384, 4554960)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = J
	Fn10157(m, a+288, a+176, 596760, 4555032)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	j = 4680774931070320640
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = d
	Fn8869(m, l0, a+160, a+144, a+128)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	k = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if 1 < uint64(k+-1) {
		goto i
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+320))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto f
	}
c:
	m.G0 = a + 2384
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	Fn10157(m, a+272, a, 317016, 4555104)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = ac
	goto h
f:
	N = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Q
	Fn9887(m, a+208, a+96, a+80)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+320))
	l = *(*int64)(unsafe.Add(b, uint32(a)+296))
	r = *(*float64)(unsafe.Add(b, uint32(a)+288))
	n = *(*int64)(unsafe.Add(b, uint32(a)+328))
	if n != 1 {
		goto j
	}
	if l != 1 {
		goto b
	}
	if base.F64_ne(q, r) != 0 {
		goto b
	}
	goto c
i:
	if k == 0 {
		goto c
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	y = Fn10003(m, a+112)
	b = m.M
	if y == 0 {
		goto c
	}
	goto f
j:
	f = base.I32_wrap_i64(l)
	e = base.I32_wrap_i64(n)
	if e&-129 != 67 {
		goto k
	}
	if f&-129 == 67 {
		goto l
	}
k:
	if e != f {
		goto b
	}
	if e != 4 {
		goto m
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = U
	A = Fn10146(m, a+64, a+48)
	b = m.M
	if A != 0 {
		goto b
	}
	goto c
m:
	if base.I32_trunc_sat_f64_u(q) != base.I32_trunc_sat_f64_u(r) {
		goto b
	}
	goto c
l:
	V = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	B = Fn10130(m, a+32, a+16)
	b = m.M
	if B != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D, E, F, e, f, c int32
	var G, g, H, I int32
	var d, J, K, L, N, h, O, P, Q, R, S, T, i, U, V, W int64
	var X, j, k, l, Y, Z, aa, ab, ac, n, ad, ae, af, ag, ah int64
	var o, p, q, r, s, t, ai, aj float64
	u = m.G0
	b = u - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+240)) < 131073 {
		goto d
	}
	Fn8678(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn10157(m, b+224, b+160, 183536, 4856856)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	Fn5524(m, b+2288, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(h+-1) {
		goto g
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto c
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
h:
	m.G0 = b + 2304
	return
a:
	return
c:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn10157(m, b+208, b+112, 183536, 4857216)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn5526(m, b+2288, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(i+-1) {
		goto i
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto b
	}
e:
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn10157(m, b+2288, b+64, 183536, 4857576)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	Fn5525(m, b+2288, b+48)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	if 1 < uint64(l+-1) {
		goto j
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto b
	}
f:
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	e = 2
	Fn9120(m, b+192, e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = f + base.I32_trunc_sat_f64_u(ai)
	G = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4693609255423442944
	aj = *(*float64)(unsafe.Add(a, uint32(b)+208))
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aj
	ac = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(ac)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(e)
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39])))
	if g != 0 {
		goto k
	}
	H = Fn10115(m, 646272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(H)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	Fn9394(m, b+2288, b+16, 2399208, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
l:
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ah
	goto h
g:
	if h == 0 {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	z = Fn10003(m, b+128)
	a = m.M
	if z != 0 {
		goto b
	}
	goto c
i:
	if i == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	C = Fn10003(m, b+80)
	a = m.M
	if C != 0 {
		goto b
	}
	goto e
j:
	if l == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	F = Fn10003(m, b+32)
	a = m.M
	if F != 0 {
		goto b
	}
	goto f
k:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(g)
	goto l
}
func Fn5799(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var t, a, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var e, I, J, i, j, k, l, K, L, n, N, O, P, Q, R, S int64
	var h, T, U, V, W, X, c, Y, Z, aa, ab, ac, ad, f int64
	var o, p, q, r, d, s, g float64
	t = m.G0
	a = t - 2320
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto f
	}
	u = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(u-(a+256)) < 131073 {
		goto f
	}
	Fn8678(m, a+256)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = e
	I = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = I
	J = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = J
	Fn10157(m, a+224, a+176, 97528, 6116280)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = i
	Fn10157(m, a+2304, a+160, 139696, 6116352)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = k
	y = Fn10129(m, a+144, 48096, 6)
	b = m.M
	if y != 0 {
		goto i
	}
	f = 2
	g = float64(0)
c:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(b, uint32(l0))) = g
	m.G0 = a + 2320
	return
a:
	return
i:
	K = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	Fn5791(m, a+224, a+128)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if 1 < uint64(n+-1) {
		goto j
	}
	o = *(*float64)(unsafe.Add(b, uint32(a)+224))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) != 1 {
		goto d
	}
g:
	h = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	T = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	if 1 < uint64(h+-1) {
		goto k
	}
	q = *(*float64)(unsafe.Add(b, uint32(a)+224))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) != 1 {
		goto e
	}
h:
	d = *(*float64)(unsafe.Add(b, uint32(a)+208))
	c = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+2312)) = c
	*(*float64)(unsafe.Add(b, uint32(a)+2304)) = d
	if 1 < uint64(c+-1) {
		goto l
	}
	s = float64(0)
	if base.F64_gt(d, s)|base.F64_lt(d, s) != 1 {
		goto b
	}
	f = c
	g = d
	goto c
d:
	P = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	Fn10157(m, a+208, a+96, 607976, 6116712)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	C = Fn10129(m, a+80, 843648, 21)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = 2
	*(*float64)(unsafe.Add(b, uint32(a)+224)) = base.F64_convert_i32_s(C)
	goto g
j:
	if n == 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	A = Fn10003(m, a+112)
	b = m.M
	if A != 0 {
		goto g
	}
	goto d
e:
	W = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = X
	Fn5796(m, a+208, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto h
k:
	if h == 0 {
		goto e
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = V
	D = Fn10003(m, a+64)
	b = m.M
	if D != 0 {
		goto h
	}
	goto e
b:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ab
	Fn10157(m, a+192, a+16, 607976, 6117072)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+200))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+192))
	*(*int64)(unsafe.Add(b, uint32(a))) = ad
	H = Fn10129(m, a, 843784, 20)
	b = m.M
	f = 2
	g = base.F64_convert_i32_s(H)
	goto c
l:
	if c == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+2312))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+2304))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	F = Fn10003(m, a+32)
	b = m.M
	if F != 0 {
		f = c
		g = d
		goto c
	}
	goto b
	goto b
}
func Fn5895(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, y, f, e, z, A, j, g, B, k, C, D, E, F int32
	var l, c, n, G, H int32
	var d, o, I, h, p, q, J, K, L, r, N, O, P, s, Q, R int64
	var t, i, S, T, U, V, u, W, X, Y int64
	var Z, aa, v, ab, ac, ad, ae float64
	w = m.G0
	b = w - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	e = f + l1
	Z = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = Z
	o = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = o
	I = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = I
	Fn10157(m, b+352, b+176, 130024, 2750568)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	p = 4681790330058571776
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	J = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	Fn9870(m, b+336, b+160, b+144, b+128)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+344))
	aa = *(*float64)(unsafe.Add(a, uint32(b)+336))
	j = 2
	Fn9120(m, b+336, j)
	a = m.M
	v = *(*float64)(unsafe.Add(a, uint32(b)+336))
	g = f + base.I32_trunc_sat_f64_u(v)
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 0
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(B)
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	if k != 0 {
		goto c
	}
	C = Fn10115(m, 170440)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(C)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	N = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Fn9394(m, b+224, b+112, 2154480, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	ab = *(*float64)(unsafe.Add(a, uint32(e)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ab
	s = int64(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	Fn10157(m, b+304, b+80, 129912, 2750640)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(e)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ac
	t = int64(*(*uint8)(unsafe.Add(a, uint32(e)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	U = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn9870(m, b+224, b+64, b+48, b+32)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+224))
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	l = 3
	Fn9120(m, l0, l)
	a = m.M
	ae = *(*float64)(unsafe.Add(a, uint32(l0)))
	c = f + base.I32_trunc_sat_f64_u(ae)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(R)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(L)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(V)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = aa
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = v
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ad
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41])))
	if n != 0 {
		goto e
	}
	G = Fn10115(m, 170464)
	a = m.M
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(G)
	W = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	Fn9394(m, b+224, b+16, 2154552, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
f:
	m.G0 = b + 2432
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(k)
	goto d
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto f
}
func Fn5966(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, f, c, B, e, d, g, C, D, h, i, E, F int32
	var G, j, H, I, J, K, L, N, O, k, P, Q, R int32
	var S, T, U, V float64
	var l, W, n, X, Y, o, p, Z, aa, q, r, ab, s, t, ac, ad int64
	var u, v, ae, af, w, ag, ah, x int64
	y = m.G0
	b = y - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto b
	}
c:
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	c = f + l1
	S = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = S
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	Fn10157(m, b+288, b+160, 97528, 4490736)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if e|128 != 195 {
		goto a
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+288))
	d = f + base.I32_trunc_sat_f64_u(T)
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	switch g + -6 {
	case 0:
		goto e
	case 1, 2, 3:
		goto a
	case 4:
		goto f
	default:
	}
	if g != 3 {
		goto a
	}
	if e != 195 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	k = N
h:
	if k != 101 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = af
	w = 4687814554267156480
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	P = Fn10130(m, b+144, b+128)
	a = m.M
	if P == 0 {
		goto a
	}
	Fn5933(m, b+176, l1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto b
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	Fn10015(m, b+112)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return
a:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2368
	return
i:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = t
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	u = 4689163929912344576
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	K = Fn10130(m, b+64, b+48)
	a = m.M
	if K == 0 {
		goto a
	}
	Fn5932(m, b+272, l1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto b
	}
	goto a
d:
	U = *(*float64)(unsafe.Add(a, uint32(c)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = U
	r = int64(*(*uint8)(unsafe.Add(a, uint32(c)+592)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn10157(m, b+192, b, 3152, 4490808)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	V = *(*float64)(unsafe.Add(a, uint32(b)+192))
	s = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+640)) = uint8(s)
	*(*float64)(unsafe.Add(a, uint32(c)+632)) = V
	if uint32(base.I32_wrap_i64(s)) < 3 {
		goto j
	}
	Fn10056(m, l1)
	a = m.M
j:
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+656)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(c)+648)) = 4693150209318846464
	Fn10056(m, l1)
	a = m.M
	goto a
e:
	if e != 195 {
		goto k
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	j = F
l:
	if j != 115 {
		goto a
	}
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	Z = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aa
	q = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	H = Fn10130(m, b+96, b+80)
	a = m.M
	if H == 0 {
		goto a
	}
	goto d
f:
	if e != 195 {
		goto m
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	h = C
n:
	i = h & 65535
	if i == 112 {
		goto i
	}
	if i != 105 {
		goto a
	}
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	o = 4685546261779054592
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
	E = Fn10130(m, b+32, b+16)
	a = m.M
	if E != 0 {
		goto d
	}
	goto a
m:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	h = D
	goto n
k:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	j = G
	goto l
g:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	k = O
	goto h
}
func Fn6246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, e, f, d, g, x, y, h, z, A, B, i, C int32
	var D, E, F, j, G, H, I, J, K int32
	var c, k, l, L, N, n, O, P, Q, R, S, o, T, U, V, W int64
	var X, Y, Z, p, q, aa, r, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al int64
	var am, s, t, an, ao, ap float64
	u = m.G0
	b = u - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	e = *(*int32)(unsafe.Add(a, _consts[1]))
	f = Fn10114(m, l1, 1)
	a = m.M
	d = e + f
	am = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = am
	k = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(k)
	g = base.I32_wrap_i64(k)
	if uint32(g) < 3 {
		goto f
	}
	Fn10056(m, f)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	j = e + F
	ap = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn10157(m, b+240, b+80, 143552, 4344288)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	I = Fn10113(m, H+4176, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(I)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	Fn9870(m, b+208, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if K == 0 {
		goto h
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 2320
	return
a:
	return
f:
	if g != 2 {
		goto g
	}
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(l+-1) {
		goto i
	}
	s = *(*float64)(unsafe.Add(a, uint32(l4)))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	i = e + B
	ao = *(*float64)(unsafe.Add(a, uint32(i)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ao
	o = int64(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = o
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	Fn10157(m, b+240, b+128, 306992, 4344216)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn9881(m, b+224, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
j:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if E == 0 {
		goto k
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	goto b
d:
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = e + y
	an = *(*float64)(unsafe.Add(a, uint32(h)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = an
	n = int64(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	O = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	Fn10157(m, b+240, b+176, 486016, 4344144)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn9881(m, b+224, b+160, b+144)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
i:
	if l == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = N
	x = Fn10003(m, b+192)
	a = m.M
	if x == 0 {
		goto e
	}
	goto d
k:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto b
h:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
	goto b
}
func Fn6999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, b, J, K, L, N, n, c, d, O, g, j, P, o, p, q int32
	var r, Q, s, e, R, h, k, S, t, u, v, w, T, x, f, U int32
	var i, l, V, y, z, A, B, W, X, Y int32
	var C, Z, aa, ab, D, ac, ad, ae, af, ag, E, ah, ai, aj, ak, al int64
	var F, am, an, ao, ap, aq, ar int64
	var G, H, as, at, au, av, aw, ax float64
	I = m.G0
	b = I - 2176
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(J-(b+112)) < 131073 {
		goto c
	}
	Fn8678(m, b+112)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
c:
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(C+-1) {
		goto k
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	H = float64(0)
	if base.F64_gt(G, H)|base.F64_lt(G, H) == 1 {
		goto d
	}
e:
	Fn10017(m, 42, 430672)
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
d:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if N == 0 {
		goto l
	}
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto m
	}
	d = n
n:
	if d == 0 {
		g = n
		goto o
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	g = O
o:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[42])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	D = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	P = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + P
	p = j & 65535
	q = 3
	r = p << (uint(q) % 32)
	at = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(o+r+j&65528)+8)) = at
	*(*uint8)(unsafe.Add(a, uint32(o+p+r&524224))) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < uint32(q) {
		goto g
	}
	Fn10056(m, d)
	a = m.M
g:
	s = 0
	au = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag == 7 {
		goto p
	}
	e = s
q:
	if e == 0 {
		h = s
		goto r
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	h = R
r:
	if h == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[43])))
	if int32(uint32(k)>>16) != h {
		goto h
	}
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	t = c + S
	u = k & 65535
	v = 3
	w = u << (uint(v) % 32)
	av = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(t+w+k&65528)+8)) = av
	*(*uint8)(unsafe.Add(a, uint32(t+u+w&524224))) = uint8(E)
	if uint32(base.I32_wrap_i64(E)) < uint32(v) {
		goto i
	}
	Fn10056(m, e)
	a = m.M
i:
	x = 0
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if al == 7 {
		goto s
	}
	f = x
t:
	if f == 0 {
		i = x
		goto u
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	i = U
u:
	if i == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[44])))
	if int32(uint32(l)>>16) != i {
		goto j
	}
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	y = c + V
	z = l & 65535
	A = 3
	B = z << (uint(A) % 32)
	ax = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(y+B+l&65528)+8)) = ax
	*(*uint8)(unsafe.Add(a, uint32(y+z+B&524224))) = uint8(F)
	if uint32(base.I32_wrap_i64(F)) < uint32(A) {
		goto b
	}
	Fn10056(m, f)
	a = m.M
b:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	m.G0 = b + 2176
	return
k:
	if C == 0 {
		goto e
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	L = Fn10003(m, b+96)
	a = m.M
	if L == 0 {
		goto e
	}
	goto d
l:
	Fn10017(m, 42, 96824)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = base.I32_trunc_sat_f64_u(as)
	goto n
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	Fn9166(m, b+2160, b+80, 430152, b+64, 3691176, 1)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto g
p:
	e = base.I32_trunc_sat_f64_u(au)
	goto q
h:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn9166(m, b+2160, b+48, 430136, b+32, 3691248, 1)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto i
s:
	f = base.I32_trunc_sat_f64_u(aw)
	goto t
j:
	am = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ap
	Fn9166(m, b+2160, b+16, 430200, b, 3691320, 1)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn7178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var B, b, C, D, E, k, c, d, F, e, h, G, l, n, o, H int32
	var I, p, f, J, g, i, K, q, r, s, L, N, O, P int32
	var j, t, Q, R, S, T, U, V, W, X, Y, Z, u, v, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, w, x, y, z, ak, al, am, an int64
	var A int64
	var ao, ap, aq, ar, as float64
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
	Fn8678(m, b+224)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = j
	t = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if t == j {
		goto c
	}
	if t != 7 {
		goto f
	}
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ao) == 0 {
		goto c
	}
f:
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	Fn10157(m, b+192, b+128, 111736, 3933240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	ap = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if W == 7 {
		goto g
	}
	d = k
h:
	if d == 0 {
		e = k
		goto i
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
i:
	if e == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[45])))
	if int32(uint32(h)>>16) != e {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + G
	n = h & 65535
	o = n << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = X
	aq = *(*float64)(unsafe.Add(a, uint32(l+o+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = aq
j:
	u = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn9870(m, b+160, b+96, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = af
	p = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l2)))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ag == 7 {
		goto k
	}
	f = p
l:
	if f == 0 {
		g = p
		goto m
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = J
m:
	if g == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[46])))
	if int32(uint32(i)>>16) != g {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + K
	r = i & 65535
	s = r << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	as = *(*float64)(unsafe.Add(a, uint32(q+s+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = as
n:
	w = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = x
	y = 4631389266797133824
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = y
	z = 1
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	Fn9870(m, b+160, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if O == 0 {
		goto o
	}
	am = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
p:
	m.G0 = b + 2272
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	d = base.I32_trunc_sat_f64_u(ap)
	goto h
d:
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	Fn9162(m, b+160, b+112, 443768, 3933312)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto j
k:
	f = base.I32_trunc_sat_f64_u(ar)
	goto l
e:
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	Fn9162(m, b+160, b+48, 444056, 3933384)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto n
o:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	goto p
}
func Fn7382(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, j, k, g, z, A, l, B, C, e, h, D, c int32
	var n, E, F, G, H, I, J, K, L, N int32
	var d, o, O, P, Q, R, S, T, U, V, W, p, X, Y, Z, aa int64
	var ab, ac, ad, ae, q, r, s, t, af, i, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar int64
	var f, as, u, v float64
	w = m.G0
	b = w - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	Fn9120(m, b+304, 2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = base.I32_trunc_sat_f64_u(f)
	g = j + k
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4689017419987943424
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[47])))
	if l != 0 {
		goto h
	}
	B = Fn10115(m, 721544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	Fn9394(m, b+224, b+184, 2475960, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	e = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n == 6 {
		goto j
	}
	if n != 33 {
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	Fn8721(m, c+32, c+16)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(p+-1) {
		goto l
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(as))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[48]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn10157(m, b+272, b+120, 376, 5484336)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	r = q + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	s = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(s) {
		goto n
	}
	t = s
o:
	i = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if p == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = q<<43 | base.I64_extend_i32_u(k) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	af = Fn9997(m, f)
	a = m.M
	i = af
	goto g
n:
	t = 9221120237041090560
	goto o
p:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto q
}
func Fn7427(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w, x, y, z, A int32
	var c, d, B, C, D, e, E, F, G, H, f, g, I, J, K, L int64
	var N, O, P, Q, h, i, R, S, T, U, V, W, j, k, X, Y int64
	var Z, aa, ab, ac int64
	var l, n float64
	o = m.G0
	a = o - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+400)) < 131073 {
		goto c
	}
	Fn8678(m, a+400)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	r = Fn9364(m)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(r)
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	Fn10157(m, a+368, a+240, 96544, 2465520)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+376))
	if u != 6 {
		goto e
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	Fn8778(m, a+304, a+144)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if 1 < uint64(e+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+304))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
d:
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	k = 4694307720184987648
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Z
	Fn9870(m, a+352, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
h:
	m.G0 = a + 2448
	return
a:
	return
e:
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	Fn10157(m, a+320, a+224, 96720, 6288288)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	i = 4694307720184987648
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	R = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = V
	Fn9876(m, l0, a+208, a+192, a+176, a+160)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	G = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	Fn10157(m, a+336, a+112, 96720, 5399664)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	g = 4694307720184987648
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g
	I = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = N
	Fn9876(m, a+352, a+96, a+80, a+64, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
f:
	if e == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	v = Fn10003(m, a+128)
	b = m.M
	if v == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7428(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w, x, y, z, A int32
	var c, d, B, C, D, e, E, F, G, H, f, g, I, J, K, L int64
	var N, O, P, Q, h, i, R, S, T, U, V, W, j, k, X, Y int64
	var Z, aa, ab, ac int64
	var l, n float64
	o = m.G0
	a = o - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(p-(a+400)) < 131073 {
		goto c
	}
	Fn8678(m, a+400)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	r = Fn9364(m)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+384)) = base.F64_convert_i32_u(r)
	d = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = d
	B = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	Fn10157(m, a+368, a+240, 96544, 2465592)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(b, uint32(a)+376))
	if u != 6 {
		goto e
	}
	C = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = C
	D = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = D
	Fn8778(m, a+304, a+144)
	b = m.M
	e = *(*int64)(unsafe.Add(b, uint32(a)+312))
	if 1 < uint64(e+-1) {
		goto f
	}
	l = *(*float64)(unsafe.Add(b, uint32(a)+304))
	n = float64(0)
	if base.F64_gt(l, n)|base.F64_lt(l, n) == 1 {
		goto b
	}
d:
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	k = 4694307995062894592
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = k
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = k
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Z
	Fn9870(m, a+352, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
g:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
h:
	m.G0 = a + 2448
	return
a:
	return
e:
	P = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = Q
	Fn10157(m, a+320, a+224, 96720, 6288360)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	i = 4694307995062894592
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = i
	R = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = V
	Fn9876(m, l0, a+208, a+192, a+176, a+160)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
b:
	G = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	Fn10157(m, a+336, a+112, 96720, 5399808)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	g = 4694307995062894592
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = g
	I = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	O = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = N
	Fn9876(m, a+352, a+96, a+80, a+64, a+48)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto g
f:
	if e == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = E
	F = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = F
	v = Fn10003(m, a+128)
	b = m.M
	if v == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, g, i, e, d, j, w, k, x, y, z, A, B int32
	var l, c, C, n, D, E, F, h, G int32
	var f, o, p, H, I, J, K, L, N, O, P, Q, R, S, T, U int64
	var q, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, ai, aj, ak, al, am, r, s, an float64
	t = m.G0
	b = t - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = f
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	i = 3
	e = Fn10114(m, l1, i)
	a = m.M
	d = g + e
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = ah
	o = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	if uint32(base.I32_wrap_i64(o)) < uint32(i) {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(j)
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = p
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	Fn10157(m, b+208, b+144, 217536, 5394912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	x = Fn10113(m, k+8545, e)
	a = m.M
	y = Fn10113(m, k+8546, e)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn7447(m, b+176, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+176))
	O = *(*int64)(unsafe.Add(a, uint32(b)+184))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn7447(m, b+176, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+176))
	R = *(*int64)(unsafe.Add(a, uint32(b)+184))
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn7447(m, b+176, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*float64)(unsafe.Add(a, uint32(b)+176))
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	l = 5
	Fn9120(m, b+192, l)
	a = m.M
	al = *(*float64)(unsafe.Add(a, uint32(b)+192))
	c = g + base.I32_trunc_sat_f64_u(al)
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(R)
	C = 1542
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(C)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(O)
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(U)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = base.F64_convert_i32_u(y)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = base.F64_convert_i32_u(x)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ai
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = aj
	*(*float64)(unsafe.Add(a, uint32(c)+56)) = ak
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[49])))
	if n != 0 {
		goto f
	}
	D = Fn10115(m, 705368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(D)
	q = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	V = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn9394(m, b+176, b+80, 2465376, b+64)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
g:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aa
	Fn9870(m, b+176, b+48, b+32, b+16)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	am = *(*float64)(unsafe.Add(a, uint32(d)+40))
	*(*float64)(unsafe.Add(a, uint32(l0))) = am
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(h) & 255
	if 1 < uint32((h+-1)&255) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(l0)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
d:
	m.G0 = b + 2272
	return
a:
	return
f:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(n)
	goto g
b:
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ag
	an = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(l0))) = an
	goto d
h:
	if h&255 == 0 {
		goto b
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	G = Fn10003(m, b)
	a = m.M
	if G != 0 {
		goto d
	}
	goto b
	goto b
}
func Fn7455(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.M
	var u, a, v, w, x, y, z, A, B, C, D, E int32
	var c, f, e, F, G, H, I, g, J, K, h, i, L, N, j, O int64
	var P, Q, R, S, k, l, n, o, d, p, q, T, U, V, W, X int64
	var Y, r int64
	var s, t float64
	u = m.G0
	a = u - 2496
	m.G0 = a
	if 33030144 <= uint32(a+448) {
		goto b
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+448)) < 131073 {
		goto b
	}
	Fn8678(m, a+448)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	f = 4683981931610636288
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = f
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	Fn9329(m, a+416, a+192, a+176)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l5)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = H
	I = *(*int64)(unsafe.Add(b, uint32(l5)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	Fn9603(m, a+432, a+160, a+144)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+440))
	if 1 < uint64(g+-1) {
		goto e
	}
	s = *(*float64)(unsafe.Add(b, uint32(a)+432))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto c
	}
d:
	E = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if E == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(l0))) = Y
g:
	m.G0 = a + 2496
	return
a:
	return
c:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = h
	i = 1
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = i
	L = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = N
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = i
	Fn9878(m, a+336, a+112, a+96)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = j
	O = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = O
	if j&4294967167 != 67 {
		goto h
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = Q
i:
	k = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4683926956029247488
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = 4683982481366450176
	Fn10143(m, a+384, 3, a+272)
	b = m.M
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	p = 7
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = d
	q = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = d
	T = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = U
	Fn9125(m, a+256, a+64, a+48, a+32, a+16)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	Fn10015(m, a)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if g == 0 {
		goto d
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = K
	z = Fn10003(m, a+128)
	b = m.M
	if z == 0 {
		goto d
	}
	goto c
h:
	R = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	Fn9072(m, a+336, a+80)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto i
f:
	r = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(b, uint32(l0))) = r
	goto g
}
func Fn7719(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, w, x, f, y, g, h, z, A, i, B, C int32
	var D int32
	var c, E, F, G, H, I, J, K, L, N, O, j, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, ab, ac int64
	var e, k, l, n, o, p, q, r, d float64
	s = m.G0
	b = s - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(t-(b+304)) < 131073 {
		goto c
	}
	Fn8678(m, b+304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	Fn10157(m, b+288, b+176, 97528, 3128064)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	w = Fn10129(m, b+160, 100216, 27)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	e = base.F64_convert_i32_s(w)
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	k = float64(0)
	if base.F64_gt(e, k)|base.F64_lt(e, k) != 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	Fn10157(m, b+272, b+144, 97528, 3128136)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	f = Fn10129(m, b+128, 99880, 24)
	a = m.M
	if f != 0 {
		goto f
	}
	d = base.F64_convert_i32_u(f)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
e:
	m.G0 = b + 2352
	return
a:
	return
f:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	Fn10157(m, b+256, b+112, 146776, 3128208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(j+-1) {
		goto g
	}
	l = *(*float64)(unsafe.Add(a, uint32(b)+256))
	n = float64(0)
	g = base.F64_gt(l, n) | base.F64_lt(l, n)
	if g != 0 {
		goto d
	}
	if g != 0 {
		goto h
	}
	o = float64(1)
i:
	d = o
	goto b
d:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = S
	Fn10157(m, b+240, b+80, 146776, 3128280)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = U
	Fn10157(m, b+224, b+64, 97528, 3128352)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = W
	i = Fn10129(m, b+48, 100264, 9)
	a = m.M
	if i == 0 {
		goto j
	}
	if i != 0 {
		goto k
	}
	q = float64(1)
l:
	d = q
	goto b
g:
	if base.B2i32(j == 0) == 0 {
		goto m
	}
	d = float64(1)
	goto b
h:
	o = float64(0)
	goto i
m:
	P = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	h = Fn10003(m, b+96)
	a = m.M
	if h != 0 {
		goto d
	}
	if h != 0 {
		goto n
	}
	p = float64(1)
o:
	d = p
	goto b
n:
	p = float64(0)
	goto o
j:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Fn10157(m, b+208, b+32, 146776, 3128424)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	Fn10157(m, b+192, b+16, 97528, 3128496)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	D = Fn10129(m, b, 99824, 20)
	a = m.M
	if D != 0 {
		goto p
	}
	r = float64(1)
q:
	d = r
	goto b
k:
	q = float64(0)
	goto l
p:
	r = float64(0)
	goto q
}
func Fn7758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, j, k, g, z, A, l, B, C, e, h, D, c int32
	var n, E, F, G, H, I, J, K, L, N int32
	var d, o, O, P, Q, R, S, T, U, V, W, p, X, Y, Z, aa int64
	var ab, ac, ad, ae, q, r, s, t, af, i, ag, ah, ai, aj, ak, al int64
	var am, an, ao, ap, aq, ar int64
	var f, as, u, v float64
	w = m.G0
	b = w - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	Fn9120(m, b+304, 2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	f = *(*float64)(unsafe.Add(a, uint32(b)+304))
	k = base.I32_trunc_sat_f64_u(f)
	g = j + k
	z = 195
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = 4683856037529255936
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(A)
	l = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	if l != 0 {
		goto h
	}
	B = Fn10115(m, 721608)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	Fn9394(m, b+224, b+184, 2476104, b+168)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
i:
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	e = b + 208
	h = b + 152
	D = m.G0
	c = D - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if n == 6 {
		goto j
	}
	if n != 33 {
		goto k
	}
	T = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	Fn8721(m, c+32, c+16)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	Fn8779(m, e, c)
	a = m.M
d:
	m.G0 = c + 48
	p = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if 1 < uint64(p+-1) {
		goto l
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
h:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(l)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*float64)(unsafe.Add(a, uint32(h)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(as))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F)+uint32(_consts[48]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(G)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto d
e:
	Fn9120(m, b+288, 4)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aa
	Fn10157(m, b+272, b+120, 376, 5484552)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	Fn9306(m, b+224, b+104, b+88)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(a, uint32(b)+312))
	r = q + -1
	if 3 < uint64(r) {
		goto b
	}
	switch base.I32_wrap_i64(r) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	s = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(s) {
		goto n
	}
	t = s
o:
	i = t
g:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = al
	Fn9895(m, b+256, b+72, b+56, b+40, 1, b+200)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L == 0 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	Fn10004(m, l0, b+24, b+8)
	a = m.M
q:
	m.G0 = b + 2368
	return
l:
	if p == 0 {
		goto f
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	H = Fn10003(m, b+136)
	a = m.M
	if H == 0 {
		goto f
	}
	goto e
b:
	i = q<<43 | base.I64_extend_i32_u(k) | -2251799813685248
	goto g
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto r
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
r:
	af = Fn9997(m, f)
	a = m.M
	i = af
	goto g
n:
	t = 9221120237041090560
	goto o
p:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto q
}
func Fn7852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var w, b, x, y, j, g, h, z, A, B, C, k, D, E, F, G int32
	var H, I, J, K int32
	var c, l, L, N, n, O, P, o, Q, R, p, e, q, S, T, U int64
	var V, W, X, d, r, Y, Z, aa, s int64
	var ab, t, u, ac, ad, ae, i, f, v float64
	w = m.G0
	b = w - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(x-(b+272)) < 131073 {
		goto d
	}
	Fn8678(m, b+272)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	g = Fn10114(m, l1, 1)
	a = m.M
	h = j + g
	ab = *(*float64)(unsafe.Add(a, uint32(l4)))
	*(*float64)(unsafe.Add(a, uint32(h)+8)) = ab
	l = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto g
	}
	Fn10056(m, g)
	a = m.M
g:
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	Fn10157(m, b+256, b+144, 222304, 4438896)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(n+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+256))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) != 1 {
		goto b
	}
c:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2320
	return
a:
	return
e:
	Fn10017(m, 42, 97192)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96968)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if o == 0 {
		goto f
	}
	if o != 7 {
		goto i
	}
	ac = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ac) == 0 {
		goto f
	}
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn10157(m, b+176, b+112, 149184, 4438968)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ad = *(*float64)(unsafe.Add(a, uint32(b)+176))
	p = *(*int64)(unsafe.Add(a, uint32(b)+184))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	k = j + C
	ae = *(*float64)(unsafe.Add(a, uint32(k)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ae
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ad
	q = int64(*(*uint8)(unsafe.Add(a, uint32(k)+288)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = q
	S = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn9876(m, b+176, b+96, b+80, b+64, b+48)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = X
	Fn10157(m, b+176, b+32, 507416, 4439040)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	i = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = i
	F = base.B2i32(d == 0)
	if F == 0 {
		goto j
	}
	f = float64(1)
k:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = f
	v = float64(0)
	if base.F64_gt(f, v)|base.F64_lt(f, v) != 0 {
		goto c
	}
	if d == 0 {
		goto e
	}
	if d != 7 {
		goto l
	}
	if base.I32_trunc_sat_f64_u(i) == 0 {
		goto e
	}
l:
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn10113(m, G+4602, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(H)
	r = 6
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = aa
	Fn9892(m, b+176, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	goto c
h:
	if n == 0 {
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	A = Fn10003(m, b+128)
	a = m.M
	if A != 0 {
		goto c
	}
	goto b
j:
	f = base.F64_convert_i32_u(base.B2i32(d == 7) & base.B2i32(base.I32_trunc_sat_f64_u(i) == 0))
	goto k
}
func Fn7986(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var u, a, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, f, K, L int32
	var c, g, N, O, h, d, P, Q, R, S, T, e, U, i, j, V int64
	var W, k, l, X, Y, Z, aa, ab, ac, n, o, p, ad, ae, af int64
	var q, ag, r, s, t, ah float64
	u = m.G0
	a = u - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto c
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+432)) < 131073 {
		goto c
	}
	Fn8678(m, a+432)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	N = *(*int64)(unsafe.Add(b, uint32(l4)))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l4)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = O
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = g
	Fn9878(m, a+400, a+224, a+208)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, _consts[51]))
	if y != 0 {
		q = float64(87744)
		goto d
	}
	z = Fn9340(m)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = base.F64_convert_i32_u(z)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = q
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	P = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	R = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = R
	Fn9128(m, a+416, a+192, a+176, a+160, a+144)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(b, uint32(a)+424))
	if C != 72 {
		goto e
	}
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = 1
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	ag = *(*float64)(unsafe.Add(b, uint32(a)+416))
	E = *(*int32)(unsafe.Add(b, uint32(D+base.I32_trunc_sat_f64_u(ag))))
	r = base.F64_convert_i32_u(E)
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = r
	t = r
f:
	if base.F64_ne(t, float64(0)) != 0 {
		goto b
	}
g:
	J = *(*int32)(unsafe.Add(b, _consts[1]))
	f = J + l1
	ah = *(*float64)(unsafe.Add(b, uint32(f)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = ah
	n = 4692058806589325312
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = n
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = o
	p = int64(*(*uint8)(unsafe.Add(b, uint32(f)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = p
	ad = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ad
	Fn7980(m, a+272, a+32, a+16)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = af
	Fn10015(m, a)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = i
	j = 1
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = j
	V = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = j
	Fn9878(m, a+288, a+112, a+96)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = k
	l = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = k
	Fn7982(m, a+384, l1, a+80)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if I == 0 {
		goto h
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l3)))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l3)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
	Fn10004(m, l0, a+64, a+48)
	b = m.M
i:
	m.G0 = a + 2480
	return
j:
	if base.I32_wrap_i64(e) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(s) == 0 {
		goto g
	}
	goto b
e:
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	Fn9872(m, a+288, a+128)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = e
	U = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = U
	s = *(*float64)(unsafe.Add(b, uint32(a)+400))
	if e != 1 {
		goto j
	}
	t = s
	goto f
h:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(l0))) = ac
	goto i
}
func Fn8135(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, c, e, x, y, z, A, B, C, D, E, F int32
	var G int32
	var d, g, H, I, J, K, L, f, h, i, j, N, O, P, Q, R int64
	var S, T, U, k, V, l, W, n, o, X, Y, p, q int64
	var r, Z, s, aa, ab, ac float64
	t = m.G0
	b = t - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	c = w + l1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	r = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = r
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = base.I64_extend_i32_u(e)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(e)
	if uint32(e) < 3 {
		goto c
	}
	Fn10056(m, l1)
	a = m.M
c:
	Z = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = Z
	g = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	H = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn10157(m, b+288, b+160, 446712, 3903792)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = J
	Fn9067(m, b+192, b+144)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = L
	f = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	s = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = s
	if base.I32_wrap_i64(f) != 4 {
		goto d
	}
	h = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	i = 4683343939988619264
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = h
	Fn9085(m, b+224, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
e:
	N = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	Fn9558(m, b+208, b+112, b+96)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+264))
	if B == 0 {
		goto g
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9166(m, b+192, b+80, 446712, b+64, 3903864, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	aa = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	V = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	Fn10157(m, b+256, b+48, 444304, 3903936)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	l = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	ab = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn10157(m, b+192, b+32, 446712, 3904008)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(b))) = o
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	Fn9911(m, b+192, b+16, b)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+192))
	p = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(p)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ac
	if uint32(base.I32_wrap_i64(p)) < 3 {
		goto h
	}
	Fn10056(m, l1)
	a = m.M
h:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 2352
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = 4607182418800017408
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	if f != j {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_add(s, float64(1))
	goto f
g:
	Fn10017(m, 42, 96824)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8293(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, f, w, x, y, g, z, A, B, C, D int32
	var d, h, E, F, i, G, H, e, j, I, J, K, L, N, O, P int64
	var Q, k, l, n, c, o, p, q, R, S, T, U, V, W, X, Y int64
	var Z, aa int64
	var ab, ac, r, s, ad float64
	t = m.G0
	b = t - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	h = int64(*(*uint32)(unsafe.Add(a, uint32(l5)+8)))
	if h != d {
		goto e
	}
	ab = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ab) == 0 {
		goto d
	}
e:
	f = base.I32_wrap_i64(h)
	if uint32(f&-5) < 3 {
		goto b
	}
	if f&-129 == 67 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = F
	Fn8719(m, b+400, b+192)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ac = *(*float64)(unsafe.Add(a, uint32(b)+400))
	if base.F64_ne(ac, float64(0)) != 0 {
		goto b
	}
	i = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(i+-1) {
		goto f
	}
	r = *(*float64)(unsafe.Add(a, uint32(l5)))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) != 1 {
		goto b
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto g
	}
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2464
	return
a:
	return
b:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	g = y + l1
	ad = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ad
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	j = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	I = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9870(m, b+384, b+160, b+144, b+128)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if L&4294967167 != 67 {
		goto i
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = O
j:
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = l
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = 4692471123449741312
	Fn10143(m, b+352, 3, b+272)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	q = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	R = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	Fn9118(m, b+256, b+96, b+80, b+64, b+48)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = U
	Fn10015(m, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if i == 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = H
	x = Fn10003(m, b+176)
	a = m.M
	if x != 0 {
		goto d
	}
	goto b
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9072(m, b+320, b+112)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto j
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aa
	goto h
}
func Fn8340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, d, r, s, t, u, v, w, x int32
	var c, f, y, z, A, B, g, C, D, h, E, F, G, H, I, J int64
	var K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa int64
	var ab, ac, ad, ae int64
	var af, ag, i, e, j, ah, k, l float64
	n = m.G0
	b = n - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(o-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	d = q + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	af = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = A
	Fn9879(m, b+240, b+208, b+192)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+248))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	if base.F64_ne(ag, float64(-1)) != 0 {
		goto e
	}
	i = float64(0)
f:
	if B == 1 {
		goto g
	}
	e = float64(1)
h:
	*(*float64)(unsafe.Add(a, uint32(l0))) = e
	j = float64(0)
	if base.F64_gt(e, j)|base.F64_lt(e, j) != 0 {
		goto i
	}
	g = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	ah = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ah
	if g != 9 {
		goto j
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	Fn8778(m, b+224, b+112)
	a = m.M
	h = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(h+-1) {
		goto k
	}
	k = *(*float64)(unsafe.Add(a, uint32(b)+224))
	l = float64(0)
	if base.F64_gt(k, l)|base.F64_lt(k, l) == 1 {
		goto b
	}
d:
	X = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn8800(m, b+288, b+16, b)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ac
m:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
i:
	m.G0 = b + 2400
	return
a:
	return
e:
	i = float64(1)
	goto f
g:
	e = i
	goto h
j:
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Q
	Fn10157(m, b+256, b+176, 97168, 6257472)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = W
	Fn9870(m, b+304, b+160, b+144, b+128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto m
b:
	G = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = H
	Fn10157(m, b+272, b+80, 97168, 4511904)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	Fn9870(m, b+288, b+64, b+48, b+32)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto l
k:
	if h == 0 {
		goto d
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = F
	s = Fn10003(m, b+96)
	a = m.M
	if s == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn8730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, s, K, L, N, O, P, Q, t, u, R, S, T, v, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, k, w, af, ag, ah, ai, aj int64
	var ak, al, am, an, ao, ap, aq int64
	var ar, b, as, at, au, av, aw, x, ax, l, ay, az, y, d, aA, c int32
	var z, n, aB, aC, aD int32
	var A, g, aE, aF, f, o, B, C, p, h, i, D, j, E, q, F float64
	var G, H, aG, aH, I, aI, J, r float64
	e = 0
	ar = m.G0
	b = ar - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	as = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if as != 0 {
		goto k
	}
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l3))) = s
k:
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	Fn8723(m, b+208, b+160)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto d
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn9188(m, b+224, b+144)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto d
	}
	A = float64(0)
	g = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_eq(g, A) != 0 {
		r = A
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if av != 1 {
		goto l
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l3)))
	f = aE
m:
	o = float64(0)
	if base.F64_gt(f, o)|base.F64_lt(f, o) != 1 {
		h = o
		goto g
	}
	if base.F64_eq(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		p = f
		goto n
	}
	B = float64(0)
	C = base.F64_trunc(f)
	if base.F64_eq(C, B) != 0 {
		h = B
		goto g
	}
	p = C
n:
	if base.F64_eq(p, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto h
	}
	h = p
g:
	if base.F64_eq(h, math.Float64frombits(uint64(0xfff0000000000000))) != 0 {
		goto o
	}
	i = h
p:
	if base.F64_lt(i, float64(0)) == 0 {
		j = i
		goto i
	}
	D = base.F64_add(g, i)
	if base.F64_lt(D, float64(0)) == 0 {
		j = D
		goto i
	}
	j = float64(0)
i:
	if base.F64_lt(j, g) == 0 {
		goto h
	}
	E = *(*float64)(unsafe.Add(a, uint32(l2)))
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	x = base.I32_wrap_i64(t)
	q = j
q:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = q
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	R = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn9193(m, b+176, b+112, b+96)
	a = m.M
	ax = m.ExcPending
	if ax != 0 {
		goto d
	}
	F = *(*float64)(unsafe.Add(a, uint32(b)+176))
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if v != 1 {
		goto r
	}
	if t != 1 {
		goto b
	}
	if base.F64_eq(F, E) != 0 {
		goto c
	}
b:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ae
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	y = b + 224
	d = b + 16
	aA = m.G0
	c = aA - 112
	m.G0 = c
	G = *(*float64)(unsafe.Add(a, uint32(d)))
	H = *(*float64)(unsafe.Add(a, uint32(b)))
	w = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if w != 1 {
		goto s
	}
	if k != 1 {
		goto a
	}
	if base.F64_ne(G, H) != 0 {
		goto a
	}
e:
	I = float64(1)
t:
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(y))) = I
	m.G0 = c + 112
	aI = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.F64_ne(aI, float64(0)) != 0 {
		goto c
	}
	J = base.F64_add(q, float64(1))
	if base.F64_lt(J, g) != 0 {
		q = J
		goto q
	}
h:
	r = float64(0)
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 240
	return
d:
	return
l:
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	Fn9062(m, b+224, b+128)
	a = m.M
	aw = m.ExcPending
	if aw != 0 {
		goto d
	}
	aF = *(*float64)(unsafe.Add(a, uint32(b)+224))
	f = aF
	goto m
c:
	r = float64(1)
	goto f
o:
	i = float64(0)
	goto p
r:
	l = base.I32_wrap_i64(v)
	if l&-129 != 67 {
		goto u
	}
	if x&-129 == 67 {
		goto v
	}
u:
	if l != x {
		goto b
	}
	if l != 4 {
		goto w
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	ay = Fn10146(m, b+80, b+64)
	a = m.M
	if ay == 0 {
		goto c
	}
	goto b
w:
	if base.I32_trunc_sat_f64_u(F) == base.I32_trunc_sat_f64_u(E) {
		goto c
	}
	goto b
v:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	az = Fn10130(m, b+48, b+32)
	a = m.M
	if az == 0 {
		goto b
	}
	goto c
a:
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if aD != 1 {
		goto j
	}
	an = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ao
	Fn8715(m, c+96, c+16)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(c)+96))
	if base.F64_eq(aG, float64(0)) != 0 {
		goto j
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aq
	Fn8715(m, c+96, c)
	a = m.M
	aH = *(*float64)(unsafe.Add(a, uint32(c)+96))
	if base.F64_ne(aH, float64(0)) != 0 {
		goto e
	}
j:
	I = float64(0)
	goto t
s:
	z = base.I32_wrap_i64(k)
	n = base.I32_wrap_i64(w)
	if n&-129 != 67 {
		goto x
	}
	if z&-129 == 67 {
		goto y
	}
x:
	if n != z {
		goto a
	}
	if n != 4 {
		goto z
	}
	af = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ai
	aB = Fn10146(m, c+80, c+64)
	a = m.M
	if aB == 0 {
		goto e
	}
	goto a
y:
	aj = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = am
	aC = Fn10130(m, c+48, c+32)
	a = m.M
	if aC != 0 {
		goto e
	}
	goto a
z:
	if base.I32_trunc_sat_f64_u(G) == base.I32_trunc_sat_f64_u(H) {
		goto e
	}
	goto a
	goto a
}
func Fn8935(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, R, p, S, T, U, aK, d, j, aL, aM, aN, A, aO, V, B int32
	var q, aP, aQ, W, aR, aS, aT, aU, X, Y, C, r, aV, aW, aX, Z int32
	var aY, e, k, aZ, a0, a1, D, a2, aa, E, s, a3, a4, ab, a5, a6 int32
	var a7, a8, t, ac, ad, F, G, ae, a9, af, H, I, u, ag, ba, v int32
	var w, l, ah, ai, n, J, aj, ak, K, al, am, an, L, o, ao, ap int32
	var x, bb, aq, ar, N, as, O, at, au, av, P, Q, y, bc, bd, aw int32
	var ax, ay, az, aA, aB int32
	var aC, aD, be, z, f, b, aE, g, aF, h, i float64
	var aG, bf, bg, aH, bh, bi, bj, bk, aI, bl, bm, aJ int64
	_, _, _, _, _, _ = aM, aR, aU, a0, a5, a8
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	aG = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if aG != 195 {
		aD = aC
		aJ = aG
		goto d
	}
	R = c + base.I32_trunc_sat_f64_u(aC)
	p = *(*int32)(unsafe.Add(a, uint32(R)))
	S = p << 1
	T = S + 6
	if uint32(T) < 8193 {
		goto p
	}
	U = 67
	aK = m.G0
	d = aK - 32
	m.G0 = d
	j = T
e:
	aL = *(*int32)(unsafe.Add(a, _consts[52]))
	if aL != 0 {
		goto q
	}
	Fn10023(m)
	a = m.M
	goto e
d:
	be = *(*float64)(unsafe.Add(a, uint32(l0)))
	H = base.I32_trunc_sat_f64_u(be)
	I = base.I32_trunc_sat_f64_u(aD)
	u = c + I
	ag = *(*int32)(unsafe.Add(a, uint32(u)))
	if ag != -1 {
		L = ag
		goto f
	}
	z = float64(0)
	ba = *(*int32)(unsafe.Add(a, uint32(u)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c+(ba-v)+-4)))
	if w < 0 {
		b = z
		goto a
	}
	l = base.I32_wrap_i64(aJ)
	if 83 <= l {
		goto r
	}
	n = 1
b:
	J = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if -1 < J {
		goto s
	}
	if w < v {
		b = z
		goto a
	}
	f = base.F64_floor(base.F64_div(base.F64_convert_i32_s(w-v), base.F64_convert_i32_u(n)))
	if base.F64_gt(f, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(f, float64(2.147483648e+09)) == 0 {
		goto g
	}
	K = base.I32_trunc_sat_f64_s(f)
t:
	if K < 0 {
		b = z
		goto a
	}
	al = K
u:
	b = base.F64_convert_i32_u(al)
a:
	if base.F64_gt(b, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(b, float64(2.147483648e+09)) == 0 {
		goto h
	}
	L = base.I32_trunc_sat_f64_s(b)
f:
	if uint32(H) < 2147483647 {
		goto v
	}
	o = 2147483647
w:
	aE = base.F64_convert_i32_s(L)
	g = base.F64_add(aE, aE)
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto i
	}
	x = base.I32_trunc_sat_f64_s(g)
x:
	bb = *(*int32)(unsafe.Add(a, uint32(c+H)))
	aF = base.F64_convert_i32_s(bb)
	h = base.F64_sub(base.F64_add(base.F64_add(aF, aF), base.F64_convert_i32_u(o)), base.F64_convert_i32_s(x))
	if base.F64_gt(h, float64(-2.147483649e+09)) == 0 {
		goto j
	}
	if base.F64_lt(h, float64(2.147483648e+09)) == 0 {
		goto j
	}
	N = base.I32_trunc_sat_f64_s(h)
y:
	as = l2 << 1
	O = o + as
	if N < O {
		goto k
	}
	at = 2147483647
	if uint32(I) < uint32(at) {
		goto z
	}
	au = at
A:
	av = 4
	P = O
	Q = o + as + c + av
B:
	if x < 1 {
		ax = O
		goto C
	}
	y = 0
D:
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(Q+y))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(au+c+av+y))))
	if bc != bd {
		goto E
	}
	aw = y + 2
	if aw < x {
		y = aw
		goto D
	}
	ax = P
C:
	i = base.F64_mul(base.F64_convert_i32_s(ax-o), float64(0.5))
	if base.F64_gt(i, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(i, float64(2.147483648e+09)) == 0 {
		goto l
	}
	return base.I32_trunc_sat_f64_s(i)
c:
	ac = c + t
	*(*int32)(unsafe.Add(a, uint32(ac))) = p
	if p == 0 {
		goto F
	}
	ad = 4
	F = ac + ad
	G = R + ad
	ae = p
G:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint16)(unsafe.Add(a, uint32(F))) = uint16(a9)
	af = ae + -1
	if af != 0 {
		F = F + 2
		G = G + 1
		ae = af
		goto G
	}
F:
	aD = base.F64_convert_i32_u(t)
	aJ = 67
	goto d
p:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(S+13)>>3))+uint32(_consts[53]))))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(X<<1)+uint32(_consts[20]))))
	C = X * 12
	r = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21])))
	aV = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[22])))
	if uint32(aV) <= uint32(r) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[21]))) = r + Y
	aW = *(*int32)(unsafe.Add(a, _consts[23]))
	aX = 67
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(r)>>4)))) = uint8(aX)
	t = r
	goto c
I:
	t = W
	goto c
J:
	aR = 0
	aS = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aS
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	bi = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(bi) >> 20)
	aT = *(*int32)(unsafe.Add(a, _consts[56]))
	aU = Fn9991(m, aT, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = d + 32
	goto I
K:
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21]))) = q + V
	aQ = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(aQ+int32(uint32(q)>>4)))) = uint8(U)
	W = q
	goto m
q:
	aM = 0
	bf = *(*int64)(unsafe.Add(a, _consts[57]))
	bg = *(*int64)(unsafe.Add(a, _consts[58]))
	aH = bf + bg
	bh = Fn10050(m)
	a = m.M
	if aH < bh {
		goto L
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 0
	Fn10051(m, aH)
	a = m.M
L:
	if !(uint32(j) < 8193) {
		aN = Fn10052(m, j, U)
		a = m.M
		W = aN
		goto m
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[53]))))
	aO = Fn10048(m, A)
	a = m.M
	if aO == 0 {
		goto J
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(A<<1)+uint32(_consts[20]))))
	B = A * 12
	q = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[21])))
	aP = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[22])))
	if uint32(aP) <= uint32(q) {
		j = V
		goto e
	}
	goto K
H:
	Z = 67
	aY = m.G0
	e = aY - 32
	m.G0 = e
	k = Y
n:
	aZ = *(*int32)(unsafe.Add(a, _consts[52]))
	if aZ != 0 {
		goto M
	}
	Fn10023(m)
	a = m.M
	goto n
N:
	t = ab
	goto c
O:
	a5 = 0
	a6 = *(*int32)(unsafe.Add(a, _consts[54]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = a6
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	bm = *(*int64)(unsafe.Add(a, _consts[55]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(bm) >> 20)
	a7 = *(*int32)(unsafe.Add(a, _consts[56]))
	a8 = Fn9991(m, a7, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = e + 32
	goto N
P:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21]))) = s + aa
	a4 = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(a4+int32(uint32(s)>>4)))) = uint8(Z)
	ab = s
	goto o
M:
	a0 = 0
	bj = *(*int64)(unsafe.Add(a, _consts[57]))
	bk = *(*int64)(unsafe.Add(a, _consts[58]))
	aI = bj + bk
	bl = Fn10050(m)
	a = m.M
	if aI < bl {
		goto Q
	}
	*(*int64)(unsafe.Add(a, _consts[57])) = 0
	Fn10051(m, aI)
	a = m.M
Q:
	if !(uint32(k) < 8193) {
		a1 = Fn10052(m, k, Z)
		a = m.M
		ab = a1
		goto o
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(k+7)>>3))+uint32(_consts[53]))))
	a2 = Fn10048(m, D)
	a = m.M
	if a2 == 0 {
		goto O
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[20]))))
	E = D * 12
	s = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[21])))
	a3 = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	if uint32(a3) <= uint32(s) {
		k = aa
		goto n
	}
	goto P
r:
	if !(85 <= uint32(l)) {
		n = 2
		goto b
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto b
	}
	if l == 90 {
		goto R
	}
	ah = 8
S:
	if l == 89 {
		goto T
	}
	ai = ah
U:
	n = ai
	goto b
R:
	ah = 4
	goto S
T:
	ai = 2
	goto U
g:
	if base.F64_lt(f, float64(0)) != 0 {
		goto V
	}
	aj = 2147483647
W:
	if base.F64_ne(f, f) != 0 {
		goto X
	}
	ak = aj
Y:
	K = ak
	goto t
s:
	if J*n+v <= w {
		al = J
		goto u
	}
	b = z
	goto a
V:
	aj = -2147483648
	goto W
X:
	ak = 0
	goto Y
h:
	if base.F64_lt(b, float64(0)) != 0 {
		goto Z
	}
	am = 2147483647
aa:
	if base.F64_ne(b, b) != 0 {
		goto ab
	}
	an = am
ac:
	L = an
	goto f
Z:
	am = -2147483648
	goto aa
ab:
	an = 0
	goto ac
v:
	o = H
	goto w
i:
	if base.F64_lt(g, float64(0)) != 0 {
		goto ad
	}
	ao = 2147483647
ae:
	if base.F64_ne(g, g) != 0 {
		goto af
	}
	ap = ao
ag:
	x = ap
	goto x
ad:
	ao = -2147483648
	goto ae
af:
	ap = 0
	goto ag
j:
	if base.F64_lt(h, float64(0)) != 0 {
		goto ah
	}
	aq = 2147483647
ai:
	if base.F64_ne(h, h) != 0 {
		goto aj
	}
	ar = aq
ak:
	N = ar
	goto y
ah:
	aq = -2147483648
	goto ai
aj:
	ar = 0
	goto ak
k:
	return -1
z:
	au = I
	goto A
E:
	aA = 2
	aB = P + aA
	if aB <= N {
		P = aB
		Q = Q + aA
		goto B
	}
	goto k
l:
	if base.F64_lt(i, float64(0)) != 0 {
		goto al
	}
	ay = 2147483647
am:
	if base.F64_ne(i, i) != 0 {
		goto an
	}
	az = ay
ao:
	return az
al:
	ay = -2147483648
	goto am
an:
	az = 0
	goto ao
}
func Fn8982(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, r, s, L, N, O, P, Q, R, i, S, T, U, V, t int64
	var W, X, u, Y, Z, aa, d, v, j, ab, ac, ad, w, ae, af, ag int64
	var ah, ai, aj, ak, al, am, x int64
	var an, b, k, ao, l, ap, y, n, e, z, A, aq, c, f, B, ar int32
	var as, C, D, E, o, at, au, av, aw, F, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, G, H, aG, g, I, aH, p, J, K float64
	h = 0
	an = m.G0
	b = an - 272
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k&-129 == 67 {
		goto c
	}
	if k < 6 {
		goto c
	}
	aD = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(k == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aD) == 0) != 0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if ao != 6 {
		goto h
	}
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	if l&-129 == 67 {
		goto d
	}
	if l < 6 {
		goto d
	}
	if base.B2i32(l == 7)&base.B2i32(base.I32_trunc_sat_f64_u(aE) == 0) != 0 {
		goto d
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	s = 4662589008746905600
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	Fn9303(m, b+256, b+144, b+128, 1083501751)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = R
	y = b + 224
	n = b + 112
	e = b + 96
	z = 1
	A = 0
	aq = m.G0
	c = aq - 128
	m.G0 = c
	i = 0
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = i
	f = Fn10106(m, A, 6)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(n)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = T
	Fn10112(m, f, A, c+64)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = U
	V = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = V
	Fn10112(m, f, z, c+48)
	a = m.M
	t = 2
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = t
	Fn10112(m, f, 2, c+32)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if B != 54 {
		goto i
	}
	aF = *(*float64)(unsafe.Add(a, uint32(e)))
	if base.I32_trunc_sat_f64_u(aF) == 89768 {
		goto j
	}
	G = float64(0)
k:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ar == 6 {
		goto l
	}
	H = float64(0)
m:
	g = H
n:
	if base.F64_gt(g, float64(-2.147483649e+09)) == 0 {
		goto g
	}
	if base.F64_lt(g, float64(2.147483648e+09)) == 0 {
		goto g
	}
	C = base.I32_trunc_sat_f64_s(g)
o:
	if C&1 != 0 {
		goto p
	}
	I = base.F64_convert_i32_s(z)
q:
	*(*float64)(unsafe.Add(a, uint32(c)+112)) = I
	u = 1
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = u
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c))) = Y
	Fn10112(m, f, 3, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = 72
	*(*float64)(unsafe.Add(a, uint32(y))) = base.F64_convert_i32_u(f)
	m.G0 = c + 128
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 72
	aH = *(*float64)(unsafe.Add(a, uint32(b)+224))
	D = base.I32_trunc_sat_f64_u(aH)
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(D)
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	o = E + D
	p = float64(0)
r:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn9207(m, b+192, b+80)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(au) < 3 {
		goto e
	}
	av = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if uint32(av) <= 2 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(o)+4))
	d = *(*int64)(unsafe.Add(a, uint32(E+aw)+16))
	if d == 0 {
		goto e
	}
	if 18444492273895866367 < uint64(d) {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
f:
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	ab = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ab
	if 1 < uint64(j+-1) {
		goto t
	}
	J = *(*float64)(unsafe.Add(a, uint32(b)+176))
	K = float64(0)
	if base.F64_gt(J, K)|base.F64_lt(J, K) != 1 {
		goto b
	}
u:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 272
	return
c:
	Fn10017(m, 42, 60712)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = am
	Fn8980(m, b+256, b+160)
	a = m.M
	aA = m.ExcPending
	if aA != 0 {
		goto a
	}
	Fn10017(m, 42, 60752)
	a = m.M
	aB = m.ExcPending
	if aB != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 60800)
	a = m.M
	az = m.ExcPending
	if az != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	W = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = X
	Fn9024(m, c+80, B, c+16)
	a = m.M
	aG = *(*float64)(unsafe.Add(a, uint32(c)+80))
	g = aG
	goto n
j:
	G = float64(1)
	goto k
l:
	H = G
	goto m
g:
	as = Fn10005(m, g)
	a = m.M
	C = as
	goto o
p:
	I = float64(4)
	goto q
e:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = v
	goto f
s:
	if d&4398046511104 != 0 {
		F = b + 256
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto f
b:
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	ae = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = p
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	Fn8979(m, b+256, b+48, b+32, b+16, b)
	a = m.M
	ay = m.ExcPending
	if ay != 0 {
		goto a
	}
	p = base.F64_add(p, float64(1))
	goto r
t:
	if j == 0 {
		goto b
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	ax = Fn10003(m, b+64)
	a = m.M
	if ax != 0 {
		goto u
	}
	goto b
	goto b
}
func Fn9086(m *base.Module, l0 int32, l1 float64, l2 float64) {
	a := m.M
	var Q, c, R, h, d, x, f, i, g, S, y, z, A, B, q, r int32
	var C, D, j, T, U, E, V, k, W, s, F, t, l, X, Y, Z int32
	var aa, ab, ac int32
	var ad, ae, G, H, u int64
	var af, n, I, e, o, J, K, L, p, b, v, N, O, ag, w, P float64
	var ah float64
	Q = m.G0
	c = Q - 16
	m.G0 = c
	if base.F64_lt(l2, float64(2.251799813685248e+15)) != 0 {
		e = l2
		goto h
	}
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	h = R + base.I32_trunc_sat_f64_u(base.F64_add(l2, float64(-2.251799813685248e+15)))
	d = *(*int32)(unsafe.Add(a, uint32(h)+4))
	x = 2
	f = h + 4 + d<<(uint(x)%32)
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	if d != x {
		goto i
	}
	ad = int64(*(*uint32)(unsafe.Add(a, uint32(f+-4))))
	n = base.F64_convert_i64_u(base.I64_extend_i32_u(i)<<32 | ad)
e:
	T = *(*int32)(unsafe.Add(a, uint32(h)))
	if T != 0 {
		goto j
	}
	I = n
k:
	e = I
h:
	if base.F64_lt(e, float64(0)) != 0 {
		goto l
	}
	if base.F64_eq(l1, float64(1)) != 0 {
		goto m
	}
	if base.F64_ne(e, float64(0)) != 0 {
		goto n
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
b:
	m.G0 = c + 16
	return
i:
	if !(3 <= uint32(d)) {
		n = base.F64_convert_i32_u(i)
		goto e
	}
	ae = int64(*(*uint32)(unsafe.Add(a, uint32(f+-4))))
	G = base.I64_extend_i32_u(i)<<32 | ae
	g = base.I32_clz(i)
	if g != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	z = S
	H = G
p:
	A = z << (uint(g) % 32)
	B = base.B2i32(A != 0)
	if d == 3 {
		j = B
		goto c
	}
	if A != 0 {
		j = B
		goto c
	}
	q = 3
	r = h + 8
q:
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	D = base.B2i32(C != 0)
	if C != 0 {
		j = D
		goto c
	}
	if base.B2i32(uint32(d+-1) <= uint32(q)) == 0 {
		q = q + 1
		r = r + 4
		goto q
	}
	j = D
c:
	af = Fn8645(m, base.F64_convert_i64_u(H|base.I64_extend_i32_u(j)), d<<5-g+-64)
	a = m.M
	n = af
	goto e
o:
	y = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	z = y
	H = G<<(uint(base.I64_extend_i32_u(g))%64) | base.I64_extend_i32_u(int32(uint32(y)>>(uint(32-g)%32)))
	goto p
j:
	I = base.F64_neg(n)
	goto k
r:
	Fn10017(m, 45, 6672)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn10017(m, 45, 6640)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if base.F64_ne(l1, float64(0)) == 0 {
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
		*(*int64)(unsafe.Add(a, uint32(l0))) = 0
		goto b
	}
	if base.F64_ne(l1, float64(-1)) != 0 {
		goto s
	}
	U = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	if base.F64_ge(l2, float64(2.251799813685248e+15)) == U {
		goto t
	}
	t = base.I32_trunc_sat_f64_u(base.F64_add(l2, float64(-2.251799813685248e+15)))
f:
	l = *(*int32)(unsafe.Add(a, uint32(E+t)+8))
	o = base.F64_convert_i32_u(l)
	if l < 1 {
		goto g
	}
	if base.F64_ne(o, base.F64_convert_i32_s(l)) != 0 {
		goto g
	}
	K = base.F64_convert_i32_u(l & 1)
u:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	if base.F64_eq(K, float64(0)) != 0 {
		goto v
	}
	L = float64(-1)
w:
	*(*float64)(unsafe.Add(a, uint32(l0))) = L
	goto b
s:
	if base.F64_ge(e, float64(1.073741824e+09)) != 0 {
		goto r
	}
	if base.F64_eq(l1, float64(2)) != 0 {
		goto x
	}
	p = l1
	b = e
	v = float64(1)
y:
	if base.F64_gt(b, float64(0)) == 0 {
		goto d
	}
	if base.F64_le(b, float64(2.147483647e+09)) == 0 {
		goto d
	}
	if base.F64_ne(b, base.F64_trunc(b)) != 0 {
		goto d
	}
	X = base.I32_rem_s(base.I32_trunc_sat_f64_s(b), int32(2))
	O = base.F64_convert_i32_s(X)
z:
	if base.F64_ne(O, float64(1)) != 0 {
		w = v
		goto A
	}
	Fn9010(m, c, 2, v, p)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)))
	w = ag
A:
	P = base.F64_floor(base.F64_mul(b, float64(0.5)))
	if base.F64_ne(P, float64(0)) != 0 {
		goto B
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	goto b
t:
	u = base.I64_trunc_sat_f64_u(base.F64_abs(l2))
	V = 0
	k = Fn10049(m, V, 4)
	a = m.M
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	s = k + W
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = u
	if uint64(u) < 4294967296 {
		goto C
	}
	F = 2
D:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(s))) = base.F64_lt(l2, float64(0))
	if u != 0 {
		t = k
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(E+k)+4)) = 0
	t = k
	goto f
C:
	F = 1
	goto D
g:
	J = base.F64_trunc(base.F64_mul(o, float64(0.5)))
	K = base.F64_copysign(base.F64_sub(o, base.F64_add(J, J)), o)
	goto u
v:
	L = float64(1)
	goto w
x:
	Fn9010(m, l0, 9, float64(1), e)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	goto b
d:
	N = base.F64_trunc(base.F64_mul(b, float64(0.5)))
	O = base.F64_copysign(base.F64_sub(b, base.F64_add(N, N)), b)
	goto z
a:
	return
B:
	Fn9010(m, c, 2, p, p)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(c)))
	p = ah
	b = P
	v = w
	goto y
}
func Fn9143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, s, O, P, Q, t, R, u, v, w, f, j, k, S, T, x float64
	var U, y, d float64
	var V, b, e, W, X, Y, Z, z, aa, ab, A, B, C, ac, h, ad int32
	var l, D, E, F, G, ae, H, n, af, ag, ah, I, ai, aj, ak int32
	var o, J, al, am, an, ao, ap, aq, ar, p, K, L, i, c, as, at int64
	var au, N, av, aw, ax, ay, az, aA, aB, q, aC, r int64
	_, _ = ac, ad
	g = float64(0)
	V = m.G0
	b = V - 160
	m.G0 = b
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	e = base.I32_wrap_i64(o)
	if e&-129 == 67 {
		d = g
		goto b
	}
	if e < 6 {
		d = g
		goto b
	}
	s = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(s) == 0) != 0 {
		d = g
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if J == 0 {
		goto e
	}
	if J != 7 {
		goto k
	}
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(O) == 0 {
		goto e
	}
k:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = o
	al = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	if e == 7 {
		goto f
	}
	if e != 33 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9297(m, b+128, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+136))
	P = *(*float64)(unsafe.Add(a, uint32(b)+128))
	p = ao
	t = P
m:
	if base.I32_wrap_i64(p) != 0 {
		L = p
		u = t
		goto n
	}
o:
	Fn9435(m, b+96, e)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+104))
	if K == 0 {
		d = g
		goto b
	}
	R = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = K
	u = R
n:
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*float64)(unsafe.Add(a, uint32(l1)))
	w = float64(0)
	c = L
	f = u
p:
	B = base.I32_trunc_sat_f64_u(f)
	if c != 7 {
		goto q
	}
	if B == 0 {
		d = w
		goto b
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = f
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = au
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	C = Fn10151(m, b+48, b+32)
	a = m.M
	if C != 2 {
		H = C
		goto g
	}
	ac = base.B2i32(i&4294967295 == 2)
	if i&4294967295 == 2 {
		goto r
	}
	j = v
s:
	h = base.I32_wrap_i64(c)
	ad = base.B2i32(h == 2)
	if h == 2 {
		goto t
	}
	l = h
u:
	if h == 2 {
		goto v
	}
	k = f
w:
	if i&4294967295 == 2 {
		goto x
	}
	N = i
y:
	D = base.I32_wrap_i64(N)
	if D&-129 != 67 {
		goto h
	}
	if l != 1 {
		goto h
	}
	if base.F64_ne(k, float64(0)) != 0 {
		goto c
	}
	E = base.I32_trunc_sat_f64_u(j)
	if E != 0 {
		G = E
		goto i
	}
j:
	d = float64(1)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 160
	return
e:
	Fn10017(m, 42, 60936)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*float64)(unsafe.Add(a, uint32(b)+144))
	z = Z + base.I32_trunc_sat_f64_u(Q)
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(z)+5)))
	aa = *(*int32)(unsafe.Add(a, uint32(z)+8))
	p = ar
	t = base.F64_convert_i32_s(aa)
	goto m
l:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aq
	Fn9295(m, b+144, b+64)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if Y != 7 {
		goto o
	}
	goto f
a:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	av = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = av
	n = base.I32_wrap_i64(c)
	if n == 7 {
		goto d
	}
	if n != 33 {
		goto z
	}
	aw = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	Fn9297(m, b+128, b+16)
	a = m.M
	af = m.ExcPending
	if af != 0 {
		goto a
	}
	ay = *(*int64)(unsafe.Add(a, uint32(b)+136))
	S = *(*float64)(unsafe.Add(a, uint32(b)+128))
	q = ay
	x = S
A:
	if base.I32_wrap_i64(q) != 0 {
		r = q
		y = x
		goto B
	}
C:
	Fn9435(m, b+144, n)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	aC = *(*int64)(unsafe.Add(a, uint32(b)+152))
	U = *(*float64)(unsafe.Add(a, uint32(b)+144))
	r = aC
	y = U
B:
	if r != 0 {
		c = r
		f = y
		goto p
	}
	d = w
	goto b
g:
	if H != 0 {
		goto j
	}
	goto c
r:
	j = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(v))
	goto s
t:
	l = 1
	goto u
v:
	k = base.F64_convert_i32_u(B)
	goto w
i:
	ae = *(*int32)(unsafe.Add(a, uint32(A+G)))
	H = base.B2i32(ae == 0)
	goto g
h:
	if D != 1 {
		goto c
	}
	if l&-129 != 67 {
		goto c
	}
	if base.F64_ne(j, float64(0)) != 0 {
		goto c
	}
	F = base.I32_trunc_sat_f64_u(k)
	if F == 0 {
		goto j
	}
	G = F
	goto i
x:
	N = 1
	goto y
d:
	T = *(*float64)(unsafe.Add(a, uint32(b)+144))
	I = A + base.I32_trunc_sat_f64_u(T)
	aB = int64(*(*uint8)(unsafe.Add(a, uint32(I)+5)))
	ai = *(*int32)(unsafe.Add(a, uint32(I)+8))
	q = aB
	x = base.F64_convert_i32_s(ai)
	goto A
z:
	az = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	Fn9295(m, b+144, b)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if ah != 7 {
		goto C
	}
	goto d
	goto d
}
func Fn9306(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, ai, aj, ak, al, am, an, ao, ap, A, aq, ar, as, at, B, au int64
	var av, aw, ax, ay, az, aA, C, aB, aC, D int64
	var aD, b, E, aE, aF, aG, aH, k, aI, r, c, e, aJ, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, F, G, h, aS, H, I, J, aT, aU, g, K int32
	var s, aV, aW, aX, i, aY, L, l, n, N, aZ, a0, j, o, f, t int32
	var O, a1, a2, a3, a4, a5, a6, P, a7, u, Q, v, p, q, a8, R int32
	var a9, S, ba, bb, T, bc, U, V, bd, W, X, be, bf, bg, Y, Z int32
	var aa, ab, bh, ac, ad, bi, ae, af, bj, bk, bl, ag, bm, bn, w, bo int32
	var bp, bq, x, br, bs, ah, bt, bu, bv int32
	var bw, bx, by, bz, y, bA, d float64
	_, _ = aQ, a2
	z = 0
	aD = m.G0
	b = aD - 144
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	E = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if E == 7 {
		goto g
	}
	if E != 33 {
		goto k
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = al
	Fn9313(m, b+112, b+96, b+80)
	a = m.M
	aE = m.ExcPending
	if aE != 0 {
		goto b
	}
	bw = *(*float64)(unsafe.Add(a, uint32(b)+112))
	if base.F64_ne(bw, float64(0)) != 0 {
		goto a
	}
	Fn10017(m, 42, 70072)
	a = m.M
	aF = m.ExcPending
	if aF != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	D = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
	m.G0 = b + 144
	return
g:
	A = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = base.I32_wrap_i64(A)
	if k < 6 {
		goto a
	}
	if k&-129 == 67 {
		goto a
	}
	aI = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	bx = *(*float64)(unsafe.Add(a, uint32(l1)))
	c = base.I32_trunc_sat_f64_u(bx)
	e = r + c
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aJ&2 == aI {
		goto e
	}
	by = *(*float64)(unsafe.Add(a, uint32(l2)))
	aK = Fn9364(m)
	a = m.M
	aL = m.ExcPending
	if aL != 0 {
		goto b
	}
	aM = Fn9364(m)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto b
	}
	if aK == c {
		goto e
	}
	if aM == base.I32_trunc_sat_f64_u(by) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = 1
e:
	if k != 36 {
		goto l
	}
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn9440(m, b+112, b+48)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto b
	}
l:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aP&16 == 0 {
		goto m
	}
	aQ = 0
	aR = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = aR + 1
m:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if F != 0 {
		goto n
	}
	bz = *(*float64)(unsafe.Add(a, uint32(l2)))
	d = bz
h:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ab = base.I32_trunc_sat_f64_s(d)
o:
	*(*uint8)(unsafe.Add(a, uint32(e)+5)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ab
	if c == 0 {
		goto a
	}
	bh = 0
	ac = *(*int32)(unsafe.Add(a, _consts[52]))
	if ac == bh {
		goto a
	}
	ad = int32(uint32(c) >> 4)
	if uint32(c) < uint32(ac) {
		goto p
	}
	bi = *(*int32)(unsafe.Add(a, _consts[61]))
	ae = int32(uint32(c) >> 5)
	af = bi + ae&134217472 + ae&224
	aB = *(*int64)(unsafe.Add(a, uint32(af)))
	aC = *(*int64)(unsafe.Add(a, uint32(af)+16))
	if aB&(int64(1)<<(uint(base.I64_extend_i32_u(ad))%64))&(aC^-1) == 0 {
		goto q
	}
p:
	bj = *(*int32)(unsafe.Add(a, _consts[62]))
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(bj+int32(uint32(c)>>9)))) = uint8(bk)
q:
	bl = *(*int32)(unsafe.Add(a, _consts[23]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(bl+ad))))
	if ag == 7 {
		goto a
	}
	if ag == 246 {
		goto a
	}
	bm = 7
	bn = *(*int32)(unsafe.Add(a, _consts[63]))
	w = int32(uint32(c) >> 13)
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(bn+w))))
	switch bo + -1 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
d:
	goto a
k:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = an
	Fn9295(m, b+112, b+64)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto b
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ap
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aH != 7 {
		goto a
	}
	goto g
b:
	return
n:
	y = *(*float64)(unsafe.Add(a, uint32(l2)))
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = at
	if k == 7 {
		goto t
	}
	G = 3
u:
	h = Fn9314(m, G, b+32, base.I32_trunc_sat_f64_u(y), 0)
	a = m.M
	aS = m.ExcPending
	if aS != 0 {
		goto b
	}
	H = 0
	I = base.B2i32(h == H)
	J = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if J == H {
		l = h
		n = I
		goto f
	}
	if h == 0 {
		l = h
		n = I
		goto f
	}
	aT = *(*int32)(unsafe.Add(a, _consts[64]))
	aU = *(*int32)(unsafe.Add(a, uint32(r+aT+F*24)+8))
	g = r + aU + 8
	K = h
	s = 1
v:
	aV = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_s(aV)
	B = int64(*(*uint8)(unsafe.Add(a, uint32(g+9))))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = B
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(g+8))))
	aX = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	au = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = au
	i = Fn9314(m, K, b+16, aX, aW)
	a = m.M
	aY = m.ExcPending
	if aY != 0 {
		goto b
	}
	L = base.B2i32(i == 0)
	if uint32(J) <= uint32(s) {
		l = i
		n = L
		goto f
	}
	if i != 0 {
		g = g + 12
		K = i
		s = s + 1
		goto v
	}
	l = i
	n = L
f:
	if n == 0 {
		goto w
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aw
	N = b + 112
	aZ = 0
	a0 = m.G0
	j = a0 - 16
	m.G0 = j
	o = *(*int32)(unsafe.Add(a, _consts[1]))
	bA = *(*float64)(unsafe.Add(a, uint32(b)))
	f = base.I32_trunc_sat_f64_u(bA)
	t = o + f
	O = int32(*(*uint16)(unsafe.Add(a, uint32(t)+6)))
	if O == aZ {
		goto c
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a1&16 == 0 {
		goto x
	}
	a2 = 0
	a3 = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, _consts[60])) = a3 + 1
x:
	a4 = 0
	a5 = *(*int32)(unsafe.Add(a, _consts[64]))
	a6 = *(*int32)(unsafe.Add(a, uint32(o+a5+O*24)+8))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	ax = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(j))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ay
	a7 = Fn9161(m, j)
	a = m.M
	if P == a4 {
		goto y
	}
	u = a6
	Q = P
	v = a7
z:
	p = o + v
	q = o + u
	a8 = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*int32)(unsafe.Add(a, uint32(p))) = a8
	R = 12
	a9 = *(*int32)(unsafe.Add(a, uint32(q+R)))
	*(*int32)(unsafe.Add(a, uint32(p+4))) = a9
	S = 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(q+S))))
	*(*uint8)(unsafe.Add(a, uint32(p+S))) = uint8(ba)
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(q+17))))
	*(*uint8)(unsafe.Add(a, uint32(p+18))) = uint8(bb)
	T = Q + -1
	if T != 0 {
		u = u + R
		Q = T
		v = v + 20
		goto z
	}
y:
	if f == 0 {
		goto c
	}
	bc = 0
	U = *(*int32)(unsafe.Add(a, _consts[52]))
	if U == bc {
		goto c
	}
	V = int32(uint32(f) >> 4)
	if uint32(f) < uint32(U) {
		goto A
	}
	bd = *(*int32)(unsafe.Add(a, _consts[61]))
	W = int32(uint32(f) >> 5)
	X = bd + W&134217472 + W&224
	az = *(*int64)(unsafe.Add(a, uint32(X)))
	aA = *(*int64)(unsafe.Add(a, uint32(X)+16))
	if az&(int64(1)<<(uint(base.I64_extend_i32_u(V))%64))&(aA^-1) == 0 {
		goto B
	}
A:
	be = *(*int32)(unsafe.Add(a, _consts[62]))
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(be+int32(uint32(f)>>9)))) = uint8(bf)
B:
	bg = *(*int32)(unsafe.Add(a, _consts[23]))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(bg+V))))
	if Y == 7 {
		goto c
	}
	if Y == 246 {
		goto c
	}
	Fn10053(m, f, 7)
	a = m.M
c:
	C = 0
	*(*int64)(unsafe.Add(a, uint32(N)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(N))) = C
	m.G0 = j + 16
	d = y
	goto h
t:
	G = 2
	goto u
w:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(l)
	d = y
	goto h
i:
	if base.F64_lt(d, float64(0)) != 0 {
		goto C
	}
	Z = 2147483647
D:
	if base.F64_ne(d, d) != 0 {
		goto E
	}
	aa = Z
F:
	ab = aa
	goto o
C:
	Z = -2147483648
	goto D
E:
	aa = 0
	goto F
j:
	bv = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(bv+int32(uint32(c)>>4)))) = uint8(bm)
	goto d
s:
	if c&8191 != 0 {
		goto d
	}
	goto j
r:
	bp = 0
	bq = *(*int32)(unsafe.Add(a, _consts[65]))
	x = bq + w*12
	br = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if br&8 == bp {
		ah = w
		goto G
	}
	bs = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ah = bs
G:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	bu = base.I32_rem_u_s(c-ah<<13, bt)
	if bu == 0 {
		goto j
	}
	goto d
	goto d
}
func Fn9338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var aq, ar, c, d, B, n, C, e, o, D, E, F, G, p, f, H int32
	var q, I, J, K, L, i, r, g, N, O, P, s, t, Q, R, S int32
	var T, U, u, V, j, W, as, X, v, k, at, Y, w, Z, aa, h int32
	var ab, ac, x, l, au, b, ad, ae, av, af, ag, ah, aw, ai, aj, ax int32
	var ak, al, ay, az, aA, am, aB, aC, y, aD, aE, aF, z, aG, aH, an int32
	var aI, aJ, aK int32
	var aL, aM, ao float64
	var aN, aO, aP, aQ, A, aR, aS, ap int64
	aq = 0
	ar = m.G0
	c = ar - 32
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 5 {
		x = aq
		goto c
	}
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = base.I32_trunc_sat_f64_u(aL)
	C = 2147483647
	if uint32(n) < uint32(C) {
		goto e
	}
	e = C
f:
	o = *(*int32)(unsafe.Add(a, uint32(d+n)))
	if B != 67 {
		goto g
	}
	D = 1
	E = o << (uint(D) % 32)
	if D <= E {
		goto h
	}
	h = 374761393
b:
	ab = (int32(uint32(h)>>15) ^ h) * -2048144777
	ac = (int32(uint32(ab)>>13) ^ ab) * -1028477379
	x = int32(uint32(ac)>>16) ^ ac
c:
	aN = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aQ
	l = Fn9137(m, c+16, c, x, l4)
	a = m.M
	au = m.ExcPending
	if au != 0 {
		goto i
	}
	aM = *(*float64)(unsafe.Add(a, uint32(l1)))
	b = base.I32_trunc_sat_f64_u(aM)
	ad = d + b
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	A = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l3)))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+6)))
	if av != 0 {
		goto j
	}
	af = d + ae + l*20
	*(*uint8)(unsafe.Add(a, uint32(af)+17)) = uint8(A)
	*(*float64)(unsafe.Add(a, uint32(af)+8)) = ao
k:
	if uint32(base.I32_wrap_i64(A)) < 3 {
		goto a
	}
	if b == 0 {
		goto a
	}
	aw = 0
	ai = *(*int32)(unsafe.Add(a, _consts[52]))
	if ai == aw {
		goto a
	}
	aj = int32(uint32(b) >> 4)
	if uint32(b) < uint32(ai) {
		goto l
	}
	ax = *(*int32)(unsafe.Add(a, _consts[61]))
	ak = int32(uint32(b) >> 5)
	al = ax + ak&134217472 + ak&224
	aR = *(*int64)(unsafe.Add(a, uint32(al)))
	aS = *(*int64)(unsafe.Add(a, uint32(al)+16))
	if aR&(int64(1)<<(uint(base.I64_extend_i32_u(aj))%64))&(aS^-1) == 0 {
		goto m
	}
l:
	ay = *(*int32)(unsafe.Add(a, _consts[62]))
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(ay+int32(uint32(b)>>9)))) = uint8(az)
m:
	aA = *(*int32)(unsafe.Add(a, _consts[23]))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(aA+aj))))
	if am == 7 {
		goto a
	}
	if am == 246 {
		goto a
	}
	aB = 7
	aC = *(*int32)(unsafe.Add(a, _consts[63]))
	y = int32(uint32(b) >> 13)
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+y))))
	switch aD + -1 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
a:
	ap = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ap
	*(*int64)(unsafe.Add(a, uint32(l0))) = ap
	m.G0 = c + 32
	return
e:
	e = n
	goto f
g:
	u = e + o
	if o < 4 {
		v = 374761393
		k = e
		goto p
	}
	V = 374761393
	j = e
q:
	W = j + 4
	as = *(*int32)(unsafe.Add(a, uint32(d+4+j)))
	X = base.I32_rotl(as*-1028477379+V, int32(17)) * 668265263
	if j+8 <= u {
		V = X
		j = W
		goto q
	}
	v = X
	k = W
p:
	if u == k {
		w = v
		goto r
	}
	at = *(*int32)(unsafe.Add(a, uint32(d+k)+4))
	Y = -1
	w = base.I32_rotl(at&int32(int64(Y<<(uint((u-k)<<3)%32))^int64(Y))*-1028477379+v, int32(17)) * 668265263
r:
	Z = (int32(uint32(w)>>15) ^ w) * -2048144777
	aa = (int32(uint32(Z)>>13) ^ Z) * -1028477379
	x = int32(uint32(aa)>>16) ^ aa
	goto c
h:
	F = E + e
	G = 0
	p = G
	f = e + 2
	H = G
	q = 374761393
s:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+f+2))))
	J = int32(int64(I&255<<(uint(p)%32)) | int64(H))
	K = p + 8
	if K != 32 {
		i = K
		r = J
		g = q
		goto t
	}
	L = 0
	i = L
	r = L
	g = base.I32_rotl(J*-1028477379+q, int32(17)) * 668265263
t:
	N = int32(uint32(I) >> 8)
	if N == 0 {
		s = i
		t = r
		goto u
	}
	O = int32(int64(N<<(uint(i)%32)) | int64(r))
	P = i + 8
	if P == 32 {
		goto v
	}
	s = P
	t = O
u:
	if F <= f {
		goto w
	}
	S = s
	T = t
	U = g
x:
	p = S
	f = f + 2
	H = T
	q = U
	goto s
w:
	if s == 0 {
		h = g
		goto b
	}
	h = base.I32_rotl(t*-1028477379+g, int32(17)) * 668265263
	goto b
v:
	Q = base.I32_rotl(O*-1028477379+g, int32(17)) * 668265263
	R = 0
	if f < F {
		S = R
		T = R
		U = Q
		goto x
	}
	h = Q
	goto b
i:
	return
j:
	ag = d + ae
	ah = l << 3
	*(*float64)(unsafe.Add(a, uint32(ag+ah+l&-8+8))) = ao
	*(*uint8)(unsafe.Add(a, uint32(ag+l+ah&-64))) = uint8(A)
	goto k
d:
	aK = *(*int32)(unsafe.Add(a, _consts[23]))
	*(*uint8)(unsafe.Add(a, uint32(aK+int32(uint32(b)>>4)))) = uint8(aB)
	goto a
o:
	if b&8191 != 0 {
		goto a
	}
	goto d
n:
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[65]))
	z = aF + y*12
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	if aG&8 == aE {
		an = y
		goto y
	}
	aH = *(*int32)(unsafe.Add(a, uint32(z)+8))
	an = aH
y:
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	aJ = base.I32_rem_u_s(b-an<<13, aI)
	if aJ == 0 {
		goto d
	}
	goto a
	goto a
}
func Fn9339(m *base.Module) int32 {
	b := m.M
	var C, a, h, D, E, F, c, g, i, j, k, G, H, I, J, K int32
	var L, N, O, P, l int32
	var n, o, p, q, r, Q, s, t, u, d, v, R, S, w, e, x int64
	var T, U, y, f, z, V, W, A, B, X, Y, Z, aa int64
	_ = L
	C = m.G0
	a = C - 464
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, _consts[66]))
	if h != 0 {
		l = h
		goto b
	}
	D = 0
	E = *(*int32)(unsafe.Add(b, _consts[1]))
	F = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	c = Fn10049(m, F, 7)
	b = m.M
	g = E + c
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(g))) = 281474977103872
	i = c + 16
	j = 2147483647
	if uint32(i) < uint32(j) {
		goto c
	}
	k = j
d:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = k
	*(*int32)(unsafe.Add(b, _consts[66])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	n = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = n
	o = 4680829356895895552
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = o
	p = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = q
	r = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = r
	Q = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = o
	Fn9338(m, a+400, a+240, a+224, a+208, 10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	s = 4679138857768189952
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = s
	t = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = t
	u = 4680828257384267776
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	d = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	v = 4680828807140081664
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = d
	R = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = S
	Fn9341(m, a+400, a+192, a+176, a+160, a+144, 3)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	w = 4645181540655955968
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = w
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	x = 4676852973094043648
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	T = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = U
	Fn9338(m, a+400, a+128, a+112, a+96, 10)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	y = 4645603753121021952
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = y
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = f
	z = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = f
	V = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	Fn9338(m, a+400, a+80, a+64, a+48, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = 4635329916471083008
	K = *(*int32)(unsafe.Add(b, _consts[68]))
	if K != 0 {
		goto e
	}
	L = Fn9337(m)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
e:
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = A
	B = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = B
	X = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = aa
	*(*int64)(unsafe.Add(b, uint32(a))) = B
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	Fn9338(m, a+400, a+32, a+16, a, 10)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(b, _consts[66]))
	l = P
b:
	m.G0 = a + 464
	return l
c:
	k = i
	goto d
a:
	return 0
}
func Fn9345(m *base.Module, l0 int32) {
	a := m.M
	var u, v, b, d, w, h, c, x, j, y, z, k, l, n, A, o int32
	var B, p, C, D int32
	var q, e, f, r, s, E, F, g, t, G int64
	var i float64
	u = 0
	v = m.G0
	b = v - 144
	m.G0 = b
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	w = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	h = Fn10049(m, w, 7)
	a = m.M
	c = d + h
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	j = 16
	*(*int32)(unsafe.Add(a, uint32(c)+2)) = j
	e = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = e
	y = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = 33686018
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = e
	z = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+21)) = uint16(z)
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = e
	k = h + j
	l = 2147483647
	if uint32(k) < uint32(l) {
		goto b
	}
	n = l
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 7
	i = base.F64_convert_i32_u(h)
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = i
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+23)) = uint8(A)
	o = 514
	*(*uint16)(unsafe.Add(a, uint32(c)+88)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(c)+90)) = 33686018
	*(*uint16)(unsafe.Add(a, uint32(c)+94)) = uint16(o)
	f = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = f
	B = 16
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(B)
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	if p != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = -536561674289128
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[72]))) = -536561674287192
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[73]))) = -536561674287208
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[74]))) = -536561674287224
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = -536561674296624
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[76]))) = -536561674287480
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[77]))) = -536561674287280
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[78]))) = -536561674287288
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[79]))) = -536561674287336
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[80]))) = -536561674287240
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[81]))) = -536561674287352
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[82]))) = -536561674287360
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = -536561674287248
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[84]))) = -536561674289112
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[85]))) = -536561674287264
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[86]))) = -536561674287600
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[87]))) = 16
	*(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[88]))) = 9012937331048464
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = r
	s = 4701760845653213184
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	E = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+120))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = F
	Fn9394(m, b+80, b+48, 2098400, b+32)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
e:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = i
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	t = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = t
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	G = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn9306(m, b+80, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 144
	return
b:
	n = k
	goto c
d:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto e
a:
	return
}
func Fn9397(m *base.Module) int32 {
	b := m.M
	var B, a, e, C, D, E, c, d, f, g, h, F, G, H, I, J int32
	var K, L, N, O, P, Q, i int32
	var j, k, l, n, o, R, p, q, r, s, S, T, t, u, v, w int64
	var U, V, x, W, X, Y, y, z, Z, aa, ab, ac, A, ad, ae, af int64
	var ag, ah int64
	B = m.G0
	a = B - 464
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[89]))
	if e != 0 {
		i = e
		goto b
	}
	C = 0
	D = *(*int32)(unsafe.Add(b, _consts[1]))
	E = int32(*(*uint8)(unsafe.Add(b, _consts[67])))
	c = Fn10049(m, E, 7)
	b = m.M
	d = D + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = C
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977103872
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[89])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = base.F64_convert_i32_u(c)
	j = 4662589008746905600
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = j
	k = 4680897526616817664
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = o
	R = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = k
	Fn9338(m, a+400, a+256, a+240, a+224, 10)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = 4663002425118949376
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = q
	r = 4680898076372631552
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = s
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = T
	Fn9338(m, a+400, a+208, a+192, a+176, 10)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 4677777662373003264
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = u
	v = 4680898626128445440
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = w
	U = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = V
	Fn9338(m, a+400, a+160, a+144, a+128, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = Fn9357(m)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(I)
	x = 7
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = x
	W = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Y
	Fn9306(m, a+400, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	y = 4679426380058853376
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = y
	z = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = z
	Z = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	ab = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ac
	Fn9338(m, a+400, a+80, a+64, a+48, 2)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = 4635329916471083008
	N = Fn9396(m)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(N)
	A = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = A
	ad = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = ah
	Fn9338(m, a+400, a+32, a+16, a, 2)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[89]))
	i = Q
b:
	m.G0 = a + 464
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, w, x, y, z, A, B, C, D int32
	var c, f, E, F, G, H, h, I, J, i, j, K, L, k, N, g int64
	var d, l, O, n, P, Q, o, e, p, q, R, S, T, U, V, W int64
	var X, Y int64
	var r, s, t float64
	u = m.G0
	b = u - 2448
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(v-(b+384)) < 131073 {
		goto d
	}
	Fn8678(m, b+384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	f = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+8)))
	if f != 1 {
		goto g
	}
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
b:
	m.G0 = b + 2448
	return
a:
	return
g:
	G = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn9670(m, b+2432, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	if 1 < uint64(h+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+2432))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto e
	}
	g = f
c:
	switch base.I32_wrap_i64(g) + -4 {
	case 0:
		goto i
	case 1:
		t = float64(1.15564e+06)
		goto f
	default:
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != 1 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = W
	goto b
e:
	i = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	j = 4641803840935428096
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = j
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	Fn9671(m, b+2432, b+176, b+160)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = k
	N = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(l1))) = N
	g = k
	goto c
h:
	if h == 0 {
		g = f
		goto c
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	y = Fn10003(m, b+192)
	a = m.M
	if y == 0 {
		g = f
		goto c
	}
	goto e
f:
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = t
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	l = 4697714075927314432
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	O = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	Fn9234(m, b+352, b+144, b+128)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	n = 4697714385164959744
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	P = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	Fn9234(m, b+336, b+112, b+96)
	a = m.M
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	q = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	Fn9125(m, b+272, b+80, b+64, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = U
	Fn10015(m, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
i:
	t = float64(1.155656e+06)
	goto f
j:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Fn9062(m, l0, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn9695(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, j, B, C, D, E, F, G, H, I, J, K, k int32
	var c, l, f, L, N, O, n, P, Q int32
	var o, R, p, q, e, S, r, T, g float64
	var U, V, s, t, u, W, X, v, w, Y, Z, aa, ab, ac, ad, ae int64
	var af, d, ag, h, x, ah, ai, aj, ak, al, am, i, an, ao int64
	y = m.G0
	b = y - 2256
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(z-(b+192)) < 131073 {
		goto d
	}
	Fn8678(m, b+192)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	j = Fn10115(m, 1141648)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 72
	o = base.F64_convert_i32_u(j)
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = o
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B != 72 {
		goto j
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	R = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(C+base.I32_trunc_sat_f64_u(R))))
	q = base.F64_convert_i32_u(D)
k:
	if base.F64_eq(q, float64(1)) != 0 {
		goto e
	}
b:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ao
l:
	m.G0 = b + 2256
	return
a:
	return
e:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = t
	u = 4658850669212467200
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = u
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	F = Fn10149(m, b+112, b+96)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	if 1 < uint32(F) {
		goto b
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = v
	w = 4697654496140984320
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = w
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	H = Fn10149(m, b+80, b+64)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if 0 < H {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if J != 1 {
		goto m
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
n:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = af
	e = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_gt(e, float64(-1)) == 0 {
		goto f
	}
	if base.F64_lt(e, float64(4.294967296e+09)) == 0 {
		goto f
	}
	c = base.I32_trunc_sat_f64_u(e)
o:
	if 2147483646 < uint32(c) {
		goto g
	}
	if base.F64_ne(e, base.F64_convert_i32_u(c)) != 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	f = l + j
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if uint32(L) <= uint32(c) {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(N) <= uint32(c) {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(l+O+c<<3)))
	if d == 0 {
		goto c
	}
	if 18444492273895866367 < uint64(d) {
		goto p
	}
	g = base.F64_reinterpret_i64(d)
	i = 1
h:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	goto l
q:
	if base.I32_wrap_i64(s) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(p) != 1 {
		goto b
	}
	goto e
j:
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = V
	Fn9872(m, b+2240, b+128)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	s = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if s != 1 {
		goto q
	}
	q = p
	goto k
m:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ad
	Fn9062(m, b+160, b+48)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
f:
	if base.F64_gt(e, float64(0)) != 0 {
		goto r
	}
	k = 0
s:
	c = k
	goto o
r:
	k = -1
	goto s
i:
	am = *(*int64)(unsafe.Add(a, uint32(b)+168))
	T = *(*float64)(unsafe.Add(a, uint32(b)+160))
	g = T
	i = am
	goto h
g:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	Fn9290(m, b+160, b+32, b+16)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto i
c:
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = o
	x = 72
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	ah = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	Fn9424(m, b+160, b, c)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto i
p:
	if d&4398046511104 == 0 {
		goto t
	}
	n = b + 160
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(n))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+168))
	S = *(*float64)(unsafe.Add(a, uint32(b)+160))
	r = S
	h = ag
u:
	if base.I32_wrap_i64(h) != 0 {
		g = r
		i = h
		goto h
	}
	goto c
t:
	r = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	h = int64(uint64(d)>>43) & 255
	goto u
}
func Fn9730(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var u, a, v, w, g, e, x, y, f, z, A, B, C, D int32
	var c, h, i, E, F, G, H, j, k, I, J, l, K, L, n, N int64
	var O, o, P, Q, p, q, d, r, s, R, S, T, U, V, W int64
	var t, X, Y float64
	u = m.G0
	a = u - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto d
	}
	v = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(v-(a+416)) < 131073 {
		goto d
	}
	Fn8678(m, a+416)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	t = *(*float64)(unsafe.Add(b, uint32(l1)))
	g = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if g == 7 {
		goto g
	}
	if g != 0 {
		goto e
	}
	if base.I32_trunc_sat_f64_u(t) == 0 {
		goto f
	}
e:
	V = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = V
	W = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a))) = W
	Fn9672(m, l0, a)
	b = m.M
	D = m.ExcPending
	if D == 0 {
		m.G0 = a + 2464
		return
	}
a:
	return
f:
	e = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	if e < 6 {
		goto b
	}
	X = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(X) == 0) != 0 {
		goto b
	}
	if e|128 == 195 {
		goto b
	}
	h = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	i = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = i
	E = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = h
	Fn9293(m, a+400, a+208, a+192)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
h:
	j = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	k = 4698054409135849472
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	I = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = J
	Fn9233(m, a+384, a+176, a+160)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(b, uint32(a)+392))
	if f < 6 {
		goto c
	}
	Y = *(*float64)(unsafe.Add(b, uint32(a)+384))
	if base.B2i32(f == 7)&base.B2i32(base.I32_trunc_sat_f64_u(Y) == 0) != 0 {
		goto c
	}
	if f|128 == 195 {
		goto c
	}
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = l
	K = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = L
	n = 4663679724281659392
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = l
	Fn9293(m, a+368, a+144, a+128)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
i:
	o = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = o
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = Q
	p = 4698054512215064576
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = o
	Fn9233(m, a+352, a+112, a+96)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	q = 6
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = q
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = d
	r = 7
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = d
	s = 4680777130093576192
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = d
	R = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = S
	Fn9125(m, a+272, a+80, a+64, a+48, a+32)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+280))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = U
	Fn10015(m, a+16)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if base.I32_trunc_sat_f64_u(t) != 0 {
		goto e
	}
	goto f
b:
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = H
	goto h
c:
	N = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = O
	goto i
}
func Fn9773(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, c, u, v, f, e, w, x, y, z, A, B, C, D, k, i int32
	var E, F, o, p int32
	var d, g, h, G, H, l, n, b, q float64
	var j, r, I, J, K, L, N, s, O, P, Q, R, S int64
	_, _, _, _, _, _ = w, x, y, z, E, F
	t = m.G0
	c = t - 2128
	m.G0 = c
	if 33030144 <= uint32(c+64) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(u-(c+64)) < 131073 {
		goto e
	}
	Fn8678(m, c+64)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto b
	}
e:
	d = *(*float64)(unsafe.Add(a, uint32(l1)))
	j = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if j != 1 {
		goto j
	}
	g = float64(1)
	if base.F64_eq(d, float64(9)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(10)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(11)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(12)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(13)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(32)) != 0 {
		b = g
		goto a
	}
	if base.F64_eq(d, float64(160)) != 0 {
		b = g
		goto a
	}
	if base.F64_ne(d, float64(5760)) != 0 {
		goto c
	}
	b = g
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = b
	q = float64(0)
	if base.F64_gt(b, q)|base.F64_lt(b, q) != 0 {
		goto k
	}
	if j != 1 {
		goto l
	}
	p = base.F64_eq(d, float64(65279))
f:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(p)
k:
	m.G0 = c + 2128
	return
b:
	return
c:
	*(*int64)(unsafe.Add(a, uint32(c)+2112)) = 4665729213955833856
	r = 1
	*(*int64)(unsafe.Add(a, uint32(c)+2120)) = r
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if I != r {
		goto m
	}
	G = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_ge(G, float64(8192)) != 0 {
		goto g
	}
d:
	if j != 1 {
		goto n
	}
	l = float64(1)
	if base.F64_eq(d, float64(8232)) != 0 {
		b = l
		goto a
	}
	if base.F64_eq(d, float64(8233)) != 0 {
		b = l
		goto a
	}
	if base.F64_eq(d, float64(8239)) != 0 {
		b = l
		goto a
	}
	if base.F64_eq(d, float64(8287)) != 0 {
		b = l
		goto a
	}
	o = base.F64_eq(d, float64(12288))
h:
	b = base.F64_convert_i32_u(o)
	goto a
j:
	f = base.I32_trunc_sat_f64_u(d)
	h = float64(1)
	e = base.I32_wrap_i64(j)
	w = base.B2i32(e != 1)
	if e != 1 {
		goto o
	}
	if f == 9 {
		b = h
		goto a
	}
o:
	if e != 1 {
		goto p
	}
	if f == 10 {
		b = h
		goto a
	}
p:
	x = base.B2i32(e != 1)
	if e != 1 {
		goto q
	}
	if f == 11 {
		b = h
		goto a
	}
q:
	if e != 1 {
		goto r
	}
	if f == 12 {
		b = h
		goto a
	}
r:
	y = base.B2i32(e != 1)
	if e != 1 {
		goto s
	}
	if f == 13 {
		b = h
		goto a
	}
s:
	if e != 1 {
		goto t
	}
	if f == 32 {
		b = h
		goto a
	}
t:
	z = base.B2i32(e != 1)
	if e != 1 {
		goto u
	}
	if f == 160 {
		b = h
		goto a
	}
u:
	if e != 1 {
		goto c
	}
	if f == 5760 {
		b = h
		goto a
	}
	goto c
i:
	b = float64(1)
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(c)+2112)) = 4665734711513972736
	s = 1
	*(*int64)(unsafe.Add(a, uint32(c)+2120)) = s
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if O != s {
		goto v
	}
	H = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.F64_le(H, float64(8202)) == 0 {
		goto d
	}
	goto i
m:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = K
	L = *(*int64)(unsafe.Add(a, uint32(c)+2112))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(c)+2120))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = N
	A = Fn10149(m, c+48, c+32)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto b
	}
	if 1 < uint32(A) {
		goto d
	}
	goto g
v:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(c)+2112))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	S = *(*int64)(unsafe.Add(a, uint32(c)+2120))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = S
	C = Fn10149(m, c+16, c)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	if C < 1 {
		goto i
	}
	goto d
n:
	k = base.I32_trunc_sat_f64_u(d)
	n = float64(1)
	i = base.I32_wrap_i64(j)
	E = base.B2i32(i != 1)
	if i != 1 {
		goto w
	}
	if k == 8232 {
		b = n
		goto a
	}
w:
	if i != 1 {
		goto x
	}
	if k == 8233 {
		b = n
		goto a
	}
x:
	F = base.B2i32(i != 1)
	if i != 1 {
		goto y
	}
	if k == 8239 {
		b = n
		goto a
	}
y:
	if i != 1 {
		goto z
	}
	if k == 8287 {
		b = n
		goto a
	}
z:
	if i != 1 {
		o = 0
		goto h
	}
	o = base.B2i32(k == 12288)
	goto h
l:
	if base.I32_wrap_i64(j) != 1 {
		p = 0
		goto f
	}
	p = base.B2i32(base.I32_trunc_sat_f64_u(d) == 65279)
	goto f
}
func Fn9779(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B int32
	var c, C, D, E, F, G, H, I, J, d, K, L, N, O, P, Q int64
	var R, S, T, U, e, f, V, W, X, Y, g, h, Z, aa, ab, ac int64
	var ad, ae int64
	var i, j, af, k float64
	_, _ = p, q
	l = m.G0
	a = l - 2448
	m.G0 = a
	if 33030144 <= uint32(a+400) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[0]))
	if uint32(n-(a+400)) < 131073 {
		goto b
	}
	Fn8678(m, a+400)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	p = 0
	C = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(l0))) = C
	q = 8
	D = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	E = *(*int64)(unsafe.Add(b, _consts[93]))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = E
	F = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = F
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn9870(m, a+384, a+240, a+224, a+208)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	Fn10157(m, l0, a+192, 1110304, 6348560)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	if 1 < uint64(d+-1) {
		goto e
	}
	i = *(*float64)(unsafe.Add(b, uint32(l0)))
	j = float64(0)
	if base.F64_gt(i, j)|base.F64_lt(i, j) == 1 {
		goto c
	}
d:
	R = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = S
	Fn10157(m, a+352, a+128, 1110280, 6348704)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = U
	Fn10157(m, a+336, a+112, 1110384, 6348776)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	e = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = e
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = Y
	Fn9694(m, a+320, a+96, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	h = 4611686018427387904
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = g
	Z = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = aa
	Fn9878(m, a+368, a+48, a+32)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
f:
	ab = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a))) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ac
	ad = *(*int64)(unsafe.Add(b, _consts[94]))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ad
	ae = *(*int64)(unsafe.Add(b, _consts[95]))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	Fn9878(m, a+256, a+16, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 195
	B = *(*int32)(unsafe.Add(b, uint32(a)+264))
	af = *(*float64)(unsafe.Add(b, uint32(a)+256))
	if B|base.I32_trunc_sat_f64_u(af) != 0 {
		goto g
	}
	k = float64(1.1418e+06)
h:
	*(*float64)(unsafe.Add(b, uint32(l0))) = k
	m.G0 = a + 2448
	return
a:
	return
c:
	N = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = O
	Fn10157(m, a+352, a+160, 1110304, 6348632)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = Q
	Fn9769(m, a+368, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto f
e:
	if d == 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	t = Fn10003(m, a+176)
	b = m.M
	if t == 0 {
		goto d
	}
	goto c
g:
	k = float64(1.141792e+06)
	goto h
}
func Fn9878(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var T, b, U, V, W, h, X, y, d, z, A, t, Y, Z, aa, B int32
	var ab, ac, C, n, D, E, F, G, ad, H, o, ae, p, q, I, i int32
	var J, K, j, u, af, v, w, ag, L, N, ah, ai, aj, ak int32
	var O, al, am, an, ao, e, ap, x, P, aq, ar, as, at, au, Q, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, f int64
	var k, aH, aI, R, l, S, aJ, r, aK, s, c, aL, g float64
	T = m.G0
	b = T - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(U-(b+192)) < 131073 {
		goto g
	}
	Fn8678(m, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
g:
	O = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(l0))) = O
	W = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if W != 1 {
		goto p
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 80 < h {
		goto q
	}
	if h == 67 {
		goto h
	}
	if h != 72 {
		goto i
	}
	k = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(k, float64(-1)) == 0 {
		goto j
	}
	if base.F64_lt(k, float64(4.294967296e+09)) == 0 {
		goto j
	}
	d = base.I32_trunc_sat_f64_u(k)
r:
	if 2147483646 < uint32(d) {
		goto k
	}
	if base.F64_ne(k, base.F64_convert_i32_u(d)) != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	A = base.I32_trunc_sat_f64_u(aH)
	t = z + A
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(Y) <= uint32(d) {
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if uint32(Z) <= uint32(d) {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t)+4))
	e = *(*int64)(unsafe.Add(a, uint32(z+aa+d<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto s
	}
	g = base.F64_reinterpret_i64(e)
	f = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = b + 2240
	return
a:
	return
c:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aL = *(*float64)(unsafe.Add(a, uint32(b)+176))
	g = aL
	f = aG
	goto b
p:
	aC = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aF
	Fn9290(m, b+176, b+144, b+128)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	goto c
i:
	ay = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aB
	Fn9290(m, b+176, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	goto c
t:
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.F64_gt(l, float64(-1)) == 0 {
		goto l
	}
	if base.F64_lt(l, float64(4.294967296e+09)) == 0 {
		goto l
	}
	n = base.I32_trunc_sat_f64_u(l)
u:
	Q = 0
	S = float64(0)
	if base.F64_ne(l, base.F64_convert_i32_u(n)) != 0 {
		g = S
		f = Q
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[1]))
	aJ = *(*float64)(unsafe.Add(a, uint32(l1)))
	E = D + base.I32_trunc_sat_f64_u(aJ)
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != -1 {
		N = F
		goto v
	}
	av = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	G = b + 112
	r = float64(0)
	ad = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	aK = *(*float64)(unsafe.Add(a, uint32(G)))
	o = H + base.I32_trunc_sat_f64_u(aK)
	ae = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	q = *(*int32)(unsafe.Add(a, uint32(H+(ae-p)+-4)))
	if q < ad {
		c = r
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < I {
		w = I
		goto m
	}
	ax = *(*int64)(unsafe.Add(a, uint32(G)+8))
	i = base.I32_wrap_i64(ax)
	if 83 <= i {
		goto w
	}
	j = 1
f:
	u = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if -1 < u {
		goto x
	}
	if q < p {
		c = r
		goto e
	}
	s = base.F64_floor(base.F64_div(base.F64_convert_i32_s(q-p), base.F64_convert_i32_u(j)))
	if base.F64_gt(s, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(s, float64(2.147483648e+09)) == 0 {
		goto n
	}
	v = base.I32_trunc_sat_f64_s(s)
y:
	if v < 0 {
		c = r
		goto e
	}
	w = v
m:
	c = base.F64_convert_i32_u(w)
e:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto o
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto o
	}
	L = base.I32_trunc_sat_f64_s(c)
z:
	N = L
v:
	if uint32(N) <= uint32(n) {
		g = S
		f = Q
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D+ah+n)+4)))
	g = base.F64_convert_i32_u(ai)
	f = 1
	goto b
j:
	if base.F64_gt(k, float64(0)) != 0 {
		goto A
	}
	y = 0
B:
	d = y
	goto r
h:
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	Fn9060(m, b+176, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto c
q:
	if h == 81 {
		goto t
	}
	if h != 195 {
		goto i
	}
	goto h
A:
	y = -1
	goto B
k:
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	Fn9290(m, b+176, b+64, b+48)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto c
d:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(A)
	P = 72
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = P
	aq = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn9424(m, b+176, b+32, d)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto c
s:
	if e&4398046511104 == 0 {
		goto C
	}
	B = b + 176
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
	ap = *(*int64)(unsafe.Add(a, uint32(b)+184))
	aI = *(*float64)(unsafe.Add(a, uint32(b)+176))
	R = aI
	x = ap
D:
	if base.I32_wrap_i64(x) != 0 {
		g = R
		f = x
		goto b
	}
	goto d
C:
	R = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	x = int64(uint64(e)>>43) & 255
	goto D
l:
	if base.F64_gt(l, float64(0)) != 0 {
		goto E
	}
	C = 0
F:
	n = C
	goto u
E:
	C = -1
	goto F
w:
	if !(85 <= uint32(i)) {
		j = 2
		goto f
	}
	if !(87 <= uint32(i)) {
		j = 4
		goto f
	}
	if i == 90 {
		goto G
	}
	J = 8
H:
	if i == 89 {
		goto I
	}
	K = J
J:
	j = K
	goto f
G:
	J = 4
	goto H
I:
	K = 2
	goto J
n:
	af = Fn10005(m, s)
	a = m.M
	v = af
	goto y
x:
	if u*j+p <= q {
		w = u
		goto m
	}
	c = r
	goto e
o:
	ag = Fn10005(m, c)
	a = m.M
	L = ag
	goto z
}
func Fn10017(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, h, d, e, c, p, q, r, i, j, k, s, t, u int32
	var f, g, v, w int32
	var l, x int64
	n = m.G0
	b = n - 32
	m.G0 = b
	o = 1
	h = int32(*(*uint8)(unsafe.Add(a, _consts[96])))
	d = int32(*(*uint16)(unsafe.Add(a, uint32(h<<(uint(o)%32))+uint32(_consts[20]))))
	e = h * 12
	c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	if uint32(p) <= uint32(c) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = c + d
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[23]))
	if l0 == 250 {
		goto c
	}
	i = q
d:
	if uint32(l0) < 196 {
		goto e
	}
	j = i
f:
	if l0 != 0 {
		goto g
	}
	k = -2
h:
	*(*uint8)(unsafe.Add(a, uint32(r+int32(uint32(c)>>4)))) = uint8(k)
	if l0 != 0 {
		f = c
		goto a
	}
	if d == 0 {
		f = c
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	base.MemoryFill(m, t+c, s, d)
	g = c
i:
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int64)(unsafe.Add(a, uint32(g+v))) = base.I64_extend_i32_u(l1) | -536561674354688
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = base.F64_convert_i32_u(g)
	l = base.I64_extend_i32_s(l0)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	Fn10015(m, b)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto j
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	g = f
	goto i
b:
	u = Fn10019(m, d, l0)
	a = m.M
	f = u
	goto a
c:
	i = l0
	goto d
e:
	j = l0
	goto f
g:
	k = j
	goto h
j:
	return
}
