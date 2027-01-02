package p302

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p301"
	"unsafe"
)

func Fn138(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, h, c, i, d, e, j, w, x, y, z, A, B int32
	var C, D, g, k, l, E, F, G, H, I, J, K, L int32
	var N, O, n, P, Q, R, o, p, S, T, U, V, W, X, Y, Z int64
	var q, f, aa, r, ab, ac, ad, ae, af, ag, s int64
	var ah, ai, aj float64
	t = m.G0
	b = t - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	h = 1
	c = Fn10114(m, l1, h)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = O
	i = 2
	Fn9120(m, b+256, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+256))
	e = d + base.I32_trunc_sat_f64_u(ah)
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[1])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 474464)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(w)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = n
	P = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+240, b+160, 2291136, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+240, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Fn10113(m, A+3967, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	C = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if C == z {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+272, b+80, 474488, b+64, 4303032, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 37
	g = d + c
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(k)
	l = d + k
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+2752)))
	ai = *(*float64)(unsafe.Add(a, uint32(l)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = q
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	aa = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+192, b+48, b+32)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+192))
	r = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(r)
	*(*float64)(unsafe.Add(a, uint32(g)+8)) = aj
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto f
	}
	Fn10056(m, c)
	a = m.M
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = ac
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	H = Fn10113(m, G+3966, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(H)
	I = *(*int32)(unsafe.Add(a, uint32(b)+280))
	if I == F {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9166(m, b+192, b+16, 475128, b, 4303680, 1)
	a = m.M
	J = m.ExcPending
	if J == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2336
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(j)
	goto d
g:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 206824)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2184144, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1080, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2899752, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+560)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+624)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+616))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var u, b, v, w, x, d, y, k, z, A, l, e, f, B, g, i int32
	var C, n, o, p, D, E int32
	var j, q, F, G, h, H, I, J, K, L, N, O, P, Q, R, S int64
	var T, U, V, W, X, Y, Z, aa, r, s, ab, ac, ad, ae, af, ag int64
	var t int64
	var ah, c, ai, aj, ak, al float64
	u = m.G0
	b = u - 2256
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+176)) < 131073 {
		goto d
	}
	Fn8678(m, b+176)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto b
	}
d:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if q == j {
		goto e
	}
	if q != 7 {
		goto i
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(ah) == 0 {
		goto e
	}
i:
	F = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = G
	Fn10157(m, b+160, b+144, 162928, 3235704)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto b
	}
	c = *(*float64)(unsafe.Add(a, uint32(b)+160))
	h = *(*int64)(unsafe.Add(a, uint32(b)+168))
	d = base.I32_wrap_i64(h)
	if d != 7 {
		goto j
	}
	if base.I32_trunc_sat_f64_u(c) == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c
	H = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = I
k:
	k = *(*int32)(unsafe.Add(a, uint32(b)+2248))
	if d&-129 != 67 {
		goto f
	}
	if k&-129 != 67 {
		goto f
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	z = Fn10130(m, b+96, b+80)
	a = m.M
	if z == 0 {
		goto a
	}
c:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2256
	return
b:
	return
a:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = W
	l = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto l
	}
	f = l
m:
	if f == 0 {
		g = l
		goto n
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(e+f)+6)))
	g = B
n:
	if g == 0 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+g<<2&28)+uint32(_consts[5])))
	if int32(uint32(i)>>16) != g {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+f)+12))
	n = e + C
	o = i & 65535
	p = o << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = Y
	al = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = al
h:
	r = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = s
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	Fn9876(m, b+2224, b+48, b+32, b+16, b)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto b
	}
	goto c
e:
	Fn10017(m, 42, 96968)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto b
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = c
	J = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+2240)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	if h != 1 {
		goto k
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	if L != 1 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.F64_ne(c, ai) != 0 {
		goto a
	}
	goto c
f:
	if d != k {
		goto a
	}
	if d != 4 {
		goto o
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+2240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	A = Fn10146(m, b+128, b+112)
	a = m.M
	if A != 0 {
		goto a
	}
	goto c
o:
	aj = *(*float64)(unsafe.Add(a, uint32(b)+2240))
	if base.I32_trunc_sat_f64_u(c) == base.I32_trunc_sat_f64_u(aj) {
		goto c
	}
	goto a
l:
	f = base.I32_trunc_sat_f64_u(ak)
	goto m
g:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	Fn9162(m, b+2224, b+64, 281544, 3235776)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto b
	}
	goto h
	goto h
}
func Fn450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[6])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 210544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2188320, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1128, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2921424, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+336)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+328))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+288)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+280))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn461(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, y, z, h, d, e, A, f, g, B, i, j, k, C, D int32
	var E, l, F, G, H, I int32
	var c, J, K, L, N, n, o, p, q, O, P, r, Q, R, s, S int64
	var T, U, t, u, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	var af, ag, v, w, ah float64
	x = m.G0
	b = x - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	h = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	af = *(*float64)(unsafe.Add(a, uint32(l2)))
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if J == 7 {
		goto f
	}
	e = h
g:
	if e == 0 {
		f = h
		goto h
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = A
h:
	if f == 0 {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[7])))
	if int32(uint32(g)>>16) != f {
		goto d
	}
	B = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	i = d + B
	j = g & 65535
	k = j << 3
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = K
	ag = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ag
i:
	n = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	p = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = p
	q = 4681762292512063488
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	Fn9870(m, l0, b+160, b+144, b+128)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(r+-1) {
		goto j
	}
	v = *(*float64)(unsafe.Add(a, uint32(l0)))
	w = float64(0)
	if base.F64_gt(v, w)|base.F64_lt(v, w) != 1 {
		goto b
	}
e:
	m.G0 = b + 2368
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(af)
	goto g
d:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	Fn9162(m, b+240, b+176, 310312, 3644808)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto i
b:
	l = d + l1
	ah = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ah
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = s
	S = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	Fn10157(m, b+272, b+96, 376, 3644880)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = U
	Fn8763(m, b+208, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = t
	u = 4688825417769943040
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn9218(m, b+256, b+64, b+48, b+32)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9881(m, b+240, b+16, b)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ae
	goto e
j:
	if r == 0 {
		goto b
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	E = Fn10003(m, b+112)
	a = m.M
	if E != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn667(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, p, c, e, f, F, g, l, G, q, r, s, H int32
	var I, J, t, d, K, h, n, L, u, v, w, x, N, O int32
	var i, P, Q, o, R, S, T, U, V, j, y, W, X, Y, k, Z int64
	var aa, ab, ac, ad, ae, z, af, ag, ah, ai, A int64
	var aj, ak, B, al, am, an float64
	C = m.G0
	b = C - 2352
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+272)) < 131073 {
		goto c
	}
	Fn8678(m, b+272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = i
	p = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	e = c + l1
	P = int64(*(*uint8)(unsafe.Add(a, uint32(e)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = P
	aj = *(*float64)(unsafe.Add(a, uint32(e)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aj
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if Q == 7 {
		goto f
	}
	f = p
g:
	if f == 0 {
		g = p
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = F
h:
	B = *(*float64)(unsafe.Add(a, uint32(l2)))
	o = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if g == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[8])))
	if int32(uint32(l)>>16) != g {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + G
	r = l & 65535
	s = r << 3
	R = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2344)) = R
	al = *(*float64)(unsafe.Add(a, uint32(q+s+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2336)) = al
i:
	U = *(*int64)(unsafe.Add(a, uint32(b)+2344))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2336))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
	am = *(*float64)(unsafe.Add(a, uint32(e)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = am
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	y = int64(*(*uint8)(unsafe.Add(a, uint32(e)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = j
	W = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9870(m, b+208, b+128, b+112, b+96)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = k
	Z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	Fn9876(m, b+192, b+80, b+64, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if base.I32_wrap_i64(o) == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2328)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+2320)) = B
	t = 0
	if o == 7 {
		goto k
	}
	d = t
l:
	if d == 0 {
		h = t
		goto m
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	h = K
m:
	if h == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[9])))
	if int32(uint32(n)>>16) != h {
		goto e
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+200))
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	u = c + L
	v = n & 65535
	w = 3
	x = v << (uint(w) % 32)
	an = *(*float64)(unsafe.Add(a, uint32(b)+192))
	*(*float64)(unsafe.Add(a, uint32(u+x+n&65528)+8)) = an
	*(*uint8)(unsafe.Add(a, uint32(u+v+x&524224))) = uint8(z)
	if uint32(base.I32_wrap_i64(z)) < uint32(w) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2352
	return
a:
	return
f:
	f = base.I32_trunc_sat_f64_u(ak)
	goto g
d:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn9162(m, b+2336, b+144, 469768, 4247664)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	d = base.I32_trunc_sat_f64_u(B)
	goto l
e:
	af = *(*int64)(unsafe.Add(a, uint32(b)+2320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9166(m, b+2336, b+16, 469768, b, 4247736, 1)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, b, z, A, l, c, d, B, e, f, C, n, o, p, D, q int32
	var E, F, G, H, I, J, K int32
	var r, L, N, O, P, Q, R, S, g, s, T, U, h, V, W, X int64
	var Y, i, Z, aa, ab, ac, ad, j, t, ae, af, ag, ah, ai, aj int64
	var ak, al, am, u, k, v, w, x float64
	y = m.G0
	b = y - 2240
	m.G0 = b
	if 33030144 <= uint32(b+176) {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+176)) < 131073 {
		goto d
	}
	Fn8678(m, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	r = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = N
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ak = *(*float64)(unsafe.Add(a, uint32(l2)))
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if O == 7 {
		goto f
	}
	d = l
g:
	if d == 0 {
		e = l
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = B
h:
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[10])))
	if int32(uint32(f)>>16) != e {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	n = c + C
	o = f & 65535
	p = o << 3
	P = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	q = n + p + f&65528 + 8
	g = P
i:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	al = *(*float64)(unsafe.Add(a, uint32(q)))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = al
	s = g
j:
	if base.I32_wrap_i64(s) != 72 {
		goto k
	}
	am = *(*float64)(unsafe.Add(a, uint32(b)+144))
	E = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(am))))
	k = base.F64_convert_i32_u(E)
l:
	v = float64(0)
	if base.F64_gt(k, v)|base.F64_lt(k, v) != 1 {
		goto c
	}
b:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K == 0 {
		goto m
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2240
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(ak)
	goto g
e:
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = R
	Fn9162(m, b+2224, b+112, 463288, 4188192)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	q = b + 2224
	g = S
	goto i
c:
	X = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn10157(m, b+128, b+64, 428544, 4188264)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	Z = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	if 1 < uint64(i+-1) {
		goto o
	}
	w = *(*float64)(unsafe.Add(a, uint32(b)+128))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
p:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn10157(m, b+2224, b+32, 463288, 4188336)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	t = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = t
	s = j & 4294967295
	goto j
q:
	if h == 0 {
		goto c
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	G = Fn10003(m, b+80)
	a = m.M
	if G != 0 {
		goto b
	}
	goto c
k:
	T = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn9872(m, b+2224, b+96)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	h = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+2224)) = u
	if 1 < uint64(h+-1) {
		goto q
	}
	k = u
	goto l
o:
	if i == 0 {
		goto b
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	I = Fn10003(m, b+48)
	a = m.M
	if I == 0 {
		goto b
	}
	goto p
m:
	ai = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
	goto n
}
func Fn1350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, t, u, g, d, v, w, x, y, h, z, A, B, C int32
	var e, i, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, j, f, W, X, Y, k, Z, aa, l, n, o, c int64
	var p, ab, ac, ad int64
	var ae, af, q, r, ag float64
	s = m.G0
	b = s - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = i
	ae = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = ae
	if i != 6 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	Fn8974(m, b+384, b+176, b+160, b+144)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	h = g + y
	j = int64(*(*uint8)(unsafe.Add(a, uint32(h)+32)))
	af = *(*float64)(unsafe.Add(a, uint32(h)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = af
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = j
	W = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn9870(m, b+352, b+128, b+112, b+96)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+360))
	if 1 < uint64(k+-1) {
		goto g
	}
	q = *(*float64)(unsafe.Add(a, uint32(b)+352))
	r = float64(0)
	if base.F64_gt(q, r)|base.F64_lt(q, r) == 1 {
		goto b
	}
d:
	m.G0 = b + 2464
	return
a:
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = K
	Fn10157(m, b+368, b+256, 26152, 6244224)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	Fn9876(m, b+384, b+240, b+224, b+208, b+192)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto f
b:
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	ag = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = ag
	n = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = n
	o = 6
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = o
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	p = 7
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	ab = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	Fn9118(m, b+320, b+64, b+48, b+32, b+16)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	Fn10015(m, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if k == 0 {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	A = Fn10003(m, b+80)
	a = m.M
	if A == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn1389(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, x, y, z, A, B, C, h, c, d, D, e, g, E, i int32
	var j, k, F, G, H, I, J int32
	var f, K, L, N, O, l, P, Q, R, S, n, T, U, V, W, X int64
	var Y, Z, aa, o, p, q, r, ab, ac, ad, ae, af, ag, ah, ai int64
	var s, t, u, v, aj, ak float64
	w = m.G0
	b = w - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(x-(b+256)) < 131073 {
		goto c
	}
	Fn8678(m, b+256)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
c:
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = L
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = f
	N = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	Fn10157(m, b+240, b+160, 98312, 3635520)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(l+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+240))
	t = float64(0)
	if base.F64_gt(s, t)|base.F64_lt(s, t) == 1 {
		goto d
	}
b:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	h = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if X == 7 {
		goto h
	}
	d = h
i:
	if d == 0 {
		e = h
		goto j
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = D
j:
	if e == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[11])))
	if int32(uint32(g)>>16) != e {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	i = c + E
	j = g & 65535
	k = j << 3
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(i+j+k&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	ak = *(*float64)(unsafe.Add(a, uint32(i+k+g&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ak
k:
	o = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	r = 4681491262895816704
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	Fn9876(m, l0, b+80, b+64, b+48, b+32)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != 0 {
		goto l
	}
	Fn10017(m, 42, 96824)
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
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	Fn10157(m, b+224, b+128, 97528, 3635592)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(n+-1) {
		goto m
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+224))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) != 1 {
		goto b
	}
	goto f
g:
	if l == 0 {
		goto b
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	A = Fn10003(m, b+144)
	a = m.M
	if A == 0 {
		goto b
	}
	goto d
m:
	if n == 0 {
		goto b
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	C = Fn10003(m, b+112)
	a = m.M
	if C != 0 {
		goto f
	}
	goto b
h:
	d = base.I32_trunc_sat_f64_u(aj)
	goto i
e:
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aa
	Fn9162(m, b+192, b+96, 245008, 3635664)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto k
l:
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9166(m, b+192, b+16, 98312, b, 3635736, 1)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	m.G0 = b + 2304
	return
}
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, G, H, l, c, e, I, f, j, J, n, o, p int32
	var K, L, N, O, d, q, g, P, h, k, Q, r, s, t, R, S int32
	var i, u, T, U, V, W, X, Y, Z, v, aa, ab, ac, w, ad, ae int64
	var af, ag, ah, ai, x, y, aj, ak int64
	var z, A, al, am, B, C, an, ao float64
	D = m.G0
	b = D - 2208
	m.G0 = b
	if 33030144 <= uint32(b+144) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+144)) < 131073 {
		goto c
	}
	Fn8678(m, b+144)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = i
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(u+-1) {
		goto j
	}
	z = *(*float64)(unsafe.Add(a, uint32(l3)))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) == 1 {
		goto d
	}
e:
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto k
	}
	e = l
l:
	if e == 0 {
		f = l
		goto m
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
m:
	if f == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[12])))
	if int32(uint32(j)>>16) != f {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + J
	o = j & 65535
	p = o << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = W
	am = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = am
n:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Z
	v = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = v
	aa = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn10157(m, b+128, b+80, 97528, 3426000)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn1479(m, b+2192, b+64)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	if 1 < uint64(w+-1) {
		goto o
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+2192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		d = c
		goto b
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
p:
	m.G0 = b + 2208
	return
a:
	return
b:
	q = 0
	an = *(*float64)(unsafe.Add(a, uint32(l2)))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if af == 7 {
		goto q
	}
	g = q
r:
	if g == 0 {
		h = q
		goto s
	}
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = P
s:
	if h == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[13])))
	if int32(uint32(k)>>16) != h {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	r = d + Q
	s = k & 65535
	t = s << 3
	ag = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2200)) = ag
	ao = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2192)) = ao
