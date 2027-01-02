package p286

import (
	base "github.com/rin2yh/goreact/compiler/internal/engine/base"
	_ "github.com/rin2yh/goreact/compiler/internal/engine/p285"
	"math"
	"unsafe"
)

func Fn22(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681809571512057856
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[1])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 195808)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2181840, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102928, 2832360)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 128816, 2832432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674225872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681653990616727552
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[3])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 181400)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2167512, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 100664, 2775624)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2775696)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn163(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681788680791130112
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 192728)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2178888, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102624, 2821056)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 133880, 2821128)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674220808
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682284560535257088
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 193424)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2179536, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 109840, 2823360)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127912, 2823432)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var y, a, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O int32
	var c, f, g, P, Q, R, S, T, U, V, W, h, X, Y, i, Z int64
	var aa, j, k, l, n, ab, ac, o, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, p, q, d, e, r, s, an, ao, ap, aq, t int64
	var u, v, ar, w, x float64
	y = m.G0
	a = y - 2512
	m.G0 = a
	if 33030144 <= uint32(a+464) {
		goto d
	}
	z = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(z-(a+464)) < 131073 {
		goto d
	}
	Fn8678(m, a+464)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	f = 4683475331628138496
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = c
	g = 195
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = g
	P = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = P
	Q = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Q
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = f
	Fn9900(m, a+448, a+288, a+272)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	R = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = S
	Fn10157(m, a+432, a+256, 217832, 3704496)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	T = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = W
	Fn9881(m, a+336, a+240, a+224)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(b, uint32(a)+344))
	if 1 < uint64(h+-1) {
		goto h
	}
	u = *(*float64)(unsafe.Add(b, uint32(a)+336))
	v = float64(0)
	if base.F64_gt(u, v)|base.F64_lt(u, v) == 1 {
		goto e
	}
c:
	t = 0
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = t
	*(*int64)(unsafe.Add(b, uint32(l0))) = t
	m.G0 = a + 2512
	return
a:
	return
f:
	Fn10017(m, 42, 96968)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	if i == 0 {
		goto f
	}
	if i != 7 {
		goto i
	}
	ar = *(*float64)(unsafe.Add(b, uint32(l2)))
	if base.I32_trunc_sat_f64_u(ar) == 0 {
		goto f
	}
i:
	Z = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = aa
	Fn10157(m, a+400, a+192, 268120, 3704568)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = j
	k = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = j
	Fn10157(m, a+320, a+176, 433000, 3704640)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = l
	n = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = l
	ab = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = ac
	Fn9881(m, a+384, a+160, a+144)
	b = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(b, uint32(a)+392))
	if 1 < uint64(o+-1) {
		goto j
	}
	w = *(*float64)(unsafe.Add(b, uint32(a)+384))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
g:
	p = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = p
	q = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = q
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = p
	Fn10157(m, a+320, a+64, 433048, 3704784)
	b = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	d = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = d
	e = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = e
	r = 4683242235163049984
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = r
	s = 195
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	an = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ap
	aq = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(a))) = aq
	Fn9876(m, a+320, a+48, a+32, a+16, a)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto c
h:
	if h == 0 {
		goto c
	}
	X = *(*int64)(unsafe.Add(b, uint32(a)+344))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+336))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	E = Fn10003(m, a+208)
	b = m.M
	if E == 0 {
		goto c
	}
	goto e
b:
	af = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	Fn10157(m, a+368, a+112, 433024, 3704712)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+368))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+376))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ak
	Fn9881(m, a+320, a+96, a+80)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(b, uint32(a)+328))
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+320))
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = am
	goto g
j:
	if o == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	I = Fn10003(m, a+128)
	b = m.M
	if I != 0 {
		goto g
	}
	goto b
	goto b
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var o, a, p, q, r, s, t, u, v, w, x, y, z, A, B, C int32
	var D, E, F int32
	var c, G, H, I, J, K, L, d, g, N, O, P, Q, R, S, T int64
	var U, V, W, X, Y, Z, aa, ab, ac, h, e, ad, ae, af, ag, ah int64
	var ai, aj, ak, i, j, f, k, al, am, l, n, an, ao int64
	o = m.G0
	a = o - 2640
	m.G0 = a
	if 33030144 <= uint32(a+592) {
		goto b
	}
	p = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(p-(a+592)) < 131073 {
		goto b
	}
	Fn8678(m, a+592)
	b = m.M
	q = m.ExcPending
	if q != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+496)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+488)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+480)) = c
	G = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = G
	H = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = H
	Fn10157(m, a+576, a+272, 139696, 4657992)
	b = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = I
	J = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = J
	s = Fn10129(m, a+256, 106168, 14)
	b = m.M
	if s != 0 {
		goto d
	}
	K = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = L
	t = Fn10129(m, a+96, 596568, 6)
	b = m.M
	if t == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, _consts[6]))
	v = Fn10113(m, u+7329, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(v)
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = d
	g = 6
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	N = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = N
	O = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = O
	P = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = P
	Fn1986(m, l0, a+80, l1, a+64, a+48, a+32)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
f:
	m.G0 = a + 2640
	return
a:
	return
e:
	l = 195
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = l
	n = 4693598878782455808
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = n
	an = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = ao
	*(*int64)(unsafe.Add(b, uint32(a))) = n
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = l
	Fn504(m, a, a+16, a)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = R
	Fn10157(m, a+560, a+240, 130592, 4658064)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = T
	Fn6147(m, a+544, l1, a+224)
	b = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(b, uint32(a)+552))
	if U&4294967167 != 67 {
		goto g
	}
	V = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = V
	W = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = W
h:
	Z = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = Z
	aa = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+528)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = ac
	Fn10157(m, a+512, a+192, 594416, 4658136)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(b, _consts[6]))
	C = Fn10113(m, B+7329, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = base.F64_convert_i32_u(C)
	h = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = h
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = e
	ad = *(*int64)(unsafe.Add(b, uint32(a)+520))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+512))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = af
	Fn1986(m, a+480, a+176, l1, a+160, a+144, a+128)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if ag&4294967167 != 67 {
		goto i
	}
	ah = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = ah
	ai = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = ai
c:
	i = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i
	j = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = j
	f = 195
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = f
	k = 0
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = k
	al = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+536))
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = f
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = 4691705451039948800
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = j
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = k
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = f
	Fn10143(m, l0, 5, a+336)
	b = m.M
	goto f
g:
	X = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = Y
	Fn9072(m, a+464, a+208)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	goto h
i:
	aj = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = aj
	ak = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ak
	Fn9072(m, a+416, a+112)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682310948814323712
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[7])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 194088)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2180112, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 110224, 2825520)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127912, 2825592)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681594616988827648
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 181096)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2167152, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 99800, 2774256)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127912, 2774328)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn606(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682296105407348736
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 193896)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2179968, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 110008, 2824800)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 172112, 2824872)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674182576
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn610(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var l, a, n, o, p, g, q, r, h, s, t, u, v, w, x, y int32
	var z, A, B, C, D, E int32
	var c, F, G, f, H, I, J, K, L, N, O, P, d, Q, R, S int64
	var T, U, V, W, X, i, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, ap, e, aq, ar, as, at, au, av int64
	var aw, j, k float64
	l = m.G0
	a = l - 2544
	m.G0 = a
	if 33030144 <= uint32(a+496) {
		goto d
	}
	n = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(n-(a+496)) < 131073 {
		goto d
	}
	Fn8678(m, a+496)
	b = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(b, uint32(l0))) = c
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+416)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+392)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+384)) = c
	F = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = F
	G = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = G
	Fn10157(m, a+480, a+320, 135176, 3189768)
	b = m.M
	p = m.ExcPending
	if p != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(b, uint32(a)+488))
	if f == 0 {
		goto e
	}
	aw = *(*float64)(unsafe.Add(b, uint32(a)+480))
	g = base.I32_trunc_sat_f64_u(aw)
	if f != 7 {
		goto h
	}
	if g == 0 {
		goto e
	}
h:
	q = *(*int32)(unsafe.Add(b, _consts[6]))
	r = Fn10113(m, q+1802, l1)
	b = m.M
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = 6
	*(*float64)(unsafe.Add(b, uint32(a)+464)) = base.F64_convert_i32_u(r)
	h = base.I32_wrap_i64(f)
	if h == 81 {
		goto i
	}
	if h != 72 {
		goto j
	}
	s = 0
	t = *(*int32)(unsafe.Add(b, _consts[0]))
	u = *(*int32)(unsafe.Add(b, uint32(t+g)+12))
	if u == s {
		goto k
	}
	H = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = H
	I = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = I
	Fn10157(m, a+432, a+160, 269488, 3189912)
	b = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	J = *(*int64)(unsafe.Add(b, uint32(a)+440))
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = J
	K = *(*int64)(unsafe.Add(b, uint32(a)+432))
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = K
	L = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = L
	N = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = N
	O = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = O
	P = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = P
	Fn9870(m, a+448, a+144, a+128, a+112)
	b = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
l:
	U = *(*int64)(unsafe.Add(b, uint32(a)+456))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = U
	V = *(*int64)(unsafe.Add(b, uint32(a)+448))
	*(*int64)(unsafe.Add(b, uint32(l0))) = V
f:
	m.G0 = a + 2544
	return
a:
	return
g:
	au = *(*int64)(unsafe.Add(b, uint32(a)+424))
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(b, uint32(a)+416))
	*(*int64)(unsafe.Add(b, uint32(l0))) = av
	goto f
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = e
	aq = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = aq
	ar = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = ar
	as = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = as
	at = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = at
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = e
	Fn9051(m, a+416, a+208, a+192, a+176)
	b = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	b = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ai = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = aj
	Fn10157(m, a+400, a+48, 269488, 6202392)
	b = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(b, uint32(a)+408))
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(a)+400))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	am = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = am
	an = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = an
	ao = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a))) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ap
	Fn9870(m, l0, a+32, a+16, a)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	goto f
i:
	W = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = W
	X = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = X
	Fn8778(m, a+352, a+304)
	b = m.M
	i = *(*int64)(unsafe.Add(b, uint32(a)+360))
	if 1 < uint64(i+-1) {
		goto m
	}
	j = *(*float64)(unsafe.Add(b, uint32(a)+352))
	k = float64(0)
	if base.F64_gt(j, k)|base.F64_lt(j, k) == 1 {
		goto c
	}
	goto b
k:
	d = 0
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = d
	Q = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = Q
	R = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = R
	S = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = S
	T = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = T
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = d
	Fn9187(m, a+448, a+96, a+80, a+64)
	b = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	goto l
c:
	aa = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = aa
	ab = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = ab
	Fn10157(m, a+384, a+272, 269488, 6202320)
	b = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = ac
	ad = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = ae
	af = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = af
	ag = *(*int64)(unsafe.Add(b, uint32(a)+464))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+472))
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = ah
	Fn9870(m, a+416, a+256, a+240, a+224)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	goto g
m:
	if i == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(b, uint32(a)+360))
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Y
	Z = *(*int64)(unsafe.Add(b, uint32(a)+352))
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = Z
	y = Fn10003(m, a+288)
	b = m.M
	if y == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn700(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681829362721357824
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 187360)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2173776, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 103216, 2800032)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 141216, 2800104)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674213472
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, d, L, N, O, P int32
	var c, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, e int64
	var f, ae, af, g, h, ag, ah, i, j, ai, aj, k, l, n, ak, o int64
	var p, q, r, al, am, an, ao, ap, aq, ar, as, at, au, s int64
	var av float64
	t = m.G0
	b = t - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+464)) < 131073 {
		goto c
	}
	Fn8678(m, b+464)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	Q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = R
	Fn10157(m, b+448, b+336, 97528, 3192288)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = T
	x = Fn10129(m, b+320, 100008, 17)
	a = m.M
	if x == 0 {
		goto d
	}
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = V
	Fn10157(m, b+432, b+304, 148536, 3192360)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	W = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = X
	z = Fn10129(m, b+288, 97528, 4)
	a = m.M
	if z != 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = Z
	Fn10157(m, b+416, b+272, 148536, 3192432)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ab
	B = Fn10129(m, b+256, 123920, 6)
	a = m.M
	if B != 0 {
		goto b
	}
d:
	ac = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn10157(m, b+384, b+240, 97528, 3192504)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	e = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = e
	f = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = e
	D = Fn10129(m, b+224, 99912, 22)
	a = m.M
	if D == 0 {
		goto e
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn10157(m, b+384, b+208, 146680, 3192576)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = g
	F = Fn10129(m, b+192, 97528, 4)
	a = m.M
	if F != 0 {
		goto b
	}
e:
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn10157(m, b+384, b+176, 97528, 3192648)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = i
	H = Fn10129(m, b+160, 99776, 20)
	a = m.M
	if H == 0 {
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn10157(m, b+384, b+144, 146680, 3192720)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = k
	J = Fn10129(m, b+128, 97528, 4)
	a = m.M
	if J != 0 {
		goto b
	}
f:
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(l1)
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	d = K + l1
	n = int64(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	av = *(*float64)(unsafe.Add(a, uint32(d)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+432)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = n
	ak = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ak
	Fn10157(m, b+384, b+112, 376, 3192792)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = o
	Fn8763(m, b+368, b+96)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	q = 195
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = q
	r = 4688554113275789312
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = q
	al = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ao
	Fn9218(m, b+400, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	Fn9870(m, b+384, b+32, b+16, b)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
b:
	s = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	m.G0 = b + 2512
	return
a:
	return
}
func Fn995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682270266884096000
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 193024)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2179176, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 109632, 2821776)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127912, 2821848)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674226776
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, H, d, e, I, J, o, K, L, N, f, g, p int32
	var O, k, h, P, Q, q, R, S, l, n, r, s, T, U int32
	var c, t, V, W, X, Y, u, Z, aa, ab, ac, ad, v, ae, af, ag int64
	var ah, w, ai, aj, ak, al, x, y, i, z, am, an, j, ao, ap, aq int64
	var ar, as, at, au, av int64
	var A, B, aw, ax, C, D, ay, az float64
	E = m.G0
	b = E - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(t+-1) {
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto c
	}
d:
	Fn9120(m, b+400, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = k + base.I32_trunc_sat_f64_u(C)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694114412296929280
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Q)
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	if q != 0 {
		goto f
	}
	R = Fn10115(m, 743296)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(R)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9394(m, b+320, b+144, 2491296, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	x = al
	D = C
	l = k
h:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	n = l + l1
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(r)
	s = l + r
	y = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[13]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	ay = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[14])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	az = *(*float64)(unsafe.Add(a, uint32(n)+8))
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9870(m, b+352, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
c:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Fn9120(m, b+384, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = d + base.I32_trunc_sat_f64_u(aw)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694114412296929280
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	if o != 0 {
		goto i
	}
	K = Fn10115(m, 743272)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	Fn9394(m, b+320, b+224, 2491224, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	f = Fn10049(m, N, 72)
	a = m.M
	g = d + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn10109(m, f, p, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn9309(m, b+320, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+320))
	x = ah
	D = ax
	l = d
	goto h
e:
	if t == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	H = Fn10003(m, b+240)
	a = m.M
	if H == 0 {
		goto d
	}
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto j
f:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto g
}
func Fn1274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682073454302724096
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[17])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 188032)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2174496, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 106768, 2802768)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 111736, 2802840)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn1327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681489613628375040
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 192288)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2178528, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 98272, 2819544)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127048, 2819616)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn1371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681502258012094464
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[19])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 188600)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2175144, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 98456, 2805504)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127048, 2805576)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn1416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681544039453949952
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[20])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 179768)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2165856, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 99064, 2767632)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127048, 2767704)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn1721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var D, b, E, F, e, l, G, h, H, o, p, q, i, I, J, r int32
	var K, L, N, f, j, O, c, s, P, Q, R, S, T, U, V, W int32
	var d, X, Y, Z, aa, ab, ac, ad, ae, af, t, ag, ah, ai, k, aj int64
	var ak, al, am, an, ao, ap, aq, u, ar, as, at, au, v, av, aw, ax int64
	var ay, az, aA, aB, aC, w, x, y, aD, n, z, A, aE, aF int64
	var aG, aH, aI, aJ, g, aK, B, C float64
	D = m.G0
	b = D - 2560
	m.G0 = b
	if 33030144 <= uint32(b+512) {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(E-(b+512)) < 131073 {
		goto c
	}
	Fn8678(m, b+512)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	l = e + l1
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = X
	aG = *(*float64)(unsafe.Add(a, uint32(l)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+496)) = aG
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	h = e + G
	aH = *(*float64)(unsafe.Add(a, uint32(h)+1592))
	Y = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1600)))
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = Y
	*(*float64)(unsafe.Add(a, uint32(b)+480)) = aH
	aI = *(*float64)(unsafe.Add(a, uint32(h)+1608))
	Z = int64(*(*uint8)(unsafe.Add(a, uint32(h)+1616)))
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = Z
	*(*float64)(unsafe.Add(a, uint32(b)+464)) = aI
	Fn9120(m, b+448, 2)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	aa = *(*int64)(unsafe.Add(a, uint32(b)+464))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+472))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = af
	Fn9876(m, b+432, b+280, b+264, b+248, b+232)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	o = 0
	p = 2
	q = Fn10106(m, o, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+q))) = o
	Fn9120(m, b+416, p)
	a = m.M
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+416))
	i = e + base.I32_trunc_sat_f64_u(aJ)
	I = 72
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(I)
	*(*float64)(unsafe.Add(a, uint32(i)+24)) = base.F64_convert_i32_u(q)
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(J)
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	if r != 0 {
		goto h
	}
	K = Fn10115(m, 715656)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = base.F64_convert_i32_u(K)
	t = 72
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = t
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	Fn9394(m, b+336, b+216, 2473008, b+200)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
i:
	k = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	aj = *(*int64)(unsafe.Add(a, uint32(b)+480))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+488))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ak
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = k
	al = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	Fn9876(m, b+336, b+184, b+168, b+152, b+136)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aq
	u = *(*int64)(unsafe.Add(a, uint32(b)+344))
	g = *(*float64)(unsafe.Add(a, uint32(b)+336))
	f = b + 304
	j = b + 120
	O = m.G0
	c = O - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if s == 6 {
		goto j
	}
	if s != 33 {
		goto k
	}
	ar = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = as
	Fn8721(m, c+32, c+16)
	a = m.M
	at = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = au
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(v+-1) {
		goto l
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+304))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
h:
	*(*uint16)(unsafe.Add(a, uint32(i)+6)) = uint16(r)
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	P = *(*int32)(unsafe.Add(a, _consts[0]))
	aK = *(*float64)(unsafe.Add(a, uint32(j)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+base.I32_trunc_sat_f64_u(aK))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(R)>>4) & 1)
	goto d
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+400, 2)
	a = m.M
	ax = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ay
	Fn10157(m, b+384, b+88, 376, 5466336)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = aC
	Fn9306(m, b+336, b+72, b+56)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	w = u + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto m
	}
	x = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(x) {
		goto n
	}
	y = x
