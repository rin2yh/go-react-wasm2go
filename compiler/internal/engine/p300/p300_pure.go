package p300

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p299"
	"unsafe"
)

func Fn4268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2639256)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101648, 24)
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
	Fn10157(m, b+288, b+160, 6328, 2639328)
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
func Fn4269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2680080)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110224, 16)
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
	Fn10157(m, b+288, b+160, 6328, 2680152)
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
func Fn4315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2668128)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107688, 11)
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
	Fn10157(m, b+288, b+160, 6328, 2668200)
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
func Fn4366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2650056)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102328, 11)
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
	Fn10157(m, b+288, b+160, 6328, 2650128)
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
func Fn4412(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2646384)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104624, 24)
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
	Fn10157(m, b+288, b+160, 6328, 2646456)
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
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2680944)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 110088, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2681016)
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
func Fn4461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2633424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99752, 16)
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
	Fn10157(m, b+288, b+160, 6328, 2633496)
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
func Fn4530(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2674464)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 108032, 13)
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
	Fn10157(m, b+288, b+160, 6328, 2674536)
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
	Fn10157(m, b+320, b+192, 97528, 2634720)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100784, 12)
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
	Fn10157(m, b+288, b+160, 6328, 2634792)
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
func Fn4629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2624784)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98008, 15)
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
	Fn10157(m, b+288, b+160, 6328, 2624856)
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
func Fn4630(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2661144)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102552, 29)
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
	Fn10157(m, b+288, b+160, 6328, 2661216)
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
	Fn10157(m, b+320, b+192, 97528, 2652288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 105536, 16)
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
	Fn10157(m, b+288, b+160, 6328, 2652360)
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
	Fn10157(m, b+320, b+192, 97528, 2654880)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102288, 13)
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
	Fn10157(m, b+288, b+160, 6328, 2654952)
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
	Fn10157(m, b+320, b+192, 97528, 2625000)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98056, 13)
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
	Fn10157(m, b+288, b+160, 6328, 2625072)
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
	Fn10157(m, b+320, b+192, 97528, 2666616)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103312, 27)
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
	Fn10157(m, b+288, b+160, 6328, 2666688)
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
func Fn4808(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2676408)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107984, 13)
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
	Fn10157(m, b+288, b+160, 6328, 2676480)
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
func Fn4858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn4907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn4956(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2684184)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102056, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2684256)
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
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2667696)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103168, 20)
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
	Fn10157(m, b+288, b+160, 6328, 2667768)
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
func Fn5015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn5065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn5066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2676624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107816, 15)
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
	Fn10157(m, b+288, b+160, 6328, 2676696)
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
func Fn5159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2655528)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102984, 25)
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
	Fn10157(m, b+288, b+160, 6328, 2655600)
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
func Fn5160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2684832)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102080, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2684904)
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
func Fn5206(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2643936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103344, 22)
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
	Fn10157(m, b+288, b+160, 6328, 2644008)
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
func Fn5207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2685912)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103672, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2685984)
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
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2660136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102344, 23)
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
	Fn10157(m, b+288, b+160, 6328, 2660208)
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
func Fn5253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2688936)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 107264, 18)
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
	Fn10157(m, b+288, b+160, 6328, 2689008)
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
func Fn5307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2683320)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102440, 24)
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
	Fn10157(m, b+288, b+160, 6328, 2683392)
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
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2655096)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 105704, 4)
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
	Fn10157(m, b+288, b+160, 6328, 2655168)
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
func Fn5353(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn5354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2625648)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98192, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2625720)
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
func Fn5407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2657544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104040, 13)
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
	Fn10157(m, b+288, b+160, 6328, 2657616)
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
func Fn5452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2626440)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98232, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2626512)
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
func Fn5453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2661360)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102376, 23)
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
	Fn10157(m, b+288, b+160, 6328, 2661432)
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
func Fn6117(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6118(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6154(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2637960)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101408, 20)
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
	Fn10157(m, b+288, b+160, 6328, 2638032)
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
func Fn6193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6194(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2662008)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 106768, 11)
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
	Fn10157(m, b+288, b+160, 6328, 2662080)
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
func Fn6278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2660928)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101864, 20)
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
	Fn10157(m, b+288, b+160, 6328, 2661000)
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
func Fn6310(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2636016)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 101088, 17)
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
	Fn10157(m, b+288, b+160, 6328, 2636088)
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
func Fn6651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6696(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2679864)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99976, 22)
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
	Fn10157(m, b+288, b+160, 6328, 2679936)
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
func Fn6739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2626656)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98672, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2626728)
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
func Fn6740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2663880)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104008, 11)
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
	Fn10157(m, b+288, b+160, 6328, 2663952)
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
func Fn6778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2664888)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 102160, 18)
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
	Fn10157(m, b+288, b+160, 6328, 2664960)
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
func Fn6823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2635152)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 100848, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2635224)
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
func Fn6880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2627304)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98856, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2627376)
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
func Fn6881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2687208)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 103192, 20)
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
	Fn10157(m, b+288, b+160, 6328, 2687280)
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
func Fn6930(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6931(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn6977(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn7026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2629680)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 99256, 20)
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
	Fn10157(m, b+288, b+160, 6328, 2629752)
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
func Fn7027(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2645520)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 104456, 15)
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
	Fn10157(m, b+288, b+160, 6328, 2645592)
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
func Fn7077(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
	Fn10157(m, b+320, b+192, 97528, 2642136)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	x = Fn10129(m, b+176, 98400, 14)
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
	Fn10157(m, b+288, b+160, 6328, 2642208)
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
func Fn7140(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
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
func Fn9930(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, d, k, l, n, o, p, q, r, s, t, u, v int32
	var w int32
	var c, x, y, e, z, A, B, C, D, E, F, G, H, I, J, K int64
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj int64
	var f, g float64
	h = m.G0
	b = h - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(i-(b+352)) < 131073 {
		goto d
	}
	Fn8678(m, b+352)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch d + -51 {
	case 0:
		goto f
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	case 4:
		goto j
	case 5:
		goto k
	default:
	}
	if d != 38 {
		goto l
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	Fn8778(m, b+288, b+176)
	a = m.M
	e = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(e+-1) {
		goto m
	}
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	g = float64(0)
	if base.F64_gt(f, g)|base.F64_lt(f, g) == 1 {
		goto c
	}
e:
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ah
	Fn8905(m, b+336, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
n:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
b:
	m.G0 = b + 2400
	return
a:
	return
l:
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	Fn10157(m, b+304, b+48, 5336, 6361880)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ad
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto b
k:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = V
	Fn9002(m, l0, b+272)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	goto b
j:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = T
	Fn9001(m, l0, b+256)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto b
i:
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = R
	Fn9000(m, l0, b+240)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto b
h:
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn8991(m, l0, b+224)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	goto b
g:
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	Fn9003(m, l0, b+208)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	goto b
f:
	J = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	Fn8996(m, l0, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	goto b
c:
	B = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = C
	Fn10157(m, b+320, b+144, 5336, 6356048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = I
	Fn9870(m, b+336, b+128, b+112, b+96)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	goto n
m:
	if e == 0 {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	k = Fn10003(m, b+160)
	a = m.M
	if k == 0 {
		goto e
	}
	goto c
	goto c
}