i:
	x = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9881(m, l0, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto p
d:
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	d = H
	goto b
j:
	if u == 0 {
		goto e
	}
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	G = Fn10003(m, b+112)
	a = m.M
	if G == 0 {
		goto e
	}
	goto d
k:
	e = base.I32_trunc_sat_f64_u(al)
	goto l
f:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn9162(m, b+2192, b+96, 245536, 3425928)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto n
o:
	if w == 0 {
		goto g
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+2200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	O = Fn10003(m, b+48)
	a = m.M
	if O == 0 {
		goto g
	}
	d = c
	goto b
q:
	g = base.I32_trunc_sat_f64_u(an)
	goto r
h:
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn9162(m, b+2192, b+32, 269720, 3426072)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn1533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, g, d, v, w, x, y, z, A, B, e, f, h int32
	var i, C, D, E int32
	var c, j, F, G, H, I, J, k, K, L, l, N, O, P, Q, R int64
	var S, T, U, V, W, n, X, Y, Z, aa, ab, ac, ad, ae, af, ag int64
	var ah, o int64
	var ai, p, q, r float64
	s = m.G0
	b = s - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = g + l1
	ai = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ai
	j = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	F = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = H
	Fn9305(m, b+336, b+224, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	Fn10157(m, b+320, b+192, 3104, 4503624)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(k+-1) {
		goto e
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto d
	}
b:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2416
	return
a:
	return
d:
	l = int64(*(*uint8)(unsafe.Add(a, uint32(d)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = l
	r = *(*float64)(unsafe.Add(a, uint32(d)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = r
	if l != 72 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(g+base.I32_trunc_sat_f64_u(r))+12))
	if y == 0 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = O
	Fn10157(m, b+288, b+96, 111680, 4503696)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	Fn9870(m, b+256, b+80, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto b
e:
	if k == 0 {
		goto b
	}
	K = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	x = Fn10003(m, b+176)
	a = m.M
	if x == 0 {
		goto b
	}
	goto d
f:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ab
	Fn10157(m, b+272, b+160, 111680, 6257400)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn9870(m, b+256, b+144, b+128, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto b
g:
	B = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	e = Fn10049(m, B, 72)
	a = m.M
	f = g + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	h = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + h
	i = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn10109(m, e, i, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(e)
	n = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	Fn9301(m, b+256, b+h, b)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn1619(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, k, c, d, H, e, i, I, l, n, o, J, K int32
	var L, p, f, N, g, j, O, q, r, s, P, Q int32
	var h, R, S, T, U, t, u, v, w, V, W, x, X, Y, Z, aa int64
	var ab, ac, y, z, A, B, ad, ae, af, ag int64
	var ah, ai, C, D, aj, ak float64
	E = m.G0
	b = E - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto h
	}
	d = k
i:
	if d == 0 {
		e = k
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = H
j:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[15])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + I
	n = i & 65535
	o = n << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	ai = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ai
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(x+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	m.G0 = b + 2272
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ah)
	goto i
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn9162(m, b+176, b+128, 267832, 3530544)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
e:
	p = 0
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto m
	}
	f = p
n:
	if f == 0 {
		g = p
		goto o
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = N
o:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[16])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + O
	r = j & 65535
	s = r << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ak = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ak
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = 4683245533697933312
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn9870(m, b+176, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto b
l:
	if x == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	L = Fn10003(m, b+64)
	a = m.M
	if L == 0 {
		goto b
	}
	goto e
m:
	f = base.I32_trunc_sat_f64_u(aj)
	goto n
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn9162(m, b+176, b+48, 267872, 3530616)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, k, c, d, H, e, i, I, l, n, o int32
	var J, K, p, f, g, L, h, j, N, q, r, s, O, P, Q int32
	var R, S, T, U, V, W, X, Y, t, u, v, w, Z, aa, ab, ac int64
	var ad, ae, x, y, z, A, af, ag, ah, ai, B int64
	var aj, ak, al, am float64
	C = m.G0
	b = C - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn10157(m, b+224, b+144, 139696, 3952680)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	G = Fn10129(m, b+128, 162592, 4)
	a = m.M
	if G == 0 {
		goto e
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l2)))
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if V == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = H
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[17])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + I
	n = i & 65535
	o = n << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	ak = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ak
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = 4631248529308778496
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	Fn9870(m, b+192, b+96, b+80, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Q == 0 {
		goto k
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
l:
	m.G0 = b + 2288
	return
a:
	return
e:
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ab == 7 {
		goto m
	}
	g = p
n:
	if g == 0 {
		h = p
		goto o
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f+g)+6)))
	h = L
o:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f+h<<2&28)+uint32(_consts[18])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+g)+12))
	q = f + N
	r = j & 65535
	s = r << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	am = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = am
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	z = 4631530004285489152
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	Fn9870(m, b+192, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
f:
	d = base.I32_trunc_sat_f64_u(aj)
	goto g
c:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9162(m, b+192, b+112, 444056, 3952752)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto i
m:
	g = base.I32_trunc_sat_f64_u(al)
	goto n
d:
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn9162(m, b+192, b+48, 444056, 3952824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto p
k:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	goto l
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var u, b, v, w, x, c, y, z, A, B, C, D, E, F, g int32
	var d, i, G, H, I, J, K, L, N, j, O, P, k, Q, R, S int64
	var l, n, T, U, V, W, e, o, X, Y, Z, aa, ab, p, ac, ad int64
	var ae, h, q, r, af, ag, s, t, f float64
	u = m.G0
	b = u - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	c = x + l1
	ae = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ae
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int64)(unsafe.Add(a, uint32(l2)))
	I = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = G
	Fn9878(m, b+336, b+224, b+208)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = N
	Fn9886(m, b+288, b+192, b+176)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if 1 < uint64(j+-1) {
		goto f
	}
	h = float64(0)
	q = *(*float64)(unsafe.Add(a, uint32(b)+288))
	if base.F64_gt(q, h)|base.F64_lt(q, h) == 1 {
		goto d
	}
	f = h
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 2416
	return
a:
	return
d:
	af = *(*float64)(unsafe.Add(a, uint32(c)+200))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = af
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+208)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = k
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	Fn9878(m, b+272, b+144, b+128)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = l
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = U
	Fn9900(m, b+320, b+112, b+96)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = W
	Fn10157(m, b+304, b+80, 3152, 4368624)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(c)+232))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ag
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	o = int64(*(*uint8)(unsafe.Add(a, uint32(c)+240)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9876(m, b+256, b+64, b+48, b+32, b+16)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(p+-1) {
		goto g
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+256))
	t = float64(0)
	g = base.F64_gt(s, t) | base.F64_lt(s, t) ^ 1
e:
	f = base.F64_convert_i32_u(g)
	goto b
f:
	r = float64(0)
	if j == 0 {
		f = r
		goto b
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	A = Fn10003(m, b+160)
	a = m.M
	if A == 0 {
		f = r
		goto b
	}
	goto d
g:
	if base.B2i32(p == 0) != 0 {
		g = 1
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	F = Fn10003(m, b)
	a = m.M
	g = base.B2i32(F == 0)
	goto e
}
func Fn2025(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, o, p, q, r, s, t int32
	var u, v, w int32
	var c, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, d int64
	var ai, aj float64
	e = m.G0
	b = e - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(f-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	g = m.ExcPending
	if g != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = A
	Fn10157(m, b+320, b+224, 97528, 3752592)
	a = m.M
	h = m.ExcPending
	if h != 0 {
		goto a
	}
	B = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = E
	Fn2026(m, b+240, b+208, b+192)
	a = m.M
	i = m.ExcPending
	if i != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = G
	Fn10157(m, b+336, b+176, 430584, 3752664)
	a = m.M
	j = m.ExcPending
	if j != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	k = Fn10129(m, b+160, 127592, 1)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = K
	if k == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	Fn10157(m, b+304, b+144, 430584, 3752736)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if n == 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn9166(m, b+288, b+128, 430584, b+112, 3752808, 1)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
g:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2400
	return
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10017(m, 42, 96824)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn10157(m, b+304, b+96, 430584, 3752880)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	Fn2024(m, b+288, b+80)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Fn10157(m, b+272, b+64, 430584, 3752952)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	if Y != 1 {
		goto c
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+280))
	if Z != 1 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 1
	ai = *(*float64)(unsafe.Add(a, uint32(b)+288))
	aj = *(*float64)(unsafe.Add(a, uint32(b)+272))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_add(ai, aj)
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if t == 0 {
		goto h
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9166(m, b+240, b+16, 430584, b, 3753024, 1)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	goto g
c:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ad
	Fn9558(m, b+256, b+48, b+32)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn2179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, b, x, y, l, n, f, z, o, A, B, C, D, E, F, G int32
	var p, q, k, g, H, I, J, K, c, r, L, h, e, i, N, O int32
	var P, Q, R, S, T int32
	var U float64
	var s, V, W, X, t, u, Y, Z, aa, ab, j, ac, ad, ae, af, d int64
	var ag, ah, ai, aj, ak, al, am, an, v int64
	w = m.G0
	b = w - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, _consts[3]))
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
	l = 2
	Fn9120(m, b+336, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(b)+336))
	f = n + base.I32_trunc_sat_f64_u(U)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(l)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(z)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	if o != 0 {
		goto c
	}
	A = Fn10115(m, 454568)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(A)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn9394(m, b+304, b+192, 2269536, b+176)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	u = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	Fn9304(m, b+304, b+160, b+144, b+128)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D == 0 {
		goto e
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = j
	Fn9166(m, b+304, b+112, 454592, b+96, 4052112, 1)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = af
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = 4
	p = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p<<1)+uint32(_consts[21]))))
	k = p * 12
	g = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22])))
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[23])))
	if uint32(H) <= uint32(g) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = g + q
	I = *(*int32)(unsafe.Add(a, _consts[24]))
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(I+int32(uint32(g)>>4)))) = uint8(J)
	c = g
g:
	r = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	h = L + c
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	e = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	N = Fn10113(m, i+3493, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(N)
	d = 6
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = d
	ag = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	Fn10112(m, c, e, b+80)
	a = m.M
	O = Fn10113(m, i+3494, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(O)
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	ah = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	Fn10112(m, c, 1, b+64)
	a = m.M
	P = Fn10113(m, i+3495, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(P)
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = d
	ai = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10112(m, c, 2, b+48)
	a = m.M
	Q = Fn10113(m, i+3496, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(Q)
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = d
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	Fn10112(m, c, 3, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(c)
	if F == e {
		goto h
	}
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b))) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = an
	Fn9166(m, b+304, b+16, 454592, b, 4054632, 1)
	a = m.M
	R = m.ExcPending
	if R == 0 {
		v = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		*(*int64)(unsafe.Add(a, uint32(l0))) = v
		m.G0 = b + 2400
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(o)
	goto d
h:
	Fn10017(m, 42, 96824)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = Fn10019(m, q, 72)
	a = m.M
	c = K
	goto g
}
func Fn2260(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 210816)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2188608, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1133, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2922072, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+560)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 215152)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2192136, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1178, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2937840, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+224)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+216))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+160)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2419(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, b, A, B, k, c, d, C, e, i, D, l, n, o, E, F int32
	var G, H, I, p, f, J, g, j, K, q, r, s, L, N, O int32
	var h, P, Q, R, S, t, u, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad, ae, af, ag, v, w, x, y, ah, ai, aj, ak int64
	var al, am, an, ao float64
	z = m.G0
	b = z - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(A-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto f
	}
	d = k
g:
	if d == 0 {
		e = k
		goto h
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = C
h:
	if e == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[27])))
	if int32(uint32(i)>>16) != e {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + D
	n = i & 65535
	o = n << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Q
	am = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = am
i:
	t = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = t
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = U
	Fn9881(m, b+240, b+144, b+128)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+248))
	if G == 0 {
		goto j
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Y
	Fn9166(m, b+224, b+112, 3152, b+96, 3329304, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aa
	Fn9907(m, b+192, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	p = 0
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 7 {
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
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[28])))
	if int32(uint32(j)>>16) != g {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + K
	r = j & 65535
	s = r << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ae
	ao = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = ao
e:
	v = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = 4681517101419069440
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = v
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	*(*int64)(unsafe.Add(a, uint32(b))) = y
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	N = m.ExcPending
	if N == 0 {
		m.G0 = b + 2304
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(al)
	goto g
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn9162(m, b+192, b+160, 244960, 3329232)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto i
j:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	f = base.I32_trunc_sat_f64_u(an)
	goto l
d:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn9162(m, b+192, b+64, 245008, 3329376)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2468(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var C, b, D, E, k, F, G, H, I, J, K, p, L, N, O, P int32
	var q, Q, R, S, r, e, f, l, n int32
	var T, s, t, U, u, v, w, V, g, o, c, x, h, y, d float64
	var W, X, z, A, Y, Z, aa, ab, ac, ad, ae, af, B, ag, ah, ai int64
	var aj, i, j int64
	C = m.G0
	b = C - 2192
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+112)) < 131073 {
		goto c
	}
	Fn8678(m, b+112)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != 72 {
		goto k
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	T = *(*float64)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F+base.I32_trunc_sat_f64_u(T))))
	t = base.F64_convert_i32_u(G)
l:
	if base.F64_gt(t, float64(2)) != 0 {
		goto d
	}
e:
	d = float64(0)
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 2192
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 0
	if k != 195 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*float64)(unsafe.Add(a, uint32(l1)))
	p = K + base.I32_trunc_sat_f64_u(U)
	L = *(*int32)(unsafe.Add(a, uint32(p)))
	if L < 1 {
		goto f
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	v = base.F64_convert_i32_u(N)
m:
	if base.F64_ne(v, float64(48)) != 0 {
		goto e
	}
n:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4607182418800017408
	if k != 195 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	V = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = P + base.I32_trunc_sat_f64_u(V)
	Q = *(*int32)(unsafe.Add(a, uint32(q)))
	if Q < 2 {
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(q)+5)))
	o = base.F64_convert_i32_u(R)
o:
	e = base.F64_eq(o, float64(98))
	f = 1
	j = 1
	c = o
h:
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = 2
	x = base.F64_convert_i32_u(e)
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = x
	if e != 0 {
		h = x
		goto p
	}
	if f == 0 {
		goto q
	}
	l = base.F64_eq(c, float64(111))
i:
	h = base.F64_convert_i32_u(l)
p:
	y = float64(0)
	if base.F64_gt(h, y)|base.F64_lt(h, y) != 0 {
		d = h
		goto b
	}
	if f == 0 {
		goto r
	}
	n = base.F64_eq(c, float64(120))
j:
	d = base.F64_convert_i32_u(n)
	goto b
s:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	I = Fn10149(m, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	if I != 1 {
		goto e
	}
	goto d
k:
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Fn9872(m, b+2176, b+96)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*float64)(unsafe.Add(a, uint32(b)+2176))
	z = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = z
	*(*float64)(unsafe.Add(a, uint32(b)+2160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+2176)) = 4611686018427387904
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = A
	if z != A {
		goto s
	}
	t = s
	goto l
t:
	w = float64(0)
	if base.I32_wrap_i64(B) != 1 {
		d = w
		goto b
	}
	if base.I32_trunc_sat_f64_u(u) != 48 {
		d = w
		goto b
	}
	goto n
f:
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	Fn9869(m, b+2160, b+48, b+32)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	u = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	B = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if B != 1 {
		goto t
	}
	v = u
	goto m
u:
	r = 0
	if base.I32_wrap_i64(i) == 1 {
		goto v
	}
	e = 0
	f = r
	j = i
	c = g
	goto h
g:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	Fn9869(m, b+2160, b+16, b)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	g = *(*float64)(unsafe.Add(a, uint32(b)+2160))
	i = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	if i != 1 {
		goto u
	}
	o = g
	goto o
v:
	e = base.B2i32(base.I32_trunc_sat_f64_u(g) == 98)
	f = r
	j = i
	c = g
	goto h
q:
	if base.I32_wrap_i64(j) != 1 {
		l = 0
		goto i
	}
	l = base.B2i32(base.I32_trunc_sat_f64_u(c) == 111)
	goto i
r:
	if base.I32_wrap_i64(j) != 1 {
		n = 0
		goto j
	}
	n = base.B2i32(base.I32_trunc_sat_f64_u(c) == 120)
	goto j
}
func Fn2491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, b, v, w, k, c, e, x, f, i, y, l, n, o, z, A int32
	var B, C, D, p, g, E, h, j, F, q, r, s, G, H, I, J int32
	var d, K, L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, t int64
	var an, ao, ap, aq, ar float64
	u = m.G0
	b = u - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(v-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if K == 7 {
		goto f
	}
	e = k
g:
	if e == 0 {
		f = k
		goto h
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = x
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[29])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + y
	n = i & 65535
	o = n << 3
	L = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = L
	ao = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ao
i:
	P = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = S
	Fn10157(m, b+208, b+128, 111736, 5915616)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn9887(m, b+160, b+112, b+96)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn10157(m, b+224, b+80, 368, 5915688)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if D != 7 {
		goto j
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	if base.I32_trunc_sat_f64_u(ap) == 0 {
		goto k
	}
j:
	p = 0
	aq = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto l
	}
	g = p
m:
	if g == 0 {
		h = p
		goto n
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = E
n:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[30])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	q = c + F
	r = j & 65535
	s = r << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aa
	ar = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ar
e:
	ad = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ag
	Fn10157(m, b+192, b+48, 368, 5915832)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	Fn10157(m, b+176, b+32, 3152, 5915904)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b))) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = am
	Fn9887(m, b+160, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
k:
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = b + 2288
	return
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(an)
	goto g
c:
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = O
	Fn9162(m, b+160, b+144, 592120, 5915544)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto i
l:
	g = base.I32_trunc_sat_f64_u(aq)
	goto m
d:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	Fn9162(m, b+160, b+64, 469880, 5915760)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 210328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2188032, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1124, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2921064, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+560)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 196808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2183136, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+757, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2872824, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+560)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+576)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2840(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C, D, E, F, G, H int32
	var h, i, j, I, J, K, L, N, O, P, Q, R, k, S, l, n int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, o int64
	var al, am, an float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = al
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))))
	am = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn10157(m, b+256, b+224, 127168, 5841600)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9876(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	an = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, b+240, b+144, 127168, 5841672)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn9876(m, b+240, b+128, b+112, b+96, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Fn10113(m, A+7144, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(B)
	if y == z {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9166(m, b+240, b+64, 220952, b+48, 5841960, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn10157(m, b+272, b+32, 220952, 5842032)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9166(m, b+240, b+16, 839376, b, 5842104, 1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2336
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
func Fn2950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var p, b, q, r, e, c, s, t, u, v, w, x, y, z, f, d int32
	var g, A, B int32
	var C, h, D, E, F, G, H float64
	var i, I, J, K, L, N, j, O, P, Q, R, S, T, U, V, W int64
	var X, Y, Z, aa, ab, ac, ad, k, ae, l, n, af, o, ag, ah, ai int64
	p = m.G0
	b = p - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	c = e + l1
	C = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = C
	i = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	I = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn10157(m, b+304, b+224, 317152, 3673248)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	Fn9881(m, b+336, b+208, b+192)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	h = base.F64_convert_i32_u(l1)
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	D = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = D
	j = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = j
	O = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	Fn10157(m, b+272, b+176, 318152, 3674040)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	P = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aa
	Fn2948(m, b+256, v, b+160, b+144, b+128, b+112, b+96, b+80)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	Fn10157(m, b+256, b+64, 127048, 3674112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 37
	E = *(*float64)(unsafe.Add(a, uint32(b)+256))
	ad = *(*int64)(unsafe.Add(a, uint32(b)+264))
	F = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = F
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
	ae = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn10157(m, b+256, b+48, 318152, 3674184)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	Fn10157(m, b+256, b+32, 318968, 3674256)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	G = *(*float64)(unsafe.Add(a, uint32(b)+256))
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	f = 2
	Fn9120(m, l0, f)
	a = m.M
	H = *(*float64)(unsafe.Add(a, uint32(l0)))
	d = e + base.I32_trunc_sat_f64_u(H)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(ad)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(af)
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = G
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = E
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
	if g != 0 {
		goto c
	}
	A = Fn10115(m, 427408)
	a = m.M
	o = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(A)
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b))) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
	Fn9394(m, b+256, b+16, 2251752, b)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = b + 2400
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(g)
	goto d
}
func Fn3003(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, g, B, f, C, D, E, d, F, G, i, h, H int32
	var I, J, K, L, N int32
	var O, e, j, k, c float64
	var l, n, P, Q, o, p, R, S, q, r, T, U, s, t, V, W int64
	var u, v, X, Y, w, x, Z, aa int64
	y = m.G0
	b = y - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+288)) < 131073 {
		goto c
	}
	Fn8678(m, b+288)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto e
	}
c:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g|128 != 195 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	O = *(*float64)(unsafe.Add(a, uint32(l1)))
	f = B + base.I32_trunc_sat_f64_u(O)
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	switch C + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
b:
	c = float64(0)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 2336
	return
e:
	return
d:
	c = float64(1)
	goto a