o:
	n = y
g:
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = n
	z = *(*int64)(unsafe.Add(a, uint32(b)+496))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+504))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = A
	aE = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	Fn9895(m, l0, b+40, b+24, b+8, 1, b+296)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	m.G0 = b + 2560
	return
l:
	if v == 0 {
		goto f
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aw
	S = Fn10003(m, b+104)
	a = m.M
	if S == 0 {
		goto f
	}
	goto e
b:
	n = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto g
m:
	if base.F64_ge(g, float64(0)) == 0 {
		goto p
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
p:
	aD = Fn9997(m, g)
	a = m.M
	n = aD
	goto g
n:
	y = 9221120237041090560
	goto o
}
func Fn1811(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, K, L, N, o, O, P, Q, p, R, q, r, j int32
	var f, S, T, U, V, d, s, W, g, X, t, Y int32
	var u, v, Z, aa, w, x, y, ab, ac, ad, ae, z, A, af, ag, k int64
	var ah, B, C, ai, aj, ak, al, D, E, am, an, ao, ap, h, aq, ar int64
	var as, at, au, av, aw, ax int64
	var ay, az, e, aA, aB, l, n, c, F, i, G float64
	H = m.G0
	b = H - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(I-(b+432)) < 131073 {
		goto c
	}
	Fn8678(m, b+432)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
c:
	u = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = u
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = v
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	Fn9878(m, b+416, b+256, b+240)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if base.I32_wrap_i64(w) != 4 {
		goto e
	}
	x = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = x
	y = 1
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = y
	ab = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = y
	Fn9070(m, b+384, 3, b+208, b+192)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = ay
f:
	z = 4611686018427387904
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = z
	A = 1
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = A
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = A
	Fn9878(m, b+384, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = k
	ah = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = ah
	if base.I32_wrap_i64(k) != 4 {
		goto g
	}
	B = 4636737291354636288
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = C
	ai = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = C
	Fn9070(m, b+384, 3, b+128, b+112)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+384))
	l = aA
h:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = l
	n = float64(0)
	c = base.F64_add(base.F64_mul(e, float64(0.5)), base.F64_mul(base.F64_sub(float64(1), e), l))
	if base.F64_gt(c, n) == 0 {
		goto d
	}
	if base.F64_lt(c, float64(0.5)) == 0 {
		goto d
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = e
	i = base.F64_div(e, base.F64_add(c, c))
b:
	R = 3
	q = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[24]))))
	j = q * 12
	f = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25])))
	S = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	if uint32(S) <= uint32(f) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[25]))) = f + r
	T = *(*int32)(unsafe.Add(a, _consts[27]))
	U = 72
	*(*uint8)(unsafe.Add(a, uint32(T+int32(uint32(f)>>4)))) = uint8(U)
	d = f
j:
	s = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	g = W + d
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = D
	E = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = E
	am = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	Fn9878(m, b+320, b+96, b+80)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	t = 0
	Fn10112(m, d, t, b+64)
	a = m.M
	G = float64(100)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_mul(i, G)
	h = 1
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	aq = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	Fn10112(m, d, 1, b+48)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_mul(c, G)
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	ar = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ar
	Fn10112(m, d, 2, b+32)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(d)
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Y == t {
		goto k
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn10004(m, l0, b+16, b)
	a = m.M
l:
	m.G0 = b + 2480
	return
a:
	return
e:
	if w == 1 {
		o = b + 416
		goto m
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ae
	Fn9067(m, b+384, b+224)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	o = b + 384
m:
	az = *(*float64)(unsafe.Add(a, uint32(o)))
	e = base.F64_div(az, float64(100))
	goto f
g:
	if k == 1 {
		p = b + 416
		goto n
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = al
	Fn9067(m, b+384, b+144)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	p = b + 384
n:
	aB = *(*float64)(unsafe.Add(a, uint32(p)))
	l = base.F64_div(aB, float64(100))
	goto h
d:
	if base.F64_ge(c, float64(0.5)) == 0 {
		i = n
		goto b
	}
	if base.F64_lt(c, float64(1)) == 0 {
		i = n
		goto b
	}
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = e
	F = base.F64_sub(float64(1), c)
	i = base.F64_div(e, base.F64_add(F, F))
	goto b
i:
	V = Fn10019(m, r, 72)
	a = m.M
	d = V
	goto j
k:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ax
	goto l
}
func Fn1848(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681616607221383168
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 180888)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2166936, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 100120, 2773248)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 111736, 2773320)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2056(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681688625233002496
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 181976)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2168232, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 101168, 2777712)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 111736, 2777784)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674242952
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682233433244565504
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 191664)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2178024, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 109096, 2817096)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127048, 2817168)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682194400581779456
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 190496)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2177088, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 108528, 2812560)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 162888, 2812632)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674191800
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2245(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, r, s, f, c, d, t, g, u, v, w, h, x, y, z int32
	var A, e, B, C, D, E, F, G, H, I, J, K, L, N, O, P int32
	var Q int32
	var i, j, k, R, S, T, U, V, W, X, Y, Z, l, aa, n, o int64
	var ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq int64
	var ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC, p int64
	var aD, aE, aF float64
	q = m.G0
	b = q - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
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
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = i
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn10114(m, l1, 1)
	a = m.M
	d = f + c
	aD = *(*float64)(unsafe.Add(a, uint32(l2)))
	*(*float64)(unsafe.Add(a, uint32(d)+8)) = aD
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(j)
	if uint32(base.I32_wrap_i64(j)) < 3 {
		goto c
	}
	Fn10056(m, c)
	a = m.M
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	g = f + t
	aE = *(*float64)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aE
	k = int64(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = k
	R = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = R
	Fn10157(m, b+304, b+272, 127168, 5835840)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
	S = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Z
	Fn9876(m, b+288, b+256, b+240, b+224, b+208)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	h = f + w
	aF = *(*float64)(unsafe.Add(a, uint32(h)+2808))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aF
	l = int64(*(*uint8)(unsafe.Add(a, uint32(h)+2816)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	aa = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aa
	Fn10157(m, b+288, b+192, 127168, 5835912)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = o
	ab = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = n
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9876(m, b+288, b+176, b+160, b+144, b+128)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = 0
	e = *(*int32)(unsafe.Add(a, _consts[6]))
	B = Fn10113(m, e+7112, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(B)
	if z == A {
		goto d
	}
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn9166(m, b+288, b+112, 56584, b+96, 5836056, 1)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = am
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	E = Fn10113(m, e+7113, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(E)
	if D == 0 {
		goto e
	}
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aq
	Fn9166(m, b+288, b+80, 838824, b+64, 5836200, 1)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = as
	G = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = Fn10113(m, e+7114, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(H)
	if G == 0 {
		goto f
	}
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = at
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	Fn9166(m, b+288, b+48, 56576, b+32, 5836344, 1)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ay
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = Fn10113(m, e+7115, c)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(K)
	if J == 0 {
		goto g
	}
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b))) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	Fn9166(m, b+288, b+16, 293344, b, 5836488, 1)
	a = m.M
	L = m.ExcPending
	if L == 0 {
		p = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = p
		m.G0 = b + 2384
		return
	}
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
f:
	Fn10017(m, 42, 96824)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
d:
	Fn10017(m, 42, 96824)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682160315721318400
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 192016)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2178312, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 108032, 2818320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 174056, 2818392)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674180632
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682238930802704384
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[35])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 191864)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2178168, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 109176, 2817888)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 128816, 2817960)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674225872
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681453329744658432
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 178672)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2164632, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 97744, 2762952)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 130952, 2763024)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674223736
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4681746349593460736
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[37])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 186064)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2172480, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 102008, 2794848)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 127048, 2794920)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674227640
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn2496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var F, b, G, H, o, i, c, I, p, J, K, g, L, N, O, P int32
	var q, j, r, Q, R, S, s, T, U, V, t, W, X, h, u, v int64
	var w, x, Y, k, y, z, A, B, Z, l, C, D, E, aa, n, ab int64
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var d, an, ao, ap, aq, e, f float64
	F = m.G0
	b = F - 2352
	m.G0 = b
	if 33030144 <= uint32(b+304) {
		goto e
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+304)) < 131073 {
		goto e
	}
	Fn8678(m, b+304)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
e:
	q = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = q
	d = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	o = 2
	Fn9120(m, b+272, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	an = *(*float64)(unsafe.Add(a, uint32(b)+272))
	c = i + base.I32_trunc_sat_f64_u(an)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(j)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 4682303252232929280
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(o)
	p = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	if p != 0 {
		goto i
	}
	J = Fn10115(m, 194256)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = base.F64_convert_i32_u(J)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = r
	Q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = S
	Fn9394(m, b+256, b+136, 2180256, b+120)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
j:
	g = i + l1
	s = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	T = *(*int64)(unsafe.Add(a, uint32(b)+272))
	ao = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = ao
	U = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = T
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = s
	V = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = V
	Fn10157(m, b+224, b+104, 110112, 2826168)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+224))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = ap
	t = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = t
	W = int64(*(*uint8)(unsafe.Add(a, uint32(g)+32)))
	aq = *(*float64)(unsafe.Add(a, uint32(g)+24))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aq
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = t
	Fn10157(m, b+224, b+88, 162888, 2826240)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = h
	e = *(*float64)(unsafe.Add(a, uint32(b)+224))
	u = *(*int64)(unsafe.Add(a, uint32(b)+232))
	v = u + -1
	if 3 < uint64(v) {
		goto b
	}
	switch base.I32_wrap_i64(v) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto k
	}
	w = base.I64_reinterpret_f64(e)
	if 18444492273895866367 < uint64(w) {
		goto l
	}
	x = w
m:
	k = x
f:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = k
	f = *(*float64)(unsafe.Add(a, uint32(b)+288))
	y = *(*int64)(unsafe.Add(a, uint32(b)+296))
	z = y + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto n
	}
	A = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(A) {
		goto o
	}
	B = A
p:
	l = B
g:
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = -536561674191800
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = l
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto q
	}
	D = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(D) {
		goto r
	}
	E = D
s:
	n = E
h:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	ab = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ag
	Fn9895(m, b+224, b+72, b+56, b+40, 5, b+152)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if P == 0 {
		goto t
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ak
	Fn10004(m, l0, b+24, b+8)
	a = m.M
u:
	m.G0 = b + 2352
	return
a:
	return
i:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(p)
	goto j
b:
	k = u<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(e)) | -2251799813685248
	goto f
k:
	if base.F64_ge(e, float64(0)) == 0 {
		goto v
	}
	if base.F64_lt(e, float64(4.294967296e+09)) != 0 {
		goto b
	}
v:
	Y = Fn9997(m, e)
	a = m.M
	k = Y
	goto f
l:
	x = 9221120237041090560
	goto m
c:
	l = y<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto g
n:
	if base.F64_ge(f, float64(0)) == 0 {
		goto w
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto c
	}
w:
	Z = Fn9997(m, f)
	a = m.M
	l = Z
	goto g
o:
	B = 9221120237041090560
	goto p
d:
	n = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto h
q:
	if base.F64_ge(d, float64(0)) == 0 {
		goto x
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto d
	}
x:
	aa = Fn9997(m, d)
	a = m.M
	n = aa
	goto h
r:
	E = 9221120237041090560
	goto s
t:
	al = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(l0))) = am
	goto u
}
func Fn3533(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, r, s, h, f, i, j, t, u, k, v, w, x, y, z int32
	var A, B, C, D, E, F int32
	var c, l, g, G, H, I, J, K, L, N, O, d, P, Q, R, S int64
	var T, U, V, W, n, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah int64
	var ai, aj, ak, al, am, an, ao, e, ap, aq, ar, as, at, au int64
	var av, aw, o, p float64
	q = m.G0
	b = q - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(r-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	s = m.ExcPending
	if s != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	f = Fn10114(m, l1, 1)
	a = m.M
	i = h + f
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = av
	l = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(l)
	if uint32(base.I32_wrap_i64(l)) < 3 {
		goto h
	}
	Fn10056(m, f)
	a = m.M
h:
	g = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if g == 0 {
		goto e
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = base.I32_trunc_sat_f64_u(aw)
	if g != 7 {
		goto i
	}
	if j == 0 {
		goto e
	}
i:
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn10113(m, t+2369, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = 6
	*(*float64)(unsafe.Add(a, uint32(b)+448)) = base.F64_convert_i32_u(u)
	k = base.I32_wrap_i64(g)
	if k == 81 {
		goto j
	}
	if k != 72 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(h+j)+12))
	if v == 0 {
		goto l
	}
	G = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = H
	Fn10157(m, b+416, b+160, 266656, 3577200)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	L = *(*int64)(unsafe.Add(a, uint32(l4)))
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = K
	Fn9870(m, b+432, b+144, b+128, b+112)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
m:
	T = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(l0))) = U
f:
	m.G0 = b + 2512
	return
a:
	return
g:
	at = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(l0))) = au
	goto f
b:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = e
	ap = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = e
	Fn9629(m, b+400, b+208, b+192, b+176)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	goto g
e:
	Fn10017(m, 42, 97192)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ah = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ai
	Fn10157(m, b+384, b+48, 266656, 6208584)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	am = *(*int64)(unsafe.Add(a, uint32(l4)))
	an = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b))) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ao
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = al
	Fn9870(m, l0, b+32, b+16, b)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto f
j:
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = W
	Fn8778(m, b+336, b+304)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+344))
	if 1 < uint64(n+-1) {
		goto n
	}
	o = *(*float64)(unsafe.Add(a, uint32(b)+336))
	p = float64(0)
	if base.F64_gt(o, p)|base.F64_lt(o, p) == 1 {
		goto c
	}
	goto b
l:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	P = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = d
	Fn9195(m, b+432, b+96, b+80, b+64)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	goto m