g:
	if g != 195 {
		goto h
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	i = F
i:
	h = i & 65535
	switch h + -60 {
	case 0:
		goto j
	case 1:
		goto b
	case 2:
		goto k
	default:
	}
	if h == 124 {
		goto l
	}
	if h != 42 {
		goto b
	}
	l = 195
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = l
	n = 4683506117953716224
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Q
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	H = Fn10130(m, b+16, b)
	a = m.M
	if H == 0 {
		goto b
	}
	goto d
f:
	if g != 195 {
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	d = D
n:
	e = float64(1)
	if d&65533 == 60 {
		c = e
		goto a
	}
	if d == 94 {
		c = e
		goto a
	}
	if d == 124 {
		c = e
		goto a
	}
	if d == 38 {
		c = e
		goto a
	}
	if d == 42 {
		c = e
		goto a
	}
	if d&65531 == 43 {
		c = e
		goto a
	}
	if d&65527 != 37 {
		goto b
	}
	c = e
	goto a
m:
	E = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	d = E
	goto n
h:
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	i = G
	goto i
l:
	w = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = w
	x = 4683517113069993984
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = w
	N = Fn10130(m, b+176, b+160)
	a = m.M
	if N != 0 {
		goto d
	}
	goto b
j:
	s = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	t = 4683508866732785664
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = t
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = s
	k = float64(1)
	K = Fn10130(m, b+144, b+128)
	a = m.M
	if K != 0 {
		c = k
		goto a
	}
	u = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	v = 4683495122837438464
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	L = Fn10130(m, b+112, b+96)
	a = m.M
	if L == 0 {
		goto b
	}
	c = k
	goto a
k:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = o
	p = 4683507767221157888
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = p
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	j = float64(1)
	I = Fn10130(m, b+80, b+64)
	a = m.M
	if I != 0 {
		c = j
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4683494573081624576
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	J = Fn10130(m, b+48, b+32)
	a = m.M
	if J == 0 {
		goto b
	}
	c = j
	goto a
}
func Fn3086(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, e, i, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	e = Fn10114(m, l1, 3)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	i = 2
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 471544)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2289192, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+3905, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 4262568, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+2752)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+2744))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+1824)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+1816))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, q, r, d, e, c, s, f, t, u, v, g, w, x, y int32
	var z, A, B, C, D, E, F, G, H int32
	var h, i, j, I, J, K, L, N, O, P, Q, R, k, S, l, n int64
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai int64
	var aj, ak, o int64
	var al, am, an float64
	p = m.G0
	b = p - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(q-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 1)
	a = m.M
	c = d + e
	al = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = al
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(i)
	if uint32(base.I32_wrap_i64(i)) < 3 {
		goto c
	}
	Fn10056(m, e)
	a = m.M
c:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	f = d + s
	j = int64(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))))
	am = *(*float64)(unsafe.Add(a, uint32(f)+uint32(_consts[38])))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = j
	I = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = I
	Fn10157(m, b+256, b+224, 127168, 5843472)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	Fn9876(m, b+240, b+208, b+192, b+176, b+160)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	g = d + v
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+2816)))
	an = *(*float64)(unsafe.Add(a, uint32(g)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = S
	Fn10157(m, b+240, b+144, 127168, 5843544)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = n
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = l
	V = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Fn9876(m, b+240, b+128, b+112, b+96, b+80)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Fn10113(m, A+7158, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(B)
	if y == z {
		goto d
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ac
	Fn9166(m, b+240, b+64, 220952, b+48, 5843832, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ae
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ag
	Fn10157(m, b+272, b+32, 220952, 5843904)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	if D == 0 {
		goto e
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	Fn9166(m, b+240, b+16, 839400, b, 5843976, 1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		o = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = b + 2336
		return
	}
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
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
func Fn3205(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, d, c, r, s, e, t, u, v, f, w, i, x int32
	var y, z, A int32
	var j, k, B, C, D, l, E, F, G, g, H, I, J, K, L, N int64
	var O, n, P, Q, R, h, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad int64
	var ae, af, ag, ah, ai, aj float64
	o = m.G0
	a = o - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(p-(a+496)) < 131073 {
		goto b
	}
	Fn8678(m, a+496)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = j
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	ae = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = ae
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	B = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	Fn10157(m, a+464, a+240, 216864, 5831520)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + s
	C = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = C
	af = *(*float64)(unsafe.Add(b, uint32(e)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = af
	D = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	ag = *(*float64)(unsafe.Add(b, uint32(e)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = ag
	Fn9120(m, a+416, 2)
	b = m.M
	ah = *(*float64)(unsafe.Add(b, uint32(c)+24))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = ah
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+32)))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	E = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	Fn10157(m, a+384, a+224, 721928, 5831592)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	Fn10157(m, a+368, a+208, 722080, 5831664)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	H = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	Fn9876(m, a+352, a+192, a+176, a+160, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(b, uint32(l2)))
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Fn9120(m, a+336, 2)
	b = m.M
	aj = *(*float64)(unsafe.Add(b, uint32(a)+336))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(O)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = ai
	w = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(w)
	i = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[39])))
	if i != 0 {
		goto c
	}
	x = Fn10115(m, 838952)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(x)
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	P = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = R
	Fn9394(m, a+272, a+128, 2535648, a+112)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Fn9876(m, a+320, a+96, a+80, a+64, a+48)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2544
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(i)
	goto d
}
func Fn3220(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, D, E, j, c, d, F, e, h, G, k, l, n, H, I int32
	var J, o, f, K, g, i, L, p, q, r, N, O int32
	var s, P, Q, R, S, T, U, V, W, t, u, v, w, X, Y, Z int64
	var aa, ab, ac, ad, ae, af, ag, x, y, z, A, ah, ai, B int64
	var aj, ak, al, am float64
	C = m.G0
	b = C - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(D-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if P == 7 {
		goto f
	}
	d = j
g:
	if d == 0 {
		e = j
		goto h
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = F
h:
	if e == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[40])))
	if int32(uint32(h)>>16) != e {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	k = c + G
	l = h & 65535
	n = l << 3
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Q
	ak = *(*float64)(unsafe.Add(a, uint32(k+n+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ak
i:
	T = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = W
	Fn10157(m, b+240, b+144, 128032, 3999408)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = 4683535255011852288
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = -4616189618054758400
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	ab = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	Fn9933(m, b+224, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	o = 0
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ad == 7 {
		goto j
	}
	f = o
k:
	if f == 0 {
		g = o
		goto l
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = K
l:
	if g == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[41])))
	if int32(uint32(i)>>16) != g {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	p = c + L
	q = i & 65535
	r = q << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	am = *(*float64)(unsafe.Add(a, uint32(p+r+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = am
e:
	x = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = y
	z = 4630967054332067840
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = x
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah
	Fn9870(m, b+224, b+32, b+16, b)
	a = m.M
	O = m.ExcPending
	if O == 0 {
		B = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
		*(*int64)(unsafe.Add(a, uint32(l0))) = B
		m.G0 = b + 2320
		return
	}
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aj)
	goto g
c:
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	Fn9162(m, b+224, b+160, 442120, 3999336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(al)
	goto k
d:
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9162(m, b+224, b+48, 444056, 3999480)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, u, v, h, e, i, f, d, j, w, x, y, z, g int32
	var A, B, C, D, E, F, G, H, I, k, J int32
	var c, K, L, l, N, O, P, n, o, Q, R, S, T, U, V, W int64
	var X, p, Y, Z, aa, ab, ac, q, ad, ae, af, ag, ah, r int64
	var ai float64
	s = m.G0
	b = s - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(t-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	v = 0
	h = 1
	e = Fn10114(m, v, h)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = L
	i = 2
	Fn9120(m, b+272, i)
	a = m.M
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(b)+272))
	d = f + base.I32_trunc_sat_f64_u(ai)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 4607182418800017408
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(h)
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
	if j != 0 {
		goto c
	}
	w = Fn10115(m, 221304)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(w)
	l = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = l
	N = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = P
	Fn9394(m, b+192, b+160, 2199696, b+144)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
d:
	n = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	o = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	S = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = T
	Fn9304(m, b+192, b+128, b+112, b+96)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = 0
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	A = Fn10113(m, g+1286, z)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B != 0 {
		goto e
	}
	Fn10017(m, 42, 96824)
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
c:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(j)
	goto d
e:
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Fn9166(m, b+288, b+80, 221328, b+64, 2952888, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = Fn10113(m, g+1288, 0)
	a = m.M
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(E)
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	Fn9166(m, b+192, b+48, 221496, b+32, 2953032, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ac
	G = Fn10113(m, g+1287, e)
	a = m.M
	q = 6
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(G)
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = af
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	Fn9166(m, b+192, b+16, 129600, b, 2953464, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ah
	I = Fn10115(m, 222088)
	a = m.M
	k = f + e
	J = 72
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(J)
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = base.F64_convert_i32_u(I)
	Fn10056(m, e)
	a = m.M
	r = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = b + 2352
	return
}
func Fn3304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var r, a, s, t, u, v, w, x, j, y, z, A, B, C, D, k int32
	var E, F, G, H, l, n, I, J, K, L, N, O, P, Q, c, R int64
	var S, g, T, U, V, h, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	var d int64
	var ag, ah, o, ai, e, i, aj, ak, al, p, am, q, f float64
	r = m.G0
	a = r - 2304
	m.G0 = a
	if 33030144 <= uint32(a+256) {
		goto c
	}
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(s-(a+256)) < 131073 {
		goto c
	}
	Fn8678(m, a+256)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
c:
	E = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = E
	F = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = F
	Fn10157(m, a+240, a+176, 128016, 5155080)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	ag = *(*float64)(unsafe.Add(b, uint32(a)+240))
	l = *(*int64)(unsafe.Add(b, uint32(a)+248))
	Fn10157(m, a+224, a+160, 128016, 5155152)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if base.I32_wrap_i64(l) == 4 {
		goto d
	}
	n = *(*int64)(unsafe.Add(b, uint32(a)+232))
	if n&4294967295 == 4 {
		goto d
	}
	if l == 1 {
		o = ag
		goto f
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = J
	Fn9067(m, a+208, a+144)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(b, uint32(a)+208))
	o = ah
f:
	if n == 1 {
		j = a + 224
		goto g
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	Fn9067(m, a+192, a+128)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	j = a + 192
g:
	ai = *(*float64)(unsafe.Add(b, uint32(j)))
	i = base.F64_sub(o, ai)
h:
	if base.F64_eq(i, float64(0)) != 0 {
		goto e
	}
	q = i
i:
	f = q
	d = 1
b:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = d
	*(*float64)(unsafe.Add(b, uint32(l0))) = f
	m.G0 = a + 2304
	return
a:
	return
e:
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = R
	S = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = S
	Fn10157(m, a+208, a+80, 128040, 5155224)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	T = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = T
	aj = *(*float64)(unsafe.Add(b, uint32(a)+240))
	U = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	Fn10157(m, a+208, a+64, 128040, 5155296)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+216))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = h
	W = *(*int64)(unsafe.Add(b, uint32(a)+208))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	if base.I32_wrap_i64(g) == 4 {
		goto j
	}
	if h&4294967295 != 4 {
		goto k
	}
j:
	X = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a))) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = aa
	Fn9070(m, a+208, 1, a+16, a)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+216))
	ak = *(*float64)(unsafe.Add(b, uint32(a)+208))
	f = ak
	d = ab
	goto b
l:
	if base.I32_wrap_i64(c) != 1 {
		f = e
		d = c
		goto b
	}
	if base.I32_trunc_sat_f64_u(e) != 0 {
		f = e
		d = c
		goto b
	}
	goto e
d:
	N = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Q
	Fn9070(m, a+208, 1, a+112, a+96)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(b, uint32(a)+208))
	c = *(*int64)(unsafe.Add(b, uint32(a)+216))
	if c != 1 {
		goto l
	}
	i = e
	goto h
k:
	if g == 1 {
		p = aj
		goto m
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+248))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+240))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ad
	Fn9067(m, a+208, a+48)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	al = *(*float64)(unsafe.Add(b, uint32(a)+208))
	p = al
m:
	if h == 1 {
		k = a + 224
		goto n
	}
	ae = *(*int64)(unsafe.Add(b, uint32(a)+232))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+224))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = af
	Fn9067(m, a+192, a+32)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	k = a + 192
n:
	am = *(*float64)(unsafe.Add(b, uint32(k)))
	q = base.F64_sub(p, am)
	goto i
}
func Fn3578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 197000)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2183280, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+759, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2873400, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+592)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+584))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3774(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var l, a, n, o, p, q, r, s, t, u, v, w, x, y, z, A int32
	var B, C, D, E int32
	var c, g, F, G, H, I, d, h, J, K, L, N, O, P, e, i int64
	var Q, R, S, T, U, V, f, j, W, X, Y, Z, aa, ab, k int64
	l = m.G0
	a = l - 2464
	m.G0 = a
	if 33030144 <= uint32(a+416) {
		goto b
	}
	n = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(n-(a+416)) < 131073 {
		goto b
	}
	Fn8678(m, a+416)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	g = 7
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	p = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = c
	Fn9311(m, a+400, a+240, a+224)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	if p == 0 {
		goto c
	}
	F = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	Fn9166(m, a+352, a+208, 431216, a+192, 3728760, 1)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = d
	h = 7
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	s = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = d
	Fn9311(m, a+352, a+176, a+160)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = K
	if s == 0 {
		goto d
	}
	L = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = P
	Fn9166(m, a+352, a+144, 433496, a+128, 3728832, 1)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	i = 7
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = e
	v = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = e
	Fn9311(m, a+352, a+112, a+96)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = R
	if v == 0 {
		goto e
	}
	S = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	Fn9166(m, a+352, a+80, 430656, a+64, 3728904, 1)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	j = 7
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = f
	y = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = f
	Fn9311(m, a+352, a+48, a+32)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = X
	if y == 0 {
		goto f
	}
	Y = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a))) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ab
	Fn9166(m, a+352, a+16, 318968, a, 3728976, 1)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		k = 0
		*(*int64)(unsafe.Add(b, uint32(l0)+8)) = k
		*(*int64)(unsafe.Add(b, uint32(l0))) = k
		m.G0 = a + 2464
		return
	}
a:
	return
f:
	Fn10017(m, 42, 96824)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn10017(m, 42, 96824)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 96824)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn4318(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, A, d, c, i, j, B, C, D, E, e, F, f int32
	var g, G, k, l, n, H, o, I int32
	var J, K, L, N, p, O, P float64
	var Q, q, R, S, T, r, s, U, V, W, X, t, u, Y, Z, aa int64
	var ab, ac, ad, v, ae, af, ag, ah, h, w, ai, aj, ak, al, am, an int64
	x = m.G0
	b = x - 2432
	m.G0 = b
	if 33030144 <= uint32(b+384) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+384)) < 131073 {
		goto b
	}
	Fn8678(m, b+384)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	A = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	j = d + i
	J = *(*float64)(unsafe.Add(a, uint32(j)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = 37
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = Q
	K = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = K
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(i)
	q = int64(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = q
	R = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	Fn10157(m, b+320, b+208, 376, 3217632)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	Fn8763(m, b+256, b+192)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	s = 4688551914252533760
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = r
	U = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn9218(m, b+304, b+176, b+160, b+144)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	L = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	N = *(*float64)(unsafe.Add(a, uint32(c)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = N
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	u = int64(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ab
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	Fn9876(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	v = int64(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = v
	p = *(*float64)(unsafe.Add(a, uint32(c)+56))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = p
	if v == 7 {
		goto d
	}
	e = 0
e:
	if e == 0 {
		f = A
		goto f
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = F
f:
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[44])))
	if int32(uint32(g)>>16) != f {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	k = d + G
	l = g & 65535
	n = l << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(k+l+n&524224))))
	o = k + n + g&65528 + 8
	h = ae
g:
	O = *(*float64)(unsafe.Add(a, uint32(o)))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	P = *(*float64)(unsafe.Add(a, uint32(c)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	aj = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	Fn9876(m, b+224, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		m.G0 = b + 2432
		return
	}
a:
	return
d:
	e = base.I32_trunc_sat_f64_u(p)
	goto e
c:
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	Fn9162(m, b+224, b+64, 244976, 3217704)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	o = b + 224
	h = ah
	goto g
}
func Fn4360(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, d, c, r, s, e, t, u, v, f, w, i, x int32
	var y, z, A int32
	var j, k, B, C, D, l, E, F, G, g, H, I, J, K, L, N int64
	var O, n, P, Q, R, h, S, T, U, V, W, X, Y, Z, aa, ab int64
	var ac, ad int64
	var ae, af, ag, ah, ai, aj float64
	o = m.G0
	a = o - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(p-(a+496)) < 131073 {
		goto b
	}
	Fn8678(m, a+496)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	j = 0
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = j
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	c = d + l1
	ae = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+480)) = ae
	k = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = k
	B = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = B
	Fn10157(m, a+464, a+240, 216864, 5834688)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(b, uint32(c)))
	e = d + s
	C = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1600)))
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = C
	af = *(*float64)(unsafe.Add(b, uint32(e)+1592))
	*(*float64)(unsafe.Add(b, uint32(a)+448)) = af
	D = int64(*(*uint8)(unsafe.Add(b, uint32(e)+1616)))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = D
	ag = *(*float64)(unsafe.Add(b, uint32(e)+1608))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = ag
	Fn9120(m, a+416, 2)
	b = m.M
	ah = *(*float64)(unsafe.Add(b, uint32(c)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = ah
	l = int64(*(*uint8)(unsafe.Add(b, uint32(c)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	E = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	Fn10157(m, a+384, a+224, 721928, 5834760)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	F = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = G
	Fn10157(m, a+368, a+208, 722080, 5834832)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = g
	H = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = N
	Fn9876(m, a+352, a+192, a+176, a+160, a+144)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(b, uint32(l2)))
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	Fn9120(m, a+336, 2)
	b = m.M
	aj = *(*float64)(unsafe.Add(b, uint32(a)+336))
	f = d + base.I32_trunc_sat_f64_u(aj)
	*(*uint8)(unsafe.Add(b, uint32(f)+16)) = uint8(O)
	*(*float64)(unsafe.Add(b, uint32(f)+24)) = ai
	w = 1
	*(*uint16)(unsafe.Add(b, uint32(f))) = uint16(w)
	i = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[45])))
	if i != 0 {
		goto c
	}
	x = Fn10115(m, 839104)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+288)) = base.F64_convert_i32_u(x)
	n = 72
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = n
	P = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = R
	Fn9394(m, a+272, a+128, 2536008, a+112)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
d:
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = h
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = h
	U = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = X
	Fn9876(m, a+320, a+96, a+80, a+64, a+48)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a))) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ad
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	A = m.ExcPending
	if A == 0 {
		m.G0 = a + 2544
		return
	}
a:
	return