c:
	Z = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aa
	Fn10157(m, b+368, b+272, 266656, 6208512)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	ae = *(*int64)(unsafe.Add(a, uint32(l4)))
	af = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ad
	Fn9870(m, b+400, b+256, b+240, b+224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	goto g
n:
	if n == 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = Y
	z = Fn10003(m, b+288)
	a = m.M
	if z == 0 {
		goto b
	}
	goto c
	goto c
}
func Fn4019(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var J, b, K, L, N, p, O, P, q, Q, r, e, h, R, c, s int32
	var S, T, U, V, W, X, Y, Z int32
	var i, aa, t, j, u, ab, ac, ad, ae, af, ag, ah, ai, aj, k, ak int64
	var al, am, an, ao, ap, v, aq, ar, as, at, au, av, aw, ax, w, x int64
	var y, ay, l, z, A, B, az, n, C, D, E, aA, o, F, G, aB int64
	var aC int64
	var aD, f, aE, aF, aG, d, aH, H, I, g float64
	J = m.G0
	b = J - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K-(b+320)) < 131073 {
		goto e
	}
	Fn8678(m, b+320)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
e:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	p = N + l1
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = aa
	aD = *(*float64)(unsafe.Add(a, uint32(p)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = aD
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	f = *(*float64)(unsafe.Add(a, uint32(l4)))
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if base.I32_wrap_i64(j) == 4 {
		goto l
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if u&4294967295 != 4 {
		goto m
	}
l:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ae
	Fn9070(m, b+256, 1, b+152, b+136)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+264))
	aE = *(*float64)(unsafe.Add(a, uint32(b)+256))
	k = af
	d = aE
n:
	ak = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = al
	e = b + 224
	h = b + 120
	R = m.G0
	c = R - 48
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if s == 6 {
		goto o
	}
	if s != 33 {
		goto p
	}
	am = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	Fn8721(m, c+32, c+16)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	Fn8779(m, e, c)
	a = m.M
f:
	m.G0 = c + 48
	v = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(v+-1) {
		goto q
	}
	H = *(*float64)(unsafe.Add(a, uint32(b)+224))
	I = float64(0)
	if base.F64_gt(H, I)|base.F64_lt(H, I) == 1 {
		goto g
	}
h:
	Fn10017(m, 42, 243456)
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
m:
	if j == 1 {
		q = l2
		goto r
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ah
	Fn9067(m, b+256, b+184)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	q = b + 256
r:
	aF = *(*float64)(unsafe.Add(a, uint32(q)))
	if u == 1 {
		r = l3
		goto s
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aj
	Fn9067(m, b+240, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	r = b + 240
s:
	aG = *(*float64)(unsafe.Add(a, uint32(r)))
	k = 1
	d = base.F64_sub(aF, aG)
	goto n
o:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(h)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(aH))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(e))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto f
p:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	goto f
g:
	Fn9120(m, b+288, 3)
	a = m.M
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn10157(m, b+272, b+88, 376, 3006672)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9306(m, b+256, b+72, b+56)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	w = t + -1
	if 3 < uint64(w) {
		goto b
	}
	switch base.I32_wrap_i64(w) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto t
	}
	x = base.I64_reinterpret_f64(f)
	if 18444492273895866367 < uint64(x) {
		goto u
	}
	y = x
v:
	l = y
i:
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = l
	z = k + -1
	if 3 < uint64(z) {
		goto c
	}
	switch base.I32_wrap_i64(z) {
	default:
	case 1, 2:
		goto c
	case 3:
		goto w
	}
	A = base.I64_reinterpret_f64(d)
	if 18444492273895866367 < uint64(A) {
		goto x
	}
	B = A
y:
	n = B
j:
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = n
	g = *(*float64)(unsafe.Add(a, uint32(l2)))
	C = j + -1
	if 3 < uint64(C) {
		goto d
	}
	switch base.I32_wrap_i64(C) {
	default:
	case 1, 2:
		goto d
	case 3:
		goto z
	}
	D = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(D) {
		goto A
	}
	E = D
B:
	o = E
k:
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = o
	F = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = G
	aB = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G
	Fn9895(m, l0, b+40, b+24, b+8, 3, b+200)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	m.G0 = b + 2368
	return
q:
	if v == 0 {
		goto h
	}
	aq = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ar
	V = Fn10003(m, b+104)
	a = m.M
	if V == 0 {
		goto h
	}
	goto g
b:
	l = t<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(f)) | -2251799813685248
	goto i
t:
	if base.F64_ge(f, float64(0)) == 0 {
		goto C
	}
	if base.F64_lt(f, float64(4.294967296e+09)) != 0 {
		goto b
	}
C:
	ay = Fn9997(m, f)
	a = m.M
	l = ay
	goto i
u:
	y = 9221120237041090560
	goto v
c:
	n = k<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(d)) | -2251799813685248
	goto j
w:
	if base.F64_ge(d, float64(0)) == 0 {
		goto D
	}
	if base.F64_lt(d, float64(4.294967296e+09)) != 0 {
		goto c
	}
D:
	az = Fn9997(m, d)
	a = m.M
	n = az
	goto j
x:
	B = 9221120237041090560
	goto y
d:
	o = j<<43 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(g)) | -2251799813685248
	goto k
z:
	if base.F64_ge(g, float64(0)) == 0 {
		goto E
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto d
	}
E:
	aA = Fn9997(m, g)
	a = m.M
	o = aA
	goto k
A:
	E = 9221120237041090560
	goto B
}
func Fn4276(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var P, r, f, Q, g, k, R, s, t, u, S, T, v, h, U, i int32
	var l, V, w, x, y, W, X, Y, Z int32
	var z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, A, B, C, D, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, E, F, aC, aD, aE, aF, aG, aH, G int64
	var aI, aJ, aK, aL, aM, aN float64
	H = m.G0
	b = H - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(I-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[39])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aJ
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+256, b+192, 165592, 3975288)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[40])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + R
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aL
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4633359591634108416
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[41])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+240, b+48, 368, 3975504)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9162(m, b+240, b+208, 443768, 3975216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9162(m, b+240, b+128, 444056, 3975360)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aM)
	goto o
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+240, b+64, 443768, 3975432)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn4462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, b, D, E, F, G, H, I, J, K, l, d, e, L, f, h int32
	var N, n, o, p, O, P, Q, q, r, s, R, S, T, U, V int32
	var g, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, i, aq, t, u, ar, as, at, au, av, aw, ax int64
	var ay, az, aA, aB, aC, v, w, aD, aE, aF, aG, x int64
	var aH, aI, aJ, c, y, j, z, A, k, B float64
	C = m.G0
	b = C - 2400
	m.G0 = b
	if 33030144 <= uint32(b+352) {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(D-(b+352)) < 131073 {
		goto b
	}
	Fn8678(m, b+352)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
b:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = g
	W = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	Fn10157(m, b+320, b+224, 45288, 3094080)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if G == 0 {
		goto d
	}
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	Fn9166(m, b+304, b+208, 128016, b+192, 3094152, 1)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	Fn10157(m, b+336, b+176, 128032, 3094224)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if J == 0 {
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	Fn9166(m, b+272, b+160, 128016, b+144, 3094296, 1)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = al
	l = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aH = *(*float64)(unsafe.Add(a, uint32(l1)))
	am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if am == 7 {
		goto f
	}
	e = l
g:
	if e == 0 {
		f = l
		goto h
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = L
h:
	if f == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[42])))
	if int32(uint32(h)>>16) != f {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	n = d + N
	o = h & 65535
	p = o << 3
	an = int64(*(*uint8)(unsafe.Add(a, uint32(n+o+p&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = an
	aI = *(*float64)(unsafe.Add(a, uint32(n+p+h&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aI
i:
	i = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = i
	aq = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = aq
	if base.I32_wrap_i64(i) != 4 {
		goto j
	}
	t = 4638707616191610880
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = t
	u = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = u
	Fn9070(m, b+272, 6, b+96, b+80)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = au
	aJ = *(*float64)(unsafe.Add(a, uint32(b)+320))
	k = aJ
k:
	B = float64(0)
	if base.F64_gt(k, B)|base.F64_lt(k, B) != 1 {
		goto l
	}
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ay
	Fn10157(m, b+272, b+64, 244576, 3094440)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aC
	Fn10157(m, b+288, b+48, 45288, 3094512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	aD = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aG
	Fn9873(m, b+272, b+32, b+16, b)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
l:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2400
	return
a:
	return
e:
	Fn10017(m, 42, 96824)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn10017(m, 42, 96824)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	e = base.I32_trunc_sat_f64_u(aH)
	goto g
c:
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	Fn9162(m, b+272, b+128, 244056, 3094368)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	goto i
j:
	if i == 1 {
		q = b + 336
		goto m
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = aw
	Fn9067(m, b+272, b+112)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	q = b + 272
m:
	c = *(*float64)(unsafe.Add(a, uint32(q)))
	if base.F64_lt(base.F64_abs(c), float64(9.223372036854776e+18)) == 0 {
		goto n
	}
	s = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(c))
o:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = 1
	A = base.F64_convert_i32_u(s & 128)
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = A
	k = A
	goto k
n:
	if 9218868437227405311 < base.I64_reinterpret_f64(c)&9223372036854775807 {
		r = 0
		goto p
	}
	y = float64(4.294967296e+09)
	j = base.F64_copysign(base.F64_sub(c, base.F64_mul(base.F64_trunc(base.F64_mul(c, float64(2.3283064365386963e-10))), y)), c)
	if base.F64_lt(j, float64(0)) != 0 {
		goto q
	}
	z = j
r:
	r = base.I32_wrap_i64(base.I64_trunc_sat_f64_s(z))
p:
	s = r
	goto o
q:
	z = base.F64_add(j, y)
	goto r
}
func Fn5272(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, b, A, B, C, i, d, e, D, j, E, F, G, H, f, I int32
	var J, K, L, N, O, P, Q, R int32
	var c, k, l, S, T, U, g, V, W, h, X, n, Y, Z, o, aa int64
	var ab, ac, ad, ae, af, ag, ah, p, q, ai, aj, r, ak, al, s, t int64
	var am, an, u, ao, ap, aq, ar, as, v int64
	var at, au, w, av, x, y float64
	z = m.G0
	b = z - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+368)) < 131073 {
		goto d
	}
	Fn8678(m, b+368)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
d:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	C = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn10114(m, C, 2)
	a = m.M
	e = i + d
	at = *(*float64)(unsafe.Add(a, uint32(l1)))
	*(*float64)(unsafe.Add(a, uint32(e)+24)) = at
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(k)
	if uint32(base.I32_wrap_i64(k)) < 3 {
		goto h
	}
	Fn10056(m, d)
	a = m.M
h:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if l == 0 {
		goto e
	}
	if l != 7 {
		goto i
	}
	au = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(au) == 0 {
		goto e
	}
i:
	S = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = T
	Fn10157(m, b+336, b+224, 97064, 3078024)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+336))
	g = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = U
	w = *(*float64)(unsafe.Add(a, uint32(b)+352))
	*(*float64)(unsafe.Add(a, uint32(e)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	j = base.I32_wrap_i64(g)
	if uint32(j) < 3 {
		goto f
	}
	Fn10056(m, d)
	a = m.M
	if j != 72 {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = 1
	E = *(*int32)(unsafe.Add(a, uint32(i+base.I32_trunc_sat_f64_u(w))))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(E)
	f = b + 336
g:
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = 1
	av = *(*float64)(unsafe.Add(a, uint32(f)))
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_add(av, float64(-1))
j:
	ac = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = af
	Fn9878(m, b+320, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	Fn10157(m, b+272, b+112, 267024, 3078096)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	ai = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aj
	Fn9881(m, b+240, b+96, b+80)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(r+-1) {
		goto k
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+240))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto b
	}
c:
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 2416
	return
a:
	return
e:
	Fn10017(m, 42, 96968)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = W
	Fn9872(m, b+272, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = h
	X = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = X
	if base.I32_wrap_i64(h) != 4 {
		goto l
	}
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = n
	Y = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	o = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = n
	Fn9070(m, b+304, 1, b+176, b+160)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto j
l:
	if h == 1 {
		f = b + 336
		goto g
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ab
	Fn9067(m, b+272, b+192)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = b + 272
	goto g
b:
	s = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = s
	Fn10157(m, b+272, b+48, 267272, 3078168)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = Fn10113(m, O+1622, d)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(P)
	u = 6
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ao = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	Fn9870(m, b+272, b+32, b+16, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
k:
	if r == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	L = Fn10003(m, b+64)
	a = m.M
	if L == 0 {
		goto c
	}
	goto b
	goto b
}
func Fn5378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var s, b, t, u, v, w, x, y, f, z, g, A, B, C, D, E int32
	var F, G, H, I int32
	var d, J, K, L, N, O, P, Q, R, h, i, j, S, T, U, V int64
	var W, X, Y, Z, aa, ab, ac, ad, ae, af, c, ag, ah, ai, aj, ak int64
	var al, am, an, ao, ap, aq, ar, k, l, as, at int64
	var n, o, p, q, e, r float64
	_ = F
	s = m.G0
	b = s - 2512
	m.G0 = b
	if 33030144 <= uint32(b+464) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(t-(b+464)) < 131073 {
		goto d
	}
	Fn8678(m, b+464)
	a = m.M
	u = m.ExcPending
	if u != 0 {
		goto a
	}
d:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = d
	J = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = K
	Fn10157(m, b+448, b+288, 97528, 3985008)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = N
	w = Fn10129(m, b+272, 102208, 10)
	a = m.M
	if w != 0 {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+456))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+448))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	x = Fn10129(m, b+224, 101888, 16)
	a = m.M
	if x == 0 {
		goto g
	}
	Q = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = R
	Fn10157(m, b+432, b+208, 130528, 3985080)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	h = *(*int64)(unsafe.Add(a, uint32(b)+440))
	if 1 < uint64(h+-1) {
		goto h
	}
	n = *(*float64)(unsafe.Add(a, uint32(b)+432))
	o = float64(0)
	f = base.F64_gt(n, o) | base.F64_lt(n, o)
	if f == 0 {
		goto c
	}
	if f != 0 {
		goto i
	}
	p = float64(1)
j:
	e = p
e:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 2
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = e
	r = float64(0)
	if base.F64_gt(e, r)|base.F64_lt(e, r) != 1 {
		goto k
	}
	ac = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ad
	Fn10157(m, b+384, b+128, 111656, 3985296)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = af
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = Fn10113(m, E+3346, l2)
	a = m.M
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = c
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aj
	Fn5378(m, b+352, b+112, l2, b+96, b+80, b+64)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = al
k:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if H == 0 {
		goto l
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn10004(m, l0, b+48, b+32)
	a = m.M
b:
	m.G0 = b + 2512
	return
a:
	return
g:
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if I == 0 {
		goto m
	}
	k = 2
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = k
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k
	as = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b))) = as
	at = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = at
	Fn10004(m, l0, b+16, b)
	a = m.M
	goto b
c:
	W = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = X
	Fn10157(m, b+416, b+176, 111688, 3985152)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = Z
	Fn10157(m, b+400, b+160, 97528, 3985224)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	aa = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ab
	C = Fn10129(m, b+144, 102208, 10)
	a = m.M
	e = base.F64_convert_i32_s(C)
	goto e
h:
	if h == 0 {
		goto c
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	g = Fn10003(m, b+192)
	a = m.M
	if g == 0 {
		goto c
	}
	if g != 0 {
		goto n
	}
	q = float64(1)
o:
	e = q
	goto e
f:
	z = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if z == 0 {
		goto p
	}
	i = 2
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = i
	j = 4607182418800017408
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = i
	S = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = T
	Fn10004(m, l0, b+256, b+240)
	a = m.M
	goto b
i:
	p = float64(0)
	goto j
p:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4607182418800017408
	goto b
n:
	q = float64(0)
	goto o
l:
	aq = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ar
	goto b
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
}
func Fn5425(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var O, b, P, Q, n, c, d, R, e, j, S, o, p, q, T, U int32
	var V, r, f, W, g, k, X, s, t, u, Y, Z, v, h, aa, i int32
	var l, ab, w, x, y, ac, ad int32
	var z, ae, af, ag, ah, ai, aj, A, B, C, D, ak, al, E, am, an int64
	var ao, ap, aq, ar, F, G, as, at, au, av, aw, ax, H, I, J, K int64
	var ay, az, aA, aB int64
	var aC, aD, L, N, aE, aF, aG, aH float64
	O = m.G0
	b = O - 2368
	m.G0 = b
	if 33030144 <= uint32(b+320) {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(P-(b+320)) < 131073 {
		goto c
	}
	Fn8678(m, b+320)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
c:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = z
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = af
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ag == 7 {
		goto h
	}
	d = n
i:
	if d == 0 {
		e = n
		goto j
	}
	R = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = R
j:
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[43])))
	if int32(uint32(j)>>16) != e {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + S
	p = j & 65535
	q = p << 3
	ah = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ah
	aD = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aD
k:
	A = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = C
	D = 4636455816377925632
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = A
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	if 1 < uint64(E+-1) {
		goto l
	}
	L = *(*float64)(unsafe.Add(a, uint32(b)+240))
	N = float64(0)
	if base.F64_gt(L, N)|base.F64_lt(L, N) != 1 {
		goto b
	}
m:
	r = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ao == 7 {
		goto n
	}
	f = r
o:
	if f == 0 {
		g = r
		goto p
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = W
p:
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[44])))
	if int32(uint32(k)>>16) != g {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + X
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	aF = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aF
q:
	F = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = G
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = F
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = at
	Fn9881(m, b+272, b+96, b+80)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	v = 0
	aG = *(*float64)(unsafe.Add(a, uint32(l1)))
	au = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if au == 7 {
		goto r
	}
	h = v
s:
	if h == 0 {
		i = v
		goto t
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = aa
t:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[45])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + ab
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = av
	aH = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aH
g:
	H = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = I
	J = 195
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = J
	K = 4681374714663272448
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = K
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = I
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = H
	ay = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l1)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ay
	Fn9876(m, l0, b+48, b+32, b+16, b)
	a = m.M
	ad = m.ExcPending
	if ad != 0 {
		goto a
	}
u:
	m.G0 = b + 2368
	return
a:
	return
h:
	d = base.I32_trunc_sat_f64_u(aC)
	goto i
d:
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = aj
	Fn9162(m, b+256, b+192, 267832, 3453504)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	goto k
b:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto u
l:
	if E == 0 {
		goto b
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = an
	V = Fn10003(m, b+128)
	a = m.M
	if V != 0 {
		goto m
	}
	goto b
n:
	f = base.I32_trunc_sat_f64_u(aE)
	goto o
e:
	aq = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ar
	Fn9162(m, b+256, b+112, 264848, 3453576)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto q
r:
	h = base.I32_trunc_sat_f64_u(aG)
	goto s
f:
	aw = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+256, b+64, 267848, 3453648)
	a = m.M
	ac = m.ExcPending
	if ac != 0 {
		goto a
	}
	goto g
	goto g
}
func Fn6649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, h, j, k, I, n, o, e, J, K, p, L, N int32
	var O, P, Q, f, i, R, c, q, S, T, U, V, W, X, Y, Z int32
	var aa int32
	var d, r, ab, ac, s, ad, ae, af, t, u, v, ag, ah, ai, aj, ak int64
	var al, am, an, ao, w, ap, aq, ar, as, at, au, av, aw, x, y, z int64
	var A, ax, l, B, C, ay, az, aA, aB, aC, aD, aE, aF int64
	var aG, aH, aI, g, aJ, D, E float64
	F = m.G0
	b = F - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+416)) < 131073 {
		goto c
	}
	Fn8678(m, b+416)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = d
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn10114(m, l1, 1)
	a = m.M
	k = h + j
	aG = *(*float64)(unsafe.Add(a, uint32(l5)))
	*(*float64)(unsafe.Add(a, uint32(k)+8)) = aG
	r = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(r)
	if uint32(base.I32_wrap_i64(r)) < 3 {
		goto h
	}
	Fn10056(m, j)
	a = m.M
h:
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	n = h + I
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(n)+2048)))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = ab
	aH = *(*float64)(unsafe.Add(a, uint32(n)+2040))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = aH
	aI = *(*float64)(unsafe.Add(a, uint32(l4)))
	ac = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	Fn9120(m, b+384, 3)
	a = m.M
	g = *(*float64)(unsafe.Add(a, uint32(b)+384))
	o = base.I32_trunc_sat_f64_u(g)
	e = h + o
	J = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(J)
	*(*uint8)(unsafe.Add(a, uint32(e)+17)) = uint8(ac)
	*(*float64)(unsafe.Add(a, uint32(e)+32)) = aI
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4663679724281659392
	K = 2
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(K)
	p = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	if p != 0 {
		goto i
	}
	L = Fn10115(m, 721264)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = base.F64_convert_i32_u(L)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = s
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	Fn9394(m, b+304, b+232, 2475600, b+216)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
j:
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = Fn10113(m, O+7146, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(P)
	t = 195
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = t
	u = 4694443097554157568
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = u
	v = 6
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	ag = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ai
	Fn9217(m, b+304, b+200, b+184, b+168)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ak
	f = b + 256
	i = b + 152
	R = m.G0
	c = R - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if q == 6 {
		goto k
	}
	if q != 33 {
		goto l
	}
	al = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = am
	Fn8721(m, c+32, c+16)
	a = m.M
	an = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c))) = ao
	Fn8779(m, f, c)
	a = m.M
d:
	m.G0 = c + 48
	w = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(w+-1) {
		goto m
	}
	D = *(*float64)(unsafe.Add(a, uint32(b)+256))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto e
	}
f:
	Fn10017(m, 42, 243456)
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
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(p)
	goto j
k:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	aJ = *(*float64)(unsafe.Add(a, uint32(i)))
	T = *(*int32)(unsafe.Add(a, uint32(S+base.I32_trunc_sat_f64_u(aJ))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[22]))))
	*(*float64)(unsafe.Add(a, uint32(f))) = base.F64_convert_i32_u(int32(uint32(U)>>4) & 1)
	goto d
l:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	goto d
e:
	Fn9120(m, b+368, 4)
	a = m.M
	ar = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = as
	Fn10157(m, b+352, b+120, 376, 5483400)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aw
	Fn9306(m, b+304, b+104, b+88)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+392))
	y = x + -1
	if 3 < uint64(y) {
		goto b
	}
	switch base.I32_wrap_i64(y) {
	default:
	case 1, 2:
		goto b
	case 3:
		goto n
	}
	z = base.I64_reinterpret_f64(g)
	if 18444492273895866367 < uint64(z) {
		goto o
	}
	A = z
p:
	l = A
g:
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = l
	B = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	ay = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = C
	Fn9895(m, b+336, b+72, b+56, b+40, 1, b+248)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if Z == 0 {
		goto q
	}
	aA = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	Fn10004(m, l0, b+24, b+8)
	a = m.M
r:
	m.G0 = b + 2464
	return
m:
	if w == 0 {
		goto f
	}
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	V = Fn10003(m, b+136)
	a = m.M
	if V == 0 {
		goto f
	}
	goto e
b:
	l = x<<43 | base.I64_extend_i32_u(o) | -2251799813685248
	goto g
n:
	if base.F64_ge(g, float64(0)) == 0 {
		goto s
	}
	if base.F64_lt(g, float64(4.294967296e+09)) != 0 {
		goto b
	}
s:
	ax = Fn9997(m, g)
	a = m.M
	l = ax
	goto g
o:
	A = 9221120237041090560
	goto p
q:
	aE = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto r
}
func Fn6809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, b, F, G, H, d, e, I, J, o, K, L, N, f, g, p int32
	var O, k, h, P, Q, q, R, S, l, n, r, s, T, U int32
	var c, t, V, W, X, Y, u, Z, aa, ab, ac, ad, v, ae, af, ag int64
	var ah, w, ai, aj, ak, al, x, y, i, z, am, an, j, ao, ap, aq int64
	var ar, as, at, au, av int64
	var A, B, aw, ax, C, D, ay, az float64
	E = m.G0
	b = E - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+432)) < 131073 {
		goto b
	}
	Fn8678(m, b+432)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
b:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	t = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	if 1 < uint64(t+-1) {
		goto e
	}
	A = *(*float64)(unsafe.Add(a, uint32(l4)))
	B = float64(0)
	if base.F64_gt(A, B)|base.F64_lt(A, B) == 1 {
		goto c
	}
d:
	Fn9120(m, b+400, 2)
	a = m.M
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*float64)(unsafe.Add(a, uint32(b)+400))
	h = k + base.I32_trunc_sat_f64_u(C)
	P = 195
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(P)
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = 4694114412296929280
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(Q)
	q = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[47])))
	if q != 0 {
		goto f
	}
	R = Fn10115(m, 743392)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = base.F64_convert_i32_u(R)
	w = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = w
	ai = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn9394(m, b+320, b+144, 2491584, b+128)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
g:
	al = *(*int64)(unsafe.Add(a, uint32(b)+408))
	x = al
	D = C
	l = k
h:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = 37
	n = l + l1
	r = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = base.F64_convert_i32_u(r)
	s = l + r
	y = int64(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[48]))))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = y
	ay = *(*float64)(unsafe.Add(a, uint32(s)+uint32(_consts[49])))
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = x
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = D
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = i
	z = int64(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	az = *(*float64)(unsafe.Add(a, uint32(n)+8))
	am = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = am
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = i
	an = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = an
	Fn9870(m, b+352, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = j
	ao = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b))) = av
	Fn9933(m, l0, b+64, b+48, b+32, b+16, b)
	a = m.M
	U = m.ExcPending
	if U == 0 {
		m.G0 = b + 2480
		return
	}
a:
	return
c:
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = Y
	Fn9120(m, b+384, 2)
	a = m.M
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+384))
	e = d + base.I32_trunc_sat_f64_u(aw)
	I = 195
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(I)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 4694114412296929280
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(J)
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[50])))
	if o != 0 {
		goto i
	}
	K = Fn10115(m, 743368)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = base.F64_convert_i32_u(K)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = u
	Z = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ab
	Fn9394(m, b+320, b+224, 2491512, b+208)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
j:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	f = Fn10049(m, N, 72)
	a = m.M
	g = d + f
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = f + 16
	p = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ad
	Fn10109(m, f, p, b+192)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	v = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = v
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(f)
	ae = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	af = *(*int64)(unsafe.Add(a, uint32(l4)))
	ag = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ae
	Fn9309(m, b+320, b+176, b+160)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+328))
	ax = *(*float64)(unsafe.Add(a, uint32(b)+320))
	x = ah
	D = ax
	l = d
	goto h
e:
	if t == 0 {
		goto d
	}
	V = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = W
	H = Fn10003(m, b+240)
	a = m.M
	if H == 0 {
		goto d
	}
	goto c
i:
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(o)
	goto j
f:
	*(*uint16)(unsafe.Add(a, uint32(h)+6)) = uint16(q)
	goto g
}
func Fn6983(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, b, F, G, H, k, d, e, I, f, i, J, l, n, o, K int32
	var L, N, O, P, p, g, Q, h, j, R, q, r, s, S, T, U int32
	var V, W int32
	var c, t, X, Y, Z, aa, ab, ac, ad, ae, u, v, w, x, af, ag int64
	var y, z, ah, ai, A, aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, ay, az, aA, B int64
	var aB, aC, aD, C, D, aE, aF float64
	E = m.G0
	b = E - 2416
	m.G0 = b
	if 33030144 <= uint32(b+368) {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(F-(b+368)) < 131073 {
		goto c
	}
	Fn8678(m, b+368)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
c:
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
	t = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if t == c {
		goto d
	}
	if t != 7 {
		goto i
	}
	aB = *(*float64)(unsafe.Add(a, uint32(l2)))
	if base.I32_trunc_sat_f64_u(aB) == 0 {
		goto d
	}
i:
	X = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Fn10157(m, b+336, b+208, 368, 2986296)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = aa
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	aC = *(*float64)(unsafe.Add(a, uint32(l1)))
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if ab == 7 {
		goto j
	}
	e = k
k:
	if e == 0 {
		f = k
		goto l
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = I
l:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[51])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + J
	n = i & 65535
	o = n << 3
	ac = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ac
	aD = *(*float64)(unsafe.Add(a, uint32(l+o+i&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aD
m:
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = v
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = w
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = x
	Fn9878(m, b+320, b+176, b+160)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	af = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ag
	Fn10157(m, b+256, b+144, 261248, 2986440)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = y
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn9886(m, b+224, b+128, b+112)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+232))
	if 1 < uint64(A+-1) {
		goto n
	}
	C = *(*float64)(unsafe.Add(a, uint32(b)+224))
	D = float64(0)
	if base.F64_gt(C, D)|base.F64_lt(C, D) != 1 {
		goto b
	}
f:
	B = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = B
	m.G0 = b + 2416
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
j:
	e = base.I32_trunc_sat_f64_u(aC)
	goto k
e:
	ad = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ae
	Fn9162(m, b+256, b+192, 261336, 2986368)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	goto m
b:
	p = 0
	aE = *(*float64)(unsafe.Add(a, uint32(l1)))
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if al == 7 {
		goto o
	}
	g = p
p:
	if g == 0 {
		h = p
		goto q
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+g)+6)))
	h = Q