c:
	*(*uint16)(unsafe.Add(b, uint32(f)+6)) = uint16(i)
	goto d
}
func Fn4434(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, b, J, K, L, p, d, e, N, f, k, O, q, r, s, P int32
	var t, c, g, Q, h, l, R, u, v, w, S, x, i, T, j, n int32
	var U, y, z, A, V int32
	var B, C, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, o, ai int64
	var aj, ak, al, am, D, E int64
	var F, G, an, ao, ap, aq, H, ar, as float64
	I = m.G0
	b = I - 2144
	m.G0 = b
	if 33030144 <= uint32(b+96) {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(J-(b+96)) < 131073 {
		goto d
	}
	Fn8678(m, b+96)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
d:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(C+-1) {
		goto j
	}
	F = *(*float64)(unsafe.Add(a, uint32(l2)))
	G = float64(0)
	if base.F64_gt(F, G)|base.F64_lt(F, G) != 1 {
		goto c
	}
k:
	t = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ap = *(*float64)(unsafe.Add(a, uint32(l1)))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ae == 7 {
		goto l
	}
	g = t
m:
	if g == 0 {
		h = t
		goto n
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = Q
n:
	if h == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[47])))
	if int32(uint32(l)>>16) != h {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	u = c + R
	v = l & 65535
	w = v << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(u+v+w&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = af
	aq = *(*float64)(unsafe.Add(a, uint32(u+w+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = aq
o:
	o = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	ai = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ai
	H = *(*float64)(unsafe.Add(a, uint32(l0)))
	if o != 1 {
		goto p
	}
	if base.F64_eq(H, float64(0)) != 0 {
		goto f
	}
b:
	m.G0 = b + 2144
	return
a:
	return
c:
	p = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(l1)))
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Y == 7 {
		goto q
	}
	e = p
r:
	if e == 0 {
		f = p
		goto s
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = N
s:
	if f == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[46])))
	if int32(uint32(k)>>16) != f {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	q = d + O
	r = k & 65535
	s = r << 3
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	ao = *(*float64)(unsafe.Add(a, uint32(q+s+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = ao
t:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ad
	goto b
j:
	if C == 0 {
		goto c
	}
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = X
	L = Fn10003(m, b+48)
	a = m.M
	if L != 0 {
		goto k
	}
	goto c
q:
	e = base.I32_trunc_sat_f64_u(an)
	goto r
g:
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9162(m, b+64, b, 441504, 3781824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto t
l:
	g = base.I32_trunc_sat_f64_u(ap)
	goto m
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	Fn9162(m, b+64, b+32, 441560, 3781896)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto o
f:
	x = 0
	ar = *(*float64)(unsafe.Add(a, uint32(l1)))
	aj = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if aj == 7 {
		goto u
	}
	i = x
v:
	if i == 0 {
		j = x
		goto w
	}
	T = int32(*(*uint16)(unsafe.Add(a, uint32(c+i)+6)))
	j = T
w:
	if j == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+j<<2&28)+uint32(_consts[48])))
	if int32(uint32(n)>>16) != j {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, uint32(c+i)+12))
	y = c + U
	z = n & 65535
	A = z << 3
	ak = int64(*(*uint8)(unsafe.Add(a, uint32(y+z+A&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	as = *(*float64)(unsafe.Add(a, uint32(y+A+n&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+64)) = as
i:
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto b
p:
	if base.I32_wrap_i64(o) != 1 {
		goto b
	}
	if base.I32_trunc_sat_f64_u(H) != 0 {
		goto b
	}
	goto f
u:
	i = base.I32_trunc_sat_f64_u(ar)
	goto v
h:
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	Fn9162(m, b+64, b+16, 441504, 3781968)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto i
	goto i
}
func Fn4439(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, i, d, j, t, u, f, v, w, x, l, y, z int32
	var c, A, B, C, D, g, n, E, F, G, h, H, I, J, K, L int64
	var N, O, P, Q, R, S, T, o, e, U, V, W, X, Y int64
	var k, p, Z, aa, ab, ac, ad float64
	q = m.G0
	b = q - 2400
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(r-(b+336)) < 131073 {
		goto b
	}
	Fn8678(m, b+336)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = i + l1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	k = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = base.I64_extend_i32_u(j) & 255
	if 1 < uint32((j+-1)&255) {
		goto f
	}
	p = float64(0)
	if base.F64_gt(k, p)|base.F64_lt(k, p) == 1 {
		goto c
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	l = i + x
	O = int64(*(*uint8)(unsafe.Add(a, uint32(l)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = O
	ac = *(*float64)(unsafe.Add(a, uint32(l)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = ac
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if P&4294967167 != 67 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+2384)) = R
e:
	o = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = e
	U = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = U
	ad = *(*float64)(unsafe.Add(a, uint32(b)+2384))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4686476173738246144
	Fn10143(m, b+304, 3, b+208)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	V = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Y
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
h:
	m.G0 = b + 2400
	return
a:
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	f = i + u
	Z = *(*float64)(unsafe.Add(a, uint32(f)+280))
	C = int64(*(*uint8)(unsafe.Add(a, uint32(f)+288)))
	D = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aa = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	ab = *(*float64)(unsafe.Add(a, uint32(f)+72))
	*(*float64)(unsafe.Add(a, uint32(b)+2384)) = ab
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = C
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = Z
	n = int64(*(*uint8)(unsafe.Add(a, uint32(f)+80)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+2392)) = n
	E = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	F = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = G
	Fn9870(m, b+288, b+160, b+144, b+128)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	H = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	Fn9876(m, l0, b+112, b+96, b+80, b+64)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	goto h
f:
	if j&255 == 0 {
		goto d
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+2392))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+2384))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	t = Fn10003(m, b+176)
	a = m.M
	if t == 0 {
		goto d
	}
	goto c
g:
	S = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	Fn9072(m, b+2384, b+48)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto e
	goto e
}
func Fn4543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[49])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 211432)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2189184, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1141, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2923728, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+784)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+776))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+800)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+792))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 212200)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2189904, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1154, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2928840, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+368)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+360))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+832)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+824))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn5372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var p, a, q, r, s, d, t, u, v, w, x, y, e, z, A, f int32
	var c, g, B, C, h, D, E, F, G, H, I, J, K, L, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, i, ac, ad int64
	var j, k, ae, af, l int64
	var ag, n, o float64
	p = m.G0
	a = p - 2432
	m.G0 = a
	if 33030144 <= uint32(a+384) {
		goto c
	}
	q = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(q-(a+384)) < 131073 {
		goto c
	}
	Fn8678(m, a+384)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = c
	s = *(*int32)(unsafe.Add(b, _consts[0]))
	d = s + l1
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+48)))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = g
	ag = *(*float64)(unsafe.Add(b, uint32(d)+40))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = ag
	if g != 6 {
		goto e
	}
	B = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = B
	C = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = C
	Fn8778(m, a+288, a+176)
	b = m.M
	h = *(*int64)(unsafe.Add(b, uint32(a)+296))
	if 1 < uint64(h+-1) {
		goto f
	}
	n = *(*float64)(unsafe.Add(b, uint32(a)+288))
	o = float64(0)
	if base.F64_gt(n, o)|base.F64_lt(n, o) == 1 {
		goto b
	}
d:
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = Z
	Fn9881(m, a+336, a+80, a+64)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
g:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = ab
h:
	i = 195
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	ac = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ad
	j = 4686520978837078016
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i
	e = Fn10151(m, a+48, a+32)
	b = m.M
	if e != 2 {
		f = e
		goto i
	}
	k = 195
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	ae = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = af
	l = 4686520978837078016
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = l
	*(*int64)(unsafe.Add(b, uint32(a))) = l
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = k
	z = Fn9093(m, a+16, a)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	f = z
i:
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(b, uint32(l0))) = base.F64_convert_i32_s(f)
	m.G0 = a + 2432
	return
a:
	return
e:
	O = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = P
	Fn10157(m, a+304, a+240, 96720, 6222480)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = T
	U = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = U
	V = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = V
	Fn9870(m, a+352, a+224, a+208, a+192)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto h
b:
	F = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = F
	G = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = G
	Fn10157(m, a+320, a+144, 96720, 3901632)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = K
	L = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	N = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = N
	Fn9870(m, a+336, a+128, a+112, a+96)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	goto g
f:
	if h == 0 {
		goto d
	}
	D = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = D
	E = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = E
	t = Fn10003(m, a+160)
	b = m.M
	if t == 0 {
		goto d
	}
	goto b
	goto b
}
func Fn5712(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var A, b, B, C, g, l, n, e, D, E, F, o, p, f, h, G int32
	var H, q, I, J, K, L, r, s int32
	var c, t, N, O, P, Q, R, d, S, i, u, T, U, j, V, W int64
	var X, Y, v, w, Z, aa, ab, ac, ad, ae, x int64
	var y, af, z, ag, k float64
	A = m.G0
	b = A - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+352)) < 131073 {
		goto c
	}
	Fn8678(m, b+352)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	g = 0
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn10106(m, g, 2)
	a = m.M
	e = l + n
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 72
	y = base.F64_convert_i32_u(n)
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = y
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Fn10113(m, D+8430, l1)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(E)
	t = 6
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	N = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	Fn1179(m, b+224, b+176, l1, b+160, b+144, b+128, b+112)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o < 1 {
		goto e
	}
	p = o
	f = g
	h = l
f:
	if uint32(p) <= uint32(f) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(G) <= uint32(f) {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+4))
	d = *(*int64)(unsafe.Add(a, uint32(h+H)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto g
	}
	k = base.F64_reinterpret_i64(d)
	j = 1
d:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = k
	V = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	Fn10157(m, b+288, b+80, 316048, 5112456)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Fn10157(m, b+272, b+64, 675760, 5112528)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	v = 195
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	w = 4693722986157441024
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = w
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	Fn9876(m, b+224, b+48, b+32, b+16, b)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	r = f + 1
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if r < s {
		p = s
		f = r
		h = h + 8
		goto f
	}
e:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2400
	return
a:
	return
b:
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = y
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	T = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = T
	Fn9424(m, b+224, b+96, f)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+232))
	ag = *(*float64)(unsafe.Add(a, uint32(b)+224))
	k = ag
	j = U
	goto d
g:
	if d&4398046511104 == 0 {
		goto h
	}
	q = b + 224
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = 4
	*(*float64)(unsafe.Add(a, uint32(q))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
	S = *(*int64)(unsafe.Add(a, uint32(b)+232))
	af = *(*float64)(unsafe.Add(a, uint32(b)+224))
	z = af
	i = S
i:
	if base.I32_wrap_i64(i) != 0 {
		k = z
		j = i
		goto d
	}
	goto b
h:
	z = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	i = int64(uint64(d)>>43) & 255
	goto i
}
func Fn6157(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, l, c, e, B, f, i, C, n, o, p, D, q int32
	var g, E, h, j, F, r, s, t, G, H, I, J, K, k, L int32
	var d, N, O, P, Q, R, S, T, U, V, W, u, X, Y, Z, v int64
	var w, aa, ab, x, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an float64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	e = l
g:
	if e == 0 {
		f = l
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = B
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[51])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + C
	o = i & 65535
	p = o << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	aj = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aj
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	q = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto j
	}
	g = q
k:
	if g == 0 {
		h = q
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = E
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[52])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + F
	s = j & 65535
	t = s << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	al = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = al
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	if base.I32_wrap_i64(u) != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	am = *(*float64)(unsafe.Add(a, uint32(b)+192))
	H = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(am))))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(H)
	k = b + 176
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	an = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_add(an, float64(-1))
o:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9878(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ai)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9162(m, b+144, b+112, 261336, 2986728)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(ak)
	goto k
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9162(m, b+144, b+96, 261336, 2986800)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn9872(m, b+176, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(v) != 4 {
		goto p
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9070(m, b+160, 1, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	if v == 1 {
		k = b + 176
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9067(m, b+144, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = b + 144
	goto e
}
func Fn6240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, b, G, H, o, c, e, I, f, j, J, p, q, r, K, L int32
	var N, s, g, O, h, k, P, t, u, v, Q, R, w, d, S, i int32
	var l, T, x, y, z, A, U, V int32
	var W, X, B, C, Y, Z, aa float64
	var ab, ac, ad, ae, n, af, ag, ah, ai, aj, ak, al, am, an, D, ao int64
	var ap, aq, ar, E int64
	F = m.G0
	b = F - 2192
	m.G0 = b
	if 33030144 <= uint32(b+112) {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(G-(b+112)) < 131073 {
		goto d
	}
	Fn8678(m, b+112)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
d:
	o = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	W = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto h
	}
	e = o
i:
	if e == 0 {
		f = o
		goto j
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = I
j:
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[53])))
	if int32(uint32(j)>>16) != f {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	p = c + J
	q = j & 65535
	r = q << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(p+q+r&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+2184)) = ac
	X = *(*float64)(unsafe.Add(a, uint32(p+r+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+2176)) = X
k:
	n = *(*int64)(unsafe.Add(a, uint32(b)+2184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = n
	af = *(*int64)(unsafe.Add(a, uint32(b)+2176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = af
	if 1 < uint64(n+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+96))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) != 1 {
		goto c
	}
b:
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.G0 = b + 2192
	return
a:
	return
h:
	e = base.I32_trunc_sat_f64_u(W)
	goto i
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	Fn9162(m, b+2176, b+80, 431296, 3698448)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto k
m:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if N == 0 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2168)) = 2
	*(*int64)(unsafe.Add(a, uint32(b)+2160)) = 4607182418800017408
	s = 0
	Y = *(*float64)(unsafe.Add(a, uint32(l1)))
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ai == 7 {
		goto n
	}
	g = s
o:
	if g == 0 {
		h = s
		goto p
	}
	O = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = O
p:
	if h == 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[54])))
	if int32(uint32(k)>>16) != h {
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	t = c + P
	u = k & 65535
	v = u << 3
	*(*int64)(unsafe.Add(a, uint32(t+v+k&65528)+8)) = 4607182418800017408
	Q = 2
	*(*uint8)(unsafe.Add(a, uint32(t+u+v&524224))) = uint8(Q)
q:
	w = 0
	Z = *(*float64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if an == 7 {
		goto r
	}
	d = w
s:
	if d == 0 {
		i = w
		goto t
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	i = S
t:
	if i == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[55])))
	if int32(uint32(l)>>16) != i {
		goto g
	}
	D = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	x = c + T
	y = l & 65535
	z = 3
	A = y << (uint(z) % 32)
	aa = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(x+A+l&65528)+8)) = aa
	*(*uint8)(unsafe.Add(a, uint32(x+y+A&524224))) = uint8(D)
	if uint32(base.I32_wrap_i64(D)) < uint32(z) {
		goto b
	}
	Fn10056(m, d)
	a = m.M
	goto b
l:
	if n == 0 {
		goto c
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+104))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ah
	L = Fn10003(m, b+64)
	a = m.M
	if L != 0 {
		goto b
	}
	goto c
n:
	g = base.I32_trunc_sat_f64_u(Y)
	goto o
f:
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+2160))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2168))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = am
	Fn9166(m, b+2176, b+48, 431336, b+32, 3698520, 1)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto q
r:
	d = base.I32_trunc_sat_f64_u(Z)
	goto s
g:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn9166(m, b+2176, b+16, 3152, b, 3698592, 1)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn6971(m *base.Module, l0 int32, l1 int32, l2 float64) {
	b := m.M
	var r, a, s, t, c, d, u, f, v, w, g, x, y, h, z, A int32
	var e, B, i, C, D, E, F int32
	var G, H, I, J, K float64
	var j, L, k, N, l, O, n, P, Q, R, S, T, o, U, p, V int64
	var W, X, Y, Z, aa, ab, q, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao int64
	r = m.G0
	a = r - 2560
	m.G0 = a
	if 33030144 <= uint32(a+512) {
		goto b
	}
	s = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(s-(a+512)) < 131073 {
		goto b
	}
	Fn8678(m, a+512)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
b:
	c = *(*int32)(unsafe.Add(b, _consts[0]))
	d = c + l1
	u = *(*int32)(unsafe.Add(b, uint32(d)))
	f = c + u
	G = *(*float64)(unsafe.Add(b, uint32(f)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = G
	j = int64(*(*uint8)(unsafe.Add(b, uint32(f)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = j
	L = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = L
	Fn10157(m, a+480, a+272, 182800, 5297136)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(b, uint32(d)))
	g = c + w
	H = *(*float64)(unsafe.Add(b, uint32(g)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = H
	k = int64(*(*uint8)(unsafe.Add(b, uint32(g)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = k
	N = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = N
	Fn10157(m, a+448, a+256, 179528, 5297208)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(b, uint32(d)))
	h = c + y
	I = *(*float64)(unsafe.Add(b, uint32(h)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(a)+432)) = I
	l = int64(*(*uint8)(unsafe.Add(b, uint32(h)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = l
	O = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = O
	Fn10157(m, a+416, a+240, 183536, 5297280)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	J = *(*float64)(unsafe.Add(b, uint32(d)+8))
	*(*float64)(unsafe.Add(b, uint32(a)+400)) = J
	n = int64(*(*uint8)(unsafe.Add(b, uint32(d)+16)))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	P = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = n
	T = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = T
	Fn9870(m, a+384, a+224, a+208, a+192)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	e = Fn10106(m, 0, 2)
	b = m.M
	B = *(*int32)(unsafe.Add(b, uint32(d)))
	i = c + B
	K = *(*float64)(unsafe.Add(b, uint32(i)+uint32(_consts[56])))
	*(*float64)(unsafe.Add(b, uint32(a)+368)) = K
	o = int64(*(*uint8)(unsafe.Add(b, uint32(i)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = o
	U = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = U
	Fn10157(m, a+352, a+176, 186552, 5297352)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	*(*float64)(unsafe.Add(b, uint32(a)+336)) = l2
	p = 1
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = p
	V = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = Z
	Fn9870(m, a+288, a+160, a+144, a+128)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(b, uint32(a)+296))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+288))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ab
	Fn10112(m, e, 0, a+112)
	b = m.M
	*(*int32)(unsafe.Add(b, uint32(c+e))) = 1
	*(*float64)(unsafe.Add(b, uint32(a)+320)) = base.F64_convert_i32_u(e)
	q = 72
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = q
	ac = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ai
	Fn9876(m, a+304, a+96, a+80, a+64, a+48)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+504))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+304))
	*(*int64)(unsafe.Add(b, uint32(a))) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+312))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ao
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	F = m.ExcPending
	if F == 0 {
		m.G0 = a + 2560
		return
	}
a:
	return
}
func Fn7258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, b, E, F, G, H, l, d, e, I, f, j, J, n, o, p int32
	var K, L, q, g, h, N, i, k, O, r, s, t, P, Q int32
	var c, u, v, R, S, w, T, U, V, W, X, Y, x, y, Z, aa int64
	var ab, ac, ad, ae, z, A, af, ag, ah, ai int64
	var B, C, aj, ak, al, am float64
	D = m.G0
	b = D - 2288
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(E-(b+240)) < 131073 {
		goto b
	}
	Fn8678(m, b+240)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	u = 4639129828656676864
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = v
	Fn9906(m, b+192, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+200))
	if 1 < uint64(w+-1) {
		goto h
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+192))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto c
	}
d:
	q = 0
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	al = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto i
	}
	h = q
j:
	if h == 0 {
		i = q
		goto k
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(g+h)+6)))
	i = N
k:
	if i == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+i<<2&28)+uint32(_consts[58])))
	if int32(uint32(k)>>16) != i {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(g+h)+12))
	r = g + O
	s = k & 65535
	t = s << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ac
	am = *(*float64)(unsafe.Add(a, uint32(r+t+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = am
f:
	z = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	af = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
l:
	m.G0 = b + 2288
	return
a:
	return
c:
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if V == 7 {
		goto m
	}
	e = l
n:
	if e == 0 {
		f = l
		goto o
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
o:
	if f == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[59])))
	if int32(uint32(j)>>16) != f {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + J
	o = j & 65535
	p = o << 3
	W = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = W
	ak = *(*float64)(unsafe.Add(a, uint32(n+p+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = ak
p:
	x = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = x
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aa
	Fn9881(m, l0, b+80, b+64)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto l
h:
	if w == 0 {
		goto d
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = U
	H = Fn10003(m, b+112)
	a = m.M
	if H == 0 {
		goto d
	}
	goto c
m:
	e = base.I32_trunc_sat_f64_u(aj)
	goto n
g:
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = Y
	Fn9162(m, b+160, b+96, 244736, 3286968)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto p
i:
	h = base.I32_trunc_sat_f64_u(al)
	goto j
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ae
	Fn9162(m, b+160, b+48, 290040, 3287040)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto f
	goto f
}
func Fn7345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 212328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2190048, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1156, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2929272, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+560)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+552))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+576)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+568))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7522(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, l, c, e, B, f, i, C, n, o, p, D, q int32
	var g, E, h, j, F, r, s, t, G, H, I, J, K, k, L int32
	var d, N, O, P, Q, R, S, T, U, V, W, u, X, Y, Z, v int64
	var w, aa, ab, x, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an float64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	e = l
g:
	if e == 0 {
		f = l
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = B
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[61])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + C
	o = i & 65535
	p = o << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	aj = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aj
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	q = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto j
	}
	g = q
k:
	if g == 0 {
		h = q
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = E
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[62])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + F
	s = j & 65535
	t = s << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	al = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = al
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	if base.I32_wrap_i64(u) != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	am = *(*float64)(unsafe.Add(a, uint32(b)+192))
	H = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(am))))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(H)
	k = b + 176
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	an = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_add(an, float64(-1))
o:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9878(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ai)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9162(m, b+144, b+112, 267592, 3079104)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(ak)
	goto k
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9162(m, b+144, b+96, 267592, 3079176)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn9872(m, b+176, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(v) != 4 {
		goto p
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9070(m, b+160, 1, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	if v == 1 {
		k = b + 176
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9067(m, b+144, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = b + 144
	goto e
}
func Fn7621(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, q, r, s, t int32
	var c, e, u, v, w, x, y, z, A, B, C, D, E, F, G, H int64
	var I, J, K, L, N, O, P, Q, R, S, d, T, U, f, V, W int64
	var X, g, h float64
	i = m.G0
	b = i - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(j-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	k = m.ExcPending
	if k != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	e = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if e == c {
		goto c
	}
	if e != 7 {
		goto d
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(X) == 0 {
		goto c
	}
d:
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	v = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = v
	Fn10157(m, b+336, b+96, 225840, 2955048)
	a = m.M
	l = m.ExcPending
	if l != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = x
	Fn10157(m, b+320, b+80, 225600, 2955120)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = z
	Fn10157(m, b+304, b+64, 225856, 2955192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	p = Fn10129(m, b+48, 146776, 11)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	q = Fn10129(m, b+32, 226008, 9)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if E&4294967167 != 67 {
		goto e
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
f:
	J = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if L&4294967167 != 67 {
		goto g
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = O
h:
	R = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = S
	d = 195
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = 4687006138342834176
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = 4687005313709113344
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 4687001190540509184
	T = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	if q != 0 {
		goto i
	}
	g = float64(0)
j:
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = g
	if p != 0 {
		goto k
	}
	h = float64(0)
l:
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = h
	f = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = 4687006413220741120
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = 4687006962976555008
	Fn10143(m, l0, 9, b+112)
	a = m.M
	m.G0 = b + 2400
	return
a:
	return
c:
	Fn10017(m, 42, 96968)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I
	Fn9072(m, b+256, b+16)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto f
g:
	P = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = Q
	Fn9072(m, b+256, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto h
i:
	g = float64(225984)
	goto j
k:
	h = float64(225984)
	goto l
}
func Fn7774(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, b, z, A, l, c, e, B, f, i, C, n, o, p, D, q int32
	var g, E, h, j, F, r, s, t, G, H, I, J, K, k, L int32
	var d, N, O, P, Q, R, S, T, U, V, W, u, X, Y, Z, v int64
	var w, aa, ab, x, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an float64
	y = m.G0
	b = y - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(z-(b+224)) < 131073 {
		goto b
	}
	Fn8678(m, b+224)
	a = m.M
	A = m.ExcPending
	if A != 0 {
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
	l = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if N == 7 {
		goto f
	}
	e = l
g:
	if e == 0 {
		f = l
		goto h
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = B
h:
	if f == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[63])))
	if int32(uint32(i)>>16) != f {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	n = c + C
	o = i & 65535
	p = o << 3
	O = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = O
	aj = *(*float64)(unsafe.Add(a, uint32(n+p+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = aj
i:
	R = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	q = 0
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if T == 7 {
		goto j
	}
	g = q
k:
	if g == 0 {
		h = q
		goto l
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(c+g)+6)))
	h = E
l:
	if h == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+h<<2&28)+uint32(_consts[64])))
	if int32(uint32(j)>>16) != h {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+g)+12))
	r = c + F
	s = j & 65535
	t = s << 3
	U = int64(*(*uint8)(unsafe.Add(a, uint32(r+s+t&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	al = *(*float64)(unsafe.Add(a, uint32(r+t+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+144)) = al
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = u
	X = *(*int64)(unsafe.Add(a, uint32(b)+144))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = X
	if base.I32_wrap_i64(u) != 72 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	am = *(*float64)(unsafe.Add(a, uint32(b)+192))
	H = *(*int32)(unsafe.Add(a, uint32(c+base.I32_trunc_sat_f64_u(am))))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(H)
	k = b + 176
e:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	an = *(*float64)(unsafe.Add(a, uint32(k)))
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_add(an, float64(-1))
o:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b))) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ah
	Fn9878(m, l0, b+16, b)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		m.G0 = b + 2272
		return
	}
a:
	return
f:
	e = base.I32_trunc_sat_f64_u(ai)
	goto g
c:
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn9162(m, b+144, b+112, 97064, 3072552)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto i
j:
	g = base.I32_trunc_sat_f64_u(ak)
	goto k
d:
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	Fn9162(m, b+144, b+96, 97064, 3072624)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto m
n:
	Y = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Z
	Fn9872(m, b+176, b+80)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+184))
	if base.I32_wrap_i64(v) != 4 {
		goto p
	}
	w = 1
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	aa = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	x = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	Fn9070(m, b+160, 1, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto o
p:
	if v == 1 {
		k = b + 176
		goto e
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ad
	Fn9067(m, b+144, b+64)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	k = b + 144
	goto e
}
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var o, b, p, q, r, s, t, u, v, w, f, x, y, z, A, B int32
	var d, C, D, E, F, G, H, I, J, e, g, K, L, N, O, P int64
	var Q, R, S, h, i, j, c, k, l, n, T, U, V, W, X, Y int64
	var Z, aa, ab, ac int64
	var ad, ae float64
	o = m.G0
	b = o - 2496
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(p-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	r = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if r != 0 {
		goto d
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l5)))
	if base.I32_trunc_sat_f64_u(ad) == 0 {
		goto b
	}
d:
	C = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	s = Fn10129(m, b+224, 139328, 6)
	a = m.M
	if s != 0 {
		goto b
	}
	E = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = F
	t = Fn10129(m, b+208, 268952, 8)
	a = m.M
	if t != 0 {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = H
	u = Fn10129(m, b+192, 139312, 6)
	a = m.M
	if u != 0 {
		goto b
	}
	I = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = J
	v = Fn10129(m, b+176, 311872, 11)
	a = m.M
	if v != 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	f = w + l1
	ae = *(*float64)(unsafe.Add(a, uint32(f)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = ae
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	g = int64(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = e
	K = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	Fn9870(m, b+416, b+160, b+144, b+128)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if O&4294967167 != 67 {
		goto e
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = Q
f:
	h = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = i
	j = 195
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = 4692490502342180864
	Fn10143(m, b+384, 3, b+304)
	a = m.M
	k = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	l = 7
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = c
	n = 4680768883756367872
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	T = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	Fn9118(m, b+288, b+96, b+80, b+64, b+48)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = W
	Fn10015(m, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto g
	}
	X = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	Fn10004(m, l0, b+16, b)
	a = m.M
h:
	m.G0 = b + 2496
	return
e:
	R = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = S
	Fn9072(m, b+352, b+112)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto f
g:
	ab = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ac
	goto h
}
func Fn7919(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, F, G, k, c, d, H, e, i, I, l, n, o, J, K int32
	var L, p, f, N, g, j, O, q, r, s, P, Q int32
	var h, R, S, T, U, t, u, v, w, V, W, x, X, Y, Z, aa int64
	var ab, ac, y, z, A, B, ad, ae, af, ag int64
	var ah, ai, C, D, aj, ak float64
	E = m.G0
	b = E - 2272
	m.G0 = b
	if 33030144 <= uint32(b+224) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(F-(b+224)) < 131073 {
		goto c
	}
	Fn8678(m, b+224)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(l1)))
	R = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if R == 7 {
		goto h
	}
	d = k
i:
	if d == 0 {
		e = k
		goto j
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = H
j:
	if e == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[65])))
	if int32(uint32(i)>>16) != e {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	l = c + I
	n = i & 65535
	o = n << 3
	S = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = S
	ai = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ai
k:
	t = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	w = 4638496509959077888
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = t
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	W = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = W
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9870(m, l0, b+112, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if 1 < uint64(x+-1) {
		goto l
	}
	C = *(*float64)(unsafe.Add(a, uint32(l0)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto e
	}
b:
	m.G0 = b + 2272
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(ah)
	goto i
d:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	Fn9162(m, b+176, b+128, 267832, 3570864)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto k
e:
	p = 0
	aj = *(*float64)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if Z == 7 {
		goto m
	}
	f = p
n:
	if f == 0 {
		g = p
		goto o
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = N
o:
	if g == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[66])))
	if int32(uint32(j)>>16) != g {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	q = c + O
	r = j & 65535
	s = r << 3
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aa
	ak = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = ak
g:
	y = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = z
	A = 195
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = A
	B = 4683246083453747200
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = y
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad
	Fn9870(m, b+176, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto b
l:
	if x == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	L = Fn10003(m, b+64)
	a = m.M
	if L == 0 {
		goto b
	}
	goto e
m:
	f = base.I32_trunc_sat_f64_u(aj)
	goto n
f:
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ac
	Fn9162(m, b+176, b+48, 267872, 3570936)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn8003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, f, e, c, g, w, h, i, x, y, j, z, A int32
	var B, C, D, E, F, G, H int32
	var d, k, l, I, J, n, K, L, N, O, P, o, Q, p, q, R int64
	var S, T, U, V, W, X, Y, r, Z, aa, ab, ac, s int64
	var ad, ae, af, ag, ah, ai float64
	t = m.G0
	b = t - 2304
	m.G0 = b
	if 33030144 <= uint32(b+256) {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(u-(b+256)) < 131073 {
		goto b
	}
	Fn8678(m, b+256)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
b:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = d
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	e = Fn10114(m, l1, 2)
	a = m.M
	c = f + e
	ad = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ad
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto d
	}
	Fn10056(m, e)
	a = m.M
d:
	ae = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ae
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(l)
	g = base.I32_wrap_i64(l)
	if uint32(g) < 3 {
		goto e
	}
	Fn10056(m, e)
	a = m.M
e:
	I = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = I
	J = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = J
	Fn10157(m, b+208, b+160, 137896, 5575704)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+216))
	if n == 0 {
		goto f
	}
	if n != 7 {
		goto c
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+208))
	if base.I32_trunc_sat_f64_u(af) != 0 {
		goto c
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 37
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(h)
	i = f + h
	K = int64(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[67]))))
	ag = *(*float64)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = K
	if g == 0 {
		goto g
	}
	L = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = P
	Fn9166(m, b+192, b+144, 137896, b+128, 5575776, 1)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	j = f + y
	ah = *(*float64)(unsafe.Add(a, uint32(j)+uint32(_consts[69])))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ah
	o = int64(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[70]))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = o
	Q = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn10157(m, b+224, b+112, 127168, 5575848)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = W
	Fn9876(m, b+176, b+96, b+80, b+64, b+48)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Y
	Fn10157(m, b+176, b+32, 721928, 5575920)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	ai = *(*float64)(unsafe.Add(a, uint32(b)+176))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = ai
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Fn10113(m, D+6195, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(E)
	if base.I32_wrap_i64(r) == C {
		goto h
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ac
	Fn9166(m, b+208, b+16, 721656, b, 5576712, 1)
	a = m.M
	F = m.ExcPending
	if F == 0 {
		s = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
		*(*int64)(unsafe.Add(a, uint32(l0))) = s
		m.G0 = b + 2304
		return
	}
a:
	return
h:
	Fn10017(m, 42, 96824)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
func Fn8187(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, f, q, r, d, e, g, s int32
	var h, i, j, t, u, v, w, c, k, x, y, z int64
	var A float64
	l = m.G0
	b = l - 2240
	m.G0 = b
	if 33030144 <= uint32(b+192) {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(n-(b+192)) < 131073 {
		goto b
	}
	Fn8678(m, b+192)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
b:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	i = int64(-9223372036854775807 - 1)
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	j = 1
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = j
	t = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = j
	Fn8764(m, b+176, b+96, b+80)
	a = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	A = *(*float64)(unsafe.Add(a, uint32(b)+176))
	if base.F64_eq(A, float64(0)) != 0 {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 195
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4647151865492930560
c:
	m.G0 = b + 2240
	return
a:
	return
d:
	f = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	r = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	d = Fn10049(m, r, 72)
	a = m.M
	e = q + d
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	g = 16
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d + g
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	v = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = w
	Fn10109(m, d, f, b+64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_u(d)
	k = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = k
	z = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	Fn9185(m, l0, b+48, b+32, b+g, b)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, b, y, z, i, e, d, f, A, j, B, C, D, E, F, G int32
	var H, I, c, k, l, J, n, o, K, L int32
	var N, O, p, P, Q, R, q, r, S, T, U, V, W, X, Y, Z int64
	var s, g, aa, t, u, h, ab, v, w int64
	var ac, ad, ae, af, ag float64
	x = m.G0
	b = x - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(y-(b+304)) < 131073 {
		goto b
	}
	Fn8678(m, b+304)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
b:
	i = 2
	e = Fn10114(m, l1, i)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = O
	Fn9120(m, b+272, i)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(b)+272))
	f = d + base.I32_trunc_sat_f64_u(ac)
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 4607182418800017408
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(A)
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71])))
	if j != 0 {
		goto c
	}
	B = Fn10115(m, 215040)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(B)
	p = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	P = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	Fn9394(m, b+256, b+160, 2191992, b+144)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
d:
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	r = 4681387359046991872
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = r
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	U = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn9304(m, b+256, b+128, b+112, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	G = Fn10113(m, F+1176, e)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = base.F64_convert_i32_u(G)
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == E {
		goto e
	}
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Z
	Fn9166(m, b+288, b+80, 6328, b+64, 2937480, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	c = d + e
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(k)
	l = d + k
	s = int64(*(*uint8)(unsafe.Add(a, uint32(l)+160)))
	ad = *(*float64)(unsafe.Add(a, uint32(l)+152))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	aa = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn9881(m, b+208, b+48, b+32)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ae = *(*float64)(unsafe.Add(a, uint32(b)+208))
	t = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(t)
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = ae
	if uint32(base.I32_wrap_i64(t)) < 3 {
		goto f
	}
	Fn10056(m, e)
	a = m.M
f:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 37
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(n)
	o = d + n
	u = int64(*(*uint8)(unsafe.Add(a, uint32(o)+864)))
	af = *(*float64)(unsafe.Add(a, uint32(o)+856))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ab
	Fn9881(m, b+208, b+16, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ag = *(*float64)(unsafe.Add(a, uint32(b)+208))
	v = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(v)
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = ag
	if uint32(base.I32_wrap_i64(v)) < 3 {
		goto g
	}
	Fn10056(m, e)
	a = m.M
g:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 2352
	return
a:
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(f)+6)) = uint16(j)
	goto d
e:
	Fn10017(m, 42, 96824)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, b, w, x, y, z, A, B, C, D, E, l, F, G, H int32
	var c, e, I, J, K, L, g, n, o, N, O, P, Q, R, S, T int64
	var f, U, V, W, X, Y, Z, aa, h, ab, ac, ad, ae, af, ag int64
	var d, p, i, j, q, r, s, ah, k, t, u, ai float64
	v = m.G0
	b = v - 2304
	m.G0 = b
	if 33030144 <= uint32(b+240) {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+240)) < 131073 {
		goto e
	}
	Fn8678(m, b+240)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	d = *(*float64)(unsafe.Add(a, uint32(l2)))
	e = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = d
	if 1 < uint64(e+-1) {
		goto i
	}
	p = float64(0)
	if base.F64_gt(d, p)|base.F64_lt(d, p) == 0 {
		j = d
		n = e
		goto j
	}
k:
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = L
	Fn10157(m, b+2288, b+144, 80, 4511976)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	i = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	g = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = i
	if 1 < uint64(g+-1) {
		goto l
	}
	j = i
	n = g
j:
	q = float64(0)
	if base.F64_gt(j, q)|base.F64_lt(j, q) == 1 {
		goto f
	}
	k = j
	f = n
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(l0))) = k
	if 1 < uint64(f+-1) {
		goto m
	}
	t = *(*float64)(unsafe.Add(a, uint32(l0)))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto c
	}
d:
	m.G0 = b + 2304
	return
a:
	return
f:
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Q
	Fn10157(m, l0, b+112, 80, 4512048)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = S
	Fn10157(m, b+2288, b+96, 368, 4512120)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+2288))
	k = ah
	f = T
	goto b
g:
	N = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = O
	A = Fn10003(m, b+128)
	a = m.M
	if A == 0 {
		k = s
		f = o
		goto b
	}
	goto f
h:
	k = r
	f = 0
	goto b
l:
	if g != 0 {
		s = i
		o = g
		goto g
	}
	r = i
	goto h
i:
	if e == 0 {
		r = d
		goto h
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = J
	y = Fn10003(m, b+160)
	a = m.M
	if y != 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+2296)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+2288)) = d
	s = d
	o = e
	goto g
c:
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = E + l1
	W = int64(*(*uint8)(unsafe.Add(a, uint32(l)+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = W
	ai = *(*float64)(unsafe.Add(a, uint32(l)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = ai
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = Y
	Fn10157(m, b+208, b+64, 80, 4512192)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aa
	Fn10157(m, b+192, b+48, 368, 4512264)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ae
	Fn9870(m, b+2288, b+32, b+16, b)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+2296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+2288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ag
	goto d
m:
	if f == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	D = Fn10003(m, b+80)
	a = m.M
	if D == 0 {
		goto d
	}
	goto c
	goto c
}
func Fn8804(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, G, H, q, c, r, s, t, I, J, K, L, u, N, O, P int64
	var d, v, w, Q, R int64
	var S, b, T, U, x, e, y, V, W, X, j, Y, Z, aa, z, ab int32
	var f, ac, ad, k, g, ae, af, ag, ah, h, l, A, B, ai, n, o int32
	var C, D, aj, ak int32
	var al, am, an, E, F, ao, i float64
	p = 0
	S = m.G0
	b = S - 208
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = p
	T = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if T != 11 {
		goto e
	}
	G = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = H
	Fn8795(m, b+160, b+96)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 72
	al = *(*float64)(unsafe.Add(a, uint32(b)+160))
	x = base.I32_trunc_sat_f64_u(al)
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = base.F64_convert_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	am = *(*float64)(unsafe.Add(a, uint32(l1)))
	y = e + base.I32_trunc_sat_f64_u(am)
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	W = *(*int32)(unsafe.Add(a, uint32(e+V)))
	X = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_sub(base.F64_convert_i32_u(W), base.F64_convert_i32_s(X))
	j = e + x
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(Y) < 2 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 < uint32(Z) {
		goto g
	}
f:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = q
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = t
	I = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
	ab = Fn10148(m, b+80, b+64)
	a = m.M
	if ab == 1 {
		i = float64(0)
		goto c
	}
	K = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = K
	L = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = L
	an = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = e + base.I32_trunc_sat_f64_u(an)
	ac = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(f)))
	k = ac
	g = ad
h:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	if ae == g {
		h = k
		l = g
		goto i
	}
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = u
	*(*float64)(unsafe.Add(a, uint32(b)+112)) = base.F64_convert_i32_s(g)
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+112))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = u
	af = Fn8894(m, b+48, b+32, k)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f)))
	h = af
	l = ah