q:
	if h == 0 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+h<<2&28)+uint32(_consts[52])))
	if int32(uint32(j)>>16) != h {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+g)+12))
	q = d + R
	r = j & 65535
	s = r << 3
	am = int64(*(*uint8)(unsafe.Add(a, uint32(q+r+s&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = am
	aF = *(*float64)(unsafe.Add(a, uint32(q+s+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+256)) = aF
h:
	ap = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = as
	Fn10157(m, b+288, b+64, 128032, 2986584)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	at = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = au
	Fn10157(m, b+272, b+48, 128016, 2986656)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	av = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = az
	aA = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aA
	Fn9901(m, b+256, b+32, b+16, b)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	goto f
n:
	if A == 0 {
		goto b
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ak
	P = Fn10003(m, b+96)
	a = m.M
	if P != 0 {
		goto f
	}
	goto b
o:
	g = base.I32_trunc_sat_f64_u(aE)
	goto p
g:
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ao
	Fn9162(m, b+256, b+80, 261368, 2986512)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto h
	goto h
}
func Fn7043(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, d, A, g, B, C, D, E, F int32
	var G, H, e, I, h, J, K, L, N, O int32
	var c, P, Q, i, R, S, T, U, V, W, X, Y, Z, aa, ab, ac int64
	var ad, ae, af, ag, ah, ai, f, aj, ak, al, am, an, j, k, ao, ap int64
	var aq, ar, l, n, as, at, au, av, o int64
	var p, q, aw, r, s, ax float64
	t = m.G0
	b = t - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(u-(b+336)) < 131073 {
		goto e
	}
	Fn8678(m, b+336)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
e:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = c
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = Q
	Fn10157(m, b+320, b+240, 214544, 3684768)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	i = *(*int64)(unsafe.Add(a, uint32(b)+328))
	if 1 < uint64(i+-1) {
		goto g
	}
	p = *(*float64)(unsafe.Add(a, uint32(b)+320))
	q = float64(0)
	if base.F64_gt(p, q)|base.F64_lt(p, q) == 1 {
		goto f
	}
b:
	ah = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ai
	Fn10157(m, b+256, b+112, 214584, 3685056)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = f
	aj = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = aj
	if 1 < uint64(f+-1) {
		goto h
	}
	r = *(*float64)(unsafe.Add(a, uint32(b)+320))
	s = float64(0)
	if base.F64_gt(r, s)|base.F64_lt(r, s) == 1 {
		goto d
	}
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 2384
	return
a:
	return
i:
	Fn10017(m, 42, 96824)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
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
f:
	T = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = U
	Fn10157(m, b+304, b+208, 214544, 3684840)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	V = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = W
	Fn8719(m, b+256, b+192)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	aw = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ne(aw, float64(0)) != 0 {
		goto b
	}
	X = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = Y
	d = Fn10106(m, 0, 2)
	a = m.M
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = aa
	Fn10157(m, b+288, b+176, 214544, 3684912)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ac
	g = 0
	Fn10112(m, d, g, b+160)
	a = m.M
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(d+B))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(d)
	C = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if C == g {
		goto j
	}
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ag
	Fn9166(m, b+256, b+144, 214544, b+128, 3684984, 1)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	goto b
g:
	if i == 0 {
		goto b
	}
	R = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = S
	x = Fn10003(m, b+224)
	a = m.M
	if x == 0 {
		goto b
	}
	goto f
d:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	Fn10157(m, b+256, b+80, 214584, 3685128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = k
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = j
	Fn8719(m, b+256, b+64)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+256))
	if base.F64_ne(ax, float64(0)) != 0 {
		goto c
	}
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = ap
	e = Fn10106(m, 0, 2)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ar
	Fn10157(m, b+256, b+48, 214584, 3685200)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	h = 0
	Fn10112(m, e, h, b+32)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(e+J))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(e)
	K = *(*int32)(unsafe.Add(a, uint32(b)+312))
	if K == h {
		goto i
	}
	as = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = av
	Fn9166(m, b+256, b+16, 214584, b, 3685272, 1)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
	goto c
h:
	if f == 0 {
		goto c
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = al
	F = Fn10003(m, b+96)
	a = m.M
	if F == 0 {
		goto c
	}
	goto d
	goto d
}
func Fn7075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var y, b, z, A, B, C, D, c, E, F, G, H, I int32
	var i, j, J, K, k, d, l, n, L, N, O, P, o, p, e, q int64
	var Q, R, g, S, T, U, V, W, X, Y, Z, aa, ab, r, s, f int64
	var t, u, v, h, ac, ad, ae, af, ag, ah, ai, aj int64
	var w, x, ak, al, am, an, ao, ap float64
	y = m.G0
	b = y - 2640
	m.G0 = b
	if 33030144 <= uint32(b+592) {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(z-(b+592)) < 131073 {
		goto c
	}
	Fn8678(m, b+592)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
c:
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 1 < uint64(j+-1) {
		goto d
	}
	w = *(*float64)(unsafe.Add(a, uint32(l2)))
	x = float64(0)
	if base.F64_gt(w, x)|base.F64_lt(w, x) != 1 {
		goto b
	}
e:
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	c = D + l1
	ak = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ak
	k = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+512)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+520)) = d
	l = 2
	*(*int64)(unsafe.Add(a, uint32(b)+504)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+496)) = d
	n = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))))
	*(*int64)(unsafe.Add(a, uint32(b)+568)) = n
	al = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*float64)(unsafe.Add(a, uint32(b)+560)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = k
	L = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	N = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = N
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+560))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = l
	Fn9933(m, b+544, b+320, b+304, b+288, b+272, b+256)
	a = m.M
	E = m.ExcPending
	if E != 0 {
		goto a
	}
	o = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = o
	p = 6
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = p
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+464)) = e
	q = 7
	*(*int64)(unsafe.Add(a, uint32(b)+472)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+448)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+456)) = e
	Q = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = Q
	am = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = am
	an = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	R = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = R
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = e
	Fn9121(m, b+528, b+240, b+224, b+208)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+440)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+432)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	S = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	V = *(*int64)(unsafe.Add(a, uint32(l3)))
	W = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = U
	Y = *(*int64)(unsafe.Add(a, uint32(b)+528))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+536))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = Z
	Fn9933(m, b+416, b+192, b+176, b+160, b+144, b+128)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	aa = int64(*(*uint8)(unsafe.Add(a, uint32(c)+1536)))
	*(*int64)(unsafe.Add(a, uint32(b)+584)) = aa
	ao = *(*float64)(unsafe.Add(a, uint32(c)+1528))
	*(*float64)(unsafe.Add(a, uint32(b)+576)) = ao
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))))
	*(*int64)(unsafe.Add(a, uint32(b)+552)) = ab
	ap = *(*float64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*float64)(unsafe.Add(a, uint32(b)+544)) = ap
	r = 4680770533023809536
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = r
	s = 6
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = s
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = f
	t = 7
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = f
	Fn9121(m, b+416, b+112, b+96, b+80)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+536)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = v
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	ac = *(*int64)(unsafe.Add(a, uint32(b)+576))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+584))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+552))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+544))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	Fn9933(m, b+416, b+64, b+48, b+32, b+16, b)
	a = m.M
	I = m.ExcPending
	if I == 0 {
		ai = *(*int64)(unsafe.Add(a, uint32(l3)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
		aj = *(*int64)(unsafe.Add(a, uint32(l3)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = aj
		m.G0 = b + 2640
		return
	}
a:
	return
b:
	Fn10017(m, 42, 898992)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if j == 0 {
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = K
	B = Fn10003(m, b+336)
	a = m.M
	if B != 0 {
		goto e
	}
	goto b
	goto b
}
func Fn7095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, L, n, c, d, N, e, j, O, o, p, q, P, Q int32
	var R, r, f, S, g, k, T, s, t, u, U, V, v, h, W, i int32
	var l, X, w, x, y, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, z, A, B, C, ai, aj, D, ak, al, am int64
	var an, ao, ap, aq, ar, as, at, E, F, au, av, aw, ax, ay, az, aA int64
	var aB, G, H, aC, aD, aE, aF, I int64
	var aG, aH, aI, aJ, aK, aL, aM float64
	J = m.G0
	b = J - 2320
	m.G0 = b
	if 33030144 <= uint32(b+272) {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(K-(b+272)) < 131073 {
		goto b
	}
	Fn8678(m, b+272)
	a = m.M
	L = m.ExcPending
	if L != 0 {
		goto a
	}
b:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ad
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aG = *(*float64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ae == 7 {
		goto g
	}
	d = n
h:
	if d == 0 {
		e = n
		goto i
	}
	N = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = N
i:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[59])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + O
	p = j & 65535
	q = p << 3
	af = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = af
	aH = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = aH
j:
	z = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = A
	B = 4634204016564240384
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = B
	C = 1
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = z
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	Fn9870(m, b+224, b+160, b+144, b+128)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if D == 0 {
		goto d
	}
	if D != 7 {
		goto k
	}
	aI = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(aI) == 0 {
		goto d
	}
k:
	ak = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn10157(m, b+256, b+112, 133880, 3803928)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = ap
	r = 0
	aJ = *(*float64)(unsafe.Add(a, uint32(l2)))
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aq == 7 {
		goto l
	}
	f = r
m:
	if f == 0 {
		g = r
		goto n
	}
	S = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = S
n:
	if g == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[60])))
	if int32(uint32(k)>>16) != g {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + T
	t = k & 65535
	u = t << 3
	ar = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ar
	aK = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aK
o:
	E = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = F
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = E
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	av = *(*int64)(unsafe.Add(a, uint32(l2)))
	aw = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ax
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = av
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = au
	Fn9870(m, b+192, b+80, b+64, b+48)
	a = m.M
	V = m.ExcPending
	if V != 0 {
		goto a
	}
	v = 0
	aL = *(*float64)(unsafe.Add(a, uint32(l2)))
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ay == 7 {
		goto p
	}
	h = v
q:
	if h == 0 {
		i = v
		goto r
	}
	W = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = W
r:
	if i == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[61])))
	if int32(uint32(l)>>16) != i {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + X
	x = l & 65535
	y = x << 3
	az = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = az
	aM = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = aM
s:
	G = *(*int64)(unsafe.Add(a, uint32(b)+200))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	aC = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aD
	Fn9881(m, b+192, b+16, b)
	a = m.M
	Z = m.ExcPending
	if Z != 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aa == 0 {
		goto t
	}
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
u:
	m.G0 = b + 2320
	return
a:
	return
g:
	d = base.I32_trunc_sat_f64_u(aG)
	goto h
c:
	ag = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	Fn9162(m, b+224, b+176, 444056, 3803856)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	goto j
d:
	Fn10017(m, 42, 96968)
	a = m.M
	ab = m.ExcPending
	if ab != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
l:
	f = base.I32_trunc_sat_f64_u(aJ)
	goto m
e:
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	Fn9162(m, b+192, b+96, 443768, 3804000)
	a = m.M
	U = m.ExcPending
	if U != 0 {
		goto a
	}
	goto o
p:
	h = base.I32_trunc_sat_f64_u(aL)
	goto q
f:
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	Fn9162(m, b+192, b+32, 444216, 3804072)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	goto s
t:
	I = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int64)(unsafe.Add(a, uint32(l0))) = I
	goto u
}
func Fn7161(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var k, b, l, n, e, d, o, p, q, r, s, t, u, v, w, x int32
	var y, z, A, B int32
	var c, f, C, D, E, F, G, H, I, J, K, L, N, g, h, O int64
	var P, Q, R, S, T, U, V, W, X, i, Y, Z, aa, ab, ac, ad int64
	var ae, af, ag, j, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as int64
	var at, au, av, aw, ax, ay float64
	k = m.G0
	b = k - 4544
	m.G0 = b
	if 33030144 <= uint32(b+448) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(l-(b+448)) < 131073 {
		goto c
	}
	Fn8678(m, b+448)
	a = m.M
	n = m.ExcPending
	if n != 0 {
		goto a
	}
c:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = c
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	d = e + l1
	f = int64(*(*uint8)(unsafe.Add(a, uint32(d)+256)))
	at = *(*float64)(unsafe.Add(a, uint32(d)+248))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = c
	C = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	D = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = E
	Fn9870(m, b+432, b+304, b+288, b+272)
	a = m.M
	o = m.ExcPending
	if o != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+440))
	if p != 72 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 1
	au = *(*float64)(unsafe.Add(a, uint32(b)+432))
	q = *(*int32)(unsafe.Add(a, uint32(e+base.I32_trunc_sat_f64_u(au))))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = base.F64_convert_i32_u(q)
i:
	H = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if H != 1 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+424))
	if I != 1 {
		goto d
	}
	av = *(*float64)(unsafe.Add(a, uint32(l5)))
	aw = *(*float64)(unsafe.Add(a, uint32(b)+416))
	if base.F64_ge(av, aw) != 0 {
		goto e
	}
j:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = T
	Fn9878(m, b+400, b+176, b+160)
	a = m.M
	v = m.ExcPending
	if v != 0 {
		goto a
	}
	if 33030144 <= uint32(b+2496) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(w-(b+2496)) < 131073 {
		goto f
	}
	Fn8678(m, b+2496)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
f:
	U = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = X
	Fn10157(m, b+368, b+144, 438336, 3759720)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(d)+168))
	i = int64(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Z
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = i
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = ax
	aa = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l6)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l6)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ag
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = i
	Fn7162(m, b+384, l1, b+128, b+112, b+96, b+80, b+64)
	a = m.M
	z = m.ExcPending
	if z != 0 {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+392))
	if j == 1 {
		goto k
	}
	if base.I32_wrap_i64(j) == 1 {
		goto g
	}
l:
	ah = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn9878(m, b+2496, b+48, b+32)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	al = *(*int64)(unsafe.Add(a, uint32(b)+2504))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+2496))
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = am
m:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B == 0 {
		goto n
	}
	an = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	Fn10004(m, l0, b+16, b)
	a = m.M
b:
	m.G0 = b + 4544
	return
a:
	return
h:
	F = *(*int64)(unsafe.Add(a, uint32(b)+440))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+432))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = G
	Fn9872(m, b+416, b+256)
	a = m.M
	r = m.ExcPending
	if r != 0 {
		goto a
	}
	goto i
e:
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if u == 0 {
		goto o
	}
	g = 7
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = g
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = g
	O = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = P
	Fn10004(m, l0, b+208, b+192)
	a = m.M
	goto b
d:
	J = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = J
	K = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = N
	s = Fn10149(m, b+240, b+224)
	a = m.M
	t = m.ExcPending
	if t != 0 {
		goto a
	}
	if 1 < uint32(s) {
		goto j
	}
	goto e
o:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 7
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto b
g:
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = 7
	*(*int64)(unsafe.Add(a, uint32(b)+416)) = 0
	goto m
k:
	ay = *(*float64)(unsafe.Add(a, uint32(b)+384))
	if base.F64_ne(ay, float64(-1)) != 0 {
		goto l
	}
	goto g
n:
	ar = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(l0))) = as
	goto b
}
func Fn7305(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var z, b, A, B, C, D, k, d, e, E, f, j, F, l, n, o int32
	var G, H, g, I, J, K, L, N int32
	var c, p, O, P, Q, R, S, T, U, V, W, X, Y, Z, q, r int64
	var s, t, u, h, aa, ab, ac, v, ad, ae, w, i, af, ag, ah, ai int64
	var aj, ak, al, am, an, ao, ap, aq, ar, as, at int64
	var au, av, aw, ax, x, y, ay float64
	z = m.G0
	b = z - 2448
	m.G0 = b
	if 33030144 <= uint32(b+400) {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(A-(b+400)) < 131073 {
		goto c
	}
	Fn8678(m, b+400)
	a = m.M
	B = m.ExcPending
	if B != 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = c
	p = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if p == c {
		goto d
	}
	if p != 7 {
		goto g
	}
	au = *(*float64)(unsafe.Add(a, uint32(l3)))
	if base.I32_trunc_sat_f64_u(au) == 0 {
		goto d
	}
g:
	O = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = O
	P = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = P
	Fn10157(m, b+368, b+224, 214592, 3678432)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	Q = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = T
	Fn10157(m, b+336, b+208, 317016, 3678504)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = V
	k = 0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	av = *(*float64)(unsafe.Add(a, uint32(l3)))
	W = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	if W == 7 {
		goto h
	}
	e = k
i:
	if e == 0 {
		f = k
		goto j
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+e)+6)))
	f = E
j:
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+f<<2&28)+uint32(_consts[62])))
	if int32(uint32(j)>>16) != f {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+e)+12))
	l = d + F
	n = j & 65535
	o = n << 3
	X = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = X
	aw = *(*float64)(unsafe.Add(a, uint32(l+o+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = aw
k:
	q = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = q
	Fn10157(m, b+272, b+176, 317016, 3678648)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 37
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(l1)
	g = d + l1
	u = int64(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	ax = *(*float64)(unsafe.Add(a, uint32(g)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = ax
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+320)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = u
	aa = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aa
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = h
	ab = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	Fn9870(m, b+304, b+160, b+144, b+128)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+312))
	if 1 < uint64(v+-1) {
		goto l
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+304))
	y = float64(0)
	if base.F64_gt(x, y)|base.F64_lt(x, y) == 1 {
		goto f
	}
b:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if L == 0 {
		goto m
	}
	ao = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
	Fn10004(m, l0, b+16, b)
	a = m.M
n:
	m.G0 = b + 2448
	return
a:
	return
d:
	Fn10017(m, 42, 96968)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
h:
	e = base.I32_trunc_sat_f64_u(av)
	goto i
e:
	Y = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	Fn9162(m, b+272, b+192, 428544, 3678576)
	a = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	goto k
f:
	ay = *(*float64)(unsafe.Add(a, uint32(g)+104))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = ay
	w = int64(*(*uint8)(unsafe.Add(a, uint32(g)+112)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = w
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = i
	af = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = al
	Fn9933(m, b+272, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	goto b
l:
	if v == 0 {
		goto b
	}
	ad = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	J = Fn10003(m, b+112)
	a = m.M
	if J == 0 {
		goto b
	}
	goto f
m:
	as = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(l0))) = at
	goto n
}
func Fn7634(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var H, b, I, J, n, c, d, K, e, j, L, o, p, q, N, O int32
	var P, r, f, Q, g, k, R, s, t, u, S, T, v, h, U, i int32
	var l, V, w, x, y, W, X, Y, Z int32
	var z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao int64
	var ap, aq, ar, A, B, C, D, as, at, au, av, aw, ax, ay, az, aA int64
	var aB, E, F, aC, aD, aE, aF, aG, aH, G int64
	var aI, aJ, aK, aL, aM, aN float64
	H = m.G0
	b = H - 2336
	m.G0 = b
	if 33030144 <= uint32(b+288) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(I-(b+288)) < 131073 {
		goto b
	}
	Fn8678(m, b+288)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
b:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = z
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	aI = *(*float64)(unsafe.Add(a, uint32(l2)))
	aa = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if aa == 7 {
		goto f
	}
	d = n
g:
	if d == 0 {
		e = n
		goto h
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(c+d)+6)))
	e = K
h:
	if e == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+e<<2&28)+uint32(_consts[63])))
	if int32(uint32(j)>>16) != e {
		goto c
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+d)+12))
	o = c + L
	p = j & 65535
	q = p << 3
	ab = int64(*(*uint8)(unsafe.Add(a, uint32(o+p+q&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	aJ = *(*float64)(unsafe.Add(a, uint32(o+q+j&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aJ
i:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = ah
	Fn10157(m, b+256, b+192, 161104, 3948000)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	am = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = an
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = al
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = ak
	Fn9870(m, b+240, b+176, b+160, b+144)
	a = m.M
	P = m.ExcPending
	if P != 0 {
		goto a
	}
	r = 0
	aK = *(*float64)(unsafe.Add(a, uint32(l2)))
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ao == 7 {
		goto j
	}
	f = r
k:
	if f == 0 {
		g = r
		goto l
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(c+f)+6)))
	g = Q
l:
	if g == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c+g<<2&28)+uint32(_consts[64])))
	if int32(uint32(k)>>16) != g {
		goto d
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+f)+12))
	s = c + R
	t = k & 65535
	u = t << 3
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(s+t+u&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ap
	aL = *(*float64)(unsafe.Add(a, uint32(s+u+k&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aL
m:
	A = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = B
	C = 4631670741773844480
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = C
	D = 1
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = B
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = A
	as = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	at = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = C
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = D
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = as
	Fn9870(m, b+240, b+112, b+96, b+80)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
	v = 0
	aM = *(*float64)(unsafe.Add(a, uint32(l2)))
	au = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if au == 7 {
		goto n
	}
	h = v
o:
	if h == 0 {
		i = v
		goto p
	}
	U = int32(*(*uint16)(unsafe.Add(a, uint32(c+h)+6)))
	i = U
p:
	if i == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+i<<2&28)+uint32(_consts[65])))
	if int32(uint32(l)>>16) != i {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+h)+12))
	w = c + V
	x = l & 65535
	y = x << 3
	av = int64(*(*uint8)(unsafe.Add(a, uint32(w+x+y&524224))))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = av
	aN = *(*float64)(unsafe.Add(a, uint32(w+y+l&65528)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+240)) = aN