i:
	E = float64(1)
	A = e + l
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B <= h {
		i = E
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+4))
	n = e + (ai + h<<3)
	o = h
j:
	d = *(*int64)(unsafe.Add(a, uint32(n)))
	if d != -1 {
		goto k
	}
	C = o + 1
	if B != C {
		n = n + 8
		o = C
		goto j
	}
	i = E
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 208
	return
e:
	Fn10017(m, 42, 61856)
	a = m.M
	ak = m.ExcPending
	if ak != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
g:
	aa = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = *(*int64)(unsafe.Add(a, uint32(e+aa)+8))
	if c == 0 {
		r = 0
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = r
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
		goto b
	}
	if !(18444492273895866367 < uint64(c)) {
		*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
		goto b
	}
	if c&4398046511104 != 0 {
		z = b + 128
		*(*int64)(unsafe.Add(a, uint32(z)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(z))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(c)), float64(2.251799813685248e+15))
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(c)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(c))
	goto b
l:
	i = F
	goto c
k:
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = d
d:
	v = *(*int64)(unsafe.Add(a, uint32(b)+136))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+128))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = w
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	Fn9041(m, b+128, b+16, b)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto a
	}
	F = float64(0)
	ao = *(*float64)(unsafe.Add(a, uint32(b)+128))
	if base.F64_ne(ao, F) != 0 {
		k = o + 1
		g = l
		goto h
	}
	goto l
m:
	if d&4398046511104 != 0 {
		D = b + 128
		*(*int64)(unsafe.Add(a, uint32(D)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(D))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+128)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto d
}
func Fn8864(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, i, v, w, j, x, y, z, A, k, l, B, C, D, E, d int64
	var n, o, F, G, p, H, I, q, r, J, K, L, N, O, P int64
	var Q, b, R, S, T, e, U, V, W, X, Y, Z, aa, ab, ac, g int32
	var s, ad, ae int32
	var af, ag, f, ah, c, t, u, ai, aj float64
	h = 0
	Q = m.G0
	b = Q - 320
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	R = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if R != 0 {
		goto f
	}
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = i
	*(*int64)(unsafe.Add(a, uint32(l4))) = i
f:
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if S == 0 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	Fn8865(m, b+304, b+208)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	af = *(*float64)(unsafe.Add(a, uint32(b)+304))
	ag = *(*float64)(unsafe.Add(a, uint32(l4)))
	e = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = j
	f = float64(-1)
	if e&-129 == 67 {
		c = f
		goto c
	}
	if e < 6 {
		c = f
		goto c
	}
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0) != 0 {
		c = f
		goto c
	}
	switch e + -13 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = 4678645177047318528
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	B = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	Fn9303(m, b+304, b+160, b+144, -1789537174)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
e:
	X = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if X == 0 {
		c = f
		goto c
	}
	D = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = E
	Fn8865(m, b+272, b+128)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	ah = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = ah
c:
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = af
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = c
	d = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = d
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	o = 2
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	Z = Fn8868(m, b+112, b+96, b+80)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 13
	*(*float64)(unsafe.Add(a, uint32(l0))) = base.F64_convert_i32_u(Z)
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(p+-1) {
		goto j
	}
	t = *(*float64)(unsafe.Add(a, uint32(l1)))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto d
	}
b:
	m.G0 = b + 320
	return
g:
	Fn10017(m, 42, 61160)
	a = m.M
	ae = m.ExcPending
	if ae != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
i:
	z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = A
	Fn8867(m, b+304, b+192)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto e
h:
	x = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = y
	Fn8866(m, b+304, b+176)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto e
d:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87752 {
		goto b
	}
	q = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	r = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = r
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = r
	Fn9303(m, b+304, b+48, b+32, 132808088)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if g&-129 == 67 {
		goto b
	}
	if g < 6 {
		goto b
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+304))
	s = 0
	if base.B2i32(g != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != s) == s {
		goto b
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	Fn9306(m, b+272, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	goto b
j:
	if p == 0 {
		goto b
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = I
	ab = Fn10003(m, b+64)
	a = m.M
	if ab == 0 {
		goto b
	}
	goto d
	goto d
}
func Fn8945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var K, b, o, p, e, q, L, g, r, N, O, s, P, Q, R, t int32
	var u, S, T, v, h, i, c, w, U, V, x, W, y, X, z, A int32
	var B, Y, Z, C, D, j, E, F, aa, k, ab, ac, ad, ae, af int32
	var ag, ah, l, ai, f float64
	var n, G, H, aj, ak, al, d, am, an, ao, ap, I, J, aq, ar, as int64
	var at, au, av, aw, ax, ay, az, aA int64
	_, _, _, _, _ = R, T, U, ac, ae
	K = m.G0
	b = K - 256
	m.G0 = b
	o = -1
	p = 0
j:
	if o == 1 {
		B = p
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto d
	}
	if e < 6 {
		goto d
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	q = 0
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == q) == q {
		goto k
	}
d:
	Fn10017(m, 42, 58392)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
l:
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 256
	return
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	ae = 0
	af = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = af + -1
	goto b
n:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = ad + -1
	goto b
a:
	Z = int32(m.ExcTag)
	aA = int64(m.ExcVals[0])
	m.ExcPending = 0
	if Z == 0 {
		goto o
	}
	m.ExcPending = 1
p:
	return
c:
	if B != 0 {
		goto n
	}
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	av = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	Fn9304(m, b+160, b+40, b+24, b+8)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto m
k:
	g = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if g&-129 == 67 {
		goto e
	}
	if g < 6 {
		goto e
	}
	ah = *(*float64)(unsafe.Add(a, uint32(l3)))
	r = 0
	if base.B2i32(g == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ah) == r) == r {
		goto q
	}
e:
	Fn10017(m, 42, 58424)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto l
q:
	if e != 33 {
		goto r
	}
	l = *(*float64)(unsafe.Add(a, uint32(l2)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(n) != 7 {
		f = l
		d = n
		goto f
	}
	if base.I32_trunc_sat_f64_u(l) == 0 {
		f = l
		d = n
		goto f
	}
	G = 195
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = G
	H = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = H
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = G
	Fn9293(m, b+208, b+136, b+120)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*float64)(unsafe.Add(a, uint32(b)+208))
	al = *(*int64)(unsafe.Add(a, uint32(b)+216))
	f = ai
	d = al
f:
	s = base.I32_wrap_i64(d)
	if s != 5 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
g:
	I = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = J
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = I
	as = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = at
	Fn8787(m, l0, b+88, b+72, b+56)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto b
r:
	R = 0
	t = *(*int32)(unsafe.Add(a, _consts[72]))
	u = t + 1
	*(*int32)(unsafe.Add(a, _consts[72])) = u
	S = *(*int32)(unsafe.Add(a, _consts[73]))
	if t < S {
		y = u
		goto h
	}
	T = 0
	v = *(*int32)(unsafe.Add(a, _consts[72]))
	h = *(*int32)(unsafe.Add(a, _consts[73]))
	if v <= h {
		w = h
		goto t
	}
	i = h
u:
	if i != 0 {
		goto v
	}
	c = 8
w:
	if c < v {
		i = c
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = c
	w = c
t:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[74]))
	x = Fn8674(m, V, w*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[74])) = x
	if x != 0 {
		goto x
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = d
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = f
	if s&-129 == 67 {
		am = *(*int64)(unsafe.Add(a, uint32(b)+232))
		*(*int64)(unsafe.Add(a, uint32(b)+184)) = am
		an = *(*int64)(unsafe.Add(a, uint32(b)+224))
		*(*int64)(unsafe.Add(a, uint32(b)+176)) = an
		goto g
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ap
	Fn9072(m, b+176, b+104)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto g
h:
	X = *(*int32)(unsafe.Add(a, _consts[74]))
	z = X + y*164 + -164
	A = b + 156
	if A == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	B = 0
	goto c
x:
	W = *(*int32)(unsafe.Add(a, _consts[72]))
	y = W
	goto h
v:
	c = i << 1
	goto w
y:
	base.Wasm_trap_unreachable()
	for {
	}
o:
	C = int32(aA)
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	j = *(*int32)(unsafe.Add(a, uint32(C)))
	E = b + 156
	F = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if F == 0 {
		goto i
	}
	if E == 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa == E {
		goto z
	}
	k = 0
A:
	if k != 0 {
		goto B
	}
	Fn66(m, j, D)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto p
	}
	base.Wasm_trap_unreachable()
	for {
	}
B:
	o = k
	p = D
	goto j
i:
	base.Wasm_trap_unreachable()
	for {
	}
z:
	k = F
	goto A
}
func Fn8967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, b, F, i, G, H, I, j, l, J, K, L, n, N, O, k int32
	var o, P int32
	var p, Q, R, q, r, S, T, g, s, t, U, V, W, X, Y, Z int64
	var u, v, aa, ab, h, w, x, ac, ad, ae, af, ag, ah, c int64
	var y, z, e, A, B, ai, aj, f, C, D, ak, al, d float64
	E = m.G0
	b = E - 240
	m.G0 = b
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if 1 < uint64(p+-1) {
		goto f
	}
	y = *(*float64)(unsafe.Add(a, uint32(l3)))
	z = float64(0)
	i = base.F64_gt(y, z) | base.F64_lt(y, z)
d:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if G != 0 {
		goto g
	}
	e = base.F64_convert_i32_s(i)
	q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(q+-1) {
		goto h
	}
	A = *(*float64)(unsafe.Add(a, uint32(l1)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto e
	}
i:
	c = 2
	d = e
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	m.G0 = b + 240
	return
f:
	if base.B2i32(p == 0) != 0 {
		i = 0
		goto d
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	F = Fn10003(m, b+160)
	a = m.M
	i = F
	goto d
g:
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	L = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	n = Fn10049(m, L, 34)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(K+n))) = base.I64_extend_i32_u(i) | -2234207627640832
	f = base.F64_convert_i32_u(n)
	u = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if 1 < uint64(u+-1) {
		goto j
	}
	C = *(*float64)(unsafe.Add(a, uint32(l1)))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) == 1 {
		goto c
	}
k:
	c = 34
	d = f
	goto a
e:
	ai = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ai) == 87768 {
		goto i
	}
	g = 2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = e
	s = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = s
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = t
	Fn9303(m, b+224, b+48, b+32, 132808088)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if j&-129 == 67 {
		c = g
		d = e
		goto a
	}
	if j < 6 {
		c = g
		d = e
		goto a
	}
	aj = *(*float64)(unsafe.Add(a, uint32(b)+224))
	l = 0
	if base.B2i32(j != 7)|base.B2i32(base.I32_trunc_sat_f64_u(aj) != l) == l {
		c = g
		d = e
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = Z
	Fn9306(m, b+192, b+16, b)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto b
	}
	c = g
	d = e
	goto a
h:
	r = 2
	if q == 0 {
		c = r
		d = e
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = T
	H = Fn10003(m, b+64)
	a = m.M
	if H == 0 {
		c = r
		d = e
		goto a
	}
	goto e
b:
	return
c:
	ak = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(ak) == 87768 {
		goto k
	}
	h = 34
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = f
	w = 4645322278144311296
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	x = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = x
	ac = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Fn9303(m, b+224, b+128, b+112, 132808088)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if k&-129 == 67 {
		c = h
		d = f
		goto a
	}
	if k < 6 {
		c = h
		d = f
		goto a
	}
	al = *(*float64)(unsafe.Add(a, uint32(b)+224))
	o = 0
	if base.B2i32(k != 7)|base.B2i32(base.I32_trunc_sat_f64_u(al) != o) == o {
		c = h
		d = f
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ah
	Fn9306(m, b+192, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto b
	}
	c = h
	d = f
	goto a
j:
	v = 34
	if u == 0 {
		c = v
		d = f
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	N = Fn10003(m, b+144)
	a = m.M
	if N == 0 {
		c = v
		d = f
		goto a
	}
	goto c
	goto c
}
func Fn9094(m *base.Module, l0 int32) int32 {
	a := m.M
	var Q, b, f, R, u, S, T, U, V, W, X, v, w, Y, x, Z int32
	var aa, g, ab, ac, ad, ae, y, af, ag, c, z, A, i, h, j, ah int32
	var ai, k, aj, ak, l, n, o, B, C, al, am, D, an, E, ao, F int32
	var ap, aq, ar, G, as, at, H, au, av, d int32
	var I, aw, ax, J, ay, K, p, az, aA, L, aB, N float64
	var q, aC, aD, aE, aF, aG, aH, aI, r, O, P, e, aJ, aK, aL, aM int64
	var aN, aO, aP, s, aQ, t int64
	_ = Z
	Q = m.G0
	b = Q - 128
	m.G0 = b
	I = *(*float64)(unsafe.Add(a, uint32(l0)))
	q = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	f = base.I32_wrap_i64(q)
	if f == 7 {
		goto h
	}
	g = 0
c:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = q
	aC = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aC
	if f == 7 {
		goto e
	}
	if f != 33 {
		goto i
	}
	aD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aE
	Fn9297(m, b+96, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	aF = *(*int64)(unsafe.Add(a, uint32(b)+104))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+96))
	J = aw
	r = aF
j:
	if base.I32_wrap_i64(r) != 0 {
		K = J
		P = r
		goto k
	}
l:
	Fn9435(m, b+64, f)
	a = m.M
	ag = m.ExcPending
	if ag != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+72))
	if O == 0 {
		goto f
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+64))
	K = ay
	P = O
k:
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	p = K
	e = P
m:
	z = base.I32_trunc_sat_f64_u(p)
	if e != 7 {
		goto n
	}
	if z == 0 {
		goto f
	}
n:
	A = 1
	i = base.I32_wrap_i64(e)
	if i != 7 {
		d = A
		goto b
	}
	h = c + z
	j = int32(*(*uint16)(unsafe.Add(a, uint32(h)+6)))
	if j != 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	k = ah
p:
	if k < 1 {
		goto q
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	l = c + 17
	n = c + 16
	o = aj
	B = k
r:
	if j != 0 {
		goto s
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n+C))))
	if al&4 == 0 {
		goto g
	}
	E = c + C + o*20 + 18
t:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ao != 5 {
		d = A
		goto b
	}
g:
	F = B + -1
	if F != 0 {
		l = l + 12
		n = n + 20
		o = o + 1
		B = F
		goto r
	}
q:
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*float64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = e
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aJ
	if i == 7 {
		goto d
	}
	if i != 33 {
		goto u
	}
	aK = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aL
	Fn9297(m, b+96, b+16)
	a = m.M
	ap = m.ExcPending
	if ap != 0 {
		goto a
	}
	aM = *(*int64)(unsafe.Add(a, uint32(b)+104))
	az = *(*float64)(unsafe.Add(a, uint32(b)+96))
	L = az
	s = aM
v:
	if base.I32_wrap_i64(s) != 0 {
		N = L
		t = s
		goto w
	}
x:
	Fn9435(m, b+112, 7)
	a = m.M
	at = m.ExcPending
	if at != 0 {
		goto a
	}
	aQ = *(*int64)(unsafe.Add(a, uint32(b)+120))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+112))
	N = aB
	t = aQ
w:
	if t != 0 {
		p = N
		e = t
		goto m
	}
f:
	H = 0
	if g == H {
		d = H
		goto b
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[78])) = av
	d = au
b:
	m.G0 = b + 128
	return d
h:
	R = 0
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(u+base.I32_trunc_sat_f64_u(I))+5)))
	if S != 0 {
		g = R
		goto c
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[78]))
	V = *(*int32)(unsafe.Add(a, _consts[77]))
	if U == V {
		d = T
		goto b
	}
	W = Fn9364(m)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	v = u + W
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if w&16 != 0 {
		g = 1
		goto c
	}
	Y = w | 16
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(Y)
	x = 1
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[77]))
	*(*int32)(unsafe.Add(a, _consts[77])) = aa + x
	g = x
	goto c
a:
	return 0
e:
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+112))
	y = ae + base.I32_trunc_sat_f64_u(ax)
	aI = int64(*(*uint8)(unsafe.Add(a, uint32(y)+5)))
	af = *(*int32)(unsafe.Add(a, uint32(y)+8))
	J = base.F64_convert_i32_s(af)
	r = aI
	goto j
i:
	aG = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aH
	Fn9295(m, b+112, b+32)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ad != 7 {
		goto l
	}
	goto e
o:
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	k = ai
	goto p
s:
	am = *(*int32)(unsafe.Add(a, uint32(c+ak+j*24)+8))
	D = l + am
	an = int32(*(*uint8)(unsafe.Add(a, uint32(D+-1))))
	if an&4 == 0 {
		goto g
	}
	E = D
	goto t
d:
	aA = *(*float64)(unsafe.Add(a, uint32(b)+112))
	G = c + base.I32_trunc_sat_f64_u(aA)
	aP = int64(*(*uint8)(unsafe.Add(a, uint32(G)+5)))
	as = *(*int32)(unsafe.Add(a, uint32(G)+8))
	L = base.F64_convert_i32_s(as)
	s = aP
	goto v