q:
	ay = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aB
	Fn10157(m, b+240, b+48, 111736, 3948216)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	E = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = F
	aC = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aF = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = F
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aE
	Fn9870(m, b+240, b+32, b+16, b)
	a = m.M
	Y = m.ExcPending
	if Y != 0 {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if Z == 0 {
		goto r
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aH
s:
	m.G0 = b + 2336
	return
a:
	return
f:
	d = base.I32_trunc_sat_f64_u(aI)
	goto g
c:
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ad
	Fn9162(m, b+240, b+208, 443768, 3947928)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	goto i
j:
	f = base.I32_trunc_sat_f64_u(aK)
	goto k
d:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ar
	Fn9162(m, b+240, b+128, 444056, 3948072)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto m
n:
	h = base.I32_trunc_sat_f64_u(aM)
	goto o
e:
	aw = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	Fn9162(m, b+240, b+64, 443768, 3948144)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
	goto q
r:
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
	goto s
}
func Fn7932(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var y, a, z, A, j, k, B, f, C, D, E, F, G, H, d, I int32
	var J, K, L, N, O int32
	var e, l, n, P, Q, R, S, o, T, U, V, g, p, h, W, X int64
	var Y, Z, q, aa, ab, ac, ad, ae, r, c, af, s, t, u, ag, ah int64
	var ai, aj, i, v, ak, al, am, an, ao, ap int64
	var aq, ar, w, x, as, at, au, av float64
	y = m.G0
	a = y - 2672
	m.G0 = a
	if 33030144 <= uint32(a+624) {
		goto b
	}
	z = *(*int32)(unsafe.Add(b, _consts[2]))
	if uint32(z-(a+624)) < 131073 {
		goto b
	}
	Fn8678(m, a+624)
	b = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
b:
	e = 0
	*(*int64)(unsafe.Add(b, uint32(a)+568)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+560)) = e
	j = *(*int32)(unsafe.Add(b, _consts[0]))
	k = j + l1
	B = *(*int32)(unsafe.Add(b, uint32(k)))
	f = j + B
	aq = *(*float64)(unsafe.Add(b, uint32(f)+248))
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = aq
	l = int64(*(*uint8)(unsafe.Add(b, uint32(f)+256)))
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = l
	ar = *(*float64)(unsafe.Add(b, uint32(f)+1576))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = ar
	n = int64(*(*uint8)(unsafe.Add(b, uint32(f)+1584)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = n
	*(*int64)(unsafe.Add(b, uint32(a)+328)) = l
	*(*int64)(unsafe.Add(b, uint32(a)+520)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+512)) = e
	P = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+320)) = P
	*(*int64)(unsafe.Add(b, uint32(a)+304)) = e
	*(*int64)(unsafe.Add(b, uint32(a)+312)) = e
	Q = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	R = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+280)) = n
	S = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+272)) = S
	*(*int64)(unsafe.Add(b, uint32(a)+288)) = R
	*(*int64)(unsafe.Add(b, uint32(a)+296)) = Q
	Fn9876(m, a+576, a+320, a+304, a+288, a+272)
	b = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(b, _consts[66]))
	if D != 0 {
		w = float64(87784)
		goto d
	}
	E = Fn9337(m)
	b = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	w = base.F64_convert_i32_u(E)
d:
	*(*float64)(unsafe.Add(b, uint32(a)+496)) = w
	o = 6
	*(*int64)(unsafe.Add(b, uint32(a)+504)) = o
	T = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+256)) = T
	U = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+264)) = U
	*(*int64)(unsafe.Add(b, uint32(a)+248)) = o
	V = *(*int64)(unsafe.Add(b, uint32(a)+496))
	*(*int64)(unsafe.Add(b, uint32(a)+240)) = V
	Fn9164(m, a+544, a+256, a+240)
	b = m.M
	G = m.ExcPending
	if G != 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(b, uint32(k)))
	d = j + H
	g = int64(*(*uint8)(unsafe.Add(b, uint32(d)+256)))
	x = *(*float64)(unsafe.Add(b, uint32(d)+248))
	as = *(*float64)(unsafe.Add(b, uint32(a)+544))
	if base.F64_ne(as, float64(0)) != 0 {
		goto e
	}
	*(*float64)(unsafe.Add(b, uint32(a)+608)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+616)) = g
	p = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1584)))
	*(*int64)(unsafe.Add(b, uint32(a)+600)) = p
	at = *(*float64)(unsafe.Add(b, uint32(d)+1576))
	*(*float64)(unsafe.Add(b, uint32(a)+592)) = at
	h = 0
	*(*int64)(unsafe.Add(b, uint32(a)+448)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+456)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+208)) = h
	*(*int64)(unsafe.Add(b, uint32(a)+232)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+216)) = h
	W = *(*int64)(unsafe.Add(b, uint32(a)+608))
	*(*int64)(unsafe.Add(b, uint32(a)+224)) = W
	X = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+192)) = X
	Y = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	*(*int64)(unsafe.Add(b, uint32(a)+200)) = Y
	*(*int64)(unsafe.Add(b, uint32(a)+184)) = p
	Z = *(*int64)(unsafe.Add(b, uint32(a)+592))
	*(*int64)(unsafe.Add(b, uint32(a)+176)) = Z
	Fn9876(m, a+544, a+224, a+208, a+192, a+176)
	b = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	q = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+584)) = q
	aa = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+576)) = aa
	if q&4294967167 != 67 {
		goto f
	}
	ab = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = ab
	ac = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+544)) = ac
c:
	r = 195
	*(*int64)(unsafe.Add(b, uint32(a)+440)) = r
	c = 0
	*(*int64)(unsafe.Add(b, uint32(a)+432)) = c
	af = *(*int64)(unsafe.Add(b, uint32(a)+552))
	*(*int64)(unsafe.Add(b, uint32(a)+424)) = af
	au = *(*float64)(unsafe.Add(b, uint32(a)+544))
	*(*float64)(unsafe.Add(b, uint32(a)+416)) = au
	*(*int64)(unsafe.Add(b, uint32(a)+408)) = r
	*(*int64)(unsafe.Add(b, uint32(a)+400)) = 4694393138494570496
	Fn10143(m, a+560, 3, a+400)
	b = m.M
	s = 6
	*(*int64)(unsafe.Add(b, uint32(a)+376)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+352)) = c
	t = 7
	*(*int64)(unsafe.Add(b, uint32(a)+360)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+336)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+344)) = c
	u = 4680768883756367872
	*(*int64)(unsafe.Add(b, uint32(a)+368)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+144)) = u
	*(*int64)(unsafe.Add(b, uint32(a)+152)) = s
	*(*int64)(unsafe.Add(b, uint32(a)+128)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+136)) = t
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = c
	ag = *(*int64)(unsafe.Add(b, uint32(a)+560))
	*(*int64)(unsafe.Add(b, uint32(a)+112)) = ag
	ah = *(*int64)(unsafe.Add(b, uint32(a)+568))
	*(*int64)(unsafe.Add(b, uint32(a)+120)) = ah
	Fn9118(m, a+384, a+144, a+128, a+112, a+96)
	b = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(b, uint32(a)+392))
	*(*int64)(unsafe.Add(b, uint32(a)+88)) = ai
	aj = *(*int64)(unsafe.Add(b, uint32(a)+384))
	*(*int64)(unsafe.Add(b, uint32(a)+80)) = aj
	Fn10015(m, a+80)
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
e:
	*(*float64)(unsafe.Add(b, uint32(a)+544)) = x
	*(*int64)(unsafe.Add(b, uint32(a)+552)) = g
	i = 0
	*(*int64)(unsafe.Add(b, uint32(a)+464)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+472)) = i
	av = *(*float64)(unsafe.Add(b, uint32(d)+1576))
	v = int64(*(*uint8)(unsafe.Add(b, uint32(d)+1584)))
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = g
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = i
	*(*int64)(unsafe.Add(b, uint32(a)+536)) = v
	*(*float64)(unsafe.Add(b, uint32(a)+528)) = av
	ak = *(*int64)(unsafe.Add(b, uint32(a)+544))
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = ak
	al = *(*int64)(unsafe.Add(b, uint32(l2)))
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = al
	am = *(*int64)(unsafe.Add(b, uint32(l2)+8))
	an = *(*int64)(unsafe.Add(b, uint32(a)+528))
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = an
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = am
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = v
	Fn9876(m, a+480, a+64, a+48, a+32, a+16)
	b = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	ao = *(*int64)(unsafe.Add(b, uint32(a)+488))
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = ao
	ap = *(*int64)(unsafe.Add(b, uint32(a)+480))
	*(*int64)(unsafe.Add(b, uint32(a))) = ap
	Fn10015(m, a)
	b = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = *(*int64)(unsafe.Add(b, uint32(a)+584))
	*(*int64)(unsafe.Add(b, uint32(a)+168)) = ad
	ae = *(*int64)(unsafe.Add(b, uint32(a)+576))
	*(*int64)(unsafe.Add(b, uint32(a)+160)) = ae
	Fn9072(m, a+544, a+160)
	b = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8165(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, b, C, D, d, c, E, i, F, G, j, k, H, I, l, J int32
	var K, L, N, O, P, e, f, n, o, Q, R, S int32
	var g, h, T, U, V, W, X, p, Y, Z, aa, ab, ac, ad, ae, af int64
	var q, ag, ah, ai, aj, ak, r, s, t, al, am, an, ao, ap, aq, u int64
	var ar, as, at, au, av, v, w, aw, ax, ay, az, x int64
	var y, z, A, aA, aB, aC, aD, aE, aF float64
	B = m.G0
	b = B - 2480
	m.G0 = b
	if 33030144 <= uint32(b+432) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(C-(b+432)) < 131073 {
		goto d
	}
	Fn8678(m, b+432)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
d:
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+352)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = g
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	c = d + l1
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	i = d + E
	y = *(*float64)(unsafe.Add(a, uint32(i)+312))
	h = int64(*(*uint8)(unsafe.Add(a, uint32(i)+320)))
	T = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = U
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = h
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = y
	*(*float64)(unsafe.Add(a, uint32(b)+384)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = h
	V = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = X
	Fn9878(m, b+368, b+288, b+272)
	a = m.M
	F = m.ExcPending
	if F != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+376))
	if 1 < uint64(p+-1) {
		goto f
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)+368))
	A = float64(0)
	if base.F64_gt(z, A)|base.F64_lt(z, A) != 1 {
		goto b
	}
e:
	aa = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+424))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)))
	ae = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = af
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = ac
	Fn9873(m, b+320, b+240, b+224, b+208)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	l = d + I
	aA = *(*float64)(unsafe.Add(a, uint32(l)+312))
	*(*float64)(unsafe.Add(a, uint32(b)+416)) = aA
	q = int64(*(*uint8)(unsafe.Add(a, uint32(l)+320)))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = q
	ag = *(*int64)(unsafe.Add(a, uint32(b)+416))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ai
	Fn9878(m, b+400, b+192, b+176)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+408))
	if K != 72 {
		goto g
	}
	aB = *(*float64)(unsafe.Add(a, uint32(b)+400))
	L = *(*int32)(unsafe.Add(a, uint32(d+base.I32_trunc_sat_f64_u(aB))+12))
	if L == 0 {
		goto h
	}
	aj = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ak
	Fn10157(m, b+320, b+96, 111680, 2705352)
	a = m.M
	N = m.ExcPending
	if N != 0 {
		goto a
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = s
	aC = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aC
	t = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = r
	al = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = am
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	an = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = an
	Fn9870(m, b+320, b+80, b+64, b+48)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
c:
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	m.G0 = b + 2480
	return
a:
	return
b:
	j = 0
	k = Fn10106(m, j, 2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+k))) = j
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = 72
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = base.F64_convert_i32_u(k)
	goto e
f:
	if p == 0 {
		goto b
	}
	Y = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = Z
	G = Fn10003(m, b+256)
	a = m.M
	if G != 0 {
		goto e
	}
	goto b
g:
	au = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = av
	Fn10157(m, b+320, b+160, 111680, 6191592)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	aE = *(*float64)(unsafe.Add(a, uint32(b)+320))
	*(*float64)(unsafe.Add(a, uint32(b)+352)) = aE
	v = *(*int64)(unsafe.Add(a, uint32(b)+328))
	aF = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+336)) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+360)) = v
	w = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = w
	aw = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aw
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	ax = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = w
	az = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = az
	Fn9870(m, b+320, b+144, b+128, b+112)
	a = m.M
	S = m.ExcPending
	if S != 0 {
		goto a
	}
	goto c
h:
	ao = int64(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = ao
	aD = *(*float64)(unsafe.Add(a, uint32(c)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+368)) = aD
	P = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	e = Fn10049(m, P, 72)
	a = m.M
	f = d + e
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 2
	n = 16
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e + n
	o = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	ap = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aq
	Fn10109(m, e, o, b+32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(e)
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	ar = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn9301(m, b+320, b+n, b)
	a = m.M
	Q = m.ExcPending
	if Q != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn8232(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var F, b, G, H, c, h, I, j, J, K, k, e, L, f, i, N int32
	var l, n, o, O, p, P, Q, q, R, S, r, T, g, U, s, V int32
	var W, X int32
	var d, t, Y, Z, aa, u, ab, ac, ad, ae, af, ag, ah, v, w, ai int64
	var aj, x, ak, y, al, am, an, ao, ap, aq, ar, as, z, at, au, av int64
	var aw, ax, ay, az, aA, aB, aC, aD, aE, aF, A int64
	var aG, B, C, aH, aI, D, E, aJ, aK, aL, aM float64
	F = m.G0
	b = F - 2384
	m.G0 = b
	if 33030144 <= uint32(b+336) {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	if uint32(G-(b+336)) < 131073 {
		goto c
	}
	Fn8678(m, b+336)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = d
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	h = c + l1
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	j = c + I
	aG = *(*float64)(unsafe.Add(a, uint32(j)+968))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aG
	t = int64(*(*uint8)(unsafe.Add(a, uint32(j)+976)))
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = t
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = t
	Y = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = aa
	Fn9886(m, b+256, b+208, b+192)
	a = m.M
	J = m.ExcPending
	if J != 0 {
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+264))
	if 1 < uint64(u+-1) {
		goto h
	}
	B = *(*float64)(unsafe.Add(a, uint32(b)+256))
	C = float64(0)
	if base.F64_gt(B, C)|base.F64_lt(B, C) == 1 {
		goto d
	}
b:
	A = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(l0))) = A
	m.G0 = b + 2384
	return
a:
	return
d:
	k = 0
	aH = *(*float64)(unsafe.Add(a, uint32(l2)))
	ad = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if ad == 7 {
		goto i
	}
	e = k
j:
	if e == 0 {
		f = k
		goto k
	}
	L = int32(*(*uint16)(unsafe.Add(a, uint32(c+e)+6)))
	f = L
k:
	if f == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+f<<2&28)+uint32(_consts[67])))
	if int32(uint32(i)>>16) != f {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+e)+12))
	l = c + N
	n = i & 65535
	o = n << 3
	ae = int64(*(*uint8)(unsafe.Add(a, uint32(l+n+o&524224))))
	p = l + o + i&65528 + 8
	v = ae
l:
	*(*int64)(unsafe.Add(a, uint32(b)+328)) = v
	aI = *(*float64)(unsafe.Add(a, uint32(p)))
	*(*float64)(unsafe.Add(a, uint32(b)+320)) = aI
	w = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	if 1 < uint64(w+-1) {
		goto m
	}
	D = *(*float64)(unsafe.Add(a, uint32(l5)))
	E = float64(0)
	if base.F64_gt(D, E)|base.F64_lt(D, E) == 1 {
		goto f
	}
g:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	r = c + S
	aK = *(*float64)(unsafe.Add(a, uint32(r)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aK
	y = int64(*(*uint8)(unsafe.Add(a, uint32(r)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = y
	al = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = al
	Fn10157(m, b+272, b+112, 276016, 3135912)
	a = m.M
	T = m.ExcPending
	if T != 0 {
		goto a
	}
n:
	am = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+288)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = ap
	Fn9120(m, b+240, 2)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+272)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = ar
	aL = *(*float64)(unsafe.Add(a, uint32(b)+272))
	g = c + base.I32_trunc_sat_f64_u(aL)
	as = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(as)
	aM = *(*float64)(unsafe.Add(a, uint32(b)+288))
	*(*float64)(unsafe.Add(a, uint32(g)+24)) = aM
	U = 1
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(U)
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	if s != 0 {
		goto o
	}
	V = Fn10115(m, 278168)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+224)) = base.F64_convert_i32_u(V)
	z = 72
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = z
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = z
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = at
	au = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = au
	av = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = av
	Fn9394(m, b+240, b+96, 2215824, b+80)
	a = m.M
	W = m.ExcPending
	if W != 0 {
		goto a
	}
p:
	aw = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	az = *(*int64)(unsafe.Add(a, uint32(l2)))
	aA = *(*int64)(unsafe.Add(a, uint32(b)+312))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	aC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(l4)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	Fn9933(m, b+240, b+64, b+48, b+32, b+16, b)
	a = m.M
	X = m.ExcPending
	if X != 0 {
		goto a
	}
	goto b
h:
	if u == 0 {
		goto b
	}
	ab = *(*int64)(unsafe.Add(a, uint32(b)+264))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+256))
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = ac
	K = Fn10003(m, b+176)
	a = m.M
	if K == 0 {
		goto b
	}
	goto d
i:
	e = base.I32_trunc_sat_f64_u(aH)
	goto j
e:
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = ag
	Fn9162(m, b+240, b+160, 245448, 3135768)
	a = m.M
	O = m.ExcPending
	if O != 0 {
		goto a
	}
	ah = *(*int64)(unsafe.Add(a, uint32(b)+248))
	p = b + 240
	v = ah
	goto l
f:
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	q = c + Q
	aJ = *(*float64)(unsafe.Add(a, uint32(q)+936))
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = aJ
	x = int64(*(*uint8)(unsafe.Add(a, uint32(q)+944)))
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = x
	ak = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ak
	Fn10157(m, b+272, b+128, 274816, 3135840)
	a = m.M
	R = m.ExcPending
	if R != 0 {
		goto a
	}
	goto n
m:
	if w == 0 {
		goto g
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aj
	P = Fn10003(m, b+144)
	a = m.M
	if P == 0 {
		goto g
	}
	goto f
o:
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(s)
	goto p
}
func Fn8893(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, t, u, Q, d, v, R, S, T, w, U, V, e, x, W, X int64
	var Y, y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, ak, al, am int64
	var an, ao, ap, aq, z int64
	var ar, b, as, at, au, av, f, k, p, A, B, C, aw, q, D, c int32
	var l, ax, ay, E, i, az, aA, aB, F, aC, G, j, aD, aE, aF, H int32
	var aG, aH, aI, aJ, aK, aL, n, I, r, J, K, aM, aN, aO int32
	var aP, L, N, s, g, O, o, P float64
	_ = ay
	h = 0
	ar = m.G0
	b = ar - 304
	m.G0 = b
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = h
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if as != 12 {
		goto i
	}
	at = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if at != 0 {
		goto j
	}
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l3))) = t
j:
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if au != 6 {
		goto k
	}
	u = 72
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = u
	av = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	aP = *(*float64)(unsafe.Add(a, uint32(l1)))
	k = f + base.I32_trunc_sat_f64_u(aP)
	p = *(*int32)(unsafe.Add(a, uint32(k)))
	L = base.F64_convert_i32_s(p)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = L
	A = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_s(A)
	B = *(*int32)(unsafe.Add(a, uint32(k)+20))
	N = base.F64_convert_i32_s(B)
	C = f + p
	aw = *(*int32)(unsafe.Add(a, uint32(C)))
	if base.F64_lt(N, base.F64_convert_i32_u(aw)) == av {
		goto l
	}
	q = f + A
	D = p
	s = L
	c = B
	g = N
	l = C
m:
	ax = *(*int32)(unsafe.Add(a, uint32(l)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(f+ax+c<<3)))
	if Q == -1 {
		o = s
		n = c
		goto f
	}
	ay = base.B2i32(-1 < c)
	if -1 < c {
		i = c
		goto n
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto o
	}
	E = 0
p:
	i = E
n:
	if 2147483646 < uint32(i) {
		goto g
	}
	if base.F64_ne(g, base.F64_convert_i32_u(i)) != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(az) <= uint32(i) {
		goto b
	}
	aA = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(aA) <= uint32(i) {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(q)+4))
	d = *(*int64)(unsafe.Add(a, uint32(f+aB+i<<3)))
	if d == 0 {
		goto b
	}
	if 18444492273895866367 < uint64(d) {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = d
c:
	U = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = V
r:
	if -1 < c {
		j = c
		goto s
	}
	if base.F64_gt(g, float64(0)) != 0 {
		goto t
	}
	G = 0
u:
	j = G
s:
	if 2147483646 < uint32(j) {
		goto h
	}
	if base.F64_ne(g, base.F64_convert_i32_u(j)) != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(aD) <= uint32(j) {
		goto d
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(aE) <= uint32(j) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f+aF+j<<3)))
	if e == 0 {
		goto d
	}
	if 18444492273895866367 < uint64(e) {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = e
e:
	Z = *(*int64)(unsafe.Add(a, uint32(b)+216))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+208))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = aa
w:
	ab = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(b)+240))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(b)+248))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+224))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(b)+232))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ak
	Fn9933(m, b+256, b+96, b+80, b+64, b+48, b+32)
	a = m.M
	aH = m.ExcPending
	if aH != 0 {
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(k)))
	if aI == D {
		o = s
		n = c
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = al
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = am
	an = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b))) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aq
	aJ = Fn8894(m, b+16, b, c+1)
	a = m.M
	aK = m.ExcPending
	if aK != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+296)) = 72
	aL = *(*int32)(unsafe.Add(a, uint32(k)))
	O = base.F64_convert_i32_s(aL)
	*(*float64)(unsafe.Add(a, uint32(b)+288)) = O
	o = O
	n = aJ + -1
f:
	I = n + 1
	if I < n {
		goto x
	}
	r = I
y:
	P = base.F64_convert_i32_s(r)
	J = base.I32_trunc_sat_f64_u(o)
	K = f + J
	aM = *(*int32)(unsafe.Add(a, uint32(K)))
	if base.F64_lt(P, base.F64_convert_i32_u(aM)) != 0 {
		D = J
		s = o
		c = r
		g = P
		l = K
		goto m
	}
l:
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = b + 304
	return
i:
	Fn10017(m, 42, 47560)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn10017(m, 42, 47616)
	a = m.M
	aN = m.ExcPending
	if aN != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = -1
	goto p
b:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = w
	goto c
g:
	*(*float64)(unsafe.Add(a, uint32(b)+192)) = g
	v = 1
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = v
	R = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+280))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	T = *(*int64)(unsafe.Add(a, uint32(b)+192))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = T
	Fn9290(m, b+240, b+160, b+144)
	a = m.M
	aC = m.ExcPending
	if aC != 0 {
		goto a
	}
	goto r
q:
	if d&4398046511104 != 0 {
		F = b + 208
		*(*int64)(unsafe.Add(a, uint32(F)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(F))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(d)), float64(2.251799813685248e+15))
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(d)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(d))
	goto c
a:
	return
t:
	G = -1
	goto u
d:
	y = 0
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = y
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = y
	goto e
h:
	*(*float64)(unsafe.Add(a, uint32(b)+176)) = g
	x = 1
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = x
	W = *(*int64)(unsafe.Add(a, uint32(b)+288))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+296))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = X
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = x
	Y = *(*int64)(unsafe.Add(a, uint32(b)+176))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = Y
	Fn9290(m, b+224, b+128, b+112)
	a = m.M
	aG = m.ExcPending
	if aG != 0 {
		goto a
	}
	goto w
v:
	if e&4398046511104 != 0 {
		H = b + 208
		*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4
		*(*float64)(unsafe.Add(a, uint32(H))) = base.F64_add(base.F64_convert_i32_u(base.I32_wrap_i64(e)), float64(2.251799813685248e+15))
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = int64(uint64(e)>>43) & 255
	*(*float64)(unsafe.Add(a, uint32(b)+208)) = base.F64_convert_i32_u(base.I32_wrap_i64(e))
	goto e
x:
	r = 2147483647
	goto y
}
func Fn8963(m *base.Module, l0 float64) float64 {
	t := m.M
	var a, u, j, k, l, n, o, b, c, p, q, v, e, f, r float64
	var s, d int64
	var g, h, i int32
	a = base.F64_add(l0, float64(-1416.0996898839683))
	if base.F64_ne(a, a) != 0 {
		e = a
		goto a
	}
	s = base.I64_reinterpret_f64(a)
	g = base.I32_wrap_i64(int64(uint64(s) >> 63))
	d = int64(uint64(s)>>32) & 2147483647
	if 1082532650 < uint64(d) {
		goto c
	}
	if uint64(d) <= 1071001154 {
		goto d
	}
	if uint64(d) <= 1072734898 {
		goto e
	}
f:
	u = *(*float64)(unsafe.Add(t, uint32(g<<3)+uint32(_consts[69])))
	h = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), u))
g:
	j = base.F64_convert_i32_s(h)
	k = base.F64_add(a, base.F64_mul(j, float64(-0.6931471803691238)))
	l = base.F64_mul(j, float64(1.9082149292705877e-10))
	n = k
	i = h
	o = l
	b = base.F64_sub(k, l)
h:
	c = base.F64_mul(b, b)
	p = base.F64_sub(b, base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(4.1381367970572385e-08)), float64(-1.6533902205465252e-06))), float64(6.613756321437934e-05))), float64(-0.0027777777777015593))), float64(0.16666666666666602))))
	q = base.F64_add(base.F64_add(n, base.F64_sub(base.F64_div(base.F64_mul(b, p), base.F64_sub(float64(2), p)), o)), float64(1))
	if i == 0 {
		e = q
		goto a
	}
	v = Fn17953(m, q, i)
	t = m.M
	f = v
b:
	r = float64(2.247116418577895e+307)
	return base.F64_mul(base.F64_mul(f, r), r)
a:
	f = e
	goto b
i:
	e = base.F64_add(a, float64(1))
	goto a
e:
	h = g ^ 1 - g
	goto g
d:
	if uint64(d) <= 1043333120 {
		goto i
	}
	n = a
	i = 0
	o = float64(0)
	b = a
	goto h
c:
	if 2146435072 < uint64(d) {
		e = a
		goto a
	}
	if base.F64_gt(a, float64(709.782712893384)) != 0 {
		f = math.Float64frombits(uint64(0x7ff0000000000000))
		goto b
	}
	if base.F64_lt(a, float64(-745.1332191019411)) == 0 {
		goto f
	}
	f = float64(0)
	goto b
}
func Fn9050(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var aN, b, C, aO, aP, aQ, V, W, s, X, Y, Z, aR, d, n, aS int32
	var aT, aU, D, aV, aa, E, t, aW, aX, ab, aY, aZ, a0, a1, ac, ad int32
	var F, u, a2, a3, a4, ae, a5, e, o, a6, a7, a8, G, a9, af, H int32
	var v, ba, bb, ag, bc, bd, be, bf, w, ah, ai, I, J, aj, bg, ak int32
	var bh, bi, al, bj, K, L, bk, am, an, f, ao, ap, x, aq, bl, g int32
	var p, bm, bn, bo, N, bp, ar, O, y, bq, br, as, bs, bt, bu, bv int32
	var at, au, P, z, bw, bx, by, av, bz, h, q, bA, bB, bC, Q, bD int32
	var aw, R, A, bE, bF, ax, bG, bH, bI, bJ, r, ay, B, az, S, bK int32
	var aA, aB, aC, bL, bM int32
	var bN, bO, bP, bQ, i, T, aD, aE, c, bR, aF, j, k, l, aG float64
	var bS, bT, bU, bV, bW, bX, bY, bZ, b0, aH, b1, b2, b3, b4, aI, b5 int64
	var b6, b7, b8, aJ, U, b9, ca, aK, cb, cc, cd, ce, aL, cf, cg, aM int64
	_, _, _, _, _, _, _, _, _, _, _, _ = aT, aY, a1, a7, bc, bf, bn, bs, bv, bB, bG, bJ
	aN = m.G0
	b = aN - 48
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C == 7 {
		goto r
	}
	if C == 67 {
		goto b
	}
	if C != 0 {
		goto f
	}
	Fn10017(m, 42, 51880)
	a = m.M
	aO = m.ExcPending
	if aO != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn10017(m, 45, 51944)
	a = m.M
	bM = m.ExcPending
	if bM != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn10017(m, 42, 51880)
	a = m.M
	bL = m.ExcPending
	if bL != 0 {
		goto a
	}
	base.Wasm_trap_unreachable()
	for {
	}
b:
	bh = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if bh != 1 {
		goto u
	}
	bP = *(*float64)(unsafe.Add(a, uint32(l2)))
	i = bP
v:
	T = float64(0)
	if base.F64_gt(i, T)|base.F64_lt(i, T) != 1 {
		c = T
		goto c
	}
	if base.F64_ne(base.F64_abs(i), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto w
	}
	c = i
c:
	aJ = base.I64_reinterpret_f64(c)
	U = aJ & 9223372036854775807
	al = base.B2i32(aJ < 0)
	if base.B2i32(uint64(U+-1) < 4503599627370495)&al|base.B2i32(U == 9218868437227405312)|base.B2i32(uint64(U+-4503599627370496) < 9214364837600034816)&al == 1 {
		goto s
	}
	bj = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	bR = *(*float64)(unsafe.Add(a, uint32(l1)))
	L = K + base.I32_trunc_sat_f64_u(bR)
	bk = *(*int32)(unsafe.Add(a, uint32(L)))
	aF = base.F64_convert_i32_s(bk)
	j = base.F64_add(aF, aF)
	if base.F64_gt(j, float64(-2.147483649e+09)) == bj {
		goto g
	}
	if base.F64_lt(j, float64(2.147483648e+09)) == 0 {
		goto g
	}
	f = base.I32_trunc_sat_f64_s(j)
x:
	if f != 0 {
		goto y
	}
	aG = float64(0)
	aM = 195
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aM
	*(*float64)(unsafe.Add(a, uint32(l0))) = aG
	m.G0 = b + 48
	return
f:
	bS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if bS&4294967167 != 67 {
		goto A
	}
	bT = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = bT
	bU = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bU
B:
	bX = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = bX
	bY = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1))) = bY
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aQ != 195 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[0]))
	bO = *(*float64)(unsafe.Add(a, uint32(l1)))
	W = V + base.I32_trunc_sat_f64_u(bO)
	s = *(*int32)(unsafe.Add(a, uint32(W)))
	X = s << 1
	Y = X + 6
	if uint32(Y) < 8193 {
		goto C
	}
	Z = 67
	aR = m.G0
	d = aR - 32
	m.G0 = d
	n = Y
h:
	aS = *(*int32)(unsafe.Add(a, _consts[70]))
	if aS != 0 {
		goto D
	}
	Fn10023(m)
	a = m.M
	goto h
r:
	bN = *(*float64)(unsafe.Add(a, uint32(l1)))
	if base.I32_trunc_sat_f64_u(bN) == 0 {
		goto t
	}
	goto f
a:
	return