u:
	aN = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b))) = aO
	Fn9295(m, b+112, b)
	a = m.M
	aq = m.ExcPending
	if aq != 0 {
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	if ar != 7 {
		goto x
	}
	goto d
	goto d
}
func Fn9141(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, h, x, y, z, A, B, C, d, l, i, n, D, E, F, G int64
	var H, I, J, K, L, N, O, P, Q, R int64
	var S, b, o, j, p, e, T, U, V, W, q, f, r, k, g, s int32
	var X, Y, t, Z, aa, ab, u, v, ac, ad int32
	var ae, af, ag, w, ah float64
	c = 0
	S = m.G0
	b = S - 240
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = c
	h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if h == c {
		goto f
	}
	ae = *(*float64)(unsafe.Add(a, uint32(l1)))
	o = base.I32_trunc_sat_f64_u(ae)
	if h != 7 {
		goto i
	}
	if o == 0 {
		goto f
	}
i:
	Fn9120(m, b+176, 2)
	a = m.M
	af = *(*float64)(unsafe.Add(a, uint32(b)+176))
	j = base.I32_wrap_i64(h)
	if j&-129 == 67 {
		goto b
	}
	if j < 6 {
		goto b
	}
	p = 0
	if base.B2i32(j != 7)|base.B2i32(o != p) == p {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e&-129 == 67 {
		goto c
	}
	if e < 6 {
		goto c
	}
	ag = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.B2i32(e == 7)&base.B2i32(base.I32_trunc_sat_f64_u(ag) == 0) != 0 {
		goto c
	}
	if e != 33 {
		goto j
	}
	x = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = y
	Fn8828(m, b+176, b+128)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
g:
	w = base.F64_convert_i32_u(base.I32_trunc_sat_f64_u(af))
	W = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	ah = *(*float64)(unsafe.Add(a, uint32(b)+176))
	f = q + base.I32_trunc_sat_f64_u(ah)
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r < 1 {
		goto k
	}
	k = q
	g = W
	s = r
l:
	if uint32(s) <= uint32(g) {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(X) <= uint32(g) {
		goto d
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = *(*int64)(unsafe.Add(a, uint32(k+Y)))
	if d == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(d) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = d
e:
	i = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = i
	n = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 7
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = w
	D = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	Fn9305(m, b+192, b+112, b+96)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	if base.I32_wrap_i64(i) != 1 {
		goto n
	}
	F = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = K
	Fn9292(m, b+176, b+32, b+16, b)
	a = m.M
	aa = m.ExcPending
	if aa != 0 {
		goto a
	}
h:
	u = g + 1
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if u < v {
		k = k + 8
		g = u
		s = v
		goto l
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*float64)(unsafe.Add(a, uint32(l0))) = w
	m.G0 = b + 240
	return
f:
	Fn10017(m, 42, 57416)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn10017(m, 42, 5040)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = C
	Fn9310(m, b+176, b+160, 3)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto g
j:
	z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = A
	Fn9310(m, b+176, b+144, 3)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		goto g
	}
a:
	return
d:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	goto e
m:
	if d&4398046511104 != 0 {
		t = b + 176
		*(*int64)(unsafe.Add(a, uint32(t)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(t))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto e
n:
	L = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = R
	Fn9292(m, b+176, b+80, b+64, b+48)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn9201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var aM, b, aN, aO, aP, C, V, e, W, X, aQ, f, i, aR, aS, aT int32
	var D, aU, Y, E, q, aV, aW, Z, aX, aY, aZ, a0, aa, ab, F, r int32
	var a1, a2, a3, ac, a4, g, j, a5, a6, a7, G, a8, ad, H, s, a9 int32
	var ba, ae, bb, bc, bd, be, k, af, I, J, ag, ah, ai, aj, ak, t int32
	var u, K, al, am, bf, an, v, bg, w, x, ao, l, ap, aq, n, L int32
	var bh, N, O, bi, ar, o, as, at, au, h, av, aw, ax, ay, P, y int32
	var Q, R, az, bj, bk, aA, aB, aC, aD int32
	var aE, bl, bm, bn, bo, bp, bq, br, bs, bt, aF, bu, bv, aG, bw, bx int64
	var by, bz, aH, bA, bB, S, aI, bC, bD, bE int64
	var T, aJ, U, aK, z, bF, A, bG, B, c, aL, d, p float64
	_, _, _, _, _, _ = aS, aX, a0, a6, bb, be
	aM = m.G0
	b = aM - 64
	m.G0 = b
	aN = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if aN != 0 {
		goto q
	}
	aE = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(l3))) = aE
q:
	bl = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bl&4294967167 != 67 {
		goto r
	}
	bm = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bn
s:
	bq = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = bq
	br = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l2))) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bs
	bt = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bt
	Fn9202(m, b+48, b+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto t
	}
	T = *(*float64)(unsafe.Add(a, uint32(b)+48))
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aF = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	if aF == 195 {
		aK = aJ
		aI = aF
		goto e
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	V = C + base.I32_trunc_sat_f64_u(aJ)
	e = *(*int32)(unsafe.Add(a, uint32(V)))
	W = e + 6
	if uint32(W) < 8193 {
		goto u
	}
	X = 195
	aQ = m.G0
	f = aQ - 32
	m.G0 = f
	i = W
f:
	aR = *(*int32)(unsafe.Add(a, _consts[79]))
	if aR != 0 {
		goto v
	}
	Fn10023(m)
	a = m.M
	goto f
r:
	bo = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bp
	Fn9072(m, b+48, b+32)
	a = m.M
	aO = m.ExcPending
	if aO == 0 {
		goto s
	}
t:
	return
e:
	t = base.I32_trunc_sat_f64_u(aK)
	z = float64(-1)
	if base.I32_wrap_i64(aI) != 0 {
		goto w
	}
	if t == 0 {
		p = z
		goto a
	}
w:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	bF = *(*float64)(unsafe.Add(a, uint32(l1)))
	K = base.I32_trunc_sat_f64_u(bF)
	al = *(*int32)(unsafe.Add(a, uint32(u+K)))
	am = *(*int32)(unsafe.Add(a, uint32(u+t)))
	if am != -1 {
		o = am
		goto x
	}
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = bD
	A = float64(0)
	bf = 0
	an = *(*int32)(unsafe.Add(a, _consts[0]))
	bG = *(*float64)(unsafe.Add(a, uint32(b)))
	v = an + base.I32_trunc_sat_f64_u(bG)
	bg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	x = *(*int32)(unsafe.Add(a, uint32(an+(bg-w)+-4)))
	if x < bf {
		c = A
		goto b
	}
	ao = *(*int32)(unsafe.Add(a, uint32(v)))
	if -1 < ao {
		O = ao
		goto g
	}
	bE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	l = base.I32_wrap_i64(bE)
	if 83 <= l {
		goto y
	}
	n = 1
c:
	L = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if -1 < L {
		goto z
	}
	if x < w {
		c = A
		goto b
	}
	B = base.F64_floor(base.F64_div(base.F64_convert_i32_s(x-w), base.F64_convert_i32_u(n)))
	if base.F64_gt(B, float64(-2.147483649e+09)) == 0 {
		goto h
	}
	if base.F64_lt(B, float64(2.147483648e+09)) == 0 {
		goto h
	}
	N = base.I32_trunc_sat_f64_s(B)
A:
	if N < 0 {
		c = A
		goto b
	}
	O = N
g:
	c = base.F64_convert_i32_u(O)
b:
	if base.F64_gt(c, float64(-2.147483649e+09)) == 0 {
		goto i
	}
	if base.F64_lt(c, float64(2.147483648e+09)) == 0 {
		goto i
	}
	ar = base.I32_trunc_sat_f64_s(c)
B:
	o = ar
x:
	if al < o {
		p = z
		goto a
	}
	as = al - o
	if base.F64_lt(T, base.F64_convert_i32_s(as)) == 0 {
		h = as
		goto j
	}
	aL = float64(0)
	if base.F64_lt(T, aL) != 0 {
		goto C
	}
	d = T
D:
	if base.F64_gt(d, float64(-2.147483649e+09)) == 0 {
		goto k
	}
	if base.F64_lt(d, float64(2.147483648e+09)) == 0 {
		goto k
	}
	h = base.I32_trunc_sat_f64_s(d)
j:
	if h < 0 {
		p = z
		goto a
	}
	av = 2147483647
	if uint32(t) < uint32(av) {
		goto E
	}
	aw = av
F:
	ax = 2147483647
	if uint32(K) < uint32(ax) {
		goto G
	}
	ay = ax
H:
	P = h + ay + u + 4
	y = h
I:
	if o < 1 {
		aC = h
		goto J
	}
	Q = P
	R = aw + u + 4
	az = o
K:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if bj != bk {
		goto L
	}
	aA = 1
	aB = az + -1
	if aB != 0 {
		Q = Q + aA
		R = R + aA
		az = aB
		goto K
	}
	aC = y
J:
	p = base.F64_convert_i32_u(aC)
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*float64)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 64
	return
d:
	if e < 1 {
		goto l
	}
	af = 4
	I = V + af
	J = k + C + af
	ag = e
M:
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if uint32(ah) <= 255 {
		goto N
	}
	U = float64(0)
	S = 0
O:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = S
	*(*float64)(unsafe.Add(a, uint32(l2))) = U
	aK = U
	aI = S
	goto e
u:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(e+13)>>3))+uint32(_consts[80]))))
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(aa<<1)+uint32(_consts[21]))))
	F = aa * 12
	r = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22])))
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[23])))
	if uint32(a1) <= uint32(r) {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22]))) = r + ab
	a2 = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = 195
	*(*uint8)(unsafe.Add(a, uint32(a2+int32(uint32(r)>>4)))) = uint8(a3)
	k = r
	goto d
Q:
	k = Z
	goto d
R:
	aX = 0
	aY = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(f+16))) = aY
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	bx = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = int64(uint64(bx) >> 20)
	aZ = *(*int32)(unsafe.Add(a, _consts[83]))
	a0 = Fn9991(m, aZ, 33555012, f)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = f + 32
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22]))) = q + Y
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(aW+int32(uint32(q)>>4)))) = uint8(X)
	Z = q
	goto m
v:
	aS = 0
	bu = *(*int64)(unsafe.Add(a, _consts[84]))
	bv = *(*int64)(unsafe.Add(a, _consts[85]))
	aG = bu + bv
	bw = Fn10050(m)
	a = m.M
	if aG < bw {
		goto T
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn10051(m, aG)
	a = m.M
T:
	if !(uint32(i) < 8193) {
		aT = Fn10052(m, i, X)
		a = m.M
		Z = aT
		goto m
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(i+7)>>3))+uint32(_consts[80]))))
	aU = Fn10048(m, D)
	a = m.M
	if aU == 0 {
		goto R
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[21]))))
	E = D * 12
	q = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[22])))
	aV = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[23])))
	if uint32(aV) <= uint32(q) {
		i = Y
		goto f
	}
	goto S
P:
	ac = 195
	a4 = m.G0
	g = a4 - 32
	m.G0 = g
	j = ab
n:
	a5 = *(*int32)(unsafe.Add(a, _consts[79]))
	if a5 != 0 {
		goto U
	}
	Fn10023(m)
	a = m.M
	goto n
V:
	k = ae
	goto d
W:
	bb = 0
	bc = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bc
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	bB = *(*int64)(unsafe.Add(a, _consts[82]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(bB) >> 20)
	bd = *(*int32)(unsafe.Add(a, _consts[83]))
	be = Fn9991(m, bd, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = g + 32
	goto V
X:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22]))) = s + ad
	ba = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*uint8)(unsafe.Add(a, uint32(ba+int32(uint32(s)>>4)))) = uint8(ac)
	ae = s
	goto o
U:
	a6 = 0
	by = *(*int64)(unsafe.Add(a, _consts[84]))
	bz = *(*int64)(unsafe.Add(a, _consts[85]))
	aH = by + bz
	bA = Fn10050(m)
	a = m.M
	if aH < bA {
		goto Y
	}
	*(*int64)(unsafe.Add(a, _consts[84])) = 0
	Fn10051(m, aH)
	a = m.M
Y:
	if !(uint32(j) < 8193) {
		a7 = Fn10052(m, j, ac)
		a = m.M
		ae = a7
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(j+7)>>3))+uint32(_consts[80]))))
	a8 = Fn10048(m, G)
	a = m.M
	if a8 == 0 {
		goto W
	}
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[21]))))
	H = G * 12
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[22])))
	a9 = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[23])))
	if uint32(a9) <= uint32(s) {
		j = ad
		goto n
	}
	goto X
l:
	aj = 0
	if aj < e {
		goto Z
	}
	ak = aj
aa:
	*(*int32)(unsafe.Add(a, uint32(C+k))) = ak
	U = base.F64_convert_i32_u(k)
	S = 195
	goto O
N:
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ah)
	ai = ag + -1
	if ai != 0 {
		I = I + 2
		J = J + 1
		ag = ai
		goto M
	}
	goto l
Z:
	ak = e
	goto aa
y:
	if !(85 <= uint32(l)) {
		n = 2
		goto c
	}
	if !(87 <= uint32(l)) {
		n = 4
		goto c
	}
	if l == 90 {
		goto ab
	}
	ap = 8
ac:
	if l == 89 {
		goto ad
	}
	aq = ap
ae:
	n = aq
	goto c
ab:
	ap = 4
	goto ac
ad:
	aq = 2
	goto ae
h:
	bh = Fn10005(m, B)
	a = m.M
	N = bh
	goto A
z:
	if L*n+w <= x {
		O = L
		goto g
	}
	c = A
	goto b
i:
	bi = Fn10005(m, c)
	a = m.M
	ar = bi
	goto B
k:
	if base.F64_lt(d, float64(0)) != 0 {
		goto af
	}
	at = 2147483647
ag:
	if base.F64_ne(d, d) != 0 {
		goto ah
	}
	au = at
ai:
	h = au
	goto j
C:
	d = aL
	goto D
af:
	at = -2147483648
	goto ag
ah:
	au = 0
	goto ai
E:
	aw = t
	goto F
G:
	ay = K
	goto H
p:
	p = z
	goto a
L:
	aD = -1
	if 0 < y {
		P = P + aD
		y = y + aD
		goto I
	}
	goto p
	goto p
}
func Fn9362(m *base.Module) int32 {
	b := m.M
	var D, a, e, E, F, G, c, d, f, g, h, H, I, J, K, L int32
	var N, O, P, Q, i int32
	var j, k, l, n, o, R, p, q, r, s, S, T, t, u, v, w int64
	var U, V, x, y, z, A, W, X, B, C, Y, Z, aa, ab int64
	_ = N
	D = m.G0
	a = D - 432
	m.G0 = a
	e = *(*int32)(unsafe.Add(b, _consts[86]))
	if e != 0 {
		i = e
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(b, _consts[0]))
	G = int32(*(*uint8)(unsafe.Add(b, _consts[87])))
	c = Fn10049(m, G, 7)
	b = m.M
	d = F + c
	*(*int32)(unsafe.Add(b, uint32(d)+8)) = E
	*(*int64)(unsafe.Add(b, uint32(d))) = 281474977169408
	f = c + 16
	g = 2147483647
	if uint32(f) < uint32(g) {
		goto c
	}
	h = g
d:
	*(*int32)(unsafe.Add(b, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(b, _consts[86])) = c
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = base.F64_convert_i32_u(c)
	j = 4658604378607845376
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = j
	k = 4680875536384262144
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = k
	l = 7
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = l
	n = 195
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = n
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = o
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = o
	R = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = k
	Fn9338(m, a+368, a+224, a+208, a+192, 10)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	p = 4679385698128625664
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = p
	q = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = q
	r = 4680874986628448256
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = r
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = p
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = T
	Fn9338(m, a+368, a+176, a+160, a+144, 10)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	t = 4679021210024017920
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = t
	u = 195
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = u
	v = 4698060490809540608
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = v
	w = 6
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = w
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = v
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = w
	U = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = V
	Fn9338(m, a+368, a+128, a+112, a+96, 10)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	x = 4658639562979934208
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = x
	y = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = y
	z = 4680876086140076032
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = z
	A = 6
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = A
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = y
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = z
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = A
	W = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = X
	Fn9338(m, a+368, a+80, a+64, a+48, 10)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = 195
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = 4635329916471083008
	L = *(*int32)(unsafe.Add(b, _consts[88]))
	if L != 0 {
		goto e
	}
	N = Fn9361(m)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
e:
	B = 6
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = B
	C = 4680771082779623424
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = C
	Y = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+256))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+264))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ab
	*(*int64)(unsafe.Add(b, uint32(a))) = C
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = B
	Fn9338(m, a+368, a+32, a+16, a, 10)
	b = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(b, _consts[86]))
	i = Q
b:
	m.G0 = a + 432
	return i
c:
	h = f
	goto d
a:
	return 0
}
func Fn9672(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, g, y, z, A, B, C, D, h, E, F, e, f int32
	var G int32
	var i, H, I, J, K, j, L, N, k, l, O, P, Q, R, n, d int64
	var o, p, q, r, S, T, U, V, c, s, W, X, Y int64
	var t, u float64
	v = m.G0
	b = v - 2464
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(w-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = i
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g&-129 != 67 {
		goto f
	}
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
d:
	m.G0 = b + 2464
	return
a:
	return
f:
	if g == 5 {
		goto g
	}
	J = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = K
	Fn9670(m, b+2448, b+224)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	if 1 < uint64(j+-1) {
		goto h
	}
	t = *(*float64)(unsafe.Add(a, uint32(b)+2448))
	u = float64(0)
	if base.F64_gt(t, u)|base.F64_lt(t, u) == 1 {
		goto b
	}
e:
	h = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[14])))
	e = Fn10049(m, F, 72)
	a = m.M
	f = E + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = V
	Fn10109(m, e, h, b+144)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(e)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = s
	Y = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = Y
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = W
	Fn9185(m, l0, b+128, b+112, b+96, b+80)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto d
g:
	n = 6
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = n
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	o = 7
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = o
	p = 4697651300685316096
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = p
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	r = 4680777130093576192
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	Fn9125(m, b+368, b+64, b+48, b+32, b+16)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b))) = T
	Fn10015(m, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	k = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = k
	l = 4658498825491578880
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = l
	O = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = k
	Fn9671(m, b+384, b+192, b+176)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	Fn9672(m, l0, b+160)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto d
h:
	if j == 0 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+2456))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+2448))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = N
	z = Fn10003(m, b+208)
	a = m.M
	if z == 0 {
		goto e
	}
	goto b
	goto b
}
func Fn9688(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, b, B, C, D, E, F, G, h, i, H, I, j, J, K, g int32
	var L, N, O, P, k, Q int32
	var l, R, S, c, n, T, U, V, W, o, p, X, q, r, Y, s int64
	var t, Z, aa, ab int64
	var ac, e, f, u, v, w, x, y, d, z float64
	_ = N
	A = m.G0
	b = A - 2240
	m.G0 = b
	if 33030144 <= uint32(b+160) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	if uint32(B-(b+160)) < 131073 {
		goto c
	}
	Fn8678(m, b+160)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
c:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(l0))) = l
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D != 72 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	ac = *(*float64)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(E+base.I32_trunc_sat_f64_u(ac))))
	f = base.F64_convert_i32_u(F)
h:
	if base.F64_ge(f, float64(2)) == 0 {
		goto d
	}
	h = base.F64_le(f, float64(3))
	if h == 0 {
		goto d
	}
	if h != 0 {
		goto i
	}
	u = float64(0)
j:
	d = u
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*float64)(unsafe.Add(a, uint32(l0))) = d
	z = float64(0)
	if base.F64_gt(d, z)|base.F64_lt(d, z) != 1 {
		goto k
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ab
	Fn9686(m, l0, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
k:
	m.G0 = b + 2240
	return
a:
	return
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	y = base.F64_convert_i32_u(k)
	*(*float64)(unsafe.Add(a, uint32(l0))) = y
	d = y
	goto b
f:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = c
	q = 4617315517961601024
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	r = 1
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = q
	Y = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Y
	g = Fn10149(m, b+64, b+48)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	N = base.B2i32(uint32(g) < 2)
	if uint32(g) < 2 {
		goto l
	}
	if uint32(g) < 2 {
		goto m
	}
	x = float64(0)
n:
	d = x
	goto b
o:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	o = 4613937818241073152
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = o
	p = 1
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = o
	X = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = X
	j = Fn10149(m, b+96, b+80)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = base.B2i32(j < 1)
	if K == 0 {
		goto f
	}
	if j < 1 {
		goto p
	}
	w = float64(0)
q:
	d = w
	goto b
r:
	k = base.F64_le(f, float64(8))
	goto e
s:
	T = *(*int64)(unsafe.Add(a, uint32(b)+2216))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+2224))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = W
	H = Fn10149(m, b+128, b+112)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	if uint32(H) < 2 {
		goto o
	}
	goto f
g:
	R = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = S
	Fn9872(m, b+2224, b+144)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	e = *(*float64)(unsafe.Add(a, uint32(b)+2224))
	c = *(*int64)(unsafe.Add(a, uint32(b)+2232))
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = 4611686018427387904
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = n
	if c != n {
		goto s
	}
	f = e
	goto h
d:
	i = base.F64_ge(f, float64(5))
	if i != 0 {
		goto r
	}
	if i != 0 {
		goto t
	}
	v = float64(0)
u:
	d = v
	goto b
i:
	u = float64(1)
	goto j
t:
	v = float64(1)
	goto u
p:
	w = float64(1)
	goto q
l:
	*(*float64)(unsafe.Add(a, uint32(b)+2208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+2216)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
	s = 4620693217682128896
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = 1
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = s
	Z = *(*int64)(unsafe.Add(a, uint32(b)+2208))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Z
	O = Fn10149(m, b+32, b+16)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	k = base.B2i32(O < 1)
	goto e
m:
	x = float64(1)
	goto n
}
func Fn9719(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var k, a, l, n, o, p, q, r, s, t, u, v, w, x, d, c int32
	var y, z, e, A, B int32
	var f, C, D, E, F, G, H, I, J, K, L, N, O, P, Q, R int64
	var S, T, U, V, W, X, Y, g, h, Z, aa, ab, ac, ad, ae, i int64
	var af, ag, ah int64
	var ai, aj, j float64
	k = m.G0
	a = k - 2480
	m.G0 = a
	if 33030144 <= uint32(a+432) {
		goto b
	}
	l = *(*int32)(unsafe.Add(b, _consts[3]))
	if uint32(l-(a+432)) < 131073 {
		goto b
	}
	Fn8678(m, a+432)
	b = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
b:
	f = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = f
	*(*int64)(unsafe.Add(b, uint32(l0))) = f
	C = *(*int64)(unsafe.Add(b, uint32(l1)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = C
	D = *(*int64)(unsafe.Add(b, uint32(l1)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = D
	E = *(*int64)(unsafe.Add(b, _consts[89]))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = E
	F = *(*int64)(unsafe.Add(b, _consts[90]))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = F
	Fn9677(m, a+400, a+240, a+224)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = G
	H = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = H
	Fn10157(m, a+384, a+208, 1140968, 6345600)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = J
	Fn9691(m, a+416, a+192)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = L
	Fn10157(m, a+400, a+176, 1110280, 6345672)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	N = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = Q
	Fn10157(m, a+368, a+160, 1110384, 6345744)
	b = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = S
	Fn10157(m, a+352, a+144, 1110304, 6345816)
	b = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = Y
	Fn9694(m, a+336, a+128, a+112, a+96)
	b = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	g = 1
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = g
	h = 4607182418800017408
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	Z = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = aa
	Fn9878(m, a+320, a+80, a+64)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(b, _consts[91]))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ab
	ac = *(*int64)(unsafe.Add(b, _consts[92]))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ae
	Fn9878(m, a+288, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(b, uint32(a)+296))
	ai = *(*float64)(unsafe.Add(b, uint32(a)+288))
	Fn9120(m, l0, 2)
	b = m.M
	d = *(*int32)(unsafe.Add(b, _consts[0]))
	aj = *(*float64)(unsafe.Add(b, uint32(l0)))
	c = d + base.I32_trunc_sat_f64_u(aj)
	y = 195
	*(*uint8)(unsafe.Add(b, uint32(c)+16)) = uint8(y)
	if x|base.I32_trunc_sat_f64_u(ai) != 0 {
		goto c
	}
	j = float64(1.142504e+06)
d:
	*(*float64)(unsafe.Add(b, uint32(c)+24)) = j
	z = 1
	*(*uint16)(unsafe.Add(b, uint32(c))) = uint16(z)
	e = *(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[93])))
	if e != 0 {
		goto e
	}
	A = Fn10115(m, 1142528)
	b = m.M
	i = 72
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = i
	*(*float64)(unsafe.Add(b, uint32(a)+272)) = base.F64_convert_i32_u(A)
	af = *(*int64)(unsafe.Add(b, uint32(l0)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(l0)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+272))
	*(*int64)(unsafe.Add(b, uint32(a))) = ah
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = i
	Fn9394(m, a+256, a+16, 6330768, a)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
f:
	m.G0 = a + 2480
	return
a:
	return
c:
	j = float64(1.142496e+06)
	goto d
e:
	*(*uint16)(unsafe.Add(b, uint32(c)+6)) = uint16(e)
	goto f
}
func Fn9895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var A, b, k, d, l, B, C, D, n, g, o, p, q, E, F, G int32
	var h, H, I, J int32
	var r, s, t, u, v, K, i, w, x, y, z, L, j, c, N, O int64
	var P, Q, R, S, T, U, V, W, X, Y, Z int64
	var aa, e, f, ab, ac float64
	_ = I
	A = m.G0
	b = A - 192
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	k = base.I32_wrap_i64(r)
	if k == 6 {
		goto h
	}
	if k != 33 {
		goto i
	}
	d = b - (l4<<3+39)&-16
	m.G0 = d
	aa = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(d))) = r<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(aa)) | -2251799813685248
	e = *(*float64)(unsafe.Add(a, uint32(l2)))
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	t = s + -1
	if 3 < uint64(t) {
		goto b
	}
	switch base.I32_wrap_i64(t) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto j
	}
	u = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(u) {
		goto k
	}
	v = u
l:
	i = v
e:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i
	f = *(*float64)(unsafe.Add(a, uint32(l3)))
	w = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	x = w + -1
	if 3 < uint64(x) {
		goto c
	}
	switch base.I32_wrap_i64(x) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto m
	}
	y = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(y) {
		goto n
	}
	z = y
o:
	j = z
f:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j
	if l4 < 1 {
		goto g
	}
	l = l4 << 3
	if l == 0 {
		goto g
	}
	base.MemoryCopy(m, d+24, l5, l)
g:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	Fn9926(m, l0, 659, b+128, 0, b+112, b+96, l4+3, d)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	m.G0 = b + 192
	return
p:
	Fn10017(m, 42, 0)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
q:
	G = m.G0
	h = G - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 33554442
	*(*int32)(unsafe.Add(a, uint32(h))) = 33554836
	H = *(*int32)(unsafe.Add(a, _consts[83]))
	I = Fn9991(m, H, 33554854, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	ab = *(*float64)(unsafe.Add(a, uint32(l1)))
	n = D + base.I32_trunc_sat_f64_u(ab)
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 10033 <= uint32(g) {
		goto q
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
	q = p & 7
	N = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	ac = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.B2i32(N != 0)|base.B2i32(base.I32_trunc_sat_f64_u(ac) != 0) != 1 {
		goto r
	}
	if q != 0 {
		goto p
	}
r:
	if q == 0 {
		goto s
	}
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	Fn9927(m, l0, p&39, g, b+32, o, b+16, b, l4, l5)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto d
i:
	Fn10017(m, 42, 0)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = s<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto e
j:
	if base.F64_ge(e, float64(0)) == 0 {
		goto t
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
t:
	K = Fn9997(m, e)
	a = m.M
	i = K
	goto e
k:
	v = 9221120237041090560
	goto l
c:
	j = w<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto f
m:
	if base.F64_ge(f, float64(0)) == 0 {
		goto u
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
u:
	L = Fn9997(m, f)
	a = m.M
	j = L
	goto f
n:
	z = 9221120237041090560
	goto o
a:
	return
s:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Z
	Fn9926(m, l0, g, b+80, o, b+64, b+48, l4, l5)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto d
	goto d
}
func Fn9955(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	b = 24
	if 5738 < l0 {
		goto p
	}
	if 5502 < l0 {
		goto q
	}
	if 5284 < l0 {
		goto r
	}
	if 5227 < l0 {
		goto s
	}
	if uint32(l0+-5190) < 5 {
		goto b
	}
	if l0 == 3651 {
		a = b
		goto d
	}
	if l0 != 4498 {
		goto a
	}
i:
	return 104
f:
	return 56
c:
	return 16
b:
	return 8
d:
	return a
a:
	a = 0
	goto d
t:
	if l0 == 5471 {
		goto b
	}
	goto a
u:
	return 176
v:
	return 248
w:
	return 224
x:
	if l0 != 8934 {
		goto a
	}
	return 144
y:
	return 200
j:
	return 88
z:
	return 64
A:
	return 192
e:
	return 40
B:
	if l0 != 8488 {
		goto a
	}
	goto e
k:
	return 160
g:
	return 120
C:
	return 216
D:
	return 440
l:
	return 152
m:
	return 112
E:
	return 48
F:
	if 8933 < l0 {
		goto G
	}
	if uint32(l0+-8490) < 2 {
		goto e
	}
	switch l0 + -8507 {
	case 0, 2:
		goto f
	case 1:
		goto a
	default:
		goto B
	}
h:
	return 128
H:
	if 8487 < l0 {
		goto F
	}
	if 8483 < l0 {
		goto I
	}
	c = l0 + -8017
	if 14 < uint32(c) {
		goto a
	}
	if int32(1)<<(uint(c)%32)&20805 == 0 {
		goto a
	}
	goto b
J:
	if 7146 < l0 {
		goto K
	}
	if 7136 < l0 {
		goto L
	}
	if l0 == 6035 {
		a = b
		goto d
	}
	if l0 == 7122 {
		goto c
	}
	if l0 != 7129 {
		goto a
	}
	goto c
M:
	switch l0 + -5883 {
	case 0:
		goto j
	case 1:
		goto y
	case 2, 3, 4:
		goto a
	case 5:
		goto e
	default:
	}
	if l0 == 5899 {
		goto f
	}
	if l0 != 5906 {
		goto a
	}
	goto f
n:
	return 72
p:
	if 8016 < l0 {
		goto H
	}
	if 6034 < l0 {
		goto J
	}
	if 5882 < l0 {
		goto M
	}
	if 5822 < l0 {
		goto N
	}
	if l0 == 5739 {
		goto j
	}
	if l0 == 5750 {
		goto c
	}
	goto a
q:
	if 5703 < l0 {
		goto O
	}
	if 5617 < l0 {
		goto P
	}
	if 5593 < l0 {
		goto Q
	}
	if l0 == 5503 {
		goto n
	}
	if l0 == 5585 {
		goto f
	}
	goto a
r:
	if 5470 < l0 {
		goto R
	}
	switch l0 + -5285 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 7:
		goto a
	case 6:
		goto h
	case 8:
		goto m
	case 9:
		goto i
	default:
	}
	if l0 == 5306 {
		goto m
	}
	if l0 == 5342 {
		goto c
	}
	goto a
s:
	if 5255 < l0 {
		goto S
	}
	if l0 == 5228 {
		goto E
	}
	if l0 == 5248 {
		goto c
	}
	goto a
S:
	if l0 == 5256 {
		goto b
	}
	if l0 == 5265 {
		goto b
	}
	if l0 != 5279 {
		goto a
	}
	return 80
R:
	switch l0 + -5484 {
	case 0, 4:
		a = b
		goto d
	case 1, 2, 3, 5, 6, 7, 11:
		goto a
	case 8, 9, 10:
		goto c
	case 12:
		goto l
	default:
		goto t
	}
O:
	switch l0 + -5717 {
	case 0:
		goto A
	case 1, 3, 4, 5, 7, 8, 9, 11, 14, 15:
		goto a
	case 2:
		goto k
	case 6:
		goto g
	case 10:
		a = b
		goto d
	case 12:
		goto l
	case 13:
		goto h
	case 16:
		goto z
	default:
	}
	switch l0 + -5704 {
	case 0:
		goto k
	default:
		goto a
	case 4:
		goto e
	}
o:
	return 32
P:
	switch l0 + -5656 {
	case 0:
		goto C
	case 1, 2, 4, 5:
		goto a
	case 3:
		goto g
	case 6:
		goto i
	default:
	}
	if l0 == 5618 {
		goto D
	}
	if l0 != 5638 {
		goto a
	}
	goto o
Q:
	switch l0 + -5594 {
	case 0:
		goto o
	case 1:
		goto c
	default:
	}
	if l0 != 5602 {
		goto a
	}
	a = b
	goto d
N:
	if l0 == 5823 {
		goto g
	}
	if l0 != 5834 {
		goto a
	}
	goto n
K:
	switch l0 + -7147 {
	case 0, 3:
		goto b
	case 1, 2:
		goto a
	default:
	}
	if l0 == 7295 {
		goto b
	}
	if l0 != 7540 {
		goto a
	}
	a = b
	goto d
L:
	switch l0 + -7137 {
	case 0, 3:
		goto b
	default:
		goto a
	}
I:
	if uint32(l0+-8485) < 2 {
		goto c
	}
	if l0 == 8484 {
		goto e
	}
	if l0 != 8487 {
		goto a
	}
	goto h
G:
	if 9584 < l0 {
		goto T
	}
	switch l0 + -9460 {
	case 0:
		goto w
	case 1, 2, 3:
		goto a
	case 4:
		goto v
	default:
		goto x
	}
T:
	if l0 == 9585 {
		goto u
	}
	if l0 == 9745 {
		goto e
	}
	goto a
	goto a
}
func Fn9962(m *base.Module, l0 int32) {
	a := m.M
	var o, Y, b, x, y, z, p, q, A, r, Z, s, B, C, D, aa int32
	var k, ab, ac, E, t, u, l, F, ad, ae, G, af, H, I, c, J int32
	var g, e, ag, ah, ai, aj, K, h, ak, d, al, am, n, an, ao, L int32
	var f, ap, N, aq, O, P, ar, Q, R, as, at, au, av, S, aw, T int32
	var ax, ay, U, V, v, W, X, az, w, aA, aB, aC, aD int32
	var i, j, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR int64
	var aS, aT, aU, aV, aW, aX, aY, aZ, a0, a1, a2 int64
	var a3 float64
	_, _, _ = aa, ac, ad
	o = 0
	Y = m.G0
	b = Y - 208
	m.G0 = b
	x = -1
	y = o
	z = o
	p = o
	q = o
i:
	if x == 1 {
		c = y
		J = z
		g = p
		e = q
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	r = A + l0
	Z = *(*int32)(unsafe.Add(a, uint32(r)))
	s = A + Z
	i = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if 18444492273895866367 < uint64(i) {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = i
d:
	j = *(*int64)(unsafe.Add(a, uint32(r)+16))
	if 18444492273895866367 < uint64(j) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
e:
	D = *(*int32)(unsafe.Add(a, uint32(r)+28))
	aa = 0
	k = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, _consts[72])) = k + 1
	ab = *(*int32)(unsafe.Add(a, _consts[73]))
	if k < ab {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
	ac = 0
	E = *(*int32)(unsafe.Add(a, _consts[72]))
	t = *(*int32)(unsafe.Add(a, _consts[73]))
	if E <= t {
		F = t
		goto l
	}
	u = t
m:
	if u != 0 {
		goto n
	}
	l = 8
o:
	if l < E {
		u = l
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[73])) = l
	F = l
l:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[74]))
	G = Fn8674(m, ae, F*164)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[74])) = G
	if G != 0 {
		goto f
	}
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = b + 208
	return
a:
	goto p
g:
	ay = int32(m.ExcTag)
	a2 = int64(m.ExcVals[0])
	m.ExcPending = 0
	if ay == 0 {
		goto q
	}
	m.ExcPending = 1
r:
	return
c:
	if J != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aE = *(*int64)(unsafe.Add(a, uint32(b)+168))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aF
	ag = Fn10169(m, c, b+72, g)
	a = m.M
	ah = m.ExcPending
	if ah != 0 {
		goto g
	}
	ai = 0
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	if ag == ai {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aJ
	Fn9167(m, b+144, b+56, b+40)
	a = m.M
	aj = m.ExcPending
	if aj != 0 {
		goto g
	}
	goto a
j:
	if i&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
		B = b + 176
		*(*int64)(unsafe.Add(a, uint32(B)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(B))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(i)), float64(2.251799813685248e+15))
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = int64(uint64(i)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = base.F64_convert_i32_u(base.I32_wrap_i64(i))
	goto d
k:
	if j&4398046511104 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+200)) = p
		*(*int32)(unsafe.Add(a, uint32(b)+196)) = q
		*(*int32)(unsafe.Add(a, uint32(b)+204)) = s
		C = b + 160
		*(*int64)(unsafe.Add(a, uint32(C)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(C))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(j)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = int64(uint64(j)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+160)) = base.F64_convert_i32_u(base.I32_wrap_i64(j))
	goto e
f:
	af = *(*int32)(unsafe.Add(a, _consts[74]))
	H = af + k*164
	I = b + 124
	if I == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	c = s
	J = 0
	g = D
	e = k
	goto c
n:
	l = u << 1
	goto o
u:
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[72])) = e
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	Fn10167(m, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aY = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aZ
	a0 = *(*int64)(unsafe.Add(a, _consts[95]))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = a0
	a1 = *(*int64)(unsafe.Add(a, _consts[96]))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = a1
	Fn9168(m, b+128, b+104, b+88)
	a = m.M
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+196)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c
	aK = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aK
	aL = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aL
	aM = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aM
	aN = *(*int64)(unsafe.Add(a, uint32(b)+184))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aN
	K = b + 24
	h = b + 8
	ak = m.G0
	d = ak - 48
	m.G0 = d
	aO = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if aO != 32 {
		goto v
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[0]))
	a3 = *(*float64)(unsafe.Add(a, uint32(K)))
	n = base.I32_trunc_sat_f64_u(a3)
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(am+n)+34)) = uint8(an)
	ao = *(*int32)(unsafe.Add(a, _consts[0]))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(ao+n)+32)))
	if L == al {
		goto w
	}
	aP = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aQ
	f = Fn10160(m, c, d+32, base.B2i32(L == 2))
	a = m.M
	ap = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	aR = *(*int64)(unsafe.Add(a, uint32(N+n)))
	*(*int64)(unsafe.Add(a, uint32(f+N)+16)) = aR
	if f == ap {
		goto b
	}
	aq = 0
	O = *(*int32)(unsafe.Add(a, _consts[79]))
	if O == aq {
		goto b
	}
	P = int32(uint32(f) >> 4)
	if uint32(f) < uint32(O) {
		goto x
	}
	ar = *(*int32)(unsafe.Add(a, _consts[97]))
	Q = int32(uint32(f) >> 5)
	R = ar + Q&134217472 + Q&224
	aS = *(*int64)(unsafe.Add(a, uint32(R)))
	aT = *(*int64)(unsafe.Add(a, uint32(R)+16))
	if aS&(int64(1)<<(uint(base.I64_extend_i32_u(P))%64))&(aT^-1) == 0 {
		goto y
	}
x:
	as = *(*int32)(unsafe.Add(a, _consts[98]))
	at = 1
	*(*uint8)(unsafe.Add(a, uint32(as+int32(uint32(f)>>9)))) = uint8(at)
y:
	au = *(*int32)(unsafe.Add(a, _consts[24]))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+P))))
	switch av + -246 {
	case 0, 2:
		goto b
	default:
	}
	Fn10053(m, f, 248)
	a = m.M
b:
	Fn10000(m, f)
	a = m.M
z:
	m.G0 = d + 48
	goto a
v:
	Fn10020(m, 33554658)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aU = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aU
	aV = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aV
	S = 0
	aw = Fn10160(m, c, d+16, S)
	a = m.M
	Fn10161(m, n, aw, S)
	a = m.M
	aW = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d))) = aX
	T = 1
	ax = Fn10160(m, c, d, T)
	a = m.M
	Fn10161(m, n, ax, T)
	a = m.M
	goto z
q:
	U = int32(a2)
	m.G0 = b
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	v = *(*int32)(unsafe.Add(a, uint32(U)))
	W = b + 124
	X = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if X == 0 {
		goto h
	}
	if W == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == W {
		goto A
	}
	w = 0
B:
	if w != 0 {
		aA = *(*int32)(unsafe.Add(a, uint32(b)+204))
		aB = *(*int32)(unsafe.Add(a, uint32(b)+200))
		aC = *(*int32)(unsafe.Add(a, uint32(b)+196))
		x = w
		y = aA
		z = V
		p = aB
		q = aC
		goto i
	}
	Fn66(m, v, V)
	a = m.M
	aD = m.ExcPending
	if aD != 0 {
		goto r
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	base.Wasm_trap_unreachable()
	for {
	}
A:
	w = X
	goto B
}