A:
	bV = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = bV
	bW = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bW
	Fn9072(m, b+32, b+16)
	a = m.M
	aP = m.ExcPending
	if aP != 0 {
		goto a
	}
	goto B
d:
	ah = V + w
	*(*int32)(unsafe.Add(a, uint32(ah))) = s
	if s == 0 {
		goto E
	}
	ai = 4
	I = ah + ai
	J = W + ai
	aj = s
F:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(bg)
	ak = aj + -1
	if ak != 0 {
		I = I + 2
		J = J + 1
		aj = ak
		goto F
	}
E:
	*(*float64)(unsafe.Add(a, uint32(l1))) = base.F64_convert_i32_u(w)
	goto b
C:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(X+13)>>3))+uint32(_consts[71]))))
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(ac<<1)+uint32(_consts[24]))))
	F = ac * 12
	u = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25])))
	a2 = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[26])))
	if uint32(a2) <= uint32(u) {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[25]))) = u + ad
	a3 = *(*int32)(unsafe.Add(a, _consts[27]))
	a4 = 67
	*(*uint8)(unsafe.Add(a, uint32(a3+int32(uint32(u)>>4)))) = uint8(a4)
	w = u
	goto d
H:
	w = ab
	goto d
I:
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(d+16))) = aZ
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	b2 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = int64(uint64(b2) >> 20)
	a0 = *(*int32)(unsafe.Add(a, _consts[74]))
	a1 = Fn9991(m, a0, 33555012, d)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = d + 32
	goto H
J:
	*(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25]))) = t + aa
	aX = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*uint8)(unsafe.Add(a, uint32(aX+int32(uint32(t)>>4)))) = uint8(Z)
	ab = t
	goto i
D:
	aT = 0
	bZ = *(*int64)(unsafe.Add(a, _consts[75]))
	b0 = *(*int64)(unsafe.Add(a, _consts[76]))
	aH = bZ + b0
	b1 = Fn10050(m)
	a = m.M
	if aH < b1 {
		goto K
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, aH)
	a = m.M
K:
	if !(uint32(n) < 8193) {
		aU = Fn10052(m, n, Z)
		a = m.M
		ab = aU
		goto i
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(n+7)>>3))+uint32(_consts[71]))))
	aV = Fn10048(m, D)
	a = m.M
	if aV == 0 {
		goto I
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(D<<1)+uint32(_consts[24]))))
	E = D * 12
	t = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[25])))
	aW = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[26])))
	if uint32(aW) <= uint32(t) {
		n = aa
		goto h
	}
	goto J
G:
	ae = 67
	a5 = m.G0
	e = a5 - 32
	m.G0 = e
	o = ad
j:
	a6 = *(*int32)(unsafe.Add(a, _consts[70]))
	if a6 != 0 {
		goto L
	}
	Fn10023(m)
	a = m.M
	goto j
M:
	w = ag
	goto d
N:
	bc = 0
	bd = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(e+16))) = bd
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	b6 = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = int64(uint64(b6) >> 20)
	be = *(*int32)(unsafe.Add(a, _consts[74]))
	bf = Fn9991(m, be, 33555012, e)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = e + 32
	goto M
O:
	*(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25]))) = v + af
	bb = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*uint8)(unsafe.Add(a, uint32(bb+int32(uint32(v)>>4)))) = uint8(ae)
	ag = v
	goto k
L:
	a7 = 0
	b3 = *(*int64)(unsafe.Add(a, _consts[75]))
	b4 = *(*int64)(unsafe.Add(a, _consts[76]))
	aI = b3 + b4
	b5 = Fn10050(m)
	a = m.M
	if aI < b5 {
		goto P
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, aI)
	a = m.M
P:
	if !(uint32(o) < 8193) {
		a8 = Fn10052(m, o, ae)
		a = m.M
		ag = a8
		goto k
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(o+7)>>3))+uint32(_consts[71]))))
	a9 = Fn10048(m, G)
	a = m.M
	if a9 == 0 {
		goto N
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(G<<1)+uint32(_consts[24]))))
	H = G * 12
	v = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[25])))
	ba = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[26])))
	if uint32(ba) <= uint32(v) {
		o = af
		goto j
	}
	goto O
u:
	b7 = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = b8
	Fn9062(m, b+32, b)
	a = m.M
	bi = m.ExcPending
	if bi != 0 {
		goto a
	}
	bQ = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = bQ
	goto v
w:
	aD = float64(0)
	aE = base.F64_trunc(i)
	if base.F64_eq(aE, aD) != 0 {
		c = aD
		goto c
	}
	c = aE
	goto c
g:
	if base.F64_lt(j, float64(0)) != 0 {
		goto Q
	}
	am = 2147483647
R:
	if base.F64_ne(j, j) != 0 {
		goto S
	}
	an = am
T:
	f = an
	goto x
Q:
	am = -2147483648
	goto R
S:
	an = 0
	goto T
y:
	k = base.F64_add(base.F64_mul(base.F64_convert_i32_s(f), c), float64(6))
	if base.F64_gt(k, float64(-2.147483649e+09)) == 0 {
		goto l
	}
	if base.F64_lt(k, float64(2.147483648e+09)) == 0 {
		goto l
	}
	x = base.I32_trunc_sat_f64_s(k)
U:
	if uint32(x) < 8193 {
		goto V
	}
	aq = 67
	bl = m.G0
	g = bl - 32
	m.G0 = g
	p = x
m:
	bm = *(*int32)(unsafe.Add(a, _consts[70]))
	if bm != 0 {
		goto W
	}
	Fn10023(m)
	a = m.M
	goto m
l:
	if base.F64_lt(k, float64(0)) != 0 {
		goto X
	}
	ao = 2147483647
Y:
	if base.F64_ne(k, k) != 0 {
		goto Z
	}
	ap = ao
aa:
	x = ap
	goto U
X:
	ao = -2147483648
	goto Y
Z:
	ap = 0
	goto aa
e:
	if base.F64_gt(c, float64(0)) == 0 {
		goto ab
	}
	ay = 4
	B = 0
ac:
	if f == 0 {
		goto ad
	}
	base.MemoryCopy(m, K+r+ay+B*f, L+ay, f)
ad:
	az = B + 1
	if az < B {
		goto ae
	}
	S = az
af:
	if base.F64_gt(c, base.F64_convert_i32_s(S)) != 0 {
		B = S
		goto ac
	}
ab:
	bK = *(*int32)(unsafe.Add(a, uint32(L)))
	l = base.F64_mul(c, base.F64_convert_i32_s(bK))
	if base.F64_gt(l, float64(-2.147483649e+09)) == 0 {
		goto n
	}
	if base.F64_lt(l, float64(2.147483648e+09)) == 0 {
		goto n
	}
	aC = base.I32_trunc_sat_f64_s(l)
ag:
	*(*int32)(unsafe.Add(a, uint32(K+r))) = aC
	aG = base.F64_convert_i32_u(r)
	aM = 67
	goto z
V:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(x+7)>>3))+uint32(_consts[71]))))
	au = int32(*(*uint16)(unsafe.Add(a, uint32(at<<1)+uint32(_consts[24]))))
	P = at * 12
	z = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[25])))
	bw = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[26])))
	if uint32(bw) <= uint32(z) {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[25]))) = z + au
	bx = *(*int32)(unsafe.Add(a, _consts[27]))
	by = 67
	*(*uint8)(unsafe.Add(a, uint32(bx+int32(uint32(z)>>4)))) = uint8(by)
	r = z
	goto e
ai:
	r = as
	goto e
aj:
	bs = 0
	bt = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(g+16))) = bt
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	cc = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = int64(uint64(cc) >> 20)
	bu = *(*int32)(unsafe.Add(a, _consts[74]))
	bv = Fn9991(m, bu, 33555012, g)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = g + 32
	goto ai
ak:
	*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[25]))) = y + ar
	br = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*uint8)(unsafe.Add(a, uint32(br+int32(uint32(y)>>4)))) = uint8(aq)
	as = y
	goto o
W:
	bn = 0
	b9 = *(*int64)(unsafe.Add(a, _consts[75]))
	ca = *(*int64)(unsafe.Add(a, _consts[76]))
	aK = b9 + ca
	cb = Fn10050(m)
	a = m.M
	if aK < cb {
		goto al
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, aK)
	a = m.M
al:
	if !(uint32(p) < 8193) {
		bo = Fn10052(m, p, aq)
		a = m.M
		as = bo
		goto o
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(p+7)>>3))+uint32(_consts[71]))))
	bp = Fn10048(m, N)
	a = m.M
	if bp == 0 {
		goto aj
	}
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(N<<1)+uint32(_consts[24]))))
	O = N * 12
	y = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[25])))
	bq = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[26])))
	if uint32(bq) <= uint32(y) {
		p = ar
		goto m
	}
	goto ak
ah:
	av = 67
	bz = m.G0
	h = bz - 32
	m.G0 = h
	q = au
p:
	bA = *(*int32)(unsafe.Add(a, _consts[70]))
	if bA != 0 {
		goto am
	}
	Fn10023(m)
	a = m.M
	goto p
an:
	r = ax
	goto e
ao:
	bG = 0
	bH = *(*int32)(unsafe.Add(a, _consts[72]))
	*(*int32)(unsafe.Add(a, uint32(h+16))) = bH
	*(*int32)(unsafe.Add(a, uint32(h))) = q
	cg = *(*int64)(unsafe.Add(a, _consts[73]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = int64(uint64(cg) >> 20)
	bI = *(*int32)(unsafe.Add(a, _consts[74]))
	bJ = Fn9991(m, bI, 33555012, h)
	a = m.M
	Fn9333(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.G0 = h + 32
	goto an
ap:
	*(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25]))) = A + aw
	bF = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*uint8)(unsafe.Add(a, uint32(bF+int32(uint32(A)>>4)))) = uint8(av)
	ax = A
	goto q
am:
	bB = 0
	cd = *(*int64)(unsafe.Add(a, _consts[75]))
	ce = *(*int64)(unsafe.Add(a, _consts[76]))
	aL = cd + ce
	cf = Fn10050(m)
	a = m.M
	if aL < cf {
		goto aq
	}
	*(*int64)(unsafe.Add(a, _consts[75])) = 0
	Fn10051(m, aL)
	a = m.M
aq:
	if !(uint32(q) < 8193) {
		bC = Fn10052(m, q, av)
		a = m.M
		ax = bC
		goto q
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(q+7)>>3))+uint32(_consts[71]))))
	bD = Fn10048(m, Q)
	a = m.M
	if bD == 0 {
		goto ao
	}
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(Q<<1)+uint32(_consts[24]))))
	R = Q * 12
	A = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[25])))
	bE = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[26])))
	if uint32(bE) <= uint32(A) {
		q = aw
		goto p
	}
	goto ap
ae:
	S = 2147483647
	goto af
n:
	if base.F64_lt(l, float64(0)) != 0 {
		goto ar
	}
	aA = 2147483647
as:
	if base.F64_ne(l, l) != 0 {
		goto at
	}
	aB = aA
au:
	aC = aB
	goto ag
ar:
	aA = -2147483648
	goto as
at:
	aB = 0
	goto au
}
func Fn9793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, b, u, v, w, x, y, z, A, B, C, D, E, i, j, c int32
	var F, k, G, H, I, l, n, d, o, J, K, f int32
	var e, L, N, O, P, Q, R, S, T, g, U, V, p, q, W, X int64
	var Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj, r, ak, al, am int64
	var an, ao, ap, aq, s, ar, as, at, au, av int64
	var h, aw, ax, ay, az, aA, aB float64
	t = m.G0
	b = t - 2464
	m.G0 = b
	if 33030144 <= uint32(b+416) {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[2]))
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
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+376)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+344)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+336)) = e
	L = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+256)) = L
	N = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+264)) = N
	Fn10157(m, b+400, b+256, 2856, 6349424)
	a = m.M
	w = m.ExcPending
	if w != 0 {
		goto a
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+408))
	*(*int64)(unsafe.Add(a, uint32(b)+248)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+400))
	*(*int64)(unsafe.Add(a, uint32(b)+240)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+224)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+232)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+216)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+208)) = T
	Fn9874(m, b+352, b+240, b+224, b+208)
	a = m.M
	x = m.ExcPending
	if x != 0 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+360))
	h = *(*float64)(unsafe.Add(a, uint32(b)+352))
	U = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = V
	Fn10157(m, b+352, b+192, 1234200, 6349496)
	a = m.M
	y = m.ExcPending
	if y != 0 {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = q
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = p
	z = Fn10129(m, b+176, 1234096, 4)
	a = m.M
	if z == 0 {
		goto d
	}
	aw = *(*float64)(unsafe.Add(a, uint32(l2)))
	W = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = Y
	Fn10157(m, b+352, b+160, 2856, 6349568)
	a = m.M
	A = m.ExcPending
	if A != 0 {
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+352))
	Z = *(*int64)(unsafe.Add(a, uint32(b)+360))
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = ab
	Fn10157(m, b+368, b+144, 2856, 6349640)
	a = m.M
	B = m.ExcPending
	if B != 0 {
		goto a
	}
	ac = *(*int64)(unsafe.Add(a, uint32(b)+376))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+368))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = af
	Fn9788(m, b+352, b+128, b+112)
	a = m.M
	C = m.ExcPending
	if C != 0 {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+360))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(b)+352))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = ah
	Fn9790(m, b+320, b+96)
	a = m.M
	D = m.ExcPending
	if D != 0 {
		goto a
	}
	ai = *(*int64)(unsafe.Add(a, uint32(b)+328))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(b)+320))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = aj
	E = Fn10129(m, b+80, 1234016, 1)
	a = m.M
	i = 4
	Fn9120(m, b+336, i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	ay = *(*float64)(unsafe.Add(a, uint32(b)+336))
	c = j + base.I32_trunc_sat_f64_u(ay)
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(Z)
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(W)
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(F)
	*(*float64)(unsafe.Add(a, uint32(c)+32)) = aw
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(c)+40)) = ax
	*(*float64)(unsafe.Add(a, uint32(c)+48)) = base.F64_convert_i32_s(E)
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(i)
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
	if k != 0 {
		goto e
	}
	G = Fn10115(m, 1234280)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+304)) = base.F64_convert_i32_u(G)
	r = 72
	*(*int64)(unsafe.Add(a, uint32(b)+312)) = r
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = r
	ak = *(*int64)(unsafe.Add(a, uint32(b)+336))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+344))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = am
	Fn9394(m, b+288, b+64, 6332424, b+48)
	a = m.M
	H = m.ExcPending
	if H != 0 {
		goto a
	}
	f = b + 336
b:
	au = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = au
	av = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = av
	m.G0 = b + 2464
	return
a:
	return
d:
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = g
	*(*float64)(unsafe.Add(a, uint32(b)+400)) = h
	az = *(*float64)(unsafe.Add(a, uint32(l2)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	ao = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ap
	Fn10157(m, b+352, b+32, 2856, 6349712)
	a = m.M
	I = m.ExcPending
	if I != 0 {
		goto a
	}
	aA = *(*float64)(unsafe.Add(a, uint32(b)+352))
	aq = *(*int64)(unsafe.Add(a, uint32(b)+360))
	l = 3
	Fn9120(m, b+384, l)
	a = m.M
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	aB = *(*float64)(unsafe.Add(a, uint32(b)+384))
	d = n + base.I32_trunc_sat_f64_u(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+17)) = uint8(an)
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(d)+18)) = uint8(aq)
	*(*float64)(unsafe.Add(a, uint32(d)+24)) = h
	*(*float64)(unsafe.Add(a, uint32(d)+32)) = az
	*(*float64)(unsafe.Add(a, uint32(d)+40)) = aA
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(l)
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78])))
	if o != 0 {
		goto f
	}
	J = Fn10115(m, 1234328)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b)+272)) = base.F64_convert_i32_u(J)
	s = 72
	*(*int64)(unsafe.Add(a, uint32(b)+280)) = s
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	ar = *(*int64)(unsafe.Add(a, uint32(b)+384))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(b)+392))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = as
	at = *(*int64)(unsafe.Add(a, uint32(b)+272))
	*(*int64)(unsafe.Add(a, uint32(b))) = at
	Fn9394(m, b+352, b+16, 6332496, b)
	a = m.M
	K = m.ExcPending
	if K != 0 {
		goto a
	}
	f = b + 384
	goto b
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(k)
	f = b + 336
	goto b
f:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(o)
	f = b + 384
	goto b
}
